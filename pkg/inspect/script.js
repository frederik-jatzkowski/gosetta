document.addEventListener("keydown", (event) => {
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
  const link = { ArrowLeft: "previous", ArrowRight: "next" }[event.key];
  document.getElementById(link)?.click();
});
document.querySelector(".steps [aria-current]")?.scrollIntoView({ block: "nearest" });
document.getElementById("mark")?.scrollIntoView({ block: "center" });

// Keep the position in the tree when only the marked source changes.
const main = document.querySelector("main");
const params = new URLSearchParams(location.search);
params.delete("mark");
params.delete("line");
const place = location.pathname + "?" + params;
if (sessionStorage.getItem("place") === place) main.scrollTop = sessionStorage.getItem("top");
addEventListener("pagehide", () => {
  sessionStorage.setItem("place", place);
  sessionStorage.setItem("top", main.scrollTop);
});
