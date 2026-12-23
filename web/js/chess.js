"use strict";

// Browser chess controller. The Python service owns move validation and AI.
// The browser never attempts to invent chess rules or trust its own moves.
const PIECES = {
  K:"♔", Q:"♕", R:"♖", B:"♗", N:"♘", P:"♙",
  k:"♚", q:"♛", r:"♜", b:"♝", n:"♞", p:"\u265F\uFE0E"
};
const boardNode = document.getElementById("chess-board");
const statusNode = document.getElementById("chess-status");
const undoButton = document.getElementById("chess-undo");
const newButton = document.getElementById("chess-new");
const difficultyNode = document.getElementById("chess-difficulty");
const historyNode = document.getElementById("chess-history");
const promotionNode = document.getElementById("chess-promotion");
const promotionOptions = document.getElementById("chess-promotion-options");
const files = "abcdefgh";

let position = null;
let history = []; // Previous complete turns for the Undo button.
let recordedMoves = []; // Human/computer SAN moves (display only).
let selected = null;
let busy = false;

function decodeBoard(fen) {
  const squares = new Map();
  const ranks = fen.split(" ")[0].split("/");
  for (let row = 0; row < 8; row++) {
    let file = 0;
    for (const piece of ranks[row]) {
      if (/^[1-8]$/.test(piece)) file += Number(piece);
      else { squares.set(files[file] + String(8 - row), piece); file++; }
    }
  }
  return squares;
}

function legalFrom(square) {
  return (position?.legal_moves || []).filter(move => move.slice(0,2) === square);
}

function renderBoard() {
  boardNode.replaceChildren();
  const squares = position ? decodeBoard(position.fen) : new Map();
  const targets = selected ? legalFrom(selected).map(move => move.slice(2,4)) : [];
  const last = position?.moves?.length ? position.moves[position.moves.length - 1] : "";
  for (let rank = 8; rank >= 1; rank--) {
    for (let file = 0; file < 8; file++) {
      const name = files[file] + rank;
      const piece = squares.get(name);
      const button = document.createElement("button");
      button.type = "button";
      button.className = "chess-square " + ((file + rank) % 2 === 0 ? "light" : "dark");
      if (selected === name) button.classList.add("selected");
      if (targets.includes(name)) button.classList.add("target");
      if (last.slice(0,2) === name || last.slice(2,4) === name) button.classList.add("last-move");
      button.setAttribute("aria-label", name + (piece ? ", " + (piece === piece.toUpperCase() ? "white " : "black ") + pieceName(piece) : ", empty"));
      button.disabled = busy || !position || position.finished || position.turn !== "white";
      if (piece) {
        const token = document.createElement("span");
        token.className = "piece " + (piece === piece.toUpperCase() ? "white" : "black");
        if (typeof chessArtwork === "undefined") token.textContent = PIECES[piece];
        else chessArtwork.token(token, piece, PIECES[piece]);
        button.appendChild(token);
      }
      if (file === 0) {
        const coord = document.createElement("span");
        coord.className = "chess-coord";
        coord.textContent = rank;
        button.appendChild(coord);
      }
      button.addEventListener("click", () => selectSquare(name, piece));
      boardNode.appendChild(button);
    }
  }
}

function pieceName(piece) {
  return ({p:"pawn",n:"knight",b:"bishop",r:"rook",q:"queen",k:"king"})[piece.toLowerCase()];
}

function selectSquare(name, piece) {
  if (!position || busy || position.finished) return;
  const isWhite = piece && piece === piece.toUpperCase();
  if (selected) {
    const candidates = legalFrom(selected).filter(move => move.slice(2,4) === name);
    if (candidates.length > 1) {
      showPromotion(candidates);
      return;
    }
    if (candidates.length === 1) {
      promotionNode.hidden = true;
      void play(candidates[0]);
      return;
    }
  }
  selected = isWhite ? (selected === name ? null : name) : null;
  renderBoard();
}

