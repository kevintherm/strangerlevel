<script lang="ts">
  import { tokens } from '$design';
  import { socket } from '$lib/realtime/socket.svelte';
  import { drawing, side, widths, type Stroke } from './drawing.svelte';

  // The Doodle Duel paper. The drawer draws on it; the guesser watches the
  // same lines arrive. Lines are kept on a 0–1000 square, so both phones
  // show the same drawing whatever their size.
  let { draw, ink = 0, label }: { draw: boolean; ink?: number; label: string } = $props();

  let canvas: HTMLCanvasElement;
  let px = 0; // canvas pixels per drawing unit
  let drawn = new Map<number, number>(); // numbers of each stroke already on the canvas

  const colors = [tokens.color.ink0, tokens.color.ink1, tokens.color.ink2, tokens.color.ink3];

  function size() {
    const box = canvas.getBoundingClientRect();
    canvas.width = canvas.height = Math.round(box.width * devicePixelRatio);
    px = canvas.width / side;
    redraw();
  }

  function redraw() {
    canvas.getContext('2d')?.clearRect(0, 0, canvas.width, canvas.height);
    drawn = new Map();
    paint();
  }

  // Draws what's new since the last paint: the end of each stroke.
  function paint() {
    const g = canvas?.getContext('2d');
    if (!g || !px) return;
    g.lineCap = g.lineJoin = 'round';
    for (const s of drawing.strokes) {
      const from = drawn.get(s.s) ?? 0;
      if (from >= s.p.length) continue;
      line(g, s, Math.max(0, from - 2));
      drawn.set(s.s, s.p.length);
    }
  }

  function line(g: CanvasRenderingContext2D, s: Stroke, from: number) {
    const at = (i: number) => (s.p[i] ?? 0) * px;
    g.strokeStyle = colors[s.c] ?? tokens.color.ink0;
    g.lineWidth = (widths[s.w] ?? 16) * px;
    g.beginPath();
    g.moveTo(at(from), at(from + 1));
    // A tap is a dot: a line to itself.
    if (s.p.length - from === 2) g.lineTo(at(from) + 0.01, at(from + 1));
    for (let i = from + 2; i < s.p.length; i += 2) g.lineTo(at(i), at(i + 1));
    g.stroke();
  }

  $effect(() => {
    void drawing.cleared;
    if (canvas) redraw();
  });
  $effect(() => {
    void drawing.version;
    paint();
  });
  $effect(() => {
    const watch = new ResizeObserver(size);
    watch.observe(canvas);
    return () => watch.disconnect();
  });

  // The drawer's pen: points gather and go out every inkBatch ms.
  let stroke = 0;
  let pending: number[] = [];
  let timer: ReturnType<typeof setInterval> | undefined;

  function point(event: PointerEvent) {
    const box = canvas.getBoundingClientRect();
    const at = (v: number, len: number) => Math.round(Math.min(side, Math.max(0, (v / len) * side)));
    return [at(event.clientX - box.left, box.width), at(event.clientY - box.top, box.height)];
  }

  function down(event: PointerEvent) {
    if (!draw) return;
    canvas.setPointerCapture(event.pointerId);
    stroke = drawing.nextStroke();
    pending = point(event);
    drawing.add({ s: stroke, c: ink, w: 1, p: pending });
    timer = setInterval(flush, tokens.duration.inkBatch);
  }

  function move(event: PointerEvent) {
    if (!stroke) return;
    const p = point(event);
    pending.push(...p);
    drawing.add({ s: stroke, p });
    if (pending.length >= 256) flush();
  }

  function up() {
    if (!stroke) return;
    flush();
    clearInterval(timer);
    stroke = 0;
  }

  function flush() {
    if (!pending.length) return;
    socket.send({ t: 'ink', ink: { s: stroke, c: ink, w: 1, p: pending } });
    pending = [];
  }
</script>

<div class="paper" role="img" aria-label={label}>
  <canvas
    bind:this={canvas}
    class:draw
    aria-hidden="true"
    onpointerdown={down}
    onpointermove={move}
    onpointerup={up}
    onpointercancel={up}
  ></canvas>
</div>

<style>
  .paper {
    border-radius: var(--radius-xl);
    background: var(--color-paper);
    border: 1px solid var(--color-border);
    overflow: hidden;
  }

  canvas {
    display: block;
    width: 100%;
    aspect-ratio: 1;
  }

  .draw {
    touch-action: none;
    cursor: crosshair;
  }
</style>
