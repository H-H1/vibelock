/* ============================================================
   VibeLock 官网共享特效
   原则：炫酷但克制 —— 同屏运动元素 ≤ 2，离开视口即暂停
   模块：光标光晕 / 二进制雨(Hero限定) / 滚动reveal /
        数字计数 / 终端打字 / 漏斗点亮 / 对比条动画 / Nav
   ============================================================ */
(function () {
  'use strict';

  var isTouch = window.matchMedia('(hover: none)').matches;
  var isMobile = window.innerWidth < 768;
  var reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  /* ---------- 1. 光标光晕（仅 hover 设备） ---------- */
  var mouseX = window.innerWidth / 2, mouseY = window.innerHeight / 2;
  if (!isTouch && !reducedMotion) {
    var glow = document.createElement('div');
    glow.className = 'cursor-glow';
    document.body.appendChild(glow);
    var gx = mouseX, gy = mouseY;
    document.addEventListener('mousemove', function (e) {
      mouseX = e.clientX; mouseY = e.clientY;
    });
    (function animateGlow() {
      gx += (mouseX - gx) * 0.12;
      gy += (mouseY - gy) * 0.12;
      glow.style.left = gx + 'px';
      glow.style.top = gy + 'px';
      requestAnimationFrame(animateGlow);
    })();
  }

  /* ---------- 2. 二进制雨（全站 fixed，始终运行） ---------- */
  var canvas = document.getElementById('binaryRain');
  if (canvas && !reducedMotion) {
    var ctx = canvas.getContext('2d');
    var particles = [];
    var DENSITY = isMobile ? 0.000035 : 0.00007;
    var running = true;
    var rafId = null;

    function resize() {
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;
      initParticles();
    }

    function initParticles() {
      particles = [];
      var count = Math.floor(canvas.width * canvas.height * DENSITY);
      for (var i = 0; i < count; i++) {
        particles.push({
          x: Math.random() * canvas.width,
          y: Math.random() * canvas.height,
          vx: (Math.random() - 0.5) * 0.25,
          vy: -Math.random() * 0.7 - 0.15,
          ch: Math.random() > 0.5 ? '0' : '1',
          size: 13 + Math.random() * 4,
          alpha: 0.08 + Math.random() * 0.3
        });
      }
    }

    function draw() {
      if (!running) return;
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      var mx = mouseX, my = mouseY;

      for (var i = 0; i < particles.length; i++) {
        var p = particles[i];
        var dx = p.x - mx, dy = p.y - my;
        var dist = Math.sqrt(dx * dx + dy * dy);
        var influence = Math.max(0, 1 - dist / 280);

        p.x += p.vx;
        p.y += p.vy;
        if (!isTouch && dist < 180 && dist > 0) {
          var force = (180 - dist) / 180;
          p.x += (dx / dist) * force * 1.3;
          p.y += (dy / dist) * force * 1.3;
        }
        if (p.y < -20) { p.y = canvas.height + 20; p.x = Math.random() * canvas.width; }
        if (p.x < -20) p.x = canvas.width + 20;
        if (p.x > canvas.width + 20) p.x = -20;

        var a = Math.min(1, p.alpha + influence * 0.55);
        ctx.font = (p.size + influence * 3) + 'px "JetBrains Mono", monospace';
        if (influence > 0.2) {
          ctx.fillStyle = 'rgba(0,255,136,' + (a * 0.85) + ')';
        } else {
          ctx.fillStyle = 'rgba(168,179,199,' + (a * 0.38) + ')';
        }
        ctx.fillText(p.ch, p.x, p.y);
      }
      rafId = requestAnimationFrame(draw);
    }

    // 页面隐藏时暂停，省电
    document.addEventListener('visibilitychange', function () {
      if (document.hidden) {
        running = false;
        if (rafId) cancelAnimationFrame(rafId);
      } else {
        running = true;
        draw();
      }
    });

    window.addEventListener('resize', resize);
    resize();
    draw();
  }

  /* ---------- 3. 滚动 reveal（一次性，stagger 由 --d 控制） ---------- */
  var revealEls = document.querySelectorAll('.reveal');
  if (revealEls.length) {
    var revealIO = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) {
          en.target.classList.add('in');
          revealIO.unobserve(en.target);
        }
      });
    }, { threshold: 0.12, rootMargin: '0px 0px -6% 0px' });
    revealEls.forEach(function (el) { revealIO.observe(el); });
  }

  /* ---------- 4. 数字滚动计数（进视口一次） ---------- */
  var counters = document.querySelectorAll('[data-count]');
  if (counters.length) {
    var countIO = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (!en.isIntersecting) return;
        countIO.unobserve(en.target);
        var el = en.target;
        var target = parseFloat(el.getAttribute('data-count'));
        var suffix = el.getAttribute('data-suffix') || '';
        var prefix = el.getAttribute('data-prefix') || '';
        var dur = 1200;
        var start = null;
        function tick(ts) {
          if (!start) start = ts;
          var t = Math.min(1, (ts - start) / dur);
          var eased = 1 - Math.pow(1 - t, 3); // easeOutCubic
          var val = target * eased;
          el.textContent = prefix + formatNum(val, target) + suffix;
          if (t < 1) requestAnimationFrame(tick);
        }
        function formatNum(v, targetVal) {
          if (targetVal % 1 !== 0) return v.toFixed(1);
          return Math.round(v).toLocaleString('en-US');
        }
        requestAnimationFrame(tick);
      });
    }, { threshold: 0.4 });
    counters.forEach(function (el) { countIO.observe(el); });
  }

  /* ---------- 5. 终端打字（逐行 → 停留 4s → 循环） ---------- */
  document.querySelectorAll('[data-terminal]').forEach(function (term) {
    var lines = Array.prototype.slice.call(term.querySelectorAll('.t-line'));
    if (!lines.length) return;
    var first = lines[0];
    var cmdText = first.getAttribute('data-type') || '';
    var cmdSpan = cmdText ? first.querySelector('.t-cmd') : null;
    var timers = [];

    function reset() {
      timers.forEach(clearTimeout);
      timers = [];
      lines.forEach(function (l) { l.classList.add('t-hidden'); });
      if (cmdSpan) cmdSpan.textContent = '';
      run();
    }

    function run() {
      var delay = 350;
      // 首行：命令逐字输入
      if (cmdSpan) {
        first.classList.remove('t-hidden');
        for (var i = 0; i <= cmdText.length; i++) {
          (function (i) {
            timers.push(setTimeout(function () {
              cmdSpan.textContent = cmdText.slice(0, i);
            }, 60 + i * 55));
          })(i);
        }
        delay = 60 + cmdText.length * 55 + 350;
      }
      // 后续行：逐行浮现
      lines.forEach(function (l, idx) {
        if (idx === 0 && cmdSpan) return;
        timers.push(setTimeout(function () {
          l.classList.remove('t-hidden');
        }, delay));
        delay += l.classList.contains('t-gap') ? 420 : 240;
      });
      // 停留 4s 后循环
      timers.push(setTimeout(reset, delay + 4000));
    }

    // 仅在可见时启动；不可见时清定时器省电
    var termIO = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) {
          reset();
          termIO.unobserve(term);
        }
      });
    }, { threshold: 0.25 });
    termIO.observe(term);
  });

  /* ---------- 6. 三层漏斗点亮 ---------- */
  var funnel = document.querySelector('.funnel');
  if (funnel) {
    var funnelIO = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) {
          funnel.classList.add('lit');
          funnelIO.unobserve(funnel);
        }
      });
    }, { threshold: 0.35 });
    funnelIO.observe(funnel);
  }

  /* ---------- 7. 竞品对比条动画（定价页） ---------- */
  var vsFills = document.querySelectorAll('.vs-fill');
  if (vsFills.length) {
    var vsIO = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (!en.isIntersecting) return;
        vsIO.unobserve(en.target);
        var w = en.target.getAttribute('data-w') || '0%';
        requestAnimationFrame(function () { en.target.style.width = w; });
      });
    }, { threshold: 0.5 });
    vsFills.forEach(function (el) { vsIO.observe(el); });
  }

  /* ---------- 8. Navbar：滚动加深 + 移动端折叠 ---------- */
  var nav = document.querySelector('.nav');
  if (nav) {
    window.addEventListener('scroll', function () {
      nav.classList.toggle('scrolled', window.scrollY > 24);
    }, { passive: true });
    var burger = nav.querySelector('.nav-burger');
    if (burger) {
      burger.addEventListener('click', function () {
        nav.classList.toggle('nav-open');
      });
      nav.querySelectorAll('.nav-links a').forEach(function (a) {
        a.addEventListener('click', function () { nav.classList.remove('nav-open'); });
      });
    }
  }
})();
