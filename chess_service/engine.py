"""A deliberately small, explainable chess opponent for Light Labs.

This module implements the *decision making*, not the rules of chess.
The third-party ``chess`` package validates moves and detects checkmate,
castling, en passant, and promotion. Our own negamax search, alpha-beta
pruning, move ordering, and evaluation function choose the computer's move.

Why negamax? Minimax has separate maximize/minimize branches for White and
Black. Negamax uses the same recursion for either side by reversing the
score's sign after every move. That makes it easier to discuss in interviews.

Interview vocabulary:
- A *ply* is one move by one player (not a complete White/Black turn).
- *Centipawns* are evaluation units: 100 points approximately equals one pawn.
- Alpha-beta *pruning* avoids branches that cannot improve the current choice.
- Iterative deepening searches depth 1, 2, ... within a resource budget.
- The evaluator is a heuristic, not a guarantee of perfect chess play.
"""

from __future__ import annotations

from dataclasses import dataclass
import random
import time
import chess

# Values approximate the relative *material* importance of each piece.
# The king isn't assigned a capture value because capturing a king is illegal.
PIECE_VALUES = {
    chess.PAWN: 100,
    chess.KNIGHT: 320,
    chess.BISHOP: 330,
    chess.ROOK: 500,
    chess.QUEEN: 900,
    chess.KING: 0,
}
MATE_SCORE = 100_000

# Limits matter on a small public VPS: a browser visitor must not be able
# to start an unbounded CPU search. Values are (maximum search depth,
# maximum nodes, approximate elapsed time in seconds).
LIMITS = {
    "beginner": (1, 300, 0.15),
    "intermediate": (2, 2_200, 0.45),
    "advanced": (3, 8_000, 0.90),
}


# A frozen dataclass generates __init__, __repr__, and equality while
# preventing accidental edits to the result after the engine selects a move.
# It is the equivalent of a lightweight immutable result/record type.
@dataclass(frozen=True)
class Thinking:
    """Move selection + telemetry, not a mutable game board.

    nodes is the number of search checkpoints, depth is the last completed
    full search, elapsed_ms is wall-clock time, and score_cp uses the engine's
    viewpoint at the moment it scores the chosen move.
    """

    move: chess.Move
    nodes: int
    depth: int
    elapsed_ms: int
    score_cp: int
    explanation: str


class SearchLimit(Exception):
    """Private control-flow exception when a node/time budget is exhausted.

    Rather than return a misleading score for an incomplete subtree, we
    unwind to choose_move(), which preserves the last *fully* searched depth.
    """


class Search:
    """Mutable accounting for *one* search request.

    Keeping a separate Search object per invocation prevents different
    visitors' node counters and deadlines from corrupting each other.
    """

    def __init__(self, max_nodes: int, seconds: float):
        self.nodes = 0
        self.max_nodes = max_nodes
        # monotonic() measures elapsed time without being affected by
        # changes to the system clock or NTP adjustments.
        self.deadline = time.monotonic() + seconds

    def checkpoint(self) -> None:
        # This method is called as the search visits nodes. Node accounting
        # is deterministic, whereas the wall-clock budget is approximate.
        # Time is checked every 64 nodes to avoid excessive timer overhead.
        self.nodes += 1
        if self.nodes > self.max_nodes or (
            self.nodes % 64 == 0 and time.monotonic() >= self.deadline
        ):
            raise SearchLimit()


