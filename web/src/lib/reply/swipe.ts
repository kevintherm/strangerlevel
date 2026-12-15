import { tokens } from '$design';
import { still } from '$lib/motion';

/**
 * Swipe a message to reply to it: theirs to the right, your own to the left
 * (`way` -1), away from the side it sits on. While it slides, the node
 * gets --pull (0 to 1) for the arrow beside it, and data-armed once letting
 * go would start the reply. Up and down stay the list's scroll: the node
 * needs touch-action: pan-y.
 */
export function swipe(onreply: () => void, enabled: () => boolean, way: () => 1 | -1 = () => 1) {
  return (node: HTMLElement) => {
    const slop = tokens.size.dragSlop;
    const reach = tokens.size.swipe;
    let start: { x: number; y: number; id: number } | null = null;
    let dragging = false;
    let armed = false;
    let dragged = false;

    function slide(x: number) {
      node.style.translate = x ? `${x * way()}px 0` : '';
      node.style.setProperty('--pull', String(Math.min(1, x / reach)));
      if (x >= reach === armed) return;
      armed = x >= reach;
      node.toggleAttribute('data-armed', armed);
      if (armed) navigator.vibrate?.(10);
    }

    function down(e: PointerEvent) {
      if (e.button !== 0 || !enabled()) return;
      start = { x: e.clientX, y: e.clientY, id: e.pointerId };
      dragged = false;
      node.style.transition = 'none';
    }

    function move(e: PointerEvent) {
      if (!start || e.pointerId !== start.id) return;
      const dx = (e.clientX - start.x) * way();
      if (!dragging) {
        if (Math.abs(e.clientY - start.y) > slop) return void (start = null); // a scroll
        if (dx < slop) return;
        dragging = dragged = true;
        node.setPointerCapture(e.pointerId);
      }
      // Past the point where it would reply, it follows the finger more slowly.
      const x = Math.max(0, dx - slop);
      slide(x < reach ? x : reach + (x - reach) / 3);
    }

    function end(e: PointerEvent) {
      if (!start || e.pointerId !== start.id) return;
      start = null;
      if (!dragging) return;
      dragging = false;
      const go = armed && e.type === 'pointerup';
      node.style.transition = still() ? '' : `translate ${tokens.duration.base}ms ${tokens.easing.spring}`;
      slide(0);
      if (go) onreply();
    }

    // A swipe isn't a tap: keep it from also tapping a quote inside the message.
    const click = (e: MouseEvent) => dragged && (e.stopPropagation(), e.preventDefault(), (dragged = false));

    const events = { pointerdown: down, pointermove: move, pointerup: end, pointercancel: end } as const;
    for (const [name, fn] of Object.entries(events)) node.addEventListener(name, fn as EventListener);
    node.addEventListener('click', click, true);
    return () => {
      for (const [name, fn] of Object.entries(events)) node.removeEventListener(name, fn as EventListener);
      node.removeEventListener('click', click, true);
    };
  };
}
