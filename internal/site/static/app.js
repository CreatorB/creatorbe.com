(function () {
  'use strict';

  var root = document.documentElement;
  var toggle = document.getElementById('theme-toggle');
  var canvas = document.getElementById('neural');

  if (toggle) {
    toggle.addEventListener('click', function () {
      var next = root.getAttribute('data-theme') === 'light' ? 'dark' : 'light';
      root.setAttribute('data-theme', next);
      try { localStorage.setItem('creatorbe-theme', next); } catch (e) { }
      paint();
    });
  }

  function themeColors() {
    var styles = getComputedStyle(root);
    return {
      node: styles.getPropertyValue('--canvas-node').trim() || 'rgba(0,255,156,0.55)',
      line: styles.getPropertyValue('--canvas-line').trim() || 'rgba(0,255,156,0.16)',
      glow: styles.getPropertyValue('--canvas-glow').trim() || 'rgba(0, 255, 156, 0.28)'
    };
  }

  if (!canvas || !canvas.getContext) {
    return;
  }

  var context = canvas.getContext('2d');
  var nodes = [];
  var width = 0;
  var height = 0;
  var ratio = 1;
  var colors = themeColors();
  var reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var running = true;

  function resize() {
    ratio = Math.min(window.devicePixelRatio || 1, 2);
    width = window.innerWidth;
    height = window.innerHeight;
    canvas.width = Math.floor(width * ratio);
    canvas.height = Math.floor(height * ratio);
    canvas.style.width = width + 'px';
    canvas.style.height = height + 'px';
    context.setTransform(ratio, 0, 0, ratio, 0, 0);
    seed();
  }

  function seed() {
    var count = Math.max(26, Math.min(64, Math.round((width * height) / 26000)));
    nodes = [];
    for (var i = 0; i < count; i++) {
      nodes.push({
        x: Math.random() * width,
        y: Math.random() * height,
        vx: (Math.random() - 0.5) * 0.32,
        vy: (Math.random() - 0.5) * 0.32,
        r: 1.1 + Math.random() * 1.6
      });
    }
  }

  function paint() {
    colors = themeColors();
  }

  function step() {
    context.clearRect(0, 0, width, height);
    for (var i = 0; i < nodes.length; i++) {
      var node = nodes[i];
      node.x += node.vx;
      node.y += node.vy;
      if (node.x < -20) { node.x = width + 20; }
      if (node.x > width + 20) { node.x = -20; }
      if (node.y < -20) { node.y = height + 20; }
      if (node.y > height + 20) { node.y = -20; }
    }
    var reach = Math.min(170, Math.max(110, width / 5));
    for (var a = 0; a < nodes.length; a++) {
      for (var b = a + 1; b < nodes.length; b++) {
        var dx = nodes[a].x - nodes[b].x;
        var dy = nodes[a].y - nodes[b].y;
        var dist = Math.sqrt(dx * dx + dy * dy);
        if (dist < reach) {
          context.strokeStyle = colors.line;
          context.globalAlpha = 1 - dist / reach;
          context.lineWidth = 1;
          context.beginPath();
          context.moveTo(nodes[a].x, nodes[a].y);
          context.lineTo(nodes[b].x, nodes[b].y);
          context.stroke();
        }
      }
    }
    context.globalAlpha = 1;
    context.fillStyle = colors.node;
    for (var c = 0; c < nodes.length; c++) {
      context.beginPath();
      context.arc(nodes[c].x, nodes[c].y, nodes[c].r, 0, Math.PI * 2);
      context.fill();
    }
  }

  function frame() {
    if (!running) {
      return;
    }
    step();
    window.requestAnimationFrame(frame);
  }

  function drawOnce() {
    step();
  }

  window.addEventListener('resize', function () {
    resize();
    if (reduced) { drawOnce(); }
  });

  document.addEventListener('visibilitychange', function () {
    if (document.hidden) {
      running = false;
    } else if (!reduced) {
      running = true;
      window.requestAnimationFrame(frame);
    }
  });

  resize();
  if (reduced) {
    drawOnce();
  } else {
    window.requestAnimationFrame(frame);
  }
})();
