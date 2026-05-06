/* ═══════════════════════════════════════════════════════════
   Belize Holidays API · Dashboard Script
   ═══════════════════════════════════════════════════════════ */

'use strict';

const BASE = '';  

/* Endpoint definitions*/
const ENDPOINTS = [
  {
    path: '/api/holidays/today-check',
    desc: 'Is today a public holiday? Returns a boolean, the holiday object (if any), and a contextual message.',
  },
  {
    path: '/api/holidays/next',
    desc: 'The next upcoming holiday from today — includes the number of calendar days away.',
  },
  {
    path: '/api/holidays/this-month',
    desc: 'All holidays occurring in the current calendar month.',
  },
  {
    path: '/api/holidays/next-month',
    desc: 'All holidays occurring in the month after the current one.',
  },
  {
    path: '/api/holidays/year/2026',
    desc: 'All 14 official holidays for a specific year (only 2026 is in the database).',
  },
  {
    path: '/api/holidays/occasions',
    desc: 'Ordered list of every holiday occasion name for 2026.',
  },
  {
    path: '/api/holidays/dates',
    desc: 'Ordered list of every holiday date ("Month Day Year") for 2026.',
  },
  {
    path: '/api/holidays/days',
    desc: 'Ordered list of the weekday name for every 2026 holiday.',
  },
];

/* Helpers */

function $(id) { return document.getElementById(id); }

async function fetchJSON(path) {
  const res = await fetch(BASE + path);
  return res.json();
}

/** Render an ordered list of holiday rows into a container element. */
function renderHolidayRows(containerId, holidays) {
  const el = $(containerId);
  if (!holidays || holidays.length === 0) {
    el.innerHTML = '<div class="empty-state">No holidays this period 🌴</div>';
    return;
  }
  el.innerHTML = holidays.map(h => `
    <div class="h-row">
      <div class="h-dot"></div>
      <div class="h-date">${h.date}</div>
      <div class="h-name">${h.occasion}</div>
      <div class="h-day">${h.day}</div>
    </div>
  `).join('');
}

/** Render an array of strings as pill badges into a container element. */
function renderPills(containerId, items) {
  const el = $(containerId);
  if (!items || items.length === 0) {
    el.innerHTML = '<span class="txt-muted">None found.</span>';
    return;
  }
  el.innerHTML = items.map(s => `<span class="pill">${s}</span>`).join('');
}

/* ── Modal ──────────────────────────────────────────────────── */

const overlay   = $('modalOverlay');
const modalEp   = $('modalEp');
const modalPre  = $('modalPre');

$('modalClose').addEventListener('click', closeModal);
overlay.addEventListener('click', e => { if (e.target === overlay) closeModal(); });
document.addEventListener('keydown', e => { if (e.key === 'Escape') closeModal(); });

function openModal(path) {
  modalEp.textContent  = `GET ${path}`;
  modalPre.innerHTML   = '<span class="txt-muted">Fetching…</span>';
  overlay.classList.add('open');

  fetchJSON(path)
    .then(data  => { modalPre.textContent = JSON.stringify(data, null, 2); })
    .catch(err  => { modalPre.innerHTML   = `<span class="txt-error">Error: ${err.message}</span>`; });
}

function closeModal() { overlay.classList.remove('open'); }

/* ── Build endpoint explorer ────────────────────────────────── */

function buildExplorer() {
  const list = $('endpointList');
  ENDPOINTS.forEach(ep => {
    const row = document.createElement('div');
    row.className = 'ep-row';
    row.innerHTML = `
      <span class="ep-method">GET</span>
      <div>
        <div class="ep-path">${ep.path}</div>
        <div class="ep-desc">${ep.desc}</div>
      </div>
      <button class="ep-try" data-path="${ep.path}">Try it →</button>
    `;
    list.appendChild(row);
  });

  list.addEventListener('click', e => {
    const btn = e.target.closest('.ep-try');
    if (btn) openModal(btn.dataset.path);
  });
}

/* ── Dashboard data loaders ─────────────────────────────────── */

async function loadToday() {
  // Set date badge from browser clock (always readable, even if API is slow)
  const now = new Date();
  $('todayDateBadge').textContent = now.toLocaleDateString('en-US', {
    weekday: 'long', year: 'numeric', month: 'long', day: 'numeric',
  });

  try {
    const data = await fetchJSON('/api/holidays/today-check');
    $('todayMsg').textContent = data.message;
    if (data.is_holiday) {
      $('todayMsg').classList.add('today-holiday');
    }
  } catch (_) {
    $('todayMsg').textContent = 'Could not reach API — is the server running?';
  }
}

async function loadNext() {
  try {
    const data = await fetchJSON('/api/holidays/next');
    if (data.next_holiday) {
      $('nextDays').textContent = data.days_away;
      $('nextName').textContent = data.next_holiday.occasion;
      $('nextDate').textContent =
        `${data.next_holiday.day}, ${data.next_holiday.date} ${data.next_holiday.year}`;
    } else {
      $('nextDays').textContent = '—';
      $('nextName').textContent = data.message || 'No more holidays this year.';
      $('nextDate').textContent = '';
    }
  } catch (_) {}
}

async function loadThisMonth() {
  try {
    const data = await fetchJSON('/api/holidays/this-month');
    $('thisMonthLabel').textContent = `${data.month} ${data.year}`;
    renderHolidayRows('thisMonthList', data.holidays);
  } catch (_) {}
}

async function loadNextMonth() {
  try {
    const data = await fetchJSON('/api/holidays/next-month');
    $('nextMonthLabel').textContent = `${data.month} ${data.year}`;
    renderHolidayRows('nextMonthList', data.holidays);
  } catch (_) {}
}

async function loadOccasions() {
  try {
    const data = await fetchJSON('/api/holidays/occasions');
    renderPills('occasionList', data.items);
  } catch (_) {}
}

async function loadDays() {
  try {
    const data = await fetchJSON('/api/holidays/days');
    // Deduplicate weekday names for a cleaner display
    const unique = [...new Set(data.items)];
    renderPills('dayList', unique);
  } catch (_) {}
}

/* ── Boot ───────────────────────────────────────────────────── */

buildExplorer();
loadToday();
loadNext();
loadThisMonth();
loadNextMonth();
loadOccasions();
loadDays();