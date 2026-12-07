"use strict";
(() => {
 const base=document.body.dataset.basePath||"";if(location.pathname!==base+"/logging")return;
 for(const node of document.querySelectorAll("main > section"))node.hidden=node.id!=="logging-view";
 document.title="Logging · NexusRouter";
 const root=document.querySelector("#logging-locations"),status=document.querySelector("#logging-status"),refresh=document.querySelector("#logging-refresh");let busy=false;
 const text=v=>typeof v==="string"&&v.length>0&&v.length<=4096;
 const metric=v=>v==null||(Number.isSafeInteger(v)&&v>=0);
 function valid(p){return p?.version===1&&metric(p.total_bytes)&&metric(p.total_entries)&&Number.isFinite(Date.parse(p.observed_at))&&Array.isArray(p.items)&&p.items.length<=32&&new Set(p.items.map(x=>x?.id)).size===p.items.length&&p.items.every(x=>x&&metric(x.bytes)&&metric(x.entries)&&/^[A-Za-z0-9_-]{1,128}$/.test(x.id)&&[x.name,x.location,x.scope,x.format,x.status,x.note].every(text)&&Array.isArray(x.records)&&x.records.length>0&&x.records.length<=16&&x.records.every(text));}
 const el=(tag,cls)=>{const n=document.createElement(tag);if(cls)n.className=cls;return n;};
 const set=(n,v)=>{if(n.textContent!==v)n.textContent=v;};
 const amount=v=>v==null?"Unavailable":new Intl.NumberFormat().format(v);
 const bytes=v=>v==null?"Unavailable":v<1024?v+" B":new Intl.NumberFormat(undefined,{maximumFractionDigits:2}).format(v/(1024**(Math.floor(Math.log(v)/Math.log(1024)))))+" "+["B","KiB","MiB","GiB","TiB"][Math.floor(Math.log(v)/Math.log(1024))];
 function render(items){const existing=new Map([...root.children].map(n=>[n.dataset.id,n]));for(const x of items){let card=existing.get(x.id);if(!card){card=el("article","logging-card");card.dataset.id=x.id;card.append(el("h2"),el("p","logging-meta"),el("code","logging-path"),el("ul"),el("p","help"),el("p","logging-storage"));root.append(card);}existing.delete(x.id);set(card.children[0],x.name);set(card.children[1],x.scope+" · "+x.format+" · "+x.status);set(card.children[2],x.location);const list=card.children[3];x.records.forEach((v,i)=>{if(!list.children[i])list.append(el("li"));set(list.children[i],v);});while(list.children.length>x.records.length)list.lastChild.remove();set(card.children[4],x.note);set(card.children[5],"Size: "+bytes(x.bytes)+" · Entries: "+amount(x.entries)+". "+(x.measurement||"Measurement unavailable"));}for(const n of existing.values())n.remove();}
 async function load(){if(busy)return;busy=true;refresh.disabled=true;const controller=new AbortController(),timer=setTimeout(()=>controller.abort(),10000);try{const r=await window.NexusLive.fetch(base+"/api/v1/logging",{credentials:"same-origin",cache:"no-store",signal:controller.signal});if(!r.ok){if([401,403].includes(r.status))root.replaceChildren();throw Error();}const p=await r.json();if(!valid(p))throw Error();render(p.items);set(document.querySelector("#logging-totals"),"Total log storage: "+bytes(p.total_bytes)+" · Stored entries: "+amount(p.total_entries)+(p.totals_partial?" · Partial totals (some measurements unavailable)":"")+". Database rows and text lines; shared files counted once. External destinations and mixed build artifacts excluded.");set(status,"Storage metadata checked "+new Date(p.observed_at).toLocaleString()+". File presence does not confirm active logging.");}catch{set(status,"Logging metadata unavailable. Previous observations may be stale.");}finally{clearTimeout(timer);busy=false;refresh.disabled=false;}}
 refresh.addEventListener("click",load);load();
})();

