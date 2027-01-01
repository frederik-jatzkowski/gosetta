document.addEventListener("keydown", (event) => {
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
  const link = { ArrowLeft: "previous", ArrowRight: "next" }[event.key];
  document.getElementById(link)?.click();
});
document.querySelector(".steps [aria-current]")?.scrollIntoView({ block: "nearest" });

// Each tree and the source scroll on their own, except on a narrow screen.
const aside = document.querySelector("aside");
const sections = [...document.querySelectorAll("main section")];
const narrow = sections.length !== 0 && getComputedStyle(sections[0]).overflowY !== "auto";

// Keep the position in a tree when only the selection changes, and that in the
// source always.
const params = new URLSearchParams(location.search);
const lines = params.get("line") ?? "";
params.delete("mark");
params.delete("line");
const place = location.pathname + "?" + params;
const last = JSON.parse(sessionStorage.getItem("scroll") ?? "{}");
const stays = last.place === place;
if (stays) {
  sections.forEach((section, i) => { section.scrollTop = last.trees[i] ?? 0; });
  if (narrow) scrollTo(0, last.page);
}
if (aside && last.lines === lines) aside.scrollTop = last.source;

// reveal scrolls to the first node unless one is visible.
const reveal = (box, nodes) => {
  if (nodes.length === 0) return;
  const area = narrow ? { top: 0, bottom: innerHeight } : box.getBoundingClientRect();
  const isVisible = (node) => {
    const { top, bottom } = node.getBoundingClientRect();
    return top >= area.top && bottom <= area.bottom;
  };
  if (nodes.some(isVisible)) return;
  (narrow ? window : box).scrollBy(0, nodes[0].getBoundingClientRect().top - (area.top + area.bottom) / 2);
};
// A link to a part of a tree shows the start of that part.
const part = stays ? null : document.getElementById(params.get("tree"));
if (narrow) {
  if (part) part.scrollIntoView();
  else reveal(window, [...document.querySelectorAll("main .selected")]);
} else {
  for (const section of sections) {
    if (section !== part) reveal(section, [...section.querySelectorAll(".selected")]);
  }
  if (aside) reveal(aside, [...aside.querySelectorAll("pre mark")]);
}
addEventListener("pagehide", () => {
  const trees = sections.map((section) => section.scrollTop);
  sessionStorage.setItem("scroll", JSON.stringify({ place, trees, page: scrollY, lines, source: aside?.scrollTop ?? 0 }));
});
