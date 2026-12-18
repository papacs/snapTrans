const header = document.querySelector('[data-header]');
const nav = document.querySelector('[data-nav]');
const toggle = document.querySelector('[data-nav-toggle]');

const updateHeader = () => header?.classList.toggle('scrolled', window.scrollY > 12);
updateHeader();
window.addEventListener('scroll', updateHeader, { passive: true });

toggle?.addEventListener('click', () => {
  const open = nav?.classList.toggle('open') ?? false;
  toggle.setAttribute('aria-expanded', String(open));
});

nav?.querySelectorAll('a').forEach((link) => link.addEventListener('click', () => {
  nav.classList.remove('open');
  toggle?.setAttribute('aria-expanded', 'false');
}));

document.querySelectorAll('[data-year]').forEach((node) => {
  node.textContent = String(new Date().getFullYear());
});

document.addEventListener('keydown', (event) => {
  if (event.key === 'Escape' && nav?.classList.contains('open')) {
    nav.classList.remove('open');
    toggle.setAttribute('aria-expanded', 'false');
    toggle.focus();
  }
});

const compare = document.querySelector('[data-compare]');
if (compare) {
  const original = document.querySelector('[data-original]');
  const translation = document.querySelector('[data-translation]');
  const showOriginal = (active) => {
    original.hidden = !active;
    translation.hidden = active;
    compare.setAttribute('aria-pressed', String(active));
  };
  const restore = () => showOriginal(false);

  compare.hidden = false;
  compare.addEventListener('pointerdown', (event) => {
    if (event.button !== 0 || !event.isPrimary) return;
    compare.setPointerCapture(event.pointerId);
    showOriginal(true);
  });
  for (const type of ['pointerup', 'pointercancel', 'lostpointercapture', 'blur']) {
    compare.addEventListener(type, restore);
  }
  compare.addEventListener('keydown', (event) => {
    if (event.key === ' ' || event.key === 'Enter') {
      event.preventDefault();
      showOriginal(true);
    }
    if (event.key === 'Escape') restore();
  });
  compare.addEventListener('keyup', (event) => {
    if (event.key === ' ' || event.key === 'Enter') restore();
  });
  // Assistive technologies may activate the button without a pointer or key event.
  compare.addEventListener('click', (event) => {
    if (event.detail === 0) showOriginal(original.hidden);
  });
  window.addEventListener('blur', restore);
  document.addEventListener('visibilitychange', restore);
}
