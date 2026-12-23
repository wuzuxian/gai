import fs from 'node:fs';
const token = process.argv[2];
const url = process.argv[3];
const targets = await (await fetch('http://127.0.0.1:9222/json')).json();
const page = targets.find(t => t.type === 'page');
const ws = new WebSocket(page.webSocketDebuggerUrl);
let id = 0;
const pending = new Map();
ws.addEventListener('message', ev => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  else if (msg.method === 'Runtime.consoleAPICalled') {
    const args = msg.params.args.map(a => a.value ?? a.description ?? '').join(' ');
    console.log('[console.'+msg.params.type+']', args.slice(0, 1500));
  } else if (msg.method === 'Runtime.exceptionThrown') {
    console.log('[exception]', JSON.stringify(msg.params.exceptionDetails).slice(0, 2000));
  }
});
await new Promise(r => ws.addEventListener('open', r));
function send(method, params={}) { return new Promise(res => { const i = ++id; pending.set(i, res); ws.send(JSON.stringify({id:i, method, params})); }); }
await send('Page.enable');
await send('Runtime.enable');
await send('Page.addScriptToEvaluateOnNewDocument', { source: `localStorage.setItem('JZERO_ADMIN_token', ${JSON.stringify(token)});` });
await send('Page.navigate', { url });
await new Promise(r => setTimeout(r, 6000));
const evalRes = await send('Runtime.evaluate', { expression: `JSON.stringify({url: location.href, title: document.title, text: document.body.innerText.slice(0,3000)})`, returnByValue: true });
console.log('[page]', evalRes.result?.result?.value);
const shot = await send('Page.captureScreenshot', { format: 'png' });
if (shot.result?.data) fs.writeFileSync('/home/wuzuxian/codes/gai/.tmp-page.png', Buffer.from(shot.result.data, 'base64'));
ws.close();
