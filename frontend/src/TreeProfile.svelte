<script>
 import {createEventDispatcher} from 'svelte';
 import Glyph from './Glyph.svelte';
 export let profile,indent=24;
 const dispatch=createEventDispatcher();
</script>
<div class="row" style={'margin-left:'+indent+'px'}>
 <button class="leaf" draggable="true" on:dragstart on:dragend title={profile.Protocol+' · '+profile.Host+' · Перетащить в папку'} on:click={()=>dispatch('select')} on:dblclick={()=>dispatch('connect')}>
 <Glyph name={profile.Icon} fallback={profile.Protocol==='SSH'?'terminal':'desktop'} size={16}/> <span>{profile.Name}</span></button>
 <button class="action" title="Изменить подключение" aria-label={'Изменить подключение '+profile.Name} on:click={()=>dispatch('edit')}>✎</button>
 <button class="action trash" title="Удалить подключение" aria-label={'Удалить подключение '+profile.Name} on:click={()=>dispatch('remove')}>×</button>
</div>
<style>.row{display:flex;align-items:center;min-width:0;flex-shrink:0}.leaf{flex:1;min-width:0;display:flex;gap:7px;align-items:center;font-size:12px;padding:4px 8px;border-left:1px solid #416269;border-radius:0;color:#c0d8d8}.leaf span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.action{opacity:0;padding:3px 7px}.row:hover .action,.row:focus-within .action{opacity:1}.trash:hover{color:#ffb5a8}</style>

