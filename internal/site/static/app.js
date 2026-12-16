(function () {
  'use strict';

  var root = document.documentElement;
  var toggle = document.getElementById('theme-toggle');
  var canvas = document.getElementById('neural');
  var storageKey = 'creatorbe-theme';

  function currentTheme() {
    return root.getAttribute('data-theme') === 'light' ? 'light' : 'dark';
  }

  function syncToggleLabel() {
    if (!toggle) {
      return;
    }
    var next = currentTheme() === 'light' ? 'dark' : 'light';
    toggle.setAttribute('aria-label', 'Switch to ' + next + ' theme');
    toggle.setAttribute('title', 'Switch to ' + next + ' theme');
  }

  syncToggleLabel();

  if (toggle) {
    toggle.addEventListener('click', function () {
      var next = currentTheme() === 'light' ? 'dark' : 'light';
      root.setAttribute('data-theme', next);
      try { localStorage.setItem(storageKey, next); } catch (e) { }
      syncToggleLabel();
      colors = readColors();
      if (reduced) {
        draw();
      }
    });
  }

  if (!canvas || !canvas.getContext) {
    return;
  }

  var context = canvas.getContext('2d');
  var nodes = [];
  var pulses = [];
  var width = 0;
  var height = 0;
  var linkDistance = 140;
  var reduced = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var colors = readColors();
  var frame = 0;

  function readColors() {
    var styles = getComputedStyle(root);
    return {
      node: styles.getPropertyValue('--canvas-node').trim() || 'rgba(0, 255, 156, 0.7)',
      line: styles.getPropertyValue('--canvas-line').trim() || '0, 255, 156'
    };
  }

  function resize() {
    var ratio = Math.min(window.devicePixelRatio || 1, 2);
    width = window.innerWidth;
    height = window.innerHeight;
    canvas.width = Math.floor(width * ratio);
    canvas.height = Math.floor(height * ratio);
    context.setTransform(ratio, 0, 0, ratio, 0, 0);
    linkDistance = width < 720 ? 110 : 150;
    seed();
    if (reduced) {
      draw();
    }
  }

  function seed() {
    var count = Math.max(24, Math.min(72, Math.round((width * height) / 22000)));
    nodes = [];
    pulses = [];
    for (var i = 0; i < count; i++) {
      nodes.push({
        x: Math.random() * width,
        y: Math.random() * height,
        vx: (Math.random() - 0.5) * 0.35,
        vy: (Math.random() - 0.5) * 0.35,
        r: 1.2 + Math.random() * 1.6
      });
    }
  }

  function move() {
    for (var i = 0; i < nodes.length; i++) {
      var node = nodes[i];
      node.x += node.vx;
      node.y += node.vy;
      if (node.x < 0) { node.x = 0; node.vx = Math.abs(node.vx); }
      if (node.x > width) { node.x = width; node.vx = -Math.abs(node.vx); }
      if (node.y < 0) { node.y = 0; node.vy = Math.abs(node.vy); }
      if (node.y > height) { node.y = height; node.vy = -Math.abs(node.vy); }
    }
    if (frame % 24 === 0 && pulses.length < 14) {
      var from = Math.floor(Math.random() * nodes.length);
      var to = nearest(from, -1);
      if (to >= 0) {
        pulses.push({ from: from, to: to, t: 0 });
      }
    }
    for (var p = pulses.length - 1; p >= 0; p--) {
      pulses[p].t += 0.02;
      if (pulses[p].t >= 1) {
        var hop = nearest(pulses[p].to, pulses[p].from);
        if (hop >= 0 && Math.random() < 0.7) {
          pulses[p] = { from: pulses[p].to, to: hop, t: 0 };
        } else {
          pulses.splice(p, 1);
        }
      }
    }
  }

  function nearest(index, exclude) {
    var best = -1;
    var bestDistance = linkDistance * linkDistance;
    var origin = nodes[index];
    for (var i = 0; i < nodes.length; i++) {
      if (i === index || i === exclude) { continue; }
      var dx = nodes[i].x - origin.x;
      var dy = nodes[i].y - origin.y;
      var distance = dx * dx + dy * dy;
      if (distance < bestDistance) {
        bestDistance = distance;
        best = i;
      }
    }
    return best;
  }

  function draw() {
    context.clearRect(0, 0, width, height);
    context.lineWidth = 1;
    for (var i = 0; i < nodes.length; i++) {
      for (var j = i + 1; j < nodes.length; j++) {
        var dx = nodes[i].x - nodes[j].x;
        var dy = nodes[i].y - nodes[j].y;
        var distance = Math.sqrt(dx * dx + dy * dy);
        if (distance < linkDistance) {
          context.strokeStyle = 'rgba(' + colors.line + ',' + (0.22 * (1 - distance / linkDistance)).toFixed(3) + ')';
          context.beginPath();
          context.moveTo(nodes[i].x, nodes[i].y);
          context.lineTo(nodes[j].x, nodes[j].y);
          context.stroke();
        }
      }
    }
    context.fillStyle = colors.node;
    for (var n = 0; n < nodes.length; n++) {
      context.beginPath();
      context.arc(nodes[n].x, nodes[n].y, nodes[n].r, 0, Math.PI * 2);
      context.fill();
    }
    context.fillStyle = 'rgba(' + colors.line + ',0.95)';
    for (var p = 0; p < pulses.length; p++) {
      var a = nodes[pulses[p].from];
      var b = nodes[pulses[p].to];
      var x = a.x + (b.x - a.x) * pulses[p].t;
      var y = a.y + (b.y - a.y) * pulses[p].t;
      context.beginPath();
      context.arc(x, y, 2.2, 0, Math.PI * 2);
      context.fill();
    }
  }

  function loop() {
    if (!document.hidden) {
      frame++;
      move();
      draw();
    }
    window.requestAnimationFrame(loop);
  }

  var resizeTimer = null;
  window.addEventListener('resize', function () {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(resize, 150);
  });

  resize();
  if (!reduced) {
    window.requestAnimationFrame(loop);
  }
})();
