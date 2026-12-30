import { watch } from "vue";
import { useRoute } from "vue-router";

// Only use the page path for canonical URLs. A project query on an article
// changes the navigation context without creating a second article URL.
export function usePageMeta(getPage) {
  const route = useRoute();
  watch([() => route.fullPath, getPage], ([, page], _, onCleanup) => {
    if (!page) return;
    const url = new URL(route.path, window.location.origin).href;
    const description = document.querySelector('meta[name="description"]');
    const previous = description.content;
    const nodes = [];
    function add(tag, attributes) {
      const node = document.createElement(tag);
      for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, value);
      nodes.push(document.head.appendChild(node));
    }

    document.title = page.title + " · 云间小记";
    description.content = (page.summary || page.title).slice(0, 200);
    add("link", { rel: "canonical", href: url });
    add("meta", { property: "og:url", content: url });
    add("meta", { property: "og:title", content: page.title });
    add("meta", { property: "og:description", content: description.content });
    add("meta", { property: "og:type", content: page.type || "website" });
    if (page.image) add("meta", { property: "og:image", content: page.image });
    onCleanup(() => {
      description.content = previous;
      nodes.forEach(node => node.remove());
    });
  }, { immediate: true, flush: "post" });
}
