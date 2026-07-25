/* ============================================================
   VibeLock 定价页 · 费用计算器
   逻辑：
     - 单价固定 ¥20/年/额度
     - 首年 = ¥99（固定，解锁商家身份）
     - 额度费用 = n × ¥20
     - 营收 = n × ¥99（估算）
   ============================================================ */
(function () {
  'use strict';

  function init() {
    var slider = document.getElementById('calcSlider');
    var elN = document.getElementById('calcN');
    var elYear1 = document.getElementById('calcYear1');
    var elYear2 = document.getElementById('calcYear2');
    var elRevenue = document.getElementById('calcRevenue');
    if (!slider || !elN || !elYear1 || !elYear2 || !elRevenue) return;

    var UNIT_PRICE = 20;

    function yuan(v) {
      return '¥' + v.toLocaleString('en-US');
    }

    function update() {
      var n = parseInt(slider.value, 10) || 1;
      elN.textContent = n;
      elYear1.textContent = yuan(99);
      elYear2.textContent = yuan(n * UNIT_PRICE);
      elRevenue.textContent = yuan(n * 365);
    }

    slider.addEventListener('input', update);
    update();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
