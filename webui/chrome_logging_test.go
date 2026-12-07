package webui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestChromeLoggingStableMetadata(t *testing.T) {
	chrome, node := chromeTestBinary(t), chromeTestNode(t)
	shell, err := NewShellHandler(ShellOptions{BasePath: "/app", HostAllowed: func(string) bool { return true }, Authenticated: func(*http.Request) bool { return true }})
	if err != nil {
		t.Fatal(err)
	}
	var activityReads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app/api/v1/logging" {
			size, entries := int64(2048), int64(12)
			writeChromeJSON(w, LoggingPage{TotalBytes: size, TotalEntries: entries, Version: 1, ObservedAt: time.Now().UTC(), Items: []LogLocation{{Bytes: &size, Entries: &entries, Measurement: "Database rows", ID: "runtime", Name: "Task history", Location: "/private/fixture/runtime.db", Scope: "Local", Format: "SQLite", Status: "Present", Records: []string{"Input/output tokens", "Approval actor and timestamp"}, Note: "Fixture metadata only"}}})
			return
		}
		if r.URL.Path == "/app/api/v1/logging/telegram" {
			if activityReads.Add(1) == 3 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			now := time.Now().UTC()
			id := int64(42)
			writeChromeJSON(w, TelegramActivityPage{Version: 1, Enabled: true, Limited: true, Items: []TelegramActivityEntry{
				{Time: now, Event: "reply_confirmed", Update: &id, Chunk: 1, Model: "local-model"},
				{Time: now.Add(-2 * time.Hour), Event: "model_finished", Update: &id, Outcome: "succeeded", Model: "local-model"},
				{Time: now.Add(-3 * time.Hour), Event: "connector_started", Model: "local-model"},
			}})
			return
		}
		shell.ServeHTTP(w, r)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	port, stop := startChromeForTest(t, ctx, chrome)
	defer stop()
	script := strings.Split(chromeRemoteDiscoveryCDP, "await cdp('Page.navigate'")[0] + `
 await cdp('Page.navigate',{url:origin+'/app/logging'});
 await eventually('document.querySelectorAll(".logging-card").length===1','logging inventory failed');
 if(!await evaluate('document.querySelector("#logging-view").hidden===false&&document.querySelector("#chat-view").hidden&&document.querySelector(".logging-card").textContent.includes("Approval actor")&&document.querySelector("[data-view=logging]").getAttribute("aria-current")==="page"'))throw Error('logging page not selected or incomplete');
 if(!await evaluate('document.querySelector("#logging-totals").textContent.includes("2 KiB")&&document.querySelector(".logging-storage").textContent.includes("12")'))throw Error('missing sizes/counts');
 await evaluate('window.cardBefore=document.querySelector(".logging-card");document.querySelector("#logging-refresh").click()');
 await eventually('!document.querySelector("#logging-refresh").disabled','refresh did not finish');
 if(!await evaluate('document.querySelector(".logging-card")===cardBefore'))throw Error('refresh replaced metadata card');
 await cdp('Emulation.setDeviceMetricsOverride',{width:390,height:844,deviceScaleFactor:1,mobile:false});
 if(!await evaluate('document.documentElement.scrollWidth<=innerWidth'))throw Error('logging page overflows narrow view');
 await eventually('document.querySelectorAll("#telegram-activity-items li").length===3','Telegram activity failed');
 if(!await evaluate('document.querySelector("#telegram-activity-items li").textContent.includes("Reply confirmed")&&document.querySelector("#telegram-activity-status").textContent.includes("Only recent")')) throw Error('activity order or scope missing');
 const filter = async (id, value) => evaluate(` + "`" + `document.querySelector("#telegram-activity-${id}").value="${value}";document.querySelector("#telegram-activity-${id}").dispatchEvent(new Event("input",{bubbles:true}))` + "`" + `);
 await filter('event','model_finished');
 await eventually('document.querySelectorAll("#telegram-activity-items li").length===1&&document.querySelector("#telegram-activity-items li").textContent.includes("succeeded")','event filter failed');
 await filter('time','1');
 await eventually('document.querySelector("#telegram-activity-status").textContent.includes("No activity matches")','time filter failed');
 await filter('time','');
 await filter('event','');
 await filter('update','42');
 await eventually('document.querySelectorAll("#telegram-activity-items li").length===2','update filter failed');
 await evaluate('document.querySelector("#telegram-activity-refresh").click()');
 await eventually('!document.querySelector("#telegram-activity-refresh").disabled&&document.querySelectorAll("#telegram-activity-items li").length===2','refresh reset the filter');
 await cdp('Emulation.setDeviceMetricsOverride',{width:320,height:740,deviceScaleFactor:1,mobile:false});
 if(!await evaluate('document.documentElement.scrollWidth<=innerWidth')) throw Error('Telegram activity overflows at 320px');
 await evaluate('document.querySelector("#telegram-activity-refresh").click()');
 await eventually('document.querySelector("#telegram-activity-status").textContent.includes("unavailable")&&document.querySelector("#telegram-activity-items").children.length===0','authorization loss retained private activity');
 socket.close();`
	out, e := exec.CommandContext(ctx, node, "-e", script, strconv.Itoa(port), server.URL).CombinedOutput()
	if e != nil {
		t.Fatalf("%v %s", e, out)
	}
}
