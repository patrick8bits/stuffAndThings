// Enhance native disclosures. Without JavaScript all groups remain accessible.
(() => {
  const bar = document.getElementById('ll-bar');
  if (!bar) return;
  const menu = bar.querySelector('button');
  const nav = bar.querySelector('nav');
  const groups = [...nav.querySelectorAll('details')];
  const narrow = matchMedia('(max-width: 980px)');
  function closeGroups(except) {
    for (const group of groups) if (group !== except) group.open = false;
  }
  function expand(open) {
    menu.setAttribute('aria-expanded', String(open));
    menu.textContent = open ? 'Close' : 'Menu';
    nav.hidden = narrow.matches && !open;
    if (!open) closeGroups();
  }
  function resize() {
    menu.hidden = !narrow.matches;
    expand(false);
  }
  resize();
  narrow.addEventListener('change', resize);
  menu.addEventListener('click', () => expand(nav.hidden));
  for (const group of groups) {
    group.addEventListener('toggle', () => { if (group.open) closeGroups(group); });
  }
  document.addEventListener('click', event => {
    if (!bar.contains(event.target) || event.target.closest('a')) expand(false);
    else if (!event.target.closest('details')) closeGroups();
  });
  document.addEventListener('focusin', event => {
    if (!bar.contains(event.target)) expand(false);
    else closeGroups(event.target.closest('details'));
  });
  bar.addEventListener('keydown', event => {
    if (event.key !== 'Escape') return;
    const opened = groups.find(group => group.open);
    if (opened) {
      opened.open = false;
      opened.querySelector('summary').focus();
    } else if (narrow.matches && !nav.hidden) {
      expand(false);
      menu.focus();
    }
  });
})();
