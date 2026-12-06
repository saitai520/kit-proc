#!/usr/bin/env bash
# kit-proc E2E: 通过 wails3 运行时 MCP (-tags mcp 构建) 驱动真实 webview。
# 前置: KIT_PROC_MOCK=1 WAILS_MCP_PORT=9099 ./bin/kit-proc-mcp 已启动 (bin/kit-proc-mcp 由 go build -tags mcp 产出)
set -euo pipefail
MCP=http://127.0.0.1:9099/mcp

call() { curl -s -X POST "$MCP" -H 'Content-Type: application/json' -d "$1"; }
# 结果里提取 content[0].text
text() { python3 -c "import json,sys;d=json.load(sys.stdin);print(d['result']['content'][0]['text'])"; }
PASS=0; FAIL=0
assert() { # assert <描述> <python表达式(消费 $v 变量)>
  if python3 -c "
import json,sys
v=json.loads(sys.argv[1])
sys.exit(0 if ($2) else 1)
" "$1" 2>/dev/null; then PASS=$((PASS+1)); echo "PASS: $3"; else FAIL=$((FAIL+1)); echo "FAIL: $3"; echo "  实际: $(echo "$1" | head -c 200)"; fi
}

echo "== 1. 应用存活 =="
R=$(call '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"app_info","arguments":{}}}' | text)
assert "$R" "v['os']=='darwin'" "app_info 报告 darwin"

echo "== 2. 列表渲染 36 行 (mock) =="
R=$(call '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"dom_query","arguments":{"selector":"tbody tr","limit":50}}}' | text)
assert "$R" "v['count']==36" "tbody 行数 = 36"

echo "== 3. 真实鼠标点击 PID 601 行 → 详情打开 =="
R=$(call '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"mouse_click","arguments":{"selector":"tr[data-pid=\"601\"]"}}}' | text)
sleep 0.5
R=$(call '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"dom_query","arguments":{"selector":".detail:not([hidden]) .d-hdr h2"}}}' | text)
assert "$R" "v['elements'][0]['text']=='node'" "详情面板打开, 标题为 node (PID 601)"

echo "== 4. 键盘 K → kill 弹窗 → 点 SIGKILL → 确认 =="
R=$(call '{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"keyboard_press","arguments":{"key":"k"}}}' | text)
sleep 0.3
R=$(call '{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"mouse_click","arguments":{"selector":".sig.sig-danger"}}}' | text)
R=$(call '{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"mouse_click","arguments":{"selector":".overlay:not([hidden]) .btn-danger"}}}' | text)
sleep 0.6
R=$(call '{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"dom_query","arguments":{"selector":"tr[data-pid=\"601\"] .st"}}}' | text)
assert "$R" "'dead' in v['elements'][0]['classes']" "PID 601 已变僵尸 (SIGKILL 经真实点击生效)"
# toast 2.6s 自动隐藏, 短窗口内重试抓取 (外观层断言, 竞态容错)
T=no-toast
for i in 1 2 3; do
  T=$(call '{"jsonrpc":"2.0","id":13,"method":"tools/call","params":{"name":"js_eval","arguments":{"js":"return document.querySelector(\".toast\") && !document.querySelector(\".toast\").hidden ? document.querySelector(\".toast\").innerText : \"no-toast\""},"timeout_ms":5000}}' | text 2>/dev/null || echo no-toast)
  case "$T" in *SIGKILL*) break;; esac
  sleep 0.5
done
assert "{\"t\":$(python3 -c "import json,sys;print(json.dumps(sys.argv[1]))" "$T")}" "'SIGKILL' in v['t']" "toast 报告 SIGKILL 已发送"

echo "== 5. call_bound_method 直调后端 Stats =="
R=$(call '{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"call_bound_method","arguments":{"name":"main.App.Stats","args":[]}}}' | text)
assert "$R" "'cpu' in v and 'uptimeSec' in v" "绑定往返: Stats 返回 cpu/uptimeSec"

echo "== 6. Esc 分层: 无弹窗时关详情 =="
R=$(call '{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"keyboard_press","arguments":{"key":"Escape"}}}' | text)
sleep 0.3
R=$(call '{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"name":"dom_query","arguments":{"selector":".detail:not([hidden])"}}}' | text)
assert "$R" "v.get('count',0)==0" "Esc 关闭详情面板"

echo "== 7. 端口过滤: 开→13 全带端口, 关→36 =="
R=$(call '{"jsonrpc":"2.0","id":14,"method":"tools/call","params":{"name":"mouse_click","arguments":{"selector":".filters .fchip:nth-of-type(7)"}}}' | text)
sleep 0.4
R=$(call '{"jsonrpc":"2.0","id":15,"method":"tools/call","params":{"name":"js_eval","arguments":{"js":"const r=[...document.querySelectorAll(\"tbody tr\")]; return JSON.stringify({n:r.length, port:r.every(x=>x.querySelector(\".port\"))})"}}}' | text)
assert "$R" "v['n']>0 and v['n']<36 and v['port']" "开占用: 行数减少且全部带端口列"
R=$(call '{"jsonrpc":"2.0","id":16,"method":"tools/call","params":{"name":"mouse_click","arguments":{"selector":".filters .fchip:nth-of-type(7)"}}}' | text)
sleep 0.4
R=$(call '{"jsonrpc":"2.0","id":17,"method":"tools/call","params":{"name":"js_eval","arguments":{"js":"return String(document.querySelectorAll(\"tbody tr\").length)"}}}' | text)
assert "$R" "str(v).strip('\"')=='36'" "关占用: 恢复 36 行"

echo ""
echo "结果: $PASS 通过, $FAIL 失败"
[ "$FAIL" = "0" ]