def static_eval_white(board: chess.Board) -> int:
    """Estimate a position's material and activity, in centipawns.

    Positive values favor White; negative values favor Black. A queen is
    worth ~900, a rook ~500, and a pawn ~100 points in this simplified scale.
    In addition to material, award small heuristic bonuses for centralization,
    pawn advancement, and a king on a common castled square.

    Tradeoff: this ignores pawn structure, threats, mobility, and long-term
    king safety. It is intentionally understandable, not grandmaster-strength.
    """
    # piece_map() iterates only occupied squares. "square" is python-chess's
    # integer square index; piece has a type (e.g. KNIGHT) and a color.
    score = 0
    for square, piece in board.piece_map().items():
        # White's material adds to the score; Black's subtracts from it.
        # This guarantees one consistent evaluation scale for both sides.
        sign = 1 if piece.color == chess.WHITE else -1
        # Files are columns a–h; ranks are rows 1–8 (both zero-indexed).
        file_index = chess.square_file(square)
        rank_index = chess.square_rank(square)
        # Heuristic: rank/file distances from (3.5, 3.5) approximate central
        # activity. A real engine would use learned/piece-square tables.
        center = 3.5 - abs(file_index - 3.5) + 3.5 - abs(rank_index - 3.5)
        bonus = 0
        if piece.piece_type == chess.PAWN:
            # Forward pawns generally control more board space.
            progress = rank_index if piece.color else 7 - rank_index
            bonus = int(progress * 3 + center * 2)
        # Minor pieces often gain options when developed toward the center.
        elif piece.piece_type in (chess.KNIGHT, chess.BISHOP):
            bonus = int(center * 5)
        elif piece.piece_type == chess.KING:
            # A modest safety bonus for kings positioned on castled files.
            if file_index in (2, 6) and rank_index in (0, 7):
                bonus = 16
        score += sign * (PIECE_VALUES[piece.piece_type] + bonus)
    return score


def score_for_side_to_move(board: chess.Board) -> int:
    """Return a score favorable to whichever player is about to move.

    Negamax always *maximizes* at each node; flipping signs at alternating
    turns replaces minimax's separate maximizing/minimizing cases.
    """
    score = static_eval_white(board)
    return score if board.turn == chess.WHITE else -score


def ordered_moves(board: chess.Board) -> list[chess.Move]:
    """Sort legal moves so likely strong moves are explored first.

    Alpha-beta can prune more branches if we discover a good move early.
    This simple move-ordering score rewards captures, promotions and checks;
    it does *not* decide which move ultimately wins a position.

    Tradeoff: sorting and calling gives_check() also cost CPU. For this small
    search depth the tradeoff is simple and easy to explain.
    """
    # A nested function (closure) can read the current board directly.
    # Its output is a sorting preference, not an actual chess evaluation.
    def priority(move: chess.Move) -> int:
        bonus = 0
        # Prefer valuable captures made by inexpensive attackers: a simple
        # "most valuable victim / least valuable attacker" intuition.
        if board.is_capture(move):
            victim = board.piece_at(move.to_square)
            attacker = board.piece_at(move.from_square)
            # En passant captures an invisible-to-the-target-square pawn.
            victim_value = PIECE_VALUES[victim.piece_type] if victim else 100
            attacker_value = PIECE_VALUES[attacker.piece_type] if attacker else 0
            bonus += 10_000 + victim_value - attacker_value // 10
        # Promotions are tactically urgent because the pawn becomes a piece.
        if move.promotion:
            bonus += PIECE_VALUES[move.promotion] + 8_000
        if board.gives_check(move):
            bonus += 400
        return bonus

    # sorted() creates a new list; reverse=True tries highest-priority moves
    # first, preserving board state and leaving python-chess to enforce rules.
    return sorted(board.legal_moves, key=priority, reverse=True)


def negamax(board: chess.Board, depth: int, alpha: int, beta: int,
            search: Search, ply: int) -> int:
    """Evaluate a game tree using negamax and alpha-beta pruning.

    A ply is a single player's move. depth counts remaining plies; ply counts
    how far we are from the root, used to prefer faster checkmates.

    The function returns a score for the current side-to-move. The negative
    sign in the recursive call converts the opponent's score back into ours.
    Alpha is our best known lower bound; beta is the upper bound beyond
    which the opponent can force a better alternative elsewhere.

    When alpha >= beta, the remaining moves cannot alter the root choice
    under the completed search, so this branch is safely pruned.
    """
    # A node is one evaluated search position. Stop immediately when the
    # request exceeds its node or elapsed-time budget.
    search.checkpoint()
    if board.is_checkmate():
        return -MATE_SCORE + ply  # Current side loses; faster mates are better.
    # No legal search needs to continue through a settled draw or terminal
    # game. A draw is scored neutral instead of a material advantage.
    if board.is_game_over(claim_draw=True):
        return 0
    # At the search horizon, use a heuristic instead of exploring forever.
    # This is why shallow chess engines sometimes miss tactics.
    if depth == 0:
        return score_for_side_to_move(board)

    best = -MATE_SCORE * 2
    for move in ordered_moves(board):
        # push() makes a temporary hypothetical move. The recursive child
        # sees the opposing player to move. Negating its result is negamax.
        board.push(move)
        try:
            score = -negamax(board, depth - 1, -beta, -alpha, search, ply + 1)
        finally:
            # Crucial: restore the exact board even if the time budget expires.
            board.pop()
        # Keep the best response seen at this node and tighten alpha.
        # If alpha crosses beta, no remaining sibling can matter here.
        best = max(best, score)
        alpha = max(alpha, score)
        if alpha >= beta:
            break
    return best


