"use strict";

// Match each pose to the first frame of the corresponding walk strip.
const facing = { down: 0, right: 1, up: 2, left: 3 };
const strides = new Map();
let sceneTime = 0,
  paintedAt = 0;

function advanceSprites(before, after) {
  if (!before) strides.clear();
  for (const actor of [after.Hero, ...after.Enemies]) {
    const prev = actor.ID
      ? before?.Enemies.find((e) => e.ID === actor.ID)
      : before?.Hero;
    if (!prev || (prev.X === actor.X && prev.Y === actor.Y)) continue;
    const previous = strides.get(actor.ID);
    const continuing =
      previous &&
      previous.dir === actor.Dir &&
      sceneTime - previous.start < (actor.ID ? 640 : 180);
    strides.set(actor.ID, {
      x: prev.X,
      y: prev.Y,
      dir: actor.Dir,
      start: sceneTime,
      cycle: continuing ? previous.cycle : sceneTime,
    });
  }
}
function actorPose(actor) {
  const step = strides.get(actor.ID),
    hero = actor.ID === 0;
  const age = step ? sceneTime - step.start : Infinity;
  const active = step && step.dir === actor.Dir && age < (hero ? 165 : 530);
  const fraction = Math.min(1, age / (hero ? 95 : 215));
  const X = age < Infinity ? step.x + (actor.X - step.x) * fraction : actor.X;
  const Y = age < Infinity ? step.y + (actor.Y - step.y) * fraction : actor.Y;
  let key = hero ? "player_" + actor.Dir : "enemy";
  let flip = false;
  let frame = active
    ? Math.floor((sceneTime - step.cycle) / (hero ? 105 : 155))
    : 0;
  if (
    hero &&
    active &&
    !sheets[key] &&
    (actor.Dir === "left" || actor.Dir === "right")
  ) {
    const other = actor.Dir === "left" ? "player_right" : "player_left";
    if (sheets[other]) {
      key = other;
      flip = true;
    }
  }
  if (hero && sheets.player_idle && (!active || !sheets[key])) {
    key = "player_idle";
    frame = facing[actor.Dir] ?? 0;
  } else if (
    hero &&
    !sheets[key] &&
    (actor.Dir === "right" || actor.Dir === "left")
  ) {
    key = "player_" + (actor.Dir === "left" ? "right" : "left");
    flip = true;
  }
  if (!sheets[key]) flip = actor.Dir === "left";
  return { x: Math.round(X * 40), y: Math.round(Y * 40), key, frame, flip };
}
function combinedBomb() {
  const count = sheets.bomb?.width / 16;
  return !sheets.explosion && (count === 12 || count === 13);
}
function bombFrame(left) {
  const count = combinedBomb() ? 7 : (sheets.bomb?.width || 16) / 16;
  return Math.max(
    0,
    Math.min(count - 1, Math.floor(((18 - left) * count) / 18)),
  );
}
const blastDuration = 320;
function blastPose(age) {
  const combined = combinedBomb();
  const count = combined
    ? sheets.bomb.width / 16 - 7
    : (sheets.explosion?.width || 16) / 16;
  const k = Math.max(
    0,
    Math.min(count - 1, Math.floor((age * count) / blastDuration)),
  );
  return {
    key: combined ? "bomb" : "explosion",
    frame: k + (combined ? 7 : 0),
  };
}
// Tile zero is the intact fence. Play the other frames once, after the flash.
function rubbleFrame(age) {
  const count = (sheets.breakable?.width || 16) / 16;
  const frame = 1 + Math.floor((age - blastDuration) / 95);
  return frame >= 1 && frame < count ? frame : 0;
}
function collectRubble(before, after, start) {
  const found = [];
  if (!before || !after.Fire.length) return found;
  for (let y = 0; y < before.Rows.length; y++) {
    for (let x = 0; x < before.Rows[y].length; x++) {
      if (before.Rows[y][x] === "+" && after.Rows[y][x] === ".")
        found.push({ x, y, start });
    }
  }
  return found;
}

// Clockwise quarter turns in Canvas. Source tiles face down and down-left.
function wallPose(x, y, cols, rows) {
  const left = x === 0, right = x === cols - 1;
  const top = y === 0, bottom = y === rows - 1;
  if ((left || right) && (top || bottom)) {
    const turns = left ? (bottom ? 0 : 1) : (top ? 2 : 3);
    return { key: "corner", turns };
  }
  // Internal pillars have no perimeter direction.
  return { key: "wall", turns: left ? 1 : top ? 2 : right ? 3 : 0 };
}