function showPromotion(candidates) {
  promotionOptions.replaceChildren();
  for (const move of candidates) {
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = ({q:"Queen",r:"Rook",b:"Bishop",n:"Knight"})[move.at(-1)] || "Promote";
    button.addEventListener("click", () => {
      promotionNode.hidden = true;
      void play(move);
    });
    promotionOptions.appendChild(button);
  }
  promotionNode.hidden = false;
}

async function getJSON(url, options = {}) {
  const response = await fetch(url, {cache:"no-store", ...options});
  let data;
  try { data = await response.json(); }
  catch { throw new Error(`Unexpected response (HTTP ${response.status})`); }
  if (!response.ok) throw new Error(data.error || `HTTP ${response.status}`);
  return data;
}

async function play(move) {
  if (busy || !position) return;
  busy = true;
  selected = null;
  statusNode.textContent = "The Python engine is thinking…";
  renderBoard();
  const oldPosition = position;
  try {
    const fresh = await getJSON("/api/chess/play", {
      method:"POST",
      headers:{"Content-Type":"application/json"},
      body:JSON.stringify({moves:oldPosition.moves, move, difficulty:difficultyNode.value})
    });
    history.push({position:oldPosition, recorded:recordedMoves.slice()});
    position = fresh;
    recordedMoves.push(fresh.last_move);
    renderAll();
  } catch (error) {
    position = oldPosition;
    statusNode.textContent = "Couldn't complete move: " + error.message;
    renderBoard();
  } finally {
    busy = false;
    renderBoard();
    undoButton.disabled = !history.length;
    newButton.disabled = false;
  }
}

function renderAll() {
  renderBoard();
  statusNode.textContent = position.status;
  const stats = position.analysis;
  document.getElementById("chess-depth").textContent = stats?.depth ?? "—";
  document.getElementById("chess-nodes").textContent = stats ? stats.nodes.toLocaleString() : "—";
  document.getElementById("chess-time").textContent = stats ? stats.elapsed_ms + " ms" : "—";
  const pawns = (position.evaluation_cp / 100).toFixed(2);
  document.getElementById("chess-eval").textContent = Number(pawns) > 0 ? "+" + pawns : pawns;
  document.getElementById("chess-explanation").textContent = stats?.description || "Make a move to see how the engine evaluates its options.";
  historyNode.replaceChildren();
  if (!recordedMoves.length) {
    const li = document.createElement("li");
    li.textContent = "No moves yet.";
    historyNode.appendChild(li);
  } else {
    for (const pair of recordedMoves) {
      const li = document.createElement("li");
      const white = document.createElement("span");
      white.textContent = pair.human;
      li.appendChild(white);
      li.appendChild(document.createTextNode(pair.computer || "—"));
      historyNode.appendChild(li);
    }
  }
  undoButton.disabled = busy || history.length === 0;
}

async function reset() {
  if (busy) return;
  busy = true;
  newButton.disabled = true;
  statusNode.textContent = "Starting a new game…";
  try {
    position = await getJSON("/api/chess/state");
    selected = null;
    history = [];
    recordedMoves = [];
    promotionNode.hidden = true;
    renderAll();
  } catch (error) {
    statusNode.textContent = "Chess service unavailable: " + error.message;
  } finally {
    busy = false;
    newButton.disabled = false;
    renderBoard();
  }
}

newButton.addEventListener("click", () => { void reset(); });
undoButton.addEventListener("click", () => {
  if (busy || !history.length) return;
  const previous = history.pop();
  position = previous.position;
  recordedMoves = previous.recorded;
  selected = null;
  promotionNode.hidden = true;
  renderAll();
});

// Load source only when requested. textContent prevents executing embedded code.
for (const section of document.querySelectorAll(".chess-source")) {
  section.addEventListener("toggle", async () => {
    if (!section.open || section.dataset.loaded === "true") return;
    const code = section.querySelector("code");
    code.textContent = "Loading source…";
    try {
      const response = await fetch("/api/chess/source?module=" + encodeURIComponent(section.dataset.module));
      if (!response.ok) throw new Error("HTTP " + response.status);
      code.textContent = await response.text();
      section.dataset.loaded = "true";
    } catch (error) { code.textContent = "Failed to load: " + error.message; }
  });
}

void reset();
