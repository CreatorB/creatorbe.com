(function () {
  'use strict';

  var root = document.documentElement;
  var canvas = document.getElementById('neural');
  var storageKey = 'creatorbe-theme';
  var modes = ['light', 'dark', 'system'];

  function storedMode() {
    var value = null;
    try { value = localStorage.getItem(storageKey); } catch (e) { value = null; }
    return modes.indexOf(value) === -1 ? 'system' : value;
  }

  function resolveTheme(mode) {
    if (mode !== 'system') {
      return mode;
    }
    return window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
  }

  function syncButtons(mode) {
    var buttons = document.querySelectorAll('[data-theme-choice]');
    for (var i = 0; i < buttons.length; i++) {
      var active = buttons[i].getAttribute('data-theme-choice') === mode;
      buttons[i].setAttribute('aria-checked', active ? 'true' : 'false');
    }
    var trigger = document.getElementById('theme-menu-button');
    if (trigger) {
      trigger.setAttribute('data-mode', mode);
    }
  }

  function applyTheme(mode, persist) {
    root.setAttribute('data-theme', resolveTheme(mode));
    root.setAttribute('data-theme-mode', mode);
    if (persist) {
      try { localStorage.setItem(storageKey, mode); } catch (e) { }
    }
    syncButtons(mode);
    colors = readColors();
  }

  applyTheme(storedMode(), false);

  var themeButton = document.getElementById('theme-menu-button');
  var themeMenu = document.getElementById('theme-menu');

  function setMenuOpen(open) {
    if (!themeButton || !themeMenu) {
      return;
    }
    themeMenu.hidden = !open;
    themeButton.setAttribute('aria-expanded', open ? 'true' : 'false');
  }

  if (themeButton && themeMenu) {
    themeButton.addEventListener('click', function (event) {
      event.stopPropagation();
      setMenuOpen(themeMenu.hidden);
    });
    document.addEventListener('click', function (event) {
      if (!themeMenu.hidden && !themeMenu.contains(event.target)) {
        setMenuOpen(false);
      }
    });
    document.addEventListener('keydown', function (event) {
      if (event.key === 'Escape') {
        setMenuOpen(false);
      }
    });
  }

  var themeButtons = document.querySelectorAll('[data-theme-choice]');
  for (var t = 0; t < themeButtons.length; t++) {
    themeButtons[t].addEventListener('click', function (event) {
      applyTheme(event.currentTarget.getAttribute('data-theme-choice'), true);
      setMenuOpen(false);
      if (themeButton) {
        themeButton.focus();
      }
    });
  }

  if (window.matchMedia) {
    var scheme = window.matchMedia('(prefers-color-scheme: light)');
    var onSchemeChange = function () {
      if (storedMode() === 'system') {
        applyTheme('system', false);
      }
    };
    if (scheme.addEventListener) {
      scheme.addEventListener('change', onSchemeChange);
    } else if (scheme.addListener) {
      scheme.addListener(onSchemeChange);
    }
  }

  var toTop = document.getElementById('to-top');
  var content = document.getElementById('content');
  var reduceMotion = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  if (toTop) {
    function syncToTop() {
      var offset = window.pageYOffset || document.documentElement.scrollTop || 0;
      if (offset <= 320 && toTop.contains(document.activeElement)) {
        return;
      }
      toTop.classList.toggle('is-visible', offset > 320);
    }

    toTop.addEventListener('click', function () {
      window.scrollTo({ top: 0, behavior: reduceMotion ? 'auto' : 'smooth' });
      if (content) {
        content.focus({ preventScroll: true });
      }
    });

    window.addEventListener('scroll', syncToTop, { passive: true });
    syncToTop();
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
  var speed = reduced ? 0.45 : 1;
  var colors = readColors();
  var pointer = { x: -9999, y: -9999, active: false };
  var lastTime = 0;
  var pulseTimer = 0;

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
    linkDistance = width < 720 ? 115 : 155;
    seed();
  }

  function seed() {
    var count = Math.max(28, Math.min(80, Math.round((width * height) / 20000)));
    nodes = [];
    pulses = [];
    for (var i = 0; i < count; i++) {
      var angle = Math.random() * Math.PI * 2;
      var velocity = 0.25 + Math.random() * 0.55;
      nodes.push({
        x: Math.random() * width,
        y: Math.random() * height,
        vx: Math.cos(angle) * velocity,
        vy: Math.sin(angle) * velocity,
        r: 1.3 + Math.random() * 1.7,
        phase: Math.random() * Math.PI * 2
      });
    }
  }

  function move(step) {
    var reach = linkDistance * 1.3;
    for (var i = 0; i < nodes.length; i++) {
      var node = nodes[i];
      if (pointer.active) {
        var dx = pointer.x - node.x;
        var dy = pointer.y - node.y;
        var distance = Math.sqrt(dx * dx + dy * dy);
        if (distance < reach && distance > 24) {
          var pull = (1 - distance / reach) * (distance / reach) * 1.2;
          node.x += (dx / distance) * pull * step;
          node.y += (dy / distance) * pull * step;
        }
      }
      node.x += node.vx * speed * step;
      node.y += node.vy * speed * step;
      node.phase += 0.03 * step;
      if (node.x < 0) { node.x = 0; node.vx = Math.abs(node.vx); }
      if (node.x > width) { node.x = width; node.vx = -Math.abs(node.vx); }
      if (node.y < 0) { node.y = 0; node.vy = Math.abs(node.vy); }
      if (node.y > height) { node.y = height; node.vy = -Math.abs(node.vy); }
    }

    pulseTimer += step;
    if (pulseTimer > 10 && pulses.length < (width < 720 ? 10 : 24)) {
      pulseTimer = 0;
      var from = Math.floor(Math.random() * nodes.length);
      var to = nearest(from, -1);
      if (to >= 0) {
        pulses.push({ from: from, to: to, t: 0 });
      }
    }
    for (var p = pulses.length - 1; p >= 0; p--) {
      pulses[p].t += 0.035 * speed * step;
      if (pulses[p].t >= 1) {
        var hop = nearest(pulses[p].to, pulses[p].from);
        if (hop >= 0 && Math.random() < 0.8) {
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

  function line(ax, ay, bx, by, alpha) {
    context.strokeStyle = 'rgba(' + colors.line + ',' + alpha.toFixed(3) + ')';
    context.beginPath();
    context.moveTo(ax, ay);
    context.lineTo(bx, by);
    context.stroke();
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
          line(nodes[i].x, nodes[i].y, nodes[j].x, nodes[j].y, 0.26 * (1 - distance / linkDistance));
        }
      }
      if (pointer.active) {
        var px = nodes[i].x - pointer.x;
        var py = nodes[i].y - pointer.y;
        var pd = Math.sqrt(px * px + py * py);
        if (pd < linkDistance * 1.3) {
          line(nodes[i].x, nodes[i].y, pointer.x, pointer.y, 0.45 * (1 - pd / (linkDistance * 1.3)));
        }
      }
    }
    context.fillStyle = colors.node;
    for (var n = 0; n < nodes.length; n++) {
      var radius = nodes[n].r * (0.8 + 0.35 * Math.sin(nodes[n].phase));
      context.beginPath();
      context.arc(nodes[n].x, nodes[n].y, radius, 0, Math.PI * 2);
      context.fill();
    }
    context.fillStyle = 'rgba(' + colors.line + ',0.95)';
    var glow = width >= 720;
    if (glow) {
      context.shadowColor = 'rgba(' + colors.line + ',0.9)';
      context.shadowBlur = 8;
    }
    for (var p = 0; p < pulses.length; p++) {
      var a = nodes[pulses[p].from];
      var b = nodes[pulses[p].to];
      var x = a.x + (b.x - a.x) * pulses[p].t;
      var y = a.y + (b.y - a.y) * pulses[p].t;
      context.beginPath();
      context.arc(x, y, 2.3, 0, Math.PI * 2);
      context.fill();
    }
    if (glow) {
      context.shadowBlur = 0;
    }
  }

  function loop(time) {
    var step = lastTime ? Math.min((time - lastTime) / 16.667, 3) : 1;
    lastTime = time;
    if (!document.hidden) {
      move(step);
      draw();
    }
    window.requestAnimationFrame(loop);
  }

  function trackPointer(event) {
    pointer.x = event.clientX;
    pointer.y = event.clientY;
    pointer.active = true;
  }

  function releasePointer() {
    pointer.active = false;
  }

  window.addEventListener('pointermove', trackPointer, { passive: true });
  window.addEventListener('pointerdown', trackPointer, { passive: true });
  window.addEventListener('pointerup', function (event) {
    if (event.pointerType !== 'mouse') { releasePointer(); }
  }, { passive: true });
  window.addEventListener('pointercancel', releasePointer, { passive: true });
  document.documentElement.addEventListener('mouseleave', releasePointer);
  window.addEventListener('blur', releasePointer);

  var resizeTimer = null;
  window.addEventListener('resize', function () {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(resize, 150);
  });

  resize();
  window.requestAnimationFrame(loop);
})();
