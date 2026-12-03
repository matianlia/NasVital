// NasVital / EmmcGuard 实时监控仪表盘前端
(function () {
  "use strict";

  const LEVEL_LABEL = {
    ok: "正常",
    warn: "需要关注",
    crit: "高危",
    unknown: "暂无数据",
  };

  const EOL_SHORT = {
    ok: "正常",
    warn: "警告",
    crit: "高危",
    unknown: "无数据",
  };

  const PRE_EOL_LABEL = {
    0: "未定义",
    1: "正常 (0~80%)",
    2: "警告 (80~90%)",
    3: "紧急 (90~100%)",
  };

  const CAT_VARS = [
    "var(--cat-1)",
    "var(--cat-2)",
    "var(--cat-3)",
    "var(--cat-4)",
    "var(--cat-5)",
    "var(--cat-6)",
    "var(--cat-7)",
  ];

  const DONATE_IMG = {
    wechat: { src: "assets/img/donation/wechat-6uos.jpg", alt: "微信赞赏二维码" },
    alipay: { src: "assets/img/donation/alipay-6uos.jpg", alt: "支付宝赞赏二维码" },
  };

  const els = {
    connPill: document.getElementById("connPill"),
    connText: document.getElementById("connText"),
    connBanner: document.getElementById("connBanner"),
    connBannerText: document.getElementById("connBannerText"),
    connRetryBtn: document.getElementById("connRetryBtn"),
    liveToggleBtn: document.getElementById("liveToggleBtn"),
    refreshSelect: document.getElementById("refreshSelect"),
    refreshFace: document.getElementById("refreshFace"),
    scanBtn: document.getElementById("scanBtn"),
    reportBtn: document.getElementById("reportBtn"),
    settingsBtn: document.getElementById("settingsBtn"),
    themeBtn: document.getElementById("themeBtn"),
    themePanel: document.getElementById("themePanel"),
    navScroller: document.getElementById("navScroller"),
    sectionNav: document.getElementById("sectionNav"),
    lastTickTime: document.getElementById("lastTickTime"),

    cockpitTitleText: document.getElementById("cockpitTitleText"),
    devicePills: document.getElementById("devicePills"),
    fleetSummaryPill: document.getElementById("fleetSummaryPill"),

    enduranceWrap: document.getElementById("enduranceWrap"),
    smartCalibBadge: document.getElementById("smartCalibBadge"),
    enduranceSelect: document.getElementById("enduranceSelect"),
    enduranceFace: document.getElementById("enduranceFace"),
    lifespanDevTag: document.getElementById("lifespanDevTag"),
    lifespanRingHost: document.getElementById("lifespanRingHost"),
    lifespanBasisKicker: document.getElementById("lifespanBasisKicker"),
    lifespanRemainTime: document.getElementById("lifespanRemainTime"),
    lifespanAdjustBadge: document.getElementById("lifespanAdjustBadge"),
    lifespanInstantHint: document.getElementById("lifespanInstantHint"),
    lifespanRateLabel: document.getElementById("lifespanRateLabel"),
    lifespanRateVal: document.getElementById("lifespanRateVal"),
    lifespanInstantVs24h: document.getElementById("lifespanInstantVs24h"),
    lifespanBudgetLabel: document.getElementById("lifespanBudgetLabel"),
    lifespanBudgetVal: document.getElementById("lifespanBudgetVal"),
    lifespanFootNote: document.getElementById("lifespanFootNote"),

    statEolPanel: document.getElementById("statEolPanel"),
    statEolTitle: document.getElementById("statEolTitle"),
    statEolRaw: document.getElementById("statEolRaw"),
    statEolVal: document.getElementById("statEolVal"),
    statEolSub: document.getElementById("statEolSub"),
    statWriteRateHint: document.getElementById("statWriteRateHint"),
    statWrite24Val: document.getElementById("statWrite24Val"),
    statWrite24Unit: document.getElementById("statWrite24Unit"),
    statWriteSpark: document.getElementById("statWriteSpark"),
    statIopsHint: document.getElementById("statIopsHint"),
    statDwpdVal: document.getElementById("statDwpdVal"),
    statDwpdSub: document.getElementById("statDwpdSub"),
    statTierTitle: document.getElementById("statTierTitle"),
    statTierBadge: document.getElementById("statTierBadge"),
    statTierBody: document.getElementById("statTierBody"),

    bpsWindowBadge: document.getElementById("bpsWindowBadge"),
    bpsChartHost: document.getElementById("bpsChartHost"),
    bpsLegendHost: document.getElementById("bpsLegendHost"),
    bpsTableBtn: document.getElementById("bpsTableBtn"),
    bpsTableWrap: document.getElementById("bpsTableWrap"),

    iopsWindowBadge: document.getElementById("iopsWindowBadge"),
    iopsChartHost: document.getElementById("iopsChartHost"),
    iopsLegendHost: document.getElementById("iopsLegendHost"),
    iopsTableBtn: document.getElementById("iopsTableBtn"),
    iopsTableWrap: document.getElementById("iopsTableWrap"),

    partTopHint: document.getElementById("partTopHint"),
    partCompareHost: document.getElementById("partCompareHost"),

    dailyIoTitle: document.getElementById("dailyIoTitle"),
    dailyIoBadge: document.getElementById("dailyIoBadge"),
    dailyIoDeviceSelect: document.getElementById("dailyIoDeviceSelect"),
    dailyIoAvgPill: document.getElementById("dailyIoAvgPill"),
    dailyIoTableBtn: document.getElementById("dailyIoTableBtn"),
    dailyIoChartHost: document.getElementById("dailyIoChartHost"),
    dailyIoFoot: document.getElementById("dailyIoFoot"),
    dailyIoTableWrap: document.getElementById("dailyIoTableWrap"),

    writersBadge: document.getElementById("writersBadge"),
    writersSubHint: document.getElementById("writersSubHint"),
    writersListHost: document.getElementById("writersListHost"),

    wearChartTitle: document.getElementById("wearChartTitle"),
    wearWindowBadge: document.getElementById("wearWindowBadge"),
    wearChartHost: document.getElementById("wearChartHost"),
    wearLegendHost: document.getElementById("wearLegendHost"),
    wearTableBtn: document.getElementById("wearTableBtn"),
    wearTableWrap: document.getElementById("wearTableWrap"),

    diagCardTitle: document.getElementById("diagCardTitle"),
    diagBadge: document.getElementById("diagBadge"),
    diagBody: document.getElementById("diagBody"),

    sysUptimePill: document.getElementById("sysUptimePill"),
    sysLoadAvgPill: document.getElementById("sysLoadAvgPill"),
    sysCpuCoresHint: document.getElementById("sysCpuCoresHint"),
    sysCpuVal: document.getElementById("sysCpuVal"),
    sysCpuBreakSub: document.getElementById("sysCpuBreakSub"),
    sysMemTotalHint: document.getElementById("sysMemTotalHint"),
    sysMemVal: document.getElementById("sysMemVal"),
    sysMemDetailSub: document.getElementById("sysMemDetailSub"),
    sysProcsHint: document.getElementById("sysProcsHint"),
    sysLoadVal: document.getElementById("sysLoadVal"),
    sysLoadSub: document.getElementById("sysLoadSub"),
    sysNicHint: document.getElementById("sysNicHint"),
    sysNetRxVal: document.getElementById("sysNetRxVal"),
    sysNetTxVal: document.getElementById("sysNetTxVal"),
    sysTempSummarySub: document.getElementById("sysTempSummarySub"),
    sysLoadWindowBadge: document.getElementById("sysLoadWindowBadge"),
    sysLoadChartHost: document.getElementById("sysLoadChartHost"),
    sysLoadLegendHost: document.getElementById("sysLoadLegendHost"),
    sysLoadTableBtn: document.getElementById("sysLoadTableBtn"),
    sysLoadTableWrap: document.getElementById("sysLoadTableWrap"),
    sysNetWindowBadge: document.getElementById("sysNetWindowBadge"),
    sysNetChartHost: document.getElementById("sysNetChartHost"),
    sysNetLegendHost: document.getElementById("sysNetLegendHost"),
    sysNetTableBtn: document.getElementById("sysNetTableBtn"),
    sysNetTableWrap: document.getElementById("sysNetTableWrap"),
    sysTempBadge: document.getElementById("sysTempBadge"),
    sysSensorsBody: document.getElementById("sysSensorsBody"),

    diskSummaryPills: document.getElementById("diskSummaryPills"),
    disksHealthGrid: document.getElementById("disksHealthGrid"),

    trendSummaryPills: document.getElementById("trendSummaryPills"),
    heatmapContainer: document.getElementById("heatmapContainer"),
    monthlyChartTitle: document.getElementById("monthlyChartTitle"),
    monthlyChart: document.getElementById("monthlyChart"),
    monthlyTableToggle: document.getElementById("monthlyTableToggle"),
    monthlyTableWrap: document.getElementById("monthlyTableWrap"),
    eventScopeAll: document.getElementById("eventScopeAll"),
    eventScopeCurrent: document.getElementById("eventScopeCurrent"),
    eventList: document.getElementById("eventList"),

    verText: document.getElementById("verText"),
    lastScan: document.getElementById("lastScan"),
    consentFooterBtn: document.getElementById("consentFooterBtn"),
    donateFab: document.getElementById("donateFab"),
    donateFooterBtn: document.getElementById("donateFooterBtn"),
    donateModal: document.getElementById("donateModal"),
    donateQr: document.getElementById("donateQr"),
    consentModal: document.getElementById("consentModal"),
    consentCloseForm: document.getElementById("consentCloseForm"),
    consentStatusPill: document.getElementById("consentStatusPill"),
    consentAgreeCheck: document.getElementById("consentAgreeCheck"),
    consentErrorMsg: document.getElementById("consentErrorMsg"),
    consentConfirmBtn: document.getElementById("consentConfirmBtn"),
    settingsModal: document.getElementById("settingsModal"),
    settingsForm: document.getElementById("settingsForm"),
    setEndurance: document.getElementById("setEndurance"),
    setSpikeMult: document.getElementById("setSpikeMult"),
    setDailyWarnGB: document.getElementById("setDailyWarnGB"),
    setTempHDD: document.getElementById("setTempHDD"),
    setTempNVMe: document.getElementById("setTempNVMe"),
    setStandby: document.getElementById("setStandby"),
    setRetentionDays: document.getElementById("setRetentionDays"),
    setFlushMin: document.getElementById("setFlushMin"),
    setIdlePowerSave: document.getElementById("setIdlePowerSave"),
    setEnableProcessIO: document.getElementById("setEnableProcessIO"),
    setQuietAccessLog: document.getElementById("setQuietAccessLog"),
    setMaskHost: document.getElementById("setMaskHost"),
    setMaskModel: document.getElementById("setMaskModel"),
    runtimeDiagStats: document.getElementById("runtimeDiagStats"),
    pruneNowBtn: document.getElementById("pruneNowBtn"),
    settingsStatus: document.getElementById("settingsStatus"),
    settingsResetBtn: document.getElementById("settingsResetBtn"),
    settingsSaveBtn: document.getElementById("settingsSaveBtn"),
    reportModal: document.getElementById("reportModal"),
    reportPosterPane: document.getElementById("reportPosterPane"),
    reportTextPane: document.getElementById("reportTextPane"),
    posterThemeGroup: document.getElementById("posterThemeGroup"),
    reportMaskHostCheck: document.getElementById("reportMaskHostCheck"),
    reportMaskModelCheck: document.getElementById("reportMaskModelCheck"),
    reportPosterCanvas: document.getElementById("reportPosterCanvas"),
    posterFeedback: document.getElementById("posterFeedback"),
    copyPosterImgBtn: document.getElementById("copyPosterImgBtn"),
    downloadPosterPngBtn: document.getElementById("downloadPosterPngBtn"),
    reportMarkdownCode: document.getElementById("reportMarkdownCode"),
    textCopyFeedback: document.getElementById("textCopyFeedback"),
    downloadReportJsonBtn: document.getElementById("downloadReportJsonBtn"),
    downloadReportMdBtn: document.getElementById("downloadReportMdBtn"),
    copyReportMdBtn: document.getElementById("copyReportMdBtn"),
    chartTooltip: document.getElementById("chartTooltip"),
  };

  const state = {
    liveEnabled: true,
    refreshMs: 5000,
    enduranceFactor: 1000,
    settings: {
      endurance_factor: 1000,
      temp_warn_hdd: 52,
      temp_warn_nvme: 65,
      spike_multiplier: 2.5,
      daily_write_warn_gb: 20,
      respect_standby: true,
      retention_days: 180,
      flush_interval_min: 5,
      idle_power_save: true,
      enable_process_io: true,
      quiet_access_log: true,
      report_mask_hostname: true,
      report_mask_model_tail: false,
    },
    liveTimer: null,
    overall: "unknown",
    generatedAt: null,
    devices: [],
    diskIO: [],
    dailyIO: null,
    dailyIoDays: 30,
    dailyIoDevice: "",
    writers: null,
    writersPeriod: "live",
    writersReqSeq: 0,
    system: null,
    currentDevice: null,
    wearDays: 90,
    partCompareMode: "24h",
    diskFilter: "all",
    eventScope: "all",
    bpsTableOpen: false,
    iopsTableOpen: false,
    dailyIoTableOpen: false,
    wearTableOpen: false,
    sysLoadTableOpen: false,
    sysNetTableOpen: false,
    monthlyTableOpen: false,
    reportTab: "poster",
    posterTheme: "obsidian",
    reportData: null,
    consentAccepted: false,
    consentAcceptedAt: "",
    consentMandatory: false,
    isolatedSeries: { bps: null, iops: null, wear: null, sysload: null, sysnet: null },
    activeHoverChart: null,
    historyAbort: null,
    lastFetch: { health: 0, io: 0, system: 0, writers: 0, history: 0, events: 0 },
  };

  // ---------- 基础格式化工具 ----------

  function safeLevel(level) {
    return level === "ok" || level === "warn" || level === "crit" ? level : "unknown";
  }

  function escapeHtml(s) {
    if (s == null) return "";
    return String(s).replace(/[&<>"']/g, (c) => ({
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#39;",
    }[c]));
  }

  function pad2(n) {
    return n < 10 ? "0" + n : String(n);
  }

  function fmtDateTime(iso) {
    if (!iso) return "—";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    return (
      d.getFullYear() + "-" + pad2(d.getMonth() + 1) + "-" + pad2(d.getDate()) + " " +
      pad2(d.getHours()) + ":" + pad2(d.getMinutes()) + ":" + pad2(d.getSeconds())
    );
  }

  function fmtShortDate(iso) {
    if (!iso) return "";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return "";
    return pad2(d.getMonth() + 1) + "-" + pad2(d.getDate());
  }

  function fmtClock(iso) {
    if (!iso) return "";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return "";
    return pad2(d.getHours()) + ":" + pad2(d.getMinutes()) + ":" + pad2(d.getSeconds());
  }

  function fmtNowClock() {
    const d = new Date();
    return pad2(d.getHours()) + ":" + pad2(d.getMinutes()) + ":" + pad2(d.getSeconds());
  }

  function fmtBytesPerSec(v) {
    if (v == null || Number.isNaN(v)) return "—";
    if (v >= 1e9) return (v / 1e9).toFixed(2) + " GB/s";
    if (v >= 1e6) return (v / 1e6).toFixed(2) + " MB/s";
    if (v >= 1e3) return (v / 1e3).toFixed(1) + " KB/s";
    return v.toFixed(1).replace(/\.0$/, "") + " B/s";
  }

  // 统一使用直观日常单位（KB / MB / GB / TB），避免 MiB / GiB 混用造成普通用户困惑
  function fmtBytesParts(bytes) {
    if (bytes == null || Number.isNaN(bytes)) return { num: "—", unit: "" };
    if (bytes <= 0) return { num: "0", unit: "B" };
    if (bytes >= 1e12) return { num: (bytes / 1e12).toFixed(2), unit: "TB" };
    if (bytes >= 1e9) return { num: (bytes / 1e9).toFixed(2), unit: "GB" };
    if (bytes >= 1e6) return { num: (bytes / 1e6).toFixed(1), unit: "MB" };
    if (bytes >= 1e3) return { num: (bytes / 1e3).toFixed(1), unit: "KB" };
    return { num: String(Math.round(bytes)), unit: "B" };
  }

  function fmtMiBParts(v) {
    if (v == null || Number.isNaN(v)) return { num: "—", unit: "" };
    return fmtBytesParts(v * 1024 * 1024);
  }

  function fmtMiB(v) {
    const p = fmtMiBParts(v);
    return p.unit ? p.num + " " + p.unit : p.num;
  }

  function fmtIops(v) {
    if (v == null || Number.isNaN(v)) return "—";
    return v.toFixed(1) + " 次/秒";
  }

  function fmtHoursAsAge(hours) {
    if (!hours || hours <= 0) return "—";
    if (hours < 24) return Math.round(hours) + " 小时";
    const days = Math.floor(hours / 24);
    if (days < 30) return days + " 天";
    const years = Math.floor(days / 365);
    const months = Math.floor((days % 365) / 30);
    if (years === 0) return months + " 个月";
    if (months === 0) return years + " 年";
    return years + " 年 " + months + " 个月";
  }

  function levelRank(l) {
    return { unknown: 0, ok: 1, warn: 2, crit: 3 }[l] || 0;
  }

  function typLevel(v) {
    if (v == null || v <= 0) return "unknown";
    if (v >= 11) return "crit";
    if (v >= 9) return "warn";
    return "ok";
  }

  function typLabel(v) {
    if (v == null || v < 0) return "不支持";
    if (v === 0) return "暂无数据";
    if (v >= 11) return "第 " + v + " 档 · 超出上限";
    return "第 " + v + " 档 · " + (v - 1) * 10 + "%~" + v * 10 + "%";
  }

  function typShort(v) {
    if (v == null || v < 0) return "不支持";
    if (v === 0) return "无数据";
    if (v >= 11) return "超限(" + v + ")";
    return v + "档 (" + (v - 1) * 10 + "~" + v * 10 + "%)";
  }

  function typWidth(v) {
    if (v == null || v < 1) return 0;
    return (Math.min(v, 11) / 11) * 100;
  }

  function levelIconSvg(level) {
    const lvl = safeLevel(level);
    if (lvl === "ok") {
      return '<svg class="i sm" viewBox="0 0 24 24"><path d="M20 6 9 17l-5-5"/></svg>';
    }
    if (lvl === "warn") {
      return '<svg class="i sm" viewBox="0 0 24 24"><path d="M12 9v4M12 17h.01"/><path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0Z"/></svg>';
    }
    if (lvl === "crit") {
      return '<svg class="i sm" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M15 9l-6 6M9 9l6 6"/></svg>';
    }
    return '<svg class="i sm" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M12 12v.01"/></svg>';
  }

  function dwpdClass(v) {
    if (v == null) return "unknown";
    if (v >= 1) return "crit";
    if (v >= 0.3) return "warn";
    return "ok";
  }

  function copyText(text, btnEl) {
    const done = () => {
      if (!btnEl) return;
      const orig = btnEl.textContent;
      btnEl.textContent = "已复制";
      setTimeout(() => { btnEl.textContent = orig; }, 1600);
    };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done).catch(() => fallbackCopy(text, done));
    } else {
      fallbackCopy(text, done);
    }
  }

  function fallbackCopy(text, done) {
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    try { document.execCommand("copy"); } catch (e) {}
    ta.remove();
    done();
  }

  function markTick() {
    if (els.lastTickTime) els.lastTickTime.textContent = fmtNowClock();
  }

  // ---------- Tooltip ----------

  function showTooltip(clientX, clientY, html) {
    const tt = els.chartTooltip;
    if (!tt) return;
    tt.innerHTML = html;
    tt.hidden = false;

    const vw = window.innerWidth;
    const vh = window.innerHeight;
    const rect = tt.getBoundingClientRect();
    let left = clientX + 14;
    let top = clientY - rect.height - 12;
    if (left + rect.width > vw - 12) left = clientX - rect.width - 14;
    if (left < 12) left = 12;
    if (top < 12) top = clientY + 18;
    if (top + rect.height > vh - 12) top = vh - rect.height - 12;
    tt.style.left = left + "px";
    tt.style.top = top + "px";
  }

  function showTooltipForEl(el, html) {
    const r = el.getBoundingClientRect();
    showTooltip(r.left + r.width / 2, r.top, html);
  }

  function hideTooltip() {
    if (els.chartTooltip) els.chartTooltip.hidden = true;
  }

  // ---------- 连接状态与错误横幅 ----------

  function setConn(kind, pillText, bannerText) {
    const safeKind = safeLevel(kind);
    if (els.connPill) els.connPill.className = "status-pill " + safeKind;
    if (els.connText) els.connText.textContent = pillText;
    if (els.connBanner && els.connBannerText) {
      if (bannerText) {
        els.connBannerText.textContent = bannerText;
        els.connBanner.hidden = false;
      } else {
        els.connBanner.hidden = true;
        els.connBannerText.textContent = "";
      }
    }
  }

  // ---------- 主题切换 ----------

  function getTheme() {
    let palette = "gold";
    let modePref = "auto";
    try {
      const p = localStorage.getItem("eg-palette");
      const m = localStorage.getItem("eg-mode-pref");
      if (p === "gold" || p === "mint") palette = p;
      if (m === "dark" || m === "light" || m === "auto") modePref = m;
    } catch (e) {}
    return { palette, modePref };
  }

  function resolveMode(modePref) {
    if (modePref === "auto") {
      return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
    }
    return modePref;
  }

  function applyTheme(t) {
    document.documentElement.setAttribute("data-palette", t.palette);
    document.documentElement.setAttribute("data-mode", resolveMode(t.modePref));
    try {
      localStorage.setItem("eg-palette", t.palette);
      localStorage.setItem("eg-mode-pref", t.modePref);
    } catch (e) {}
    document.querySelectorAll("[data-set-palette]").forEach((b) => {
      const active = b.getAttribute("data-set-palette") === t.palette;
      b.classList.toggle("active", active);
      b.setAttribute("aria-pressed", String(active));
    });
    document.querySelectorAll("[data-set-mode]").forEach((b) => {
      const active = b.getAttribute("data-set-mode") === t.modePref;
      b.classList.toggle("active", active);
      b.setAttribute("aria-pressed", String(active));
    });
  }

  function initTheme() {
    applyTheme(getTheme());

    document.querySelectorAll("[data-set-palette]").forEach((b) => {
      b.addEventListener("click", () => {
        const t = getTheme();
        t.palette = b.getAttribute("data-set-palette");
        applyTheme(t);
      });
    });
    document.querySelectorAll("[data-set-mode]").forEach((b) => {
      b.addEventListener("click", () => {
        const t = getTheme();
        t.modePref = b.getAttribute("data-set-mode");
        applyTheme(t);
      });
    });

    if (window.matchMedia) {
      const mq = window.matchMedia("(prefers-color-scheme: dark)");
      const onChange = () => {
        const t = getTheme();
        if (t.modePref === "auto") applyTheme(t);
      };
      if (mq.addEventListener) mq.addEventListener("change", onChange);
      else if (mq.addListener) mq.addListener(onChange);
    }

    const btn = els.themeBtn;
    const panel = els.themePanel;
    if (!btn || !panel) return;

    const hasNativePopover = Object.hasOwn(HTMLElement.prototype, "popover");
    if (hasNativePopover) {
      btn.setAttribute("popovertarget", "themePanel");
      panel.addEventListener("toggle", (e) => {
        btn.setAttribute("aria-expanded", String(e.newState === "open"));
      });
    } else {
      panel.removeAttribute("popover");
      const setOpen = (open) => {
        panel.classList.toggle("open", open);
        btn.setAttribute("aria-expanded", String(open));
      };
      btn.addEventListener("click", (e) => {
        e.stopPropagation();
        setOpen(!panel.classList.contains("open"));
      });
      document.addEventListener("click", (e) => {
        if (panel.classList.contains("open") && !panel.contains(e.target) && !btn.contains(e.target)) {
          setOpen(false);
        }
      });
      document.addEventListener("keydown", (e) => {
        if (e.key === "Escape" && panel.classList.contains("open")) {
          setOpen(false);
          btn.focus();
        }
      });
    }
  }

  // ---------- 区块锚点导航（避免滚轮被 scrollIntoView 抢占） ----------

  function initSectionNav() {
    const nav = els.sectionNav;
    if (!nav) return;
    const scroller = els.navScroller;
    const links = Array.from(nav.querySelectorAll(".nav-pill"));
    const setActive = (id, syncHorizontalScroll) => {
      links.forEach((a) => {
        const match = a.getAttribute("data-sec") === id;
        a.classList.toggle("active", match);
        if (match && syncHorizontalScroll && scroller && scroller.scrollWidth > scroller.clientWidth) {
          const left = a.offsetLeft - scroller.scrollLeft;
          const right = left + a.offsetWidth;
          if (left < 0) scroller.scrollLeft += left - 12;
          else if (right > scroller.clientWidth) scroller.scrollLeft += right - scroller.clientWidth + 12;
        }
      });
    };

    links.forEach((a) => {
      a.addEventListener("click", (e) => {
        const id = a.getAttribute("data-sec");
        const target = id ? document.getElementById(id) : null;
        if (!target) return;
        e.preventDefault();
        setActive(id, true);
        const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
        target.scrollIntoView({ behavior: reduced ? "auto" : "smooth", block: "start" });
      });
    });

    if (typeof IntersectionObserver !== "undefined") {
      const sections = links.map((a) => document.getElementById(a.getAttribute("data-sec"))).filter(Boolean);
      const observer = new IntersectionObserver((entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) setActive(entry.target.id, true);
        });
      }, { rootMargin: "-25% 0px -60% 0px", threshold: 0 });
      sections.forEach((sec) => observer.observe(sec));

      if (scroller && !CSS.supports("animation-timeline", "scroll()") && links.length >= 2) {
        const first = links[0];
        const last = links[links.length - 1];
        const sObs = new IntersectionObserver((entries) => {
          entries.forEach((entry) => {
            if (entry.target === first) scroller.classList.toggle("more-start", entry.intersectionRatio < 1);
            if (entry.target === last) scroller.classList.toggle("more-end", entry.intersectionRatio < 1);
          });
        }, { root: scroller, threshold: 1, rootMargin: "2px" });
        sObs.observe(first);
        sObs.observe(last);
      }
    }
  }

  // ---------- 首次部署同意与免责声明弹窗 ----------

  function openConsentModal(mandatory) {
    const dialog = els.consentModal;
    if (!dialog) return;
    state.consentMandatory = mandatory;
    dialog.setAttribute("closedby", mandatory ? "none" : "any");

    if (els.consentCloseForm) els.consentCloseForm.hidden = mandatory;
    if (els.consentErrorMsg) {
      els.consentErrorMsg.hidden = true;
      els.consentErrorMsg.textContent = "";
    }
    if (els.consentStatusPill) {
      if (!mandatory && state.consentAccepted) {
        els.consentStatusPill.className = "status-badge ok";
        els.consentStatusPill.textContent = state.consentAcceptedAt
          ? "已于 " + fmtDateTime(state.consentAcceptedAt) + " 确认"
          : "已确认声明";
      } else {
        els.consentStatusPill.className = "status-badge warn";
        els.consentStatusPill.textContent = "首次部署必读声明";
      }
    }
    if (els.consentAgreeCheck) {
      els.consentAgreeCheck.checked = !mandatory && state.consentAccepted;
    }
    if (els.consentConfirmBtn) {
      els.consentConfirmBtn.textContent = mandatory ? "同意并进入仪表盘" : "已知晓并返回面板";
      els.consentConfirmBtn.disabled = mandatory && !(els.consentAgreeCheck && els.consentAgreeCheck.checked);
    }

    if (typeof dialog.showModal === "function") {
      if (!dialog.open) dialog.showModal();
    } else {
      dialog.setAttribute("open", "");
    }
  }

  function initConsentFlow() {
    const dialog = els.consentModal;
    if (!dialog) return;

    if (els.consentAgreeCheck && els.consentConfirmBtn) {
      els.consentAgreeCheck.addEventListener("change", () => {
        if (state.consentMandatory) {
          els.consentConfirmBtn.disabled = !els.consentAgreeCheck.checked;
        }
        if (els.consentAgreeCheck.checked && els.consentErrorMsg) {
          els.consentErrorMsg.hidden = true;
        }
      });
    }

    const showMandatoryErr = () => {
      if (els.consentErrorMsg) {
        els.consentErrorMsg.textContent = "首次部署使用需阅读并勾选确认以上免责声明。";
        els.consentErrorMsg.hidden = false;
      }
    };

    dialog.addEventListener("cancel", (e) => {
      if (state.consentMandatory) {
        e.preventDefault();
        showMandatoryErr();
      }
    });

    dialog.addEventListener("keydown", (e) => {
      if (e.key === "Escape" && state.consentMandatory) {
        e.preventDefault();
        showMandatoryErr();
      }
    });

    dialog.addEventListener("pointerdown", (e) => {
      if (e.target === dialog && state.consentMandatory) {
        showMandatoryErr();
      }
    });

    if (els.consentConfirmBtn) {
      els.consentConfirmBtn.addEventListener("click", () => {
        if (!state.consentMandatory) {
          if (typeof dialog.close === "function") dialog.close();
          else dialog.removeAttribute("open");
          return;
        }
        if (!(els.consentAgreeCheck && els.consentAgreeCheck.checked)) {
          if (els.consentErrorMsg) {
            els.consentErrorMsg.textContent = "请先勾选同意上述使用与免责声明。";
            els.consentErrorMsg.hidden = false;
          }
          return;
        }
        els.consentConfirmBtn.disabled = true;
        els.consentConfirmBtn.textContent = "正在记录确认…";
        fetch("/api/consent", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ accepted: true, version: "1" }),
        })
          .then((r) => {
            if (!r.ok) throw new Error("HTTP " + r.status);
            return r.json();
          })
          .then((res) => {
            state.consentAccepted = Boolean(res.accepted);
            state.consentAcceptedAt = res.accepted_at || "";
            state.consentMandatory = false;
            if (typeof dialog.close === "function") dialog.close();
            else dialog.removeAttribute("open");
          })
          .catch((err) => {
            els.consentConfirmBtn.disabled = false;
            els.consentConfirmBtn.textContent = "同意并进入仪表盘";
            if (els.consentErrorMsg) {
              els.consentErrorMsg.textContent = "保存确认状态失败（" + err.message + "），请重试。";
              els.consentErrorMsg.hidden = false;
            }
          });
      });
    }

    if (els.consentFooterBtn) {
      els.consentFooterBtn.addEventListener("click", () => openConsentModal(false));
    }

    fetch("/api/consent", { cache: "no-store" })
      .then((r) => {
        if (!r.ok) throw new Error("HTTP " + r.status);
        return r.json();
      })
      .then((res) => {
        state.consentAccepted = Boolean(res && res.accepted);
        state.consentAcceptedAt = (res && res.accepted_at) || "";
        if (!state.consentAccepted) {
          openConsentModal(true);
        }
      })
      .catch(() => {});
  }

  // ---------- 赞赏弹窗 ----------

  function initDonate() {
    const dialog = els.donateModal;
    if (!dialog) return;

    const openDialog = () => {
      if (typeof dialog.showModal === "function") {
        if (!dialog.open) dialog.showModal();
      } else {
        dialog.setAttribute("open", "");
      }
    };

    if (els.donateFab) els.donateFab.addEventListener("click", openDialog);
    if (els.donateFooterBtn) els.donateFooterBtn.addEventListener("click", openDialog);

    if (!("closedBy" in HTMLDialogElement.prototype)) {
      const outside = (e) => {
        const r = dialog.getBoundingClientRect();
        return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
      };
      let downOut = false;
      dialog.addEventListener("pointerdown", (e) => { downOut = outside(e); });
      dialog.addEventListener("pointerup", (e) => {
        if (downOut && outside(e)) dialog.close();
        downOut = false;
      });
    }

    document.querySelectorAll("[data-donate-tab]").forEach((tab) => {
      tab.addEventListener("click", () => {
        document.querySelectorAll("[data-donate-tab]").forEach((t) => {
          const active = t === tab;
          t.classList.toggle("active", active);
          t.setAttribute("aria-selected", String(active));
        });
        const key = tab.getAttribute("data-donate-tab");
        const cfg = DONATE_IMG[key];
        if (els.donateQr && cfg) {
          els.donateQr.src = cfg.src;
          els.donateQr.alt = cfg.alt;
        }
      });
    });
  }

  // ---------- 设备切换胶囊 ----------

  function isSmartSystemDevice(dev) {
    return Boolean(dev && dev.kind && dev.kind !== "emmc");
  }

  function getActiveDevice() {
    if (!state.devices.length) return null;
    return state.devices.find((d) => d.name === state.currentDevice) || state.devices[0];
  }

  function renderDevicePills() {
    const devices = state.devices || [];
    const activeDev = getActiveDevice();
    const isBridgeFleet = devices.some((d) => d.kind === "emmc_nvme_bridge");
    const isGenericSysFleet = devices.length > 0 && devices.every((d) => d.kind === "nvme_sys" || d.kind === "sata_sys");

    if (els.cockpitTitleText) {
      if (isBridgeFleet) {
        els.cockpitTitleText.textContent = "eMMC 系统盘寿命与实时监测（BayHub 桥接）";
      } else if (isGenericSysFleet) {
        els.cockpitTitleText.textContent = "系统盘寿命与实时监测（" + (activeDev && activeDev.kind === "nvme_sys" ? "NVMe" : "SATA") + "）";
      } else {
        els.cockpitTitleText.textContent = "eMMC 系统盘寿命与实时监测";
      }
    }

    if (els.fleetSummaryPill) {
      const counts = { ok: 0, warn: 0, crit: 0 };
      devices.forEach((d) => {
        const lvl = safeLevel(d.health && d.health.level);
        if (counts[lvl] != null) counts[lvl]++;
      });
      if (!devices.length) {
        els.fleetSummaryPill.textContent = "未检测到系统盘";
      } else if (isBridgeFleet) {
        els.fleetSummaryPill.textContent = "共 " + devices.length + " 块板载 eMMC · 桥接（正常 " + counts.ok + " · 关注 " + counts.warn + " · 高危 " + counts.crit + "）";
      } else if (isGenericSysFleet) {
        els.fleetSummaryPill.textContent = "共 " + devices.length + " 块系统盘（正常 " + counts.ok + " · 关注 " + counts.warn + " · 高危 " + counts.crit + "）";
      } else {
        els.fleetSummaryPill.textContent = "共 " + devices.length + " 块 eMMC（正常 " + counts.ok + " · 关注 " + counts.warn + " · 高危 " + counts.crit + "）";
      }
    }

    if (!els.devicePills) return;
    if (!devices.length) {
      els.devicePills.innerHTML = "";
      return;
    }

    els.devicePills.innerHTML = devices.map((d) => {
      const active = d.name === state.currentDevice;
      const lvl = safeLevel(d.health && d.health.level);
      const isSmart = isSmartSystemDevice(d);
      const worstTyp = isSmart ? -1 : Math.max(d.life_time_typ_a || 0, d.life_time_typ_b || 0);
      const remain = !isSmart && worstTyp >= 11 ? "0%" : (d.health && d.health.used_percent >= 0 ? Math.max(0, 100 - d.health.used_percent) + "%" : "—");
      const rolePrefix = d.role ? d.role + " · " : "";
      return (
        '<button class="dev-pill" type="button" data-pick-dev="' + escapeHtml(d.name) + '" aria-pressed="' + active + '">' +
          '<span class="dev-pill-dot ' + lvl + '" aria-hidden="true"></span>' +
          "<span>" + escapeHtml(d.name) + "</span>" +
          '<span class="mini muted">' + escapeHtml(rolePrefix + EOL_SHORT[lvl] + " · 余" + remain) + "</span>" +
        "</button>"
      );
    }).join("");

    els.devicePills.querySelectorAll("[data-pick-dev]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const name = btn.getAttribute("data-pick-dev");
        if (name && name !== state.currentDevice) {
          const prevDev = state.currentDevice;
          state.currentDevice = name;
          if (!state.dailyIoDevice || state.dailyIoDevice === prevDev) {
            state.dailyIoDevice = name;
          }
          state.isolatedSeries = { bps: null, iops: null, wear: null };
          renderAllDeviceViews();
          loadDeviceHistoryAndStats();
          if (state.eventScope === "current") loadEvents();
        }
      });
    });
  }

  // ---------- Row 1: 4 大 Stat 面板 ----------

  function miniAreaSparkSvg(vals, color) {
    if (!vals || vals.length < 2) return "";
    const w = 240;
    const h = 22;
    const max = Math.max(1, ...vals);
    const stepX = w / (vals.length - 1);
    const coords = vals.map((v, i) => [i * stepX, h - 2 - (Math.max(0, v) / max) * (h - 4)]);
    const linePath = coords.map((c, i) => (i === 0 ? "M" : "L") + c[0].toFixed(1) + " " + c[1].toFixed(1)).join(" ");
    const areaPath = linePath + " L " + w + " " + h + " L 0 " + h + " Z";
    return (
      '<svg viewBox="0 0 ' + w + " " + h + '" preserveAspectRatio="none" aria-hidden="true">' +
        '<path d="' + areaPath + '" fill="' + color + '" opacity="0.2"></path>' +
        '<path d="' + linePath + '" fill="none" stroke="' + color + '" stroke-width="1.6"></path>' +
      "</svg>"
    );
  }

  function fmtBytesTotal(bytes) {
    if (bytes == null || Number.isNaN(bytes) || bytes <= 0) return "—";
    if (bytes >= 1e12) return (bytes / 1e12).toFixed(1) + " TB";
    if (bytes >= 1e9) return (bytes / 1e9).toFixed(1) + " GB";
    return (bytes / 1e6).toFixed(0) + " MB";
  }

  function fmtBytesPerDay(bytesPerDay) {
    if (bytesPerDay == null || Number.isNaN(bytesPerDay) || bytesPerDay <= 0) return "0 B/天";
    if (bytesPerDay >= 1e12) return (bytesPerDay / 1e12).toFixed(2) + " TB/天";
    if (bytesPerDay >= 1e9) return (bytesPerDay / 1e9).toFixed(2) + " GB/天";
    if (bytesPerDay >= 1e6) return (bytesPerDay / 1e6).toFixed(1) + " MB/天";
    if (bytesPerDay >= 1e3) return (bytesPerDay / 1e3).toFixed(1) + " KB/天";
    return Math.round(bytesPerDay) + " B/天";
  }

  function fmtRemainDays(days) {
    if (days == null || Number.isNaN(days)) return "—";
    if (days <= 0) return "0 天";
    if (days < 1) return "约 " + Math.max(1, Math.round(days * 24)) + " 小时";
    if (days < 45) return "约 " + days.toFixed(1).replace(/\.0$/, "") + " 天";
    if (days < 365) return "约 " + (days / 30.4375).toFixed(1) + " 个月";
    if (days <= 36500) return "约 " + (days / 365.25).toFixed(1) + " 年";
    return "> 100 年";
  }

  // v0.3.2：支持原生 eMMC（长期日均 + 档位校准）与 BayHub 桥接 eMMC / NVMe / SATA 系统盘（SMART 实测 TBW & 历史损耗校准）
  function calcRemainingLifespan(dev, disk, enduranceFactor) {
    const isSmart = isSmartSystemDevice(dev);
    const worstTyp = isSmart ? -1 : Math.max(dev.life_time_typ_a || 0, dev.life_time_typ_b || 0);
    const usedPct = dev.health && dev.health.used_percent >= 0 ? dev.health.used_percent : null;
    const remainPct = !isSmart && worstTyp >= 11 ? 0 : (usedPct != null ? Math.max(0, 100 - usedPct) : null);
    const sizeBytes = Number(dev.size_bytes) || 0;
    const remainFrac = remainPct != null ? remainPct / 100 : (!isSmart && dev.pre_eol_info === 1 ? 0.5 : null);

    const calibratedTierBytes = !isSmart ? (Number(disk && disk.calibrated_tier_bytes) || 0) : 0;
    const totalWrittenBytes = Number(dev.total_written_bytes) || 0;
    const powerOnHours = Number(dev.power_on_hours) || 0;

    let smartCalibrated = false;
    let totalRatedBytes = sizeBytes > 0 ? sizeBytes * enduranceFactor : 0;
    let remainBytes = (totalRatedBytes > 0 && remainFrac != null) ? totalRatedBytes * remainFrac : null;

    if (isSmart && dev.smart_available && usedPct != null && usedPct >= 2 && totalWrittenBytes > 0) {
      totalRatedBytes = totalWrittenBytes / (usedPct / 100);
      remainBytes = Math.max(0, totalRatedBytes - totalWrittenBytes);
      smartCalibrated = true;
    } else if (!isSmart && calibratedTierBytes > 0 && worstTyp >= 1 && worstTyp <= 10) {
      totalRatedBytes = calibratedTierBytes * 10;
      remainBytes = calibratedTierBytes * Math.max(0, 10 - worstTyp);
    }

    const sampleWinSec = Math.max(1, Number(disk && disk.sample_window_seconds) || 86400);
    const write24hBytes = disk ? Math.max(0, Number(disk.write_mib_24h) || 0) * 1024 * 1024 : 0;
    const instantBps = disk ? Math.max(0, Number(disk.write_bytes_per_sec) || 0) : 0;
    const dailyFrom24h = disk && sampleWinSec >= 30 ? write24hBytes * (86400 / Math.min(86400, sampleWinSec)) : 0;
    const dailyFromInstant = instantBps * 86400;
    const histDailyFromSmart = (isSmart && powerOnHours >= 24 && totalWrittenBytes > 0)
      ? (totalWrittenBytes / (powerOnHours / 24))
      : 0;

    // 优先采用后端持久化计算出的长期稳定日均写入量；首日刚装机且带 SMART 累计写入时回退展示历史通电折算日均
    let stableDaily = disk && Number(disk.stable_daily_bytes) > 0 ? Number(disk.stable_daily_bytes) : dailyFrom24h;
    let usedHistDailyFallback = false;
    if (stableDaily < 512 && histDailyFromSmart >= 512) {
      stableDaily = histDailyFromSmart;
      usedHistDailyFallback = true;
    }
    const todayWritten = disk && Number(disk.today_written_bytes) > 0 ? Number(disk.today_written_bytes) : write24hBytes;
    const conf = (disk && disk.confidence) || "low";
    const confLabel = (disk && disk.calibrated_note) || (disk && disk.confidence_label) || "样本积累中（可信度低）";
    let basisLabel = (disk && disk.basis_label) || "基于累计日均写入量预估剩余时长";

    const baseLvl = safeLevel(dev.health && dev.health.level);
    let timeText = "暂无数据";
    let level = baseLvl;
    let adjText = confLabel;
    let adjLevel = conf === "high" ? "ok" : conf === "medium" ? "warn" : "unknown";
    let instantHint = "瞬时负荷参考：等待实时采样";

    if ((!isSmart && worstTyp >= 11) || remainFrac === 0) {
      timeText = "0 天";
      level = "crit";
      adjText = isSmart ? "已用寿命达 100% · 需立即备份迁移" : "已超厂商预估上限（0x0B+）· 需立即备份迁移";
      adjLevel = "crit";
      instantHint = "提示：系统盘寿命已达上限，请优先备份数据";
    } else if (isSmart && !dev.smart_available) {
      timeText = "待 SMART 授权";
      level = "unknown";
      adjText = "开启 privileged: true 可读取寿命百分比与累计写入";
      adjLevel = "unknown";
      instantHint = disk ? ("当前实时写入 " + fmtBytesPerSec(instantBps) + "，日写入趋势不受影响") : "等待 /proc/diskstats 采样";
    } else if (isSmart && smartCalibrated) {
      const estFromHistory = powerOnHours >= 24 ? (powerOnHours / 24) * (remainPct / usedPct) : 0;
      const trackedDays = Number(disk && disk.tracked_days) || 0;
      const diskStable = disk ? Number(disk.stable_daily_bytes) || 0 : 0;
      const estFromDaily = (trackedDays >= 3 && diskStable >= 512 && remainBytes > 0) ? (remainBytes / diskStable) : 0;
      let days = 0;
      if (estFromDaily > 0 && estFromHistory > 0) {
        days = estFromDaily * 0.6 + estFromHistory * 0.4;
        basisLabel = "结合近 " + trackedDays + " 天日均与 SMART 历史损耗率";
      } else if (estFromHistory > 0) {
        days = estFromHistory;
        basisLabel = "基于 SMART 累计通电与已用损耗率推算";
      } else if (estFromDaily > 0) {
        days = estFromDaily;
        basisLabel = "基于近期日均写入与 SMART 推算 TBW";
      } else if (dev.est_remain_days != null && dev.est_remain_days > 0) {
        days = Number(dev.est_remain_days);
        basisLabel = "基于 SMART 实测损耗推算剩余服役时长";
      }
      const tbwStr = (totalRatedBytes / 1e12).toFixed(1) + " TBW";
      if (days > 0) {
        timeText = fmtRemainDays(days);
        if (days < 90) level = "crit";
        else if (days < 365 && level === "ok") level = "warn";
        adjText = "SMART 实测校准 · 累计已写 " + fmtBytesTotal(totalWrittenBytes) + "（推算 ~" + tbwStr + "）";
        adjLevel = usedPct >= 5 || trackedDays >= 7 ? "ok" : "warn";
      } else {
        timeText = "> 100 年";
        adjText = "SMART 实测校准 · 推算总耐写 ~" + tbwStr;
        adjLevel = "ok";
      }
      if (dailyFromInstant >= 512 && remainBytes > 0) {
        const instDays = remainBytes / dailyFromInstant;
        if (stableDaily >= 512 && dailyFromInstant > stableDaily * 2.5) {
          instantHint = "瞬时负荷参考：当前写入偏高（" + fmtBytesPerSec(instantBps) + "），若持续按此刻速率折合 " + fmtRemainDays(instDays);
        } else if (stableDaily >= 512 && dailyFromInstant < stableDaily * 0.6) {
          instantHint = "瞬时负荷参考：此刻处于低写空闲期（" + fmtBytesPerSec(instantBps) + "），主预估保持长期平稳";
        } else {
          instantHint = "瞬时负荷参考：当前写入速率 " + fmtBytesPerSec(instantBps) + "（此刻折合 " + fmtRemainDays(instDays) + "）";
        }
      } else {
        instantHint = dev.role === "双系统备盘"
          ? "双系统冗余备盘当前处于静默待命状态"
          : "瞬时负荷参考：当前几乎无写入，主预估基于 SMART 实测损耗保持稳定";
      }
    } else if (!sizeBytes || remainFrac == null || !disk) {
      timeText = "等待容量/写入采样";
      level = "unknown";
      adjText = "需获取设备容量及 /proc 写入计数";
      adjLevel = "unknown";
      instantHint = "等待 /proc/diskstats 采样建立基线";
    } else if (stableDaily < 512) {
      timeText = "> 100 年";
      level = "ok";
      adjText = isSmart && usedPct != null && usedPct < 2 ? "损耗极低（已用 " + usedPct + "%）· 寿命余量充沛" : confLabel;
      adjLevel = "ok";
      instantHint = "瞬时负荷参考：当前写入极低，寿命余量充沛";
    } else {
      const days = remainBytes / stableDaily;
      timeText = fmtRemainDays(days);
      if (days < 90) level = "crit";
      else if (days < 365 && level === "ok") level = "warn";

      if (dailyFromInstant >= 512) {
        const instDays = remainBytes / dailyFromInstant;
        if (dailyFromInstant > stableDaily * 2.5) {
          instantHint = "瞬时负荷参考：当前写入偏高（" + fmtBytesPerSec(instantBps) + "），若持续按此刻速率折合 " + fmtRemainDays(instDays);
        } else if (dailyFromInstant < stableDaily * 0.6) {
          instantHint = "瞬时负荷参考：此刻处于低写空闲期（" + fmtBytesPerSec(instantBps) + "），主预估保持长期平稳";
        } else {
          instantHint = "瞬时负荷参考：当前写入与日均基本持平（此刻折合 " + fmtRemainDays(instDays) + "）";
        }
      } else {
        instantHint = "瞬时负荷参考：当前几乎无写入，主预估基于长期日均保持稳定";
      }
    }

    return {
      isSmart,
      smartCalibrated,
      usedHistDailyFallback,
      remainPct,
      remainBytes,
      totalRatedBytes,
      effectiveDailyBytes: stableDaily,
      todayWritten,
      dailyFrom24h,
      dailyFromInstant,
      instantBps,
      write24hBytes,
      basisLabel,
      timeText,
      level,
      adjText,
      adjLevel,
      instantHint,
      worstTyp,
    };
  }

  function lifespanRingSvg(pct, lvl) {
    const radius = 38;
    const circ = 2 * Math.PI * radius;
    const validPct = pct != null ? Math.min(100, Math.max(0, pct)) : 0;
    const offset = circ * (1 - validPct / 100);
    const labelPct = pct != null ? pct + "%" : "--";
    return (
      '<svg class="lifespan-ring-svg" viewBox="0 0 96 96" aria-hidden="true">' +
        '<circle class="lifespan-ring-bg" cx="48" cy="48" r="' + radius + '"></circle>' +
        '<circle class="lifespan-ring-arc ' + safeLevel(lvl) + '" cx="48" cy="48" r="' + radius + '" stroke-dasharray="' + circ.toFixed(1) + '" stroke-dashoffset="' + offset.toFixed(1) + '"></circle>' +
      "</svg>" +
      '<div class="lifespan-ring-center">' +
        '<strong class="lifespan-ring-pct">' + escapeHtml(labelPct) + "</strong>" +
        '<span class="lifespan-ring-sub">剩余健康</span>' +
      "</div>"
    );
  }

  function renderTopStats() {
    const dev = getActiveDevice();
    const diskGroup = getActiveDiskGroup();
    const disk = diskGroup ? diskGroup.disk : null;

    if (dev) {
      const isSmart = isSmartSystemDevice(dev);
      const lvl = safeLevel(dev.health && dev.health.level);
      const worstTyp = isSmart ? -1 : Math.max(dev.life_time_typ_a || 0, dev.life_time_typ_b || 0);
      const calc = calcRemainingLifespan(dev, disk, state.enduranceFactor);

      if (els.enduranceWrap) els.enduranceWrap.hidden = Boolean(calc.smartCalibrated);
      if (els.smartCalibBadge) els.smartCalibBadge.hidden = !calc.smartCalibrated;
      if (els.lifespanRateLabel) {
        els.lifespanRateLabel.textContent = calc.usedHistDailyFallback ? "历史折算日均写入" : "长期稳定日均写入";
      }
      if (els.lifespanBudgetLabel) {
        els.lifespanBudgetLabel.textContent = calc.smartCalibrated ? "推算剩余可写额度" : "理论剩余可写额度";
      }

      if (els.lifespanDevTag) {
        const roleTag = dev.role ? " (" + dev.role + ")" : "";
        els.lifespanDevTag.textContent = dev.name + roleTag + (dev.model ? " · " + dev.model : "");
      }
      if (els.lifespanRingHost) {
        els.lifespanRingHost.innerHTML = lifespanRingSvg(calc.remainPct, calc.level);
      }
      if (els.lifespanBasisKicker) {
        els.lifespanBasisKicker.textContent = calc.basisLabel;
      }
      if (els.lifespanRemainTime) {
        els.lifespanRemainTime.textContent = calc.timeText;
        els.lifespanRemainTime.className = "lifespan-big " + calc.level;
      }
      if (els.lifespanAdjustBadge) {
        els.lifespanAdjustBadge.textContent = calc.adjText;
        els.lifespanAdjustBadge.className = "lifespan-adj-badge " + calc.adjLevel;
      }
      if (els.lifespanInstantHint) {
        els.lifespanInstantHint.textContent = calc.instantHint;
      }
      if (els.lifespanRateVal) {
        els.lifespanRateVal.textContent = (disk || calc.usedHistDailyFallback) ? fmtBytesPerDay(calc.effectiveDailyBytes) : "—";
        if (calc.usedHistDailyFallback) {
          els.lifespanRateVal.title = "基于 SMART 累计写入 " + fmtBytesTotal(dev.total_written_bytes) + " ÷ 已通电 " + fmtHoursAsAge(dev.power_on_hours);
        } else if (disk && (disk.avg_daily_bytes_7d > 0 || disk.avg_daily_bytes_30d > 0)) {
          els.lifespanRateVal.title = "近 7 天日均 " + fmtBytesPerDay(disk.avg_daily_bytes_7d) + " · 近 30 天日均 " + fmtBytesPerDay(disk.avg_daily_bytes_30d);
        }
      }
      if (els.lifespanInstantVs24h) {
        const tdParts = fmtBytesParts(calc.todayWritten);
        els.lifespanInstantVs24h.textContent = disk
          ? tdParts.num + " " + tdParts.unit + " · " + fmtBytesPerSec(disk.write_bytes_per_sec)
          : "—";
      }
      if (els.lifespanBudgetVal) {
        if (calc.totalRatedBytes > 0) {
          const remStr = calc.remainBytes != null ? fmtBytesTotal(calc.remainBytes) : "—";
          const totStr = fmtBytesTotal(calc.totalRatedBytes);
          const remParts = remStr.split(" ");
          const totParts = totStr.split(" ");
          els.lifespanBudgetVal.textContent = remParts.length === 2 && totParts.length === 2 && remParts[1] === totParts[1]
            ? remParts[0] + " / " + totParts[0] + " " + totParts[1]
            : remStr + " / " + totStr;
        } else {
          els.lifespanBudgetVal.textContent = "容量未知";
        }
      }

      els.statEolPanel.className = "gpanel stat-panel status-solid " + lvl;
      els.statEolVal.textContent = EOL_SHORT[lvl] || "无数据";
      if (isSmart) {
        if (els.statEolTitle) els.statEolTitle.textContent = "SMART 健康状态";
        els.statEolRaw.textContent = dev.smart_available
          ? (dev.kind === "sata_sys" ? "ATA " + (dev.raw_pre_eol_info || "SMART") : "NVMe " + (dev.raw_pre_eol_info || "0x00"))
          : "待授权";
        if (dev.smart_available) {
          const sparePart = dev.available_spare != null ? "备用块 " + dev.available_spare + "%" : "";
          const tempPart = dev.temp_c > 0 ? "温度 " + dev.temp_c.toFixed(0) + " °C" : "";
          const joined = [sparePart, tempPart].filter(Boolean).join(" · ");
          els.statEolSub.textContent = joined || (dev.health && dev.health.level_label) || "正常";
        } else {
          els.statEolSub.textContent = "需开启 privileged: true 读取 SMART";
        }

        if (els.statTierTitle) els.statTierTitle.textContent = "磨损与备用块状态";
        const usedP = dev.health && dev.health.used_percent >= 0 ? dev.health.used_percent : null;
        if (els.statTierBadge) {
          els.statTierBadge.textContent = usedP != null
            ? ("已用 " + usedP + "%" + (dev.temp_c > 0 ? " · " + dev.temp_c.toFixed(0) + "°C" : ""))
            : "待授权";
        }
        if (els.statTierBody) {
          if (dev.smart_available && usedP != null) {
            const uLvl = usedP >= 95 ? "crit" : usedP >= 80 ? "warn" : "ok";
            const uW = Math.min(100, Math.max(usedP > 0 ? 4 : 0, usedP));
            let row2 = "";
            if (dev.available_spare != null) {
              const sp = Math.min(100, Math.max(0, Number(dev.available_spare)));
              const spLvl = sp <= 10 ? "crit" : sp <= 20 ? "warn" : "ok";
              row2 = '<div class="bar-row"><span class="lab">备用闪存块</span><span class="bar-track"><span class="bar-fill ' + spLvl + '" style="width:' + sp.toFixed(1) + '%"></span></span><span class="val">' + sp + "%</span></div>";
            } else {
              row2 = '<div class="bar-row"><span class="lab">累计写入</span><span class="bar-track"><span class="bar-fill ok" style="width:' + uW.toFixed(1) + '%"></span></span><span class="val">' + escapeHtml(fmtBytesTotal(dev.total_written_bytes)) + "</span></div>";
            }
            els.statTierBody.innerHTML =
              '<div class="dev-bars">' +
                '<div class="bar-row"><span class="lab">已用寿命</span><span class="bar-track"><span class="bar-fill ' + uLvl + '" style="width:' + uW.toFixed(1) + '%"></span></span><span class="val">' + usedP + "%</span></div>" +
                row2 +
              "</div>";
          } else {
            els.statTierBody.innerHTML = '<div class="empty-inline">需开启 privileged 读取 SMART 磨损</div>';
          }
        }
      } else {
        if (els.statEolTitle) els.statEolTitle.textContent = "官方预寿命状态";
        els.statEolRaw.textContent = dev.raw_pre_eol_info ? "EOL " + dev.raw_pre_eol_info : "—";
        if (worstTyp >= 11 && dev.pre_eol_info === 1) {
          els.statEolSub.textContent = "固件预寿命仍报正常，但 life_time 已超上限";
        } else {
          els.statEolSub.textContent = dev.health && dev.health.level_label ? dev.health.level_label : "暂无结论";
        }

        if (els.statTierTitle) els.statTierTitle.textContent = "高速缓存 / 主存磨损";
        if (els.statTierBadge) {
          els.statTierBadge.textContent = worstTyp > 0 ? "最高 " + typShort(worstTyp) : "无读数";
        }
        if (els.statTierBody) {
          els.statTierBody.innerHTML =
            '<div class="dev-bars">' +
              '<div class="bar-row"><span class="lab">高速缓存 (A)</span><span class="bar-track"><span class="bar-fill ' + typLevel(dev.life_time_typ_a) + '" style="width:' + typWidth(dev.life_time_typ_a).toFixed(1) + '%"></span></span><span class="val">' + escapeHtml(typShort(dev.life_time_typ_a)) + "</span></div>" +
              '<div class="bar-row"><span class="lab">主存区 (B)</span><span class="bar-track"><span class="bar-fill ' + typLevel(dev.life_time_typ_b) + '" style="width:' + typWidth(dev.life_time_typ_b).toFixed(1) + '%"></span></span><span class="val">' + escapeHtml(typShort(dev.life_time_typ_b)) + "</span></div>" +
            "</div>";
        }
      }
    } else {
      if (els.enduranceWrap) els.enduranceWrap.hidden = false;
      if (els.smartCalibBadge) els.smartCalibBadge.hidden = true;
      if (els.lifespanRateLabel) els.lifespanRateLabel.textContent = "长期稳定日均写入";
      if (els.lifespanBudgetLabel) els.lifespanBudgetLabel.textContent = "理论剩余可写额度";
      if (els.statEolTitle) els.statEolTitle.textContent = "官方预寿命状态";
      if (els.statTierTitle) els.statTierTitle.textContent = "高速缓存 / 主存磨损";
      if (els.lifespanDevTag) els.lifespanDevTag.textContent = "未发现设备";
      if (els.lifespanRingHost) els.lifespanRingHost.innerHTML = lifespanRingSvg(null, "unknown");
      if (els.lifespanRemainTime) {
        els.lifespanRemainTime.textContent = "未检测设备";
        els.lifespanRemainTime.className = "lifespan-big unknown";
      }
      if (els.lifespanAdjustBadge) {
        els.lifespanAdjustBadge.textContent = "未检测到板载 eMMC";
        els.lifespanAdjustBadge.className = "lifespan-adj-badge unknown";
      }
      if (els.lifespanInstantHint) els.lifespanInstantHint.textContent = "当前设备可能使用独立系统盘，请查看下方物理硬盘健康";
      if (els.lifespanRateVal) els.lifespanRateVal.textContent = "—";
      if (els.lifespanInstantVs24h) els.lifespanInstantVs24h.textContent = "—";
      if (els.lifespanBudgetVal) els.lifespanBudgetVal.textContent = "—";

      els.statEolPanel.className = "gpanel stat-panel status-solid unknown";
      els.statEolVal.textContent = "未检测";
      els.statEolRaw.textContent = "—";
      els.statEolSub.textContent = "未发现板载 eMMC 设备";
      if (els.statTierBadge) els.statTierBadge.textContent = "—";
      if (els.statTierBody) els.statTierBody.innerHTML = '<div class="empty-inline">暂无设备寄存器</div>';
    }

    if (disk) {
      const parts24 = fmtMiBParts(disk.write_mib_24h);
      els.statWrite24Val.textContent = parts24.num;
      els.statWrite24Unit.textContent = parts24.unit;
      const winSec = Number(disk.sample_window_seconds) || 0;
      let winTag = "";
      if (winSec > 0 && winSec < 23 * 3600) {
        if (winSec < 60) winTag = " · 已录 " + Math.max(1, Math.round(winSec)) + "秒";
        else if (winSec < 3600) winTag = " · 已录 " + Math.round(winSec / 60) + "分";
        else winTag = " · 已录 " + (winSec / 3600).toFixed(1) + "h";
      }
      els.statWriteRateHint.textContent = "速度 " + fmtBytesPerSec(disk.write_bytes_per_sec) + winTag;
      els.statWriteSpark.innerHTML = miniAreaSparkSvg((disk.series || []).map((p) => Number(p.bps) || 0), "var(--good)");

      const dwpd = disk.dwpd_24h;
      const dCls = dwpdClass(dwpd);
      if (dwpd == null) {
        els.statDwpdVal.textContent = "—";
      } else if (dwpd < 1) {
        const pct = dwpd * 100;
        els.statDwpdVal.textContent = (pct > 0 && pct < 0.1 ? pct.toFixed(2) : pct.toFixed(1)) + "%";
      } else {
        els.statDwpdVal.textContent = dwpd.toFixed(2) + "×";
      }
      els.statDwpdVal.className = "stat-big " + dCls;
      els.statIopsHint.textContent = fmtIops(disk.iops);
      const dwpdBasis = disk.dwpd_extrapolated ? "（折算日均）" : "";
      els.statDwpdSub.textContent = dwpd == null
        ? "容量未知"
        : (dwpd >= 1 ? "高负荷狂写，建议排查写入排行" : dwpd >= 0.3 ? "写入偏高，建议留意日志目录" : "温和负荷") + dwpdBasis + " · DWPD " + dwpd.toFixed(3) + "×";
    } else {
      els.statWrite24Val.textContent = "—";
      els.statWrite24Unit.textContent = "";
      els.statWriteRateHint.textContent = "等待 /proc";
      els.statWriteSpark.innerHTML = "";
      els.statDwpdVal.textContent = "—";
      els.statDwpdVal.className = "stat-big unknown";
      els.statIopsHint.textContent = "—";
      els.statDwpdSub.textContent = "等待 /proc/diskstats";
    }
  }

  // ---------- Row 2: 多系列面积折线图 + Grafana 风格 Last/Mean/Max 统计表 ----------

  function getActiveDiskGroup() {
    const list = state.diskIO || [];
    if (!list.length) return null;
    const groups = [];
    let cur = null;
    list.forEach((d) => {
      if (d.kind === "disk") {
        cur = { disk: d, parts: [] };
        groups.push(cur);
      } else if (cur) {
        cur.parts.push(d);
      }
    });
    if (!groups.length) return null;
    return groups.find((g) => g.disk.device === state.currentDevice) || groups[0];
  }

  function niceMax(val) {
    if (!val || val <= 0) return 10;
    const exp = Math.pow(10, Math.floor(Math.log10(val)));
    const f = val / exp;
    let nice = 10;
    if (f <= 1.2) nice = 1.2;
    else if (f <= 1.5) nice = 1.5;
    else if (f <= 2) nice = 2;
    else if (f <= 2.5) nice = 2.5;
    else if (f <= 3) nice = 3;
    else if (f <= 4) nice = 4;
    else if (f <= 5) nice = 5;
    else if (f <= 6) nice = 6;
    else if (f <= 8) nice = 8;
    return nice * exp;
  }

  function fmtAxisTick(v, unitType) {
    if (unitType === "tier") return String(Math.round(v));
    if (unitType === "pct") return Math.round(v) + "%";
    if (unitType === "iops") {
      return v >= 100 ? v.toFixed(0) : v.toFixed(1) + " 次/秒";
    }
    if (v === 0) return "0 B/s";
    if (v >= 1e9) return (v / 1e9).toFixed(1).replace(/\.0$/, "") + " GB/s";
    if (v >= 1e6) return (v / 1e6).toFixed(1).replace(/\.0$/, "") + " MB/s";
    if (v >= 1e3) return (v / 1e3).toFixed(1).replace(/\.0$/, "") + " KB/s";
    return Math.round(v) + " B/s";
  }

  function fmtSeriesVal(v, unitType) {
    if (v == null || Number.isNaN(v)) return "—";
    if (unitType === "tier") return "第 " + v + " 档";
    if (unitType === "pct") return v.toFixed(1) + "%";
    if (unitType === "iops") return v.toFixed(1) + " 次/秒";
    return fmtBytesPerSec(v);
  }

  function renderTimeSeriesCard(opts) {
    const { key, chartHost, legendHost, tableWrap, series, unitType, windowBadge, badgeText, thresholds, yFixedMax, ariaLabel } = opts;
    if (!chartHost) return;

    const validSeries = (series || []).filter((s) => s.points && s.points.length >= 2);
    if (!validSeries.length) {
      chartHost.innerHTML = '<div class="empty-inline">等待更多采样点生成趋势曲线…</div>';
      if (legendHost) legendHost.innerHTML = "";
      if (tableWrap) tableWrap.innerHTML = "";
      if (windowBadge) windowBadge.textContent = "等待数据";
      return;
    }

    const isolatedName = state.isolatedSeries[key];
    const visibleSeries = isolatedName
      ? validSeries.filter((s) => s.name === isolatedName)
      : validSeries;
    const drawSeries = visibleSeries.length ? visibleSeries : validSeries;

    const basePts = drawSeries[0].points;
    const n = basePts.length;
    if (windowBadge && badgeText) {
      windowBadge.textContent = badgeText;
    } else if (windowBadge && n >= 2) {
      const spanSec = Math.max(0, Math.round((new Date(basePts[n - 1].t) - new Date(basePts[0].t)) / 1000));
      windowBadge.textContent = spanSec >= 60 ? "近 " + Math.round(spanSec / 60) + " 分钟" : "近 " + spanSec + " 秒";
    }

    const isCompact = Boolean(opts.compact);
    const W = isCompact ? 460 : 640;
    const H = isCompact ? 188 : 206;
    const padL = unitType === "tier" ? 36 : unitType === "pct" ? 44 : (isCompact ? 58 : 64);
    const padR = 14;
    const padT = 14;
    const padB = 24;
    const plotW = W - padL - padR;
    const plotH = H - padT - padB;

    let rawMax = 0;
    drawSeries.forEach((s) => s.points.forEach((p) => { if (p.val > rawMax) rawMax = p.val; }));
    const yMax = yFixedMax != null ? yFixedMax : niceMax(rawMax);
    const ySteps = unitType === "tier" ? [0, 3, 6, 9, 12] : [0, 0.25, 0.5, 0.75, 1].map((r) => yMax * r);

    let gridSvg = "";
    ySteps.forEach((val, idx) => {
      const ratio = val / (yMax || 1);
      const y = padT + plotH * (1 - ratio);
      gridSvg += '<line class="' + (idx === 0 ? "chart-axis-line" : "chart-gridline") + '" x1="' + padL + '" y1="' + y.toFixed(1) + '" x2="' + (W - padR) + '" y2="' + y.toFixed(1) + '"/>';
      gridSvg += '<text class="chart-tick" x="' + (padL - 8) + '" y="' + (y + 3.5).toFixed(1) + '" text-anchor="end">' + escapeHtml(fmtAxisTick(val, unitType)) + "</text>";
    });

    // 垂直时间网格线
    const isDateAxis = unitType === "tier" || opts.xFormat === "date";
    const xTickCount = Math.min(isCompact ? 4 : 6, n);
    for (let i = 0; i < xTickCount; i++) {
      const idx = Math.round((i / Math.max(1, xTickCount - 1)) * (n - 1));
      const x = padL + (idx / Math.max(1, n - 1)) * plotW;
      gridSvg += '<line class="chart-gridline" x1="' + x.toFixed(1) + '" y1="' + padT + '" x2="' + x.toFixed(1) + '" y2="' + (padT + plotH) + '"/>';
      const lbl = isDateAxis ? fmtShortDate(basePts[idx].t) : fmtClock(basePts[idx].t).slice(0, 5);
      const anchor = i === 0 ? "start" : i === xTickCount - 1 ? "end" : "middle";
      gridSvg += '<text class="chart-tick" x="' + x.toFixed(1) + '" y="' + (H - 5) + '" text-anchor="' + anchor + '">' + escapeHtml(lbl) + "</text>";
    }

    if (thresholds && thresholds.length) {
      thresholds.forEach((th) => {
        const y = padT + plotH * (1 - th.val / yMax);
        gridSvg += '<line class="chart-ref-line" x1="' + padL + '" y1="' + y.toFixed(1) + '" x2="' + (W - padR) + '" y2="' + y.toFixed(1) + '" stroke="' + th.color + '"/>';
        gridSvg += '<text class="chart-ref-label" x="' + (W - padR - 4) + '" y="' + (y - 4).toFixed(1) + '" text-anchor="end" fill="' + th.color + '">' + escapeHtml(th.label) + "</text>";
      });
    }

    let pathsSvg = "";
    drawSeries.forEach((s) => {
      const len = s.points.length;
      const coords = s.points.map((p, i) => {
        const x = padL + (i / Math.max(1, len - 1)) * plotW;
        const y = padT + plotH * (1 - Math.min(1, Math.max(0, p.val / yMax)));
        return [x, y];
      });
      const dLine = coords.map((c, i) => (i === 0 ? "M" : "L") + c[0].toFixed(1) + " " + c[1].toFixed(1)).join(" ");
      const dArea = dLine + " L " + (padL + plotW).toFixed(1) + " " + (padT + plotH).toFixed(1) + " L " + padL + " " + (padT + plotH).toFixed(1) + " Z";
      pathsSvg += '<path d="' + dArea + '" fill="' + s.color + '" opacity="' + (s.isPrimary ? "0.14" : "0.09") + '"></path>';
      pathsSvg += '<path d="' + dLine + '" fill="none" stroke="' + s.color + '" stroke-width="' + (s.isPrimary ? "2" : "1.5") + '" stroke-linecap="round" stroke-linejoin="round"></path>';
    });

    const svgId = "ts-svg-" + key;
    chartHost.innerHTML =
      '<div class="svg-chart-wrap">' +
        '<svg class="svg-chart" id="' + svgId + '" viewBox="0 0 ' + W + " " + H + '" role="img" aria-label="' + escapeHtml(ariaLabel) + '" tabindex="0">' +
          gridSvg +
          pathsSvg +
          '<line class="crosshair-line" data-role="crosshair" x1="0" y1="' + padT + '" x2="0" y2="' + (padT + plotH) + '" visibility="hidden"></line>' +
          '<g data-role="focus-dots"></g>' +
          '<rect class="chart-hit-rect" data-role="hit" x="' + padL + '" y="' + padT + '" width="' + plotW + '" height="' + plotH + '"></rect>' +
        "</svg>" +
      "</div>";

    // Grafana 风格 Legend Table：Name | Last | Mean | Max
    if (legendHost) {
      const rowsHtml = validSeries.map((s) => {
        const vals = s.points.map((p) => p.val);
        const last = vals[vals.length - 1];
        const sum = vals.reduce((a, b) => a + b, 0);
        const mean = sum / vals.length;
        const max = Math.max(...vals);
        const dimmed = isolatedName && isolatedName !== s.name ? " is-dimmed" : "";
        return (
          '<tr class="legend-row' + dimmed + '" data-series-name="' + escapeHtml(s.name) + '" title="点击单独高亮或恢复全部曲线">' +
            '<td><span class="legend-name-cell"><span class="legend-stroke" style="background:' + s.color + '"></span>' + escapeHtml(s.name) + "</span></td>" +
            "<td>" + escapeHtml(fmtSeriesVal(last, unitType)) + "</td>" +
            (unitType === "tier" ? "" : '<td class="col-mean">' + escapeHtml(fmtSeriesVal(mean, unitType)) + "</td>") +
            "<td>" + escapeHtml(fmtSeriesVal(max, unitType)) + "</td>" +
          "</tr>"
        );
      }).join("");

      legendHost.innerHTML =
        '<table class="legend-table"><thead><tr><th>曲线</th><th>最新</th>' +
        (unitType === "tier" ? "" : '<th class="col-mean">均值</th>') +
        "<th>峰值</th></tr></thead><tbody>" + rowsHtml + "</tbody></table>";

      legendHost.querySelectorAll("[data-series-name]").forEach((tr) => {
        tr.addEventListener("click", () => {
          const name = tr.getAttribute("data-series-name");
          state.isolatedSeries[key] = state.isolatedSeries[key] === name ? null : name;
          renderTimeSeriesCard(opts);
        });
      });
    }

    if (tableWrap) {
      tableWrap.innerHTML =
        '<table class="data-table"><thead><tr><th>序列</th><th>最新</th><th>均值</th><th>峰值</th></tr></thead><tbody>' +
        validSeries.map((s) => {
          const vals = s.points.map((p) => p.val);
          const last = vals[vals.length - 1];
          const mean = vals.reduce((a, b) => a + b, 0) / vals.length;
          const max = Math.max(...vals);
          const meanStr = unitType === "tier" ? mean.toFixed(1) + " 档" : fmtSeriesVal(mean, unitType);
          return "<tr><td>" + escapeHtml(s.name) + "</td><td>" + escapeHtml(fmtSeriesVal(last, unitType)) + "</td><td>" + escapeHtml(meanStr) + "</td><td>" + escapeHtml(fmtSeriesVal(max, unitType)) + "</td></tr>";
        }).join("") +
        "</tbody></table>";
    }

    // 交互十字准线
    const svgEl = document.getElementById(svgId);
    if (!svgEl) return;
    const hit = svgEl.querySelector('[data-role="hit"]');
    const line = svgEl.querySelector('[data-role="crosshair"]');
    const dots = svgEl.querySelector('[data-role="focus-dots"]');
    if (!hit || !line || !dots) return;

    let keyIdx = n - 1;
    const renderAt = (idx, clientX, clientY) => {
      const clamped = Math.max(0, Math.min(n - 1, idx));
      keyIdx = clamped;
      const x = padL + (clamped / Math.max(1, n - 1)) * plotW;
      line.setAttribute("x1", x.toFixed(1));
      line.setAttribute("x2", x.toFixed(1));
      line.setAttribute("visibility", "visible");

      let dotsHtml = "";
      let ttRows = "";
      drawSeries.forEach((s) => {
        const pt = s.points[Math.min(clamped, s.points.length - 1)];
        const val = pt ? pt.val : 0;
        const y = padT + plotH * (1 - Math.min(1, Math.max(0, val / yMax)));
        dotsHtml += '<circle class="chart-focus-ring" cx="' + x.toFixed(1) + '" cy="' + y.toFixed(1) + '" r="3.8" stroke="' + s.color + '"></circle>';
        ttRows +=
          '<div class="tt-row">' +
            '<span class="tt-key"><span class="tt-swatch" style="background:' + s.color + '"></span>' + escapeHtml(s.name) + "</span>" +
            '<span class="tt-val">' + escapeHtml(fmtSeriesVal(val, unitType)) + "</span>" +
          "</div>";
      });
      dots.innerHTML = dotsHtml;

      const tStr = isDateAxis ? fmtDateTime(basePts[clamped].t) : fmtClock(basePts[clamped].t);
      const html = '<div class="tt-head">' + escapeHtml(tStr || "#" + (clamped + 1)) + "</div>" + ttRows;
      if (clientX != null && clientY != null) showTooltip(clientX, clientY, html);
      else {
        const r = svgEl.getBoundingClientRect();
        showTooltip(r.left + (x / W) * r.width, r.top + 30, html);
      }
    };

    const clear = () => {
      if (state.activeHoverChart && state.activeHoverChart.key === key) state.activeHoverChart = null;
      line.setAttribute("visibility", "hidden");
      dots.innerHTML = "";
      hideTooltip();
    };

    hit.addEventListener("pointermove", (e) => {
      const r = svgEl.getBoundingClientRect();
      const svgX = ((e.clientX - r.left) / r.width) * W;
      const ratio = Math.max(0, Math.min(1, (svgX - padL) / plotW));
      const idx = Math.round(ratio * (n - 1));
      state.activeHoverChart = { key, idx, clientX: e.clientX, clientY: e.clientY };
      renderAt(idx, e.clientX, e.clientY);
    });
    hit.addEventListener("pointerleave", clear);
    svgEl.addEventListener("focus", () => renderAt(keyIdx, null, null));
    svgEl.addEventListener("blur", clear);
    svgEl.addEventListener("keydown", (e) => {
      if (e.key === "ArrowLeft") { e.preventDefault(); renderAt(keyIdx - 1, null, null); }
      else if (e.key === "ArrowRight") { e.preventDefault(); renderAt(keyIdx + 1, null, null); }
      else if (e.key === "Escape") clear();
    });

    if (state.activeHoverChart && state.activeHoverChart.key === key) {
      renderAt(state.activeHoverChart.idx, state.activeHoverChart.clientX, state.activeHoverChart.clientY);
    }
  }

  function renderDiskIOChartsAndPartitions() {
    const group = getActiveDiskGroup();
    const deviceBadge = document.getElementById("bpsDeviceBadge");
    deviceBadge.hidden = !group;
    deviceBadge.textContent = group ? "/dev/" + group.disk.device : "";
    if (!group) {
      if (els.bpsChartHost) els.bpsChartHost.innerHTML = '<div class="empty-inline">暂无写入数据（需只读挂载主机 /proc）</div>';
      if (els.iopsChartHost) els.iopsChartHost.innerHTML = '<div class="empty-inline">暂无 IOPS 数据</div>';
      if (els.bpsLegendHost) els.bpsLegendHost.innerHTML = "";
      if (els.iopsLegendHost) els.iopsLegendHost.innerHTML = "";
      if (els.partTopHint) els.partTopHint.textContent = "等待挂载 /proc/diskstats";
      if (els.partCompareHost) els.partCompareHost.innerHTML = '<div class="empty-inline">暂无分区对比数据</div>';
      return;
    }

    const d = group.disk;
    const allItems = [d].concat(group.parts);

    const bpsSeries = allItems.map((item, idx) => ({
      name: item.label || item.device,
      color: CAT_VARS[idx % CAT_VARS.length],
      isPrimary: idx === 0,
      points: (item.series || []).map((p) => ({ t: p.t, val: Number(p.bps) || 0 })),
    }));

    const iopsSeries = allItems.map((item, idx) => ({
      name: item.label || item.device,
      color: CAT_VARS[idx % CAT_VARS.length],
      isPrimary: idx === 0,
      points: (item.series || []).map((p) => ({ t: p.t, val: Number(p.iops) || 0 })),
    }));

    renderTimeSeriesCard({
      key: "bps",
      compact: true,
      chartHost: els.bpsChartHost,
      legendHost: els.bpsLegendHost,
      tableWrap: els.bpsTableWrap,
      series: bpsSeries,
      unitType: "bps",
      windowBadge: els.bpsWindowBadge,
      ariaLabel: d.device + " 写入速率多系列曲线",
    });

    renderTimeSeriesCard({
      key: "iops",
      compact: true,
      chartHost: els.iopsChartHost,
      legendHost: els.iopsLegendHost,
      tableWrap: els.iopsTableWrap,
      series: iopsSeries,
      unitType: "iops",
      windowBadge: els.iopsWindowBadge,
      ariaLabel: d.device + " 写入 IOPS 多系列曲线",
    });

    // 分区横向对比条（24h 写入量 或 当前速率）
    if (els.partCompareHost) {
      const parts = group.parts;
      if (!parts.length) {
        if (els.partTopHint) els.partTopHint.textContent = "未识别到独立分区写入记录";
        els.partCompareHost.innerHTML = '<div class="empty-inline">该设备未发现独立分区记录</div>';
      } else {
        const is24h = state.partCompareMode === "24h";
        const vals = parts.map((p) => (is24h ? Number(p.write_mib_24h) || 0 : Number(p.write_bytes_per_sec) || 0));
        const total = vals.reduce((a, b) => a + b, 0);
        const maxVal = Math.max(0.0001, ...vals);
        const topIdx = vals.indexOf(Math.max(...vals));
        const topPart = parts[topIdx];
        const topShare = total > 0 ? Math.round((vals[topIdx] / total) * 100) : 0;

        if (els.partTopHint) {
          const mp = topPart && topPart.mount_point ? "（挂载 " + escapeHtml(topPart.mount_point) + "）" : "";
          els.partTopHint.innerHTML = topPart && total > 0
            ? "热点分区 <strong>" + escapeHtml(topPart.device) + "</strong>" + mp + " 占比 <strong>" + topShare + "%</strong> · 可结合下方写入排行定位元凶"
            : "各分区当前暂无明显持续写入";
        }

        els.partCompareHost.innerHTML = parts.map((p, idx) => {
          const val = vals[idx];
          const pct = val > 0 ? Math.max(2, (val / maxVal) * 100) : 0;
          const labelStr = is24h ? fmtMiB(val) : fmtBytesPerSec(val);
          const share = total > 0 ? Math.round((val / total) * 100) : 0;
          const cls = share >= 60 && val > 0 ? "warn" : "";
          const mpHtml = p.mount_point ? '<span class="part-mount-tag" title="挂载目录 ' + escapeHtml(p.mount_point) + '">' + escapeHtml(p.mount_point) + "</span>" : "";
          return (
            '<div class="part-bar-row">' +
              '<span class="part-name-wrap">' +
                '<span class="part-bar-name" title="' + escapeHtml(p.device) + '">' + escapeHtml(p.device) + "</span>" +
                mpHtml +
              "</span>" +
              '<span class="part-bar-track"><span class="part-bar-fill ' + cls + '" style="width:' + pct.toFixed(1) + '%"></span></span>' +
              '<span class="part-bar-val ' + (val <= 0 ? "zero" : cls) + '">' + escapeHtml(labelStr) + "</span>" +
            "</div>"
          );
        }).join("");
      }
    }
  }

  // ---------- Row 2.5: 长期每日写入柱状图（30/90/180/365 天 + 支持系统盘与物理盘） + 写入排行 Top 10 ----------

  function syncDailyIoDeviceOptions() {
    const sel = els.dailyIoDeviceSelect;
    if (!sel) return;
    const opts = [];
    const seen = new Set();
    (state.devices || []).forEach((d) => {
      const cleanName = d.name.replace(/（演示数据）$/, " (演示)");
      const roleSuffix = d.role ? " (" + d.role + ")" : "";
      opts.push({ value: d.name, label: "系统盘 · " + cleanName + roleSuffix });
      seen.add(d.name);
    });
    ((state.system && state.system.disks) || []).forEach((d) => {
      const short = (d.device || "").replace(/^\/dev\//, "");
      if (short && !seen.has(short)) {
        const shortKind = (d.kind || "硬盘").replace("NVMe SSD", "NVMe").replace("SATA SSD", "SSD");
        opts.push({ value: short, label: shortKind + " · " + short });
        seen.add(short);
      }
    });
    const sig = opts.map((o) => o.value).join("|");
    if (sel.getAttribute("data-sig") !== sig) {
      sel.setAttribute("data-sig", sig);
      sel.innerHTML = opts.map((o) => '<option value="' + escapeHtml(o.value) + '">' + escapeHtml(o.label) + "</option>").join("");
    }
    const desired = state.dailyIoDevice && opts.some((o) => o.value === state.dailyIoDevice)
      ? state.dailyIoDevice
      : (state.currentDevice || (opts[0] && opts[0].value) || "");
    if (desired) {
      state.dailyIoDevice = desired;
      sel.value = desired;
    }
  }

  function loadDailyIOOnly() {
    syncDailyIoDeviceOptions();
    const target = state.dailyIoDevice || state.currentDevice;
    if (!target) {
      renderDailyIOChart(null);
      return Promise.resolve();
    }
    return fetch("/api/daily-io?device=" + encodeURIComponent(target) + "&days=" + state.dailyIoDays, { cache: "no-store" })
      .then((r) => r.json())
      .then((dailyIo) => {
        state.dailyIO = dailyIo;
        renderDailyIOChart(dailyIo);
      })
      .catch(() => renderDailyIOChart(null));
  }

  function renderDailyIOChart(summary) {
    const host = els.dailyIoChartHost;
    const tableWrap = els.dailyIoTableWrap;
    if (!host) return;

    const reqDays = state.dailyIoDays || 30;
    const rawDays = (summary && summary.days) || [];
    const trackedDays = (summary && summary.tracked_days) || 0;
    const avg30 = Number(summary && (summary.avg_daily_bytes_30d || summary.stable_daily_bytes)) || 0;
    const avgGB = avg30 / 1e9;
    const spikeMult = Number(state.settings && state.settings.spike_multiplier) || 2.5;
    const warnGB = Number(state.settings && state.settings.daily_write_warn_gb) || 20;
    const isAggregated = reqDays > 35;
    const bucketSize = reqDays <= 35 ? 1 : reqDays <= 190 ? 7 : 14;

    if (els.dailyIoTitle) {
      els.dailyIoTitle.textContent = isAggregated
        ? "近 " + reqDays + " 天写入走势（按" + (bucketSize === 7 ? "周" : "双周") + "日均 GB/天）"
        : "近 " + reqDays + " 天每日写入量（GB/天）";
    }
    if (els.dailyIoBadge) {
      els.dailyIoBadge.textContent = trackedDays > 0 ? "累计已录 " + trackedDays + " 天" : "等待落盘";
    }
    if (els.dailyIoAvgPill) {
      els.dailyIoAvgPill.textContent = avg30 > 0
        ? (trackedDays <= 1 ? "折算日均 " : "日均 ") + fmtBytesPerDay(avg30)
        : "日均 —";
    }

    if (!rawDays.length || trackedDays === 0) {
      host.innerHTML = '<div class="empty-inline">正在积累该磁盘的每日写入记录，持续运行后自动绘制长期柱状图</div>';
      if (tableWrap) tableWrap.innerHTML = "";
      return;
    }

    // 30天逐日绘制；90/180/365天按周/双周合并成粗细舒适的聚合柱，避免柱子挤成细线
    const buckets = [];
    for (let i = 0; i < rawDays.length; i += bucketSize) {
      const slice = rawDays.slice(i, i + bucketSize);
      let sumBytes = 0;
      let sumSecs = 0;
      let activeDays = 0;
      let peakDayGB = 0;
      slice.forEach((d) => {
        const b = Number(d.written_bytes) || 0;
        const sec = Number(d.tracked_secs) || 0;
        sumBytes += b;
        sumSecs += sec;
        if (sec > 0 || b > 0) {
          activeDays++;
          if (b / 1e9 > peakDayGB) peakDayGB = b / 1e9;
        }
      });
      const avgDayGB = activeDays > 0 ? (sumBytes / activeDays) / 1e9 : 0;
      buckets.push({
        startDate: slice[0].date,
        endDate: slice[slice.length - 1].date,
        label: slice[0].date.slice(5),
        valueGB: avgDayGB,
        totalBytes: sumBytes,
        totalSecs: sumSecs,
        activeDays,
        peakDayGB,
        hasData: activeDays > 0,
      });
    }

    const vals = buckets.map((b) => b.valueGB);
    const maxBarVal = Math.max(0, ...vals);
    const hasMultiDay = trackedDays >= 2;
    const maxVal = hasMultiDay
      ? Math.max(0.1, maxBarVal, avgGB * 1.25)
      : Math.max(0.01, maxBarVal * 1.25);
    const yMax = niceMax(maxVal);

    const W = 680;
    const H = 196;
    const padL = 54;
    const padR = 44;
    const padT = 18;
    const padB = 26;
    const plotW = W - padL - padR;
    const plotH = H - padT - padB;

    let gridSvg = "";
    [0, 0.25, 0.5, 0.75, 1].forEach((r, idx) => {
      const v = yMax * r;
      const y = padT + plotH * (1 - r);
      gridSvg += '<line class="' + (idx === 0 ? "chart-axis-line" : "chart-gridline") + '" x1="' + padL + '" y1="' + y.toFixed(1) + '" x2="' + (W - padR) + '" y2="' + y.toFixed(1) + '"/>';
      let tickStr = "0";
      if (v > 0) {
        if (v < 1) tickStr = Math.round(v * 1000) + " MB";
        else tickStr = (v >= 10 ? v.toFixed(0) : v.toFixed(1)) + " GB";
      }
      gridSvg += '<text class="chart-tick" x="' + (padL - 8) + '" y="' + (y + 3.5).toFixed(1) + '" text-anchor="end">' + escapeHtml(tickStr) + "</text>";
    });

    if (hasMultiDay && avgGB > 0) {
      const avgY = padT + plotH * (1 - Math.min(1, avgGB / yMax));
      gridSvg += '<line class="chart-ref-line" x1="' + padL + '" y1="' + avgY.toFixed(1) + '" x2="' + (W - padR) + '" y2="' + avgY.toFixed(1) + '" stroke="var(--pri)"/>';
      gridSvg += '<text class="chart-ref-label" x="' + (W - padR + 5) + '" y="' + (avgY + 3.5).toFixed(1) + '" text-anchor="start" fill="var(--pri)">均值</text>';
    }

    const slotW = plotW / buckets.length;
    const barW = Math.max(6, Math.min(20, slotW - 4));
    const targetDevName = (summary && summary.device) || state.dailyIoDevice || "";
    const isEMMC = /^mmcblk/i.test(targetDevName);
    let barsSvg = "";
    let spikeCount = 0;
    const peakCandidates = [];

    buckets.forEach((b, idx) => {
      const gb = b.valueGB;
      const cx = padL + slotW * (idx + 0.5);
      const bx = cx - barW / 2;
      const checkPeak = isAggregated ? b.peakDayGB : gb;
      // eMMC 20GB/天固定预警仅用于系统盘 eMMC；NVMe/HDD 等物理盘日写本就常高于 20GB，严格按相对均值倍数判定异常尖峰
      const isSpike = b.hasData && (
        (avgGB > 0 && checkPeak >= avgGB * spikeMult) ||
        (isEMMC && !isAggregated && gb >= warnGB)
      );
      if (isSpike) spikeCount++;

      if (b.hasData) {
        const bh = Math.max(4, (Math.min(gb, yMax) / yMax) * plotH);
        const by = padT + plotH - bh;
        const rad = Math.min(4, barW / 2, bh / 2);
        const fill = isSpike ? "var(--cat-2)" : "var(--pri)";
        const path =
          "M " + bx.toFixed(1) + " " + (padT + plotH).toFixed(1) +
          " L " + bx.toFixed(1) + " " + (by + rad).toFixed(1) +
          " Q " + bx.toFixed(1) + " " + by.toFixed(1) + " " + (bx + rad).toFixed(1) + " " + by.toFixed(1) +
          " L " + (bx + barW - rad).toFixed(1) + " " + by.toFixed(1) +
          " Q " + (bx + barW).toFixed(1) + " " + by.toFixed(1) + " " + (bx + barW).toFixed(1) + " " + (by + rad).toFixed(1) +
          " L " + (bx + barW).toFixed(1) + " " + (padT + plotH).toFixed(1) + " Z";
        barsSvg += '<path class="daily-io-bar" d="' + path + '" fill="' + fill + '" data-dio-idx="' + idx + '" tabindex="0" aria-label="' + escapeHtml(b.startDate + " 日均 " + gb.toFixed(2) + " GB") + '"></path>';
        if (isSpike && !isAggregated) {
          peakCandidates.push({ cx, by, gb });
        }
      } else {
        barsSvg += '<line x1="' + bx.toFixed(1) + '" y1="' + (padT + plotH - 1) + '" x2="' + (bx + barW).toFixed(1) + '" y2="' + (padT + plotH - 1) + '" stroke="var(--axis)" stroke-width="1.5" stroke-dasharray="2 2"></line>';
        barsSvg += '<rect x="' + (cx - slotW / 2).toFixed(1) + '" y="' + padT + '" width="' + slotW.toFixed(1) + '" height="' + plotH + '" fill="transparent" data-dio-idx="' + idx + '" tabindex="0" aria-label="' + escapeHtml(b.startDate + " 无记录") + '"></rect>';
      }

      const tickEvery = Math.max(1, Math.ceil(buckets.length / 5));
      const tooCloseToEnd = idx !== buckets.length - 1 && (buckets.length - 1 - idx) < Math.max(2, Math.ceil(tickEvery * 0.6));
      if (idx === 0 || idx === buckets.length - 1 || (idx % tickEvery === 0 && !tooCloseToEnd)) {
        const anchor = idx === 0 ? "start" : idx === buckets.length - 1 ? "end" : "middle";
        barsSvg += '<text class="chart-tick" x="' + cx.toFixed(1) + '" y="' + (H - 6) + '" text-anchor="' + anchor + '">' + escapeHtml(b.label) + "</text>";
      }
    });

    // 柱顶峰值标注防拥挤：按写入量从大到小优先标注，最多 4 个且彼此水平间距 >= 44px
    if (peakCandidates.length > 0) {
      peakCandidates.sort((a, b) => b.gb - a.gb);
      const placed = [];
      for (let i = 0; i < peakCandidates.length && placed.length < 4; i++) {
        const c = peakCandidates[i];
        if (placed.some((p) => Math.abs(p.cx - c.cx) < 44)) continue;
        placed.push(c);
        const label = (c.gb >= 100 ? c.gb.toFixed(0) : c.gb.toFixed(1)) + "G";
        barsSvg += '<text class="chart-ref-label" x="' + c.cx.toFixed(1) + '" y="' + Math.max(11, c.by - 4).toFixed(1) + '" text-anchor="middle" fill="var(--cat-2)">' + label + "</text>";
      }
    }

    host.innerHTML = '<svg class="svg-chart" viewBox="0 0 ' + W + " " + H + '" role="img" aria-label="长期每日写入量柱状图">' + gridSvg + barsSvg + "</svg>";

    if (els.dailyIoFoot) {
      const retDays = (state.settings && state.settings.retention_days) || 180;
      const spikeRule = isEMMC
        ? "≥ 均值 " + spikeMult + "× 或 ≥ " + warnGB + " GB/天"
        : "≥ 均值 " + spikeMult + "×";
      els.dailyIoFoot.textContent = (spikeCount > 0
        ? "所选周期内发现 " + spikeCount + (isAggregated ? " 个时段含" : " 天") + "异常高写日（橙色柱，" + spikeRule + "）。"
        : "所选周期内写入走势平稳，未发现超过 " + spikeMult + "× 均值的异常尖峰。") +
        "当前数据保留上限 " + retDays + " 天（可在「设置」调整）。";
    }

    host.querySelectorAll("[data-dio-idx]").forEach((el) => {
      const idx = Number(el.getAttribute("data-dio-idx"));
      const b = buckets[idx];
      if (!b) return;
      const totP = fmtBytesParts(b.totalBytes);
      const head = b.startDate === b.endDate ? b.startDate : b.startDate + " ~ " + b.endDate;
      const multStr = avgGB > 0 && b.valueGB > 0 ? (b.valueGB / avgGB).toFixed(1) + "× 均值" : "—";
      const html = isAggregated
        ? '<div class="tt-head">' + escapeHtml(head) + "</div>" +
          '<div class="tt-row"><span class="tt-key">周期日均写入</span><span class="tt-val">' + escapeHtml(b.valueGB.toFixed(2) + " GB/天") + "</span></div>" +
          '<div class="tt-row"><span class="tt-key">周期累计总量</span><span class="tt-val">' + escapeHtml(totP.num + " " + totP.unit) + "</span></div>" +
          '<div class="tt-row"><span class="tt-key">期间单日最高</span><span class="tt-val">' + escapeHtml(b.peakDayGB.toFixed(2) + " GB") + "</span></div>" +
          '<div class="tt-row"><span class="tt-key">有效记录天数</span><span class="tt-val">' + b.activeDays + " 天</span></div>"
        : '<div class="tt-head">' + escapeHtml(head) + "</div>" +
          '<div class="tt-row"><span class="tt-key">当日累计写入</span><span class="tt-val">' + escapeHtml(b.valueGB >= 0.01 ? b.valueGB.toFixed(2) + " GB" : totP.num + " " + totP.unit) + "</span></div>" +
          '<div class="tt-row"><span class="tt-key">相对 30 天均值</span><span class="tt-val">' + escapeHtml(multStr) + "</span></div>" +
          '<div class="tt-row"><span class="tt-key">当日监测时长</span><span class="tt-val">' + escapeHtml((b.totalSecs / 3600).toFixed(1) + " 小时") + "</span></div>";
      el.addEventListener("pointerenter", (e) => showTooltip(e.clientX, e.clientY, html));
      el.addEventListener("pointermove", (e) => showTooltip(e.clientX, e.clientY, html));
      el.addEventListener("pointerleave", hideTooltip);
      el.addEventListener("focus", () => showTooltipForEl(el, html));
      el.addEventListener("blur", hideTooltip);
    });

    if (tableWrap) {
      const recentRows = rawDays.filter((d) => (Number(d.tracked_secs) || 0) > 0 || (Number(d.written_bytes) || 0) > 0).slice().reverse().slice(0, 20);
      tableWrap.innerHTML =
        '<table class="data-table"><thead><tr><th>日期</th><th>当日写入</th><th>监测时长</th><th>平均速度</th></tr></thead><tbody>' +
        recentRows.map((d) => {
          const p = fmtBytesParts(d.written_bytes);
          return "<tr><td>" + escapeHtml(d.date) + "</td><td>" + escapeHtml(p.num + " " + p.unit) + "</td><td>" + escapeHtml(((Number(d.tracked_secs) || 0) / 3600).toFixed(1) + " 小时") + "</td><td>" + escapeHtml(fmtBytesPerSec(d.avg_bps || 0)) + "</td></tr>";
        }).join("") +
        "</tbody></table>";
    }
  }

  function renderWriters(snap) {
    const host = els.writersListHost;
    if (!host) return;
    const period = (snap && snap.period) || state.writersPeriod || "live";
    if (!snap || !snap.available) {
      if (els.writersBadge) els.writersBadge.textContent = "需特权";
      if (els.writersSubHint) els.writersSubHint.textContent = "只读降级";
      host.innerHTML = '<div class="empty-inline">' + escapeHtml((snap && snap.note) || "开启 privileged: true 与 pid: host 后可追踪宿主机写入进程与活跃文件") + "</div>";
      return;
    }
    const list = snap.writers || [];
    if (els.writersBadge) els.writersBadge.textContent = "Top " + list.length;
    if (els.writersSubHint) {
      if (period === "live") {
        els.writersSubHint.textContent = "实时写入速率 · 含 Top 3 活跃写入文件";
      } else {
        els.writersSubHint.textContent = (snap.period_label || "周期累计排行") + " · 按写入总量降序";
      }
    }
    if (!list.length) {
      host.innerHTML = '<div class="empty-inline">' + escapeHtml(snap.note || "当前周期暂无进程写入记录，持续运行后自动汇总") + "</div>";
      return;
    }

    host.innerHTML = list.map((w, idx) => {
      const catCls = w.category === "docker" ? "docker" : w.category === "system" ? "system" : "";
      const catLabel = w.container || (w.category === "docker" ? "容器" : w.category === "system" ? "系统服务" : "进程");
      const totParts = fmtBytesParts(w.total_write_bytes);
      const liveBps = Number(w.write_bytes_per_sec) || 0;
      const isHot = period === "live"
        ? liveBps >= 50 * 1024
        : (idx === 0 && (Number(w.period_write_bytes) || 0) >= 1e9);

      let mainVal = "";
      let subVal = "";
      if (period === "live") {
        mainVal = fmtBytesPerSec(liveBps);
        subVal = "累计 " + totParts.num + " " + totParts.unit;
      } else {
        const pBytes = Number(w.period_write_bytes) || Number(w.total_write_bytes) || 0;
        const pParts = fmtBytesParts(pBytes);
        mainVal = pParts.num + " " + pParts.unit;
        if (liveBps >= 1) {
          subVal = "实时 " + fmtBytesPerSec(liveBps);
        } else if (period !== "total" && (Number(w.total_write_bytes) || 0) > pBytes) {
          subVal = "总计 " + totParts.num + " " + totParts.unit;
        } else {
          subVal = "当前空闲";
        }
      }

      const filesHtml = (w.active_files && w.active_files.length)
        ? '<div class="writer-files">' + w.active_files.slice(0, 3).map((fp) => '<span class="writer-file-path" title="' + escapeHtml(fp) + '">↳ ' + escapeHtml(fp) + "</span>").join("") + "</div>"
        : "";
      return (
        '<div class="writer-item">' +
          '<div class="writer-top">' +
            '<div class="writer-id">' +
              '<span class="writer-rank ' + (idx < 3 ? "top" : "") + '">' + (idx + 1) + "</span>" +
              '<span class="writer-name" title="' + escapeHtml(w.command || w.name) + '">' + escapeHtml(w.name) + "</span>" +
              '<span class="writer-cat ' + catCls + '">' + escapeHtml(catLabel) + "</span>" +
            "</div>" +
            '<div class="writer-rate-wrap">' +
              '<span class="writer-rate ' + (isHot ? "hot" : "") + '">' + escapeHtml(mainVal) + "</span>" +
              '<span class="writer-total">' + escapeHtml(subVal) + "</span>" +
            "</div>" +
          "</div>" +
          filesHtml +
        "</div>"
      );
    }).join("");
  }

  // ---------- Row 3 Left: JEDEC Type A / B 磨损趋势线（/api/history） ----------

  function renderWearHistoryChart(samples) {
    const dev = getActiveDevice();
    const devName = state.currentDevice || "";
    const isSmart = isSmartSystemDevice(dev);

    if (els.wearChartTitle) {
      els.wearChartTitle.textContent = isSmart ? "系统盘磨损百分比趋势（%）" : "JEDEC Type A / B 磨损档位趋势";
    }

    if (!samples || samples.length < 2) {
      if (els.wearChartHost) {
        els.wearChartHost.innerHTML = isSmart
          ? '<div class="empty-inline">历史样本不足 2 条，持续运行后将自动绘制已用寿命（%）趋势曲线</div>'
          : '<div class="empty-inline">历史样本不足 2 条，持续运行后将自动绘制 Type A / B 磨损曲线</div>';
      }
      if (els.wearLegendHost) els.wearLegendHost.innerHTML = "";
      if (els.wearTableWrap) els.wearTableWrap.innerHTML = "";
      if (els.wearWindowBadge) els.wearWindowBadge.textContent = "等待数据";
      return;
    }

    if (isSmart) {
      const smartPts = samples
        .filter((s) => s.used_percent != null && Number(s.used_percent) >= 0)
        .map((s) => ({ t: s.time, val: Math.max(0, Math.min(100, Number(s.used_percent) || 0)) }));
      if (smartPts.length < 2) {
        if (els.wearChartHost) els.wearChartHost.innerHTML = '<div class="empty-inline">等待积累更多 SMART 寿命样本以绘制百分比趋势…</div>';
        if (els.wearLegendHost) els.wearLegendHost.innerHTML = "";
        if (els.wearTableWrap) els.wearTableWrap.innerHTML = "";
        if (els.wearWindowBadge) els.wearWindowBadge.textContent = "等待数据";
        return;
      }
      renderTimeSeriesCard({
        key: "wear",
        compact: false,
        chartHost: els.wearChartHost,
        legendHost: els.wearLegendHost,
        tableWrap: els.wearTableWrap,
        series: [{ name: "已用寿命 (" + devName + ")", color: "var(--cat-3)", isPrimary: true, points: smartPts }],
        unitType: "pct",
        xFormat: "date",
        windowBadge: els.wearWindowBadge,
        badgeText: "近 " + state.wearDays + " 天",
        yFixedMax: 100,
        thresholds: [
          { val: 80, color: "var(--warn)", label: "80% 预警" },
          { val: 95, color: "var(--crit)", label: "95% 高危" },
        ],
        ariaLabel: devName + " 系统盘已用寿命百分比趋势图",
      });
      return;
    }

    const series = [
      {
        name: "Type A (" + devName + ")",
        color: "var(--cat-3)",
        isPrimary: true,
        points: samples.map((s) => ({ t: s.time, val: Math.max(0, Number(s.life_time_typ_a) || 0) })),
      },
      {
        name: "Type B (" + devName + ")",
        color: "var(--cat-4)",
        isPrimary: false,
        points: samples.map((s) => ({ t: s.time, val: Math.max(0, Number(s.life_time_typ_b) || 0) })),
      },
    ];

    renderTimeSeriesCard({
      key: "wear",
      compact: false,
      chartHost: els.wearChartHost,
      legendHost: els.wearLegendHost,
      tableWrap: els.wearTableWrap,
      series,
      unitType: "tier",
      windowBadge: els.wearWindowBadge,
      badgeText: "近 " + state.wearDays + " 天",
      yFixedMax: 12,
      thresholds: [
        { val: 9, color: "var(--warn)", label: "9 档 (80% 预警)" },
        { val: 11, color: "var(--crit)", label: "11 档 (超上限)" },
      ],
      ariaLabel: devName + " JEDEC Type A 与 Type B 磨损档位趋势图",
    });
  }

  // ---------- Row 4: 诊断细节、系统负载曲线 & 磁盘 SMART ----------

  function renderDiagCard() {
    const dev = getActiveDevice();
    if (!els.diagBody || !els.diagBadge) return;
    if (!dev) {
      if (els.diagCardTitle) els.diagCardTitle.textContent = "当前设备健康诊断与寄存器";
      els.diagBadge.className = "status-badge unknown";
      els.diagBadge.textContent = "无设备";
      els.diagBody.innerHTML = '<div class="empty-inline">没有检测到板载 eMMC 或系统盘设备，请检查 /sys 挂载。</div>';
      return;
    }

    const lvl = safeLevel(dev.health && dev.health.level);
    els.diagBadge.className = "status-badge " + lvl;
    els.diagBadge.innerHTML = levelIconSvg(lvl) + escapeHtml(dev.health.level_label || LEVEL_LABEL[lvl]);

    const sizeGB = dev.size_bytes ? (dev.size_bytes / 1e9).toFixed(dev.size_bytes < 100e9 ? 1 : 0) + " GB" : "—";

    if (isSmartSystemDevice(dev)) {
      if (els.diagCardTitle) els.diagCardTitle.textContent = "当前系统盘健康诊断与 SMART";
      const usedP = dev.health && dev.health.used_percent >= 0 ? dev.health.used_percent : null;
      const uLvl = usedP == null ? "unknown" : (usedP >= 95 ? "crit" : usedP >= 80 ? "warn" : "ok");
      const sp = dev.available_spare != null ? Math.min(100, Math.max(0, Number(dev.available_spare))) : null;
      const spLvl = sp == null ? "unknown" : (sp <= 10 ? "crit" : sp <= 20 ? "warn" : "ok");
      const ageTxt = dev.power_on_hours > 0
        ? fmtHoursAsAge(dev.power_on_hours) + (dev.power_on_hours >= 24 ? " (" + dev.power_on_hours.toLocaleString("en-US") + "h)" : "")
        : "—";
      const writtenTxt = dev.total_written_bytes > 0 ? fmtBytesTotal(dev.total_written_bytes) : "—";
      const tempErrTxt = (dev.temp_c > 0 ? dev.temp_c.toFixed(0) + " °C" : "—") + " · " + (dev.media_errors || 0) + " 错误";
      const modeDesc = [dev.transport_note, dev.role].filter(Boolean).join(" · ") || "系统盘";
      const critHex = "0x" + (Number(dev.critical_warning) || 0).toString(16).padStart(2, "0");
      const copyPayload =
        "设备=" + dev.name + (dev.role ? "(" + dev.role + ")" : "") +
        (dev.model ? " 型号=" + dev.model : "") +
        " 方式=" + (dev.transport_note || dev.kind) +
        " used=" + (usedP != null ? usedP + "%" : "N/A") +
        (sp != null ? " spare=" + sp + "%" : "") +
        " written=" + writtenTxt +
        " hours=" + (dev.power_on_hours || 0) +
        " critical_warning=" + critHex +
        " media_errors=" + (dev.media_errors || 0) +
        " 结论=" + (dev.health.level_label || lvl);

      els.diagBody.innerHTML =
        '<div class="diag-meta-grid">' +
          '<div class="diag-meta-item"><span>型号</span><b>' + escapeHtml(dev.model || dev.name) + "</b></div>" +
          '<div class="diag-meta-item"><span>容量</span><b>' + escapeHtml(sizeGB) + "</b></div>" +
          '<div class="diag-meta-item"><span>接入形态</span><b>' + escapeHtml(modeDesc) + "</b></div>" +
          '<div class="diag-meta-item"><span>历史累计写入</span><b>' + escapeHtml(writtenTxt) + "</b></div>" +
          '<div class="diag-meta-item"><span>已服役时长</span><b>' + escapeHtml(ageTxt) + "</b></div>" +
          '<div class="diag-meta-item"><span>温度 / 媒体错误</span><b>' + escapeHtml(tempErrTxt) + "</b></div>" +
        "</div>" +
        '<div class="dev-bars">' +
          '<div class="bar-row"><span class="lab">已用寿命</span><span class="bar-track"><span class="bar-fill ' + uLvl + '" style="width:' + (usedP != null ? Math.min(100, Math.max(usedP > 0 ? 4 : 0, usedP)).toFixed(1) : "0") + '%"></span></span><span class="val">' + escapeHtml(usedP != null ? usedP + "%" : "—") + "</span></div>" +
          '<div class="bar-row"><span class="lab">备用闪存块</span><span class="bar-track"><span class="bar-fill ' + spLvl + '" style="width:' + (sp != null ? sp.toFixed(1) : "0") + '%"></span></span><span class="val">' + escapeHtml(sp != null ? sp + "%" : "—") + "</span></div>" +
        "</div>" +
        '<div class="dev-registers">' +
          '<div class="dev-reg-list"><span>warning <code>' + escapeHtml(critHex) + "</code></span><span>used <code>" + escapeHtml(usedP != null ? usedP + "%" : "—") + "</code></span>" + (sp != null ? "<span>spare <code>" + sp + "%</code></span>" : "") + "</div>" +
          '<button class="copy-btn" type="button" id="copyDiagRegBtn">复制诊断</button>' +
        "</div>" +
        '<div class="diag-conclusion ' + lvl + '">' +
          "<strong>" + escapeHtml(dev.health.headline) + "</strong>" +
          (dev.health.advice ? "<span>" + escapeHtml(dev.health.advice) + "</span>" : "") +
        "</div>" +
        (dev.warnings && dev.warnings.length ? '<div class="dev-warn">' + dev.warnings.map((w) => "⚠ " + escapeHtml(w)).join("<br>") + "</div>" : "");

      const copyBtn = document.getElementById("copyDiagRegBtn");
      if (copyBtn) copyBtn.addEventListener("click", () => copyText(copyPayload, copyBtn));
      return;
    }

    if (els.diagCardTitle) els.diagCardTitle.textContent = "当前设备健康诊断与寄存器";
    const rawLife = dev.raw_life_time || "—";
    const rawPre = dev.raw_pre_eol_info || "—";
    const preLabel = dev.pre_eol_info >= 0 ? (PRE_EOL_LABEL[dev.pre_eol_info] || ("值 " + rawPre)) : "不支持";
    const copyPayload =
      "设备=" + dev.name + (dev.model ? " 型号=" + dev.model : "") +
      " life_time=" + rawLife + " (A=" + dev.life_time_typ_a + ", B=" + dev.life_time_typ_b + ")" +
      " pre_eol_info=" + rawPre + " 结论=" + (dev.health.level_label || lvl);

    els.diagBody.innerHTML =
      '<div class="diag-meta-grid">' +
        '<div class="diag-meta-item"><span>型号</span><b>' + escapeHtml(dev.model || dev.name) + "</b></div>" +
        '<div class="diag-meta-item"><span>容量</span><b>' + escapeHtml(sizeGB) + "</b></div>" +
        '<div class="diag-meta-item"><span>厂商</span><b>' + escapeHtml(dev.manufacturer_name || dev.manufacturer_id || "未知") + "</b></div>" +
        '<div class="diag-meta-item"><span>出厂日期</span><b>' + escapeHtml(dev.manufacture_date || "—") + "</b></div>" +
        (dev.serial ? '<div class="diag-meta-item"><span>序列号</span><b>' + escapeHtml(dev.serial) + "</b></div>" : "") +
        '<div class="diag-meta-item"><span>官方预寿命</span><b>' + escapeHtml(preLabel) + "</b></div>" +
      "</div>" +
      '<div class="dev-bars">' +
        '<div class="bar-row"><span class="lab">高速缓存 (A)</span><span class="bar-track"><span class="bar-fill ' + typLevel(dev.life_time_typ_a) + '" style="width:' + typWidth(dev.life_time_typ_a).toFixed(1) + '%"></span></span><span class="val">' + escapeHtml(typShort(dev.life_time_typ_a)) + "</span></div>" +
        '<div class="bar-row"><span class="lab">主存区 (B)</span><span class="bar-track"><span class="bar-fill ' + typLevel(dev.life_time_typ_b) + '" style="width:' + typWidth(dev.life_time_typ_b).toFixed(1) + '%"></span></span><span class="val">' + escapeHtml(typShort(dev.life_time_typ_b)) + "</span></div>" +
      "</div>" +
      '<div class="dev-registers">' +
        '<div class="dev-reg-list"><span>life_time <code>' + escapeHtml(rawLife) + "</code></span><span>pre_eol <code>" + escapeHtml(rawPre) + "</code></span></div>" +
        '<button class="copy-btn" type="button" id="copyDiagRegBtn">复制寄存器</button>' +
      "</div>" +
      '<div class="diag-conclusion ' + lvl + '">' +
        "<strong>" + escapeHtml(dev.health.headline) + "</strong>" +
        (dev.health.advice ? "<span>" + escapeHtml(dev.health.advice) + "</span>" : "") +
      "</div>" +
      (dev.warnings && dev.warnings.length ? '<div class="dev-warn">' + dev.warnings.map((w) => "⚠ " + escapeHtml(w)).join("<br>") + "</div>" : "");

    const copyBtn = document.getElementById("copyDiagRegBtn");
    if (copyBtn) copyBtn.addEventListener("click", () => copyText(copyPayload, copyBtn));
  }

  function fmtUptime(sec) {
    if (!sec || sec <= 0) return "—";
    const d = Math.floor(sec / 86400);
    const h = Math.floor((sec % 86400) / 3600);
    const m = Math.floor((sec % 3600) / 60);
    if (d > 0) return d + " 天 " + h + " 小时";
    if (h > 0) return h + " 小时 " + m + " 分";
    return m + " 分钟";
  }

  function renderSystemLoadSection(sys) {
    if (!sys) return;

    const cpu = sys.cpu || {};
    const mem = sys.memory || {};
    const net = sys.network || {};
    const th = sys.thermal || {};
    const cores = cpu.cores || 0;

    if (els.sysUptimePill) {
      els.sysUptimePill.textContent = "已运行 " + fmtUptime(sys.uptime_seconds) + (cores ? " · " + cores + " 核" : "");
    }
    if (els.sysLoadAvgPill) {
      els.sysLoadAvgPill.textContent = cpu.available
        ? "排队负荷 " + (cpu.load_1 || 0).toFixed(2) + " / " + (cpu.load_5 || 0).toFixed(2) + " / " + (cpu.load_15 || 0).toFixed(2)
        : "排队负荷 —";
    }

    if (els.sysCpuVal) {
      if (cpu.available) {
        const pct = Number(cpu.usage_percent) || 0;
        const cLvl = pct >= 90 ? "crit" : pct >= 70 ? "warn" : "ok";
        const iow = Number(cpu.iowait_percent) || 0;
        els.sysCpuVal.textContent = pct.toFixed(1) + "%";
        els.sysCpuVal.className = "stat-big " + cLvl;
        if (els.sysCpuCoresHint) els.sysCpuCoresHint.textContent = cores ? cores + " 核" : "在线";
        if (els.sysCpuBreakSub) {
          els.sysCpuBreakSub.textContent =
            "用户态 " + (cpu.user_percent || 0).toFixed(1) + "% · 系统 " + (cpu.system_percent || 0).toFixed(1) + "% · 磁盘等待 " + iow.toFixed(1) + "%" + (iow >= 15 ? "（硬盘偏忙）" : "");
        }
      } else {
        els.sysCpuVal.textContent = "--";
        els.sysCpuVal.className = "stat-big unknown";
        if (els.sysCpuCoresHint) els.sysCpuCoresHint.textContent = "未读取";
        if (els.sysCpuBreakSub) els.sysCpuBreakSub.textContent = cpu.note || "需要只读读取 /proc";
      }
    }

    if (els.sysMemVal) {
      if (mem.available) {
        const mpct = Number(mem.usage_percent) || 0;
        const mLvl = mpct >= 90 ? "crit" : mpct >= 78 ? "warn" : "ok";
        els.sysMemVal.textContent = mpct.toFixed(1) + "%";
        els.sysMemVal.className = "stat-big " + mLvl;
        const usedGB = (mem.used_mb / 1024).toFixed(2);
        const totGB = (mem.total_mb / 1024).toFixed(2);
        if (els.sysMemTotalHint) els.sysMemTotalHint.textContent = usedGB + " / " + totGB + " GB";
        if (els.sysMemDetailSub) {
          const cacheStr = mem.cached_mb != null ? "文件缓存 " + (mem.cached_mb / 1024).toFixed(2) + " GB" : "可用 " + ((mem.available_mb || 0) / 1024).toFixed(2) + " GB";
          const swapStr = mem.swap_total_mb > 0 ? " · 交换区 " + (mem.swap_used_mb || 0) + "/" + mem.swap_total_mb + " MB" : "";
          els.sysMemDetailSub.textContent = cacheStr + swapStr;
        }
      } else {
        els.sysMemVal.textContent = "--";
        els.sysMemVal.className = "stat-big unknown";
        if (els.sysMemTotalHint) els.sysMemTotalHint.textContent = "未读取";
        if (els.sysMemDetailSub) els.sysMemDetailSub.textContent = mem.note || "需要只读读取 /proc";
      }
    }

    if (els.sysLoadVal) {
      if (cpu.available) {
        const l1 = Number(cpu.load_1) || 0;
        const cap = Math.max(1, cores || 4);
        const ratioPct = Math.round((l1 / cap) * 100);
        const lLvl = l1 >= cap * 1.5 ? "crit" : l1 >= cap * 0.85 ? "warn" : "ok";
        const feel = lLvl === "crit" ? "高负载" : lLvl === "warn" ? "偏忙" : "轻松";
        els.sysLoadVal.textContent = l1.toFixed(2);
        els.sysLoadVal.className = "stat-big " + lLvl;
        if (els.sysProcsHint) els.sysProcsHint.textContent = feel + " · 占 " + cap + " 核 " + ratioPct + "%";
        if (els.sysLoadSub) els.sysLoadSub.textContent = "5分钟 " + (cpu.load_5 || 0).toFixed(2) + " · 15分钟 " + (cpu.load_15 || 0).toFixed(2) + (cpu.total_procs ? " · 进程 " + cpu.total_procs : "");
      } else {
        els.sysLoadVal.textContent = "--";
        els.sysLoadVal.className = "stat-big unknown";
        if (els.sysProcsHint) els.sysProcsHint.textContent = "—";
        if (els.sysLoadSub) els.sysLoadSub.textContent = "等待 /proc/loadavg";
      }
    }

    if (els.sysNetRxVal && els.sysNetTxVal) {
      if (net.available) {
        els.sysNetRxVal.textContent = fmtBytesPerSec(net.rx_bytes_per_sec);
        els.sysNetTxVal.textContent = fmtBytesPerSec(net.tx_bytes_per_sec);
        if (els.sysNicHint) {
          const names = (net.interfaces || []).map((i) => i.name).join(", ");
          els.sysNicHint.textContent = names || "物理网卡";
        }
      } else {
        els.sysNetRxVal.textContent = "—";
        els.sysNetTxVal.textContent = "—";
        if (els.sysNicHint) els.sysNicHint.textContent = "未读取";
      }
    }

    const zones = th.zones || [];
    const fans = th.fans || [];
    if (els.sysTempSummarySub) {
      if (zones.length) {
        const maxT = Math.max(...zones.map((z) => Number(z.temp_c) || 0));
        els.sysTempSummarySub.textContent = "最高温度 " + maxT.toFixed(1) + " °C" + (fans.length ? " · 风扇 " + fans[0].rpm + " RPM" : "");
      } else {
        els.sysTempSummarySub.textContent = (th && th.note) || "未读到温感";
      }
    }

    // 多系列实时负载与网络曲线
    const pts = sys.series || [];
    if (els.sysLoadChartHost) {
      const loadSeries = [
        { name: "CPU 总负载", color: "var(--cat-1)", isPrimary: true, points: pts.map((p) => ({ t: p.t, val: Number(p.cpu_pct) || 0 })) },
        { name: "用户态 User", color: "var(--cat-3)", isPrimary: false, points: pts.map((p) => ({ t: p.t, val: Number(p.user_pct) || 0 })) },
        { name: "I/O 等待 IOWait", color: "var(--cat-2)", isPrimary: false, points: pts.map((p) => ({ t: p.t, val: Number(p.iowait_pct) || 0 })) },
        { name: "内存占用率", color: "var(--cat-6)", isPrimary: false, points: pts.map((p) => ({ t: p.t, val: Number(p.mem_pct) || 0 })) },
      ];
      renderTimeSeriesCard({
        key: "sysload",
        compact: false,
        chartHost: els.sysLoadChartHost,
        legendHost: els.sysLoadLegendHost,
        tableWrap: els.sysLoadTableWrap,
        series: loadSeries,
        unitType: "pct",
        yFixedMax: 100,
        thresholds: [{ val: 80, color: "var(--warn)", label: "80% 高负载线" }],
        windowBadge: els.sysLoadWindowBadge,
        ariaLabel: "主机 CPU 与内存利用率实时多系列曲线",
      });
    }

    if (els.sysNetChartHost) {
      const netSeries = [
        { name: "下行接收 (RX)", color: "var(--cat-3)", isPrimary: true, points: pts.map((p) => ({ t: p.t, val: Number(p.rx_bps) || 0 })) },
        { name: "上行发送 (TX)", color: "var(--cat-1)", isPrimary: false, points: pts.map((p) => ({ t: p.t, val: Number(p.tx_bps) || 0 })) },
      ];
      renderTimeSeriesCard({
        key: "sysnet",
        compact: false,
        chartHost: els.sysNetChartHost,
        legendHost: els.sysNetLegendHost,
        tableWrap: els.sysNetTableWrap,
        series: netSeries,
        unitType: "bps",
        windowBadge: els.sysNetWindowBadge,
        ariaLabel: "主机网络接口实时吞吐速率曲线",
      });
    }

    if (els.sysTempBadge) {
      if (zones.length) {
        const maxT = Math.max(...zones.map((z) => Number(z.temp_c) || 0));
        els.sysTempBadge.textContent = zones.length + " 个温区 · 峰值 " + maxT.toFixed(1) + " °C";
      } else {
        els.sysTempBadge.textContent = "未读取";
      }
    }

    if (els.sysSensorsBody) {
      if (!zones.length && !fans.length) {
        els.sysSensorsBody.innerHTML = '<div class="sys-unavailable">' + escapeHtml((th && th.note) || "未发现可读取的温度或风扇传感器") + "</div>";
      } else {
        let html = "";
        zones.forEach((z) => {
          const temp = Number(z.temp_c) || 0;
          const lvl = temp >= 80 ? "crit" : temp >= 65 ? "warn" : "ok";
          html +=
            '<div class="sensor-chip">' +
              '<div class="sensor-chip-top">' +
                '<span class="sensor-chip-name" title="' + escapeHtml(z.name) + '">' + escapeHtml(z.name) + "</span>" +
                '<span class="sensor-chip-val ' + lvl + '">' + temp.toFixed(1) + " °C</span>" +
              "</div>" +
              '<span class="bar-track"><span class="bar-fill ' + lvl + '" style="width:' + Math.min(100, Math.max(4, temp)).toFixed(1) + '%"></span></span>' +
            "</div>";
        });
        fans.forEach((f) => {
          html +=
            '<div class="sensor-chip">' +
              '<div class="sensor-chip-top">' +
                '<span class="sensor-chip-name" title="' + escapeHtml(f.name) + '">' + escapeHtml(f.name) + "</span>" +
                '<span class="sensor-chip-val">' + escapeHtml(String(f.rpm)) + " RPM</span>" +
              "</div>" +
              '<span class="bar-track"><span class="bar-fill ok" style="width:' + Math.min(100, Math.max(10, (f.rpm / 3500) * 100)).toFixed(1) + '%"></span></span>' +
            "</div>";
        });
        els.sysSensorsBody.innerHTML = html;
      }
    }
  }

  function renderDisksHealthSection(sys) {
    const grid = els.disksHealthGrid;
    const summaryEl = els.diskSummaryPills;
    if (!grid) return;

    const allDisks = (sys && sys.disks) || [];
    const okCnt = allDisks.filter((d) => safeLevel(d.health_level) === "ok").length;
    const warnCnt = allDisks.filter((d) => safeLevel(d.health_level) === "warn").length;
    const critCnt = allDisks.filter((d) => safeLevel(d.health_level) === "crit").length;
    const unauthCnt = allDisks.filter((d) => !d.available).length;
    const temps = allDisks.filter((d) => d.available && d.temp_c > 0).map((d) => d.temp_c);

    if (summaryEl) {
      summaryEl.innerHTML =
        '<span class="mini-pill">共 ' + allDisks.length + " 块物理盘</span>" +
        (okCnt > 0 ? '<span class="status-badge ok">' + levelIconSvg("ok") + "良好 " + okCnt + "</span>" : "") +
        (warnCnt > 0 ? '<span class="status-badge warn">' + levelIconSvg("warn") + "预警 " + warnCnt + "</span>" : "") +
        (critCnt > 0 ? '<span class="status-badge crit">' + levelIconSvg("crit") + "高危 " + critCnt + "</span>" : "") +
        (temps.length ? '<span class="mini-pill">最高盘温 ' + Math.max(...temps).toFixed(0) + " °C</span>" : "") +
        (unauthCnt > 0 ? '<span class="mini-pill">未授权/休眠 ' + unauthCnt + "</span>" : "");
    }

    if (!allDisks.length) {
      grid.innerHTML = '<article class="gpanel"><div class="empty-inline">未检测到独立物理磁盘（HDD / SATA SSD / NVMe）</div></article>';
      return;
    }

    const filtered = allDisks.filter((d) => {
      const k = (d.kind || "").toLowerCase();
      if (state.diskFilter === "ssd") return k.includes("nvme") || k.includes("ssd");
      if (state.diskFilter === "hdd") return k.includes("hdd");
      if (state.diskFilter === "issue") return safeLevel(d.health_level) !== "ok";
      return true;
    }).slice().sort((a, b) => levelRank(b.health_level) - levelRank(a.health_level));

    if (!filtered.length) {
      grid.innerHTML = '<article class="gpanel"><div class="empty-inline">当前筛选条件下无匹配硬盘</div></article>';
      return;
    }

    grid.innerHTML = filtered.map((d) => {
      const lvl = d.available ? safeLevel(d.health_level || ((d.reallocated_sector_ct || d.pending_sector_ct) ? "warn" : "ok")) : "unknown";
      const badgeText = d.available
        ? (d.smart_passed === false ? "SMART 失败" : (LEVEL_LABEL[lvl] || "正常"))
        : (d.health_headline && d.health_headline.includes("休眠") ? "休眠跳过" : "基础读取");
      const kindLabel = (d.kind || "Disk") + (d.rpm ? " · " + d.rpm + " RPM" : "");
      const capStr = d.capacity_bytes > 0 ? fmtBytesTotal(d.capacity_bytes) : "—";
      const headline = d.health_headline || (d.available ? "SMART 健康状态良好" : "未授权读取 SMART 详情");

      let wearBlock = "";
      if (d.available && d.used_percent != null) {
        const rem = Math.max(0, 100 - d.used_percent);
        const wLvl = d.used_percent >= 95 ? "crit" : d.used_percent >= 80 ? "warn" : "ok";
        wearBlock =
          '<div class="disk-wear-block">' +
            '<div class="disk-wear-head"><span>SSD 剩余寿命' + (d.available_spare != null ? "（备用块 " + d.available_spare + "%）" : "") + "</span><b>余 " + rem + "% · 已用 " + d.used_percent + "%</b></div>" +
            '<span class="bar-track"><span class="bar-fill ' + wLvl + '" style="width:' + rem + '%"></span></span>' +
          "</div>";
      }

      let lifespanStrip = "";
      if (d.available && d.lifespan_summary) {
        const tbwBadge = d.est_total_tbw > 0 ? '<span class="tbw-chip">推算总耐写 ~' + d.est_total_tbw + " TBW</span>" : "";
        lifespanStrip =
          '<div class="disk-lifespan-strip">' +
            "<span>" + escapeHtml(d.lifespan_summary) + "</span>" +
            tbwBadge +
          "</div>";
      }

      const tWarnHDD = Number(state.settings && state.settings.temp_warn_hdd) || 52;
      const tWarnNVMe = Number(state.settings && state.settings.temp_warn_nvme) || 65;
      const tWarn = d.kind === "NVMe SSD" ? tWarnNVMe : tWarnHDD;
      const tCrit = tWarn + 10;
      const tempLvl = !d.temp_c ? "" : d.temp_c >= tCrit ? "crit" : d.temp_c >= tWarn ? "warn" : "ok";
      const ageLabel = d.power_on_hours > 0 ? fmtHoursAsAge(d.power_on_hours) : "—";
      const ageHoursSub = d.available && d.power_on_hours >= 24
        ? '<span class="disk-hours-sub">' + escapeHtml(d.power_on_hours.toLocaleString("en-US") + " 小时") + "</span>"
        : "";
      const ageTip = d.power_on_hours > 0 ? "累计通电 " + d.power_on_hours.toLocaleString("en-US") + " 小时" : "";
      const badRealloc = d.reallocated_sector_ct || 0;
      const badPend = d.pending_sector_ct || 0;
      const badUnc = d.uncorrectable_sector_ct || 0;
      const badDelta7 = (d.reallocated_delta_7d || 0) + (d.pending_delta_7d || 0) + (d.uncorrectable_delta_7d || 0);

      let thirdCellLabel = "历史累计写入";
      let thirdCellValHtml = escapeHtml(d.total_written_bytes > 0 ? fmtBytesTotal(d.total_written_bytes) : "—");
      let thirdCellCls = "";
      if (d.kind === "NVMe SSD" || d.kind === "SATA SSD") {
        thirdCellLabel = "媒体错误 / 累计写入";
        thirdCellValHtml = escapeHtml(d.media_errors > 0 ? d.media_errors + " 错误" : (d.total_written_bytes > 0 ? fmtBytesTotal(d.total_written_bytes) : "0 错误"));
        thirdCellCls = d.media_errors > 0 ? "crit" : "ok";
      } else if (d.available) {
        thirdCellLabel = "坏扇区 (05/C5/C6)";
        thirdCellValHtml = escapeHtml(badRealloc + " / " + badPend + " / " + badUnc) +
          (badDelta7 > 0 ? '<span class="disk-delta-pill">近7天 +' + badDelta7 + "</span>" : "");
        thirdCellCls = badUnc > 0 || badDelta7 >= 3 ? "crit" : (badRealloc + badPend > 0 || badDelta7 > 0 ? "warn" : "ok");
      }

      let spinStrip = "";
      if (d.available && d.kind === "HDD" && (d.start_stop_count > 0 || d.load_cycle_count > 0 || d.power_cycle_count > 0)) {
        const lcDelta = d.load_cycle_delta_7d > 0 ? "（近7天 +" + d.load_cycle_delta_7d + "）" : "";
        const crcStr = d.udma_crc_error_ct > 0 ? " · 接口错(C7) " + d.udma_crc_error_ct : "";
        spinStrip =
          '<div class="disk-spin-strip">' +
            "<span>启停 " + (d.start_stop_count || 0).toLocaleString() + " 次 · 通电 " + (d.power_cycle_count || 0).toLocaleString() + " 次</span>" +
            "<span>磁头加载(C1) " + (d.load_cycle_count || 0).toLocaleString() + escapeHtml(lcDelta + crcStr) + "</span>" +
          "</div>";
      }

      return (
        '<article class="gpanel disk-health-card">' +
          '<div class="disk-card-top">' +
            '<div class="disk-id-wrap">' +
              '<div class="disk-name-line">' +
                '<span class="disk-dev-name">' + escapeHtml(d.device) + "</span>" +
                '<span class="disk-kind-tag">' + escapeHtml(kindLabel) + "</span>" +
                (d.system_role ? '<span class="disk-sys-tag">' + escapeHtml(d.system_role) + "</span>" : "") +
                '<span class="mini-pill">' + escapeHtml(capStr) + "</span>" +
              "</div>" +
              '<span class="disk-model-sub" title="' + escapeHtml(d.model || d.device) + '">' + escapeHtml(d.model || "未报告型号") + "</span>" +
            "</div>" +
            '<span class="status-badge ' + lvl + '">' + levelIconSvg(lvl) + escapeHtml(badgeText) + "</span>" +
          "</div>" +
          '<div class="disk-headline ' + lvl + '">' + escapeHtml(headline) + "</div>" +
          wearBlock +
          lifespanStrip +
          '<div class="disk-kv-grid">' +
            '<div class="disk-kv-cell"><span>温度</span><b class="' + tempLvl + '">' + (d.available && d.temp_c > 0 ? d.temp_c.toFixed(0) + " °C" : "—") + "</b></div>" +
            '<div class="disk-kv-cell" title="' + escapeHtml(ageTip) + '"><span>已服役时长</span><b>' + escapeHtml(d.available ? ageLabel : "—") + ageHoursSub + "</b></div>" +
            '<div class="disk-kv-cell"><span>' + escapeHtml(thirdCellLabel) + '</span><b class="' + thirdCellCls + '">' + thirdCellValHtml + "</b></div>" +
          "</div>" +
          spinStrip +
          (!d.available && d.note ? '<div class="disk-degrade-note">' + escapeHtml(d.note) + "</div>" : "") +
          '<div class="disk-io-footer">' +
            "<span>实时读写 · 读 " + escapeHtml(fmtBytesPerSec(d.read_bytes_per_sec || 0)) + " · 写 " + escapeHtml(fmtBytesPerSec(d.write_bytes_per_sec || 0)) +
            (d.daily_write_avg_bytes > 0 ? " · 估算日均 " + escapeHtml(fmtBytesPerDay(d.daily_write_avg_bytes)) : "") + "</span>" +
            '<span class="head-tools"><span>' + escapeHtml(fmtIops(d.iops || 0)) + '</span><button class="disk-io-link-btn" type="button" data-view-disk-io="' + escapeHtml((d.device || "").replace(/^\/dev\//, "")) + '">日写入趋势</button></span>' +
          "</div>" +
          '<p class="mini muted" data-ssd-coverage-device="' + escapeHtml((d.device || "").replace(/^\/dev\//, "")) + '"></p>' +
        "</article>"
      );
    }).join("");
    syncPhysicalCardAttribution();

    grid.querySelectorAll("[data-view-disk-io]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const short = btn.getAttribute("data-view-disk-io");
        if (!short) return;
        state.dailyIoDevice = short;
        syncDailyIoDeviceOptions();
        loadDailyIOOnly();
        const card = document.getElementById("dailyIoCard");
        if (card) card.scrollIntoView({ behavior: "smooth", block: "center" });
      });
    });
  }

  function renderSystemPanels(sys) {
    renderSystemLoadSection(sys);
    renderDisksHealthSection(sys);
    syncDailyIoDeviceOptions();
    if (!state.dailyIO && state.dailyIoDevice) {
      loadDailyIOOnly();
    }
  }

  // ---------- 历史热力图、12 月柱状图与事件流 ----------

  function renderTrendSummary(dailyStats, monthlyStats) {
    if (!els.trendSummaryPills) return;
    const dev = getActiveDevice();
    const isSmart = isSmartSystemDevice(dev);
    const sampled = (dailyStats || []).filter((s) => Boolean(s.level));
    const critDays = sampled.filter((s) => s.level === "crit").length;
    const warnDays = sampled.filter((s) => s.level === "warn").length;
    let maxTier = 0;
    let maxUsed = -1;
    (dailyStats || []).forEach((s) => {
      if (s.life_time_typ_a > maxTier) maxTier = s.life_time_typ_a;
      if (s.used_percent != null && s.used_percent > maxUsed) maxUsed = s.used_percent;
    });
    (monthlyStats || []).forEach((s) => {
      if (s.life_time_typ_a > maxTier) maxTier = s.life_time_typ_a;
      if (s.used_percent != null && s.used_percent > maxUsed) maxUsed = s.used_percent;
    });

    const peakChip = isSmart
      ? '<span class="mini-pill">最高已用：' + escapeHtml(maxUsed >= 0 ? maxUsed + "%" : "—") + "</span>"
      : '<span class="mini-pill">最高档位：' + escapeHtml(maxTier > 0 ? typShort(maxTier) : "—") + "</span>";

    els.trendSummaryPills.innerHTML =
      '<span class="mini-pill">设备：' + escapeHtml(state.currentDevice || "—") + "</span>" +
      '<span class="mini-pill">近 90 天采样：' + sampled.length + " 天</span>" +
      peakChip +
      (critDays > 0 ? '<span class="status-badge crit">' + levelIconSvg("crit") + "高危 " + critDays + " 天</span>" : "") +
      (warnDays > 0 ? '<span class="status-badge warn">' + levelIconSvg("warn") + "关注 " + warnDays + " 天</span>" : "");
  }

  function renderHeatmap(stats) {
    const host = els.heatmapContainer;
    if (!host) return;
    if (!stats || !stats.length) {
      host.innerHTML = '<div class="empty-inline">暂无历史数据，请等待下一次扫描</div>';
      return;
    }

    const firstDate = new Date(stats[0].date + "T00:00:00");
    const firstDow = Number.isNaN(firstDate.getTime()) ? 0 : (firstDate.getDay() + 6) % 7;
    const slots = [];
    for (let i = 0; i < firstDow; i++) slots.push(null);
    stats.forEach((s) => slots.push(s));

    const weeks = Math.ceil(slots.length / 7);
    const cell = 22;
    const gap = 4;
    const step = cell + gap;
    const padL = 30;
    const padT = 18;
    const padR = 6;
    const padB = 4;
    const W = padL + weeks * step + padR;
    const H = padT + 7 * step + padB;

    const weekDayLabels = [{ row: 0, text: "一" }, { row: 2, text: "三" }, { row: 4, text: "五" }, { row: 6, text: "日" }];
    let svg = '<svg class="heatmap-svg" viewBox="0 0 ' + W + " " + H + '" role="img" aria-label="近 90 天每日健康状态热力图">';
    weekDayLabels.forEach((d) => {
      svg += '<text class="chart-tick" x="' + (padL - 8) + '" y="' + (padT + d.row * step + cell * 0.72) + '" text-anchor="end">' + d.text + "</text>";
    });

    let lastMonth = "";
    for (let col = 0; col < weeks; col++) {
      let colMonth = "";
      for (let row = 0; row < 7; row++) {
        const idx = col * 7 + row;
        const item = idx < slots.length ? slots[idx] : null;
        if (item && item.date) {
          const ym = item.date.slice(0, 7);
          if (ym !== lastMonth && (row === 0 || col === 0 || item.date.slice(8) === "01")) {
            colMonth = Number(item.date.slice(5, 7)) + "月";
            lastMonth = ym;
          }
          const x = padL + col * step;
          const y = padT + row * step;
          const lvl = item.level ? safeLevel(item.level) : "none";
          const wearSuffix = item.life_time_typ_a > 0
            ? " · " + typShort(item.life_time_typ_a)
            : (item.used_percent != null ? " · 已用 " + item.used_percent + "%" : "");
          const tip = item.level
            ? item.date + " · " + (LEVEL_LABEL[lvl] || lvl) + wearSuffix
            : item.date + " · 无采样数据";
          svg +=
            '<rect class="heat-cell-rect" x="' + x + '" y="' + y + '" width="' + cell + '" height="' + cell + '"' +
            ' data-level="' + lvl + '" data-idx="' + idx + '" tabindex="0" aria-label="' + escapeHtml(tip) + '"></rect>';
        }
      }
      if (colMonth) {
        svg += '<text class="chart-tick" x="' + (padL + col * step) + '" y="12">' + escapeHtml(colMonth) + "</text>";
      }
    }
    svg += "</svg>";
    host.innerHTML = svg;

    host.querySelectorAll(".heat-cell-rect").forEach((rect) => {
      const idx = Number(rect.getAttribute("data-idx"));
      const item = slots[idx];
      if (!item) return;
      const lvl = item.level ? safeLevel(item.level) : "none";
      const wearRow = item.life_time_typ_a > 0
        ? '<div class="tt-row"><span class="tt-key">最高档位</span><span class="tt-val">' + escapeHtml(typShort(item.life_time_typ_a)) + "</span></div>"
        : (item.used_percent != null ? '<div class="tt-row"><span class="tt-key">已用寿命</span><span class="tt-val">' + escapeHtml(item.used_percent + "%") + "</span></div>" : "");
      const html =
        '<div class="tt-head">' + escapeHtml(item.date) + "</div>" +
        '<div class="tt-row"><span class="tt-key">状态</span><span class="tt-val">' + escapeHtml(item.level ? (LEVEL_LABEL[lvl] || lvl) : "无采样数据") + "</span></div>" +
        wearRow;

      rect.addEventListener("pointerenter", (e) => showTooltip(e.clientX, e.clientY, html));
      rect.addEventListener("pointermove", (e) => showTooltip(e.clientX, e.clientY, html));
      rect.addEventListener("pointerleave", hideTooltip);
      rect.addEventListener("focus", () => showTooltipForEl(rect, html));
      rect.addEventListener("blur", hideTooltip);
    });
  }

  function renderMonthly(stats) {
    const host = els.monthlyChart;
    const tableWrap = els.monthlyTableWrap;
    if (!host) return;
    const isSmart = isSmartSystemDevice(getActiveDevice());
    if (els.monthlyChartTitle) {
      els.monthlyChartTitle.textContent = isSmart ? "近 12 个月已用寿命月度统计（%）" : "近 12 个月磨损档位月度统计";
    }
    if (!stats || !stats.length) {
      host.innerHTML = '<div class="empty-inline">暂无历史数据，请等待下一次扫描</div>';
      if (tableWrap) tableWrap.innerHTML = "";
      return;
    }

    const W = 680;
    const H = 195;
    const padL = isSmart ? 44 : 38;
    const padR = 54;
    const padT = 16;
    const padB = 26;
    const plotW = W - padL - padR;
    const plotH = H - padT - padB;
    const maxVal = isSmart ? 100 : 11;
    const ticks = isSmart ? [0, 25, 50, 80, 95] : [0, 3, 6, 9, 11];
    const warnMark = isSmart ? 80 : 9;
    const critMark = isSmart ? 95 : 11;

    let gridSvg = "";
    ticks.forEach((tick) => {
      const y = padT + plotH * (1 - tick / maxVal);
      const isCrit = tick === critMark;
      const isWarn = tick === warnMark;
      if (isCrit || isWarn) {
        const col = isCrit ? "var(--crit)" : "var(--warn)";
        gridSvg += '<line class="chart-ref-line" x1="' + padL + '" y1="' + y.toFixed(1) + '" x2="' + (W - padR) + '" y2="' + y.toFixed(1) + '" stroke="' + col + '"/>';
        gridSvg += '<text class="chart-ref-label" x="' + (W - padR + 6) + '" y="' + (y + 3.5).toFixed(1) + '" fill="' + col + '">' + (isSmart ? (isCrit ? "95% 高危" : "80% 预警") : (isCrit ? "11 超限" : "9 预警")) + "</text>";
      } else {
        gridSvg += '<line class="' + (tick === 0 ? "chart-axis-line" : "chart-gridline") + '" x1="' + padL + '" y1="' + y.toFixed(1) + '" x2="' + (W - padR) + '" y2="' + y.toFixed(1) + '"/>';
      }
      gridSvg += '<text class="chart-tick" x="' + (padL - 8) + '" y="' + (y + 3.5).toFixed(1) + '" text-anchor="end">' + (isSmart ? tick + "%" : tick + (isCrit ? "+" : "")) + "</text>";
    });

    const slotW = plotW / stats.length;
    const barW = Math.min(24, Math.max(10, slotW * 0.46));
    let barsSvg = "";

    stats.forEach((s, idx) => {
      const cx = padL + slotW * (idx + 0.5);
      const bx = cx - barW / 2;
      const hasData = Boolean(s.level);
      const v = isSmart
        ? (s.used_percent != null && s.used_percent >= 0 ? s.used_percent : 0)
        : (s.life_time_typ_a != null && s.life_time_typ_a >= 0 ? s.life_time_typ_a : 0);
      const clampedV = Math.min(v, maxVal);
      const barH = hasData ? Math.max(6, (clampedV / maxVal) * plotH) : 0;
      const by = padT + plotH - barH;
      const lvl = hasData ? safeLevel(s.level) : "none";
      const fill = lvl === "crit" ? "var(--crit)" : lvl === "warn" ? "var(--warn)" : lvl === "ok" ? "var(--good)" : "var(--off)";

      if (hasData) {
        const r = Math.min(4, barW / 2, barH / 2);
        const path =
          "M " + bx.toFixed(1) + " " + (padT + plotH).toFixed(1) +
          " L " + bx.toFixed(1) + " " + (by + r).toFixed(1) +
          " Q " + bx.toFixed(1) + " " + by.toFixed(1) + " " + (bx + r).toFixed(1) + " " + by.toFixed(1) +
          " L " + (bx + barW - r).toFixed(1) + " " + by.toFixed(1) +
          " Q " + (bx + barW).toFixed(1) + " " + by.toFixed(1) + " " + (bx + barW).toFixed(1) + " " + (by + r).toFixed(1) +
          " L " + (bx + barW).toFixed(1) + " " + (padT + plotH).toFixed(1) + " Z";
        const ariaVal = isSmart ? ("已用 " + v + "%") : typLabel(v);
        barsSvg += '<path class="month-bar-rect" d="' + path + '" fill="' + fill + '" data-m-idx="' + idx + '" tabindex="0" aria-label="' + escapeHtml(s.month + " " + ariaVal) + '"></path>';
        if (v >= warnMark) {
          barsSvg += '<text class="chart-tick" x="' + cx.toFixed(1) + '" y="' + (by - 4).toFixed(1) + '" text-anchor="middle">' + (isSmart ? v + "%" : v) + "</text>";
        }
      } else {
        barsSvg += '<line x1="' + bx.toFixed(1) + '" y1="' + (padT + plotH - 1) + '" x2="' + (bx + barW).toFixed(1) + '" y2="' + (padT + plotH - 1) + '" stroke="var(--axis)" stroke-width="2" stroke-dasharray="3 2"></line>';
        barsSvg += '<rect x="' + (cx - slotW / 2).toFixed(1) + '" y="' + padT + '" width="' + slotW.toFixed(1) + '" height="' + plotH + '" fill="transparent" data-m-idx="' + idx + '" tabindex="0" aria-label="' + escapeHtml(s.month + " 无数据") + '"></rect>';
      }

      const mm = s.month.slice(5);
      const label = idx === 0 || mm === "01" ? s.month.slice(2).replace("-", "/") : mm + "月";
      barsSvg += '<text class="chart-tick" x="' + cx.toFixed(1) + '" y="' + (H - 6) + '" text-anchor="middle">' + escapeHtml(label) + "</text>";
    });

    host.innerHTML = '<svg class="svg-chart" viewBox="0 0 ' + W + " " + H + '" role="img" aria-label="近 12 个月磨损统计图">' + gridSvg + barsSvg + "</svg>";

    host.querySelectorAll("[data-m-idx]").forEach((el) => {
      const idx = Number(el.getAttribute("data-m-idx"));
      const s = stats[idx];
      if (!s) return;
      const lvl = s.level ? safeLevel(s.level) : "none";
      const valTxt = !s.level ? "—" : (isSmart ? (s.used_percent != null ? s.used_percent + "%" : "—") : typLabel(s.life_time_typ_a));
      const html =
        '<div class="tt-head">' + escapeHtml(s.month) + "</div>" +
        '<div class="tt-row"><span class="tt-key">状态</span><span class="tt-val">' + escapeHtml(s.level ? (LEVEL_LABEL[lvl] || lvl) : "无采样数据") + "</span></div>" +
        '<div class="tt-row"><span class="tt-key">' + (isSmart ? "已用寿命" : "磨损档位") + '</span><span class="tt-val">' + escapeHtml(valTxt) + "</span></div>";

      el.addEventListener("pointerenter", (e) => showTooltip(e.clientX, e.clientY, html));
      el.addEventListener("pointermove", (e) => showTooltip(e.clientX, e.clientY, html));
      el.addEventListener("pointerleave", hideTooltip);
      el.addEventListener("focus", () => showTooltipForEl(el, html));
      el.addEventListener("blur", hideTooltip);
    });

    if (tableWrap) {
      tableWrap.innerHTML =
        '<table class="data-table"><thead><tr><th>月份</th><th>状态</th><th>' + (isSmart ? "最高已用寿命" : "最高磨损档位") + "</th></tr></thead><tbody>" +
        stats.map((s) => {
          const lvl = s.level ? safeLevel(s.level) : "unknown";
          const valTxt = !s.level ? "—" : (isSmart ? (s.used_percent != null ? s.used_percent + "%" : "—") : typLabel(s.life_time_typ_a));
          return "<tr><td>" + escapeHtml(s.month) + "</td><td>" + escapeHtml(s.level ? (LEVEL_LABEL[lvl] || lvl) : "无采样") + "</td><td>" + escapeHtml(valTxt) + "</td></tr>";
        }).join("") +
        "</tbody></table>";
    }
  }

  function renderEventList(events) {
    if (!els.eventList) return;
    if (!events || !events.length) {
      els.eventList.innerHTML = '<div class="empty-inline">暂无历史记录</div>';
      return;
    }
    els.eventList.innerHTML = events.map((ev) => {
      const lvl = safeLevel(ev.level);
      const worstTyp = Math.max(ev.life_time_typ_a || 0, ev.life_time_typ_b || 0);
      const tierStr = worstTyp > 0 ? typShort(worstTyp) : (ev.used_percent != null ? "已用 " + ev.used_percent + "%" : "");
      return (
        '<div class="event-row">' +
          '<span class="event-dot ' + lvl + '" aria-hidden="true"></span>' +
          '<span class="event-time">' + escapeHtml(fmtDateTime(ev.time)) + "</span>" +
          '<span class="event-dev" title="' + escapeHtml(ev.device) + '">' + escapeHtml(ev.device) + "</span>" +
          '<span class="event-msg">' +
            (tierStr ? '<span class="event-tier">' + escapeHtml(tierStr) + "</span>" : "") +
            '<span class="status-badge ' + lvl + '">' + levelIconSvg(lvl) + escapeHtml(LEVEL_LABEL[lvl]) + "</span>" +
          "</span>" +
        "</div>"
      );
    }).join("");
  }

  // ---------- 视图聚合渲染与接口请求 ----------

  function renderAllDeviceViews() {
    renderDevicePills();
    renderTopStats();
    renderDiskIOChartsAndPartitions();
    renderDiagCard();
  }

  function loadEvents() {
    state.lastFetch.events = Date.now();
    const target = state.eventScope === "current" && state.currentDevice ? state.currentDevice : "all";
    return fetch("/api/events/recent?device=" + encodeURIComponent(target) + "&limit=20", { cache: "no-store" })
      .then((r) => r.json())
      .then((data) => renderEventList(data.events || []))
      .catch(() => renderEventList([]));
  }

  function loadDeviceHistoryAndStats() {
    const dev = state.currentDevice;
    if (!dev) {
      renderWearHistoryChart([]);
      renderTrendSummary([], []);
      renderHeatmap([]);
      renderMonthly([]);
      return loadDailyIOOnly();
    }

    if (state.historyAbort) state.historyAbort.abort();
    const ac = typeof AbortController !== "undefined" ? new AbortController() : null;
    state.historyAbort = ac;
    const signal = ac ? ac.signal : undefined;
    state.lastFetch.history = Date.now();

    syncDailyIoDeviceOptions();
    const dailyTarget = state.dailyIoDevice || dev;
    const q = "device=" + encodeURIComponent(dev);
    return Promise.all([
      fetch("/api/history?" + q + "&days=" + state.wearDays, { cache: "no-store", signal }).then((r) => r.json()),
      fetch("/api/stats/daily?" + q + "&days=90", { cache: "no-store", signal }).then((r) => r.json()),
      fetch("/api/stats/monthly?" + q + "&months=12", { cache: "no-store", signal }).then((r) => r.json()),
      fetch("/api/daily-io?device=" + encodeURIComponent(dailyTarget) + "&days=" + state.dailyIoDays, { cache: "no-store", signal }).then((r) => r.json()),
    ]).then(([hist, daily, monthly, dailyIo]) => {
      renderWearHistoryChart(hist.samples || []);
      const dStats = daily.stats || [];
      const mStats = monthly.stats || [];
      renderTrendSummary(dStats, mStats);
      renderHeatmap(dStats);
      renderMonthly(mStats);
      state.dailyIO = dailyIo;
      renderDailyIOChart(dailyIo);
    }).catch((err) => {
      if (err && err.name === "AbortError") return;
      renderWearHistoryChart([]);
      renderHeatmap([]);
      renderMonthly([]);
      renderDailyIOChart(null);
    });
  }

  function loadWriters() {
    state.lastFetch.writers = Date.now();
    const seq = ++state.writersReqSeq;
    const period = state.writersPeriod || "live";
    return fetch("/api/writers?period=" + encodeURIComponent(period), { cache: "no-store" })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then((data) => {
        if (seq !== state.writersReqSeq) return;
        state.writers = data;
        renderWriters(data);
      })
      .catch(() => {});
  }

  let attributionPending;
  let physicalCardAttribution;
  let lastCronFetch = 0;
  let cronPending;
  let selectedCronTask = "";
  let pendingCronTask = "";
  let lastCronTaskFetch = 0;
  let cronTaskSequence = 0;
  const cronDetails = document.getElementById("writeAttributionCron");
  const writeHistoryDetails = document.getElementById("writeAttributionHistory");
  const writeWindowSelect = document.getElementById("writeAttributionWindow");
  const writeHistoryBody = document.getElementById("writeAttributionHistoryBody");
  let writeHistoryRequest;
  let lastHistoryFetch = 0;

  function attributionAmount(bytes) {
    if (bytes == null) return "—";
    const { num, unit } = fmtBytesParts(bytes);
    return '<span title="' + escapeHtml(String(bytes)) + ' 字节">' + num + ' ' + unit + '</span>';
  }

  function attributionTime(iso, includeDate) {
    return iso ? escapeHtml(includeDate ? iso.slice(5, 16).replace("T", " ") : iso.slice(11, 19)) : "—";
  }

  function syncPhysicalCardAttribution() {
    for (const row of document.querySelectorAll("[data-ssd-coverage-device]")) {
      const data = physicalCardAttribution;
      const show = data?.available && row.dataset.ssdCoverageDevice === data.device;
      row.hidden = !show;
      if (show) {
        const seconds = data.device_seconds;
        const coverage = Math.floor(seconds / 3600) + " 小时 " + Math.floor(seconds % 3600 / 60) + " 分 " + seconds % 60 + " 秒";
        row.innerHTML = '近 24 小时窗口实测 ' + attributionAmount(data.device_bytes) + ' · 已覆盖 ' + coverage;
      }
    }
  }

  function renderSSDWriterRanking(writers, empty) {
    if (!writers || !writers.length) return '<p class="empty-inline">' + empty + '</p>';
    const rows = writers.map((row, i) => '<tr><td>' + (i + 1) + '</td><th scope="row">' +
      escapeHtml(row.name) + (row.group ? '<div class="mini muted">' + escapeHtml(row.group) + '</div>' : '') +
      '</th><td>' + attributionAmount(row.bytes) + '</td></tr>').join("");
    return '<div class="table-wrap"><table class="data-table"><thead><tr><th scope="col">排名</th>' +
      '<th scope="col">应用、容器或宿主机服务</th><th scope="col">写入这块 SSD</th></tr></thead><tbody>' + rows + '</tbody></table></div>';
  }

  function loadWriteHistory() {
    if (!writeHistoryDetails?.open) return;
    const selected = writeWindowSelect.value;
    writeHistoryRequest?.abort();
    const request = new AbortController();
    writeHistoryRequest = request;
    lastHistoryFetch = Date.now();
    const url = "/api/write-attribution/history" + (selected ? "?at=" + encodeURIComponent(selected) : "");
    fetch(url, { cache: "no-store", signal: request.signal }).then((response) => {
      if (!response.ok) throw new Error("HTTP " + response.status);
      return response.json();
    }).then((data) => {
      const options = (data.windows || []).map((period) => {
        const key = Math.floor(Date.parse(period.start) / 1000);
        const { num, unit } = fmtBytesParts(period.device_bytes);
        return '<option value="' + key + '">' + attributionTime(period.start, true) + '–' + attributionTime(period.end, false).slice(0, 5) +
          ' · ' + num + ' ' + unit + '</option>';
      }).join("");
      const optionHTML = '<option value="">写入量最高的一段</option>' + options;
      if (writeWindowSelect.innerHTML !== optionHTML) {
        writeWindowSelect.innerHTML = optionHTML;
        writeWindowSelect.value = Array.from(writeWindowSelect.options).some(o => o.value === selected) ? selected : "";
      }
      const period = data.selected;
      const html = period ? '<p><strong>' + attributionTime(period.start, true) + '–' + attributionTime(period.end, false).slice(0, 5) +
        ' · /dev/' + escapeHtml(data.device) + ' 整盘写入 ' + attributionAmount(period.device_bytes) + '</strong></p>' +
        '<p class="mini muted">覆盖 ' + period.sampled_seconds + ' 秒 · 服务计数覆盖 ' + period.attributed_seconds +
        ' 秒 · 已归到服务 ' + attributionAmount(period.attributed_bytes) + ' · 未归因 ' + attributionAmount(period.unattributed_bytes) +
        (period.excess_bytes ? ' · 服务计数超额 ' + attributionAmount(period.excess_bytes) : '') + '</p>' +
        renderSSDWriterRanking(data.writers, "这一段没有可归到服务的写入。") +
        renderCronTrace(data.trace, attributionAmount, true) : '<p class="empty-inline">等待两次有效采样。</p>';
      if (writeHistoryBody.innerHTML !== html) writeHistoryBody.innerHTML = html;
    }).catch((error) => {
      if (error.name !== "AbortError" && !writeHistoryBody.hasChildNodes()) writeHistoryBody.textContent = "读取写入历史失败。";
    }).finally(() => {
      if (writeHistoryRequest === request) writeHistoryRequest = undefined;
    });
  }

  writeHistoryDetails?.addEventListener("toggle", loadWriteHistory);
  writeWindowSelect?.addEventListener("change", loadWriteHistory);

  function loadCronTaskDetail() {
    if (!cronDetails || !cronDetails.open || !selectedCronTask) return Promise.resolve();
    const task = selectedCronTask;
    if (pendingCronTask === task) return Promise.resolve();
    pendingCronTask = task;
    const seq = ++cronTaskSequence;
    lastCronTaskFetch = Date.now();
    const panel = document.getElementById("writeAttributionTaskDetail");
    panel.hidden = false;
    return fetch("/api/write-attribution/cron/task?task=" + encodeURIComponent(task), { cache: "no-store" })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then((data) => {
        if (seq !== cronTaskSequence) return;
        const detail = (label, value) => value ? '<div class="mini attribution-file">' + label + ' <code>' +
          escapeHtml(value) + '</code></div>' : '';
        const processes = (data.processes || []).map((p) => {
          const size = fmtBytesParts(Number(p.last_write_bytes) || 0);
          const files = (p.writable_files || []).map((f) => {
            const evidence = [f.kind, f.filesystem, f.source, f.selected_ssd ? "所选 SSD 已关联" : "物理盘未确认"].filter(Boolean);
            return '<li><code>' + escapeHtml(f.path) + '</code><div class="mini muted attribution-file">' +
              escapeHtml(evidence.join(" · ")) + '</div>' +
              detail("挂载点", f.mount) + detail("最后修改", f.modified_at) + '</li>';
          }).join("");
          return '<div class="writer-item"><b>PID ' + escapeHtml(p.pid) + '</b>' +
            detail("程序路径", p.executable) + detail("脚本路径", p.task_path) +
            detail("父进程", [p.parent, p.parent_pid ? "PID " + p.parent_pid : ""].filter(Boolean).join(" · ")) +
            detail("服务分组", p.cgroup) +
            (p.last_write_at ? detail("最近一次采样写入（所有盘）", p.last_write_at + " · " + size.num + " " + size.unit) : "") +
            (files ? '<b class="mini">当前可写文件</b><ul class="attribution-task-files">' + files + '</ul>' :
              '<p class="mini muted">本轮未看到可读取的可写文件。任务可能已经关闭了文件。</p>') + '</div>';
        }).join("");
        const html = '<h3>' + escapeHtml(task) + ' 的进程与文件</h3>' +
          (task === "file_search_server" ? '<p class="mini muted">名称提示它可能与文件搜索或索引有关。可用下方程序路径和索引文件线索核对。</p>' : '') +
          (processes ? processes + '<p class="mini muted">文件路径和修改时间用于定位活动。写入量按进程统计。</p>' :
            '<p class="empty-inline">本轮未捕捉到这个任务的运行进程。</p>');
        if (panel.innerHTML !== html) panel.innerHTML = html;
      })
      .catch(() => {
        if (seq === cronTaskSequence) panel.textContent = "读取任务详情失败。请确认已开启进程 I/O。";
      })
      .finally(() => {
        if (seq === cronTaskSequence) pendingCronTask = "";
      });
  }

  function renderCronTrace(trace, formatWrite, historical = false) {
    if (!trace) return "";
    const statuses = {
      starting: "正在启动写入事件采集。",
      disabled: "进程采集已关闭。",
      running: trace.mode === "filename" ? "采集中，当前内核只能提供文件名。" : "采集中。",
      no_disk: "等待可验证的物理 SSD。",
      no_group: "未找到可读取的宿主机 Cron 服务组（cgroup v2）。",
      missing_tool: "当前镜像没有 bpftrace。",
      no_tracefs: "容器无法读取内核探针信息（tracefs）。",
      unavailable: "无法挂载写入探针。请检查宿主机 BTF、eBPF 权限和内核支持。",
    };
    const when = (value) => value ? new Date(value).toLocaleString() : "—";
    const rows = (trace.rows || []).map((row) => '<tr><td>' + escapeHtml(row.process) + '</td><td>' +
      escapeHtml(row.path || "路径未取得") + '</td><td>' + formatWrite(row.bytes) + ' / ' + escapeHtml(String(row.writes)) + ' 次</td><td>' +
      (row.selected ? "所选 SSD 的直接挂载" : row.device !== "0:0" ? '其他设备号 · ' + escapeHtml(row.device) : '物理盘未确认') +
      '</td><td>' + escapeHtml(when(row.at)) + '</td></tr>').join("");
    const processes = (trace.processes || []).map((process, i) => '<tr><td>' + (i + 1) + '</td><th scope="row">' + escapeHtml(process.name) +
      '<div class="mini muted">' + (process.executable && process.executable !== process.name ? escapeHtml(process.executable) + ' · ' : '') +
      '父进程 ' + escapeHtml(process.parent || "—") + ' · PID ' + process.pid + '</div></th><td>' + formatWrite(process.bytes) +
      '</td><td>' + formatWrite(process.selected_bytes) + '</td><td>' + formatWrite(process.other_bytes) + '</td><td>' +
      formatWrite(process.unknown_bytes) + '</td><td>' + escapeHtml(when(process.at)) + '</td></tr>').join("");
    const totals = trace.bytes ? '<p class="mini">应用写入 ' + formatWrite(trace.bytes) +
      ' · 关联所选 SSD ' + formatWrite(trace.selected_bytes) + ' · 未关联所选 SSD ' + formatWrite(trace.unmapped_bytes) + '</p>' : '';
    const gaps = (trace.lost_events || trace.omitted_bytes || trace.process_omitted_bytes) ? '<p class="mini muted">丢失或无法解析的事件 ' +
      escapeHtml(String(trace.lost_events || 0)) + ' 条 · 未展示的文件明细 ' + formatWrite(trace.omitted_bytes) +
      (trace.process_omitted_bytes ? ' · 未展示的进程合计 ' + formatWrite(trace.process_omitted_bytes) : '') + '</p>' : '';
    return '<section><h3>' + (historical ? '同期 Cron 进程与文件线索' : 'Cron 实时文件写入') + '</h3><p class="mini muted">' +
      escapeHtml(statuses[trace.status] || "状态未知。") + (trace.since ? ' 本次启动于 ' + escapeHtml(when(trace.since)) : '') + '</p>' + totals + gaps +
      (processes ? '<div class="table-wrap"><table class="data-table"><thead><tr><th scope="col">排名</th><th scope="col">进程</th>' +
        '<th scope="col">应用写入合计</th><th scope="col">所选 SSD 挂载</th><th scope="col">其他设备号</th><th scope="col">物理盘未确认</th>' +
        '<th scope="col">最近记录</th></tr></thead><tbody>' + processes + '</tbody></table></div>' : '') +
      (rows ? '<div class="table-wrap"><table class="data-table"><thead><tr><th scope="col">进程</th><th scope="col">文件</th>' +
        '<th scope="col">写入 / 次数</th><th scope="col">设备关联</th><th scope="col">最近记录</th></tr></thead><tbody>' + rows + '</tbody></table></div>' : '') +
      '<p class="mini muted">最多保留近 24 小时的内存记录。这里统计应用写入文件时返回的字节，不计入上方物理盘总量。缓存回写、多盘文件系统以及未覆盖的写入方式会留下差异。</p></section>';
  }

  function loadAttributionCron() {
    if (!cronDetails || !cronDetails.open) return Promise.resolve();
    if (cronPending) return cronPending;
    lastCronFetch = Date.now();
    const body = document.getElementById("writeAttributionCronBody");
    if (!body.hasChildNodes()) body.textContent = "正在读取宿主机定时任务…";
    cronPending = fetch("/api/write-attribution/cron", { cache: "no-store" })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then((data) => {
        const rows = (items, empty) => (items || []).map((item) =>
          '<li class="writer-item"><div class="writer-top"><b>' + escapeHtml(item.name) + '</b><span class="mini muted">' +
          escapeHtml(item.when || "") + '</span></div>' +
          (item.source ? '<div class="mini muted">' + escapeHtml(item.source) + '</div>' : '') + '</li>').join("") ||
          '<li class="empty-inline">' + empty + "</li>";
        const taskWrites = new Map((data.writes || []).map((row) => [row.name, row]));
        for (const item of [...(data.recent || []), ...(data.running || []), ...(data.scheduled || [])]) {
          if (!taskWrites.has(item.name) && taskWrites.size < 40) taskWrites.set(item.name, null);
        }
        const formatWrite = (value) => {
          const p = fmtBytesParts(Number(value) || 0);
          return escapeHtml(p.num + " " + p.unit);
        };
        const taskRows = Array.from(taskWrites, ([name, row]) =>
          '<tr><th scope="row"><button type="button" class="disk-io-link-btn" data-cron-task="' + escapeHtml(name) +
          '" aria-controls="writeAttributionTaskDetail">查看 ' + escapeHtml(name) + '</button></th><td>' +
          (row && row.ssd_sampled ? formatWrite(row.ssd_bytes) : "未确认") + '</td><td>' +
          (row ? formatWrite(row.bytes) : "未采到") + "</td></tr>").join("");
        const taskTable = '<h3>按任务统计的近 24 小时写入</h3>' +
          (taskRows ? '<div class="table-wrap"><table class="data-table"><thead><tr><th scope="col">任务</th><th scope="col">所选 SSD（估算）</th>' +
            '<th scope="col">进程写入（所有盘）</th></tr></thead><tbody>' + taskRows + '</tbody></table></div>' :
            '<p class="empty-inline">等待任务记录或进程采样。</p>') +
          '<p class="mini muted">同名任务合计。SSD 列只统计能关联该盘的采样，已包含在所有盘一列中。短命任务、后台写回和无法验证的挂载可能留下缺口。</p>';
        const logSource = data.log_source ? '<p class="mini muted">宿主机日志 · ' + escapeHtml(data.log_source) + '</p>' : '';
        const html = renderCronTrace(data.trace, formatWrite) + taskTable + logSource + '<div class="attribution-rankings"><section><h3>近期执行记录</h3><ul class="writers-list">' +
          rows(data.recent, "未读到近期 Cron 执行记录。") + '</ul></section><section><h3>已配置的系统计划</h3><ul class="writers-list">' +
          rows(data.scheduled, "未读到系统计划配置。") + '</ul></section><section><h3>采样时运行的任务</h3><ul class="writers-list">' +
          rows(data.running, "采样时未看到正在运行的 Cron 任务。") + "</ul></section></div>";
        if (body.innerHTML !== html) body.innerHTML = html;
      })
      .catch(() => { body.textContent = "读取定时任务失败。"; })
      .finally(() => { cronPending = undefined; });
    return cronPending;
  }

  if (cronDetails) {
    cronDetails.addEventListener("toggle", () => {
      if (cronDetails.open) {
        loadAttributionCron();
        loadCronTaskDetail();
      }
    });
    cronDetails.addEventListener("click", (event) => {
      const button = event.target.closest("[data-cron-task]");
      if (!button) return;
      const panel = document.getElementById("writeAttributionTaskDetail");
      const selected = button.getAttribute("data-cron-task");
      if (selected !== selectedCronTask) {
        selectedCronTask = selected;
        panel.hidden = false;
        panel.textContent = "正在读取 " + selectedCronTask + " 的进程与文件…";
        loadCronTaskDetail();
      }
      panel.scrollIntoView({ block: "nearest" });
    });
  }

  function loadWriteAttribution() {
    const root = document.getElementById("writeAttribution");
    if (!root) return Promise.resolve();
    if (attributionPending) return attributionPending;
    const coverage = document.getElementById("writeAttributionCoverage");
    const body = document.getElementById("writeAttributionBody");
    attributionPending = fetch("/api/write-attribution", { cache: "no-store" })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then((data) => {
        root.hidden = !data.device;
        physicalCardAttribution = data;
        syncPhysicalCardAttribution();
        if (root.hidden) return;
        if (writeHistoryDetails?.open && !writeHistoryRequest && Date.now() - lastHistoryFetch >= 15000) loadWriteHistory();
        document.getElementById("writeAttributionDisk").textContent = "/dev/" + data.device;
        const duration = (value) => {
          const seconds = Number(value) || 0;
          const h = Math.floor(seconds / 3600);
          const m = Math.floor(seconds / 60) % 60;
          return (h ? h + " 小时 " : "") + (m ? m + " 分 " : "") + seconds % 60 + " 秒";
        };
        // The backend encodes its local offset. Keep Cron timestamps and
        // the sampling time on the same clock even in a remote browser.
        const generated = String(data.generated_at || "");
        const stamp = generated.match(/^\d{4}-\d{2}-\d{2}T(\d{2}:\d{2}:\d{2})/);
        const sampleTime = stamp && !generated.startsWith("0001") ? " · 最近采样 " + stamp[1] : "";
        const status = (data.available
          ? "已覆盖 " + duration(data.device_seconds) + " / 24 小时 · cgroup " + duration(data.cgroup_seconds) +
            " · 进程 " + duration(data.process_seconds) + (data.note ? " · " + data.note : "")
          : data.note || "等待采样。") + sampleTime;
        if (coverage.textContent !== status) coverage.textContent = status;
        if (!data.available) {
          body.replaceChildren();
          return;
        }
        const amount = attributionAmount;
        const metric = (label, n) => '<div class="writer-item"><span class="mini muted">' + label + "</span><strong>" + amount(n) + "</strong></div>";
        const recent = data.recent_device_write;
        const rate = '<div class="writer-item"><span class="mini muted">整盘实时写入速度 · /dev/' + escapeHtml(data.device) +
          '</span><strong>' + (recent ? fmtBytesPerSec(recent.bps) : "—") + '</strong><span class="mini muted">' +
          (recent ? '最近 ' + duration(Math.max(1, Math.round(recent.seconds))) + ' · ' +
            escapeHtml(String(recent.from).slice(11, 19)) + '–' + escapeHtml(String(recent.to).slice(11, 19)) +
            ' · 写入 ' + amount(recent.bytes) : '等待两次连续采样') + '</span></div>';
        const rows = (writers, empty) => (writers || []).map((w) =>
          '<li class="writer-item"><div class="writer-top"><b>' + escapeHtml(w.name) +
          (w.group ? " · " + escapeHtml(w.group) : "") + "</b><span>" + (w.bytes ? amount(w.bytes) : "—") +
          "</span></div>" + (w.active_files || []).map((f) =>
            '<div class="mini muted attribution-file">' + escapeHtml(f.path) + " · " +
            (f.verified_mount ? "设备挂载已验证" : "路径线索，物理盘未验证") + "</div>").join("") + "</li>").join("") ||
          '<li class="empty-inline">' + empty + "</li>";
        const dockerRows = (data.docker_writes || []).map((row) => {
          const id = escapeHtml(row.id.slice(0, 12));
          return '<tr><th scope="row">' + (row.name ? escapeHtml(row.name) + '<div class="mini muted">' + id + '</div>' : '容器 ' + id) +
            '</th><td>' + amount(row.bytes) + '</td><td>' + amount(row.recent_bytes) + '</td></tr>';
        }).join("");
        const dockerPanel = '<section class="attribution-cron"><h3>这块 SSD 的 Docker 容器写入</h3>' +
          (dockerRows ? '<div class="table-wrap"><table class="data-table"><thead><tr><th scope="col">容器</th>' +
            '<th scope="col">近 24 小时已记录</th><th scope="col">最近 ' + (data.docker_recent_seconds ? duration(data.docker_recent_seconds) : '一次采样') +
            '新增</th></tr></thead><tbody>' + dockerRows + '</tbody></table></div>' : '<p class="empty-inline">' +
            (data.cgroup_seconds ? '所选盘暂无可对照的 Docker 容器计数。' : '等待宿主机提供有效的 cgroup 写入计数。') + '</p>') +
          '<p class="mini muted">容器数据已计入上方服务总量。— 表示最近一段没有可对照的样本。</p></section>';
        const vmRows = (data.virtual_disks || []).map((v) => {
          const source = v.source === "disk" ? "虚拟磁盘 " + escapeHtml(v.disk) : "QEMU 进程（所有盘）";
          const placement = v.on_ssd ? "镜像挂载已确认在所选 SSD" : "物理盘位置未确认";
          const stamp = String(v.last_at || "").slice(11, 19);
          return '<li class="writer-item"><b>' + escapeHtml(v.name) + " · " + source + "</b>" +
            '<div class="mini">' + escapeHtml(stamp) + " 结束的 " + duration(v.last_seconds) +
            "内：虚拟机 " + amount(v.last_bytes) + " / 同期整块 SSD " + amount(v.last_ssd_bytes) +
            '</div><div class="mini muted">近 24 小时已对照 ' + duration(v.seconds) +
            "：虚拟机 " + amount(v.bytes) + " / 同期整块 SSD " + amount(v.ssd_bytes) +
            " · " + placement + "</div></li>";
        }).join("");
        const vmPanel = '<section><h3>虚拟机写入对照</h3><p class="mini muted">' +
          escapeHtml(data.vm_note || "等待读取虚拟机计数。") + '</p><ul class="writers-list">' +
          (vmRows || '<li class="empty-inline">尚无两次可对照的虚拟机采样。</li>') +
          '</ul><p class="mini muted">每行独立对照同一时段。虚拟磁盘、进程与整盘是不同层的计数。缓存和文件系统会影响数值，不能直接相加或相减。</p></section>';
        const html = '<div class="attribution-metrics">' +
          rate + metric("近 24 小时设备实际写入", data.device_bytes) + metric("cgroup 已归因", data.attributed_bytes) +
          metric("未归因（含内核 / 文件系统）", data.unattributed_bytes) + metric("cgroup 超出设备计数", data.excess_bytes) +
          '</div><p class="mini muted">每次采样对账。未归因包含内核写回、文件系统元数据、未观测进程及采样缺口。</p>' +
          '<div class="attribution-rankings"><section><h3>本次采样写入排名</h3>' +
          renderSSDWriterRanking(recent && recent.writers, "本次采样暂无可归到服务的写入。") + '</section>' +
          '<section><h3>近 24 小时写入排名</h3>' +
          renderSSDWriterRanking(data.group_writers, "这块 SSD 暂无可归到服务的写入。") + '<p class="mini muted">其余已归因 ' +
          amount(data.other_attributed_bytes) + '</p></section><section><h3>进程估算与近期活跃文件</h3><ul class="writers-list">' +
          rows(data.process_writers, "暂无符合条件的进程或活跃文件。") +
          '</ul><p class="mini muted">进程字节为估算，可能与容器重复，因此独立展示。文件路径表示最近仍以可写方式打开。</p></section></div>' + dockerPanel + vmPanel;
        if (body.innerHTML !== html) body.innerHTML = html;
      })
      .catch(() => {
        if (!root.hidden) {
          coverage.textContent = "刷新失败，保留上次数据。";
        }
      })
      .finally(() => { attributionPending = undefined; });
    return attributionPending;
  }

  function applySettingsToUi(st) {
    if (!st) return;
    state.settings = Object.assign({}, state.settings, st);
    if ([500, 1000, 3000].includes(Number(st.endurance_factor))) {
      state.enduranceFactor = Number(st.endurance_factor);
      if (els.enduranceSelect) {
        els.enduranceSelect.value = String(state.enduranceFactor);
        syncSelectFace(els.enduranceSelect, els.enduranceFace);
      }
    }
    if (els.setEndurance) els.setEndurance.value = String(state.settings.endurance_factor || 1000);
    if (els.setSpikeMult) els.setSpikeMult.value = String(state.settings.spike_multiplier || 2.5);
    if (els.setDailyWarnGB) els.setDailyWarnGB.value = String(state.settings.daily_write_warn_gb || 20);
    if (els.setTempHDD) els.setTempHDD.value = String(state.settings.temp_warn_hdd || 52);
    if (els.setTempNVMe) els.setTempNVMe.value = String(state.settings.temp_warn_nvme || 65);
    if (els.setStandby) els.setStandby.checked = Boolean(state.settings.respect_standby);
    if (els.setRetentionDays) els.setRetentionDays.value = String(state.settings.retention_days || 180);
    if (els.setFlushMin) els.setFlushMin.value = String(state.settings.flush_interval_min || 5);
    if (els.setIdlePowerSave) els.setIdlePowerSave.checked = state.settings.idle_power_save !== false;
    if (els.setEnableProcessIO) els.setEnableProcessIO.checked = state.settings.enable_process_io !== false;
    if (els.setQuietAccessLog) els.setQuietAccessLog.checked = state.settings.quiet_access_log !== false;
    if (els.setMaskHost) els.setMaskHost.checked = Boolean(state.settings.report_mask_hostname);
    if (els.setMaskModel) els.setMaskModel.checked = Boolean(state.settings.report_mask_model_tail);
    if (els.reportMaskHostCheck) els.reportMaskHostCheck.checked = Boolean(state.settings.report_mask_hostname);
    if (els.reportMaskModelCheck) els.reportMaskModelCheck.checked = Boolean(state.settings.report_mask_model_tail);
  }

  function renderRuntimeDiag(rt) {
    if (!els.runtimeDiagStats || !rt) return;
    const heapMB = ((Number(rt.heap_alloc_bytes) || 0) / (1024 * 1024)).toFixed(1);
    const sysMB = ((Number(rt.sys_bytes) || 0) / (1024 * 1024)).toFixed(1);
    const dirP = fmtBytesParts(Number(rt.data_dir_bytes) || 0);
    const modeStr = rt.sampling_mode === "idle_powersave" ? "省电待机" : "实时活跃";
    els.runtimeDiagStats.textContent =
      "程序堆内存 " + heapMB + " MB（系统预留 " + sysMB + " MB）· 协程 " + (rt.num_goroutine || 0) +
      " · /data 历史总计 " + dirP.num + " " + dirP.unit +
      "（保留 " + (rt.retention_days || 180) + " 天 / 每 " + (rt.flush_interval_min || 5) + " 分钟落盘）· 当前模式：" + modeStr;
  }

  function loadRuntimeDiag() {
    return fetch("/api/runtime", { cache: "no-store" })
      .then((r) => r.json())
      .then(renderRuntimeDiag)
      .catch(() => {});
  }

  function loadSettings() {
    return fetch("/api/settings", { cache: "no-store" })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then((st) => {
        applySettingsToUi(st);
        renderTopStats();
        if (state.dailyIO) renderDailyIOChart(state.dailyIO);
        if (state.system) renderDisksHealthSection(state.system);
      })
      .catch(() => {});
  }

  function saveSettingsPayload(partial) {
    const merged = Object.assign({}, state.settings, partial);
    return fetch("/api/settings", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(merged),
    })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then((saved) => {
        applySettingsToUi(saved);
        renderTopStats();
        if (state.dailyIO) renderDailyIOChart(state.dailyIO);
        if (state.system) renderDisksHealthSection(state.system);
        return saved;
      });
  }

  function installLightDismissFallback(dialog) {
    if (!dialog || "closedBy" in HTMLDialogElement.prototype) return;
    const outside = (e) => {
      const r = dialog.getBoundingClientRect();
      return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };
    let downOut = false;
    dialog.addEventListener("pointerdown", (e) => { downOut = outside(e); });
    dialog.addEventListener("pointerup", (e) => {
      if (downOut && outside(e)) dialog.close();
      downOut = false;
    });
  }

  function initSettingsModal() {
    const dialog = els.settingsModal;
    if (!dialog) return;
    installLightDismissFallback(dialog);

    if (els.settingsBtn) {
      els.settingsBtn.addEventListener("click", () => {
        if (els.settingsStatus) {
          els.settingsStatus.textContent = "";
          els.settingsStatus.className = "settings-status";
        }
        applySettingsToUi(state.settings);
        loadRuntimeDiag();
        if (typeof dialog.showModal === "function") {
          if (!dialog.open) dialog.showModal();
        } else {
          dialog.setAttribute("open", "");
        }
      });
    }

    if (els.pruneNowBtn) {
      els.pruneNowBtn.addEventListener("click", () => {
        els.pruneNowBtn.disabled = true;
        fetch("/api/maintenance/prune", { method: "POST", cache: "no-store" })
          .then((r) => r.json())
          .then((rt) => {
            renderRuntimeDiag(rt);
            if (els.settingsStatus) {
              els.settingsStatus.textContent = "✓ 已完成过期数据整理与内存回收";
              els.settingsStatus.className = "settings-status";
            }
            loadDeviceHistoryAndStats();
          })
          .catch((err) => {
            if (els.settingsStatus) {
              els.settingsStatus.textContent = "整理失败：" + err.message;
              els.settingsStatus.className = "settings-status err";
            }
          })
          .finally(() => {
            els.pruneNowBtn.disabled = false;
          });
      });
    }

    if (els.settingsResetBtn) {
      els.settingsResetBtn.addEventListener("click", () => {
        applySettingsToUi({
          endurance_factor: 1000,
          temp_warn_hdd: 52,
          temp_warn_nvme: 65,
          spike_multiplier: 2.5,
          daily_write_warn_gb: 20,
          respect_standby: true,
          retention_days: 180,
          flush_interval_min: 5,
          idle_power_save: true,
          enable_process_io: true,
          quiet_access_log: true,
          report_mask_hostname: true,
          report_mask_model_tail: false,
        });
        if (els.settingsStatus) {
          els.settingsStatus.textContent = "已填回默认值，点击「保存配置」后生效";
          els.settingsStatus.className = "settings-status";
        }
      });
    }

    if (els.settingsForm) {
      els.settingsForm.addEventListener("submit", (e) => {
        e.preventDefault();
        if (els.settingsSaveBtn) els.settingsSaveBtn.disabled = true;
        const next = {
          endurance_factor: Number(els.setEndurance && els.setEndurance.value) || 1000,
          spike_multiplier: Number(els.setSpikeMult && els.setSpikeMult.value) || 2.5,
          daily_write_warn_gb: Number(els.setDailyWarnGB && els.setDailyWarnGB.value) || 20,
          temp_warn_hdd: Number(els.setTempHDD && els.setTempHDD.value) || 52,
          temp_warn_nvme: Number(els.setTempNVMe && els.setTempNVMe.value) || 65,
          respect_standby: Boolean(els.setStandby && els.setStandby.checked),
          retention_days: Number(els.setRetentionDays && els.setRetentionDays.value) || 180,
          flush_interval_min: Number(els.setFlushMin && els.setFlushMin.value) || 5,
          idle_power_save: Boolean(els.setIdlePowerSave && els.setIdlePowerSave.checked),
          enable_process_io: Boolean(els.setEnableProcessIO && els.setEnableProcessIO.checked),
          quiet_access_log: Boolean(els.setQuietAccessLog && els.setQuietAccessLog.checked),
          report_mask_hostname: Boolean(els.setMaskHost && els.setMaskHost.checked),
          report_mask_model_tail: Boolean(els.setMaskModel && els.setMaskModel.checked),
        };
        saveSettingsPayload(next)
          .then(() => {
            if (els.settingsStatus) {
              els.settingsStatus.textContent = "✓ 已保存到 /data/settings.json 并立即生效";
              els.settingsStatus.className = "settings-status";
            }
            loadSystem();
            loadWriters();
            loadRuntimeDiag();
          })
          .catch((err) => {
            if (els.settingsStatus) {
              els.settingsStatus.textContent = "保存失败：" + err.message;
              els.settingsStatus.className = "settings-status err";
            }
          })
          .finally(() => {
            if (els.settingsSaveBtn) els.settingsSaveBtn.disabled = false;
          });
      });
    }
  }

  let lastStatusAnnouncement = "";
  function announceStatus(el, msg, isErr) {
    if (!el) return;
    let out = msg;
    if (out === lastStatusAnnouncement) out += "\u00A0";
    lastStatusAnnouncement = out;
    el.textContent = out;
    el.className = (el.id === "posterFeedback" || el.id === "textCopyFeedback" ? "report-feedback" : "settings-status") + (isErr ? " err" : "");
  }

  function downloadBlob(blob, filename) {
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 4000);
  }

  function initReportModal() {
    const dialog = els.reportModal;
    if (!dialog) return;
    installLightDismissFallback(dialog);

    const setTab = (tab) => {
      state.reportTab = tab;
      document.querySelectorAll("[data-report-tab]").forEach((btn) => {
        const active = btn.getAttribute("data-report-tab") === tab;
        btn.setAttribute("aria-selected", String(active));
        btn.setAttribute("aria-pressed", String(active));
      });
      if (els.reportPosterPane) els.reportPosterPane.hidden = tab !== "poster";
      if (els.reportTextPane) els.reportTextPane.hidden = tab !== "text";
      if (els.posterThemeGroup) els.posterThemeGroup.hidden = tab !== "poster";
    };

    const setPosterTheme = (theme) => {
      state.posterTheme = theme;
      document.querySelectorAll("[data-poster-theme]").forEach((btn) => {
        btn.setAttribute("aria-pressed", String(btn.getAttribute("data-poster-theme") === theme));
      });
      if (state.reportData && els.reportPosterCanvas && window.NasVitalReport) {
        window.NasVitalReport.renderPoster(els.reportPosterCanvas, state.reportData, state.posterTheme);
      }
    };

    const fetchAndRenderReport = () => {
      const maskHost = els.reportMaskHostCheck ? els.reportMaskHostCheck.checked : true;
      const maskModel = els.reportMaskModelCheck ? els.reportMaskModelCheck.checked : false;
      const qs = new URLSearchParams();
      if (state.currentDevice) qs.set("device", state.currentDevice);
      qs.set("mask_host", maskHost ? "1" : "0");
      qs.set("mask_model", maskModel ? "1" : "0");

      if (els.reportMarkdownCode) els.reportMarkdownCode.textContent = "正在生成脱敏体检报告…";
      return fetch("/api/report?" + qs.toString(), { cache: "no-store" })
        .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
        .then((rep) => {
          state.reportData = rep;
          if (window.NasVitalReport) {
            if (els.reportMarkdownCode) {
              els.reportMarkdownCode.textContent = window.NasVitalReport.buildMarkdown(rep);
            }
            if (els.reportPosterCanvas) {
              window.NasVitalReport.renderPoster(els.reportPosterCanvas, rep, state.posterTheme);
            }
          }
        })
        .catch((err) => {
          if (els.reportMarkdownCode) els.reportMarkdownCode.textContent = "拉取体检报告失败：" + err.message;
          announceStatus(els.posterFeedback, "拉取数据失败：" + err.message, true);
        });
    };

    if (els.reportBtn) {
      els.reportBtn.addEventListener("click", () => {
        const curMode = document.documentElement.getAttribute("data-mode");
        setPosterTheme(curMode === "light" ? "ceramic" : "obsidian");
        setTab("poster");
        if (els.posterFeedback) els.posterFeedback.textContent = "";
        if (els.textCopyFeedback) els.textCopyFeedback.textContent = "";
        if (typeof dialog.showModal === "function") {
          if (!dialog.open) dialog.showModal();
        } else {
          dialog.setAttribute("open", "");
        }
        fetchAndRenderReport();
      });
    }

    document.querySelectorAll("[data-report-tab]").forEach((btn) => {
      btn.addEventListener("click", () => setTab(btn.getAttribute("data-report-tab") || "poster"));
    });
    document.querySelectorAll("[data-poster-theme]").forEach((btn) => {
      btn.addEventListener("click", () => setPosterTheme(btn.getAttribute("data-poster-theme") || "obsidian"));
    });
    if (els.reportMaskHostCheck) els.reportMaskHostCheck.addEventListener("change", fetchAndRenderReport);
    if (els.reportMaskModelCheck) els.reportMaskModelCheck.addEventListener("change", fetchAndRenderReport);

    const dateStamp = () => {
      const d = new Date();
      return d.getFullYear() + pad2(d.getMonth() + 1) + pad2(d.getDate());
    };

    if (els.downloadPosterPngBtn && els.reportPosterCanvas) {
      els.downloadPosterPngBtn.addEventListener("click", () => {
        els.reportPosterCanvas.toBlob((blob) => {
          if (!blob) {
            announceStatus(els.posterFeedback, "生成 PNG 失败，请重试", true);
            return;
          }
          downloadBlob(blob, "NasVital-体检海报-" + dateStamp() + ".png");
          announceStatus(els.posterFeedback, "✓ 已保存高清手机长图 PNG（可直发微信/论坛）", false);
        }, "image/png");
      });
    }

    if (els.copyPosterImgBtn && els.reportPosterCanvas) {
      els.copyPosterImgBtn.addEventListener("click", () => {
        if (!navigator.clipboard || typeof window.ClipboardItem === "undefined") {
          announceStatus(els.posterFeedback, "当前局域网 HTTP 环境不支持直拷图片，请点右侧「保存高清长图 PNG」", true);
          return;
        }
        els.reportPosterCanvas.toBlob((blob) => {
          if (!blob) {
            announceStatus(els.posterFeedback, "图片编码失败", true);
            return;
          }
          navigator.clipboard.write([new window.ClipboardItem({ "image/png": blob })])
            .then(() => announceStatus(els.posterFeedback, "✓ 已复制海报图片到剪贴板，可直接粘贴发送", false))
            .catch(() => announceStatus(els.posterFeedback, "浏览器未授权图片剪贴板（局域网 HTTP 常见），请直接下载 PNG", true));
        }, "image/png");
      });
    }

    if (els.copyReportMdBtn) {
      els.copyReportMdBtn.addEventListener("click", () => {
        const text = els.reportMarkdownCode ? els.reportMarkdownCode.textContent : "";
        if (!text) return;
        const onOk = () => announceStatus(els.textCopyFeedback, "✓ 已复制脱敏 Markdown 体检报告", false);
        const onFail = () => announceStatus(els.textCopyFeedback, "复制失败，请点击下载 Markdown 文件", true);
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(text).then(onOk).catch(() => {
            try { fallbackCopy(text, onOk); } catch (e) { onFail(); }
          });
        } else {
          try { fallbackCopy(text, onOk); } catch (e) { onFail(); }
        }
      });
    }

    if (els.downloadReportMdBtn) {
      els.downloadReportMdBtn.addEventListener("click", () => {
        const text = els.reportMarkdownCode ? els.reportMarkdownCode.textContent : "";
        if (!text) return;
        downloadBlob(new Blob([text], { type: "text/markdown;charset=utf-8" }), "NasVital-体检报告-" + dateStamp() + ".md");
        announceStatus(els.textCopyFeedback, "✓ 已下载脱敏 Markdown 报告", false);
      });
    }

    if (els.downloadReportJsonBtn) {
      els.downloadReportJsonBtn.addEventListener("click", () => {
        if (!state.reportData) return;
        const raw = JSON.stringify(state.reportData, null, 2);
        downloadBlob(new Blob([raw], { type: "application/json;charset=utf-8" }), "NasVital-体检快照-" + dateStamp() + ".json");
        announceStatus(els.textCopyFeedback, "✓ 已下载脱敏 JSON 快照", false);
      });
    }
  }

  function loadDiskIO() {
    state.lastFetch.io = Date.now();
    return fetch("/api/diskio", { cache: "no-store" })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then((data) => {
        state.diskIO = data.devices || [];
        renderTopStats();
        renderDiskIOChartsAndPartitions();
        markTick();
      })
      .catch(() => {});
  }

  function loadSystem() {
    state.lastFetch.system = Date.now();
    return fetch("/api/system", { cache: "no-store" })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then((data) => {
        state.system = data;
        renderSystemPanels(data);
        markTick();
      })
      .catch(() => {
        if (els.sysLoadChartHost && !state.system) {
          els.sysLoadChartHost.innerHTML = '<div class="empty-inline">系统负载接口请求失败，稍后将自动重试。</div>';
        }
      });
  }

  function pickInitialDevice(devices) {
    if (!devices || !devices.length) return null;
    if (state.currentDevice && devices.some((d) => d.name === state.currentDevice)) return state.currentDevice;
    // 默认选最差设备，若是同等正常/单盘则选第一块
    let worst = devices[0];
    devices.forEach((d) => {
      if (levelRank(d.health.level) > levelRank(worst.health.level)) worst = d;
    });
    return worst.name;
  }

  function applyHealthData(data) {
    const prevDev = state.currentDevice;
    state.overall = data.overall || "unknown";
    state.generatedAt = data.generated_at;
    state.devices = data.devices || [];
    state.currentDevice = pickInitialDevice(state.devices);

    if (data.error) {
      setConn("warn", "扫描异常", "后端扫描出错：" + data.error);
    } else {
      setConn("ok", "已连接", "");
    }

    renderAllDeviceViews();
    if (els.lastScan) els.lastScan.textContent = fmtDateTime(data.generated_at);
    markTick();

    if (state.lastFetch.history === 0 || prevDev !== state.currentDevice) {
      loadDeviceHistoryAndStats();
    }
    loadEvents();
  }

  function loadHealth() {
    state.lastFetch.health = Date.now();
    return fetch("/api/health", { cache: "no-store" })
      .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
      .then(applyHealthData)
      .catch((err) => {
        setConn("crit", "连接断开", "暂时无法连接 EmmcGuard 后端（" + err.message + "），将自动重试。");
      });
  }

  function refreshAllNow(forceScan) {
    if (forceScan && els.scanBtn) {
      els.scanBtn.disabled = true;
      els.scanBtn.classList.add("is-spinning");
    }
    const healthPromise = forceScan
      ? fetch("/api/scan", { method: "POST", cache: "no-store" })
          .then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); })
          .then((d) => { state.lastFetch.health = Date.now(); applyHealthData(d); })
          .catch((err) => setConn("crit", "连接断开", "手动扫描失败：" + err.message))
      : loadHealth();

    return Promise.all([healthPromise, loadDiskIO(), loadSystem(), loadWriters(), loadWriteAttribution(), loadAttributionCron(), loadDeviceHistoryAndStats(), loadEvents()]).finally(() => {
      if (forceScan && els.scanBtn) {
        els.scanBtn.disabled = false;
        els.scanBtn.classList.remove("is-spinning");
      }
    });
  }

  function scheduleLiveLoop() {
    if (state.liveTimer) {
      clearInterval(state.liveTimer);
      state.liveTimer = null;
    }
    if (!state.liveEnabled) return;

    state.liveTimer = setInterval(() => {
      if (document.hidden) return;
      const now = Date.now();
      loadDiskIO();
      loadSystem();
      loadWriters();
      loadWriteAttribution();
      if (now - lastCronFetch >= 5000) loadAttributionCron();
      if (now - lastCronTaskFetch >= 5000) loadCronTaskDetail();
      if (now - state.lastFetch.health >= Math.max(15000, state.refreshMs * 3)) loadHealth();
      if (now - state.lastFetch.history >= 60000) loadDeviceHistoryAndStats();
    }, state.refreshMs);
  }

  function syncSelectFace(selectEl, faceEl) {
    if (!selectEl || !faceEl) return;
    const opt = selectEl.options[selectEl.selectedIndex];
    faceEl.textContent = opt ? opt.textContent : selectEl.value;
  }

  function initLiveControls() {
    try {
      const savedOn = localStorage.getItem("eg-live-on");
      if (savedOn === "false") state.liveEnabled = false;
      const savedMs = Number(localStorage.getItem("eg-refresh-ms"));
      if ([2000, 5000, 10000, 30000].includes(savedMs)) state.refreshMs = savedMs;
    } catch (e) {}

    const syncUi = () => {
      if (els.liveToggleBtn) {
        els.liveToggleBtn.classList.toggle("is-on", state.liveEnabled);
        els.liveToggleBtn.setAttribute("aria-pressed", String(state.liveEnabled));
        const lbl = els.liveToggleBtn.querySelector(".live-label");
        if (lbl) lbl.textContent = state.liveEnabled ? "实时" : "暂停";
      }
      if (els.refreshSelect) {
        els.refreshSelect.value = String(state.refreshMs);
        els.refreshSelect.disabled = !state.liveEnabled;
        syncSelectFace(els.refreshSelect, els.refreshFace);
      }
    };

    syncUi();

    if (els.liveToggleBtn) {
      els.liveToggleBtn.addEventListener("click", () => {
        state.liveEnabled = !state.liveEnabled;
        try { localStorage.setItem("eg-live-on", String(state.liveEnabled)); } catch (e) {}
        syncUi();
        if (state.liveEnabled) {
          loadDiskIO();
          loadSystem();
        }
        scheduleLiveLoop();
      });
    }

    if (els.refreshSelect) {
      els.refreshSelect.addEventListener("change", () => {
        const ms = Number(els.refreshSelect.value);
        syncSelectFace(els.refreshSelect, els.refreshFace);
        if ([2000, 5000, 10000, 30000].includes(ms)) {
          state.refreshMs = ms;
          try { localStorage.setItem("eg-refresh-ms", String(ms)); } catch (e) {}
          scheduleLiveLoop();
        }
      });
    }
  }

  // ---------- 交互绑定 ----------

  document.querySelectorAll("[data-daily-io-days]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.dailyIoDays = Number(btn.getAttribute("data-daily-io-days")) || 30;
      document.querySelectorAll("[data-daily-io-days]").forEach((b) => {
        b.setAttribute("aria-pressed", String(b === btn));
      });
      loadDailyIOOnly();
    });
  });

  if (els.dailyIoDeviceSelect) {
    els.dailyIoDeviceSelect.addEventListener("change", () => {
      state.dailyIoDevice = els.dailyIoDeviceSelect.value || "";
      loadDailyIOOnly();
    });
  }

  document.querySelectorAll("[data-writers-period]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.writersPeriod = btn.getAttribute("data-writers-period") || "live";
      document.querySelectorAll("[data-writers-period]").forEach((b) => {
        b.setAttribute("aria-pressed", String(b === btn));
      });
      loadWriters();
    });
  });

  document.querySelectorAll("[data-wear-days]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.wearDays = Number(btn.getAttribute("data-wear-days")) || 90;
      document.querySelectorAll("[data-wear-days]").forEach((b) => {
        b.setAttribute("aria-pressed", String(b === btn));
      });
      loadDeviceHistoryAndStats();
    });
  });

  document.querySelectorAll("[data-part-mode]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.partCompareMode = btn.getAttribute("data-part-mode") || "24h";
      document.querySelectorAll("[data-part-mode]").forEach((b) => {
        b.setAttribute("aria-pressed", String(b === btn));
      });
      renderDiskIOChartsAndPartitions();
    });
  });

  if (els.bpsTableBtn && els.bpsTableWrap) {
    els.bpsTableBtn.addEventListener("click", () => {
      state.bpsTableOpen = !state.bpsTableOpen;
      els.bpsTableBtn.setAttribute("aria-expanded", String(state.bpsTableOpen));
      els.bpsTableWrap.hidden = !state.bpsTableOpen;
    });
  }
  if (els.iopsTableBtn && els.iopsTableWrap) {
    els.iopsTableBtn.addEventListener("click", () => {
      state.iopsTableOpen = !state.iopsTableOpen;
      els.iopsTableBtn.setAttribute("aria-expanded", String(state.iopsTableOpen));
      els.iopsTableWrap.hidden = !state.iopsTableOpen;
    });
  }
  if (els.dailyIoTableBtn && els.dailyIoTableWrap) {
    els.dailyIoTableBtn.addEventListener("click", () => {
      state.dailyIoTableOpen = !state.dailyIoTableOpen;
      els.dailyIoTableBtn.setAttribute("aria-expanded", String(state.dailyIoTableOpen));
      els.dailyIoTableWrap.hidden = !state.dailyIoTableOpen;
    });
  }
  if (els.wearTableBtn && els.wearTableWrap) {
    els.wearTableBtn.addEventListener("click", () => {
      state.wearTableOpen = !state.wearTableOpen;
      els.wearTableBtn.setAttribute("aria-expanded", String(state.wearTableOpen));
      els.wearTableWrap.hidden = !state.wearTableOpen;
    });
  }
  if (els.sysLoadTableBtn && els.sysLoadTableWrap) {
    els.sysLoadTableBtn.addEventListener("click", () => {
      state.sysLoadTableOpen = !state.sysLoadTableOpen;
      els.sysLoadTableBtn.setAttribute("aria-expanded", String(state.sysLoadTableOpen));
      els.sysLoadTableWrap.hidden = !state.sysLoadTableOpen;
    });
  }
  if (els.sysNetTableBtn && els.sysNetTableWrap) {
    els.sysNetTableBtn.addEventListener("click", () => {
      state.sysNetTableOpen = !state.sysNetTableOpen;
      els.sysNetTableBtn.setAttribute("aria-expanded", String(state.sysNetTableOpen));
      els.sysNetTableWrap.hidden = !state.sysNetTableOpen;
    });
  }
  document.querySelectorAll("[data-disk-filter]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.diskFilter = btn.getAttribute("data-disk-filter") || "all";
      document.querySelectorAll("[data-disk-filter]").forEach((b) => {
        b.setAttribute("aria-pressed", String(b === btn));
      });
      renderDisksHealthSection(state.system);
    });
  });
  if (els.monthlyTableToggle && els.monthlyTableWrap) {
    els.monthlyTableToggle.addEventListener("click", () => {
      state.monthlyTableOpen = !state.monthlyTableOpen;
      els.monthlyTableToggle.setAttribute("aria-expanded", String(state.monthlyTableOpen));
      els.monthlyTableWrap.hidden = !state.monthlyTableOpen;
    });
  }

  try {
    const savedEx = Number(localStorage.getItem("eg-endurance-x"));
    if ([500, 1000, 3000].includes(savedEx)) state.enduranceFactor = savedEx;
  } catch (e) {}
  if (els.enduranceSelect) {
    els.enduranceSelect.value = String(state.enduranceFactor);
    syncSelectFace(els.enduranceSelect, els.enduranceFace);
    els.enduranceSelect.addEventListener("change", () => {
      const val = Number(els.enduranceSelect.value);
      syncSelectFace(els.enduranceSelect, els.enduranceFace);
      if ([500, 1000, 3000].includes(val)) {
        state.enduranceFactor = val;
        try { localStorage.setItem("eg-endurance-x", String(val)); } catch (e) {}
        renderTopStats();
        saveSettingsPayload({ endurance_factor: val }).catch(() => {});
      }
    });
  }

  if (els.eventScopeAll && els.eventScopeCurrent) {
    const setScope = (scope) => {
      state.eventScope = scope;
      els.eventScopeAll.setAttribute("aria-pressed", String(scope === "all"));
      els.eventScopeCurrent.setAttribute("aria-pressed", String(scope === "current"));
      loadEvents();
    };
    els.eventScopeAll.addEventListener("click", () => setScope("all"));
    els.eventScopeCurrent.addEventListener("click", () => setScope("current"));
  }

  if (els.scanBtn) els.scanBtn.addEventListener("click", () => refreshAllNow(true));
  if (els.connRetryBtn) els.connRetryBtn.addEventListener("click", () => refreshAllNow(false));

  fetch("/api/version", { cache: "no-store" })
    .then((r) => r.json())
    .then((v) => { if (els.verText) els.verText.textContent = v.version || "dev"; })
    .catch(() => {});

  initTheme();
  initSectionNav();
  initDonate();
  initConsentFlow();
  initSettingsModal();
  initReportModal();
  initLiveControls();

  loadSettings().finally(() => {
    refreshAllNow(false);
    scheduleLiveLoop();
  });

  document.addEventListener("visibilitychange", () => {
    if (!document.hidden && state.liveEnabled) {
      refreshAllNow(false);
    }
  });
})();
