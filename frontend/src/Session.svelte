<script>
 import {onMount, tick} from 'svelte';
 import {Terminal} from '@xterm/xterm';
 import {FitAddon} from '@xterm/addon-fit';
 import '@xterm/xterm/css/xterm.css';
 import {EventsOn, EventsOff, ClipboardGetText, ClipboardSetText} from '../wailsjs/runtime/runtime';
 import {Connect, Input, Resize, CloseSession} from '../wailsjs/go/main/App';

 export let tab, profile, active;
 let el, term, fit, ready = false, disposed = false;
 let status = 'Подключение…';
 let frame, selecting = false;
 let pendingCopy = Promise.resolve();

 function fitViewport() {
   if (active && el?.clientWidth && el.clientHeight) fit.fit();
 }
 function scheduleFit() {
   cancelAnimationFrame(frame);
   frame = requestAnimationFrame(() => { if (!disposed) fitViewport(); });
 }
 $: if (active && term) tick().then(() => {
   if (active && !disposed) { scheduleFit(); term.focus(); }
 });

 function beginSelection(event) {
   if (event.button === 0) selecting = true;
 }
 function finishSelection(event) {
   if (event.button !== 0 || !selecting) return;
   selecting = false;
   const text = term.getSelection();
   if (text) pendingCopy = pendingCopy.then(() => ClipboardSetText(text))
     .catch(e => { status = 'Ошибка копирования: ' + e; });
 }
 async function pasteClipboard(event) {
   event.preventDefault();
   event.stopPropagation();
   if (!ready) return;
   try {
     await pendingCopy;
     const text = await ClipboardGetText();
     if (text && active && !disposed) { term.focus(); term.paste(text); }
   } catch (e) { status = 'Ошибка вставки: ' + e; }
 }

 onMount(() => {
   term = new Terminal({cursorBlink:true, fontFamily:'Consolas, "Cascadia Mono", monospace', fontSize:14,
     theme:{background:'#111827',foreground:'#dee7f1'}});
   fit = new FitAddon();
   term.loadAddon(fit);
   term.open(el);
   EventsOn('output-'+tab, data => term.write(Uint8Array.from(atob(data), c => c.charCodeAt(0))));
   EventsOn('ended-'+tab, code => { ready = false; status = 'Сеанс завершён · код ' + code; });
   const input = term.onData(data => Input(tab, data).catch(e => status = String(e)));
   const resize = term.onResize(({cols,rows}) => { if (ready) Resize(tab, cols, rows); });
   const observer = new ResizeObserver(scheduleFit);
   observer.observe(el);
   document.fonts.ready.then(() => { if (!disposed) scheduleFit(); });
   el.addEventListener('mousedown', beginSelection, true);
   window.addEventListener('mouseup', finishSelection, true);
   el.addEventListener('contextmenu', pasteClipboard, true);
   fitViewport();
   const cols = term.cols, rows = term.rows;
   Connect(profile.ID, tab, cols, rows).then(() => {
     if (disposed) { CloseSession(tab); return; }
     if (status.startsWith('Сеанс завершён')) return;
     ready = true;
     status = profile.HasPassword ? 'SSH' : 'OpenSSH';
     fitViewport();
     if (term.cols !== cols || term.rows !== rows) Resize(tab, term.cols, term.rows);
   }).catch(e => status = String(e));
   return () => {
     disposed = true;
     observer.disconnect();
     cancelAnimationFrame(frame);
     el.removeEventListener('mousedown', beginSelection, true);
     window.removeEventListener('mouseup', finishSelection, true);
     el.removeEventListener('contextmenu', pasteClipboard, true);
     input.dispose(); resize.dispose();
     EventsOff('output-'+tab); EventsOff('ended-'+tab);
     CloseSession(tab); term.dispose();
   };
 });
</script>
<div class="session" hidden={!active}>
 <div class="session-info">{profile.User ? profile.User+'@' : ''}{profile.Host} · {profile.Port}<span>{status}</span></div>
 <div class="terminal-host" bind:this={el}></div>
</div>

<style>
 .terminal-host { flex:1; min-height:0; min-width:0; margin:4px 10px 8px; overflow:hidden; }
 .terminal-host :global(.xterm) { height:100%; }
 .terminal-host :global(.xterm-viewport) { background-color:#111827; scrollbar-color:#435269 #111827; }
</style>
