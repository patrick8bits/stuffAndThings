"""Small HTTP/JSON API for a browser-vs-Python chess demonstration.

The browser sends its complete move list for each turn; the server validates
and replays those moves from the standard initial position. That makes the
service stateless: there are no per-user sessions, cookies, or server-side
boards to leak or clean up. White is the human, Black is the Python engine.

The server exposes just enough routes for the portfolio UI and is designed to
run behind NGINX, not directly on the public Internet.

Interview notes:
- UCI (e.g. "e2e4") is a machine-friendly move identifier. SAN (e.g. "e4")
  is human-readable algebraic notation. FEN serializes a whole position.
- The server never trusts the browser's move history; it replays each move
  from the opening position using python-chess's legal move generator.
- The chess library implements the *rules*; engine.py implements the
  portfolio's original *decision-making* algorithm.
- Neither a database nor a login is necessary for this stateless demo.
"""

from __future__ import annotations

# The stdlib HTTP server is adequate for this small, rate-constrained demo.
# ThreadingHTTPServer can accept concurrent clients; the semaphore below
# separately limits the *expensive* AI move requests.
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import logging
import os
from pathlib import Path
import threading
from urllib.parse import parse_qs, urlsplit
import chess

from engine import choose_move, static_eval_white, LIMITS

# A public demo needs explicit work limits. Limits are defense in depth;
# NGINX also rate-limits clients before requests reach this service.
MAX_BODY = 8192  # Maximum JSON request size (bytes) to parse into memory.
MAX_PLIES = 240  # Upper bound on moves replayed per API request.
SLOTS = threading.BoundedSemaphore(2)  # At most two active move computations.

# Path(__file__) points at this module, independently of working directory.
# An explicit allowlist makes /api/chess/source safe to expose publicly:
# users can request exactly these two files, not an arbitrary filesystem path.
BASE = Path(__file__).resolve().parent
SOURCES = {"engine": BASE / "engine.py", "api": BASE / "app.py"}


class ClientError(Exception):
    """Invalid user-supplied API input, not a server programming error.

    The HTTP adapter catches ClientError and returns 400 rather than leaking
    tracebacks or treating an invalid chess move like an internal failure.
    """


def replay(moves: list[str]) -> chess.Board:
    """Replay client-supplied UCI moves from the standard starting position.

    UCI records origin and destination squares ("e2e4") plus, when needed,
    a promotion suffix ("a7a8q"). The browser is untrusted: a syntactically
    valid UCI string is not necessarily a *legal chess move*.

    Returning a fresh board on each request avoids storing per-visitor game
    state on the server. Cost: the complete history is checked again each turn.
    """
    # Validate the outer type and length before iterating: a string would
    # otherwise look iterable, and an excessively long game could use CPU.
    if not isinstance(moves, list) or len(moves) > MAX_PLIES:
        raise ClientError("Invalid move history")
    board = chess.Board()
    for index, move_text in enumerate(moves):
        if not isinstance(move_text, str) or len(move_text) > 5:
            raise ClientError("Invalid move history")
        # from_uci checks notation, not whether the move obeys chess rules.
        # The following legal_moves membership test enforces all special rules.
        try:
            move = chess.Move.from_uci(move_text)
        except ValueError as exc:
            raise ClientError("Invalid move notation") from exc
        if move not in board.legal_moves:
            raise ClientError("Illegal move in supplied history")
        # Update the private board in place; later moves are judged against
        # the position produced by all earlier validated moves.
        board.push(move)
        # Reject impossible histories, such as a move after checkmate or a
        # claimable draw. This also keeps the stateless API deterministic.
        if board.is_game_over(claim_draw=True) and index != len(moves) - 1:
            raise ClientError("Moves were supplied after the game ended")
    return board