def choose_move(board: chess.Board, difficulty: str = "intermediate") -> Thinking:
    """Choose a computer move and return telemetry for the UI.

    Validates the requested difficulty and game state. Beginner picks a
    random legal move; stronger settings use iterative deepening at depths
    1, 2, 3 up to configured node/time caps.

    Iterative deepening means a completed shallow search remains available
    if the next deeper search times out. This trades strength for reliable
    response latency on a shared, modest VPS.

    Important contract: leaves the caller's chess.Board unchanged; every
    hypothetical push() must be paired with pop().
    """
    if difficulty not in LIMITS:
        raise ValueError("Unknown difficulty")
    if board.is_game_over(claim_draw=True):
        raise ValueError("Game has ended")

    # python-chess gives us only legal moves, including castling and
    # promotion; our code chooses *between* them rather than generating them.
    moves = ordered_moves(board)
    if not moves:
        raise ValueError("No legal moves")
    # Use monotonic wall time to report stable execution duration.
    started = time.monotonic()
    max_depth, max_nodes, max_seconds = LIMITS[difficulty]

    # Beginner intentionally favors variety rather than strong play.
    if difficulty == "beginner":
        move = random.choice(moves)
        board.push(move)
        score = -score_for_side_to_move(board)
        board.pop()
        return Thinking(move, 1, 1, int((time.monotonic() - started) * 1000),
                        score, "Beginner mode mixes legal moves to keep the game approachable.")

    # Search instance is request-local; this matters when multiple visitors
    # are playing against the engine simultaneously.
    search = Search(max_nodes, max_seconds)
    chosen = moves[0]
    chosen_score = -MATE_SCORE * 2
    reached = 0
    # Root-level iterative deepening: only *completed* depths overwrite the
    # current choice. A partly searched depth can be biased or misleading.
    for depth in range(1, max_depth + 1):
        best_move = None
        best_score = -MATE_SCORE * 2
        # Root bounds start wide. As better moves appear, alpha narrows
        # what the remaining branches need to examine.
        alpha = -MATE_SCORE * 2
        beta = MATE_SCORE * 2
        try:
            for move in moves:
                search.checkpoint()
                board.push(move)
                try:
                    score = -negamax(board, depth - 1, -beta, -alpha,
                                     search, 1)
                finally:
                    board.pop()
                if score > best_score:
                    best_move, best_score = move, score
                alpha = max(alpha, score)
        # SearchLimit intentionally unwinds recursive frames. Their finally
        # blocks pop all temporary moves before reaching this handler.
        except SearchLimit:
            break  # Keep the previous fully searched result.
        if best_move is not None:
            chosen, chosen_score, reached = best_move, best_score, depth
            # Preserve promising move ordering for the next iteration.
            # Explore the best move from the prior iteration first on the
            # next pass; this usually improves alpha-beta pruning.
            moves.remove(chosen)
            moves.insert(0, chosen)

    # Even if a strict budget interrupts depth 1, return a legal fallback
    # rather than hanging or failing the public demonstration.
    if reached == 0:
        # The budget may expire before completing even depth 1.
        board.push(chosen)
        chosen_score = -score_for_side_to_move(board)
        board.pop()

    # The explanation is deliberately factual telemetry, not a fabricated
    # human-like narrative about tactics the engine did not actually analyze.
    reason = (
        f"Negamax searched {search.nodes:,} positions to depth {reached or 1}, "
        "using material and piece activity to score each candidate."
    )
    return Thinking(
        move=chosen,
        nodes=search.nodes,
        depth=reached or 1,
        elapsed_ms=int((time.monotonic() - started) * 1000),
        score_cp=chosen_score,
        explanation=reason,
    )
