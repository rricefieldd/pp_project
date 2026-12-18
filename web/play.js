"use strict";
const offline = !!window.boot,
  board = el("board"),
  g = ctx(board);
let world,
  levels = [],
  level = 1,
  session,
  seq = 0,
  mode = "loading",
  running = false,
  epoch = 0,
  busy = false;
let held = [],
  tap = "",
  bomb = false,
  audio,
  last = 0,
  fx = [],
  fire = [],
  rubble = [],
  flash = 0,
  shake = 0;
function read(k, d) {
  try {
    return JSON.parse(localStorage.getItem("vz-" + k)) ?? d;
  } catch {
    return d;
  }
}
function save(k, v) {
  try {
    localStorage.setItem("vz-" + k, JSON.stringify(v));
  } catch {}
}
let player = read("name", "Игрок" + (100 + Math.floor(Math.random() * 900)));
const pad = (n, l = 2) => String(n).padStart(l, "0");
function label() {
  el("player").textContent = "✎ " + player;
}
label();
function unlock() {
  if (!audio && window.AudioContext) audio = new AudioContext();
  if (audio?.state === "suspended") audio.resume();
}
function tone(freq, end, len, type = "square", vol = 0.035) {
  if (!audio) return;
  const t = audio.currentTime,
    o = audio.createOscillator(),
    v = audio.createGain();
  o.type = type;
  o.frequency.value = freq;
  o.frequency.exponentialRampToValueAtTime(end, t + len);
  v.gain.value = vol;
  v.gain.exponentialRampToValueAtTime(0.0001, t + len);
  o.connect(v).connect(audio.destination);
  o.start();
  o.stop(t + len);
}
function burst(p, color, count = 9) {
  for (let i = 0; i < count; i++)
    fx.push({
      x: p.X * 40 + 20,
      y: p.Y * 40 + 18,
      vx: Math.random() * 5 - 2.5,
      vy: Math.random() * -5,
      c: color,
      t: 18,
    });
}
function update(w) {
  advanceSprites(world, w);
  if (world && w.Tick > world.Tick) {
    if (w.Score > world.Score) {
      tone(680, 1500, 0.18);
      burst(w.Hero, gold);
    }
    if (w.Lives < world.Lives) {
      flash = 12;
      tone(400, 60, 0.5);
    }
    if (w.Bombs.length > world.Bombs.length) tone(230, 110, 0.12);
    if (w.Fire.length) {
      rubble.push(...collectRubble(world, w, sceneTime));
      const unique = new Map(w.Fire.map((p) => [p.Y * 15 + p.X, p]));
      fire.push(
        ...Array.from(unique.values(), (p) => ({ ...p, t: sceneTime })),
      );
      shake = 9;
      tone(125, 20, 0.36, "sawtooth", 0.16);
      unique.forEach((p) => burst(p, "#ff454c", 4));
    }
  }
  world = w;
  el("score").textContent = pad(w.Score, 3);
  el("left").textContent = pad(w.Enemies.length);
  el("num").textContent = pad(level);
  let h = ctx(el("hearts"));
  h.clearRect(0, 0, 48, 16);
  for (let i = 0; i < 3; i++) {
    h.globalAlpha = i < w.Lives ? 1 : 0.2;
    draw(h, "love", i * 16, 0);
  }
  if (w.Status !== "playing") {
    if (offline) {
      let list = read("scores", {});
      list[player] = Math.max(Number(list[player]) || 0, w.Score);
      save("scores", list);
    }
    endScreen();
  }
}
function render(now) {
  requestAnimationFrame(render);
  const delta = Math.min(60, Math.max(0, now - paintedAt));
  paintedAt = now;
  if (!world || (mode !== "play" && mode !== "end")) return;
  sceneTime += delta;
  const t = sceneTime;
  const w = world,
    f = Math.floor(t / 150);
  g.save();
  g.fillStyle = "#241e39";
  g.fillRect(0, 0, 600, 600);
  if (shake > 0) {
    g.translate(
      Math.round((Math.random() - 0.5) * shake),
      Math.round((Math.random() - 0.5) * shake),
    );
    shake--;
  }
  w.Rows.forEach((row, y) =>
    [...row].forEach((a, x) => {
      const X = x * 40,
        Y = y * 40;
      draw(
        g,
        "floor",
        X,
        Y,
        40,
        0,
        "grass" + (((x + y) % 2) + ((x * 7 + y * 13) % 5 < 2 ? 2 : 0)),
      );
      if (a === "#") {
        const { key, turns } = wallPose(x, y, row.length, w.Rows.length);
        const tile = key === "corner" && !sheets.corner ? "wall" : key;
        const fallback = key === "corner" ? "stone1" : "stone0";
        if (turns) {
          g.save();
          g.translate(X + 20, Y + 20);
          g.rotate((turns * Math.PI) / 2);
          draw(g, tile, -20, -20, 40, 0, fallback);
          g.restore();
        } else {
          draw(g, tile, X, Y, 40, 0, fallback);
        }
      }
      if (a === "+") draw(g, "breakable", X, Y, 40, 0, "brick");
      if (!sheets.floor && a === "." && w.Rows[y - 1]?.[x] !== ".")
        box(g, X, Y, 40, 5, "#21394942");
    }),
  );
  // The original final frame clears the tile. Draw it below all moving objects.
  fire = fire.filter((p) => t - p.t < blastDuration);
  for (const p of fire) {
    const pose = blastPose(t - p.t);
    if (pose.key === "bomb" && pose.frame === 12 && !activeArt.floor)
      draw(g, pose.key, p.X * 40, p.Y * 40, 40, pose.frame);
  }
  rubble = rubble.filter(
    (p) =>
      t - p.start <
      blastDuration + 95 * ((sheets.breakable?.width || 16) / 16 - 1),
  );
  for (const p of rubble) {
    const frame = rubbleFrame(t - p.start);
    if (frame) draw(g, "breakable", p.x * 40, p.y * 40, 40, frame);
  }
  for (const p of w.Coins) {
    let x = p.X * 40,
      y = p.Y * 40,
      phase = t / 340 + p.X + p.Y;
    if (sheets.coin) {
      draw(g, "coin", x, y, 40, (f + p.X + p.Y) % (sheets.coin.width / 16));
      continue;
    }
    box(g, x + 10, y + 32, 20, 4, "#21564072");
    let width = Math.round(26 + 9 * Math.cos(phase));
    g.drawImage(
      sprites.gold,
      0,
      0,
      16,
      16,
      x + Math.round((40 - width) / 2),
      y + Math.round(2 * Math.sin(phase)),
      width,
      37,
    );
    if ((f + p.X) % 13 === 1) {
      box(g, x + 30, y + 1, 3, 10, white);
      box(g, x + 27, y + 4, 9, 3, white);
    }
  }
  for (const b of w.Bombs) {
    draw(g, "bomb", b.X * 40, b.Y * 40, 40, bombFrame(b.Left));
    if (!sheets.bomb && b.Left < 6 && Math.floor(t / 70) % 2)
      box(g, b.X * 40 + 14, b.Y * 40 + 18, 11, 11, red);
  }
  for (const a of [...w.Enemies, w.Hero]) {
    const hero = !a.ID;
    const { x, y, key, frame, flip } = actorPose(a);
    if (sheets.floor && !activeArt.floor) box(g, x - 2, y - 2, 44, 44, "#000");
    else if (!sheets.floor) box(g, x + 4, y + 33, 32, 5, "#16263861");
    if (hero && w.Shield && f % 2) g.globalAlpha = 0.48;
    draw(g, key, x, y, 40, frame, hero ? "hero" : "foe", flip);
    g.globalAlpha = 1;
    if (hero && !running && mode === "play") {
      let dy = Math.floor(Math.sin(t / 180) * 2);
      for (let i = 0; i < 3; i++)
        box(g, x + 9 + i * 3, y - 13 + dy + i * 3, 22 - i * 6, 4, gold);
    }
  }
  for (const b of w.Bombs) {
    const x = b.X * 40 + 2,
      y = b.Y * 40 - 4;
    box(g, x, y, 36, 6, ink);
    box(
      g,
      x + 1,
      y + 1,
      Math.ceil((34 * b.Left) / 18),
      4,
      b.Left < 6 ? red : gold,
    );
  }
  for (let p of fire) {
    const { key, frame } = blastPose(t - p.t);
    if (key === "bomb" && frame === 12) continue;
    draw(g, key, p.X * 40, p.Y * 40, 40, frame, "fire");
  }
  fx = fx.filter((a) => a.t > 0);
  for (let a of fx) {
    box(g, Math.round(a.x), Math.round(a.y), 5, 5, a.c);
    a.t--;
    a.x += a.vx;
    a.y += a.vy;
    a.vy += 0.32;
  }
  if (flash > 0) {
    box(g, 0, 0, 600, 600, "rgba(255,39,40," + flash / 36 + ")");
    flash--;
  }
  g.restore();
}
const shade = el("shade"),
  dialog = el("dialog");