def state(board: chess.Board, moves: list[str], analysis: dict | None = None) -> dict:
    """Describe the position in the format understood by the chess frontend.

    FEN is a compact string representing the board, turn, castling rights,
    en-passant status, and move counters. legal_moves is UCI, for highlighting
    playable squares. evaluation_cp is centipawns from White's perspective;
    analysis describes the previous AI search when one has occurred.
    """
    # python-chess handles checkmate, stalemate, repetition, insufficient
    # material, and applicable move-count draw rules; don't reimplement them.
    outcome = board.outcome(claim_draw=True)
    if outcome:
        if outcome.winner is None:
            status = "Draw — " + outcome.termination.name.replace("_", " ").lower()
        else:
            status = ("White" if outcome.winner == chess.WHITE else "Black") + " wins"
    elif board.is_check():
        status = ("White" if board.turn == chess.WHITE else "Black") + " to move — check"
    else:
        status = ("White" if board.turn == chess.WHITE else "Black") + " to move"

    # A finished game has no selectable legal moves in the UI, even if a
    # particular drawn position would technically still allow moves.
    return {
        "fen": board.fen(),
        "moves": moves,
        "legal_moves": [move.uci() for move in board.legal_moves] if not outcome else [],
        "status": status,
        "finished": outcome is not None,
        "turn": "white" if board.turn == chess.WHITE else "black",
        "evaluation_cp": static_eval_white(board),
        "analysis": analysis,
    }


def play(data: object) -> dict:
    """Advance one full human-plus-computer turn from a JSON request.

    Expected payload: {"moves": ["e2e4", "e7e5"], "move": "g1f3",
                       "difficulty": "intermediate"}.
    The browser plays White and our engine plays Black. The client supplies
    its move history rather than a FEN so the server can verify legality.

    Returns a JSON-serializable state, including the two new SAN move labels
    and the engine's search statistics if Black was able to reply.
    """
    if not isinstance(data, dict):
        raise ClientError("Expected a JSON object")
    # Do not assume JSON fields have correct Python types. Validate every
    # field before using it, including the difficulty mode's allowed values.
    history = data.get("moves", [])
    difficulty = data.get("difficulty", "intermediate")
    human_uci = data.get("move")
    if not isinstance(difficulty, str) or difficulty not in LIMITS:
        raise ClientError("Invalid difficulty")
    if not isinstance(human_uci, str) or len(human_uci) not in (4, 5):
        raise ClientError("Expected a UCI move")
    # Reconstruct the position on the server instead of accepting an
    # arbitrary client-supplied FEN (which could be fabricated).
    board = replay(history)
    if board.is_game_over(claim_draw=True) or board.turn != chess.WHITE:
        raise ClientError("Not a playable human turn")
    try:
        human_move = chess.Move.from_uci(human_uci)
    except ValueError as exc:
        raise ClientError("Invalid move notation") from exc
    if human_move not in board.legal_moves:
        raise ClientError("Illegal chess move")

    # SAN (Standard Algebraic Notation) must be computed *before* push(),
    # while board.turn still matches the side playing that move.
    human_san = board.san(human_move)
    board.push(human_move)
    new_moves = [*history, human_uci]
    # White may finish the game immediately; do not ask the AI to make an
    # illegal extra move after checkmate or a draw.
    if board.is_game_over(claim_draw=True):
        result = state(board, new_moves)
        result["last_move"] = {"human": human_san, "computer": None}
        return result

    # choose_move evaluates possible replies but leaves board unchanged.
    # We then commit the selected legal move and return its SAN to the UI.
    thought = choose_move(board, difficulty)
    computer_san = board.san(thought.move)
    board.push(thought.move)
    new_moves.append(thought.move.uci())
    result = state(board, new_moves, {
        "depth": thought.depth,
        "nodes": thought.nodes,
        "elapsed_ms": thought.elapsed_ms,
        "description": thought.explanation,
    })
    result["last_move"] = {"human": human_san, "computer": computer_san}
    return result


