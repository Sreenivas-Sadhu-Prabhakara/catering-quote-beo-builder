/* Catering Quote & BEO Builder — the local interface.
 *
 * Every figure is worked out by the Go package behind /api/calc. This file
 * edits the event, sends it, and draws the answer. Money moves as integer
 * minor units (paise / centavos) and rates as basis points; the two helpers
 * below turn typed decimals into those with string arithmetic, never floats.
 *
 * Everything user-typed goes into the page with textContent, never innerHTML. */
(function () {
  "use strict";

  /* ---------- helpers ---------- */

  function el(tag, className, text) {
    var n = document.createElement(tag);
    if (className) n.className = className;
    if (text !== undefined && text !== null) n.textContent = String(text);
    return n;
  }
  function byId(id) { return document.getElementById(id); }
  function clear(n) { while (n.firstChild) n.removeChild(n.firstChild); }

  function flash(msg, level) {
    var box = byId("flash");
    box.textContent = msg || "";
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !msg;
  }

  // "1,250.5" -> 125050; null if it is not an amount with at most 2 decimals.
  function toMinor(s) {
    s = String(s).replace(/,/g, "").trim();
    var m = /^(\d{0,12})(?:\.(\d{0,2}))?$/.exec(s);
    if (!m || (m[1] === "" && !m[2])) return null;
    return parseInt(m[1] || "0", 10) * 100 + parseInt(((m[2] || "") + "00").slice(0, 2), 10);
  }
  // 125050 -> "1250.50"; 125000 -> "1250"
  function fromMinor(n) {
    var neg = n < 0; n = Math.abs(n);
    var s = String(Math.floor(n / 100)), f = n % 100;
    if (f) s += "." + (f < 10 ? "0" : "") + f;
    return (neg ? "-" : "") + s;
  }
  function group(d, indian) {
    if (d.length <= 3) return d;
    var head = d.slice(0, -3), tail = d.slice(-3), step = indian ? 2 : 3, parts = [];
    while (head.length > step) { parts.unshift(head.slice(-step)); head = head.slice(0, -step); }
    parts.unshift(head);
    return parts.join(",") + "," + tail;
  }
  function money(n) {
    var ph = ev && ev.params.market === "PH";
    var neg = n < 0; n = Math.abs(n);
    var f = n % 100;
    return (neg ? "-" : "") + (ph ? "₱" : "₹") + group(String(Math.floor(n / 100)), !ph) + "." + (f < 10 ? "0" : "") + f;
  }
  function pct(bps) { return fromMinor(bps) + "%"; }

  function api(method, path, body) {
    var opt = { method: method, headers: {} };
    if (body !== undefined) { opt.headers["Content-Type"] = "application/json"; opt.body = JSON.stringify(body); }
    return fetch(path, opt).then(function (r) {
      return r.json().then(function (p) {
        if (!r.ok) { var e = new Error((p && p.error) || ("the tool returned " + r.status)); e.status = r.status; throw e; }
        return p;
      });
    });
  }

  function getPath(obj, path) {
    return path.split(".").reduce(function (o, k) { return o == null ? undefined : o[k]; }, obj);
  }
  function setPath(obj, path, v) {
    var keys = path.split("."), last = keys.pop();
    keys.reduce(function (o, k) { return o[k]; }, obj)[last] = v;
  }

  // read an input according to its data-t; returns undefined when invalid
  function readInput(input) {
    var t = input.getAttribute("data-t"), raw = input.type === "checkbox" ? input.checked : input.value;
    var v = raw;
    if (t === "int") v = /^\d+$/.test(String(raw).trim()) ? parseInt(raw, 10) : undefined;
    else if (t === "money" || t === "pct") v = (t === "money" && String(raw).trim() === "") ? 0 : toMinor(raw);
    if (v === null) v = undefined;
    input.setAttribute("aria-invalid", v === undefined ? "true" : "false");
    return v;
  }
  function showValue(input, v) {
    var t = input.getAttribute("data-t");
    if (input.type === "checkbox") { input.checked = !!v; return; }
    if (t === "money") input.value = v ? fromMinor(v) : (input.placeholder ? "" : "0");
    else if (t === "pct") input.value = fromMinor(v || 0);
    else input.value = v == null ? "" : v;
    input.setAttribute("aria-invalid", "false");
  }

  /* ---------- state ---------- */

  var state = null; // last /api/state
  var ev = null;    // the event being edited
  var dirty = false;
  var timer = null;

  function blankEvent() {
    var d = new Date(Date.now() + 14 * 864e5);
    return {
      id: "", name: "New event", client: "", venue: "",
      date: d.toISOString().slice(0, 10), start: "19:00", guests: 100, style: "buffet",
      menu: [blankDish()], extras: [], platePrice: 0,
      params: JSON.parse(JSON.stringify(state.defaults))
    };
  }
  function blankDish() {
    return { name: "", course: "Main", station: "Hot kitchen", unit: "g", portion: 150, takePct: 100,
      costPerBulk: 0, batchPortions: 50, batchMinutes: 30, leadHours: 0, notes: "" };
  }

  function load(e, isDirty) {
    ev = e;
    if (!ev.extras) ev.extras = [];
    if (!ev.menu) ev.menu = [];
    dirty = !!isDirty;
    fill();
    calc();
  }

  /* ---------- form ---------- */

  function fill() {
    document.querySelectorAll("[data-f]").forEach(function (input) { showValue(input, getPath(ev, input.getAttribute("data-f"))); });
    drawWages();
    drawMenu();
    drawExtras();
    byId("business").value = state.business || "";
    byId("delete").disabled = !ev.id;
  }

  function drawWages() {
    var box = byId("wages"); clear(box);
    ev.params.roles.forEach(function (r, i) {
      var f = el("div", "field"), id = "wage-" + r.key;
      var l = el("label", null, r.name + " · wage per function"); l.htmlFor = id;
      var input = el("input"); input.type = "text"; input.inputMode = "decimal"; input.id = id;
      input.setAttribute("data-t", "money"); input.value = fromMinor(r.wage);
      input.addEventListener("input", function () { var v = readInput(input); if (v !== undefined) { ev.params.roles[i].wage = v; changed(); } });
      f.appendChild(l); f.appendChild(input); box.appendChild(f);
    });
  }

  var dishCols = [
    ["name", "text", "Dish"], ["course", "text", "Course"], ["station", "station", "Station"], ["unit", "unit", "Unit"],
    ["portion", "int", "Portion"], ["takePct", "int", "Take %"], ["costPerBulk", "money", "Cost"],
    ["batchPortions", "int", "Portions per batch"], ["batchMinutes", "int", "Minutes per batch"],
    ["leadHours", "int", "Lead hours"], ["notes", "text", "Notes"]
  ];

  function cellInput(row, key, kind, label, list, i) {
    var input;
    if (kind === "unit") {
      input = el("select");
      [["g", "g · cost per kg"], ["ml", "ml · cost per L"], ["pc", "pc · cost per piece"]].forEach(function (o) {
        var opt = el("option", null, o[1]); opt.value = o[0]; input.appendChild(opt);
      });
    } else if (kind === "check") {
      input = el("input"); input.type = "checkbox";
    } else {
      input = el("input"); input.type = "text";
      if (kind === "station") input.setAttribute("list", "stations");
      if (kind === "int" || kind === "money") { input.inputMode = kind === "int" ? "numeric" : "decimal"; input.setAttribute("data-t", kind); input.className = "num"; }
    }
    input.setAttribute("aria-label", label + " " + (i + 1));
    showValue(input, row[key]);
    input.addEventListener(kind === "check" || kind === "unit" ? "change" : "input", function () {
      var v = readInput(input);
      if (v !== undefined) { list[i][key] = v; changed(); }
    });
    return input;
  }

  function removeButton(list, i, redraw) {
    var b = el("button", "rm", "✕"); b.type = "button"; b.setAttribute("aria-label", "Remove row " + (i + 1));
    b.addEventListener("click", function () { list.splice(i, 1); redraw(); changed(); });
    return b;
  }

  function drawMenu() {
    var body = document.querySelector("#menu tbody"); clear(body);
    ev.menu.forEach(function (d, i) {
      var tr = el("tr");
      dishCols.forEach(function (c) { var td = el("td"); td.appendChild(cellInput(d, c[0], c[1], c[2], ev.menu, i)); tr.appendChild(td); });
      var td = el("td"); td.appendChild(removeButton(ev.menu, i, drawMenu)); tr.appendChild(td);
      body.appendChild(tr);
    });
  }

  function drawExtras() {
    var body = document.querySelector("#extras tbody"); clear(body);
    ev.extras.forEach(function (x, i) {
      var tr = el("tr");
      [["name", "text", "Extra"], ["cost", "money", "Cost"], ["inPlate", "check", "In plate"], ["price", "money", "Billed price"]].forEach(function (c) {
        var td = el("td"); td.appendChild(cellInput(x, c[0], c[1], c[2], ev.extras, i)); tr.appendChild(td);
      });
      var td = el("td"); td.appendChild(removeButton(ev.extras, i, drawExtras)); tr.appendChild(td);
      body.appendChild(tr);
    });
  }

  function changed() {
    dirty = true;
    clearTimeout(timer);
    timer = setTimeout(calc, 250);
  }

  /* ---------- calculate and draw ---------- */

  function calc() {
    api("POST", "/api/calc", ev).then(function (r) {
      flash(dirty ? "Unsaved changes." : "", null);
      drawQuote(r.quote, r.beo);
      drawBEO(r.beo);
    }).catch(function (err) {
      flash("Fix these to see the quote: " + err.message.split("\n").join(" · "), "bad");
    });
  }

  function table(headers, rows, numeric) {
    var t = el("table", "breakdown"), thead = el("thead"), hr = el("tr");
    headers.forEach(function (h, i) { var th = el("th", numeric && numeric[i] ? "num" : null, h); hr.appendChild(th); });
    thead.appendChild(hr); t.appendChild(thead);
    var tb = el("tbody");
    rows.forEach(function (r) {
      var tr = el("tr", r.cls || null);
      r.cells.forEach(function (c, i) { tr.appendChild(el("td", numeric && numeric[i] ? "num" : null, c)); });
      tb.appendChild(tr);
    });
    t.appendChild(tb);
    var w = el("div", "tablewrap"); w.appendChild(t);
    return w;
  }

  function facts(pairs) {
    var dl = el("dl", "facts");
    pairs.forEach(function (p) { var d = el("div"); d.appendChild(el("dt", null, p[0])); d.appendChild(el("dd", null, p[1])); dl.appendChild(d); });
    return dl;
  }

  function drawQuote(q, b) {
    var box = byId("quote"); clear(box);
    var head = el("div", "doc-head");
    head.appendChild(el("h2", null, "Quotation" + (state.business ? " · " + state.business : "")));
    head.appendChild(facts([["Event", ev.name], ["Client", ev.client || "—"], ["Venue", ev.venue || "—"],
      ["Date", ev.date + " " + ev.start], ["Guaranteed guests", String(q.guests)], ["Service", ev.style]]));
    box.appendChild(head);

    var hero = el("div", "result-primary");
    hero.appendChild(el("div", "k", "Total including " + q.taxName + " " + q.taxRate));
    hero.appendChild(el("div", "v", money(q.total)));
    hero.appendChild(el("div", "sub", money(q.platePrice) + " per plate · advance " + money(q.advance) + " · balance " + money(q.balance)));
    box.appendChild(hero);

    var rows = q.lines.map(function (l) { return { cells: [l.label, String(l.qty), money(l.rate), money(l.amount)] }; });
    rows.push({ cls: "sub", cells: ["Subtotal", "", "", money(q.subtotal)] });
    rows.push({ cls: "sub", cells: [q.taxName + " @ " + q.taxRate, "", "", money(q.tax)] });
    rows.push({ cls: "total", cells: ["Total", "", "", money(q.total)] });
    rows.push({ cls: "sub", cells: ["Advance on booking (" + pct(ev.params.advanceBps) + ")", "", "", money(q.advance)] });
    rows.push({ cls: "sub", cells: ["Balance", "", "", money(q.balance)] });
    box.appendChild(table(["Item", "Qty", "Rate", "Amount"], rows, [0, 1, 1, 1]));

    var menu = el("div", "menu-list");
    menu.appendChild(el("h3", "sub", "Menu"));
    var ul = el("ul");
    ev.menu.forEach(function (d) { ul.appendChild(el("li", null, (d.course ? d.course + " · " : "") + d.name)); });
    menu.appendChild(ul);
    box.appendChild(menu);

    var inside = el("div", "internal");
    inside.appendChild(el("h3", "sub", "Your costing (not for the client)"));
    var crow = q.costing.map(function (c) { return { cells: [c.label, money(c.amount), c.perPlate ? money(c.perPlate) : ""] }; });
    crow.push({ cls: "total", cells: ["Total cost", money(q.totalCost), money(q.plateCost)] });
    inside.appendChild(table(["Cost", "Amount", "Per plate"], crow, [0, 1, 1]));
    inside.appendChild(facts([
      ["Plate cost", money(q.plateCost)],
      ["Price at " + pct(ev.params.marginBps) + " margin", money(q.suggestedPrice)],
      ["Plate price quoted", money(q.platePrice) + (q.overridden ? " (yours)" : "")],
      ["Profit before tax", money(q.profit)],
      ["Margin on price", pct(q.marginBps)],
      ["Markup on cost", pct(q.markupBps)]
    ]));
    q.warnings.forEach(function (w) { inside.appendChild(el("p", "warn", w)); });
    box.appendChild(inside);
  }

  function drawBEO(b) {
    var box = byId("beo"); clear(box);
    var head = el("div", "doc-head");
    head.appendChild(el("h2", null, "Banquet Event Order · " + b.event));
    head.appendChild(facts([["Client", b.client || "—"], ["Venue", b.venue || "—"], ["Date", b.date + " " + b.start],
      ["Service", b.style], ["Guaranteed", String(b.guests)], ["Kitchen cooks for", String(b.cover)],
      ["Staff", String(b.staffTotal)], ["Kitchen load", Math.floor(b.kitchenMinutes / 60) + " h " + (b.kitchenMinutes % 60) + " min"]]));
    box.appendChild(head);

    box.appendChild(el("h3", "sub", "Prep sheet"));
    box.appendChild(table(["Dish", "Station", "Portions", "Make", "Batches", "Minutes", "Advance prep", "Notes"],
      b.prep.map(function (l) { return { cells: [l.name, l.station, String(l.portions), l.bulk, String(l.batches), String(l.minutes), l.advanceAt || "—", l.notes || ""] }; }),
      [0, 0, 1, 1, 1, 1, 0, 0]));

    box.appendChild(el("h3", "sub", "Stations"));
    box.appendChild(table(["Station", "Minutes of work", "Cooks", "Start by"],
      b.stations.map(function (s) { return { cells: [s.name, String(s.minutes), String(s.cooks), s.start] }; }), [0, 1, 1, 0]));

    box.appendChild(el("h3", "sub", "Staffing"));
    box.appendChild(table(["Role", "Count", "Call time", "Basis", "Wage", "Cost"],
      b.staff.map(function (s) { return { cells: [s.name, String(s.count), s.call, s.basis, money(s.wage), money(s.cost)] }; })
        .concat([{ cls: "total", cells: ["Total", String(b.staffTotal), "", "", "", money(b.labourCost)] }]),
      [0, 1, 0, 0, 1, 1]));

    box.appendChild(el("h3", "sub", "Timeline"));
    var ol = el("ol", "timeline");
    b.timeline.forEach(function (m) { var li = el("li"); li.appendChild(el("span", "at", m.at)); li.appendChild(el("span", null, m.what)); ol.appendChild(li); });
    box.appendChild(ol);
  }

  /* ---------- events list and actions ---------- */

  function refresh(selectID) {
    return api("GET", "/api/state").then(function (s) {
      state = s;
      byId("data-file").textContent = s.dataFile;
      var dl = byId("stations"); clear(dl);
      s.stations.forEach(function (n) { var o = el("option"); o.value = n; dl.appendChild(o); });
      var pick = byId("pick"); clear(pick);
      var none = el("option", null, s.events.length ? "— choose a saved event —" : "no saved events yet"); none.value = ""; pick.appendChild(none);
      s.events.forEach(function (e) { var o = el("option", null, e.date + " · " + e.name + " · " + e.guests + " guests"); o.value = e.id; pick.appendChild(o); });
      pick.value = selectID || "";
    });
  }

  function confirmDiscard() { return !dirty || window.confirm("Discard unsaved changes to this event?"); }

  byId("pick").addEventListener("change", function () {
    var id = this.value;
    if (!id || !confirmDiscard()) { this.value = ev.id || ""; return; }
    var e = state.events.filter(function (x) { return x.id === id; })[0];
    load(JSON.parse(JSON.stringify(e)), false);
  });
  byId("new-event").addEventListener("click", function () {
    if (!confirmDiscard()) return;
    byId("pick").value = ""; load(blankEvent(), true);
  });
  document.querySelectorAll("[data-sample]").forEach(function (b) {
    b.addEventListener("click", function () {
      if (!confirmDiscard()) return;
      api("GET", "/api/sample?market=" + b.getAttribute("data-sample")).then(function (e) {
        byId("pick").value = ""; load(e, true);
        flash("Sample loaded. Every cost, portion and wage in it is made up for illustration; replace them with your own.", null);
      }).catch(function (err) { flash(err.message, "bad"); });
    });
  });
  byId("save").addEventListener("click", function () {
    api("PUT", "/api/event", ev).then(function (saved) {
      ev.id = saved.id; dirty = false;
      return refresh(saved.id).then(function () { byId("delete").disabled = false; flash("Saved.", "ok"); });
    }).catch(function (err) { flash("Not saved: " + err.message.split("\n").join(" · "), "bad"); });
  });
  byId("delete").addEventListener("click", function () {
    if (!ev.id || !window.confirm("Delete " + ev.name + "? This cannot be undone.")) return;
    api("DELETE", "/api/event?id=" + encodeURIComponent(ev.id)).then(function () {
      return refresh("").then(function () { load(blankEvent(), true); flash("Deleted.", "ok"); });
    }).catch(function (err) { flash(err.message, "bad"); });
  });
  byId("save-defaults").addEventListener("click", function () {
    api("PUT", "/api/settings", { business: byId("business").value, defaults: ev.params }).then(function () {
      return refresh(ev.id).then(function () { flash("New events will start from these figures.", "ok"); });
    }).catch(function (err) { flash(err.message, "bad"); });
  });
  byId("add-dish").addEventListener("click", function () { ev.menu.push(blankDish()); drawMenu(); changed(); });
  byId("add-extra").addEventListener("click", function () { ev.extras.push({ name: "", cost: 0, inPlate: true, price: 0 }); drawExtras(); changed(); });

  document.querySelectorAll("[data-f]").forEach(function (input) {
    input.addEventListener(input.tagName === "SELECT" ? "change" : "input", function () {
      var path = input.getAttribute("data-f"), v = readInput(input);
      if (v === undefined) return;
      setPath(ev, path, v);
      if (path === "params.market") { // switching market resets the tax line to that market's default name
        ev.params.taxName = v === "PH" ? "VAT" : "GST";
        showValue(byId("p-taxname"), ev.params.taxName);
      }
      changed();
    });
  });

  document.querySelectorAll("[data-tab]").forEach(function (b) {
    b.addEventListener("click", function () {
      var name = b.getAttribute("data-tab");
      document.querySelectorAll("[data-tab]").forEach(function (x) { x.setAttribute("aria-pressed", x === b ? "true" : "false"); });
      document.querySelectorAll("[data-panel]").forEach(function (p) { p.hidden = p.getAttribute("data-panel") !== name; });
    });
  });
  document.querySelectorAll("[data-print]").forEach(function (b) { b.addEventListener("click", function () { window.print(); }); });
  window.addEventListener("beforeunload", function (e) { if (dirty) { e.preventDefault(); e.returnValue = ""; } });

  refresh("").then(function () {
    if (state.events.length) { byId("pick").value = state.events[0].id; load(JSON.parse(JSON.stringify(state.events[0])), false); }
    else load(blankEvent(), false);
  }).catch(function (err) { flash("Could not reach the tool: " + err.message, "bad"); });
})();
