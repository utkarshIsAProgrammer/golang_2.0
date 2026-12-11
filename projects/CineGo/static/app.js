const movieInput = document.querySelector('#movie-id');
const userInput = document.querySelector('#user-id');
const seatMap = document.querySelector('#seat-map');
const statusLine = document.querySelector('#status');
const bookingPanel = document.querySelector('#my-booking');
const holdInfo = document.querySelector('#hold-info');
const confirmButton = document.querySelector('#confirm');
const releaseButton = document.querySelector('#release');

let bookings = [];
let myHold = null;

async function api(path, options = {}) {
  const response = await fetch(path, {
    ...options,
    headers: { 'Content-Type': 'application/json', ...options.headers },
  });
  const result = response.status === 204 ? null : await response.json();
  if (!response.ok) throw new Error(result?.error || `Request failed (${response.status})`);
  return result;
}

function getMyHold() {
  return bookings.find(b => b.user_id === userInput.value.trim() && b.status === 'held') || null;
}

function drawSeats() {
  seatMap.replaceChildren();
  const currentUser = userInput.value.trim();
  myHold = getMyHold();

  for (const rowName of ['A', 'B', 'C']) {
    const row = document.createElement('div');
    row.className = 'row';
    const label = document.createElement('span');
    label.className = 'row-name';
    label.textContent = rowName;
    row.append(label);

    for (let number = 1; number <= 8; number++) {
      const seatId = `${rowName}${number}`;
      const booking = bookings.find(b => b.seat_id === seatId);
      const mine = booking && booking.user_id === currentUser && booking.status === 'held';
      const button = document.createElement('button');
      button.type = 'button';
      button.className = `seat ${mine ? 'mine' : booking ? booking.status : ''}`;
      button.textContent = booking ? `${seatId} (${mine ? 'yours' : booking.status})` : seatId;
      button.disabled = Boolean(booking && !mine);
      button.addEventListener('click', () => mine ? confirmHold(booking) : takeSeat(seatId));
      row.append(button);
    }
    seatMap.append(row);
  }

  bookingPanel.hidden = !myHold;
  if (myHold) {
    confirmButton.disabled = false;
    holdInfo.textContent = `Seat ${myHold.seat_id} is held for you. Time remaining: ${timeLeft(myHold.expires_at)}.`;
  }
}

function timeLeft(expiresAt) {
  const seconds = Math.max(0, Math.ceil((new Date(expiresAt).getTime() - Date.now()) / 1000));
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
}

async function refresh() {
  const movie = movieInput.value.trim();
  if (!movie) {
    statusLine.textContent = 'Enter a Movie ID.';
    return;
  }
  try {
    // The API returns [] when a movie has no bookings yet.
    bookings = (await api(`/v1/movies/${encodeURIComponent(movie)}/bookings`)) || [];
    drawSeats();
    statusLine.textContent = `Updated ${new Date().toLocaleTimeString()}. Other users’ holds appear within about 1 second.`;
  } catch (error) {
    statusLine.textContent = `Could not load seats: ${error.message}`;
  }
}

async function takeSeat(seatId) {
  try {
    const result = await api('/v1/bookings', {
      method: 'POST',
      body: JSON.stringify({ movie_id: movieInput.value.trim(), seat_id: seatId, user_id: userInput.value.trim() }),
    });
    statusLine.textContent = `${seatId} held. It will expire in 2 minutes unless confirmed.`;
    await refresh();
    myHold = result;
    drawSeats();
  } catch (error) {
    statusLine.textContent = `Could not hold ${seatId}: ${error.message}. Another user may have got it first.`;
    await refresh();
  }
}

async function confirmHold(booking = myHold) {
  if (!booking) return;
  try {
    await api(`/v1/bookings/${encodeURIComponent(booking.id)}/confirm`, {
      method: 'POST',
      body: JSON.stringify({ user_id: userInput.value.trim() }),
    });
    statusLine.textContent = `Seat ${booking.seat_id} confirmed. It is now booked permanently.`;
    await refresh();
  } catch (error) {
    statusLine.textContent = `Could not confirm: ${error.message}`;
    await refresh();
  }
}

async function releaseHold() {
  if (!myHold) return;
  try {
    await api(`/v1/bookings/${encodeURIComponent(myHold.id)}?user_id=${encodeURIComponent(userInput.value.trim())}`, { method: 'DELETE' });
    statusLine.textContent = `Seat ${myHold.seat_id} released.`;
    await refresh();
  } catch (error) {
    statusLine.textContent = `Could not release: ${error.message}`;
  }
}

confirmButton.addEventListener('click', () => confirmHold());
releaseButton.addEventListener('click', releaseHold);
movieInput.addEventListener('change', refresh);
userInput.addEventListener('input', drawSeats);

refresh();
setInterval(refresh, 1000);
setInterval(() => { if (myHold) drawSeats(); }, 250);
