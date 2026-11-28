<script>
 import Glyph,{folders,sessions} from './Glyph.svelte';
 export let value='',kind='session';
 $: icons=kind==='folder'?folders:sessions;
</script>
<fieldset><legend>Иконка</legend><div>{#each ['',...Object.keys(icons)] as key}
<button type="button" aria-label={key?icons[key][0]:'Автоматически'} title={key?icons[key][0]:'Автоматически'} aria-pressed={(value||'')===key} on:click={()=>value=key}>{#if key}<Glyph name={key} {kind}/>{:else}Авто{/if}</button>{/each}</div></fieldset>
<style>fieldset{border:0;padding:0;margin:12px 0}legend{color:#425c63;padding:0;margin-bottom:6px}div{display:flex;flex-wrap:wrap;gap:4px}button{padding:5px;min-width:28px;height:30px;font-size:11px;display:grid;place-items:center}button[aria-pressed=true]{background:#e4f6ef;border-color:#207666;box-shadow:0 0 0 1px #207666}</style>
