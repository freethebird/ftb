// mod-commandments.js - the on-chain charter on the governance page (governance.html).
// The canon spans two immutable instruments, read straight from contract storage and shown
// as one continuous wall: the sealed genesis charter FtbCommandments (ids 1..genCount) and,
// where deployed, the keyless living ledger FtbCommandmentsV2 (ids genCount+1..v2Count).
// Read-only; no wallet, no writes. Fail-closed: a read that errors leaves the standby and
// never fabricates a commandment.
//
// Owns (writes only these): #cmdList, #cmdOff, #cmdCount.
(function () {
  'use strict';
  if (!window.FtbUtil || !FtbUtil.$('cmdList')) return;
  if (!window.FtbState || !window.FtbRpc) return;

  var $ = FtbUtil.$, el = FtbUtil.el;
  var C = FtbState.C;

  function set(addr) { return !!(addr && addr.indexOf('0x0000') !== 0); }
  function ready() { return set(C.commandments) && !!FtbRpc.current(); }
  function iarg(n) { return { type: 'Integer', value: String(n) }; }
  function b64utf8(b64) {
    try { if (b64 == null || b64 === '') return ''; var bin = atob(b64); try { return decodeURIComponent(escape(bin)); } catch (e) { return bin; } } catch (e) { return ''; }
  }

  // one commandment record -> {id, q, win}; the shape is identical across both instruments:
  // [number, question, sourceBallot, options, tallies, winner, ratified, inkedHeight, inkedTime]
  function fetchOne(addr, id) {
    return FtbRpc.read(addr, 'commandment', [iarg(id)]).then(function (st) {
      var s = st && st[0] && st[0].value;
      if (!s || !s.length) return null;
      var val = function (k) { return s[k] && s[k].value; };
      var opts = val(3) || [];
      var w = Number(val(5)) || 0;
      return { id: Number(val(0)) || id, q: b64utf8(val(1)), win: (w >= 1 && opts[w - 1]) ? b64utf8(opts[w - 1].value) : '' };
    }).catch(function () { return null; });
  }

  function load() {
    var off = $('cmdOff'), list = $('cmdList');
    if (!ready()) { if (off) off.hidden = false; return; }
    if (off) off.hidden = true;
    var hasV2 = set(C.commandmentsV2);

    FtbRpc.readInt(C.commandments, 'count', []).then(function (gB) {
      var gc = Number(gB) || 0;
      var vcP = hasV2
        ? FtbRpc.readInt(C.commandmentsV2, 'count', []).then(function (vB) { return Number(vB) || 0; }).catch(function () { return 0; })
        : Promise.resolve(0);
      return vcP.then(function (vc) {
        var jobs = [], i;
        for (i = 1; i <= gc && i <= 100; i++) jobs.push({ a: C.commandments, id: i });     // genesis 1..gc
        for (i = gc + 1; i <= vc && i <= 100; i++) jobs.push({ a: C.commandmentsV2, id: i }); // ledger gc+1..vc
        var cc = $('cmdCount'); if (cc) cc.textContent = jobs.length ? (jobs.length + ' inked') : 'none yet';
        return Promise.all(jobs.map(function (j) { return fetchOne(j.a, j.id); })).then(function (rows) {
          if (!list) return;
          list.replaceChildren();
          if (!jobs.length) { list.appendChild(el('div', 'small muted', 'no commandments inked on this network yet.')); return; }
          rows.sort(function (a, b) { return (a && b) ? a.id - b.id : 0; });
          rows.forEach(function (c) {
            if (c === null) return; // read failed: skip, never fabricate
            var row = el('div', 'cmdrow');
            row.appendChild(el('span', 'cmdn', String(c.id)));
            row.appendChild(el('span', 'cmdt', c.q ? (c.win ? (c.q + ' → ' + c.win) : c.q) : '(empty)'));
            list.appendChild(row);
          });
        });
      });
    }).catch(function () { if (off) off.hidden = false; });
  }

  var loadC = FtbUtil.coalesce(load, 3000);
  FtbState.on('rpc', loadC);
  FtbState.on('refresh', loadC);
  if (FtbRpc.current()) loadC();
})();
