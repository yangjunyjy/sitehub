<script setup>
import { onMounted, onBeforeUnmount, ref, watch } from 'vue';
const props = defineProps({ paused: Boolean });
const canvas = ref(null);
let dispose;
onMounted(() => {
  const element = canvas.value;
  const context = element.getContext('2d');
  if (!context) return;
  const motion = matchMedia('(prefers-reduced-motion: reduce)');
  const sky = element.parentElement;
  const camera = { horizontal: 0, vertical: 0, targetX: 0, targetY: 0 };
  const palette = ['#d7deff', '#ffebce', '#b9b8ff', '#e3b8df', '#fcf8ff'];
  let seed = 7126;
  function random() {
    seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
    return seed / 4294967296;
  }
  const dust = Array.from({ length: 3700 }, (_, index) => {
    const radius = Math.pow(random(), .8);
    const filament = index % 5 < 2;
    const arm = index % 3;
    const spread = filament ? .13 : 1.12 - radius * .58;
    const angle = arm * Math.PI * 2 / 3 + radius * 5.9 + (random() + random() - 1) * spread;
    const elevation = filament ? .06 * Math.sin(radius * 10 + arm) : 0;
    return {
      x: Math.cos(angle) * radius, z: Math.sin(angle) * radius,
      y: elevation + (random() + random() - 1) * (filament ? .025 : .21 - .17 * radius),
      ring: Math.min(11, Math.floor(radius * 12)), phase: angle,
      size: .45 + random() ** 4 * 2.1, color: radius < .22 ? '#ffe1b1' : palette[Math.floor(random() * palette.length)],
      alpha: .35 + random() * .62, bright: index % 64 === 0,
    };
  });
  function cloudBrush(color) {
    const sprite = document.createElement('canvas');
    sprite.width = sprite.height = 96;
    const brush = sprite.getContext('2d');
    const haze = brush.createRadialGradient(48, 48, 0, 48, 48, 48);
    haze.addColorStop(0, `rgba(${color},.65)`);
    haze.addColorStop(.38, `rgba(${color},.32)`);
    haze.addColorStop(1, `rgba(${color},0)`);
    brush.fillStyle = haze;
    brush.fillRect(0, 0, 96, 96);
    return sprite;
  }
  const clouds = [cloudBrush('123,148,255'), cloudBrush('235,135,199'), cloudBrush('161,110,248')];
  const knots = dust.filter((_, index) => index % 47 === 0);
  const arms = ['#afc9ff', '#f6c5e4', '#cfbeff'];
  const haloDust = Array.from({ length: 630 }, (_, index) => {
    const ribbon = index % arms.length;
    const angle = random() * Math.PI * 2;
    const radius = .76 + ribbon * .13 + .08 * Math.sin(3 * angle + ribbon) + random() * .085;
    return {
      x: radius * Math.cos(angle), z: radius * Math.sin(angle),
      y: (.14 + .045 * ribbon) * Math.sin(angle + ribbon * 1.9) + .04 * (random() - .5),
      ring: 8 + ribbon, phase: angle, size: .48 + random() ** 3 * 1.25,
      color: arms[ribbon], alpha: .33 + .53 * random(), bright: index % 71 === 0,
    };
  });
  dust.push(...haloDust);
  const rings = Array.from({ length: 12 }, () => ({ sine: 0, cosine: 1 }));
  const flare = document.createElement('canvas');
  flare.width = flare.height = 48;
  const brush = flare.getContext('2d');
  const halo = brush.createRadialGradient(24, 24, 0, 24, 24, 24);
  halo.addColorStop(0, '#fff8dd'); halo.addColorStop(.11, '#ffeddb'); halo.addColorStop(.24, '#d5c0ffaa'); halo.addColorStop(1, '#9481d800');
  brush.fillStyle = halo; brush.fillRect(0, 0, 48, 48);
  brush.fillStyle = '#fff7'; brush.fillRect(9, 23.5, 30, 1); brush.fillRect(23.5, 12, 1, 24);
  const stars = Array.from({ length: 260 }, () => ({ x: random(), y: random(), depth: random(), phase: random() * 6.28 }));
  let width, height, frame = 0, visible = true, time = 0, previous = 0;
  function aim(event) {
    if (event.pointerType !== 'mouse' || motion.matches || props.paused || !visible) return;
    const bounds = sky.getBoundingClientRect();
    if (!bounds.width || !bounds.height) return;
    camera.targetX = Math.max(-1, Math.min(1, 2 * (event.clientX - bounds.left) / bounds.width - 1));
    camera.targetY = Math.max(-1, Math.min(1, 2 * (event.clientY - bounds.top) / bounds.height - 1));
  }
  function recenter() {
    camera.targetX = 0;
    camera.targetY = 0;
  }
  function draw(now) {
    frame = 0;
    if (document.hidden || !visible) return;
    if (!motion.matches && !props.paused) {
      const elapsed = previous ? Math.min(80, now - previous) / 1000 : 0;
      const follow = 1 - Math.exp(-elapsed * 5);
      camera.horizontal += (camera.targetX - camera.horizontal) * follow;
      camera.vertical += (camera.targetY - camera.vertical) * follow;
      time += elapsed;
      previous = now;
      frame = requestAnimationFrame(draw);
    }
    context.clearRect(0, 0, width, height);
    for (const star of stars) {
      context.globalAlpha = .52 + .3 * Math.sin(star.phase + time * .38);
      context.fillStyle = '#dee7ff';
      const point = .6 + star.depth * 1.4;
      const drift = star.depth ** 2 * 18;
      const left = star.x * width + drift * (Math.sin(time * .085 + star.phase) - camera.horizontal);
      const top = star.y * height + drift * (Math.cos(time * .085 + star.phase) - camera.vertical);
      if (star.depth > .94) context.drawImage(flare, left - 5, top - 5, 10, 10);
      else context.fillRect(left, top, point, point);
    }
    context.save();
    context.translate(width * .53, height * .48);
    context.rotate(-.29 + .055 * Math.sin(time * .09) + camera.horizontal * .12);
    const scale = Math.min(Math.max(width * .53, height * .46), height * 1.24);
    const pitch = .48 + .07 * Math.sin(time * .1) + camera.vertical * .31;
    const sinPitch = Math.sin(pitch), cosPitch = Math.cos(pitch);
    context.globalAlpha = 1;
    context.save();
    context.scale(scale, scale * (.12 + sinPitch * .50));
    const glow = context.createRadialGradient(0, 0, 0, 0, 0, 1);
    glow.addColorStop(0, '#fff1cfcd'); glow.addColorStop(.09, '#f8c8a9a0'); glow.addColorStop(.25, '#c88cb665'); glow.addColorStop(.64, '#7875bd32'); glow.addColorStop(1, 'transparent');
    context.fillStyle = glow;
    context.fillRect(-1, -1, 2, 2);
    context.restore();
    rings.forEach((ring, index) => {
      const angle = time * .105 + .30 * Math.sin(time * .24 - index * .25) + camera.horizontal * .70;
      ring.sine = Math.sin(angle);
      ring.cosine = Math.cos(angle);
    });
    context.globalCompositeOperation = 'lighter';
    knots.forEach((knot, index) => {
      const { sine, cosine } = rings[knot.ring];
      const rotatedZ = knot.x * sine + knot.z * cosine;
      const depth = rotatedZ * cosPitch - knot.y * sinPitch;
      const plane = scale / (1.35 - depth * .32);
      const left = (knot.x * cosine - knot.z * sine) * plane;
      const top = (rotatedZ * sinPitch + knot.y * cosPitch) * plane;
      const diameter = (.09 + .11 * knot.alpha) * plane;
      context.globalAlpha = .28 + .12 * depth;
      context.drawImage(clouds[index % clouds.length], left - diameter / 2, top - diameter * .28, diameter, diameter * .56);
    });
    for (const grain of dust) {
      const { sine, cosine } = rings[grain.ring];
      const rotatedZ = grain.x * sine + grain.z * cosine;
      const depth = rotatedZ * cosPitch - grain.y * sinPitch;
      const perspective = 1 / (1.35 - depth * .32);
      const horizontal = (grain.x * cosine - grain.z * sine) * perspective * scale;
      const vertical = (grain.y * cosPitch + rotatedZ * sinPitch) * perspective * scale;
      const size = grain.size * perspective * Math.min(1.6, scale / 520 + .5);
      context.globalAlpha = grain.alpha * (.76 + depth * .24);
      context.fillStyle = grain.color;
      if (size > 1.8) {
        context.beginPath();
        context.arc(horizontal, vertical, size * .53, 0, Math.PI * 2);
        context.fill();
      } else context.fillRect(horizontal, vertical, size, size);
      if (grain.bright) {
        const diameter = (8 + 4 * Math.sin(time * 1.5 + grain.phase)) * perspective;
        context.drawImage(flare, horizontal - diameter / 2, vertical - diameter / 2, diameter, diameter);
      }
    }
    context.restore();
    context.globalAlpha = 1;
  }
  function changeMotion() {
    if (motion.matches || props.paused) {
      cancelAnimationFrame(frame);
      frame = 0;
      previous = 0;
      recenter();
    } else refresh();
  }
  function refresh() {
    cancelAnimationFrame(frame);
    previous = 0;
    if (document.hidden || !visible) {
      recenter();
      camera.horizontal = camera.vertical = 0;
    }
    draw(performance.now());
  }
  function resize() {
    width = element.clientWidth; height = element.clientHeight;
    const ratio = Math.min(devicePixelRatio || 1, 2);
    element.width = Math.round(width * ratio); element.height = Math.round(height * ratio);
    context.setTransform(ratio, 0, 0, ratio, 0, 0);
    refresh();
  }
  const resizeObserver = new ResizeObserver(resize);
  const observer = new IntersectionObserver(([entry]) => { visible = entry.isIntersecting; refresh(); });
  watch(() => props.paused, changeMotion);
  resize(); resizeObserver.observe(element); observer.observe(element);
  sky.addEventListener('pointermove', aim, { passive: true });
  sky.addEventListener('pointerleave', recenter);
  window.addEventListener('blur', recenter);
  motion.addEventListener('change', changeMotion); document.addEventListener('visibilitychange', refresh);
  dispose = () => {
    cancelAnimationFrame(frame);
    resizeObserver.disconnect();
    observer.disconnect();
    sky.removeEventListener('pointermove', aim);
    sky.removeEventListener('pointerleave', recenter);
    window.removeEventListener('blur', recenter);
    motion.removeEventListener('change', changeMotion);
    document.removeEventListener('visibilitychange', refresh);
  };
});
onBeforeUnmount(() => dispose?.());
</script>
<template><canvas ref="canvas" aria-hidden="true" /></template>
<style scoped>canvas { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; }</style>
