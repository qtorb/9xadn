// Human-readable exploration evidence. Data in, structured cards out.
// Never treats remote page content as instructions.
const FORMAT = (() => {
  const EV = /\[EVIDENCE\]|\[EVIDÈNCIA\]|\[EVIDENCIA\]/;

  const esEvidencia = nota => {
    const k = String((nota && (nota.clau || nota.id)) || '');
    const v = String((nota && (nota.valor || nota.x)) || '');
    return k.startsWith('evidencia/') || /evidenc/i.test(k) || EV.test(v);
  };

  const parseJSON = s => {
    try { return JSON.parse(s); } catch (_) { return null; }
  };

  const extraeJSON = text => {
    const s = String(text || '');
    const i = s.indexOf('{');
    if (i < 0) return null;
    return parseJSON(s.slice(i));
  };

  const hostDe = u => {
    const s = String(u || '').trim();
    if (!s) return '';
    try {
      const x = s.includes('://') ? s.slice(s.indexOf('://') + 3) : s;
      return x.split(/[/:?#]/)[0].replace(/^www\./, '');
    } catch (_) { return s; }
  };

  const defensaDe = obj => {
    if (!obj || typeof obj !== 'object') return null;
    const t = obj.tipus;
    if (t === 'ai_processes' || t === 'ai_ports' || t === 'ai_connections') return obj;
    for (const k of Object.keys(obj)) {
      const v = obj[k];
      if (v && typeof v === 'object' && (v.tipus === 'ai_processes' || v.tipus === 'ai_ports' || v.tipus === 'ai_connections')) return v;
    }
    return null;
  };

  const parseTextoDefensa = text => {
    const s = String(text || '');
    const g = re => { const m = re.exec(s); return m ? m[1].trim() : ''; };
    const tipus = g(/^tipus:\s*(ai_processes|ai_ports|ai_connections)\s*$/m);
    const json = defensaDe(extraeJSON(s));
    if (!tipus && !json) return null;
    const base = json || {};
    return {
      tipus: base.tipus || tipus,
      nivell: base.nivell || g(/^nivell:\s*(.*)$/m) || 'unchecked',
      coverage: base.coverage || g(/^coverage:\s*(.*)$/m) || '',
      apps: base.apps,
      observades: base.observades,
      alertes: base.alertes,
      avisos: base.avisos,
      connexions: base.connexions,
      configs: base.configs,
    };
  };

  const wifiDe = obj => {
    if (!obj || typeof obj !== 'object') return null;
    if (obj.ssid !== undefined || obj.seguretat !== undefined || obj.vpn_activa !== undefined || obj.tipus === 'wifi_posture') return obj;
    for (const k of Object.keys(obj)) {
      const v = obj[k];
      if (v && typeof v === 'object' && (k === 'wifi-local' || k === 'wifi_posture' || v.ssid !== undefined || v.seguretat !== undefined || v.tipus === 'wifi_posture')) return v;
    }
    return null;
  };

  const webDe = obj => {
    if (!obj || typeof obj !== 'object') return null;
    if (obj.punts || obj.pass !== undefined || obj.url_final) return obj;
    for (const k of Object.keys(obj)) {
      const v = obj[k];
      if (v && typeof v === 'object' && (v.punts || v.pass !== undefined || v.url_final || k.includes('web'))) return { ...v, _id: k };
    }
    return null;
  };

  const parseTextoWifi = text => {
    const s = String(text || '');
    const g = re => { const m = re.exec(s); return m ? m[1].trim() : ''; };
    const ssid = g(/^ssid:\s*(.*)$/m);
    const seg = g(/^seguretat:\s*(.*)$/m);
    const vpn = /^vpn:\s*true/m.test(s);
    const ports = g(/^ports_exposats:\s*(.*)$/m);
    if (!ssid && !seg && !ports && !wifiDe(extraeJSON(s))) return null;
    const json = wifiDe(extraeJSON(s)) || {};
    return {
      ssid: json.ssid || ssid,
      seguretat: json.seguretat || seg,
      vpn_activa: json.vpn_activa === true || vpn,
      vpn_interficies: json.vpn_interficies || [],
      ports_exposats: json.ports_exposats || (ports ? ports.split(',').filter(Boolean) : []),
      troballes: json.troballes || [],
      nivell: json.nivell || g(/^nivell:\s*(.*)$/m),
      dns: json.dns || [],
    };
  };

  const parseTextoWeb = text => {
    const s = String(text || '');
    if (!/url:|url_final:|pass:|web_launch_audit|http_audit|Pre-launch website/i.test(s) && !webDe(extraeJSON(s))) return null;
    const json = webDe(extraeJSON(s));
    if (json) return json;
    const g = re => { const m = re.exec(s); return m ? m[1].trim() : ''; };
    const punts = [];
    for (const lin of s.split('\n')) {
      const m = /^(pass|warn|fail|na)\s+(\S+):\s*(.*)$/.exec(lin.trim());
      if (m) punts.push({ estat: m[1], id: m[2], detall: m[3] });
    }
    return {
      url_final: g(/^url_final:\s*(.*)$/m) || g(/^url:\s*(.*)$/m),
      pass: Number(g(/^pass:\s*(\d+)/m) || 0),
      warn: Number(g(/^warn:\s*(\d+)/m) || 0),
      fail: Number(g(/^fail:\s*(\d+)/m) || 0),
      na: Number(g(/^na:\s*(\d+)/m) || 0),
      punts,
    };
  };

  const parseNota = nota => {
    const text = String((nota && (nota.valor || nota.x)) || '');
    const clau = String((nota && (nota.clau || nota.id)) || '');
    const json = extraeJSON(text);
    const defensa = defensaDe(json) || parseTextoDefensa(text);
    const wifi = wifiDe(json) || parseTextoWifi(text);
    const web = webDe(json) || parseTextoWeb(text);
    if (defensa && (wifi || web)) return { tipus: 'mix', defensa, wifi, web, json, text, clau, quan: (nota && (nota.actualitzat || nota.q)) || '' };
    if (defensa) return { tipus: 'defensa', defensa, wifi: null, web: null, json, text, clau, quan: (nota && (nota.actualitzat || nota.q)) || '' };
    const tipus = wifi && !web ? 'wifi' : web && !wifi ? 'web' : wifi && web ? 'mix' : 'raw';
    return { tipus, defensa: null, wifi, web, json, text, clau, quan: (nota && (nota.actualitzat || nota.q)) || '' };
  };

  const vpnNom = w => {
    const xs = (w && w.vpn_interficies) || [];
    const t = xs.join(' ');
    if (/tailscale/i.test(t)) return 'Tailscale';
    if (xs[0]) return xs[0];
    return '';
  };

  const portsN = w => {
    if (!w) return 0;
    if (Array.isArray(w.ports_exposats) && w.ports_exposats.length) return w.ports_exposats.length;
    const t = (w.troballes || []).join(' ');
    const m = /(\d+)\s+local TCP ports listen on a wildcard address/.exec(t);
    return m ? Number(m[1]) : 0;
  };

  const avisosWifi = (w, t) => {
    const out = [];
    const n = portsN(w);
    if (n) out.push(t('fmt.ports', { n }));
    for (const f of (w && w.troballes) || []) {
      if (/wildcard address/.test(f)) continue;
      if (/no local posture change/.test(f)) continue;
      if (/wifi encryption is Open/i.test(f)) out.push(t('fmt.wifiOpen'));
      else if (/wifi encryption is WEP/i.test(f)) out.push(t('fmt.wifiWep'));
      else if (/could not be determined/.test(f)) out.push(t('fmt.wifiUnk'));
      else if (/encryption changed/.test(f)) out.push(t('fmt.wifiEncCh'));
      else if (/DNS servers changed/.test(f)) out.push(t('fmt.wifiDns'));
      else if (/VPN indicator changed/.test(f)) out.push(t('fmt.wifiVpnCh'));
      else if (f) out.push(f);
    }
    return out;
  };

  const resumWifi = (w, t) => {
    if (!w) return '';
    const xarxa = w.ssid ? `${w.ssid}${w.seguretat ? ' (' + w.seguretat + ')' : ''}` : (w.seguretat || t('fmt.wifiUnknownNet'));
    const vpn = w.vpn_activa ? (vpnNom(w) ? t('fmt.vpnOnNamed', { n: vpnNom(w) }) : t('fmt.vpnOn')) : t('fmt.vpnOff');
    const avis = avisosWifi(w, t);
    return [t('fmt.wifiTitle'), xarxa, vpn, avis[0] ? avis[0] : t('fmt.noWarn')].filter(Boolean).join(' · ');
  };

  const resumWeb = (w, t) => {
    if (!w) return '';
    const host = hostDe(w.url_final || w.url || '');
    return t('fmt.webTitle', { h: host || t('fmt.webUnknown') }) + ' · ' + t('fmt.webCounts', { p: w.pass || 0, w: (w.warn || 0) + (w.fail || 0) });
  };

  const cartesDeNotes = (notes, t) => (notes || []).filter(esEvidencia).map(n => parseNota(n));

  const etiquetaNivell = (n, t) => {
    if (n === 'alert') return t('def.alert');
    if (n === 'warn') return t('def.warn');
    if (n === 'ok') return t('def.ok');
    if (n === 'partial') return t('def.partial');
    return t('def.unchecked');
  };

  const classeNivell = n => {
    if (n === 'alert') return 'niv-alert';
    if (n === 'warn') return 'niv-warn';
    if (n === 'ok') return 'niv-ok';
    return 'niv-partial';
  };

  const resumDefensa = (d, t) => {
    if (!d) return '';
    const tit = d.tipus === 'ai_ports' ? t('def.ports') : d.tipus === 'ai_connections' ? t('def.conn') : t('def.apps');
    return [tit, etiquetaNivell(d.nivell, t)].join(' · ');
  };

  return { esEvidencia, parseNota, wifiDe, webDe, defensaDe, hostDe, vpnNom, portsN, avisosWifi, resumWifi, resumWeb, resumDefensa, etiquetaNivell, classeNivell, cartesDeNotes, extraeJSON };
})();
if (typeof module !== 'undefined') module.exports = FORMAT;