function section(tag, text, cls = "") {
  let e = document.createElement(tag);
  e.className = cls;
  e.textContent = text;
  dialog.append(e);
  return e;
}
function clearInput() {
  held = [];
  tap = "";
  bomb = false;
}
function show(next, title, info) {
  mode = next;
  clearInput();
  shade.hidden = false;
  dialog.replaceChildren();
  section("h2", title);
  if (info) section("p", info);
}
function option(text, action, primary = false) {
  section("button", text, primary ? "primary" : "").onclick = action;
}
function closeMenu() {
  if (world?.Status !== "playing") {
    if (world) endScreen();
    return;
  }
  shade.hidden = true;
  mode = "play";
  last = performance.now();
  document.activeElement?.blur();
}
function pause() {
  if (mode === "play") {
    show(
      "paused",
      "Пауза",
      levels[level - 1].Title + " · Собирай монеты и взорви всех врагов.",
    );
    option("Продолжить", closeMenu, true);
    option("Начать заново", () => start());
    option("Выбрать арену", choose);
  } else if (
    ["paused", "levels", "rank", "name", "reset"].includes(mode)
  )
    closeMenu();
}
function endScreen() {
  const won = world.Status === "won";
  show(
    "end",
    won ? "Победа!" : "Игра окончена",
    "SCORE " + pad(world.Score, 3) + " · " + levels[level - 1].Title,
  );
  if (won && level < levels.length)
    option("Следующий уровень", () => start(level + 1), true);
  option("Сыграть ещё", () => start(), !won || level === levels.length);
  option("Арены", choose);
}
function choose() {
  if (!world) return;
  show("levels", "Арены");
  levels.forEach((a, i) =>
    option(pad(i + 1) + " · " + a.Title, () => start(i + 1), i + 1 === level),
  );
  option("Назад", closeMenu);
}
function restart() {
  if (!world) return;
  if (!running || world.Status !== "playing") {
    start();
    return;
  }
  show("reset", "Начать заново?", "Счёт текущего раунда сбросится.");
  option("Заново", () => start(), true);
  option("Назад", closeMenu);
}
el("player").onclick = () => {
  if (!world) return;
  show("name", "Имя игрока", "Смена имени начнёт новый раунд.");
  let input = section("input", "");
  input.value = player;
  input.maxLength = 16;
  let note = section("p", "1–16 букв, цифр, _ или дефис.");
  const enter = () => {
    let v = input.value.trim();
    if (!/^[а-яёa-z0-9_-]{1,16}$/i.test(v)) {
      note.style.color = "#ff967d";
      return;
    }
    player = v;
    save("name", v);
    label();
    start();
  };
  input.onkeydown = (e) => {
    if (e.key === "Enter") enter();
  };
  option("Играть", enter, true);
  option("Назад", closeMenu);
  input.select();
};
el("ranking").onclick = async () => {
  if (!world) return;
  show(
    "rank",
    "Рекорды",
    offline ? "Лучшие раунды на этом устройстве" : "Лучшие завершённые раунды",
  );
  try {
    let list = offline
      ? Object.entries(read("scores", {}))
          .map(([Member, Score]) => ({ Member, Score }))
          .sort((a, b) => b.Score - a.Score)
          .slice(0, 10)
      : await api("/game/leaderboard");
    if (mode !== "rank") return;
    if (!list.length) section("p", "Сыграй первый раунд до конца.");
    list.forEach((item, i) => {
      let r = section("div", pad(i + 1) + "   " + item.Member, "row");
      let b = document.createElement("b");
      b.textContent = pad(item.Score, 3);
      r.append(b);
    });
  } catch {
    if (mode !== "rank") return;
    section("p", "Рейтинг временно недоступен.");
  }
  option("Назад", closeMenu, true);
};
el("pause").onclick = pause;
el("reset").onclick = restart;
el("level").onclick = choose;
async function api(url, data) {
  const res = await fetch("/api" + url, {
    ...(data
      ? {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(data),
        }
      : {}),
    signal: AbortSignal.timeout(9000),
  });
  if (!res.ok) throw Error(res.status);
  return res.json();
}
function local(...args) {
  return JSON.parse(window.arena(...args));
}
async function start(n = level) {
  const token = ++epoch;
  busy = false;
  mode = "loading";
  clearInput();
  level = n;
  running = false;
  fx = [];
  fire = [];
  rubble = [];
  shake = flash = 0;
  world = null;
  sceneTime = 0;
  try {
    let w;
    if (offline)
      w = local("start", level, Math.floor(Math.random() * 2147483647));
    else {
      await api("/players", { Name: player });
      if (token !== epoch) return;
      let s = await api("/game/start", {
        Name: player,
        Level: levels[n - 1].ID,
      });
      if (token !== epoch) return;
      session = s.ID;
      seq = s.Seq;
      w = s.World;
    }
    save("name", player);
    update(w);
    closeMenu();
  } catch (err) {
    if (token === epoch) errorScreen(err, () => start(n));
  }
}
function errorScreen(err, again) {
  console.error(err);
  show(
    "error",
    "Нет связи",
    offline
      ? "Обнови браузер с поддержкой WebAssembly."
      : "Проверь, что сервисы запущены.",
  );
  option("Повторить", again, true);
}
async function advance() {
  if (mode !== "play" || !running || busy) return;
  let input = { Dir: tap || held.at(-1) || "", Bomb: bomb, Seq: seq + 1 };
  tap = "";
  bomb = false;
  let token = epoch;
  busy = true;
  try {
    let w;
    if (offline) w = local("step", input.Dir, input.Bomb);
    else {
      const s = await api("/game/" + session + "/step", input);
      if (token !== epoch) return;
      seq = s.Seq;
      w = s.World;
    }
    update(w);
  } catch (err) {
    if (token === epoch) errorScreen(err, closeMenu);
  } finally {
    if (token === epoch) busy = false;
  }
}
function move(dir) {
  if (mode !== "play") return;
  unlock();
  running = true;
  if (dir === "bomb") bomb = true;
  else {
    tap = dir;
    held = held.filter((v) => v !== dir);
    held.push(dir);
  }
}
function up(dir) {
  held = held.filter((x) => x !== dir);
}
const keys = {
  ArrowUp: "up",
  ArrowDown: "down",
  ArrowLeft: "left",
  ArrowRight: "right",
  KeyW: "up",
  KeyS: "down",
  KeyA: "left",
  KeyD: "right",
  Space: "bomb",
};
window.addEventListener("keydown", (e) => {
  if (e.code === "Escape") {
    pause();
    return;
  }
  if (e.target.tagName === "INPUT") return;
  if (keys[e.code]) {
    e.preventDefault();
    if (!e.repeat) move(keys[e.code]);
  }
  if (!e.repeat && e.code === "KeyP") pause();
  if (!e.repeat && e.code === "KeyR") restart();
});
window.addEventListener("keyup", (e) => up(keys[e.code]));
for (let b of document.querySelectorAll("#pad button")) {
  let dir = b.dataset.dir || "bomb";
  b.onpointerdown = (e) => {
    e.preventDefault();
    b.setPointerCapture(e.pointerId);
    b.classList.add("pressed");
    move(dir);
  };
  b.onlostpointercapture = () => {
    b.classList.remove("pressed");
    up(dir);
  };
}
window.addEventListener("blur", () => {
  clearInput();
  if (mode === "play" && running) pause();
});
setInterval(() => {
  let now = performance.now();
  if (now - last >= 123 && mode === "play" && running && !busy) {
    last = now;
    advance();
  }
}, 8);
async function bootGame() {
  try {
    await loadSprites(read("art-v2", {}));
    if (offline) await window.boot();
    levels = offline ? local("levels") : await api("/levels");
    await start();
  } catch (err) {
    errorScreen(err, bootGame);
  }
}
requestAnimationFrame(render);
bootGame();