class Handler(BaseHTTPRequestHandler):
    """Bridge HTTP requests to the pure chess functions defined above.

    BaseHTTPRequestHandler calls do_GET/do_POST based on HTTP method.
    Keeping those wrappers small makes replay(), play(), and the engine
    independently unit-testable without starting a network listener.
    """

    server_version = "LightLabsChess/1.0"

    def _send(self, status: int, payload: object) -> None:
        # HTTP bodies are bytes: encode Python dict/list objects as UTF-8
        # JSON, then report the exact byte length for HTTP clients.
        encoded = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Content-Length", str(len(encoded)))
        self.end_headers()
        self.wfile.write(encoded)

    def do_GET(self) -> None:  # noqa: N802 (HTTP library callback naming)
        # urlsplit separates /api/chess/source from its ?module= query string.
        # HTTP routes here are GET-only; moves are submitted via POST.
        path = urlsplit(self.path)
        if path.path == "/api/chess/health":
            return self._send(200, {"status": "ok"})
        if path.path == "/api/chess/state":
            return self._send(200, state(chess.Board(), []))
        if path.path == "/api/chess/source":
            # The source viewer fetches /api/chess/source?module=engine or
            # ?module=api. An allowlist prevents path traversal and avoids
            # exposing any other local files or credentials.
            name = parse_qs(path.query).get("module", [""])[0]
            filename = SOURCES.get(name)
            if not filename:
                return self._send(404, {"error": "Unknown source module"})
            # Read the *actual deployed Python source*. Unlike the Go source
            # viewer (go:embed), changes here appear when the Python image
            # is rebuilt and the service is restarted.
            source = filename.read_bytes()
            self.send_response(200)
            self.send_header("Content-Type", "text/plain; charset=utf-8")
            self.send_header("Cache-Control", "no-store")
            self.send_header("X-Content-Type-Options", "nosniff")
            self.send_header("Content-Length", str(len(source)))
            self.end_headers()
            self.wfile.write(source)
            return
        self._send(404, {"error": "Not found"})

    def do_POST(self) -> None:  # noqa: N802 (HTTP library callback naming)
        if urlsplit(self.path).path != "/api/chess/play":
            return self._send(404, {"error": "Not found"})
        # The body limit is checked before reading, so attackers cannot
        # force this demo to buffer a very large JSON request.
        try:
            size = int(self.headers.get("Content-Length", "0"))
        except ValueError:
            return self._send(400, {"error": "Invalid request size"})
        if size <= 0 or size > MAX_BODY:
            return self._send(413, {"error": "Request too large or empty"})
        # Non-blocking semaphore: when both slots are occupied, return 503
        # immediately rather than queueing unlimited CPU-intensive searches.
        if not SLOTS.acquire(blocking=False):
            return self._send(503, {"error": "Chess engine busy — try again"})
        try:
            # Only read up to the previously validated Content-Length.
            # JSON parsing errors return 400 without a server traceback.
            try:
                data = json.loads(self.rfile.read(size))
            except (ValueError, UnicodeDecodeError):
                return self._send(400, {"error": "Invalid JSON"})
            try:
                return self._send(200, play(data))
            except ClientError as exc:
                return self._send(400, {"error": str(exc)})
            # Keep unexpected implementation errors visible in server logs
            # but hide internal exception details from the public client.
            except Exception:
                logging.exception("Chess processing failed")
                return self._send(500, {"error": "Chess request failed"})
        # Always release the semaphore: even a rejected move or exception
        # must free the slot for the next visitor.
        finally:
            SLOTS.release()

    def log_message(self, fmt: str, *args: object) -> None:
        logging.info("%s - %s", self.address_string(), fmt % args)


# One thread per network request is simple for low-traffic demos. Python's
# GIL means threads do *not* make CPU-bound chess searches scale linearly;
# semaphore + per-search budgets, not threads, provide workload control.
class Server(ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = True


if __name__ == "__main__":
    # Bind to all container interfaces so Docker's loopback-only published
    # host port can forward requests; NGINX handles public HTTPS and limits.
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
    # 0.0.0.0 is needed *inside* the container; Docker publishes only to
    # 127.0.0.1 on the VPS, and NGINX is the public entry point.
    address = os.getenv("CHESS_LISTEN_ADDR", "0.0.0.0")
    port = int(os.getenv("CHESS_PORT", "8001"))
    server = Server((address, port), Handler)
    logging.info("Light Labs chess listening at %s:%s", address, port)
    server.serve_forever(poll_interval=0.2)
