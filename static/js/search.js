// Search-as-you-type for the search bar in the nav (templates/base.html).
//
// Without JavaScript the form still works: Enter goes to /search?q=...
// With it, matching posts show up under the bar while you type, fetched as
// JSON from /api/search. Results are built with textContent, never innerHTML,
// so nothing in a post title can turn into HTML on the page.
//
// Keys: Arrow Down/Up move through the results, Escape closes them,
// Enter on the box still opens the full results page.
(function () {
  "use strict";

  const form = document.querySelector(".search-form");
  if (!form) return;
  const input = form.querySelector("input[name=q]");
  const DELAY = 150; // ms to wait after the last key press before searching

  // The dropdown, placed under the bar by CSS (.search-results).
  const panel = document.createElement("div");
  panel.className = "search-results";
  panel.id = "search-results";
  panel.hidden = true;
  form.append(panel);

  // Screen readers announce changes to this, e.g. "3 results".
  const status = document.createElement("p");
  status.className = "visually-hidden";
  status.setAttribute("aria-live", "polite");
  form.append(status);

  input.setAttribute("aria-controls", panel.id);
  input.setAttribute("aria-expanded", "false");

  let timer = 0;
  let controller = null; // cancels a request when a newer one starts

  function open() {
    panel.hidden = false;
    input.setAttribute("aria-expanded", "true");
  }

  function close() {
    panel.hidden = true;
    input.setAttribute("aria-expanded", "false");
  }

  function reset() {
    clearTimeout(timer);
    if (controller) controller.abort();
    panel.replaceChildren();
    status.textContent = "";
    close();
  }

  function el(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text) node.textContent = text;
    return node;
  }

  function render(data) {
    panel.replaceChildren();
    if (data.results.length === 0) {
      panel.append(el("p", "search-empty", "No posts match “" + data.query + "”."));
    } else {
      const list = el("ul");
      for (const r of data.results) {
        const link = el("a");
        link.href = r.url;
        link.append(
          el("span", "search-result-title", r.title + (r.draft ? " (draft)" : "")),
          el("span", "search-result-meta", r.date),
        );
        if (r.summary) link.append(el("span", "search-result-summary", r.summary));
        const item = el("li");
        item.append(link);
        list.append(item);
      }
      panel.append(list);
    }
    // More matches than fit: link to the full results page.
    if (data.total > data.results.length) {
      const all = el("a", "search-all", "See all " + data.total + " results");
      all.href = "/search?q=" + encodeURIComponent(data.query);
      panel.append(all);
    }
    status.textContent = data.total === 1 ? "1 result" : data.total + " results";
    open();
  }

  async function search(q) {
    if (controller) controller.abort();
    controller = new AbortController();
    try {
      const res = await fetch("/api/search?q=" + encodeURIComponent(q), { signal: controller.signal });
      if (!res.ok) throw new Error("search failed: " + res.status);
      const data = await res.json();
      if (input.value.trim() === data.query) render(data); // skip if the box changed meanwhile
    } catch (err) {
      if (err.name !== "AbortError") close(); // Enter still works, so fail quietly
    }
  }

  input.addEventListener("input", () => {
    clearTimeout(timer);
    const q = input.value.trim();
    if (q === "") {
      reset();
      return;
    }
    timer = setTimeout(() => search(q), DELAY);
  });

  // Coming back to the box with results still there shows them again.
  input.addEventListener("focus", () => {
    if (input.value.trim() !== "" && panel.childElementCount > 0) open();
  });

  // The clear (x) button is a reset button.
  form.addEventListener("reset", reset);

  form.addEventListener("keydown", (e) => {
    if (panel.hidden) return;
    const links = Array.from(panel.querySelectorAll("a"));
    const i = links.indexOf(document.activeElement);
    if (e.key === "ArrowDown" && links.length > 0) {
      e.preventDefault();
      links[Math.min(i + 1, links.length - 1)].focus();
    } else if (e.key === "ArrowUp" && i >= 0) {
      e.preventDefault();
      if (i === 0) input.focus();
      else links[i - 1].focus();
    } else if (e.key === "Escape") {
      e.preventDefault(); // otherwise the browser also clears the box
      close();
      input.focus();
    }
  });

  // Close when clicking anywhere else, or tabbing out of the search bar.
  document.addEventListener("pointerdown", (e) => {
    if (!form.contains(e.target)) close();
  });
  form.addEventListener("focusout", (e) => {
    if (e.relatedTarget && !form.contains(e.relatedTarget)) close();
  });
})();
