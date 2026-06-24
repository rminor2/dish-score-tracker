/* Dr. Dish Score Tracker — live demo simulation (front-end only).
   Mirrors the production logic: each "make" is worth 3 points (takeShot),
   and players are ranked on a live leaderboard. Real app is a Go + Postgres API. */

const PLAYERS = [
  { name: "Marcus T.", skill: 0.58 },
  { name: "Jaylen R.", skill: 0.62 },
  { name: "Devin K.", skill: 0.49 },
  { name: "Andre P.", skill: 0.55 },
  { name: "Cole M.", skill: 0.44 },
  { name: "Tyrese W.", skill: 0.64 },
  { name: "Brandon L.", skill: 0.51 },
  { name: "Khalil S.", skill: 0.47 },
].map((p) => ({ ...p, makes: 0, attempts: 0, points: 0 }));

const STATIONS = ["Station 1", "Station 2", "Station 3", "Station 4", "Station 5", "Station 6"];
const machines = STATIONS.map((name, i) => ({
  id: `DD-0${i + 1}`,
  name,
  playerIdx: i % PLAYERS.length,
  shotsThisShooter: 0,
}));

const initial = (n) => n.trim()[0].toUpperCase();
// takeShot: a make is worth 3 points (matches the original Go logic).
const takeShot = (skill) => (Math.random() < skill ? 3 : 0);

let cursor = 0;
let timer = null;
let running = true;

const els = {
  machines: document.getElementById("machines"),
  board: document.getElementById("board"),
  shots: document.getElementById("s-shots"),
  makes: document.getElementById("s-makes"),
  pct: document.getElementById("s-pct"),
  machinesCount: document.getElementById("s-machines"),
  toggle: document.getElementById("toggle-btn"),
  reset: document.getElementById("reset-btn"),
  live: document.getElementById("live-pill"),
};

function renderMachines(flashId, flashType) {
  els.machines.innerHTML = machines
    .map((m) => {
      const p = PLAYERS[m.playerIdx];
      const pct = p.attempts ? Math.round((p.makes / p.attempts) * 100) : 0;
      const cls = m.id === flashId ? ` ${flashType}` : "";
      return `
        <div class="machine${cls}">
          <div class="machine__flash"></div>
          <div class="machine__top">
            <span class="machine__name">${m.name}</span>
            <span class="machine__id">#${m.id}</span>
          </div>
          <div class="machine__shooter">
            <span class="avatar">${initial(p.name)}</span>
            <div>
              <div class="machine__player">${p.name}</div>
              <div class="machine__stat-line">${p.makes}/${p.attempts} makes · ${p.points} pts</div>
            </div>
          </div>
          <div class="machine__pct">${pct}<span style="font-size:1rem;color:var(--muted)">%</span></div>
          <div class="machine__bar"><i style="width:${pct}%"></i></div>
        </div>`;
    })
    .join("");
}

function renderBoard() {
  const ranked = [...PLAYERS].sort((a, b) => b.points - a.points || b.makes - a.makes);
  els.board.innerHTML = ranked
    .map((p, i) => {
      const pct = p.attempts ? Math.round((p.makes / p.attempts) * 100) : 0;
      return `
        <div class="board__row${i === 0 ? " top" : ""}">
          <span class="board__rank">${i + 1}</span>
          <span class="board__name"><span class="avatar" style="width:28px;height:28px;font-size:.78rem">${initial(p.name)}</span>${p.name}</span>
          <span class="board__pts">${p.points} pts</span>
          <span class="board__pct">${pct}%</span>
        </div>`;
    })
    .join("");
}

function renderStats() {
  const shots = PLAYERS.reduce((s, p) => s + p.attempts, 0);
  const makes = PLAYERS.reduce((s, p) => s + p.makes, 0);
  els.shots.textContent = shots;
  els.makes.textContent = makes;
  els.pct.textContent = (shots ? Math.round((makes / shots) * 100) : 0) + "%";
}

function tick() {
  const m = machines[cursor];
  const p = PLAYERS[m.playerIdx];
  const pts = takeShot(p.skill);
  p.attempts += 1;
  p.points += pts;
  if (pts > 0) p.makes += 1;

  m.shotsThisShooter += 1;
  if (m.shotsThisShooter >= 12) {
    m.shotsThisShooter = 0;
    m.playerIdx = (m.playerIdx + machines.length) % PLAYERS.length; // rotate shooter
  }

  renderMachines(m.id, pts > 0 ? "make" : "miss");
  renderBoard();
  renderStats();
  cursor = (cursor + 1) % machines.length;
}

function start() {
  running = true;
  els.toggle.textContent = "Pause session";
  els.live.classList.remove("live--paused");
  els.live.innerHTML = '<span class="live__dot"></span> LIVE';
  timer = setInterval(tick, 520);
}
function pause() {
  running = false;
  els.toggle.textContent = "Resume session";
  els.live.classList.add("live--paused");
  els.live.innerHTML = '<span class="live__dot"></span> PAUSED';
  clearInterval(timer);
}
function reset() {
  PLAYERS.forEach((p) => { p.makes = 0; p.attempts = 0; p.points = 0; });
  machines.forEach((m, i) => { m.playerIdx = i % PLAYERS.length; m.shotsThisShooter = 0; });
  cursor = 0;
  renderMachines();
  renderBoard();
  renderStats();
}

els.toggle.addEventListener("click", () => (running ? pause() : start()));
els.reset.addEventListener("click", reset);

// boot
renderMachines();
renderBoard();
renderStats();
start();
