// NasVital 脱敏体检报告生成器（Markdown + JSON + 手机长图海报 PNG Canvas 渲染引擎）
(function (global) {
  "use strict";

  const LEVEL_TEXT = {
    ok: "健康良好",
    warn: "需要关注",
    crit: "高危预警",
    unknown: "数据不足",
  };

  const FONT_SANS = '-apple-system, BlinkMacSystemFont, "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Segoe UI", sans-serif';
  const FONT_MONO = '"SF Mono", ui-monospace, Menlo, Consolas, monospace';

  function fmtBytesHuman(bytes) {
    if (bytes == null || Number.isNaN(bytes) || bytes < 0) return "—";
    if (bytes === 0) return "0 B";
    if (bytes >= 1e12) return (bytes / 1e12).toFixed(2).replace(/\.00$/, "") + " TB";
    if (bytes >= 1e9) return (bytes / 1e9).toFixed(2).replace(/\.00$/, "") + " GB";
    if (bytes >= 1e6) return (bytes / 1e6).toFixed(1).replace(/\.0$/, "") + " MB";
    if (bytes >= 1e3) return (bytes / 1e3).toFixed(1).replace(/\.0$/, "") + " KB";
    return Math.round(bytes) + " B";
  }

  function fmtBpsHuman(bps) {
    if (bps == null || Number.isNaN(bps) || bps < 0) return "—";
    if (bps === 0) return "0 B/s";
    if (bps >= 1e9) return (bps / 1e9).toFixed(2) + " GB/s";
    if (bps >= 1e6) return (bps / 1e6).toFixed(2) + " MB/s";
    if (bps >= 1e3) return (bps / 1e3).toFixed(1) + " KB/s";
    return Math.round(bps) + " B/s";
  }

  function fmtDaysHuman(days) {
    if (days == null || Number.isNaN(days)) return "—";
    if (days <= 0) return "0 天";
    if (days < 1) return "约 " + Math.max(1, Math.round(days * 24)) + " 小时";
    if (days < 45) return "约 " + Math.round(days) + " 天";
    if (days < 365) return "约 " + (days / 30.4375).toFixed(1) + " 个月";
    if (days <= 36500) return "约 " + (days / 365.25).toFixed(1) + " 年";
    return "> 100 年";
  }

  function fmtHoursAge(hours) {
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

  function fmtUptimeShort(sec) {
    if (!sec || sec <= 0) return "—";
    const d = Math.floor(sec / 86400);
    const h = Math.floor((sec % 86400) / 3600);
    if (d > 0) return d + " 天 " + h + " 小时";
    const m = Math.floor((sec % 3600) / 60);
    return h > 0 ? h + " 小时 " + m + " 分" : m + " 分钟";
  }

  function fmtDateShort(iso) {
    if (!iso) return "";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    const p = (n) => (n < 10 ? "0" + n : String(n));
    return d.getFullYear() + "-" + p(d.getMonth() + 1) + "-" + p(d.getDate()) + " " + p(d.getHours()) + ":" + p(d.getMinutes());
  }

  function isSmartSysDev(dev) {
    return Boolean(dev && dev.kind && dev.kind !== "emmc");
  }

  function computePrimaryEMMCStats(report) {
    const list = report.emmc || [];
    if (!list.length) return null;
    const rank = { unknown: 0, ok: 1, warn: 2, crit: 3 };
    let primary = list[0];
    if (report.daily_io && report.daily_io.device) {
      const matched = list.find((d) => d.name === report.daily_io.device);
      if (matched) primary = matched;
    } else {
      list.forEach((d) => {
        if ((rank[d.level] || 0) > (rank[primary.level] || 0)) primary = d;
      });
    }

    const isSmart = isSmartSysDev(primary);
    const worstTyp = isSmart ? -1 : Math.max(primary.life_time_typ_a || 0, primary.life_time_typ_b || 0);
    const usedPct = primary.used_percent >= 0 ? primary.used_percent : null;
    const remainPct = !isSmart && worstTyp >= 11 ? 0 : (usedPct != null ? Math.max(0, 100 - usedPct) : null);
    const factor = report.endurance_factor || 1000;
    const daily = report.daily_io || {};
    let stableDaily = Number(daily.stable_daily_bytes) || 0;
    const sizeBytes = Number(primary.size_bytes) || 0;
    const totalWritten = Number(primary.total_written_bytes) || 0;
    const powerHours = Number(primary.power_on_hours) || 0;

    let remainBytes = null;
    let smartCalibrated = false;
    let impliedTBW = null;
    if (isSmart && primary.smart_available && usedPct != null && usedPct >= 2 && totalWritten > 0) {
      const impliedTotal = totalWritten / (usedPct / 100);
      impliedTBW = impliedTotal / 1e12;
      remainBytes = Math.max(0, impliedTotal - totalWritten);
      smartCalibrated = true;
    } else if (remainPct != null && sizeBytes > 0) {
      if (!isSmart && daily.calibrated_tier_bytes > 0) {
        const remainTiers = Math.max(0, 10 - worstTyp);
        remainBytes = daily.calibrated_tier_bytes * remainTiers;
      } else {
        remainBytes = sizeBytes * factor * (remainPct / 100);
      }
    }

    if (stableDaily <= 0 && powerHours >= 24 && totalWritten > 0) {
      stableDaily = totalWritten / (powerHours / 24);
    }

    let estText = "样本积累中";
    let basisText = daily.basis_label || "基于长期日均写入量预估剩余可用时长";
    let confText = daily.calibrated_note || daily.confidence_label || "样本统计中";

    if ((!isSmart && worstTyp >= 11) || remainPct === 0) {
      estText = "0 天（超限）";
    } else if (isSmart && !primary.smart_available) {
      estText = "待 SMART 授权";
      confText = "开启 privileged: true 读取寿命";
    } else if (isSmart && primary.est_remain_days != null && primary.est_remain_days > 0) {
      estText = fmtDaysHuman(primary.est_remain_days);
      basisText = "基于 SMART 实测损耗率与日均写入预估";
      confText = impliedTBW ? "SMART 实测校准 · 推算总耐写 ~" + impliedTBW.toFixed(1) + " TBW" : "SMART 实测校准";
    } else if (smartCalibrated && powerHours >= 24) {
      const estHist = (powerHours / 24) * (remainPct / usedPct);
      const estDaily = (daily.tracked_days >= 3 && Number(daily.stable_daily_bytes) > 512) ? (remainBytes / Number(daily.stable_daily_bytes)) : 0;
      const chosen = estDaily > 0 ? (estDaily * 0.6 + estHist * 0.4) : estHist;
      estText = fmtDaysHuman(chosen);
      basisText = estDaily > 0 ? "结合近期日均写入与 SMART 历史损耗率" : "基于 SMART 累计通电与已用损耗率推算";
      confText = "SMART 实测校准 · 推算总耐写 ~" + impliedTBW.toFixed(1) + " TBW";
    } else if (remainBytes != null && stableDaily > 512) {
      estText = fmtDaysHuman(remainBytes / stableDaily);
    } else if (remainBytes != null && daily.tracked_days > 0) {
      estText = "> 100 年";
    }

    return {
      dev: primary,
      isSmart,
      smartCalibrated,
      worstTyp,
      remainPct,
      stableDaily,
      remainBytes,
      estText,
      basisText,
      confText,
      daily,
    };
  }

  // ---------- 1. 脱敏 Markdown 体检报告生成 ----------

  function buildMarkdown(report) {
    const lines = [];
    const levelLabel = LEVEL_TEXT[report.overall_level] || "未知";
    lines.push("# NasVital 硬件健康体检报告（脱敏版）");
    lines.push("");
    lines.push("- **生成时间**：" + fmtDateShort(report.generated_at));
    lines.push("- **监测主机**：" + (report.host_label || "NAS 设备") + (report.demo ? "（演示数据）" : ""));
    lines.push("- **综合评级**：" + levelLabel + (report.overall_reason ? "（" + report.overall_reason + "）" : ""));
    lines.push("- **隐私处理**：" + (report.sanitized_notice || "已自动脱敏"));
    lines.push("");

    const em = computePrimaryEMMCStats(report);
    if (em) {
      const isGenericSys = em.dev.kind === "nvme_sys" || em.dev.kind === "sata_sys";
      lines.push(isGenericSys ? "## 一、系统盘健康总览" : "## 一、eMMC 系统盘健康总览");
      lines.push("");
      (report.emmc || []).forEach((d) => {
        if (isSmartSysDev(d)) {
          const rem = d.used_percent >= 0 ? Math.max(0, 100 - d.used_percent) + "%" : "未知";
          const roleTag = d.role ? " · " + d.role : "";
          const spareTxt = d.available_spare != null ? " · 备用块 " + d.available_spare + "%" : "";
          const wrTxt = d.total_written_bytes > 0 ? " · 累计写入 " + fmtBytesHuman(d.total_written_bytes) : "";
          const ageTxt = d.power_on_hours > 0 ? " · 已服役 " + fmtHoursAge(d.power_on_hours) : "";
          lines.push("- **" + d.name + "**" + (d.model ? "（" + d.model + "）" : "") + roleTag + "：" + (LEVEL_TEXT[d.level] || d.level) + " · 剩余健康 " + rem + spareTxt + wrTxt + ageTxt);
        } else {
          const worst = Math.max(d.life_time_typ_a || 0, d.life_time_typ_b || 0);
          const rem = worst >= 11 ? "0%" : (d.used_percent >= 0 ? Math.max(0, 100 - d.used_percent) + "%" : "未知");
          lines.push("- **" + d.name + "**" + (d.model ? "（" + d.model + "）" : "") + "：" + (LEVEL_TEXT[d.level] || d.level) + " · 剩余健康 " + rem + " · 高速缓存(A) 第 " + d.life_time_typ_a + " 档 / 主存(B) 第 " + d.life_time_typ_b + " 档 · 预寿命状态 " + d.pre_eol_info);
        }
      });
      lines.push("- **长期稳定预估剩余时长**：" + em.estText + "（" + em.confText + "）");
      lines.push("- **稳定日均写入**：" + fmtBytesHuman(em.stableDaily) + "/天 · 近 7 天日均 " + fmtBytesHuman(em.daily.avg_daily_bytes_7d) + "/天 · 近 30 天日均 " + fmtBytesHuman(em.daily.avg_daily_bytes_30d) + "/天");
      if (em.daily.calibrated_note) {
        lines.push("- **实测校准**：" + em.daily.calibrated_note);
      }
      lines.push("");
    }

    const sys = report.system || {};
    const cpu = sys.cpu || {};
    const mem = sys.memory || {};
    lines.push("## 二、主机实时负载快照");
    lines.push("");
    lines.push("- **运行时长**：" + fmtUptimeShort(sys.uptime_seconds));
    if (cpu.available) {
      lines.push("- **CPU 占用**：" + (cpu.usage_percent || 0).toFixed(1) + "%（用户态 " + (cpu.user_percent || 0).toFixed(1) + "% · 系统 " + (cpu.system_percent || 0).toFixed(1) + "% · 磁盘等待 " + (cpu.iowait_percent || 0).toFixed(1) + "%）");
      lines.push("- **系统排队负荷**：" + (cpu.load_1 || 0).toFixed(2) + " / " + (cpu.load_5 || 0).toFixed(2) + " / " + (cpu.load_15 || 0).toFixed(2) + (cpu.cores ? "（" + cpu.cores + " 核）" : ""));
    }
    if (mem.available) {
      lines.push("- **内存占用**：" + (mem.usage_percent || 0).toFixed(1) + "%（" + (mem.used_mb / 1024).toFixed(2) + " / " + (mem.total_mb / 1024).toFixed(2) + " GB）");
    }
    lines.push("- **实时网络吞吐**：下行 " + fmtBpsHuman(sys.rx_bytes_per_sec) + " · 上行 " + fmtBpsHuman(sys.tx_bytes_per_sec));
    if (sys.max_temp_c > 0) {
      const fanTxt = sys.fans && sys.fans.length ? " · 风扇 " + sys.fans[0].rpm + " RPM" : "";
      lines.push("- **传感器温度**：最高 " + sys.max_temp_c.toFixed(1) + " °C" + fanTxt);
    }
    lines.push("");

    if (report.top_writers && report.top_writers.length) {
      lines.push("## 三、实时写入活跃进程 Top " + report.top_writers.length);
      lines.push("");
      report.top_writers.forEach((w, idx) => {
        lines.push((idx + 1) + ". **" + w.name + "**" + (w.container ? "（" + w.container + "）" : "") + " — 实时 " + fmtBpsHuman(w.write_bytes_per_sec) + " · 累计 " + fmtBytesHuman(w.total_write_bytes));
        if (w.active_files && w.active_files.length) {
          lines.push("   - 活跃写入文件：`" + w.active_files[0] + "`");
        }
      });
      lines.push("");
    }

    if (report.disks && report.disks.length) {
      lines.push("## 四、物理硬盘健康档案");
      lines.push("");
      report.disks.forEach((d) => {
        const cap = d.capacity_bytes > 0 ? fmtBytesHuman(d.capacity_bytes) : "容量未知";
        const age = d.power_on_hours > 0
          ? "已服役 " + fmtHoursAge(d.power_on_hours) + (d.power_on_hours >= 24 ? "（" + d.power_on_hours.toLocaleString("en-US") + " 小时）" : "")
          : "通电未知";
        const temp = d.temp_c > 0 ? d.temp_c.toFixed(0) + " °C" : "—";
        const status = d.available ? (LEVEL_TEXT[d.health_level] || d.health_level) : "未授权/休眠";
        let detail = "";
        if (d.available && d.used_percent != null) {
          detail = " · 剩余寿命 " + Math.max(0, 100 - d.used_percent) + "%" + (d.est_remain_days != null ? "（预估 " + fmtDaysHuman(d.est_remain_days) + "）" : "");
        } else if (d.available) {
          const d7 = (d.reallocated_delta_7d || 0) + (d.pending_delta_7d || 0) + (d.uncorrectable_delta_7d || 0);
          detail = " · 坏扇区 05/C5/C6=" + d.reallocated_sector_ct + "/" + d.pending_sector_ct + "/" + d.uncorrectable_sector_ct + (d7 > 0 ? "（近 7 天新增 +" + d7 + "）" : "（近 7 天零新增）");
        }
        lines.push("- **" + d.device + "**（" + (d.model || d.kind) + " · " + cap + "）：" + status + " · " + temp + " · " + age + detail);
        if (d.lifespan_summary) {
          lines.push("  - 评估：" + d.lifespan_summary);
        }
      });
      lines.push("");
    }

    lines.push("---");
    lines.push("> " + (report.disclaimer || "本报告仅供日常运维参考，不构成专业检测结论或厂商售后凭证。"));
    lines.push("> Generated by NasVital " + (report.version || "v0.3.0") + " · https://github.com/songdone/NasVital");
    return lines.join("\n");
  }

  // ---------- 2. 高级手机长图海报 Canvas 渲染引擎 ----------

  const POSTER_THEMES = {
    obsidian: {
      bg: "#090B10",
      bgGlow: "rgba(224, 188, 117, 0.16)",
      bgGlow2: "rgba(64, 168, 152, 0.09)",
      cardBg: "rgba(18, 22, 33, 0.88)",
      cardBgAlt: "rgba(23, 28, 42, 0.90)",
      cardBorder: "rgba(255, 255, 255, 0.09)",
      heroBorder: "rgba(224, 188, 117, 0.36)",
      divider: "rgba(255, 255, 255, 0.09)",
      watermarkMode: "screen",
      watermarkAlphaMain: 0.085,
      watermarkAlphaEcho: 0.05,
      badgeBaseFill: "rgba(14, 18, 28, 0.94)",
      pillBaseFill: "rgba(15, 19, 30, 0.92)",
      accent: "#E0BC75",
      accentSoft: "rgba(224, 188, 117, 0.16)",
      text: "#F3F5FA",
      muted: "#A6B1C4",
      faint: "#717D94",
      ok: "#3EE0A5",
      okSoft: "rgba(52, 211, 153, 0.16)",
      warn: "#FCD056",
      warnSoft: "rgba(251, 191, 36, 0.18)",
      crit: "#FF8585",
      critSoft: "rgba(248, 113, 113, 0.18)",
      unknown: "#8B95A7",
      unknownSoft: "rgba(139, 149, 167, 0.14)",
      barTrack: "#1F2636",
      chartBar: "#58A6FF",
      chartBarAccent: "#E0BC75",
      shadow: "rgba(0, 0, 0, 0.42)",
    },
    ceramic: {
      bg: "#F5F2EB",
      bgGlow: "rgba(154, 111, 40, 0.11)",
      bgGlow2: "rgba(15, 118, 110, 0.07)",
      cardBg: "rgba(255, 255, 255, 0.90)",
      cardBgAlt: "rgba(250, 248, 243, 0.92)",
      cardBorder: "#E5DFD3",
      heroBorder: "rgba(154, 111, 40, 0.38)",
      divider: "#E8E2D6",
      watermarkMode: "multiply",
      watermarkAlphaMain: 0.055,
      watermarkAlphaEcho: 0.036,
      badgeBaseFill: "rgba(255, 255, 255, 0.96)",
      pillBaseFill: "rgba(255, 255, 255, 0.94)",
      accent: "#9A6F28",
      accentSoft: "rgba(154, 111, 40, 0.11)",
      text: "#161922",
      muted: "#535C6E",
      faint: "#8790A1",
      ok: "#059669",
      okSoft: "rgba(5, 150, 105, 0.11)",
      warn: "#D97706",
      warnSoft: "rgba(217, 119, 6, 0.12)",
      crit: "#DC2626",
      critSoft: "rgba(220, 38, 38, 0.11)",
      unknown: "#64748B",
      unknownSoft: "rgba(100, 116, 139, 0.12)",
      barTrack: "#ECE7DC",
      chartBar: "#0F766E",
      chartBarAccent: "#9A6F28",
      shadow: "rgba(22, 25, 34, 0.07)",
    },
  };

  function statusColors(T, lvl) {
    if (lvl === "ok") return { fg: T.ok, bg: T.okSoft };
    if (lvl === "warn") return { fg: T.warn, bg: T.warnSoft };
    if (lvl === "crit") return { fg: T.crit, bg: T.critSoft };
    return { fg: T.unknown, bg: T.unknownSoft };
  }

  function roundRectPath(ctx, x, y, w, h, r) {
    const rad = Math.min(r, w / 2, h / 2);
    ctx.beginPath();
    ctx.moveTo(x + rad, y);
    ctx.lineTo(x + w - rad, y);
    ctx.quadraticCurveTo(x + w, y, x + w, y + rad);
    ctx.lineTo(x + w, y + h - rad);
    ctx.quadraticCurveTo(x + w, y + h, x + w - rad, y + h);
    ctx.lineTo(x + rad, y + h);
    ctx.quadraticCurveTo(x, y + h, x, y + h - rad);
    ctx.lineTo(x, y + rad);
    ctx.quadraticCurveTo(x, y, x + rad, y);
    ctx.closePath();
  }

  function drawCard(ctx, T, x, y, w, h, r, borderCol, fillCol) {
    ctx.save();
    ctx.shadowColor = T.shadow;
    ctx.shadowBlur = 24;
    ctx.shadowOffsetY = 8;
    roundRectPath(ctx, x, y, w, h, r);
    ctx.fillStyle = fillCol || T.cardBg;
    ctx.fill();
    ctx.restore();

    roundRectPath(ctx, x, y, w, h, r);
    ctx.strokeStyle = borderCol || T.cardBorder;
    ctx.lineWidth = 1.5;
    ctx.stroke();
  }

  function drawPill(ctx, x, y, text, fg, bg, fontSize, baseFill) {
    ctx.save();
    ctx.font = "600 " + fontSize + "px " + FONT_SANS;
    const tw = ctx.measureText(text).width;
    const pw = tw + 24;
    const ph = fontSize + 14;
    if (baseFill) {
      roundRectPath(ctx, x, y, pw, ph, ph / 2);
      ctx.fillStyle = baseFill;
      ctx.fill();
    }
    roundRectPath(ctx, x, y, pw, ph, ph / 2);
    ctx.fillStyle = bg;
    ctx.fill();
    ctx.strokeStyle = fg;
    ctx.globalAlpha = 0.55;
    ctx.lineWidth = 1.2;
    ctx.stroke();
    ctx.globalAlpha = 1;
    ctx.fillStyle = fg;
    ctx.textBaseline = "middle";
    ctx.fillText(text, x + 12, y + ph / 2 + 0.5);
    ctx.restore();
    return pw;
  }

  function fitText(ctx, text, maxW) {
    const s = String(text || "");
    if (ctx.measureText(s).width <= maxW) return s;
    let lo = 0;
    let hi = s.length;
    while (lo < hi) {
      const mid = Math.ceil((lo + hi) / 2);
      if (ctx.measureText(s.slice(0, mid) + "…").width <= maxW) lo = mid;
      else hi = mid - 1;
    }
    return s.slice(0, Math.max(1, lo)) + "…";
  }

  function loadImageAsset(src) {
    return new Promise((resolve) => {
      const img = new Image();
      img.onload = () => resolve(img);
      img.onerror = () => resolve(null);
      img.src = src;
    });
  }

  // 把高清图形 Logo 放大并叠加径向羽化遮罩，像金属暗纹一样自然融入背景，不留硬边
  function createSoftWatermarkCanvas(img, size) {
    const off = document.createElement("canvas");
    off.width = size;
    off.height = size;
    const octx = off.getContext("2d");
    octx.drawImage(img, 0, 0, size, size);
    octx.globalCompositeOperation = "destination-in";
    const rad = octx.createRadialGradient(size / 2, size / 2, size * 0.12, size / 2, size / 2, size * 0.5);
    rad.addColorStop(0, "rgba(0, 0, 0, 1)");
    rad.addColorStop(0.58, "rgba(0, 0, 0, 0.85)");
    rad.addColorStop(0.86, "rgba(0, 0, 0, 0.25)");
    rad.addColorStop(1, "rgba(0, 0, 0, 0)");
    octx.fillStyle = rad;
    octx.fillRect(0, 0, size, size);
    return off;
  }

  function drawWatermarkLogo(ctx, softLogo, cx, cy, size, rotDeg, alpha, compositeOp) {
    if (!softLogo) return;
    ctx.save();
    ctx.translate(cx, cy);
    ctx.rotate((rotDeg * Math.PI) / 180);
    ctx.globalAlpha = alpha;
    if (compositeOp) ctx.globalCompositeOperation = compositeOp;
    ctx.drawImage(softLogo, -size / 2, -size / 2, size, size);
    ctx.restore();
  }

  async function renderPoster(canvas, report, themeName) {
    const T = POSTER_THEMES[themeName] || POSTER_THEMES.obsidian;
    const W = 1080;
    const SCALE = 1.5; // 1620px 视网膜级清晰输出，兼顾微信/论坛清晰度与合理体积
    const PAD = 56;
    const CW = W - PAD * 2; // 968px

    const em = computePrimaryEMMCStats(report);
    const writers = (report.top_writers || []).slice(0, 5);
    const disks = (report.disks || []).slice(0, 8);

    // 精确预计算各区块高度，避免底部空白或裁切
    const mastheadH = 236;
    const gap = 28;
    const emmcH = em ? 516 : 0;
    const sysH = 264;
    const writersH = writers.length ? (104 + writers.length * 64 + (writers[0] && writers[0].active_files && writers[0].active_files.length ? 34 : 0)) : 0;
    const disksH = disks.length ? (96 + disks.length * 136 + (disks.length - 1) * 14) : 0;
    const footerH = 192;

    let totalH = PAD + mastheadH;
    if (emmcH) totalH += gap + emmcH;
    totalH += gap + sysH;
    if (writersH) totalH += gap + writersH;
    if (disksH) totalH += gap + disksH;
    totalH += gap + footerH + 24;

    canvas.width = Math.round(W * SCALE);
    canvas.height = Math.round(totalH * SCALE);
    const ctx = canvas.getContext("2d");
    ctx.setTransform(SCALE, 0, 0, SCALE, 0, 0);

    // 1. 奢华质感底色 + 氛围光晕 + 放大图形 Logo 水印融入背景（无横竖细线网格）
    ctx.fillStyle = T.bg;
    ctx.fillRect(0, 0, W, totalH);

    const g1 = ctx.createRadialGradient(W * 0.78, 160, 20, W * 0.72, 180, 680);
    g1.addColorStop(0, T.bgGlow);
    g1.addColorStop(1, "transparent");
    ctx.fillStyle = g1;
    ctx.fillRect(0, 0, W, 860);

    const g2 = ctx.createRadialGradient(W * 0.16, totalH - 420, 10, W * 0.2, totalH - 420, 560);
    g2.addColorStop(0, T.bgGlow2);
    g2.addColorStop(1, "transparent");
    ctx.fillStyle = g2;
    ctx.fillRect(0, 0, W, totalH);

    const [logoFull, logoSmall] = await Promise.all([
      loadImageAsset("assets/img/logo.png"),
      loadImageAsset("assets/img/logo-sm.png"),
    ]);
    const logoImg = logoSmall || logoFull;
    const softWatermark = (logoFull || logoSmall) ? createSoftWatermarkCanvas(logoFull || logoSmall, 640) : null;

    // 顶部右上角与底部左下角放大图形 Logo 暗纹，低透明轻柔融入海报背景
    drawWatermarkLogo(ctx, softWatermark, W - 70, 236, 620, -10, T.watermarkAlphaMain, T.watermarkMode);
    drawWatermarkLogo(ctx, softWatermark, 118, totalH - 410, 520, 12, T.watermarkAlphaEcho, T.watermarkMode);

    // 外框精装细线
    roundRectPath(ctx, 22, 22, W - 44, totalH - 44, 30);
    ctx.strokeStyle = T.heroBorder;
    ctx.globalAlpha = 0.45;
    ctx.lineWidth = 1;
    ctx.stroke();
    ctx.globalAlpha = 1;

    // 2. 报头 Masthead
    let y = PAD;
    // 顶部眉标与隐私保护印章
    if (logoImg) {
      ctx.save();
      roundRectPath(ctx, PAD, y, 44, 44, 11);
      ctx.clip();
      ctx.drawImage(logoImg, PAD, y, 44, 44);
      ctx.restore();
    } else {
      roundRectPath(ctx, PAD, y, 44, 44, 11);
      ctx.fillStyle = T.accentSoft;
      ctx.fill();
      ctx.fillStyle = T.accent;
      ctx.font = "700 22px " + FONT_SANS;
      ctx.textBaseline = "middle";
      ctx.fillText("N", PAD + 14, y + 23);
    }

    ctx.fillStyle = T.accent;
    ctx.font = "700 18px " + FONT_MONO;
    ctx.textBaseline = "top";
    ctx.fillText("NASVITAL · HARDWARE HEALTH DOSSIER", PAD + 58, y + 4);

    ctx.fillStyle = T.faint;
    ctx.font = "500 16px " + FONT_SANS;
    ctx.fillText(fmtDateShort(report.generated_at) + "  ·  " + (report.host_label || "NAS 设备"), PAD + 58, y + 27);

    // 右上角脱敏章（加近不透明底座，确保在暗纹上方锐利清晰）
    const privText = "已脱敏 · 隐私安全";
    ctx.font = "600 16px " + FONT_SANS;
    const privW = ctx.measureText(privText).width + 26;
    drawPill(ctx, W - PAD - privW, y + 6, privText, T.accent, T.accentSoft, 16, T.pillBaseFill);

    // 主标题 + 综合评级大印章
    const titleY = y + 84;
    ctx.fillStyle = T.text;
    ctx.font = "800 50px " + FONT_SANS;
    ctx.textBaseline = "top";
    ctx.fillText("NAS 硬件健康体检报告", PAD, titleY);

    ctx.fillStyle = T.muted;
    ctx.font = "500 21px " + FONT_SANS;
    const emSysName = em && (em.dev.kind === "nvme_sys" || em.dev.kind === "sata_sys") ? "系统盘 · " : (em ? "eMMC 系统盘 · " : "");
    const subSummary =
      emSysName +
      "主机实时负载 · " +
      (disks.length ? disks.length + " 块物理硬盘体检" : "存储系统巡检");
    ctx.fillText(subSummary, PAD, titleY + 66);

    // 右侧综合评级卡片章（先铺近不透明磨砂底再叠状态色，彻底隔绝底层 Logo 干扰）
    const ov = statusColors(T, report.overall_level);
    const ovLabel = LEVEL_TEXT[report.overall_level] || "巡检完成";
    const ovReason = report.overall_reason || "综合体检结论";
    const badgeW = 224;
    const badgeH = 104;
    const badgeX = W - PAD - badgeW;
    const badgeY = titleY - 4;
    ctx.save();
    ctx.shadowColor = T.shadow;
    ctx.shadowBlur = 18;
    ctx.shadowOffsetY = 6;
    roundRectPath(ctx, badgeX, badgeY, badgeW, badgeH, 18);
    ctx.fillStyle = T.badgeBaseFill;
    ctx.fill();
    ctx.restore();

    roundRectPath(ctx, badgeX, badgeY, badgeW, badgeH, 18);
    ctx.fillStyle = ov.bg;
    ctx.fill();
    ctx.strokeStyle = ov.fg;
    ctx.lineWidth = 1.8;
    ctx.stroke();

    ctx.fillStyle = T.muted;
    ctx.font = "600 14px " + FONT_SANS;
    ctx.textAlign = "center";
    ctx.fillText("综合体检结论", badgeX + badgeW / 2, badgeY + 14);

    ctx.fillStyle = ov.fg;
    ctx.font = "800 30px " + FONT_SANS;
    ctx.fillText(ovLabel, badgeX + badgeW / 2, badgeY + 37);

    ctx.fillStyle = T.text;
    ctx.globalAlpha = 0.85;
    ctx.font = "500 13px " + FONT_SANS;
    ctx.fillText(fitText(ctx, ovReason, badgeW - 22), badgeX + badgeW / 2, badgeY + 76);
    ctx.globalAlpha = 1;
    ctx.textAlign = "left";

    // 报头底部分隔金线
    const lineGrad = ctx.createLinearGradient(PAD, 0, W - PAD, 0);
    lineGrad.addColorStop(0, T.accent);
    lineGrad.addColorStop(0.55, T.divider);
    lineGrad.addColorStop(1, "transparent");
    ctx.fillStyle = lineGrad;
    ctx.fillRect(PAD, y + mastheadH - 6, CW, 2);

    y += mastheadH;

    // 3. Hero Card: eMMC 系统盘健康 + 内嵌 30 天每日写入柱状图
    if (em) {
      y += gap;
      drawCard(ctx, T, PAD, y, CW, emmcH, 24, T.heroBorder, T.cardBg);

      // 卡片眉标
      ctx.fillStyle = T.accent;
      ctx.font = "700 17px " + FONT_SANS;
      ctx.textBaseline = "top";
      const sec01Title = em.dev.kind === "emmc_nvme_bridge"
        ? "01  eMMC 系统盘健康（BayHub 桥接）"
        : (em.dev.kind === "nvme_sys" || em.dev.kind === "sata_sys"
          ? "01  系统盘健康与长期寿命预估"
          : "01  eMMC 系统盘健康与长期寿命预估");
      ctx.fillText(sec01Title, PAD + 32, y + 26);

      ctx.fillStyle = T.faint;
      ctx.font = "600 15px " + FONT_MONO;
      ctx.textAlign = "right";
      const rightMeta = em.dev.name + (em.dev.role ? " (" + em.dev.role + ")" : "") + (em.dev.model ? " · " + em.dev.model : "");
      ctx.fillText(fitText(ctx, rightMeta, 480), PAD + CW - 32, y + 27);
      ctx.textAlign = "left";

      // 左侧精密圆环仪表
      const cx = PAD + 132;
      const cy = y + 162;
      const rad = 76;
      const emCol = statusColors(T, em.dev.level);
      const pct = em.remainPct != null ? Math.max(0, Math.min(100, em.remainPct)) : 0;

      // 外圈细刻度装饰环
      ctx.save();
      ctx.beginPath();
      ctx.arc(cx, cy, rad + 13, 0, Math.PI * 2);
      ctx.strokeStyle = T.divider;
      ctx.setLineDash([2, 8]);
      ctx.lineWidth = 2;
      ctx.stroke();
      ctx.restore();

      // 底轨道
      ctx.beginPath();
      ctx.arc(cx, cy, rad, 0, Math.PI * 2);
      ctx.strokeStyle = T.barTrack;
      ctx.lineWidth = 14;
      ctx.stroke();

      // 进度弧
      if (pct > 0) {
        ctx.beginPath();
        ctx.arc(cx, cy, rad, -Math.PI / 2, -Math.PI / 2 + (Math.PI * 2 * pct) / 100);
        ctx.strokeStyle = emCol.fg;
        ctx.lineWidth = 14;
        ctx.lineCap = "round";
        ctx.stroke();
      }

      ctx.textAlign = "center";
      ctx.fillStyle = T.text;
      ctx.font = "800 40px " + FONT_SANS;
      ctx.textBaseline = "middle";
      ctx.fillText(em.remainPct != null ? pct + "%" : "--", cx, cy - 8);
      ctx.fillStyle = T.muted;
      ctx.font = "600 15px " + FONT_SANS;
      ctx.fillText("剩余健康度", cx, cy + 26);
      ctx.textAlign = "left";
      ctx.textBaseline = "top";

      // 右侧核心预估
      const rx = PAD + 252;
      ctx.fillStyle = T.muted;
      ctx.font = "600 17px " + FONT_SANS;
      ctx.fillText(em.basisText, rx, y + 76);

      ctx.fillStyle = emCol.fg;
      ctx.font = "800 52px " + FONT_SANS;
      ctx.fillText(em.estText, rx, y + 106);

      ctx.font = "600 16px " + FONT_SANS;
      drawPill(ctx, rx, y + 174, fitText(ctx, em.confText, 630), T.accent, T.accentSoft, 16);

      // 3 个关键 KPI 格
      const midKv = em.isSmart
        ? {
            k: em.dev.available_spare != null ? "已用寿命 / 备用块" : "已用寿命 / 累计写入",
            v: em.dev.available_spare != null
              ? (em.dev.used_percent >= 0 ? em.dev.used_percent + "%" : "—") + " / " + em.dev.available_spare + "%"
              : (em.dev.used_percent >= 0 ? em.dev.used_percent + "%" : "—") + " / " + fmtBytesHuman(em.dev.total_written_bytes),
          }
        : { k: "高速缓存(A) / 主存(B)", v: "第 " + em.dev.life_time_typ_a + " 档 / 第 " + em.dev.life_time_typ_b + " 档" };
      const kvs = [
        { k: "长期稳定日均写入", v: fmtBytesHuman(em.stableDaily) + "/天" },
        midKv,
        { k: em.smartCalibrated ? "推算剩余可写额度" : "理论剩余可写额度", v: em.remainBytes != null ? fmtBytesHuman(em.remainBytes) : "—" },
      ];
      const kvY = y + 226;
      const kvW = (CW - 64 - 24) / 3;
      kvs.forEach((item, i) => {
        const kx = PAD + 32 + i * (kvW + 12);
        roundRectPath(ctx, kx, kvY, kvW, 74, 14);
        ctx.fillStyle = T.cardBgAlt;
        ctx.fill();
        ctx.strokeStyle = T.cardBorder;
        ctx.lineWidth = 1;
        ctx.stroke();

        ctx.fillStyle = T.faint;
        ctx.font = "500 15px " + FONT_SANS;
        ctx.fillText(item.k, kx + 16, kvY + 14);
        ctx.fillStyle = T.text;
        ctx.font = "700 22px " + FONT_SANS;
        ctx.fillText(fitText(ctx, item.v, kvW - 32), kx + 16, kvY + 40);
      });

      // 内嵌近 30 天每日写入柱状图
      const chartX = PAD + 32;
      const chartY = y + 324;
      const chartW = CW - 64;
      const chartH = 160;
      roundRectPath(ctx, chartX, chartY, chartW, chartH, 16);
      ctx.fillStyle = T.cardBgAlt;
      ctx.fill();
      ctx.strokeStyle = T.cardBorder;
      ctx.lineWidth = 1;
      ctx.stroke();

      ctx.fillStyle = T.muted;
      ctx.font = "600 15px " + FONT_SANS;
      ctx.fillText("近 30 天每日写入走势（GB/天）", chartX + 18, chartY + 14);

      const daysArr = (em.daily && em.daily.days) || [];
      if (daysArr.length) {
        const vals = daysArr.map((d) => (Number(d.written_bytes) || 0) / 1e9);
        const avgGB = (Number(em.daily.avg_daily_bytes_30d || em.stableDaily) || 0) / 1e9;
        const multiDay = (em.daily.tracked_days || 0) >= 2;
        const maxBarGB = Math.max(0, ...vals);
        const maxGB = multiDay ? Math.max(0.2, maxBarGB, avgGB * 1.4) : Math.max(0.05, maxBarGB * 1.25);

        ctx.textAlign = "right";
        ctx.fillStyle = T.faint;
        ctx.font = "600 14px " + FONT_MONO;
        ctx.fillText((multiDay ? "均值 " : "折算日均 ") + avgGB.toFixed(2) + " GB/天 · 峰值 " + maxBarGB.toFixed(2) + " GB", chartX + chartW - 18, chartY + 15);
        ctx.textAlign = "left";

        const px = chartX + 20;
        const py = chartY + 48;
        const pw = chartW - 40;
        const ph = 82;

        // 均值虚线
        if (multiDay && avgGB > 0) {
          const avgY = py + ph * (1 - Math.min(1, avgGB / maxGB));
          ctx.save();
          ctx.beginPath();
          ctx.setLineDash([5, 5]);
          ctx.moveTo(px, avgY);
          ctx.lineTo(px + pw, avgY);
          ctx.strokeStyle = T.accent;
          ctx.globalAlpha = 0.55;
          ctx.lineWidth = 1.4;
          ctx.stroke();
          ctx.restore();
        }

        const slot = pw / daysArr.length;
        const bw = Math.max(8, slot - 7);
        vals.forEach((v, idx) => {
          const bx = px + idx * slot + (slot - bw) / 2;
          const bh = v > 0 ? Math.max(5, (v / maxGB) * ph) : 3;
          const by = py + ph - bh;
          const isSpike = avgGB > 0 && v >= avgGB * 2.3;
          ctx.fillStyle = v <= 0 ? T.barTrack : (isSpike ? T.warn : T.chartBarAccent);
          roundRectPath(ctx, bx, by, bw, bh, 4);
          ctx.fill();
        });

        // 底部首尾日期刻度
        ctx.fillStyle = T.faint;
        ctx.font = "500 13px " + FONT_MONO;
        const dFirst = daysArr[0].date ? daysArr[0].date.slice(5) : "";
        const dMid = daysArr[Math.floor(daysArr.length / 2)].date ? daysArr[Math.floor(daysArr.length / 2)].date.slice(5) : "";
        const dLast = daysArr[daysArr.length - 1].date ? daysArr[daysArr.length - 1].date.slice(5) : "";
        ctx.fillText(dFirst, px, chartY + chartH - 22);
        ctx.textAlign = "center";
        ctx.fillText(dMid, px + pw / 2, chartY + chartH - 22);
        ctx.textAlign = "right";
        ctx.fillText(dLast + "（今日）", px + pw, chartY + chartH - 22);
        ctx.textAlign = "left";
      } else {
        ctx.fillStyle = T.faint;
        ctx.font = "500 16px " + FONT_SANS;
        ctx.fillText("日写入样本积累中，持续运行后自动绘制 30 天柱状图", chartX + 18, chartY + 76);
      }

      y += emmcH;
    }

    // 4. Card: 主机实时负载快照（2x2 精致触感磁贴）
    y += gap;
    drawCard(ctx, T, PAD, y, CW, sysH, 24, T.cardBorder, T.cardBg);

    const secNumSys = em ? "02" : "01";
    ctx.fillStyle = T.accent;
    ctx.font = "700 17px " + FONT_SANS;
    ctx.textBaseline = "top";
    ctx.fillText(secNumSys + "  主机实时负载与散热快照", PAD + 32, y + 26);

    const sys = report.system || {};
    const cpu = sys.cpu || {};
    const mem = sys.memory || {};
    ctx.fillStyle = T.faint;
    ctx.font = "600 15px " + FONT_SANS;
    ctx.textAlign = "right";
    ctx.fillText("已连续运行 " + fmtUptimeShort(sys.uptime_seconds), PAD + CW - 32, y + 27);
    ctx.textAlign = "left";

    const cores = cpu.cores || 4;
    const loadPct = Math.round(((cpu.load_1 || 0) / cores) * 100);
    const loadWord = loadPct >= 120 ? "繁忙" : loadPct >= 75 ? "偏忙" : "轻松";
    const fanText = sys.fans && sys.fans.length ? "风扇 " + sys.fans[0].rpm + " RPM" : "静音散热";

    const bento = [
      {
        label: "CPU 总占用",
        val: cpu.available ? (cpu.usage_percent || 0).toFixed(1) + "%" : "—",
        sub: cpu.available ? "磁盘等待 " + (cpu.iowait_percent || 0).toFixed(1) + "% · 排队负荷 " + loadWord + " (" + (cpu.load_1 || 0).toFixed(2) + ")" : "未采集",
      },
      {
        label: "内存与缓存占用",
        val: mem.available ? (mem.usage_percent || 0).toFixed(1) + "%" : "—",
        sub: mem.available ? "已用 " + (mem.used_mb / 1024).toFixed(2) + " / " + (mem.total_mb / 1024).toFixed(2) + " GB · 缓存 " + ((mem.cached_mb || 0) / 1024).toFixed(2) + " GB" : "未采集",
      },
      {
        label: "物理网卡实时吞吐",
        val: "↓ " + fmtBpsHuman(sys.rx_bytes_per_sec) + "   ↑ " + fmtBpsHuman(sys.tx_bytes_per_sec),
        sub: "实时下行与上行速率快照",
        smallVal: true,
      },
      {
        label: "核心温度与风扇",
        val: sys.max_temp_c > 0 ? sys.max_temp_c.toFixed(1) + " °C" : "—",
        sub: fanText + (sys.zones && sys.zones.length ? " · 监测 " + sys.zones.length + " 路温感" : ""),
      },
    ];

    const bw2 = (CW - 64 - 16) / 2;
    const bh2 = 84;
    bento.forEach((b, idx) => {
      const col = idx % 2;
      const row = Math.floor(idx / 2);
      const bx = PAD + 32 + col * (bw2 + 16);
      const by = y + 68 + row * (bh2 + 14);
      roundRectPath(ctx, bx, by, bw2, bh2, 14);
      ctx.fillStyle = T.cardBgAlt;
      ctx.fill();
      ctx.strokeStyle = T.cardBorder;
      ctx.lineWidth = 1;
      ctx.stroke();

      ctx.fillStyle = T.faint;
      ctx.font = "600 15px " + FONT_SANS;
      ctx.fillText(b.label, bx + 18, by + 13);

      ctx.fillStyle = T.text;
      ctx.font = (b.smallVal ? "700 21px " : "800 28px ") + FONT_SANS;
      ctx.fillText(fitText(ctx, b.val, bw2 - 36), bx + 18, by + (b.smallVal ? 36 : 32));

      ctx.fillStyle = T.muted;
      ctx.font = "500 13px " + FONT_SANS;
      ctx.fillText(fitText(ctx, b.sub, bw2 - 36), bx + 18, by + 63);
    });
    y += sysH;

    // 5. Card: 写入排行 Top 5 进程/容器
    if (writers.length) {
      y += gap;
      drawCard(ctx, T, PAD, y, CW, writersH, 24, T.cardBorder, T.cardBg);

      const secNumW = em ? "03" : "02";
      ctx.fillStyle = T.accent;
      ctx.font = "700 17px " + FONT_SANS;
      ctx.fillText(secNumW + "  活跃写入排行（进程 / 容器 Top " + writers.length + "）", PAD + 32, y + 26);

      const maxBps = Math.max(1, ...writers.map((w) => Number(w.write_bytes_per_sec) || 0));
      let wy = y + 72;
      writers.forEach((w, idx) => {
        const rankStr = idx < 9 ? "0" + (idx + 1) : String(idx + 1);
        roundRectPath(ctx, PAD + 32, wy + 2, 34, 30, 8);
        ctx.fillStyle = idx === 0 ? T.accentSoft : T.cardBgAlt;
        ctx.fill();
        ctx.fillStyle = idx === 0 ? T.accent : T.muted;
        ctx.font = "700 15px " + FONT_MONO;
        ctx.textAlign = "center";
        ctx.fillText(rankStr, PAD + 49, wy + 10);
        ctx.textAlign = "left";

        ctx.fillStyle = T.text;
        ctx.font = "700 19px " + FONT_SANS;
        const titleStr = (w.container && w.container !== w.name) ? w.name + "  ·  " + w.container : w.name;
        ctx.fillText(fitText(ctx, titleStr, 540), PAD + 78, wy + 5);

        ctx.textAlign = "right";
        ctx.fillStyle = idx === 0 ? T.accent : T.ok;
        ctx.font = "700 18px " + FONT_MONO;
        ctx.fillText(fmtBpsHuman(w.write_bytes_per_sec), PAD + CW - 32, wy + 4);
        ctx.fillStyle = T.faint;
        ctx.font = "500 14px " + FONT_SANS;
        ctx.fillText("累计 " + fmtBytesHuman(w.total_write_bytes), PAD + CW - 32, wy + 27);
        ctx.textAlign = "left";

        // 细进度条
        const trackX = PAD + 78;
        const trackY = wy + 38;
        const trackW = CW - 270;
        roundRectPath(ctx, trackX, trackY, trackW, 8, 4);
        ctx.fillStyle = T.barTrack;
        ctx.fill();
        const fillW = Math.max(10, ((Number(w.write_bytes_per_sec) || 0) / maxBps) * trackW);
        roundRectPath(ctx, trackX, trackY, fillW, 8, 4);
        ctx.fillStyle = idx === 0 ? T.accent : T.chartBar;
        ctx.fill();

        wy += 64;
        if (idx === 0 && w.active_files && w.active_files.length) {
          ctx.fillStyle = T.faint;
          ctx.font = "500 14px " + FONT_MONO;
          ctx.fillText(fitText(ctx, "↳ 活跃文件：" + w.active_files[0], CW - 116), PAD + 78, wy - 12);
          wy += 34;
        }
      });
      y += writersH;
    }

    // 6. Card: 物理硬盘健康档案
    if (disks.length) {
      y += gap;
      drawCard(ctx, T, PAD, y, CW, disksH, 24, T.cardBorder, T.cardBg);

      const secNumD = em ? (writers.length ? "04" : "03") : (writers.length ? "03" : "02");
      ctx.fillStyle = T.accent;
      ctx.font = "700 17px " + FONT_SANS;
      ctx.fillText(secNumD + "  物理硬盘健康档案（共 " + disks.length + " 块）", PAD + 32, y + 26);

      let dy = y + 68;
      disks.forEach((d) => {
        roundRectPath(ctx, PAD + 32, dy, CW - 64, 136, 16);
        ctx.fillStyle = T.cardBgAlt;
        ctx.fill();
        ctx.strokeStyle = T.cardBorder;
        ctx.lineWidth = 1;
        ctx.stroke();

        const dc = statusColors(T, d.available ? d.health_level : "unknown");
        const statusWord = d.available ? (LEVEL_TEXT[d.health_level] || "正常") : "休眠 / 基础";
        const capStr = d.capacity_bytes > 0 ? fmtBytesHuman(d.capacity_bytes) : "";

        // 左侧竖色条
        roundRectPath(ctx, PAD + 32, dy + 16, 5, 104, 3);
        ctx.fillStyle = dc.fg;
        ctx.fill();

        ctx.fillStyle = T.text;
        ctx.font = "700 22px " + FONT_MONO;
        ctx.fillText(d.device, PAD + 54, dy + 18);

        const devW = ctx.measureText(d.device).width;
        drawPill(ctx, PAD + 66 + devW, dy + 15, (d.kind || "Disk") + (capStr ? " · " + capStr : ""), T.muted, T.barTrack, 14);

        ctx.font = "600 15px " + FONT_SANS;
        const stW = ctx.measureText(statusWord).width + 26;
        drawPill(ctx, PAD + CW - 52 - stW, dy + 15, statusWord, dc.fg, dc.bg, 15);

        // 型号 + 评估摘要
        ctx.fillStyle = T.muted;
        ctx.font = "500 16px " + FONT_SANS;
        const line2 = (d.model || "未报告型号") + (d.lifespan_summary ? "  ·  " + d.lifespan_summary : "");
        ctx.fillText(fitText(ctx, line2, CW - 110), PAD + 54, dy + 56);

        // 底部 3 项关键数据
        const tempStr = d.available && d.temp_c > 0 ? d.temp_c.toFixed(0) + " °C" : "—";
        const ageStr = d.available && d.power_on_hours > 0
          ? fmtHoursAge(d.power_on_hours) + (d.power_on_hours >= 24 ? " (" + d.power_on_hours.toLocaleString("en-US") + " 小时)" : "")
          : "—";
        let thirdStr = d.health_headline || "基础只读";
        if (d.available && d.used_percent != null) {
          const rem = Math.max(0, 100 - d.used_percent);
          thirdStr = "余 " + rem + "% 寿命" + (d.total_written_bytes > 0 ? " · 累计 " + fmtBytesHuman(d.total_written_bytes) : "");
        } else if (d.available) {
          const d7 = (d.reallocated_delta_7d || 0) + (d.pending_delta_7d || 0) + (d.uncorrectable_delta_7d || 0);
          thirdStr = "坏道 05/C5/C6：" + d.reallocated_sector_ct + "/" + d.pending_sector_ct + "/" + d.uncorrectable_sector_ct +
            (d7 > 0 ? "（近7天 +" + d7 + "）" : "（零新增）") +
            (d.start_stop_count > 0 ? " · 启停 " + d.start_stop_count + " 次" : "");
        }

        ctx.fillStyle = T.faint;
        ctx.font = "600 15px " + FONT_SANS;
        const prefix = "温度 " + tempStr + "   |   通电 " + ageStr + "   |   ";
        const maxThirdW = Math.max(180, (CW - 108) - ctx.measureText(prefix).width);
        ctx.fillText(prefix + fitText(ctx, thirdStr, maxThirdW), PAD + 54, dy + 94);

        dy += 150;
      });
      y += disksH;
    }

    // 7. 精装页脚与免责声明
    y += gap;
    const fCenter = W / 2;
    ctx.strokeStyle = T.divider;
    ctx.lineWidth = 1.2;
    ctx.beginPath();
    ctx.moveTo(PAD, y + 18);
    ctx.lineTo(fCenter - 28, y + 18);
    ctx.moveTo(fCenter + 28, y + 18);
    ctx.lineTo(W - PAD, y + 18);
    ctx.stroke();

    // 中心菱形印记
    ctx.save();
    ctx.translate(fCenter, y + 18);
    ctx.rotate(Math.PI / 4);
    ctx.fillStyle = T.accent;
    ctx.fillRect(-5, -5, 10, 10);
    ctx.restore();

    ctx.textAlign = "center";
    ctx.fillStyle = T.accent;
    ctx.font = "600 16px " + FONT_SANS;
    ctx.fillText("✓ " + (report.sanitized_notice || "已自动脱敏：隐去内网 IP、账号路径与磁盘序列号"), fCenter, y + 48);

    ctx.fillStyle = T.faint;
    ctx.font = "500 15px " + FONT_SANS;
    ctx.fillText(report.disclaimer || "本报告由 NasVital 只读采集生成，仅供日常运维参考，不构成专业检测结论或厂商售后凭证。", fCenter, y + 84);

    ctx.fillStyle = T.muted;
    ctx.font = "700 17px " + FONT_MONO;
    ctx.fillText("NasVital " + (report.version || "v0.3.0") + "  ·  github.com/songdone/NasVital", fCenter, y + 126);
    ctx.textAlign = "left";
  }

  global.NasVitalReport = {
    buildMarkdown,
    renderPoster,
    fmtBytesHuman,
    fmtBpsHuman,
    fmtDaysHuman,
    fmtHoursAge,
  };
})(window);
