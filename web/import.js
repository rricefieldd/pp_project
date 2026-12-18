"use strict";

const artRoles = {
  player_idle: "Герой · 4 позы",
  player_down: "Герой ↓",
  player_left: "Герой ←",
  player_up: "Герой ↑",
  player_right: "Герой →",
  enemy: "Враг",
  bomb: "Бомба и фитиль",
  explosion: "Отдельный взрыв",
  coin: "Монета",
  floor: "Пол",
  wall: "Нижняя стена",
  corner: "Левый нижний угол",
  breakable: "Разрушаемая стена",
};
function detectRole(filename, width) {
  const stem = filename
    .toLowerCase()
    .replace(/\.png$/, "")
    .replace(/^\d{12,}-/, "")
    .replace(/[ -]+/g, "_");
  if (Object.hasOwn(artRoles, stem)) return stem;
  for (const [pattern, name] of [
    [/угол/, "corner"],
    [/неруш|неразруш|несокруш/, "wall"],
    [/взрыв.*стен|стен.*взрыв|кирпич|разруш|забор|brick/, "breakable"],
    [/бомб/, "bomb"],
    [/взрыв|огонь|blast/, "explosion"],
    [/монет|коин/, "coin"],
    [/враг|монстр/, "enemy"],
    [/стен/, "wall"],
    [/пуст|пол/, "floor"],
    [/вниз|впер[её]д|down/, "player_down"],
    [/вверх|назад|up/, "player_up"],
    [/лев|left/, "player_left"],
    [/прав|right/, "player_right"],
    [/игрок|герой|idle/, "player_idle"],
  ])
    if (pattern.test(stem)) return name;
  if (width === 192 || width === 208) return "bomb";
  if (/^_+$/.test(stem)) {
    if (width === 48 && stem.length === 4) return "enemy";
    if (width === 48 && stem.length === 6) return "breakable";
    if (width === 64 && stem.length === 5) return "player_idle";
    if (width === 64 && stem.length === 16) return "player_up";
    if (width === 64 && stem.length === 17) return "player_right";
    if (width === 96 && stem.length === 4) return "coin";
    if (width === 16 && stem.length === 7) return "floor";
    if (width === 16 && stem.length === 5) return "wall";
    if (width === 16 && stem.length === 10) return "corner";
  }
  return "";
}
async function decodeSheet(url) {
  if (typeof url !== "string" || !url.startsWith("data:image/png;base64,"))
    throw Error("Нужен PNG");
  const img = new Image();
  img.src = url;
  await img.decode();
  if (
    img.naturalHeight !== 16 ||
    img.naturalWidth % 16 !== 0 ||
    !img.naturalWidth
  )
    throw Error("Нужна полоса из кадров 16×16");
  return img;
}
let activeArt = {};
async function loadSprites(custom) {
  activeArt = custom || {};
  const next = {};
  await Promise.all(
    Object.keys(artRoles).map(async (name) => {
      for (const src of [custom?.[name], window.assets[name]]) {
        if (!src) continue;
        try {
          next[name] = await decodeSheet(src);
          return;
        } catch {
          console.warn("Ошибка спрайта", name);
        }
      }
    }),
  );
  // A partial set of original walk strips can also serve as idle frames.
  const source = { ...window.assets, ...custom };
  if (
    !source.player_idle &&
    ["left", "right", "up", "down"].some((d) => source["player_" + d])
  )
    delete next.player_idle;
  for (const name of ["player_left", "player_right"]) {
    if (source[name]) continue;
    const other = name === "player_left" ? "player_right" : "player_left";
    if (source[other]) delete next[name];
  }
  for (const name of Object.keys(sheets)) delete sheets[name];
  Object.assign(sheets, next);
  icon("#coin", sheets.coin ? "coin" : "gold");
  icon("#enemy", sheets.enemy ? "enemy" : "foe");
  icon("#drop canvas", "bomb");
}
