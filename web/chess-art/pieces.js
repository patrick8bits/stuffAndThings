// Original 64-unit silhouettes. All geometry is local, independent of OS fonts.
const chessArtwork = (() => {
  const shapes = {
    p: ['M16 51 Q15 44 22 40 Q28 35 26 28 A10 10 0 1 1 38 28 Q36 35 42 40 Q49 44 48 51Z','M23 32 H41 M20 45 H44'],
    r: ['M15 51 L21 43 L23 26 L16 21 V10 H23 V16 H29 V10 H35 V16 H41 V10 H48 V21 L41 26 L43 43 L49 51Z','M21 25 H43 M20 43 H44 M29 30 V38'],
    n: ['M15 51 Q17 43 30 34 L33 27 L25 32 L18 33 L13 38 L7 33 L11 24 L21 14 L20 6 L29 11 L37 6 L37 12 Q53 17 51 51Z','M34 16 Q46 22 44 42 M22 46 H50','M21 20 L24 19 M12 30 L13 29'],
    b: ['M14 51 Q18 45 25 41 L25 37 Q10 28 29 12 A4 4 0 1 1 35 12 Q54 28 39 37 L39 41 Q46 45 50 51Z','M23 37 H41 M24 42 H40','M39 17 L30 28'],
    q: ['M15 51 L20 41 L10 19 L24 29 L21 13 L32 26 L43 13 L40 29 L54 19 L44 41 L49 51Z M7 16 a3 3 0 1 0 6 0 a3 3 0 1 0 -6 0 M17 10 a3 3 0 1 0 6 0 a3 3 0 1 0 -6 0 M41 10 a3 3 0 1 0 6 0 a3 3 0 1 0 -6 0 M51 16 a3 3 0 1 0 6 0 a3 3 0 1 0 -6 0','M19 37 Q32 33 45 37 M20 42 Q32 39 44 42'],
    k: ['M15 51 L20 41 Q0 13 24 21 L29 25 V15 H23 V10 H29 V4 H35 V10 H41 V15 H35 V25 L40 21 Q64 13 44 41 L49 51Z','M20 41 Q32 36 44 41 M19 46 Q32 41 45 46 M32 24 V34']
  };
  function token(node, code, glyph) {
    const ns = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(ns,'svg');
    svg.setAttribute('viewBox','0 0 64 64');
    node.setAttribute('aria-hidden','true'); // Square button already has its name.
    const [body,trim,feature] = shapes[code.toLowerCase()];
    function path(d, style) {
      const item = document.createElementNS(ns,'path');
      item.setAttribute('d', d);
      item.setAttribute('class', style);
      svg.append(item);
    }
    path(body,'body');
    path('M15 50 H49 Q53 50 53 57 H11 Q11 50 15 50Z','base');
    path(trim,'detail trim');
    if (feature) path(feature,'detail');
    const label = document.createElement('span');
    label.className = 'glyph';
    label.textContent = glyph;
    node.append(svg,label);
  }
  const board = document.getElementById('chess-board');
  for (const key of ['palette','set']) {
    const select = document.getElementById('chess-'+key);
    const storage = 'lightlabs.chess.'+key;
    try {
      const previous = localStorage.getItem(storage);
      if ([...select.options].some(o=>o.value===previous)) select.value = previous;
    } catch { /* Storage may be blocked in a private browser. */ }
    board.dataset[key] = select.value;
    select.addEventListener('change', () => {
      board.dataset[key] = select.value;
      try { localStorage.setItem(storage,select.value); } catch { /* Session only. */ }
    });
  }
  return {token};
})();
