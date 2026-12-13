// When the keyboard opens, iOS Safari keeps the page's height and scrolls the
// page instead: the header slides away and the chat can't scroll to its top.
// So the chat follows the part of the screen the keyboard leaves visible.
// (Android resizes the page itself: index.html asks for resizes-content.)

/** Fits node to the visible part of the screen, as a Svelte attachment. */
export function fitVisible(node: HTMLElement) {
  const view = window.visualViewport;
  if (!view) return;
  const fit = () => {
    // Pinch zoom moves the visible part too; the chat shouldn't chase it.
    if (Math.abs(view.scale - 1) > 0.01) return;
    node.style.height = `${view.height}px`;
    node.style.transform = view.offsetTop ? `translateY(${view.offsetTop}px)` : '';
  };
  fit();
  view.addEventListener('resize', fit);
  view.addEventListener('scroll', fit);
  return () => {
    view.removeEventListener('resize', fit);
    view.removeEventListener('scroll', fit);
  };
}