(() => {
  const base = document.body.dataset.basePath || "";
  if (location.pathname !== base + "/logging") return;
  const panel = document.querySelector(".telegram-activity");
  const filters = panel.querySelector("#telegram-activity-filters");
  const events = panel.querySelector("#telegram-activity-event");
  const time = panel.querySelector("#telegram-activity-time");
  const update = panel.querySelector("#telegram-activity-update");
  const status = panel.querySelector("#telegram-activity-status");
  const list = panel.querySelector("#telegram-activity-items");
  const refresh = panel.querySelector("#telegram-activity-refresh");
  const labels = new Map(Object.entries({
    connector_started: "Connector started", connector_stopped: "Connector stopped",
    update_received: "Update received", update_rejected: "Update rejected",
    model_submitted: "Model submitted", model_finished: "Model finished",
    reply_attempted: "Reply attempted", reply_confirmed: "Reply confirmed",
    delivery_uncertain: "Delivery uncertain", update_finished: "Update finished",
    poll_failed: "Polling failed", state_failed: "State error",
    submission_failed: "Submission failed", status_failed: "Status check failed",
  }));
  for (const [value, label] of labels) events.add(new Option(label, value));
  let page;

  function render() {
    const rows = document.createDocumentFragment();
    const cutoff = time.value ? Date.now() - Number(time.value) * 3600000 : -Infinity;
    const id = update.value.trim();
    const matches = page.items.filter(item =>
      (!events.value || item.event === events.value) &&
      (!id || (item.update_id != null && String(item.update_id) === id)) &&
      Date.parse(item.time) >= cutoff);
    for (const item of matches) {
      const row = document.createElement("li");
      const name = document.createElement("strong");
      const date = document.createElement("time");
      const detail = document.createElement("span");
      name.textContent = labels.get(item.event);
      date.dateTime = item.time;
      date.textContent = new Date(item.time).toLocaleString();
      detail.textContent = [item.outcome?.replaceAll("_", " "), item.model_id,
        item.update_id == null ? "" : "Update " + item.update_id,
        item.reply_chunk ? "Reply part " + item.reply_chunk : ""].filter(Boolean).join(" · ");
      row.append(name, date, detail);
      rows.append(row);
    }
    list.replaceChildren(rows);
    filters.hidden = !page.enabled;
    status.textContent = !page.enabled ? "Telegram is disabled."
      : (!page.items.length ? "No Telegram activity recorded."
        : !matches.length ? "No activity matches these filters."
        : "Showing " + matches.length + " of " + page.items.length + " loaded events.")
        + (page.limited ? " Only recent activity is loaded." : "")
        + (page.skipped ? " Some unreadable entries were skipped." : "");
  }

  function validPage(value) {
    return value?.version === 1 && typeof value.enabled === "boolean" &&
      typeof value.limited === "boolean" && typeof value.skipped === "boolean" &&
      Array.isArray(value.items) && value.items.length <= 500 &&
      value.items.every(item => item && labels.has(item.event) &&
        Number.isFinite(Date.parse(item.time)) && typeof item.model_id === "string" &&
        item.model_id.length <= 128 &&
        (item.outcome == null || (typeof item.outcome === "string" && item.outcome.length <= 64)) &&
        (item.update_id == null || (Number.isSafeInteger(item.update_id) && item.update_id >= 0)) &&
        (item.reply_chunk == null || (Number.isInteger(item.reply_chunk) && item.reply_chunk >= 1 && item.reply_chunk <= 8)));
  }

  async function load() {
    if (refresh.disabled) return;
    refresh.disabled = true;
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 10000);
    try {
      const response = await window.NexusLive.fetch(base + "/api/v1/logging/telegram", {
        credentials: "same-origin", cache: "no-store", signal: controller.signal,
      });
      if (!response.ok) throw Error();
      const value = await response.json();
      if (!validPage(value)) throw Error();
      page = value;
      render();
    } catch {
      page = undefined;
      list.replaceChildren();
      filters.hidden = true;
      status.textContent = "Telegram activity unavailable. Try refreshing.";
    } finally {
      clearTimeout(timeout);
      refresh.disabled = false;
    }
  }

  filters.addEventListener("input", () => { if (page) render(); });
  refresh.addEventListener("click", load);
  load();
})();
