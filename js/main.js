function createSmokeEffect(container, count) {
  const particles = document.createDocumentFragment();

  for (let index = 0; index < count; index += 1) {
    const particle = document.createElement('div');
    particle.classList.add('smoke-particle');
    particle.classList.toggle('smoke-white', index % 2 === 0);

    const size = Math.random() * 260 + 140;
    particle.style.width = `${size}px`;
    particle.style.height = `${size}px`;
    particle.style.left = `${Math.random() * 100}%`;
    particle.style.animationDuration = `${Math.random() * 12 + 12}s`;
    particle.style.animationDelay = `${Math.random() * -20}s`;
    particles.append(particle);
  }

  container.append(particles);
}

createSmokeEffect(document.getElementById('hero-smoke'), 12);
createSmokeEffect(document.getElementById('shisha-smoke'), 8);

const mobileMenuButton = document.getElementById('mobile-menu-btn');
const mobileMenu = document.getElementById('mobile-menu');

function setMobileMenuOpen(open) {
  mobileMenu.classList.toggle('hidden', !open);
  mobileMenuButton.setAttribute('aria-expanded', String(open));
}

mobileMenuButton.addEventListener('click', () => {
  setMobileMenuOpen(mobileMenuButton.getAttribute('aria-expanded') === 'false');
});

for (const link of mobileMenu.querySelectorAll('a')) {
  link.addEventListener('click', () => setMobileMenuOpen(false));
}

const menuButtons = document.querySelectorAll('#menu-switcher button');
for (const button of menuButtons) {
  button.addEventListener('click', () => {
    for (const menuButton of menuButtons) {
      const active = menuButton === button;
      const panel = document.getElementById(
        menuButton.getAttribute('aria-controls'),
      );
      menuButton.setAttribute('aria-pressed', String(active));
      panel.classList.toggle('hidden', !active);
      panel.classList.toggle('grid', active);
    }
  });
}

const reservationModal = document.getElementById('reservation-modal');
const modalNote = document.getElementById('modal-note-input');

for (const button of document.querySelectorAll('[data-open-reservation]')) {
  button.addEventListener('click', () => {
    const note = button.dataset.openReservation;
    if (note) {
      modalNote.value = note;
    }
    reservationModal.showModal();
  });
}

document
  .querySelector('[data-close-reservation]')
  .addEventListener('click', () => {
    reservationModal.close();
  });

const today = new Date();
const year = today.getFullYear();
const month = String(today.getMonth() + 1).padStart(2, '0');
const day = String(today.getDate()).padStart(2, '0');
const dateValue = `${year}-${month}-${day}`;

for (const input of document.querySelectorAll('input[type="date"]')) {
  input.min = dateValue;
  input.defaultValue = dateValue;
}

const toast = document.getElementById('toast-notification');
let toastTimeout;

function setToastVisible(visible) {
  toast.classList.toggle('hidden', !visible);
  toast.classList.toggle('flex', visible);
}

for (const form of document.querySelectorAll(
  '#inline-reservation-form, #modal-reservation-form',
)) {
  form.addEventListener('submit', (event) => {
    event.preventDefault();
    form.reset();

    if (reservationModal.contains(form)) {
      reservationModal.close();
    }

    setToastVisible(true);
    clearTimeout(toastTimeout);
    toastTimeout = setTimeout(() => setToastVisible(false), 5000);
  });
}
