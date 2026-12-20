const __vite__mapDeps=(i,m=__vite__mapDeps,d=(m.f||(m.f=["assets/GettingStartedView-Ts2t9CgC.js","assets/DocPage-tnK8qNFu.js","assets/ArchitectureView-CAtEG4c1.js","assets/DocTable-Ce6N3USt.js","assets/ApiReferenceView-DzRupeMM.js","assets/ApiReferenceView-obxJfE8s.css","assets/McpIntegrationView-BpZ88J97.js","assets/GuideView-Bncjkcte.js","assets/GuideView-mAvDHKUW.css"])))=>i.map(i=>d[i]);
(function(){let e=document.createElement(`link`).relList;if(e&&e.supports&&e.supports(`modulepreload`))return;for(let e of document.querySelectorAll(`link[rel="modulepreload"]`))n(e);new MutationObserver(e=>{for(let t of e)if(t.type===`childList`)for(let e of t.addedNodes)e.tagName===`LINK`&&e.rel===`modulepreload`&&n(e)}).observe(document,{childList:!0,subtree:!0});function t(e){let t={};return e.integrity&&(t.integrity=e.integrity),e.referrerPolicy&&(t.referrerPolicy=e.referrerPolicy),t.credentials=e.crossOrigin===`use-credentials`?`include`:e.crossOrigin===`anonymous`?`omit`:`same-origin`,t}function n(e){if(e.ep)return;e.ep=!0;let n=t(e);fetch(e.href,n)}})();function e(t,n={},r){for(let i in t){let a=t[i],o=r?`${r}:${i}`:i;typeof a==`object`&&a?e(a,n,o):typeof a==`function`&&(n[o]=a)}return n}var t=(()=>{if(console.createTask)return console.createTask;let e={run:e=>e()};return()=>e})();function n(e,t,r,i){for(let a=r;a<e.length;a+=1)try{let r=i?i.run(()=>e[a](...t)):e[a](...t);if(r instanceof Promise)return r.then(()=>n(e,t,a+1,i))}catch(e){return Promise.reject(e)}}function r(e,r,i){if(e.length>0)return n(e,r,0,t(i))}function i(e,n,r){if(e.length>0){let i=t(r);return Promise.all(e.map(e=>i.run(()=>e(...n))))}}function a(e,t){for(let n of[...e])n(t)}var o=class{_hooks;_before;_after;_deprecatedHooks;_deprecatedMessages;constructor(){this._hooks={},this._before=void 0,this._after=void 0,this._deprecatedMessages=void 0,this._deprecatedHooks={},this.hook=this.hook.bind(this),this.callHook=this.callHook.bind(this),this.callHookWith=this.callHookWith.bind(this)}hook(e,t,n={}){if(!e||typeof t!=`function`)return()=>{};let r=e,i;for(;this._deprecatedHooks[e];)i=this._deprecatedHooks[e],e=i.to;if(i&&!n.allowDeprecated){let e=i.message;e||=`${r} hook has been deprecated`+(i.to?`, please use ${i.to}`:``),this._deprecatedMessages||=new Set,this._deprecatedMessages.has(e)||(console.warn(e),this._deprecatedMessages.add(e))}if(!t.name)try{Object.defineProperty(t,"name",{get:()=>`_`+e.replace(/\W+/g,`_`)+`_hook_cb`,configurable:!0})}catch{}return this._hooks[e]=this._hooks[e]||[],this._hooks[e].push(t),()=>{t&&=(this.removeHook(e,t),void 0)}}hookOnce(e,t){let n,r=(...e)=>(typeof n==`function`&&n(),n=void 0,r=void 0,t(...e));return n=this.hook(e,r),n}removeHook(e,t){let n=this._hooks[e];if(n){let r=n.indexOf(t);r!==-1&&n.splice(r,1),n.length===0&&(this._hooks[e]=void 0)}}deprecateHook(e,t){this._deprecatedHooks[e]=typeof t==`string`?{to:t}:t;let n=this._hooks[e]||[];this._hooks[e]=void 0;for(let t of n)this.hook(e,t)}deprecateHooks(e){for(let t in e)this.deprecateHook(t,e[t])}addHooks(t){let n=e(t),r=Object.keys(n).map(e=>this.hook(e,n[e]));return()=>{for(let e of r)e();r.length=0}}removeHooks(t){let n=e(t);for(let e in n)this.removeHook(e,n[e])}removeAllHooks(){this._hooks={}}callHook(e,...t){return this.callHookWith(r,e,t)}callHookParallel(e,...t){return this.callHookWith(i,e,t)}callHookWith(e,t,n){let r=this._before||this._after?{name:t,args:n,context:{}}:void 0;this._before&&a(this._before,r);let i=e(this._hooks[t]?[...this._hooks[t]]:[],n,t);return i instanceof Promise?i.finally(()=>{this._after&&r&&a(this._after,r)}):(this._after&&r&&a(this._after,r),i)}beforeEach(e){return this._before=this._before||[],this._before.push(e),()=>{if(this._before!==void 0){let t=this._before.indexOf(e);t!==-1&&this._before.splice(t,1)}}}afterEach(e){return this._after=this._after||[],this._after.push(e),()=>{if(this._after!==void 0){let t=this._after.indexOf(e);t!==-1&&this._after.splice(t,1)}}}};function s(){return new o}var c=new Set([`link`,`style`,`script`,`noscript`]),l=new Set([`title`,`titleTemplate`,`script`,`style`,`noscript`]),u=new Set([`base`,`meta`,`link`,`style`,`script`,`noscript`]),d=new Set([`title`,`base`,`htmlAttrs`,`bodyAttrs`,`meta`,`link`,`style`,`script`,`noscript`]),f=new Set([`base`,`title`,`titleTemplate`,`bodyAttrs`,`htmlAttrs`,`templateParams`]),p=new Set([`key`,`tagPosition`,`tagPriority`,`tagDuplicateStrategy`,`innerHTML`,`textContent`,`processTemplateParams`]),m=new Set([`templateParams`,`htmlAttrs`,`bodyAttrs`]),h=new Set([`theme-color`,`google-site-verification`,`og`,`article`,`book`,`profile`,`twitter`,`author`]),g=[`name`,`property`,`http-equiv`],_=new Set([`viewport`,`description`,`keywords`,`robots`]);function v(e){let t=e.split(`:`);return t.length?h.has(t[1]):!1}function y(e){let{props:t,tag:n}=e;if(f.has(n))return n;if(n===`link`&&t.rel===`canonical`)return`canonical`;if(n===`link`&&t.rel===`alternate`){let e=t.hreflang||t.type;if(e)return`alternate:${e}`}if(t.charset)return`charset`;if(e.tag===`meta`){for(let r of g)if(t[r]!==void 0){let i=t[r],a=i&&typeof i==`string`&&i.includes(`:`),o=i&&_.has(i);return`${n}:${i}${!(a||o)&&e.key?`:key:${e.key}`:``}`}}if(e.key)return`${n}:key:${e.key}`;if(t.id)return`${n}:id:${t.id}`;if(n===`link`&&t.rel===`alternate`)return`alternate:${t.href||``}`;if(l.has(n)){let t=e.textContent||e.innerHTML;if(t)return`${n}:content:${t}`}}function b(e){return e._h||e._d||e.textContent||e.innerHTML||`${e.tag}:${Object.entries(e.props).map(([e,t])=>`${e}:${String(t)}`).join(`,`)}`}function x(e,t,n){typeof e==`function`&&(!n||n!==`titleTemplate`&&(n[0]!==`o`||n[1]!==`n`))&&(e=e());let r=t?t(n,e):e;if(Array.isArray(r))return r.map(e=>x(e,t));if(r?.constructor===Object){let e={};for(let n of Object.keys(r))e[n]=x(r[n],t,n);return e}return r}function S(e,t){let n=e===`style`?new Map:new Set;function r(t){if(t==null||t===void 0)return;let r=String(t).trim();if(r){if(e===`style`){let[e,...t]=r.split(`:`).map(e=>e?e.trim():``);e&&t.length&&n.set(e,t.join(`:`))}else r.split(` `).filter(Boolean).forEach(e=>n.add(e))}}return typeof t==`string`?e===`style`?t.split(`;`).forEach(r):r(t):Array.isArray(t)?t.forEach(e=>r(e)):t&&typeof t==`object`&&Object.entries(t).forEach(([t,i])=>{i&&i!==`false`&&(e===`style`?n.set(String(t).trim(),String(i)):r(t))}),n}function ee(e,t){if(e.props=e.props||{},!t)return e;if(e.tag===`templateParams`)return e.props=t,e;let n=u.has(e.tag)||e.tag===`htmlAttrs`||e.tag===`bodyAttrs`;return Object.entries(t).forEach(([r,i])=>{if(r===`__proto__`||r===`constructor`||r===`prototype`)return;if(i===null){e.props[r]=null;return}if(r===`class`||r===`style`){e.props[r]=S(r,i);return}if(p.has(r)){if((r===`textContent`||r===`innerHTML`)&&typeof i==`object`){let n=t.type;if(t.type||(n=`application/json`),!n?.endsWith(`json`)&&n!==`speculationrules`)return;t.type=n,e.props.type=n,e[r]=JSON.stringify(i)}else e[r]=i;return}let a=r.startsWith(`data-`),o=n&&!a?r.toLowerCase():r,s=String(i),c=e.tag===`meta`&&o===`content`;s===`true`||s===``?e.props[o]=a||c?s:!0:!i&&a&&s===`false`?e.props[o]=`false`:i!==void 0&&(e.props[o]=i)}),e}function C(e,t){let n=ee({tag:e,props:{}},typeof t==`object`&&typeof t!=`function`?t:{[e===`script`||e===`noscript`||e===`style`?`innerHTML`:`textContent`]:t});return n.key&&c.has(n.tag)&&(n.props[`data-hid`]=n._h=n.key),n.tag===`script`&&typeof n.innerHTML==`object`&&(n.innerHTML=JSON.stringify(n.innerHTML),n.props.type=n.props.type||`application/json`),Array.isArray(n.props.content)?n.props.content.map(e=>({...n,props:{...n.props,content:e}})):n}function te(e,t){if(!e)return[];typeof e==`function`&&(e=e());let n=(e,n)=>{for(let r=0;r<t.length;r++)n=t[r](e,n);return n};e=n(void 0,e);let r=[];return e=x(e,n),Object.entries(e||{}).forEach(([e,t])=>{if(t!==void 0)for(let n of Array.isArray(t)?t:[t])r.push(C(e,n))}),r.flat()}var w=(e,t)=>e._w===t._w?e._p-t._p:e._w-t._w,T={base:-10,title:10},ne={critical:-8,high:-1,low:2},re={meta:{"content-security-policy":-30,charset:-20,viewport:-15},link:{preconnect:20,stylesheet:60,preload:70,modulepreload:70,prefetch:90,"dns-prefetch":90,prerender:90},script:{async:30,defer:80,sync:50},style:{imported:40,sync:60}},ie=/@import/,E=e=>e===``||e===!0;function ae(e,t){if(typeof t.tagPriority==`number`)return t.tagPriority;let n=100,r=ne[t.tagPriority]||0,i=e.resolvedOptions.disableCapoSorting?{link:{},script:{},style:{}}:re;if(t.tag in T)n=T[t.tag];else if(t.tag===`meta`){let e=t.props[`http-equiv`]===`content-security-policy`?`content-security-policy`:t.props.charset?`charset`:t.props.name===`viewport`?`viewport`:null;e&&(n=re.meta[e])}else if(t.tag===`link`&&t.props.rel)n=i.link[t.props.rel];else if(t.tag===`script`){let e=String(t.props.type);E(t.props.async)?n=i.script.async:t.props.src&&!E(t.props.defer)&&!E(t.props.async)&&e!==`module`&&!e.endsWith(`json`)||t.innerHTML&&!e.endsWith(`json`)?n=i.script.sync:(E(t.props.defer)&&t.props.src&&!E(t.props.async)||e===`module`)&&(n=i.script.defer)}else t.tag===`style`&&(n=t.innerHTML&&ie.test(t.innerHTML)?i.style.imported:i.style.sync);return(n||100)+r}function oe(e,t){let n=typeof t==`function`?t(e):t,r=n.key||String(e.plugins.size+1);e.plugins.get(r)||(e.plugins.set(r,n),e.hooks.addHooks(n.hooks||{}))}function se(e={}){let t=s();t.addHooks(e.hooks||{});let n=!e.document,r=new Map,i=new Map,a=new Set,o={_entryCount:1,plugins:i,dirty:!1,resolvedOptions:e,hooks:t,ssr:n,entries:r,headEntries(){return[...r.values()]},use:e=>oe(o,e),push(e,i){let s={...i||{}};delete s.head;let c=s._index??o._entryCount++,l={_i:c,input:e,options:s},u={_poll(e=!1){o.dirty=!0,!e&&a.add(c),t.callHook(`entries:updated`,o)},dispose(){r.delete(c)&&o.invalidate()},patch(e){(!s.mode||s.mode===`server`&&n||s.mode===`client`&&!n)&&(l.input=e,r.set(c,l),u._poll())}};return u.patch(e),u},async resolveTags(){let n={tagMap:new Map,tags:[],entries:[...o.entries.values()]};for(await t.callHook(`entries:resolve`,n);a.size;){let n=a.values().next().value;a.delete(n);let i=r.get(n);if(i){let n={tags:te(i.input,e.propResolvers||[]).map(e=>Object.assign(e,i.options)),entry:i};await t.callHook(`entries:normalize`,n),i._tags=n.tags.map((e,t)=>(e._w=ae(o,e),e._p=(i._i<<10)+t,e._d=y(e),e._d||(e._h=b(e)),e))}}let i=!1;n.entries.flatMap(e=>(e._tags||[]).map(e=>({...e,props:{...e.props}}))).sort(w).reduce((e,t)=>{let n=t._d||t._h;if(!e.has(n))return e.set(n,t);let r=e.get(n);if((t?.tagDuplicateStrategy||(m.has(t.tag)?`merge`:null)||(t.key&&t.key===r.key?`merge`:null))===`merge`){let i={...r.props};Object.entries(t.props).forEach(([e,t])=>i[e]=e===`style`?new Map([...r.props.style||new Map,...t]):e===`class`?new Set([...r.props.class||new Set,...t]):t),e.set(n,{...t,props:i})}else t._p>>10==r._p>>10&&t.tag===`meta`&&v(n)?(e.set(n,Object.assign([...Array.isArray(r)?r:[r],t],t)),i=!0):(t._w===r._w?t._p>r._p:t?._w<r?._w)&&e.set(n,t);return e},n.tagMap);let s=n.tagMap.get(`title`),c=n.tagMap.get(`titleTemplate`);if(o._title=s?.textContent,c){let e=c?.textContent;if(o._titleTemplate=e,e){let t=typeof e==`function`?e(s?.textContent):e;typeof t==`string`&&!o.plugins.has(`template-params`)&&(t=t.replace(`%s`,s?.textContent||``)),s?t===null?n.tagMap.delete(`title`):n.tagMap.set(`title`,{...s,textContent:t}):(c.tag=`title`,c.textContent=t)}}n.tags=Array.from(n.tagMap.values()),i&&(n.tags=n.tags.flat().sort(w)),await t.callHook(`tags:beforeResolve`,n),await t.callHook(`tags:resolve`,n),await t.callHook(`tags:afterResolve`,n);let l=[];for(let e of n.tags){let{innerHTML:t,tag:n,props:r}=e;d.has(n)&&(Object.keys(r).length!==0||e.innerHTML||e.textContent)&&(n!==`meta`||r.content||r[`http-equiv`]||r.charset)&&(n===`script`&&t&&(String(r.type).endsWith(`json`)?e.innerHTML=(typeof t==`string`?t:JSON.stringify(t)).replace(/</g,`\\u003C`):typeof t==`string`&&(e.innerHTML=t.replace(RegExp(`</${n}`,`g`),`<\\/${n}`)),e._d=y(e)),l.push(e))}return l},invalidate(){for(let e of r.values())a.add(e._i);o.dirty=!0,t.callHook(`entries:updated`,o)}};return(e?.plugins||[]).forEach(e=>oe(o,e)),o.hooks.callHook(`init`,o),e.init?.forEach(e=>e&&o.push(e)),o}async function ce(e,t={}){let n=t.document||e.resolvedOptions.document;if(!n||!e.dirty)return;let r={shouldRender:!0,tags:[]};if(await e.hooks.callHook(`dom:beforeRender`,r),r.shouldRender)return e._domUpdatePromise||=new Promise(async t=>{let r=new Map,i=new Promise(t=>{e.resolveTags().then(e=>{t(e.map(e=>{let t=r.get(e._d)||0,n={tag:e,id:(t?`${e._d}:${t}`:e._d)||e._h,shouldRender:!0};return e._d&&v(e._d)&&r.set(e._d,t+1),n}))})}),a=e._dom;if(!a){a={title:n.title,elMap:new Map().set(`htmlAttrs`,n.documentElement).set(`bodyAttrs`,n.body)};for(let e of[`body`,`head`]){let t=n[e]?.children;for(let e of t){let t=e.tagName.toLowerCase();if(!u.has(t))continue;let n=ee({tag:t,props:{}},{innerHTML:e.innerHTML,...e.getAttributeNames().reduce((t,n)=>(t[n]=e.getAttribute(n),t),{})||{}});if(n.key=e.getAttribute(`data-hid`)||void 0,n._d=y(n)||b(n),a.elMap.has(n._d)){let t=1,r=n._d;for(;a.elMap.has(r);)r=`${n._d}:${t++}`;a.elMap.set(r,e)}else a.elMap.set(n._d,e)}}}a.pendingSideEffects={...a.sideEffects},a.sideEffects={};function o(e,t,n){let r=`${e}:${t}`;a.sideEffects[r]=n,delete a.pendingSideEffects[r]}function s({id:e,$el:t,tag:r}){let i=r.tag.endsWith(`Attrs`);a.elMap.set(e,t),i||(r.textContent&&r.textContent!==t.textContent&&(t.textContent=r.textContent),r.innerHTML&&r.innerHTML!==t.innerHTML&&(t.innerHTML=r.innerHTML),o(e,`el`,()=>{t?.remove(),a.elMap.delete(e)}));for(let a in r.props){if(!Object.prototype.hasOwnProperty.call(r.props,a))continue;let s=r.props[a];if(a.startsWith(`on`)&&typeof s==`function`){let e=t?.dataset;if(e&&e[`${a}fired`]){let e=a.slice(0,-5);s.call(t,new Event(e.substring(2)))}t.getAttribute(`data-${a}`)!==``&&((r.tag===`bodyAttrs`?n.defaultView:t).addEventListener(a.substring(2),s.bind(t)),t.setAttribute(`data-${a}`,``));continue}let c=`attr:${a}`;if(a===`class`){if(!s)continue;for(let n of s)i&&o(e,`${c}:${n}`,()=>t.classList.remove(n)),!t.classList.contains(n)&&t.classList.add(n)}else if(a===`style`){if(!s)continue;for(let[n,r]of s)o(e,`${c}:${n}`,()=>{t.style.removeProperty(n)}),t.style.setProperty(n,r)}else s!==!1&&s!==null&&(t.getAttribute(a)!==s&&t.setAttribute(a,s===!0?``:String(s)),i&&o(e,c,()=>t.removeAttribute(a)))}}let c=[],l={bodyClose:void 0,bodyOpen:void 0,head:void 0},d=await i;for(let e of d){let{tag:t,shouldRender:r,id:i}=e;r&&(t.tag===`title`?(n.title=t.textContent,o(`title`,``,()=>n.title=a.title)):(e.$el=e.$el||a.elMap.get(i),e.$el?s(e):u.has(t.tag)&&c.push(e)))}for(let e of c){let t=e.tag.tagPosition||`head`;e.$el=n.createElement(e.tag.tag),s(e),l[t]=l[t]||n.createDocumentFragment(),l[t].appendChild(e.$el)}for(let t of d)await e.hooks.callHook(`dom:renderTag`,t,n,o);l.head&&n.head.appendChild(l.head),l.bodyOpen&&n.body.insertBefore(l.bodyOpen,n.body.firstChild),l.bodyClose&&n.body.appendChild(l.bodyClose);for(let e in a.pendingSideEffects)a.pendingSideEffects[e]();e._dom=a,await e.hooks.callHook(`dom:rendered`,{renders:d}),t()}).finally(()=>{e._domUpdatePromise=void 0,e.dirty=!1}),e._domUpdatePromise}function le(e={}){let t=e.domOptions?.render||ce;e.document=e.document||(typeof window<`u`?document:void 0);let n=e.document?.head.querySelector(`script[id="unhead:payload"]`)?.innerHTML||!1;return se({...e,plugins:[...e.plugins||[],{key:`client`,hooks:{"entries:updated":t}}],init:[n?JSON.parse(n):!1,...e.init||[]]})}function ue(e,t){let n=0;return()=>{let r=++n;t(()=>{n===r&&e()})}}function de(e){let t=Object.create(null);for(let n of e.split(`,`))t[n]=1;return e=>e in t}var D={},fe=[],pe=()=>{},me=()=>!1,he=e=>e.charCodeAt(0)===111&&e.charCodeAt(1)===110&&(e.charCodeAt(2)>122||e.charCodeAt(2)<97),ge=e=>e.startsWith(`onUpdate:`),O=Object.assign,_e=(e,t)=>{let n=e.indexOf(t);n>-1&&e.splice(n,1)},ve=Object.prototype.hasOwnProperty,k=(e,t)=>ve.call(e,t),A=Array.isArray,ye=e=>Te(e)===`[object Map]`,be=e=>Te(e)===`[object Set]`,xe=e=>Te(e)===`[object Date]`,j=e=>typeof e==`function`,M=e=>typeof e==`string`,Se=e=>typeof e==`symbol`,N=e=>typeof e==`object`&&!!e,Ce=e=>(N(e)||j(e))&&j(e.then)&&j(e.catch),we=Object.prototype.toString,Te=e=>we.call(e),Ee=e=>Te(e).slice(8,-1),De=e=>Te(e)===`[object Object]`,Oe=e=>M(e)&&e!==`NaN`&&e[0]!==`-`&&``+parseInt(e,10)===e,ke=de(`,key,ref,ref_for,ref_key,onVnodeBeforeMount,onVnodeMounted,onVnodeBeforeUpdate,onVnodeUpdated,onVnodeBeforeUnmount,onVnodeUnmounted`),Ae=e=>{let t=Object.create(null);return(n=>t[n]||(t[n]=e(n)))},je=/-\w/g,Me=Ae(e=>e.replace(je,e=>e.slice(1).toUpperCase())),Ne=/\B([A-Z])/g,Pe=Ae(e=>e.replace(Ne,`-$1`).toLowerCase()),Fe=Ae(e=>e.charAt(0).toUpperCase()+e.slice(1)),Ie=Ae(e=>e?`on${Fe(e)}`:``),Le=(e,t)=>!Object.is(e,t),Re=(e,...t)=>{for(let n=0;n<e.length;n++)e[n](...t)},ze=(e,t,n,r=!1)=>{Object.defineProperty(e,t,{configurable:!0,enumerable:!1,writable:r,value:n})},Be=e=>{let t=parseFloat(e);return isNaN(t)?e:t},Ve=e=>{let t=M(e)?Number(e):NaN;return isNaN(t)?e:t},He,Ue=()=>He||=typeof globalThis<`u`?globalThis:typeof self<`u`?self:typeof window<`u`?window:typeof global<`u`?global:{};function We(e){if(A(e)){let t={};for(let n=0;n<e.length;n++){let r=e[n],i=M(r)?Je(r):We(r);if(i)for(let e in i)t[e]=i[e]}return t}if(M(e)||N(e))return e}var Ge=/;(?![^(]*\))/g,Ke=/:([^]+)/,qe=/"(?:[^"\\]|\\[^])*"|'(?:[^'\\]|\\[^])*'|\\[^]|\/\*[^]*?\*\//g;function Je(e){let t={};return e.replace(qe,e=>e.startsWith(`/*`)?``:e).split(Ge).forEach(e=>{if(e){let n=e.split(Ke);n.length>1&&(t[n[0].trim()]=n[1].trim())}}),t}function Ye(e){let t=``;if(M(e))t=e;else if(A(e))for(let n=0;n<e.length;n++){let r=Ye(e[n]);r&&(t+=r+` `)}else if(N(e))for(let n in e)e[n]&&(t+=n+` `);return t.trim()}var Xe=`itemscope,allowfullscreen,formnovalidate,ismap,nomodule,novalidate,readonly`,Ze=de(Xe);Xe+``;function Qe(e){return!!e||e===``}function $e(e,t,n){if(e.length!==t.length)return!1;let r=!0;for(let i=0;r&&i<e.length;i++)r=rt(e[i],t[i],n);return r}function et(e,t,n){if(e.size!==t.size)return!1;let r=Array.from(t),i=new Uint8Array(r.length);for(let t of e){let e=-1;for(let a=0;a<r.length;a++)if(!i[a]&&rt(t,r[a],n)){e=a;break}if(e<0)return!1;i[e]=1}return!0}function tt(e,t,n){let r=ye(e),i=ye(t);if(r||i||(r=be(e),i=be(t),r||i))return r&&i?et(e,t,n):!1;if(Object.keys(e).length!==Object.keys(t).length)return!1;for(let r in e){let i=e.hasOwnProperty(r),a=t.hasOwnProperty(r);if(i&&!a||!i&&a||!rt(e[r],t[r],n))return!1}return String(e)===String(t)}function nt(e,t,n,r){n||=[new Map,new Map];let[i,a]=n;if(i.has(e)||a.has(t))return i.get(e)===t&&a.get(t)===e;i.set(e,t),a.set(t,e);let o=r(e,t,n);return i.delete(e),a.delete(t),o}function rt(e,t,n){if(e===t)return!0;let r=xe(e),i=xe(t);return r||i?r&&i?e.getTime()===t.getTime():!1:(r=Se(e),i=Se(t),r||i?e===t:(r=A(e),i=A(t),r||i?r&&i?nt(e,t,n,$e):!1:(r=N(e),i=N(t),r||i?!r||!i?!1:nt(e,t,n,tt):String(e)===String(t))))}var it=e=>!!(e&&e.__v_isRef===!0),P=e=>M(e)?e:e==null?``:A(e)||N(e)&&(e.toString===we||!j(e.toString))?it(e)?P(e.value):JSON.stringify(e,at,2):String(e),at=(e,t)=>it(t)?at(e,t.value):ye(t)?{[`Map(${t.size})`]:[...t.entries()].reduce((e,[t,n],r)=>(e[ot(t,r)+` =>`]=n,e),{})}:be(t)?{[`Set(${t.size})`]:[...t.values()].map(e=>ot(e))}:Se(t)?ot(t):N(t)&&!A(t)&&!De(t)?String(t):t,ot=(e,t=``)=>Se(e)?`Symbol(${e.description??t})`:e,F,st=class{constructor(e=!1){this.detached=e,this._active=!0,this._on=0,this.effects=[],this.cleanups=[],this._isPaused=!1,this._warnOnRun=!0,this.__v_skip=!0,!e&&F&&(F.active?(this.parent=F,this.index=(F.scopes||(F.scopes=[])).push(this)-1):(this._active=!1,this._warnOnRun=!1))}get active(){return this._active}pause(){if(this._active){this._isPaused=!0;let e,t;if(this.scopes){let n=this.scopes.slice();for(e=0,t=n.length;e<t;e++)n[e].pause()}for(e=0,t=this.effects.length;e<t;e++)this.effects[e].pause()}}resume(){if(this._active&&this._isPaused){this._isPaused=!1;let e,t;if(this.scopes){let n=this.scopes.slice();for(e=0,t=n.length;e<t;e++)n[e].resume()}let n=this.effects.slice();for(e=0,t=n.length;e<t;e++)n[e].resume()}}run(e){if(this._active){let t=F;try{return F=this,e()}finally{F=t}}}on(){++this._on===1&&(this.prevScope=F,F=this)}off(){if(this._on>0&&--this._on===0){if(F===this)F=this.prevScope;else{let e=F;for(;e;){if(e.prevScope===this){e.prevScope=this.prevScope;break}e=e.prevScope}}this.prevScope=void 0}}stop(e){if(this._active){this._active=!1;let t,n;for(t=0,n=this.effects.length;t<n;t++)this.effects[t].stop();for(this.effects.length=0,t=0,n=this.cleanups.length;t<n;t++)this.cleanups[t]();if(this.cleanups.length=0,this.scopes){let e=this.scopes.slice();for(t=0,n=e.length;t<n;t++)e[t].stop(!0);this.scopes.length=0}if(!this.detached&&this.parent&&!e){let e=this.parent.scopes.pop();e&&e!==this&&(this.parent.scopes[this.index]=e,e.index=this.index)}this.parent=void 0}}};function ct(){return F}var I,lt=new WeakSet,ut=class{constructor(e){this.fn=e,this.deps=void 0,this.depsTail=void 0,this.flags=5,this.next=void 0,this.cleanup=void 0,this.scheduler=void 0,F&&(F.active?F.effects.push(this):this.flags&=-2)}pause(){this.flags|=64}resume(){this.flags&64&&(this.flags&=-65,lt.has(this)&&(lt.delete(this),this.trigger()))}notify(){this.flags&2&&!(this.flags&32)||this.flags&8||mt(this)}run(){if(!(this.flags&1))return this.fn();this.flags|=2,Dt(this),_t(this);let e=I,t=Ct;I=this,Ct=!0;try{return this.fn()}finally{vt(this),I=e,Ct=t,this.flags&=-3}}stop(){if(this.flags&1){for(let e=this.deps;e;e=e.nextDep)xt(e);this.deps=this.depsTail=void 0,Dt(this),this.onStop&&this.onStop(),this.flags&=-2}}trigger(){this.flags&64?lt.add(this):this.scheduler?this.scheduler():this.runIfDirty()}runIfDirty(){yt(this)&&this.run()}get dirty(){return yt(this)}},dt=0,ft,pt;function mt(e,t=!1){e.flags|=8,t?(e.next=pt,pt=e):(e.next=ft,ft=e)}function ht(){dt++}function gt(){if(--dt>0)return;if(pt){let e=pt;for(pt=void 0;e;){let t=e.next;e.next=void 0,e.flags&=-9,e=t}}let e;for(;ft;){let t=ft;for(ft=void 0;t;){let n=t.next;if(t.next=void 0,t.flags&=-9,t.flags&1)try{t.trigger()}catch(t){e||=t}t=n}}if(e)throw e}function _t(e){for(let t=e.deps;t;t=t.nextDep)t.version=-1,t.prevActiveLink=t.dep.activeLink,t.dep.activeLink=t}function vt(e){let t,n=e.depsTail,r=n;for(;r;){let e=r.prevDep;r.version===-1?(r===n&&(n=e),xt(r),St(r)):t=r,r.dep.activeLink=r.prevActiveLink,r.prevActiveLink=void 0,r=e}e.deps=t,e.depsTail=n}function yt(e){for(let t=e.deps;t;t=t.nextDep)if(t.dep.version!==t.version||t.dep.computed&&(bt(t.dep.computed)||t.dep.version!==t.version))return!0;return!!e._dirty}function bt(e){if(e.flags&4&&!(e.flags&16)||(e.flags&=-17,e.globalVersion===Ot)||(e.globalVersion=Ot,!e.isSSR&&e.flags&128&&(!e.deps&&!e._dirty||!yt(e))))return;e.flags|=2;let t=e.dep,n=I,r=Ct;I=e,Ct=!0;try{_t(e);let n=e.fn(e._value);(t.version===0||Le(n,e._value))&&(e.flags|=128,e._value=n,t.version++)}catch(e){throw t.version++,e}finally{I=n,Ct=r,vt(e),e.flags&=-3}}function xt(e,t=!1){let{dep:n,prevSub:r,nextSub:i}=e;if(r&&(r.nextSub=i,e.prevSub=void 0),i&&(i.prevSub=r,e.nextSub=void 0),n.subs===e&&(n.subs=r,!r&&n.computed)){n.computed.flags&=-5;for(let e=n.computed.deps;e;e=e.nextDep)xt(e,!0)}!t&&!--n.sc&&n.map&&n.map.delete(n.key)}function St(e){let{prevDep:t,nextDep:n}=e;t&&(t.nextDep=n,e.prevDep=void 0),n&&(n.prevDep=t,e.nextDep=void 0)}var Ct=!0,wt=[];function Tt(){wt.push(Ct),Ct=!1}function Et(){let e=wt.pop();Ct=e===void 0||e}function Dt(e){let{cleanup:t}=e;if(e.cleanup=void 0,t){let e=I;I=void 0;try{t()}finally{I=e}}}var Ot=0,kt=class{constructor(e,t){this.sub=e,this.dep=t,this.version=t.version,this.nextDep=this.prevDep=this.nextSub=this.prevSub=this.prevActiveLink=void 0}},At=class{constructor(e){this.computed=e,this.version=0,this.activeLink=void 0,this.subs=void 0,this.map=void 0,this.key=void 0,this.sc=0,this.__v_skip=!0}track(e){if(!I||!Ct||I===this.computed)return;let t=this.activeLink;if(t===void 0||t.sub!==I)t=this.activeLink=new kt(I,this),I.deps?(t.prevDep=I.depsTail,I.depsTail.nextDep=t,I.depsTail=t):I.deps=I.depsTail=t,jt(t);else if(t.version===-1&&(t.version=this.version,t.nextDep)){let e=t.nextDep;e.prevDep=t.prevDep,t.prevDep&&(t.prevDep.nextDep=e),t.prevDep=I.depsTail,t.nextDep=void 0,I.depsTail.nextDep=t,I.depsTail=t,I.deps===t&&(I.deps=e)}return t}trigger(e){this.version++,Ot++,this.notify(e)}notify(e){ht();try{for(let e=this.subs;e;e=e.prevSub)e.sub.notify()&&e.sub.dep.notify()}finally{gt()}}};function jt(e){if(e.dep.sc++,e.sub.flags&4){let t=e.dep.computed;if(t&&!e.dep.subs){t.flags|=20;for(let e=t.deps;e;e=e.nextDep)jt(e)}let n=e.dep.subs;n!==e&&(e.prevSub=n,n&&(n.nextSub=e)),e.dep.subs=e}}var Mt=new WeakMap,Nt=Symbol(``),Pt=Symbol(``),Ft=Symbol(``);function L(e,t,n){if(Ct&&I){let t=Mt.get(e);t||Mt.set(e,t=new Map);let r=t.get(n);r||(t.set(n,r=new At),r.map=t,r.key=n),r.track()}}function It(e,t,n,r,i,a){let o=Mt.get(e);if(!o){Ot++;return}let s=e=>{e&&e.trigger()};if(ht(),t===`clear`)o.forEach(s);else{let i=A(e),a=i&&Oe(n);if(i&&n===`length`){let e=Number(r);o.forEach((t,n)=>{(n===`length`||n===Ft||!Se(n)&&n>=e)&&s(t)})}else switch((n!==void 0||o.has(void 0))&&s(o.get(n)),a&&s(o.get(Ft)),t){case`add`:i?a&&s(o.get(`length`)):(s(o.get(Nt)),ye(e)&&s(o.get(Pt)));break;case`delete`:i||(s(o.get(Nt)),ye(e)&&s(o.get(Pt)));break;case`set`:ye(e)&&s(o.get(Nt))}}gt()}function Lt(e){let t=R(e);return t===e||(L(t,`iterate`,Ft),Cn(e))?t:Sn(e)?xn(e)?t.map(e=>Dn(En(e))):t.map(Dn):t.map(En)}function Rt(e){return L(e=R(e),`iterate`,Ft),e}function zt(e,t){return Sn(e)?Dn(xn(e)?En(t):t):En(t)}var Bt={__proto__:null,[Symbol.iterator](){return Vt(this,Symbol.iterator,e=>zt(this,e))},concat(...e){return Lt(this).concat(...e.map(e=>A(e)?Lt(e):e))},entries(){return Vt(this,`entries`,e=>(e[1]=zt(this,e[1]),e))},every(e,t){return Ut(this,`every`,e,t,void 0,arguments)},filter(e,t){return Ut(this,`filter`,e,t,e=>e.map(e=>zt(this,e)),arguments)},find(e,t){return Ut(this,`find`,e,t,e=>zt(this,e),arguments)},findIndex(e,t){return Ut(this,`findIndex`,e,t,void 0,arguments)},findLast(e,t){return Ut(this,`findLast`,e,t,e=>zt(this,e),arguments)},findLastIndex(e,t){return Ut(this,`findLastIndex`,e,t,void 0,arguments)},forEach(e,t){return Ut(this,`forEach`,e,t,void 0,arguments)},includes(...e){return Gt(this,`includes`,e)},indexOf(...e){return Gt(this,`indexOf`,e)},join(e){return Lt(this).join(e)},lastIndexOf(...e){return Gt(this,`lastIndexOf`,e)},map(e,t){return Ut(this,`map`,e,t,void 0,arguments)},pop(){return Kt(this,`pop`)},push(...e){return Kt(this,`push`,e)},reduce(e,...t){return Wt(this,`reduce`,e,t)},reduceRight(e,...t){return Wt(this,`reduceRight`,e,t)},shift(){return Kt(this,`shift`)},some(e,t){return Ut(this,`some`,e,t,void 0,arguments)},splice(...e){return Kt(this,`splice`,e)},toReversed(){return Lt(this).toReversed()},toSorted(e){return Lt(this).toSorted(e)},toSpliced(...e){return Lt(this).toSpliced(...e)},unshift(...e){return Kt(this,`unshift`,e)},values(){return Vt(this,`values`,e=>zt(this,e))}};function Vt(e,t,n){let r=Rt(e),i=r[t]();return r!==e&&!Cn(e)&&(i._next=i.next,i.next=()=>{let e=i._next();return e.done||(e.value=n(e.value)),e}),i}var Ht=Array.prototype;function Ut(e,t,n,r,i,a){let o=Rt(e),s=o!==e&&!Cn(e),c=o[t];if(c!==Ht[t]){let t=c.apply(e,a);return s?En(t):t}let l=n;o!==e&&(s?l=function(t,r){return n.call(this,zt(e,t),r,e)}:n.length>2&&(l=function(t,r){return n.call(this,t,r,e)}));let u=c.call(o,l,r);return s&&i?i(u):u}function Wt(e,t,n,r){let i=Rt(e),a=i!==e&&!Cn(e),o=n,s=!1;i!==e&&(a?(s=r.length===0,o=function(t,r,i){return s&&(s=!1,t=zt(e,t)),n.call(this,t,zt(e,r),i,e)}):n.length>3&&(o=function(t,r,i){return n.call(this,t,r,i,e)}));let c=i[t](o,...r);return s?zt(e,c):c}function Gt(e,t,n){let r=R(e);L(r,`iterate`,Ft);let i=r[t](...n);return(i===-1||i===!1)&&wn(n[0])?(n[0]=R(n[0]),r[t](...n)):i}function Kt(e,t,n=[]){Tt(),ht();let r=R(e)[t].apply(e,n);return gt(),Et(),r}var qt=de(`__proto__,__v_isRef,__isVue`),Jt=new Set(Object.getOwnPropertyNames(Symbol).filter(e=>e!==`arguments`&&e!==`caller`).map(e=>Symbol[e]).filter(Se));function Yt(e){Se(e)||(e=String(e));let t=R(this);return L(t,`has`,e),t.hasOwnProperty(e)}var Xt=class{constructor(e=!1,t=!1){this._isReadonly=e,this._isShallow=t}get(e,t,n){if(t===`__v_skip`)return e.__v_skip;let r=this._isReadonly,i=this._isShallow;if(t===`__v_isReactive`)return!r;if(t===`__v_isReadonly`)return r;if(t===`__v_isShallow`)return i;if(t===`__v_raw`)return n===(r?i?hn:mn:i?pn:fn).get(e)||Object.getPrototypeOf(e)===Object.getPrototypeOf(n)?e:void 0;let a=A(e);if(!r){let e;if(a&&(e=Bt[t]))return e;if(t===`hasOwnProperty`)return Yt}let o=Reflect.get(e,t,z(e)?e:n);if((Se(t)?Jt.has(t):qt(t))||(r||L(e,`get`,t),i))return o;if(z(o)){let e=a&&Oe(t)?o:o.value;return r&&N(e)?yn(e):e}return N(o)?r?yn(o):_n(o):o}},Zt=class extends Xt{constructor(e=!1){super(!1,e)}set(e,t,n,r){let i=e[t],a=A(e)&&Oe(t);if(!this._isShallow){let e=Sn(i);if(!Cn(n)&&!Sn(n)&&(i=R(i),n=R(n)),!a&&z(i)&&!z(n))return e||(i.value=n),!0}let o=a?Number(t)<e.length:k(e,t),s=Reflect.set(e,t,n,z(e)?e:r);return e===R(r)&&s&&(o?Le(n,i)&&It(e,`set`,t,n,i):It(e,`add`,t,n)),s}deleteProperty(e,t){let n=k(e,t),r=e[t],i=Reflect.deleteProperty(e,t);return i&&n&&It(e,`delete`,t,void 0,r),i}has(e,t){let n=Reflect.has(e,t);return(!Se(t)||!Jt.has(t))&&L(e,`has`,t),n}ownKeys(e){return L(e,`iterate`,A(e)?`length`:Nt),Reflect.ownKeys(e)}},Qt=class extends Xt{constructor(e=!1){super(!0,e)}set(e,t){return!0}deleteProperty(e,t){return!0}},$t=new Zt,en=new Qt,tn=new Zt(!0),nn=e=>e,rn=e=>Reflect.getPrototypeOf(e);function an(e,t,n){return function(...r){let i=this.__v_raw,a=R(i),o=ye(a),s=e===`entries`||e===Symbol.iterator&&o,c=e===`keys`&&o,l=i[e](...r),u=n?nn:t?Dn:En;return!t&&L(a,`iterate`,c?Pt:Nt),O(Object.create(l),{next(){let{value:e,done:t}=l.next();return t?{value:e,done:t}:{value:s?[u(e[0]),u(e[1])]:u(e),done:t}}})}}function on(e){return function(...t){return e===`delete`?!1:e===`clear`?void 0:this}}function sn(e,t){let n={get(n){let r=this.__v_raw,i=R(r),a=R(n);e||(Le(n,a)&&L(i,`get`,n),L(i,`get`,a));let{has:o}=rn(i),s=t?nn:e?Dn:En;if(o.call(i,n))return s(r.get(n));if(o.call(i,a))return s(r.get(a));r!==i&&r.get(n)},get size(){let t=this.__v_raw;return!e&&L(R(t),`iterate`,Nt),t.size},has(t){let n=this.__v_raw,r=R(n),i=R(t);return e||(Le(t,i)&&L(r,`has`,t),L(r,`has`,i)),t===i?n.has(t):n.has(t)||n.has(i)},forEach(n,r){let i=this,a=i.__v_raw,o=R(a),s=t?nn:e?Dn:En;return!e&&L(o,`iterate`,Nt),a.forEach((e,t)=>n.call(r,s(e),s(t),i))}};return O(n,e?{add:on(`add`),set:on(`set`),delete:on(`delete`),clear:on(`clear`)}:{add(e){let n=R(this),r=rn(n),i=R(e),a=!t&&!Cn(e)&&!Sn(e)?i:e;return r.has.call(n,a)||Le(e,a)&&r.has.call(n,e)||Le(i,a)&&r.has.call(n,i)||(n.add(a),It(n,`add`,a,a)),this},set(e,n){!t&&!Cn(n)&&!Sn(n)&&(n=R(n));let r=R(this),{has:i,get:a}=rn(r),o=i.call(r,e);o||=(e=R(e),i.call(r,e));let s=a.call(r,e);return r.set(e,n),o?Le(n,s)&&It(r,`set`,e,n,s):It(r,`add`,e,n),this},delete(e){let t=R(this),{has:n,get:r}=rn(t),i=n.call(t,e);i||=(e=R(e),n.call(t,e));let a=r?r.call(t,e):void 0,o=t.delete(e);return i&&It(t,`delete`,e,void 0,a),o},clear(){let e=R(this),t=e.size!==0,n=e.clear();return t&&It(e,`clear`,void 0,void 0,void 0),n}}),[`keys`,`values`,`entries`,Symbol.iterator].forEach(r=>{n[r]=an(r,e,t)}),n}function cn(e,t){let n=sn(e,t);return(t,r,i)=>r===`__v_isReactive`?!e:r===`__v_isReadonly`?e:r===`__v_raw`?t:Reflect.get(k(n,r)&&r in t?n:t,r,i)}var ln={get:cn(!1,!1)},un={get:cn(!1,!0)},dn={get:cn(!0,!1)},fn=new WeakMap,pn=new WeakMap,mn=new WeakMap,hn=new WeakMap;function gn(e){switch(e){case`Object`:case`Array`:return 1;case`Map`:case`Set`:case`WeakMap`:case`WeakSet`:return 2;default:return 0}}function _n(e){return Sn(e)?e:bn(e,!1,$t,ln,fn)}function vn(e){return bn(e,!1,tn,un,pn)}function yn(e){return bn(e,!0,en,dn,mn)}function bn(e,t,n,r,i){if(!N(e)||e.__v_raw&&!(t&&e.__v_isReactive)||e.__v_skip||!Object.isExtensible(e))return e;let a=i.get(e);if(a)return a;let o=gn(Ee(e));if(o===0)return e;let s=new Proxy(e,o===2?r:n);return i.set(e,s),s}function xn(e){return Sn(e)?xn(e.__v_raw):!!(e&&e.__v_isReactive)}function Sn(e){return!!(e&&e.__v_isReadonly)}function Cn(e){return!!(e&&e.__v_isShallow)}function wn(e){return e?!!e.__v_raw:!1}function R(e){let t=e&&e.__v_raw;return t?R(t):e}function Tn(e){return!k(e,`__v_skip`)&&Object.isExtensible(e)&&ze(e,`__v_skip`,!0),e}var En=e=>N(e)?_n(e):e,Dn=e=>N(e)?yn(e):e;function z(e){return e?e.__v_isRef===!0:!1}function On(e){return An(e,!1)}function kn(e){return An(e,!0)}function An(e,t){return z(e)?e:new jn(e,t)}var jn=class{constructor(e,t){this.dep=new At,this.__v_isRef=!0,this.__v_isShallow=!1,this._rawValue=t?e:R(e),this._value=t?e:En(e),this.__v_isShallow=t}get value(){return this.dep.track(),this._value}set value(e){let t=this._rawValue,n=this.__v_isShallow||Cn(e)||Sn(e);e=n?e:R(e),Le(e,t)&&(this._rawValue=e,this._value=n?e:En(e),this.dep.trigger())}};function B(e){return z(e)?e.value:e}var Mn={get:(e,t,n)=>t===`__v_raw`?e:B(Reflect.get(e,t,n)),set:(e,t,n,r)=>{let i=e[t];return z(i)&&!z(n)?(i.value=n,!0):Reflect.set(e,t,n,r)}};function Nn(e){return xn(e)?e:new Proxy(e,Mn)}var Pn=class{constructor(e,t,n){this.fn=e,this.setter=t,this._value=void 0,this.dep=new At(this),this.__v_isRef=!0,this.deps=void 0,this.depsTail=void 0,this.flags=16,this.globalVersion=Ot-1,this.next=void 0,this.effect=this,this.__v_isReadonly=!t,this.isSSR=n}notify(){if(this.flags|=16,!(this.flags&8)&&I!==this)return mt(this,!0),!0}get value(){let e=this.dep.track();return bt(this),e&&(e.version=this.dep.version),this._value}set value(e){this.setter&&this.setter(e)}};function Fn(e,t,n=!1){let r,i;return j(e)?r=e:(r=e.get,i=e.set),new Pn(r,i,n)}var In={},Ln=new WeakMap,Rn=void 0;function zn(e,t=!1,n=Rn){if(n){let t=Ln.get(n);t||Ln.set(n,t=[]),t.push(e)}}function Bn(e,t,n=D){let{immediate:r,deep:i,once:a,scheduler:o,augmentJob:s,call:c}=n,l=e=>i?e:Cn(e)||i===!1||i===0?Vn(e,1):Vn(e),u,d,f,p,m=!1,h=!1;if(z(e)?(d=()=>e.value,m=Cn(e)):xn(e)?(d=()=>l(e),m=!0):A(e)?(h=!0,m=e.some(e=>xn(e)||Cn(e)),d=()=>e.map(e=>{if(z(e))return e.value;if(xn(e))return l(e);if(j(e))return c?c(e,2):e()})):d=j(e)?t?c?()=>c(e,2):e:()=>{if(f){Tt();try{f()}finally{Et()}}let t=Rn;Rn=u;try{return c?c(e,3,[p]):e(p)}finally{Rn=t}}:pe,t&&i){let e=d,t=i===!0?1/0:i;d=()=>Vn(e(),t)}let g=ct(),_=()=>{u.stop(),g&&g.active&&_e(g.effects,u)};if(a&&t){let e=t;t=(...t)=>{let n=e(...t);return _(),n}}let v=h?Array(e.length).fill(In):In,y=e=>{if(u.flags&1&&(u.dirty||e)){if(t){let n=u.run();if(e||i||m||(h?n.some((e,t)=>Le(e,v[t])):Le(n,v))){f&&f();let e=Rn;Rn=u;try{let e=[n,v===In?void 0:h&&v[0]===In?[]:v,p];v=n,c?c(t,3,e):t(...e)}finally{Rn=e}}}else u.run()}};return s&&s(y),u=new ut(d),u.scheduler=o?()=>o(y,!1):y,p=e=>zn(e,!1,u),f=u.onStop=()=>{let e=Ln.get(u);if(e){if(c)c(e,4);else for(let t of e)t();Ln.delete(u)}},t?r?y(!0):v=u.run():o?o(y.bind(null,!0),!0):u.run(),_.pause=u.pause.bind(u),_.resume=u.resume.bind(u),_.stop=_,_}function Vn(e,t=1/0,n){if(t<=0||!N(e)||e.__v_skip||(n||=new Map,(n.get(e)||0)>=t))return e;if(n.set(e,t),t--,z(e))Vn(e.value,t,n);else if(A(e))for(let r=0;r<e.length;r++)Vn(e[r],t,n);else if(be(e)||ye(e))e.forEach(e=>{Vn(e,t,n)});else if(De(e)){for(let r in e)Vn(e[r],t,n);for(let r of Object.getOwnPropertySymbols(e))Object.prototype.propertyIsEnumerable.call(e,r)&&Vn(e[r],t,n)}return e}function Hn(e,t,n,r){try{return r?e(...r):e()}catch(e){Wn(e,t,n)}}function Un(e,t,n,r){if(j(e)){let i=Hn(e,t,n,r);return i&&Ce(i)&&i.catch(e=>{Wn(e,t,n)}),i}if(A(e)){let i=[];for(let a=0;a<e.length;a++)i.push(Un(e[a],t,n,r));return i}}function Wn(e,t,n,r=!0){let i=t?t.vnode:null,{errorHandler:a,throwUnhandledErrorInProduction:o}=t&&t.appContext.config||D;if(t){let r=t.parent,i=t.proxy,o=`https://vuejs.org/error-reference/#runtime-${n}`;for(;r;){let t=r.ec;if(t){for(let n=0;n<t.length;n++)if(t[n](e,i,o)===!1)return}r=r.parent}if(a){Tt(),Hn(a,null,10,[e,i,o]),Et();return}}Gn(e,n,i,r,o)}function Gn(e,t,n,r=!0,i=!1){if(i)throw e;console.error(e)}var Kn=[],qn=-1,Jn=[],Yn=null,Xn=0,Zn=Promise.resolve(),Qn=null;function $n(e){let t=Qn||Zn;return e?t.then(this?e.bind(this):e):t}function er(e){let t=qn+1,n=Kn.length;for(;t<n;){let r=t+n>>>1,i=Kn[r],a=or(i);a<e||a===e&&i.flags&2?t=r+1:n=r}return t}function tr(e){if(!(e.flags&1)){let t=or(e),n=Kn[Kn.length-1];!n||!(e.flags&2)&&t>=or(n)?Kn.push(e):Kn.splice(er(t),0,e),e.flags|=1,nr()}}function nr(){Qn||=Zn.then(sr)}function rr(e){if(!A(e))Yn&&e.id===-1?Yn.splice(Xn+1,0,e):e.flags&1||(Jn.push(e),e.flags|=1);else for(let t=0;t<e.length;t++)Jn.push(e[t]);nr()}function ir(e,t,n=qn+1){for(;n<Kn.length;n++){let t=Kn[n];if(t&&t.flags&2){if(e&&t.id!==e.uid)continue;Kn.splice(n,1),n--,t.flags&4&&(t.flags&=-2),t(),t.flags&4||(t.flags&=-2)}}}function ar(e){if(Jn.length){let e=[...new Set(Jn)].sort((e,t)=>or(e)-or(t));if(Jn.length=0,Yn){for(let t=0;t<e.length;t++)Yn.push(e[t]);return}for(Yn=e,Xn=0;Xn<Yn.length;Xn++){let e=Yn[Xn];e.flags&4&&(e.flags&=-2),e.flags&8||e(),e.flags&=-2}Yn=null,Xn=0}}var or=e=>e.id==null?e.flags&2?-1:1/0:e.id;function sr(e){try{for(qn=0;qn<Kn.length;qn++){let e=Kn[qn];e&&!(e.flags&8)&&(e.flags&4&&(e.flags&=-2),Hn(e,e.i,e.i?15:14),e.flags&4||(e.flags&=-2))}}finally{for(;qn<Kn.length;qn++){let e=Kn[qn];e&&(e.flags&=-2)}qn=-1,Kn.length=0,ar(e),Qn=null,(Kn.length||Jn.length)&&sr(e)}}var cr=null,lr=null;function ur(e){let t=cr;return cr=e,lr=e&&e.type.__scopeId||null,t}function V(e,t=cr,n){if(!t||e._n)return e;let r=(...n)=>{r._d&&io(-1);let i=ur(t),a=eo.length,o;try{o=e(...n)}finally{for(let e=eo.length;e>a;e--)no();ur(i),r._d&&io(1)}return o};return r._n=!0,r._c=!0,r._d=!0,r}function dr(e,t,n,r){let i=e.dirs,a=t&&t.dirs;for(let o=0;o<i.length;o++){let s=i[o];a&&(s.oldValue=a[o].value);let c=s.dir[r];c&&(Tt(),Un(c,n,8,[e.el,s,e,t]),Et())}}function fr(e,t){if(Z){let n=Z.provides,r=Z.parent&&Z.parent.provides;r===n&&(n=Z.provides=Object.create(r)),n[e]=t}}function pr(e,t,n=!1){let r=To();if(r||ca){let i=ca?ca._context.provides:r?r.parent==null||r.ce?r.vnode.appContext&&r.vnode.appContext.provides:r.parent.provides:void 0;if(i&&e in i)return i[e];if(arguments.length>1)return n&&j(t)?t.call(r&&r.proxy):t}}var mr=Symbol.for(`v-scx`),hr=()=>pr(mr);function gr(e,t,n){return _r(e,t,n)}function _r(e,t,n=D){let{immediate:r,deep:i,flush:a,once:o}=n,s=O({},n),c=t&&r||!t&&a!==`post`,l;if(jo){if(a===`sync`){let e=hr();l=e.__watcherHandles||=[]}else if(!c){let e=()=>{};return e.stop=pe,e.resume=pe,e.pause=pe,e}}let u=Z;s.call=(e,t,n)=>Un(e,u,t,n);let d=!1;a===`post`?s.scheduler=e=>{U(e,u&&u.suspense)}:a!==`sync`&&(d=!0,s.scheduler=(e,t)=>{t?e():tr(e)}),s.augmentJob=e=>{t&&(e.flags|=4),d&&(e.flags|=2,u&&(e.id=u.uid,e.i=u))};let f=Bn(e,t,s);return jo&&(l?l.push(f):c&&f()),f}function vr(e,t,n){let r=this.proxy,i=M(e)?e.includes(`.`)?yr(r,e):()=>r[e]:e.bind(r,r),a;j(t)?a=t:(a=t.handler,n=t);let o=Oo(this),s=_r(i,a.bind(r),n);return o(),s}function yr(e,t){let n=t.split(`.`);return()=>{let t=e;for(let e=0;e<n.length&&t;e++)t=t[n[e]];return t}}var br=new WeakMap,xr=Symbol(`_vte`),Sr=e=>e.__isTeleport,Cr=e=>e&&(e.disabled||e.disabled===``),wr=e=>e&&(e.defer||e.defer===``),Tr=e=>typeof SVGElement<`u`&&e instanceof SVGElement,Er=e=>typeof MathMLElement==`function`&&e instanceof MathMLElement,Dr=(e,t)=>{let n=e&&e.to;return M(n)?t?t(n):null:n},Or={name:`Teleport`,__isTeleport:!0,process(e,t,n,r,i,a,o,s,c,l){let{mc:u,pc:d,pbc:f,o:{insert:p,querySelector:m,createText:h,createComment:g,parentNode:_}}=l,v=Cr(t.props),{dynamicChildren:y}=t,b=(e,t,n)=>{e.shapeFlag&16&&u(e.children,t,n,i,a,o,s,c)},x=(e=t)=>{let n=Cr(e.props),r=e.target=Dr(e.props,m),a=Nr(r,e,h,p);r&&(o!==`svg`&&Tr(r)?o=`svg`:o!==`mathml`&&Er(r)&&(o=`mathml`),i&&i.isCE&&(i.ce._teleportTargets||(i.ce._teleportTargets=new Set)).add(r),n||(b(e,r,a),Mr(e,!1)))},S=e=>{let t=()=>{if(br.get(e)===t){if(br.delete(e),Cr(e.props)){let t=_(e.el)||n;b(e,t,e.anchor),Mr(e,!0)}x(e)}};br.set(e,t),U(t,a)};if(e==null){let e=t.el=h(``),i=t.anchor=h(``);if(p(e,n,r),p(i,n,r),wr(t.props)||a&&a.pendingBranch){S(t);return}v&&(b(t,n,i),Mr(t,!0)),x()}else{t.el=e.el;let r=t.anchor=e.anchor,u=br.get(e);if(u){u.flags|=8,br.delete(e),S(t);return}t.targetStart=e.targetStart;let p=t.target=e.target,h=t.targetAnchor=e.targetAnchor,g=Cr(e.props),_=g?n:p,b=g?r:h;if(o===`svg`||Tr(p)?o=`svg`:(o===`mathml`||Er(p))&&(o=`mathml`),y?(f(e.dynamicChildren,y,_,i,a,o,s),Ga(e,t,!0)):c||d(e,t,_,b,i,a,o,s,!1),v)g?t.props&&e.props&&t.props.to!==e.props.to&&(t.props.to=e.props.to):kr(t,n,r,l,1);else if((t.props&&t.props.to)!==(e.props&&e.props.to)){let e=Dr(t.props,m);e&&(t.target=e,kr(t,e,null,l,0))}else g&&kr(t,p,h,l,1);Mr(t,v)}},remove(e,t,n,{um:r,o:{remove:i}},a){let{shapeFlag:o,children:s,anchor:c,targetStart:l,targetAnchor:u,target:d,props:f}=e,p=Cr(f),m=a||!p,h=br.get(e);if(h&&(h.flags|=8,br.delete(e)),d&&(i(l),i(u)),a&&i(c),!h&&(p||d)&&o&16)for(let e=0;e<s.length;e++){let i=s[e];r(i,t,n,m,!!i.dynamicChildren)}},move:kr,hydrate:Ar};function kr(e,t,n,{o:{insert:r},m:i},a=2){a===0&&r(e.targetAnchor,t,n);let{el:o,anchor:s,shapeFlag:c,children:l,props:u}=e,d=a===2;if(d&&r(o,t,n),!br.has(e)&&(!d||Cr(u))&&c&16)for(let e=0;e<l.length;e++)i(l[e],t,n,2);d&&r(s,t,n)}function Ar(e,t,n,r,i,a,{o:{nextSibling:o,parentNode:s,querySelector:c,insert:l,createText:u}},d){function f(e,n){let r=n;for(;r;){if(r&&r.nodeType===8){if(r.data===`teleport start anchor`)t.targetStart=r;else if(r.data===`teleport anchor`){t.targetAnchor=r,e._lpa=t.targetAnchor&&o(t.targetAnchor);break}}r=o(r)}}function p(e,t){t.anchor=d(o(e),t,s(e),n,r,i,a)}let m=t.target=Dr(t.props,c),h=Cr(t.props);if(m){let c=m._lpa||m.firstChild;t.shapeFlag&16&&(h?(p(e,t),f(m,c),t.targetAnchor||Nr(m,t,u,l,s(e)===m?e:null)):(t.anchor=o(e),f(m,c),t.targetAnchor||Nr(m,t,u,l),d(c&&o(c),t,m,n,r,i,a))),Mr(t,h)}else h&&t.shapeFlag&16&&(p(e,t),t.targetStart=e,t.targetAnchor=o(e));return t.anchor&&o(t.anchor)}var jr=Or;function Mr(e,t){let n=e.ctx;if(n&&n.ut){let r,i;for(t?(r=e.el,i=e.anchor):(r=e.targetStart,i=e.targetAnchor);r&&r!==i;)r.nodeType===1&&r.setAttribute(`data-v-owner`,n.uid),r=r.nextSibling;n.ut()}}function Nr(e,t,n,r,i=null){let a=t.targetStart=n(``),o=t.targetAnchor=n(``);return a[xr]=o,e&&(r(a,e,i),r(o,e,i)),o}var Pr=Symbol(`_leaveCb`),Fr=Symbol(`_enterCb`);function Ir(){let e={isMounted:!1,isLeaving:!1,isUnmounting:!1,leavingVNodes:new Map};return Di(()=>{e.isMounted=!0}),Ai(()=>{e.isUnmounting=!0}),e}var Lr=[Function,Array],Rr={mode:String,appear:Boolean,persisted:Boolean,onBeforeEnter:Lr,onEnter:Lr,onAfterEnter:Lr,onEnterCancelled:Lr,onBeforeLeave:Lr,onLeave:Lr,onAfterLeave:Lr,onLeaveCancelled:Lr,onBeforeAppear:Lr,onAppear:Lr,onAfterAppear:Lr,onAppearCancelled:Lr},zr=e=>{let t=e.subTree;return t.component?zr(t.component):t},Br={name:`BaseTransition`,props:Rr,setup(e,{slots:t}){let n=To(),r=Ir();return()=>{let i=t.default&&Jr(t.default(),!0),a=i&&i.length?Vr(i):n.subTree?go():void 0;if(!a)return;let o=R(e),{mode:s}=o;if(r.isLeaving)return Gr(a);let c=Kr(a);if(!c)return Gr(a);let l=Wr(c,o,r,n,e=>l=e);c.type!==G&&qr(c,l);let u=n.subTree&&Kr(n.subTree);if(u&&u.type!==G&&!co(u,c)&&zr(n).type!==G){let e=Wr(u,o,r,n);if(qr(u,e),s===`out-in`&&c.type!==G)return r.isLeaving=!0,e.afterLeave=()=>{r.isLeaving=!1,n.job.flags&8||n.update(),delete e.afterLeave,u=void 0},Gr(a);s===`in-out`&&c.type!==G?e.delayLeave=(e,t,n)=>{let i=Ur(r,u);i[String(u.key)]=u,e[Pr]=()=>{t(),e[Pr]=void 0,delete l.delayedLeave,u=void 0},l.delayedLeave=()=>{n(),delete l.delayedLeave,u=void 0}}:u=void 0}else u&&=void 0;return a}}};function Vr(e){let t=e[0];if(e.length>1){for(let n of e)if(n.type!==G){t=n;break}}return t}var Hr=Br;function Ur(e,t){let{leavingVNodes:n}=e,r=n.get(t.type);return r||(r=Object.create(null),n.set(t.type,r)),r}function Wr(e,t,n,r,i){let{appear:a,mode:o,persisted:s=!1,onBeforeEnter:c,onEnter:l,onAfterEnter:u,onEnterCancelled:d,onBeforeLeave:f,onLeave:p,onAfterLeave:m,onLeaveCancelled:h,onBeforeAppear:g,onAppear:_,onAfterAppear:v,onAppearCancelled:y}=t,b=String(e.key),x=Ur(n,e),S=(e,t)=>{e&&Un(e,r,9,t)},ee=(e,t)=>{let n=t[1];S(e,t),A(e)?e.every(e=>e.length<=1)&&n():e.length<=1&&n()},C={mode:o,persisted:s,beforeEnter(t){let r=c;if(!n.isMounted){if(a)r=g||c;else return}t[Pr]&&t[Pr](!0);let i=x[b];i&&co(e,i)&&i.el[Pr]&&i.el[Pr](),S(r,[t])},enter(t){if(x[b]===e)return;let r=l,i=u,o=d;if(!n.isMounted){if(a)r=_||l,i=v||u,o=y||d;else return}let s=!1;t[Fr]=e=>{s||(s=!0,S(e?o:i,[t]),C.delayedLeave&&C.delayedLeave(),t[Fr]=void 0)};let c=t[Fr].bind(null,!1);r?ee(r,[t,c]):c()},leave(t,r){let i=String(e.key);if(t[Fr]&&t[Fr](!0),n.isUnmounting)return r();S(f,[t]);let a=!1;t[Pr]=n=>{a||(a=!0,r(),S(n?h:m,[t]),t[Pr]=void 0,x[i]===e&&delete x[i])};let o=t[Pr].bind(null,!1);x[i]=e,p?ee(p,[t,o]):o()},clone(e){let a=Wr(e,t,n,r,i);return i&&i(a),a}};return C}function Gr(e){if(yi(e))return e=mo(e),e.children=null,e}function Kr(e){if(!yi(e))return Sr(e.type)&&e.children?Vr(e.children):e;if(e.component)return e.component.subTree;let{shapeFlag:t,children:n}=e;if(n){if(t&16)return n[0];if(t&32&&j(n.default))return n.default()}}function qr(e,t){if(e.shapeFlag&6&&e.component){e.transition=t;let n=e.component.subTree;qr(Sr(n.type)&&Kr(n)||n,t)}else e.shapeFlag&128?(e.ssContent.transition=t.clone(e.ssContent),e.ssFallback.transition=t.clone(e.ssFallback)):e.transition=t}function Jr(e,t=!1,n){let r=[],i=0;for(let a=0;a<e.length;a++){let o=e[a],s=n==null?o.key:String(n)+String(o.key==null?a:o.key);o.type===W?(o.patchFlag&128&&i++,r=r.concat(Jr(o.children,t,s))):(t||o.type!==G)&&r.push(s==null?o:mo(o,{key:s}))}if(i>1)for(let e=0;e<r.length;e++)r[e].patchFlag=-2;return r}function Yr(e,t){return j(e)?O({name:e.name},t,{setup:e}):e}function Xr(){let e=To();return e?(e.appContext.config.idPrefix||`v`)+`-`+e.ids[0]+e.ids[1]++:``}function Zr(e){e.ids=[e.ids[0]+e.ids[2]+++`-`,0,0]}function Qr(e,t){let n;return!!((n=Object.getOwnPropertyDescriptor(e,t))&&!n.configurable)}var $r=new WeakMap;function ei(e,t,n,r,i=!1){if(A(e)){e.forEach((e,a)=>ei(e,t&&(A(t)?t[a]:t),n,r,i));return}if(vi(r)&&!i){r.shapeFlag&512&&r.type.__asyncResolved&&r.component.subTree.component&&ei(e,t,n,r.component.subTree);return}let a=r.shapeFlag&4?Ro(r.component):r.el,o=i?null:a,{i:s,r:c}=e,l=t&&t.r,u=s.refs===D?s.refs={}:s.refs,d=s.setupState,f=R(d),p=d===D?me:e=>!Qr(u,e)&&k(f,e),m=(e,t)=>!(t&&Qr(u,t));if(l!=null&&l!==c){if(ti(t),M(l))u[l]=null,p(l)&&(d[l]=null);else if(z(l)){let e=t;m(l,e.k)&&(l.value=null),e.k&&(u[e.k]=null)}}if(j(c))Hn(c,s,12,[o,u]);else{let t=M(c),r=z(c);if(t||r){let s=()=>{if(e.f){let n=t?p(c)?d[c]:u[c]:m(c)||!e.k?c.value:u[e.k];if(i)A(n)&&_e(n,a);else if(A(n))n.includes(a)||n.push(a);else if(t)u[c]=[a],p(c)&&(d[c]=u[c]);else{let t=[a];m(c,e.k)&&(c.value=t),e.k&&(u[e.k]=t)}}else t?(u[c]=o,p(c)&&(d[c]=o)):r&&(m(c,e.k)&&(c.value=o),e.k&&(u[e.k]=o))};if(o){let t=()=>{s(),$r.delete(e)};t.id=-1,$r.set(e,t),U(t,n)}else ti(e),s()}}}function ti(e){let t=$r.get(e);t&&(t.flags|=8,$r.delete(e))}var ni=!1,ri=()=>{ni||=(console.error(`Hydration completed but contains mismatches.`),!0)},ii=e=>e.namespaceURI.includes(`svg`)&&e.tagName!==`foreignObject`,ai=e=>e.namespaceURI.includes(`MathML`),oi=e=>{if(e.nodeType===1){if(ii(e))return`svg`;if(ai(e))return`mathml`}},si=e=>e.nodeType===8;function ci(e){let{mt:t,p:n,o:{patchProp:r,createText:i,nextSibling:a,parentNode:o,remove:s,insert:c,createComment:l}}=e,u=(e,t)=>{t.hasChildNodes()?(d(t.firstChild,e,null,null,null),ar(),t._vnode=e):(n(null,e,t),ar(),t._vnode=e)},d=(n,r,s,l,u,y=!1)=>{y||=!!r.dynamicChildren;let b=si(n)&&n.data===`[`,x=()=>h(n,r,s,l,u,b),{type:S,ref:ee,shapeFlag:C,patchFlag:te}=r,w=n.nodeType;r.el=n,te===-2&&(y=!1,r.dynamicChildren=null);let T=null;switch(S){case Qa:w===3?(n.data!==r.children&&(ri(),n.data=r.children),T=a(n)):r.children===``?(c(r.el=i(``),o(n),n),T=n):T=x();break;case G:v(n)?(T=a(n),_(r.el=n.content.firstChild,n,s)):T=w!==8||b?x():a(n);break;case $a:if(b&&(n=a(n),w=n.nodeType),w===1||w===3){T=n;let e=!r.children.length;for(let t=0;t<r.staticCount;t++)e&&(r.children+=T.nodeType===1?T.outerHTML:T.data),t===r.staticCount-1&&(r.anchor=T),T=a(T);return b?a(T):T}x();break;case W:T=b?m(n,r,s,l,u,y):x();break;default:if(C&1)T=(w!==1||r.type.toLowerCase()!==n.tagName.toLowerCase())&&!v(n)?x():f(n,r,s,l,u,y);else if(C&6){r.slotScopeIds=u;let e=o(n);if(T=b?g(n):si(n)&&n.data===`teleport start`?g(n,n.data,`teleport end`):a(n),t(r,e,null,s,l,oi(e),y),(vi(r)||r.component.asyncDep)&&!r.component.subTree){let t;b?(t=Y($a),t.anchor=T?T.previousSibling:e.lastChild):t=n.nodeType===3?X(``):Y(n.nodeType===8?G:`div`),t.el=n,r.component.subTree=t}}else C&64?T=w===8?r.type.hydrate(n,r,s,l,u,y,e,p):x():C&128&&(T=r.type.hydrate(n,r,s,l,oi(o(n)),u,y,e,d))}return ee!=null&&ei(ee,null,l,r),T},f=(e,t,n,i,a,o)=>{o||=!!t.dynamicChildren;let{type:c,dynamicProps:l,props:u,patchFlag:d,shapeFlag:f,dirs:m,transition:h}=t,g=c===`input`||c===`option`,y=!!l;if(g||y||d!==-1){m&&dr(t,null,n,`created`);let c=!1;if(v(e)){c=Wa(null,h)&&n&&n.vnode.props&&n.vnode.props.appear;let r=e.content.firstChild;if(c){let e=r.getAttribute(`class`);e&&(r.$cls=e),h.beforeEnter(r)}_(r,e,n),t.el=e=r}if(f&16&&!(u&&(u.innerHTML||u.textContent))){let r=p(e.firstChild,t,e,n,i,a,o);for(r&&!pi(e,1)&&ri();r;){let e=r;r=r.nextSibling,s(e)}}else if(f&8){let n=t.children;n[0]===`
`&&(e.tagName===`PRE`||e.tagName===`TEXTAREA`)&&(n=n.slice(1));let{textContent:r}=e;r!==n&&r!==n.replace(/\r\n|\r/g,`
`)&&(pi(e,0)||ri(),e.textContent=t.children)}if(u){if(g||y||!o||d&48){let t=e.tagName.includes(`-`),i=e.namespaceURI.includes(`svg`)?`svg`:e.namespaceURI.includes(`MathML`)?`mathml`:void 0;for(let a in u)if(g&&(a.endsWith(`value`)||a===`indeterminate`)||he(a)&&!ke(a)||a[0]===`.`||t&&!ke(a)||l&&l.includes(a)){if(ui(e,a,u[a]))continue;r(e,a,null,u[a],i,n)}}else if(u.onClick)r(e,`onClick`,null,u.onClick,void 0,n);else if(d&4&&xn(u.style))for(let e in u.style)u.style[e]}let b;(b=u&&u.onVnodeBeforeMount)&&xo(b,n,t),m&&dr(t,null,n,`beforeMount`),((b=u&&u.onVnodeMounted)||m||c)&&Za(()=>{b&&xo(b,n,t),c&&h.enter(e),m&&dr(t,null,n,`mounted`)},i)}return e.nextSibling},p=(e,t,r,o,s,l,u)=>{u||=!!t.dynamicChildren;let f=t.children,p=f.length,m=!1;for(let t=0;t<p;t++){let h=u?f[t]:f[t]=_o(f[t]),g=h.type===Qa;e?(g&&!u&&t+1<p&&_o(f[t+1]).type===Qa&&(c(i(e.data.slice(h.children.length)),r,a(e)),e.data=h.children),e=d(e,h,o,s,l,u)):g&&!h.children?c(h.el=i(``),r):(m||(m=!0,pi(r,1)||ri()),n(null,h,r,null,o,s,oi(r),l))}return e},m=(e,t,n,r,i,s)=>{let{slotScopeIds:u}=t;u&&(i=i?i.concat(u):u);let d=o(e),f=p(a(e),t,d,n,r,i,s);return f&&si(f)&&f.data===`]`?a(t.anchor=f):(ri(),c(t.anchor=l(`]`),d,f),f)},h=(e,t,r,i,c,l)=>{if(hi(e,t)||ri(),t.el=null,l){let t=g(e);for(;;){let n=a(e);if(n&&n!==t)s(n);else break}}let u=a(e),d=o(e);return s(e),n(null,t,d,u,r,i,oi(d),c),r&&(r.vnode.el=t.el,ba(r,t.el)),u},g=(e,t=`[`,n=`]`)=>{let r=0;for(;e;)if(e=a(e),e&&si(e)&&(e.data===t&&r++,e.data===n)){if(r===0)return a(e);r--}return e},_=(e,t,n)=>{let r=t.parentNode;r&&r.replaceChild(e,t);let i=n;for(;i;)i.vnode.el===t&&(i.vnode.el=i.subTree.el=e),i=i.parent},v=e=>e.nodeType===1&&e.tagName===`TEMPLATE`;return[u,d]}var li=new Set([`src`,`srcset`,`href`,`poster`]);function ui(e,t,n){return li.has(t)?e.getAttribute(t)===(n==null?null:`${n}`):!1}var di=`data-allow-mismatch`,fi={0:`text`,1:`children`,2:`class`,3:`style`,4:`attribute`};function pi(e,t){if(t===0||t===1)for(;e&&!e.hasAttribute(di);)e=e.parentElement;return mi(e&&e.getAttribute(di),t)}function mi(e,t){if(e==null)return!1;if(e===``)return!0;{let n=e.split(`,`);return t===0&&n.includes(`children`)?!0:n.includes(fi[t])}}function hi(e,t){return pi(e.parentElement,1)||gi(e)||_i(t)}function gi(e){return e.nodeType===1&&mi(e.getAttribute(di),1)}function _i({props:e}){let t=e&&e[di];return typeof t==`string`&&mi(t,1)}Ue().requestIdleCallback,Ue().cancelIdleCallback;var vi=e=>!!e.type.__asyncLoader,yi=e=>e.type.__isKeepAlive;function bi(e,t){Si(e,`a`,t)}function xi(e,t){Si(e,`da`,t)}function Si(e,t,n=Z){let r=e.__wdc||=()=>{let t=n;for(;t;){if(t.isDeactivated)return;t=t.parent}return e()};if(wi(t,r,n),n){let e=n.parent;for(;e&&e.parent;)yi(e.parent.vnode)&&Ci(r,t,n,e),e=e.parent}}function Ci(e,t,n,r){let i=wi(t,e,r,!0);ji(()=>{_e(r[t],i)},n)}function wi(e,t,n=Z,r=!1){if(n){let i=n[e]||(n[e]=[]),a=t.__weh||=(...r)=>{Tt();let i=Oo(n),a=Un(t,n,e,r);return i(),Et(),a};return r?i.unshift(a):i.push(a),a}}var Ti=e=>(t,n=Z)=>{(!jo||e===`sp`)&&wi(e,(...e)=>t(...e),n)},Ei=Ti(`bm`),Di=Ti(`m`),Oi=Ti(`bu`),ki=Ti(`u`),Ai=Ti(`bum`),ji=Ti(`um`),Mi=Ti(`sp`),Ni=Ti(`rtg`),Pi=Ti(`rtc`);function Fi(e,t=Z){wi(`ec`,e,t)}var Ii=Symbol.for(`v-ndc`);function Li(e,t,n,r){let i,a=n&&n[r],o=A(e);if(o||M(e)){let n=o&&xn(e),r=!1,s=!1;n&&(r=!Cn(e),s=Sn(e),e=Rt(e)),i=Array(e.length);for(let n=0,o=e.length;n<o;n++)i[n]=t(r?s?Dn(En(e[n])):En(e[n]):e[n],n,void 0,a&&a[n])}else if(typeof e==`number`){i=Array(e);for(let n=0;n<e;n++)i[n]=t(n+1,n,void 0,a&&a[n])}else if(N(e)){if(e[Symbol.iterator])i=Array.from(e,(e,n)=>t(e,n,void 0,a&&a[n]));else{let n=Object.keys(e);i=Array(n.length);for(let r=0,o=n.length;r<o;r++){let o=n[r];i[r]=t(e[o],o,r,a&&a[r])}}}else i=[];return n&&(n[r]=i),i}function Ri(e,t,n,r,i,a){if(n??={},cr.ce||cr.parent&&vi(cr.parent)&&cr.parent.ce){let e=a!=null&&n.key==null?O({},n,{key:a}):n,i=Object.keys(e).length>0;return t!=="default"&&(e.name=t),K(),oo(W,null,[Y(`slot`,e,r&&r())],i?-2:64)}let o=e[t];o&&o._c&&(o._d=!1);let s=eo.length;K();let c;try{let i=o&&zi(o(n)),s=n.key||a||i&&i.key;c=oo(W,{key:(s&&!Se(s)?s:`_${t}`)+(!i&&r?`_fb`:``)},i||(r?r():[]),i&&e._===1?64:-2)}catch(e){for(let e=eo.length;e>s;e--)no();throw e}finally{o&&o._c&&(o._d=!0)}return!i&&c.scopeId&&(c.slotScopeIds=[c.scopeId+`-s`]),c}function zi(e){return e.some(e=>!so(e)||!(e.type===G||e.type===W&&!zi(e.children)))?e:null}var Bi=e=>e?Ao(e)?Ro(e):Bi(e.parent):null,Vi=O(Object.create(null),{$:e=>e,$el:e=>e.vnode.el,$data:e=>e.data,$props:e=>e.props,$attrs:e=>e.attrs,$slots:e=>e.slots,$refs:e=>e.refs,$parent:e=>Bi(e.parent),$root:e=>Bi(e.root),$host:e=>e.ce,$emit:e=>e.emit,$options:e=>Xi(e),$forceUpdate:e=>e.f||=()=>{tr(e.update)},$nextTick:e=>e.n||=$n.bind(e.proxy),$watch:e=>vr.bind(e)}),Hi=(e,t)=>e!==D&&!e.__isScriptSetup&&k(e,t),Ui={get({_:e},t){if(t===`__v_skip`)return!0;let{ctx:n,setupState:r,data:i,props:a,accessCache:o,type:s,appContext:c}=e;if(t[0]!==`$`){let e=o[t];if(e!==void 0)switch(e){case 1:return r[t];case 2:return i[t];case 4:return n[t];case 3:return a[t]}else if(Hi(r,t))return o[t]=1,r[t];else if(i!==D&&k(i,t))return o[t]=2,i[t];else if(k(a,t))return o[t]=3,a[t];else if(n!==D&&k(n,t))return o[t]=4,n[t];else Gi&&(o[t]=0)}let l=Vi[t],u,d;if(l)return t===`$attrs`&&L(e.attrs,`get`,``),l(e);if((u=s.__cssModules)&&(u=u[t]))return u;if(n!==D&&k(n,t))return o[t]=4,n[t];if(d=c.config.globalProperties,k(d,t))return d[t]},set({_:e},t,n){let{data:r,setupState:i,ctx:a}=e;return Hi(i,t)?(i[t]=n,!0):r!==D&&k(r,t)?(r[t]=n,!0):k(e.props,t)||t[0]===`$`&&t.slice(1)in e?!1:(a[t]=n,!0)},has({_:{data:e,setupState:t,accessCache:n,ctx:r,appContext:i,props:a,type:o}},s){let c;return!!(n[s]||e!==D&&s[0]!==`$`&&k(e,s)||Hi(t,s)||k(a,s)||k(r,s)||k(Vi,s)||k(i.config.globalProperties,s)||(c=o.__cssModules)&&c[s])},defineProperty(e,t,n){return n.get==null?k(n,`value`)&&this.set(e,t,n.value,null):e._.accessCache[t]=0,Reflect.defineProperty(e,t,n)}};function Wi(e){return A(e)?e.reduce((e,t)=>(e[t]=null,e),{}):e}var Gi=!0;function Ki(e){let t=Xi(e),n=e.proxy,r=e.ctx;Gi=!1,t.beforeCreate&&Ji(t.beforeCreate,e,`bc`);let{data:i,computed:a,methods:o,watch:s,provide:c,inject:l,created:u,beforeMount:d,mounted:f,beforeUpdate:p,updated:m,activated:h,deactivated:g,beforeDestroy:_,beforeUnmount:v,destroyed:y,unmounted:b,render:x,renderTracked:S,renderTriggered:ee,errorCaptured:C,serverPrefetch:te,expose:w,inheritAttrs:T,components:ne,directives:re,filters:ie}=t;if(l&&qi(l,r,null),o)for(let e in o){let t=o[e];j(t)&&(r[e]=t.bind(n))}if(i){let t=i.call(n,n);N(t)&&(e.data=_n(t))}if(Gi=!0,a)for(let e in a){let t=a[e],i=Bo({get:j(t)?t.bind(n,n):j(t.get)?t.get.bind(n,n):pe,set:!j(t)&&j(t.set)?t.set.bind(n):pe});Object.defineProperty(r,e,{enumerable:!0,configurable:!0,get:()=>i.value,set:e=>i.value=e})}if(s)for(let e in s)Yi(s[e],r,n,e);if(c){let e=j(c)?c.call(n):c;Reflect.ownKeys(e).forEach(t=>{fr(t,e[t])})}u&&Ji(u,e,`c`);function E(e,t){A(t)?t.forEach(t=>e(t.bind(n))):t&&e(t.bind(n))}if(E(Ei,d),E(Di,f),E(Oi,p),E(ki,m),E(bi,h),E(xi,g),E(Fi,C),E(Pi,S),E(Ni,ee),E(Ai,v),E(ji,b),E(Mi,te),A(w)){if(w.length){let t=e.exposed||={};w.forEach(e=>{Object.defineProperty(t,e,{get:()=>n[e],set:t=>n[e]=t,enumerable:!0})})}else e.exposed||={}}x&&e.render===pe&&(e.render=x),T!=null&&(e.inheritAttrs=T),ne&&(e.components=ne),re&&(e.directives=re),te&&Zr(e)}function qi(e,t,n=pe){A(e)&&(e=ta(e));for(let n in e){let r=e[n],i;i=N(r)?`default`in r?pr(r.from||n,r.default,!0):pr(r.from||n):pr(r),z(i)?Object.defineProperty(t,n,{enumerable:!0,configurable:!0,get:()=>i.value,set:e=>i.value=e}):t[n]=i}}function Ji(e,t,n){Un(A(e)?e.map(e=>e.bind(t.proxy)):e.bind(t.proxy),t,n)}function Yi(e,t,n,r){let i=r.includes(`.`)?yr(n,r):()=>n[r];if(M(e)){let n=t[e];j(n)&&gr(i,n)}else if(j(e))gr(i,e.bind(n));else if(N(e)){if(A(e))e.forEach(e=>Yi(e,t,n,r));else{let r=j(e.handler)?e.handler.bind(n):t[e.handler];j(r)&&gr(i,r,e)}}}function Xi(e){let t=e.type,{mixins:n,extends:r}=t,{mixins:i,optionsCache:a,config:{optionMergeStrategies:o}}=e.appContext,s=a.get(t),c;return s?c=s:!i.length&&!n&&!r?c=t:(c={},i.length&&i.forEach(e=>Zi(c,e,o,!0)),Zi(c,t,o)),N(t)&&a.set(t,c),c}function Zi(e,t,n,r=!1){let{mixins:i,extends:a}=t;a&&Zi(e,a,n,!0),i&&i.forEach(t=>Zi(e,t,n,!0));for(let i in t)if(!(r&&i===`expose`)){let r=Qi[i]||n&&n[i];e[i]=r?r(e[i],t[i]):t[i]}return e}var Qi={data:$i,props:ra,emits:ra,methods:na,computed:na,beforeCreate:H,created:H,beforeMount:H,mounted:H,beforeUpdate:H,updated:H,beforeDestroy:H,beforeUnmount:H,destroyed:H,unmounted:H,activated:H,deactivated:H,errorCaptured:H,serverPrefetch:H,components:na,directives:na,watch:ia,provide:$i,inject:ea};function $i(e,t){return t?e?function(){return O(j(e)?e.call(this,this):e,j(t)?t.call(this,this):t)}:t:e}function ea(e,t){return na(ta(e),ta(t))}function ta(e){if(A(e)){let t={};for(let n=0;n<e.length;n++)t[e[n]]=e[n];return t}return e}function H(e,t){return e?[...new Set([].concat(e,t))]:t}function na(e,t){return e?O(Object.create(null),e,t):t}function ra(e,t){return e?A(e)&&A(t)?[...new Set([...e,...t])]:O(Object.create(null),Wi(e),Wi(t??{})):t}function ia(e,t){if(!e)return t;if(!t)return e;let n=O(Object.create(null),e);for(let r in t)n[r]=H(e[r],t[r]);return n}function aa(){return{app:null,config:{isNativeTag:me,performance:!1,globalProperties:{},optionMergeStrategies:{},errorHandler:void 0,warnHandler:void 0,compilerOptions:{}},mixins:[],components:{},directives:{},provides:Object.create(null),optionsCache:new WeakMap,propsCache:new WeakMap,emitsCache:new WeakMap}}var oa=0;function sa(e,t){return function(n,r=null){j(n)||(n=O({},n)),r!=null&&!N(r)&&(r=null);let i=aa(),a=new WeakSet,o=[],s=!1,c=i.app={_uid:oa++,_component:n,_props:r,_container:null,_context:i,_instance:null,version:Ho,get config(){return i.config},set config(e){},use(e,...t){return a.has(e)||(e&&j(e.install)?(a.add(e),e.install(c,...t)):j(e)&&(a.add(e),e(c,...t))),c},mixin(e){return i.mixins.includes(e)||i.mixins.push(e),c},component(e,t){return t?(i.components[e]=t,c):i.components[e]},directive(e,t){return t?(i.directives[e]=t,c):i.directives[e]},mount(a,o,l){if(!s){let u=c._ceVNode||Y(n,r);return u.appContext=i,l===!0?l=`svg`:l===!1&&(l=void 0),o&&t?t(u,a):e(u,a,l),s=!0,c._container=a,a.__vue_app__=c,Ro(u.component)}},onUnmount(e){o.push(e)},unmount(){s&&(Un(o,c._instance,16),e(null,c._container),delete c._container.__vue_app__)},provide(e,t){return i.provides[e]=t,c},runWithContext(e){let t=ca;ca=c;try{return e()}finally{ca=t}}};return c}}var ca=null,la=(e,t)=>t===`modelValue`||t===`model-value`?e.modelModifiers:e[`${t}Modifiers`]||e[`${Me(t)}Modifiers`]||e[`${Pe(t)}Modifiers`];function ua(e,t,...n){if(e.isUnmounted)return;let r=e.vnode.props||D,i=n,a=t.startsWith(`update:`),o=a&&la(r,t.slice(7));o&&(o.trim&&(i=n.map(e=>M(e)?e.trim():e)),o.number&&(i=i.map(Be)));let s,c=r[s=Ie(t)]||r[s=Ie(Me(t))];!c&&a&&(c=r[s=Ie(Pe(t))]),c&&Un(c,e,6,i);let l=r[s+`Once`];if(l){if(!e.emitted)e.emitted={};else if(e.emitted[s])return;e.emitted[s]=!0,Un(l,e,6,i)}}var da=new WeakMap;function fa(e,t,n=!1){let r=n?da:t.emitsCache,i=r.get(e);if(i!==void 0)return i;let a=e.emits,o={},s=!1;if(!j(e)){let r=e=>{let n=fa(e,t,!0);n&&(s=!0,O(o,n))};!n&&t.mixins.length&&t.mixins.forEach(r),e.extends&&r(e.extends),e.mixins&&e.mixins.forEach(r)}return!a&&!s?(N(e)&&r.set(e,null),null):(A(a)?a.forEach(e=>o[e]=null):O(o,a),N(e)&&r.set(e,o),o)}function pa(e,t){return!e||!he(t)?!1:(t=t.slice(2),t=t===`Once`?t:t.replace(/Once$/,``),k(e,t[0].toLowerCase()+t.slice(1))||k(e,Pe(t))||k(e,t))}function ma(e){let{type:t,vnode:n,proxy:r,withProxy:i,propsOptions:[a],slots:o,attrs:s,emit:c,render:l,renderCache:u,props:d,data:f,setupState:p,ctx:m,inheritAttrs:h}=e,g=ur(e),_,v;try{if(n.shapeFlag&4){let e=i||r,t=e;_=_o(l.call(t,e,u,d,p,f,m)),v=s}else{let e=t;_=_o(e.length>1?e(d,{attrs:s,slots:o,emit:c}):e(d,null)),v=t.props?s:ha(s)}}catch(t){eo.length=0,Wn(t,e,1),_=Y(G)}let y=_;if(v&&h!==!1){let e=Object.keys(v),{shapeFlag:t}=y;e.length&&t&7&&(a&&e.some(ge)&&(v=ga(v,a)),y=mo(y,v,!1,!0))}return n.dirs&&(y=mo(y,null,!1,!0),y.dirs=y.dirs?y.dirs.concat(n.dirs):n.dirs),n.transition&&qr(Sr(y.type)&&Kr(y)||y,n.transition),_=y,ur(g),_}var ha=e=>{let t;for(let n in e)(n===`class`||n===`style`||he(n))&&((t||={})[n]=e[n]);return t},ga=(e,t)=>{let n={};for(let r in e)(!ge(r)||!(r.slice(9)in t))&&(n[r]=e[r]);return n};function _a(e,t,n){let{props:r,children:i,component:a}=e,{props:o,children:s,patchFlag:c}=t,l=a.emitsOptions;if(t.dirs||t.transition)return!0;if(n&&c>=0){if(c&1024)return!0;if(c&16)return r?va(r,o,l):!!o;if(c&8){let e=t.dynamicProps;for(let t=0;t<e.length;t++){let n=e[t];if(ya(o,r,n)&&!pa(l,n))return!0}}}else return(i||s)&&(!s||!s.$stable)?!0:r===o?!1:r?!o||va(r,o,l):!!o;return!1}function va(e,t,n){let r=Object.keys(t);if(r.length!==Object.keys(e).length)return!0;for(let i=0;i<r.length;i++){let a=r[i];if(ya(t,e,a)&&!pa(n,a))return!0}return!1}function ya(e,t,n){let r=e[n],i=t[n];return n===`style`&&N(r)&&N(i)?!rt(r,i):r!==i}function ba({vnode:e,parent:t,suspense:n},r){for(;t;){let n=t.subTree;if(n.suspense&&n.suspense.activeBranch===e&&(n.suspense.vnode.el=n.el=r,e=n),n===e)(e=t.vnode).el=r,t=t.parent;else break}n&&n.activeBranch===e&&(n.vnode.el=r)}var xa={},Sa=()=>Object.create(xa),Ca=e=>Object.getPrototypeOf(e)===xa;function wa(e,t,n,r=!1){let i={},a=Sa();e.propsDefaults=Object.create(null),Ea(e,t,i,a);for(let t in e.propsOptions[0])t in i||(i[t]=void 0);e.props=n?r?i:vn(i):e.type.props?i:a,e.attrs=a}function Ta(e,t,n,r){let{props:i,attrs:a,vnode:{patchFlag:o}}=e,s=R(i),[c]=e.propsOptions,l=!1;if((r||o>0)&&!(o&16)){if(o&8){let n=e.vnode.dynamicProps;for(let r=0;r<n.length;r++){let o=n[r];if(pa(e.emitsOptions,o))continue;let u=t[o];if(c){if(k(a,o))u!==a[o]&&(a[o]=u,l=!0);else{let t=Me(o);i[t]=Da(c,s,t,u,e,!1)}}else u!==a[o]&&(a[o]=u,l=!0)}}}else{Ea(e,t,i,a)&&(l=!0);let r;for(let a in s)(!t||!k(t,a)&&((r=Pe(a))===a||!k(t,r)))&&(c?n&&(n[a]!==void 0||n[r]!==void 0)&&(i[a]=Da(c,s,a,void 0,e,!0)):delete i[a]);if(a!==s)for(let e in a)(!t||!k(t,e))&&(delete a[e],l=!0)}l&&It(e.attrs,`set`,``)}function Ea(e,t,n,r){let[i,a]=e.propsOptions,o=!1,s;if(t)for(let c in t){if(ke(c))continue;let l=t[c],u;i&&k(i,u=Me(c))?!a||!a.includes(u)?n[u]=l:(s||={})[u]=l:pa(e.emitsOptions,c)||(!(c in r)||l!==r[c])&&(r[c]=l,o=!0)}if(a){let t=R(n),r=s||D;for(let o=0;o<a.length;o++){let s=a[o];n[s]=Da(i,t,s,r[s],e,!k(r,s))}}return o}function Da(e,t,n,r,i,a){let o=e[n];if(o!=null){let e=k(o,`default`);if(e&&r===void 0){let e=o.default;if(o.type!==Function&&!o.skipFactory&&j(e)){let{propsDefaults:a}=i;if(n in a)r=a[n];else{let o=Oo(i);r=a[n]=e.call(null,t),o()}}else r=e;i.ce&&i.ce._setProp(n,r)}o[0]&&(a&&!e?r=!1:o[1]&&(r===``||r===Pe(n))&&(r=!0))}return r}var Oa=new WeakMap;function ka(e,t,n=!1){let r=n?Oa:t.propsCache,i=r.get(e);if(i)return i;let a=e.props,o={},s=[],c=!1;if(!j(e)){let r=e=>{c=!0;let[n,r]=ka(e,t,!0);O(o,n),r&&s.push(...r)};!n&&t.mixins.length&&t.mixins.forEach(r),e.extends&&r(e.extends),e.mixins&&e.mixins.forEach(r)}if(!a&&!c)return N(e)&&r.set(e,fe),fe;if(A(a))for(let e=0;e<a.length;e++){let t=Me(a[e]);Aa(t)&&(o[t]=D)}else if(a)for(let e in a){let t=Me(e);if(Aa(t)){let n=a[e],r=o[t]=A(n)||j(n)?{type:n}:O({},n),i=r.type,c=!1,l=!0;if(A(i))for(let e=0;e<i.length;++e){let t=i[e],n=j(t)&&t.name;if(n===`Boolean`){c=!0;break}n===`String`&&(l=!1)}else c=j(i)&&i.name===`Boolean`;r[0]=c,r[1]=l,(c||k(r,`default`))&&s.push(t)}}let l=[o,s];return N(e)&&r.set(e,l),l}function Aa(e){return e[0]!==`$`&&!ke(e)}var ja=e=>e===`_`||e===`_ctx`||e===`$stable`,Ma=e=>A(e)?e.map(_o):[_o(e)],Na=(e,t,n)=>{if(t._n)return t;let r=V((...e)=>Ma(t(...e)),n);return r._c=!1,r},Pa=(e,t,n)=>{let r=e._ctx;for(let n in e){if(ja(n))continue;let i=e[n];if(j(i))t[n]=Na(n,i,r);else if(i!=null){let e=Ma(i);t[n]=()=>e}}},Fa=(e,t)=>{let n=Ma(t);e.slots.default=()=>n},Ia=(e,t,n)=>{for(let r in t)(n||!ja(r))&&(e[r]=t[r])},La=(e,t,n)=>{let r=e.slots=Sa();if(e.vnode.shapeFlag&32){let e=t._;e?(Ia(r,t,n),n&&ze(r,`_`,e,!0)):Pa(t,r)}else t&&Fa(e,t)},Ra=(e,t,n)=>{let{vnode:r,slots:i}=e,a=!0,o=D;if(r.shapeFlag&32){let e=t._;e?n&&e===1?a=!1:Ia(i,t,n):(a=!t.$stable,Pa(t,i)),o=t}else t&&(Fa(e,t),o={default:1});if(a)for(let e in i)!ja(e)&&o[e]==null&&delete i[e]},U=Za;function za(e){return Va(e)}function Ba(e){return Va(e,ci)}function Va(e,t){let n=Ue();n.__VUE__=!0;let{insert:r,remove:i,patchProp:a,createElement:o,createText:s,createComment:c,setText:l,setElementText:u,parentNode:d,nextSibling:f,setScopeId:p=pe,insertStaticContent:m}=e,h=(e,t,n,r=null,i=null,a=null,o=void 0,s=null,c=!!t.dynamicChildren)=>{if(e===t)return;e&&!co(e,t)&&(r=_e(e),de(e,i,a,!0),e=null),t.patchFlag===-2&&(c=!1,t.dynamicChildren=null),t.dynamicChildren&&e&&e.dynamicChildren&&e.dynamicChildren.hasOnce&&(t.dynamicChildren===fe&&(t.dynamicChildren=[]),t.dynamicChildren.hasOnce=!0);let{type:l,ref:u,shapeFlag:d}=t;switch(l){case Qa:g(e,t,n,r);break;case G:_(e,t,n,r);break;case $a:e??v(t,n,r,o);break;case W:ne(e,t,n,r,i,a,o,s,c);break;default:d&1?x(e,t,n,r,i,a,o,s,c):d&6?re(e,t,n,r,i,a,o,s,c):(d&64||d&128)&&l.process(e,t,n,r,i,a,o,s,c,A)}u!=null&&i?ei(u,e&&e.ref,a,t||e,!t):u==null&&e&&e.ref!=null&&ei(e.ref,null,a,e,!0)},g=(e,t,n,i)=>{if(e==null)r(t.el=s(t.children),n,i);else{let n=t.el=e.el;t.children!==e.children&&l(n,t.children)}},_=(e,t,n,i)=>{e==null?r(t.el=c(t.children||``),n,i):t.el=e.el},v=(e,t,n,r)=>{[e.el,e.anchor]=m(e.children,t,n,r,e.el,e.anchor)},y=({el:e,anchor:t},n,i)=>{let a;for(;e&&e!==t;)a=f(e),r(e,n,i),e=a;r(t,n,i)},b=({el:e,anchor:t})=>{let n;for(;e&&e!==t;)n=f(e),i(e),e=n;i(t)},x=(e,t,n,r,i,a,o,s,c)=>{if(t.type===`svg`?o=`svg`:t.type===`math`&&(o=`mathml`),e==null)S(t,n,r,i,a,o,s,c);else{let n=e.el&&e.el._isVueCE?e.el:null;try{n&&n._beginPatch(),te(e,t,i,a,o,s,c)}finally{n&&n._endPatch()}}},S=(e,t,n,i,s,c,l,d)=>{let f,p,{props:m,shapeFlag:h,transition:g,dirs:_}=e;if(f=e.el=o(e.type,c,m&&m.is,m),h&8?u(f,e.children):h&16&&C(e.children,f,null,i,s,Ha(e,c),l,d),_&&dr(e,null,i,`created`),ee(f,e,e.scopeId,l,i),m){for(let e in m)e!==`value`&&!ke(e)&&a(f,e,null,m[e],c,i);`value`in m&&a(f,`value`,null,m.value,c),(p=m.onVnodeBeforeMount)&&xo(p,i,e)}_&&dr(e,null,i,`beforeMount`);let v=Wa(s,g);v&&g.beforeEnter(f),r(f,t,n),((p=m&&m.onVnodeMounted)||v||_)&&U(()=>{try{p&&xo(p,i,e),v&&g.enter(f),_&&dr(e,null,i,`mounted`)}finally{}},s)},ee=(e,t,n,r,i)=>{if(n&&p(e,n),r)for(let t=0;t<r.length;t++)p(e,r[t]);if(i){let n=i.subTree;if(t===n||Xa(n.type)&&(n.ssContent===t||n.ssFallback===t)){let t=i.vnode;ee(e,t,t.scopeId,t.slotScopeIds,i.parent)}}},C=(e,t,n,r,i,a,o,s,c=0)=>{for(let l=c;l<e.length;l++){let c=e[l]=s?vo(e[l]):_o(e[l]);h(null,c,t,n,r,i,a,o,s)}},te=(e,t,n,r,i,o,s)=>{let c=t.el=e.el,{patchFlag:l,dynamicChildren:d,dirs:f}=t;l|=e.patchFlag&16;let p=e.props||D,m=t.props||D,h;if(n&&Ua(n,!1),(h=m.onVnodeBeforeUpdate)&&xo(h,n,t,e),f&&dr(t,e,n,`beforeUpdate`),n&&Ua(n,!0),d&&(!e.dynamicChildren||e.dynamicChildren.length!==d.length)&&(l=0,s=!1,d=null),(p.innerHTML&&m.innerHTML==null||p.textContent&&m.textContent==null)&&u(c,``),d?w(e.dynamicChildren,d,c,n,r,Ha(t,i),o):s||se(e,t,c,null,n,r,Ha(t,i),o,!1),l>0){if(l&16)T(c,p,m,n,i);else if(l&2&&p.class!==m.class&&a(c,`class`,null,m.class,i),l&4&&a(c,`style`,p.style,m.style,i),l&8){let e=t.dynamicProps;for(let t=0;t<e.length;t++){let r=e[t],o=p[r],s=m[r];(s!==o||r===`value`)&&a(c,r,o,s,i,n)}}l&1&&e.children!==t.children&&u(c,t.children)}else!s&&d==null&&T(c,p,m,n,i);((h=m.onVnodeUpdated)||f)&&U(()=>{h&&xo(h,n,t,e),f&&dr(t,e,n,`updated`)},r)},w=(e,t,n,r,i,a,o)=>{for(let s=0;s<t.length;s++){let c=e[s],l=t[s],u=c.el&&(c.type===W||!co(c,l)||c.shapeFlag&198)?d(c.el):n;h(c,l,u,null,r,i,a,o,!0)}},T=(e,t,n,r,i)=>{if(t!==n){if(t!==D)for(let o in t)!ke(o)&&!(o in n)&&a(e,o,t[o],null,i,r);for(let o in n){if(ke(o))continue;let s=n[o],c=t[o];s!==c&&o!==`value`&&a(e,o,c,s,i,r)}`value`in n&&a(e,`value`,t.value,n.value,i)}},ne=(e,t,n,i,a,o,c,l,u)=>{let d=t.el=e?e.el:s(``),f=t.anchor=e?e.anchor:s(``),{patchFlag:p,dynamicChildren:m,slotScopeIds:h}=t;h&&(l=l?l.concat(h):h),e==null?(r(d,n,i),r(f,n,i),C(t.children||[],n,f,a,o,c,l,u)):p>0&&p&64&&m&&e.dynamicChildren&&e.dynamicChildren.length===m.length?(w(e.dynamicChildren,m,n,a,o,c,l),(t.key!=null||a&&t===a.subTree)&&Ga(e,t,!0)):se(e,t,n,f,a,o,c,l,u)},re=(e,t,n,r,i,a,o,s,c)=>{t.slotScopeIds=s,e==null?t.shapeFlag&512?i.ctx.activate(t,n,r,o,c):ie(t,n,r,i,a,o,c):E(e,t,c)},ie=(e,t,n,r,i,a,o)=>{let s=e.component=wo(e,r,i);if(yi(e)&&(s.ctx.renderer=A),Mo(s,!1,o),s.asyncDep){if(i&&i.registerDep(s,ae,o),!e.el){let r=s.subTree=Y(G);_(null,r,t,n),e.placeholder=r.el}}else ae(s,e,t,n,i,a,o)},E=(e,t,n)=>{let r=t.component=e.component;if(_a(e,t,n)){if(r.asyncDep&&!r.asyncResolved){t.el=e.el,oe(r,t,n);return}r.next=t,r.update()}else t.el=e.el,r.vnode=t},ae=(e,t,n,r,i,a,o)=>{let s=()=>{if(e.isMounted){let{next:t,bu:n,u:r,parent:s,vnode:c}=e;{let n=qa(e);if(n){t&&(t.el=c.el,oe(e,t,o)),n.asyncDep.then(()=>{U(()=>{e.isUnmounted||l()},i)});return}}let u=t,f;Ua(e,!1),t?(t.el=c.el,oe(e,t,o)):t=c,n&&Re(n),(f=t.props&&t.props.onVnodeBeforeUpdate)&&xo(f,s,t,c),Ua(e,!0);let p=ma(e),m=e.subTree;e.subTree=p,h(m,p,d(m.el),_e(m),e,i,a),t.el=p.el,u===null&&ba(e,p.el),r&&U(r,i),(f=t.props&&t.props.onVnodeUpdated)&&U(()=>xo(f,s,t,c),i)}else{let o,{el:s,props:c}=t,{bm:l,m:u,parent:d,root:f,type:p}=e,m=vi(t);if(Ua(e,!1),l&&Re(l),!m&&(o=c&&c.onVnodeBeforeMount)&&xo(o,d,t),Ua(e,!0),s&&be){let t=()=>{e.subTree=ma(e),be(s,e.subTree,e,i,null)};m&&p.__asyncHydrate?p.__asyncHydrate(s,e,t):t()}else{f.ce&&f.ce._hasShadowRoot()&&f.ce._injectChildStyle(p,e.parent?e.parent.type:void 0);let o=e.subTree=ma(e);h(null,o,n,r,e,i,a),t.el=o.el}if(u&&U(u,i),!m&&(o=c&&c.onVnodeMounted)){let e=t;U(()=>xo(o,d,e),i)}(t.shapeFlag&256||d&&vi(d.vnode)&&d.vnode.shapeFlag&256)&&e.a&&U(e.a,i),e.isMounted=!0,t=n=r=null}};e.scope.on();let c=e.effect=new ut(s);e.scope.off();let l=e.update=c.run.bind(c),u=e.job=c.runIfDirty.bind(c);u.i=e,u.id=e.uid,c.scheduler=()=>tr(u),Ua(e,!0),l()},oe=(e,t,n)=>{t.component=e;let r=e.vnode.props;e.vnode=t,e.next=null,Ta(e,t.props,r,n),Ra(e,t.children,n),Tt(),ir(e),Et()},se=(e,t,n,r,i,a,o,s,c=!1)=>{let l=e&&e.children,d=e?e.shapeFlag:0,f=t.children,{patchFlag:p,shapeFlag:m}=t;if(p>0){if(p&128){le(l,f,n,r,i,a,o,s,c);return}if(p&256){ce(l,f,n,r,i,a,o,s,c);return}}m&8?(d&16&&O(l,i,a),f!==l&&u(n,f)):d&16?m&16?le(l,f,n,r,i,a,o,s,c):O(l,i,a,!0):(d&8&&u(n,``),m&16&&C(f,n,r,i,a,o,s,c))},ce=(e,t,n,r,i,a,o,s,c)=>{e||=fe,t||=fe;let l=e.length,u=t.length,d=Math.min(l,u),f=0;for(;f<d;f++){let r=t[f]=c?vo(t[f]):_o(t[f]);h(e[f],r,n,null,i,a,o,s,c)}l>u?O(e,i,a,!0,!1,d):C(t,n,r,i,a,o,s,c,d)},le=(e,t,n,r,i,a,o,s,c)=>{let l=0,u=t.length,d=e.length-1,f=u-1;for(;l<=d&&l<=f;){let r=e[l],u=t[l]=c?vo(t[l]):_o(t[l]);if(co(r,u))h(r,u,n,null,i,a,o,s,c);else break;l++}for(;l<=d&&l<=f;){let r=e[d],l=t[f]=c?vo(t[f]):_o(t[f]);if(co(r,l))h(r,l,n,null,i,a,o,s,c);else break;d--,f--}if(l>d){if(l<=f){let e=f+1,d=e<u?t[e].el:r;for(;l<=f;)h(null,t[l]=c?vo(t[l]):_o(t[l]),n,d,i,a,o,s,c),l++}}else if(l>f)for(;l<=d;)de(e[l],i,a,!0),l++;else{let p=l,m=l,g=new Map;for(l=m;l<=f;l++){let e=t[l]=c?vo(t[l]):_o(t[l]);e.key!=null&&g.set(e.key,l)}let _,v=0,y=f-m+1,b=!1,x=0,S=Array(y);for(l=0;l<y;l++)S[l]=0;for(l=p;l<=d;l++){let r=e[l];if(v>=y){de(r,i,a,!0);continue}let u;if(r.key!=null)u=g.get(r.key);else for(_=m;_<=f;_++)if(S[_-m]===0&&co(r,t[_])){u=_;break}u===void 0?de(r,i,a,!0):(S[u-m]=l+1,u>=x?x=u:b=!0,h(r,t[u],n,null,i,a,o,s,c),v++)}let ee=b?Ka(S):fe;for(_=ee.length-1,l=y-1;l>=0;l--){let e=m+l,d=t[e],f=t[e+1],p=e+1<u?f.el||Ya(f):r;S[l]===0?h(null,d,n,p,i,a,o,s,c):b&&(_<0||l!==ee[_]?ue(d,n,p,2):_--)}}},ue=(e,t,n,a,o=null)=>{let{el:s,type:c,transition:l,children:u,shapeFlag:d}=e;if(d&6)ue(e.component.subTree,t,n,a);else if(d&128)e.suspense.move(t,n,a);else if(d&64)c.move(e,t,n,A);else if(c===W){r(s,t,n);for(let e=0;e<u.length;e++)ue(u[e],t,n,a);r(e.anchor,t,n)}else if(c===$a)y(e,t,n);else if(a!==2&&d&1&&l){if(a===0)l.persisted&&!s[Pr]?r(s,t,n):(l.beforeEnter(s),r(s,t,n),U(()=>l.enter(s),o));else{let{leave:a,delayLeave:o,afterLeave:c}=l,u=()=>{e.ctx.isUnmounted?i(s):r(s,t,n)},d=()=>{let e=s._isLeaving||!!s[Pr];s._isLeaving&&s[Pr](!0),l.persisted&&!e?u():a(s,()=>{u(),c&&c()})};o?o(s,u,d):d()}}else r(s,t,n)},de=(e,t,n,r=!1,i=!1)=>{let{type:a,props:o,ref:s,children:c,dynamicChildren:l,shapeFlag:u,patchFlag:d,dirs:f,cacheIndex:p,memo:m}=e;if((d===-2||l&&l.hasOnce)&&(i=!1),s!=null&&(Tt(),ei(s,null,n,e,!0),Et()),p!=null&&(!e.ctx||e.ctx===t)&&(t.renderCache[p]=void 0),u&256){t.ctx.deactivate(e);return}let h=u&1&&f,g=!vi(e),_;if(g&&(_=o&&o.onVnodeBeforeUnmount)&&xo(_,t,e),u&6)ge(e.component,n,r);else{if(u&128){e.suspense.unmount(n,r);return}h&&dr(e,null,t,`beforeUnmount`),u&64?e.type.remove(e,t,n,A,r):l&&!l.hasOnce&&(a!==W||d>0&&d&64)?O(l,t,n,!1,!0):(a===W&&d&384||!i&&u&16)&&O(c,t,n),r&&me(e)}let v=m!=null&&p==null;(g&&(_=o&&o.onVnodeUnmounted)||h||v)&&U(()=>{_&&xo(_,t,e),h&&dr(e,null,t,`unmounted`),v&&(e.el=null)},n)},me=e=>{let{type:t,el:n,anchor:r,transition:a}=e;if(t===W){he(n,r);return}if(t===$a){b(e),a&&!a.persisted&&a.afterLeave&&a.afterLeave();return}let o=()=>{i(n),a&&!a.persisted&&a.afterLeave&&a.afterLeave()};if(e.shapeFlag&1&&a&&!a.persisted){let{leave:t,delayLeave:r}=a,i=()=>t(n,o);r?r(e.el,o,i):i()}else o()},he=(e,t)=>{let n;for(;e!==t;)n=f(e),i(e),e=n;i(t)},ge=(e,t,n)=>{let{bum:r,scope:i,job:a,subTree:o,um:s,m:c,a:l}=e;Ja(c),Ja(l),r&&Re(r),i.stop(),a?(a.flags|=8,de(o,e,t,n)):e.vnode.el&&o&&(o.transition=e.vnode.transition,de(o,e,t,n)),s&&U(s,t),U(()=>{e.isUnmounted=!0},t)},O=(e,t,n,r=!1,i=!1,a=0)=>{for(let o=a;o<e.length;o++)de(e[o],t,n,r,i)},_e=e=>{if(e.shapeFlag&6)return _e(e.component.subTree);if(e.shapeFlag&128)return e.suspense.next();let t=f(e.anchor||e.el),n=t&&t[xr];return n?f(n):t},ve=!1,k=(e,t,n)=>{let r;e==null?t._vnode&&(de(t._vnode,null,null,!0),r=t._vnode.component):h(t._vnode||null,e,t,null,null,null,n),t._vnode=e,ve||=(ve=!0,ir(r),ar(),!1)},A={p:h,um:de,m:ue,r:me,mt:ie,mc:C,pc:se,pbc:w,n:_e,o:e},ye,be;return t&&([ye,be]=t(A)),{render:k,hydrate:ye,createApp:sa(k,ye)}}function Ha({type:e,props:t},n){return n===`svg`&&e===`foreignObject`||n===`mathml`&&e===`annotation-xml`&&t&&t.encoding&&t.encoding.includes(`html`)?void 0:n}function Ua({effect:e,job:t},n){n?(e.flags|=32,t.flags|=4):(e.flags&=-33,t.flags&=-5)}function Wa(e,t){return(!e||e&&!e.pendingBranch)&&t&&!t.persisted}function Ga(e,t,n=!1){let r=e.children,i=t.children;if(A(r)&&A(i))for(let e=0;e<r.length;e++){let t=r[e],a=i[e];a.shapeFlag&1&&!a.dynamicChildren&&((a.patchFlag<=0||a.patchFlag===32)&&(a=i[e]=vo(i[e]),a.el=t.el),!n&&a.patchFlag!==-2&&Ga(t,a)),a.type===Qa&&(a.patchFlag===-1&&(a=i[e]=vo(a)),a.el=t.el),a.type===G&&!a.el&&(a.el=t.el)}}function Ka(e){let t=e.slice(),n=[0],r,i,a,o,s,c=e.length;for(r=0;r<c;r++){let c=e[r];if(c!==0){if(i=n[n.length-1],e[i]<c){t[r]=i,n.push(r);continue}for(a=0,o=n.length-1;a<o;)s=a+o>>1,e[n[s]]<c?a=s+1:o=s;c<e[n[a]]&&(a>0&&(t[r]=n[a-1]),n[a]=r)}}for(a=n.length,o=n[a-1];a-->0;)n[a]=o,o=t[o];return n}function qa(e){let t=e.subTree.component;if(t)return t.asyncDep&&!t.asyncResolved?t:qa(t)}function Ja(e){if(e)for(let t=0;t<e.length;t++)e[t].flags|=8}function Ya(e){if(e.placeholder)return e.placeholder;let t=e.component;return t?Ya(t.subTree):null}var Xa=e=>e.__isSuspense;function Za(e,t){t&&t.pendingBranch?A(e)?t.effects.push(...e):t.effects.push(e):rr(e)}var W=Symbol.for(`v-fgt`),Qa=Symbol.for(`v-txt`),G=Symbol.for(`v-cmt`),$a=Symbol.for(`v-stc`),eo=[],to=null;function K(e=!1){eo.push(to=e?null:[])}function no(){eo.pop(),to=eo[eo.length-1]||null}var ro=1;function io(e,t=!1){ro+=e,e<0&&to&&t&&(to.hasOnce=!0)}function ao(e){return e.dynamicChildren=ro>0?to||fe:null,no(),ro>0&&to&&to.push(e),e}function q(e,t,n,r,i,a){return ao(J(e,t,n,r,i,a,!0))}function oo(e,t,n,r,i){return ao(Y(e,t,n,r,i,!0))}function so(e){return e?e.__v_isVNode===!0:!1}function co(e,t){return e.type===t.type&&e.key===t.key}var lo=({key:e})=>e??null,uo=({ref:e,ref_key:t,ref_for:n})=>(typeof e==`number`&&(e=``+e),e==null?null:M(e)||z(e)||j(e)?{i:cr,r:e,k:t,f:!!n}:e);function J(e,t=null,n=null,r=0,i=null,a=e===W?0:1,o=!1,s=!1){let c={__v_isVNode:!0,__v_skip:!0,type:e,props:t,key:t&&lo(t),ref:t&&uo(t),scopeId:lr,slotScopeIds:null,children:n,component:null,suspense:null,ssContent:null,ssFallback:null,dirs:null,transition:null,el:null,anchor:null,target:null,targetStart:null,targetAnchor:null,staticCount:0,shapeFlag:a,patchFlag:r,dynamicProps:i,dynamicChildren:null,appContext:null,ctx:cr};return s?(yo(c,n),a&128&&e.normalize(c)):n&&(c.shapeFlag|=M(n)?8:16),ro>0&&!o&&to&&(c.patchFlag>0||a&6)&&c.patchFlag!==32&&to.push(c),c}var Y=fo;function fo(e,t=null,n=null,r=0,i=null,a=!1){if((!e||e===Ii)&&(e=G),so(e)){let r=mo(e,t,!0);return n&&yo(r,n),ro>0&&!a&&to&&(r.shapeFlag&6?to[to.indexOf(e)]=r:to.push(r)),r.patchFlag=-2,r}if(zo(e)&&(e=e.__vccOpts),t){t=po(t);let{class:e,style:n}=t;e&&!M(e)&&(t.class=Ye(e)),N(n)&&(wn(n)&&!A(n)&&(n=O({},n)),t.style=We(n))}let o=M(e)?1:Xa(e)?128:Sr(e)?64:N(e)?4:j(e)?2:0;return J(e,t,n,r,i,o,a,!0)}function po(e){return e?wn(e)||Ca(e)?O({},e):e:null}function mo(e,t,n=!1,r=!1){let{props:i,ref:a,patchFlag:o,children:s,transition:c}=e,l=t?bo(i||{},t):i,u={__v_isVNode:!0,__v_skip:!0,type:e.type,props:l,key:l&&lo(l),ref:t&&t.ref?n&&a?A(a)?a.concat(uo(t)):[a,uo(t)]:uo(t):a,scopeId:e.scopeId,slotScopeIds:e.slotScopeIds,children:s,target:e.target,targetStart:e.targetStart,targetAnchor:e.targetAnchor,staticCount:e.staticCount,shapeFlag:e.shapeFlag,patchFlag:t&&e.type!==W?o===-1?16:o|16:o,dynamicProps:e.dynamicProps,dynamicChildren:e.dynamicChildren,appContext:e.appContext,dirs:e.dirs,transition:c,component:e.component,suspense:e.suspense,ssContent:e.ssContent&&mo(e.ssContent),ssFallback:e.ssFallback&&mo(e.ssFallback),placeholder:e.placeholder,el:e.el,anchor:e.anchor,ctx:e.ctx,ce:e.ce,cacheIndex:e.cacheIndex};return c&&r&&qr(u,c.clone(u)),u}function X(e=` `,t=0){return Y(Qa,null,e,t)}function ho(e,t){let n=Y($a,null,e);return n.staticCount=t,n}function go(e=``,t=!1){return t?(K(),oo(G,null,e)):Y(G,null,e)}function _o(e){return e==null||typeof e==`boolean`?Y(G):A(e)?Y(W,null,e.slice()):so(e)?vo(e):Y(Qa,null,String(e))}function vo(e){return e.el===null&&e.patchFlag!==-1||e.memo?e:mo(e)}function yo(e,t){let n=0,{shapeFlag:r}=e;if(t==null)t=null;else if(A(t))n=16;else if(typeof t==`object`){if(r&65){let n=t.default;n&&(n._c&&(n._d=!1),yo(e,n()),n._c&&(n._d=!0));return}{n=32;let r=t._;!r&&!Ca(t)?t._ctx=cr:r===3&&cr&&(cr.slots._===1?t._=1:(t._=2,e.patchFlag|=1024))}}else if(j(t)){if(r&65){yo(e,{default:t});return}t={default:t,_ctx:cr},n=32}else t=String(t),r&64?(n=16,t=[X(t)]):n=8;e.children=t,e.shapeFlag|=n}function bo(...e){let t={};for(let n=0;n<e.length;n++){let r=e[n];for(let e in r)if(e===`class`)t.class!==r.class&&(t.class=Ye([t.class,r.class]));else if(e===`style`)t.style=We([t.style,r.style]);else if(he(e)){let n=t[e],i=r[e];i&&n!==i&&!(A(n)&&n.includes(i))?t[e]=n?[].concat(n,i):i:i==null&&n==null&&!ge(e)&&(t[e]=i)}else e!==``&&(t[e]=r[e])}return t}function xo(e,t,n,r=null){Un(e,t,7,[n,r])}var So=aa(),Co=0;function wo(e,t,n){let r=e.type,i=(t?t.appContext:e.appContext)||So,a={uid:Co++,vnode:e,type:r,parent:t,appContext:i,root:null,next:null,subTree:null,effect:null,update:null,job:null,scope:new st(!0),render:null,proxy:null,exposed:null,exposeProxy:null,withProxy:null,provides:t?t.provides:Object.create(i.provides),ids:t?t.ids:[``,0,0],accessCache:null,renderCache:[],components:null,directives:null,propsOptions:ka(r,i),emitsOptions:fa(r,i),emit:null,emitted:null,propsDefaults:D,inheritAttrs:r.inheritAttrs,ctx:D,data:D,props:D,attrs:D,slots:D,refs:D,setupState:D,setupContext:null,suspense:n,suspenseId:n?n.pendingId:0,asyncDep:null,asyncResolved:!1,isMounted:!1,isUnmounted:!1,isDeactivated:!1,bc:null,c:null,bm:null,m:null,bu:null,u:null,um:null,bum:null,da:null,a:null,rtg:null,rtc:null,ec:null,sp:null};return a.ctx={_:a},a.root=t?t.root:a,a.emit=ua.bind(null,a),e.ce&&e.ce(a),a}var Z=null,To=()=>Z||cr,Eo,Do;{let e=Ue(),t=(t,n)=>{let r;return(r=e[t])||(r=e[t]=[]),r.push(n),e=>{r.length>1?r.forEach(t=>t(e)):r[0](e)}};Eo=t(`__VUE_INSTANCE_SETTERS__`,e=>Z=e),Do=t(`__VUE_SSR_SETTERS__`,e=>jo=e)}var Oo=e=>{let t=Z;return Eo(e),e.scope.on(),()=>{e.scope.off(),Eo(t)}},ko=()=>{Z&&Z.scope.off(),Eo(null)};function Ao(e){return e.vnode.shapeFlag&4}var jo=!1;function Mo(e,t=!1,n=!1){t&&Do(t);let{props:r,children:i}=e.vnode,a=Ao(e);wa(e,r,a,t),La(e,i,n||t);let o=a?No(e,t):void 0;return t&&Do(!1),o}function No(e,t){let n=e.type;e.accessCache=Object.create(null),e.proxy=new Proxy(e.ctx,Ui);let{setup:r}=n;if(r){Tt();let n=e.setupContext=r.length>1?Lo(e):null,i=Oo(e),a=Hn(r,e,0,[e.props,n]),o=Ce(a);if(Et(),i(),(o||e.sp)&&!vi(e)&&Zr(e),o){if(a.then(ko,ko),t)return a.then(n=>{Do(!0);try{Po(e,n,t)}finally{Do(!1)}}).catch(t=>{Wn(t,e,0)});e.asyncDep=a}else Po(e,a,t)}else Fo(e,t)}function Po(e,t,n){j(t)?e.type.__ssrInlineRender?e.ssrRender=t:e.render=t:N(t)&&(e.setupState=Nn(t)),Fo(e,n)}function Fo(e,t,n){let r=e.type;e.render||=r.render||pe;{let t=Oo(e);Tt();try{Ki(e)}finally{Et(),t()}}}var Io={get(e,t){return L(e,`get`,``),e[t]}};function Lo(e){return{attrs:new Proxy(e.attrs,Io),slots:e.slots,emit:e.emit,expose:t=>{e.exposed=t||{}}}}function Ro(e){return e.exposed?e.exposeProxy||=new Proxy(Nn(Tn(e.exposed)),{get(t,n){if(n in t)return t[n];if(n in Vi)return Vi[n](e)},has(e,t){return t in e||t in Vi}}):e.proxy}function zo(e){return j(e)&&`__vccOpts`in e}var Bo=(e,t)=>Fn(e,t,jo);function Vo(e,t,n){try{io(-1);let r=arguments.length;return r===2?N(t)&&!A(t)?so(t)?Y(e,null,[t]):Y(e,t):Y(e,null,t):(r>3?n=Array.prototype.slice.call(arguments,2):r===3&&so(n)&&(n=[n]),Y(e,t,n))}finally{io(1)}}var Ho=`3.5.43`,Uo=void 0,Wo=typeof window<`u`&&window.trustedTypes;if(Wo)try{Uo=Wo.createPolicy(`vue`,{createHTML:e=>e})}catch{}var Go=Uo?e=>Uo.createHTML(e):e=>e,Ko=`http://www.w3.org/2000/svg`,qo=`http://www.w3.org/1998/Math/MathML`,Jo=typeof document<`u`?document:null,Yo=Jo&&Jo.createElement(`template`),Xo={insert:(e,t,n)=>{t.insertBefore(e,n||null)},remove:e=>{let t=e.parentNode;t&&t.removeChild(e)},createElement:(e,t,n,r)=>{let i=t===`svg`?Jo.createElementNS(Ko,e):t===`mathml`?Jo.createElementNS(qo,e):n?Jo.createElement(e,{is:n}):Jo.createElement(e);return e===`select`&&r&&r.multiple!=null&&i.setAttribute(`multiple`,r.multiple),i},createText:e=>Jo.createTextNode(e),createComment:e=>Jo.createComment(e),setText:(e,t)=>{e.nodeValue=t},setElementText:(e,t)=>{e.textContent=t},parentNode:e=>e.parentNode,nextSibling:e=>e.nextSibling,querySelector:e=>Jo.querySelector(e),setScopeId(e,t){e.setAttribute(t,``)},insertStaticContent(e,t,n,r,i,a){let o=n?n.previousSibling:t.lastChild;if(i&&(i===a||i.nextSibling))for(;t.insertBefore(i.cloneNode(!0),n),i!==a&&(i=i.nextSibling););else{Yo.innerHTML=Go(r===`svg`?`<svg>${e}</svg>`:r===`mathml`?`<math>${e}</math>`:e);let i=Yo.content;if(r===`svg`||r===`mathml`){let e=i.firstChild;for(;e.firstChild;)i.appendChild(e.firstChild);i.removeChild(e)}t.insertBefore(i,n)}return[o?o.nextSibling:t.firstChild,n?n.previousSibling:t.lastChild]}},Zo=`transition`,Qo=`animation`,$o=Symbol(`_vtc`),es={name:String,type:String,css:{type:Boolean,default:!0},duration:[String,Number,Object],enterFromClass:String,enterActiveClass:String,enterToClass:String,appearFromClass:String,appearActiveClass:String,appearToClass:String,leaveFromClass:String,leaveActiveClass:String,leaveToClass:String},ts=O({},Rr,es),ns=(e=>(e.displayName=`Transition`,e.props=ts,e))((e,{slots:t})=>Vo(Hr,as(e),t)),rs=(e,t=[])=>{A(e)?e.forEach(e=>e(...t)):e&&e(...t)},is=e=>e?A(e)?e.some(e=>e.length>1):e.length>1:!1;function as(e){let t={};for(let n in e)n in es||(t[n]=e[n]);if(e.css===!1)return t;let{name:n=`v`,type:r,duration:i,enterFromClass:a=`${n}-enter-from`,enterActiveClass:o=`${n}-enter-active`,enterToClass:s=`${n}-enter-to`,appearFromClass:c=a,appearActiveClass:l=o,appearToClass:u=s,leaveFromClass:d=`${n}-leave-from`,leaveActiveClass:f=`${n}-leave-active`,leaveToClass:p=`${n}-leave-to`}=e,m=os(i),h=m&&m[0],g=m&&m[1],{onBeforeEnter:_,onEnter:v,onEnterCancelled:y,onLeave:b,onLeaveCancelled:x,onBeforeAppear:S=_,onAppear:ee=v,onAppearCancelled:C=y}=t,te=(e,t,n,r)=>{e._enterCancelled=r,ls(e,t?u:s),ls(e,t?l:o),n&&n()},w=(e,t)=>{e._isLeaving=!1,ls(e,d),ls(e,p),ls(e,f),t&&t()},T=e=>(t,n)=>{let i=e?ee:v,o=()=>te(t,e,n);rs(i,[t,o]),us(()=>{ls(t,e?c:a),cs(t,e?u:s),is(i)||fs(t,r,h,o)})};return O(t,{onBeforeEnter(e){rs(_,[e]),cs(e,a),cs(e,o)},onBeforeAppear(e){rs(S,[e]),cs(e,c),cs(e,l)},onEnter:T(!1),onAppear:T(!0),onLeave(e,t){e._isLeaving=!0;let n=()=>w(e,t);cs(e,d),e._enterCancelled?(cs(e,f),gs(e)):(gs(e),cs(e,f)),us(()=>{e._isLeaving&&(ls(e,d),cs(e,p),is(b)||fs(e,r,g,n))}),rs(b,[e,n])},onEnterCancelled(e){te(e,!1,void 0,!0),rs(y,[e])},onAppearCancelled(e){te(e,!0,void 0,!0),rs(C,[e])},onLeaveCancelled(e){w(e),rs(x,[e])}})}function os(e){if(e==null)return null;if(N(e))return[ss(e.enter),ss(e.leave)];{let t=ss(e);return[t,t]}}function ss(e){return Ve(e)}function cs(e,t){t.split(/\s+/).forEach(t=>t&&e.classList.add(t)),(e[$o]||(e[$o]=new Set)).add(t)}function ls(e,t){t.split(/\s+/).forEach(t=>t&&e.classList.remove(t));let n=e[$o];n&&(n.delete(t),n.size||(e[$o]=void 0))}function us(e){requestAnimationFrame(()=>{requestAnimationFrame(e)})}var ds=0;function fs(e,t,n,r){let i=e._endId=++ds,a=()=>{i===e._endId&&r()};if(n!=null)return setTimeout(a,n);let{type:o,timeout:s,propCount:c}=ps(e,t);if(!o)return r();let l=o+`end`,u=0,d=()=>{e.removeEventListener(l,f),a()},f=t=>{t.target===e&&++u>=c&&d()};setTimeout(()=>{u<c&&d()},s+1),e.addEventListener(l,f)}function ps(e,t){let n=window.getComputedStyle(e),r=e=>(n[e]||``).split(`, `),i=r(`${Zo}Delay`),a=r(`${Zo}Duration`),o=ms(i,a),s=r(`${Qo}Delay`),c=r(`${Qo}Duration`),l=ms(s,c),u=null,d=0,f=0;t===Zo?o>0&&(u=Zo,d=o,f=a.length):t===Qo?l>0&&(u=Qo,d=l,f=c.length):(d=Math.max(o,l),u=d>0?o>l?Zo:Qo:null,f=u?u===Zo?a.length:c.length:0);let p=u===Zo&&/\b(?:transform|all)(?:,|$)/.test(r(`${Zo}Property`).toString());return{type:u,timeout:d,propCount:f,hasTransform:p}}function ms(e,t){for(;e.length<t.length;)e=e.concat(e);return Math.max(...t.map((t,n)=>hs(t)+hs(e[n])))}function hs(e){return e===`auto`?0:Number(e.slice(0,-1).replace(`,`,`.`))*1e3}function gs(e){return(e?e.ownerDocument:document).body.offsetHeight}function _s(e,t,n){let r=e[$o];r&&(t=(t?[t,...r]:[...r]).join(` `)),t==null?e.removeAttribute(`class`):n?e.setAttribute(`class`,t):e.className=t}var vs=Symbol(`_vod`),ys=Symbol(`_vsh`),bs=Symbol(``),xs=/(?:^|;)\s*display\s*:/;function Ss(e,t,n){let r=e.style,i=M(n),a=!1;if(n&&!i){if(t){if(M(t))for(let e of t.split(`;`)){let t=e.slice(0,e.indexOf(`:`)).trim();n[t]??ws(r,t,``)}else for(let e in t)n[e]??ws(r,e,``)}for(let i in n){i===`display`&&(a=!0);let o=n[i];o==null?ws(r,i,``):Os(e,i,!M(t)&&t?t[i]:void 0,o)||ws(r,i,o)}}else if(i){if(t!==n){let e=r[bs];e&&(n+=`;`+e),r.cssText=n,a=xs.test(n)}}else t&&e.removeAttribute(`style`);vs in e&&(e[vs]=a?r.display:``,e[ys]&&(r.display=`none`))}var Cs=/\s*!important$/;function ws(e,t,n){if(A(n))n.forEach(n=>ws(e,t,n));else if(n??=``,t.startsWith(`--`))Cs.test(n)?e.setProperty(t,n.replace(Cs,``),`important`):e.setProperty(t,n);else{let r=Ds(e,t);Cs.test(n)?e.setProperty(Pe(r),n.replace(Cs,``),`important`):e[r]=n}}var Ts=[`Webkit`,`Moz`,`ms`],Es={};function Ds(e,t){let n=Es[t];if(n)return n;let r=Me(t);if(r!==`filter`&&r in e)return Es[t]=r;r=Fe(r);for(let n=0;n<Ts.length;n++){let i=Ts[n]+r;if(i in e)return Es[t]=i}return t}function Os(e,t,n,r){return e.tagName===`TEXTAREA`&&(t===`width`||t===`height`)&&M(r)&&n===r}var ks=`http://www.w3.org/1999/xlink`;function As(e,t,n,r,i,a=Ze(t)){r&&t.startsWith(`xlink:`)?n==null?e.removeAttributeNS(ks,t.slice(6,t.length)):e.setAttributeNS(ks,t,n):n==null||a&&!Qe(n)?e.removeAttribute(t):e.setAttribute(t,a?``:Se(n)?String(n):n)}function js(e,t,n,r,i){if(t===`innerHTML`||t===`textContent`){n!=null&&(e[t]=t===`innerHTML`?Go(n):n);return}let a=e.tagName;if(t===`value`&&a!==`PROGRESS`&&!a.includes(`-`)){let r=a===`OPTION`?e.getAttribute(`value`)||``:e.value,i=n==null?e.type===`checkbox`?`on`:``:String(n);(r!==i||!(`_value`in e))&&(e.value=i),n??e.removeAttribute(t),e._value=n;return}let o=!1;if(n===``||n==null){let r=typeof e[t];r===`boolean`?n=Qe(n):n==null&&r===`string`?(n=``,o=!0):r===`number`&&(n=0,o=!0)}try{e[t]=n}catch{}o&&e.removeAttribute(i||t)}function Ms(e,t,n,r){e.addEventListener(t,n,r)}function Ns(e,t,n,r){e.removeEventListener(t,n,r)}var Ps=Symbol(`_vei`);function Fs(e,t,n,r,i=null){let a=e[Ps]||(e[Ps]={}),o=a[t];if(r&&o)o.value=r;else{let[n,s]=Rs(t);r?Ms(e,n,a[t]=Hs(r,i),s):o&&(Ns(e,n,o,s),a[t]=void 0)}}var Is=/(Once|Passive|Capture)$/,Ls=/^on:?(?:Once|Passive|Capture)$/;function Rs(e){let t,n;for(;(n=e.match(Is))&&!Ls.test(e);)t||={},e=e.slice(0,e.length-n[1].length),t[n[1].toLowerCase()]=!0;return[e[2]===`:`?e.slice(3):Pe(e.slice(2)),t]}var zs=0,Bs=Promise.resolve(),Vs=()=>zs||=(Bs.then(()=>zs=0),Date.now());function Hs(e,t){let n=e=>{if(!e._vts)e._vts=Date.now();else if(e._vts<=n.attached)return;let r=n.value;if(A(r)){let n=e.stopImmediatePropagation;e.stopImmediatePropagation=()=>{n.call(e),e._stopped=!0};let i=r.slice(),a=[e];for(let n=0;n<i.length&&!e._stopped;n++){let e=i[n];e&&Un(e,t,5,a)}}else Un(r,t,5,[e])};return n.value=e,n.attached=Vs(),n}var Us=e=>e.charCodeAt(0)===111&&e.charCodeAt(1)===110&&e.charCodeAt(2)>96&&e.charCodeAt(2)<123,Ws=(e,t,n,r,i,a)=>{let o=i===`svg`;t===`class`?_s(e,r,o):t===`style`?Ss(e,n,r):he(t)?ge(t)||Fs(e,t,n,r,a):(t[0]===`.`?(t=t.slice(1),1):t[0]===`^`?(t=t.slice(1),0):Gs(e,t,r,o))?(js(e,t,r),!e.tagName.includes(`-`)&&(t===`value`||t===`checked`||t===`selected`)&&As(e,t,r,o,a,t!==`value`)):e._isVueCE&&(Ks(e,t)||e._def.__asyncLoader&&(/[A-Z]/.test(t)||!M(r)))?js(e,Me(t),r,a,t):(t===`true-value`?e._trueValue=r:t===`false-value`&&(e._falseValue=r),As(e,t,r,o))};function Gs(e,t,n,r){if(r)return!!(t===`innerHTML`||t===`textContent`||t in e&&Us(t)&&j(n));if(t===`spellcheck`||t===`draggable`||t===`translate`||t===`autocorrect`||t===`sandbox`&&e.tagName===`IFRAME`||t===`form`||t===`list`&&e.tagName===`INPUT`||t===`type`&&e.tagName===`TEXTAREA`)return!1;if(t===`width`||t===`height`){let t=e.tagName;if(t===`IMG`||t===`VIDEO`||t===`CANVAS`||t===`SOURCE`)return!1}return Us(t)&&M(n)?!1:t in e}function Ks(e,t){let n=e._def.props;if(!n)return!1;let r=Me(t);return Array.isArray(n)?n.some(e=>Me(e)===r):Object.keys(n).some(e=>Me(e)===r)}var qs=[`ctrl`,`shift`,`alt`,`meta`],Js={stop:e=>e.stopPropagation(),prevent:e=>e.preventDefault(),self:e=>e.target!==e.currentTarget,ctrl:e=>!e.ctrlKey,shift:e=>!e.shiftKey,alt:e=>!e.altKey,meta:e=>!e.metaKey,left:e=>`button`in e&&e.button!==0,middle:e=>`button`in e&&e.button!==1,right:e=>`button`in e&&e.button!==2,exact:(e,t)=>qs.some(n=>e[`${n}Key`]&&!t.includes(n))},Ys=(e,t)=>{if(!e)return e;let n=e._withMods||={},r=t.join(`.`);return n[r]||(n[r]=((n,...r)=>{for(let e=0;e<t.length;e++){let r=Js[t[e]];if(r&&r(n,t))return}return e(n,...r)}))},Xs=O({patchProp:Ws},Xo),Zs,Qs=!1;function $s(){return Zs||=za(Xs)}function ec(){return Zs=Qs?Zs:Ba(Xs),Qs=!0,Zs}var tc=((...e)=>{let t=$s().createApp(...e),{mount:n}=t;return t.mount=e=>{let r=ic(e);if(!r)return;let i=t._component;!j(i)&&!i.render&&!i.template&&(i.template=r.innerHTML),r.nodeType===1&&(r.textContent=``);let a=n(r,!1,rc(r));return r instanceof Element&&(r.removeAttribute(`v-cloak`),r.setAttribute(`data-v-app`,``)),a},t}),nc=((...e)=>{let t=ec().createApp(...e),{mount:n}=t;return t.mount=e=>{let t=ic(e);if(t)return n(t,!0,rc(t))},t});function rc(e){if(e instanceof SVGElement)return`svg`;if(typeof MathMLElement==`function`&&e instanceof MathMLElement)return`mathml`}function ic(e){return M(e)?document.querySelector(e):e}var ac=`usehead`;function oc(e){return{install(t){t.config.globalProperties.$unhead=e,t.config.globalProperties.$head=e,t.provide(ac,e)}}.install}function sc(e={}){let t=le({domOptions:{render:ue(()=>ce(t),e=>setTimeout(e,0))},...e});return t.install=oc(t),t}var cc=e=>e.startsWith(`/`);function lc(e){return typeof e==`object`||`displayName`in e||`props`in e||`__vccOpts`in e}function uc(e){return e.__esModule||e[Symbol.toStringTag]===`Module`||e.default&&lc(e.default)}var Q=Object.assign;function dc(e,t){let n={};for(let r in t){let i=t[r];n[r]=pc(i)?i.map(e):e(i)}return n}var fc=()=>{},pc=Array.isArray;function mc(e,t){let n={};for(let r in e)n[r]=r in t?t[r]:e[r];return n}var hc=Symbol(``);function gc(e,t){return Q(Error(),{type:e,[hc]:!0},t)}function _c(e,t){return e instanceof Error&&hc in e&&(t==null||!!(e.type&t))}var vc=Symbol(``),yc=Symbol(``),bc=Symbol(``),xc=Symbol(``),Sc=Symbol(``),Cc=Symbol(``);function wc(e){return pr(xc)}var Tc=typeof document<`u`,Ec=/#/g,Dc=/&/g,Oc=/\//g,kc=/=/g,Ac=/\?/g,jc=/\+/g,Mc=/%5B/g,Nc=/%5D/g,Pc=/%5E/g,Fc=/%60/g,Ic=/%7B/g,Lc=/%7C/g,Rc=/%7D/g,zc=/%20/g;function Bc(e){return e==null?``:encodeURI(``+e).replace(Lc,`|`).replace(Mc,`[`).replace(Nc,`]`)}function Vc(e){return Bc(e).replace(Ic,`{`).replace(Rc,`}`).replace(Pc,`^`)}function Hc(e){return Bc(e).replace(jc,`%2B`).replace(zc,`+`).replace(Ec,`%23`).replace(Dc,`%26`).replace(Fc,"`").replace(Ic,`{`).replace(Rc,`}`).replace(Pc,`^`)}function Uc(e){return Hc(e).replace(kc,`%3D`)}function Wc(e){return Bc(e).replace(Ec,`%23`).replace(Ac,`%3F`)}function Gc(e){return Wc(e).replace(Oc,`%2F`)}function Kc(e){if(e==null)return null;try{return decodeURIComponent(``+e)}catch{}return``+e}var qc=/\/$/,Jc=e=>e.replace(qc,``);function Yc(e,t,n=`/`){let r,i={},a=``,o=``,s=t.indexOf(`#`),c=t.indexOf(`?`);return c=s>=0&&c>s?-1:c,c>=0&&(r=t.slice(0,c),a=t.slice(c,s>0?s:t.length),i=e(a.slice(1))),s>=0&&(r||=t.slice(0,s),o=t.slice(s,t.length)),r=rl(r??t,n),{fullPath:r+a+o,path:r,query:i,hash:Kc(o)}}function Xc(e,t){let n=t.query?e(t.query):``;return t.path+(n&&`?`)+n+(t.hash||``)}function Zc(e,t){return!t||!e.toLowerCase().startsWith(t.toLowerCase())?e:e.slice(t.length)||`/`}function Qc(e,t,n){let r=t.matched.length-1,i=n.matched.length-1;return r>-1&&r===i&&$c(t.matched[r],n.matched[i])&&el(t.params,n.params)&&e(t.query)===e(n.query)&&t.hash===n.hash}function $c(e,t){return(e.aliasOf||e)===(t.aliasOf||t)}function el(e,t){if(Object.keys(e).length!==Object.keys(t).length)return!1;for(var n in e)if(!tl(e[n],t[n]))return!1;return!0}function tl(e,t){return pc(e)?nl(e,t):pc(t)?nl(t,e):(e&&e.valueOf())===(t&&t.valueOf())}function nl(e,t){return pc(t)?e.length===t.length&&e.every((e,n)=>e===t[n]):e.length===1&&e[0]===t}function rl(e,t){if(cc(e))return e;if(!e)return t;let n=t.split(`/`),r=e.split(`/`),i=r[r.length-1];(i===`..`||i===`.`)&&r.push(``);let a=n.length-1,o,s;for(o=0;o<r.length;o++)if(s=r[o],s!==`.`){if(s===`..`)a>1&&a--;else break}return n.slice(0,a).join(`/`)+`/`+r.slice(o).join(`/`)}var il={path:`/`,name:void 0,params:{},query:{},hash:``,fullPath:`/`,matched:[],meta:{},redirectedFrom:void 0};function al(e){if(!e){if(Tc){let t=document.querySelector(`base`);e=t&&t.getAttribute(`href`)||`/`,e=e.replace(/^\w+:\/\/[^/]+/,``)}else e=`/`}return e[0]!==`/`&&e[0]!==`#`&&(e=`/`+e),Jc(e)}var ol=/^[^#]+#/;function sl(e,t){return e.replace(ol,`#`)+t}function cl(e,t){let n=document.documentElement.getBoundingClientRect(),r=e.getBoundingClientRect();return{behavior:t.behavior,left:r.left-n.left-(t.left||0),top:r.top-n.top-(t.top||0)}}var ll=()=>history.scrollRestoration===`manual`?{left:window.scrollX,top:window.scrollY}:null;function ul(e){let t;if(`el`in e){let n=e.el,r=typeof n==`string`&&n.startsWith(`#`),i=typeof n==`string`?r?document.getElementById(n.slice(1)):document.querySelector(n):n;if(!i)return;t=cl(i,e)}else t=e;`scrollBehavior`in document.documentElement.style?window.scrollTo(t):window.scrollTo(t.left==null?window.scrollX:t.left,t.top==null?window.scrollY:t.top)}function dl(e,t){return(history.state?history.state.position-t:-1)+e}var fl=new Map;function pl(e){fl.set(e,ll())}function ml(e){let t=fl.get(e);return fl.delete(e),t}function hl(e,t=!1){for(let n of fl.keys()){let r=parseInt(n,10);(r===e||!t&&r>e)&&fl.delete(n)}}function gl(e){return typeof e==`string`||e&&typeof e==`object`}function _l(e){return typeof e==`string`||typeof e==`symbol`}function vl(e){let t={};if(e===``||e===`?`)return t;let n=(e[0]===`?`?e.slice(1):e).split(`&`);for(let e=0;e<n.length;++e){let r=n[e].replace(jc,` `),i=r.indexOf(`=`),a=Kc(i<0?r:r.slice(0,i)),o=i<0?null:Kc(r.slice(i+1));if(a in t){let e=t[a];pc(e)||(e=t[a]=[e]),e.push(o)}else t[a]=o}return t}function yl(e){let t=``;for(let n in e){let r=e[n];n=Uc(n),r==null?r!==void 0&&(t+=(t.length?`&`:``)+n):(pc(r)?r.map(e=>e&&Hc(e)):[r&&Hc(r)]).forEach(e=>{e!==void 0&&(t+=(t.length?`&`:``)+n,e!=null&&(t+=`=`+e))})}return t}function bl(e){let t={};for(let n in e){let r=e[n];r!==void 0&&(t[n]=pc(r)?r.map(e=>e==null?null:``+e):r==null?r:``+r)}return t}function xl(){let e=[];function t(t){return e.push(t),()=>{let n=e.indexOf(t);n>-1&&e.splice(n,1)}}function n(){e=[]}return{add:t,list:()=>e.slice(),reset:n}}function Sl(e,t,n,r,i,a=e=>e()){let o=r&&(r.enterCallbacks[i]=r.enterCallbacks[i]||[]);return()=>new Promise((s,c)=>{let l=e=>{e===!1?c(gc(4,{from:n,to:t})):e instanceof Error?c(e):gl(e)?c(gc(2,{from:t,to:e})):(o&&r.enterCallbacks[i]===o&&typeof e==`function`&&o.push(e),s())},u=a(()=>e.call(r&&r.instances[i],t,n,l)),d=Promise.resolve(u);e.length<3&&(d=d.then(l)),d.catch(e=>c(e))})}function Cl(e,t,n,r,i=e=>e()){let a=[];for(let o of e)for(let e in o.components){let s=o.components[e];if(t===`beforeRouteEnter`||o.instances[e]){if(lc(s)){let c=(s.__vccOpts||s)[t];c&&a.push(Sl(c,n,r,o,e,i))}else{let c=s();a.push(()=>c.then(a=>{if(!a)throw Error(`Couldn't resolve component "${e}" at "${o.path}"`);let s=uc(a)?a.default:a;o.mods[e]=a,o.components[e]=s;let c=(s.__vccOpts||s)[t];return c&&Sl(c,n,r,o,e,i)()}))}}}return a}function wl(e,t){let n=[],r=[],i=[],a=Math.max(t.matched.length,e.matched.length);for(let o=0;o<a;o++){let a=t.matched[o];a&&(e.matched.find(e=>$c(e,a))?r.push(a):n.push(a));let s=e.matched[o];s&&(t.matched.find(e=>$c(e,s))||i.push(s))}return[n,r,i]}var Tl=()=>location.protocol+`//`+location.host;function El(e,t){let{pathname:n,search:r,hash:i}=t,a=e.indexOf(`#`);if(a>-1){let t=i.includes(e.slice(a))?e.slice(a).length:1,n=i.slice(t);return n[0]!==`/`&&(n=`/`+n),Zc(n,``)}return Zc(n,e)+r+i}function Dl(e,t,n,r){let i=[],a=[],o=null,s=({state:a})=>{let s=El(e,location),c=n.value,l=t.value,u=0;if(a){if(n.value=s,t.value=a,o&&o===c){o=null;return}u=l?a.position-l.position:0}else r(s);i.forEach(e=>{e(n.value,c,{delta:u,type:`pop`,direction:u?u>0?`forward`:`back`:``})})};function c(){o=n.value}function l(e){i.push(e);let t=()=>{let t=i.indexOf(e);t>-1&&i.splice(t,1)};return a.push(t),t}function u(){let{history:e}=window;e.state&&e.replaceState(Q({},e.state,{scroll:ll()}),``)}function d(){for(let e of a)e();a=[],window.removeEventListener(`popstate`,s),window.removeEventListener(`pagehide`,u)}return window.addEventListener(`popstate`,s),window.addEventListener(`pagehide`,u),{pauseListeners:c,listen:l,destroy:d}}function Ol(e,t,n,r=!1){return{back:e,current:t,forward:n,replaced:r,position:window.history.length,scroll:null}}function kl(e){let{history:t,location:n}=window,r={value:El(e,n)},i={value:t.state};i.value||a(r.value,{back:null,current:r.value,forward:null,position:t.length-1,replaced:!0,scroll:null},!0);function a(r,a,o){let s=e.indexOf(`#`),c=s>-1?(n.host&&document.querySelector(`base`)?e:e.slice(s))+r:Tl()+e+r;try{t[o?`replaceState`:`pushState`](a,``,c),i.value=a}catch(e){console.error(e),n[o?`replace`:`assign`](c)}}function o(e,n){let o=Q({},t.state,Ol(i.value.back,e,i.value.forward,!0),n,{position:i.value.position});a(e,o,!0),hl(o.position,!0),r.value=e}function s(e,n){let o=Q({},i.value,t.state,{forward:e,scroll:ll()});a(o.current,o,!0),a(e,Q({},Ol(r.value,e,null),{position:o.position+1},n),!1),hl(o.position),r.value=e}return{location:r,state:i,push:s,replace:o}}function Al(e){e=al(e);let t=kl(e),n=Dl(e,t.state,t.location,t.replace);function r(e,t=!0){t||n.pauseListeners(),history.go(e)}let i=Q({location:``,base:e,go:r,createHref:sl.bind(null,e)},t,n);return Object.defineProperty(i,"location",{enumerable:!0,get:()=>t.location.value}),Object.defineProperty(i,"state",{enumerable:!0,get:()=>t.state.value}),i}var jl={type:0,value:``},Ml=/[a-zA-Z0-9_]/;function Nl(e){if(!e)return[[]];if(e===`/`)return[[jl]];if(!cc(e))throw Error(`Invalid path "${e}"`);function t(e){throw Error(`ERR (${n})/"${l}": ${e}`)}let n=0,r=n,i=[],a;function o(){a&&i.push(a),a=[]}let s=0,c,l=``,u=``;function d(){l&&=(n===0?a.push({type:0,value:l}):n===1||n===2||n===3?(a.length>1&&(c===`*`||c===`+`)&&t(`A repeatable param (${l}) must be alone in its segment. eg: '/:ids+.`),a.push({type:1,value:l,regexp:u,repeatable:c===`*`||c===`+`,optional:c===`*`||c===`?`})):t(`Invalid state to consume buffer`),``)}function f(){l+=c}for(;s<e.length;)switch(c=e[s++],n){case 0:c===`\\`?(r=n,n=4):c===`/`?(l&&d(),o()):c===`:`?(d(),n=1):f();break;case 4:f(),n=r;break;case 1:c===`(`?n=2:Ml.test(c)?f():(d(),n=0,c!==`*`&&c!==`?`&&c!==`+`&&s--);break;case 2:c===`)`?u[u.length-1]==`\\`?u=u.slice(0,-1)+c:n=3:u+=c;break;case 3:d(),n=0,c!==`*`&&c!==`?`&&c!==`+`&&s--,u=``;break;default:t(`Unknown state`)}return n===2&&t(`Unfinished custom RegExp for param "${l}"`),d(),o(),i}var Pl=`[^/]+?`,Fl={sensitive:!1,strict:!1,start:!0,end:!0},Il=/[.+*?^${}()[\]/\\]/g;function Ll(e,t){let n=Q({},Fl,t),r=[],i=n.start?`^`:``,a=[];for(let t of e){let e=t.length?[]:[90];n.strict&&!t.length&&(i+=`/`);for(let r=0;r<t.length;r++){let o=t[r],s=40+(n.sensitive?.25:0);if(o.type===0)r||(i+=`/`),i+=o.value.replace(Il,`\\$&`),s+=40;else if(o.type===1){let{value:e,repeatable:n,optional:c,regexp:l}=o;a.push({name:e,repeatable:n,optional:c});let u=l||Pl;if(u!==Pl){s+=10;try{RegExp(`(${u})`)}catch(t){throw Error(`Invalid custom RegExp for param "${e}" (${u}): `+t.message)}}let d=n?`((?:${u})(?:/(?:${u}))*)`:`(${u})`;r||(d=c&&t.length<2?`(?:/${d})`:`/`+d),c&&(d+=`?`),i+=d,s+=20,c&&(s+=-8),n&&(s+=-20),u===`.*`&&(s+=-50)}e.push(s)}r.push(e)}if(n.strict&&n.end){let e=r.length-1;r[e][r[e].length-1]+=.7000000000000001}n.strict||(i+=`/?`),n.end?i+=`$`:n.strict&&!i.endsWith(`/`)&&(i+=`(?:/|$)`);let o=new RegExp(i,n.sensitive?``:`i`);function s(e){let t=e.match(o),n={};if(!t)return null;for(let e=1;e<t.length;e++){let r=t[e]||``,i=a[e-1];n[i.name]=r&&i.repeatable?r.split(`/`):r}return n}function c(t){let n=``,r=!1;for(let i of e){(!r||!n.endsWith(`/`))&&(n+=`/`),r=!1;for(let e of i)if(e.type===0)n+=e.value;else if(e.type===1){let{value:a,repeatable:o,optional:s}=e,c=a in t?t[a]:``;if(pc(c)&&!o)throw Error(`Provided param "${a}" is an array but it is not repeatable (* or + modifiers)`);let l=pc(c)?c.join(`/`):c;if(!l){if(s)i.length<2&&(n.endsWith(`/`)?n=n.slice(0,-1):r=!0);else throw Error(`Missing required param "${a}"`)}n+=l}}return n||`/`}return{re:o,score:r,keys:a,parse:s,stringify:c}}function Rl(e,t){let n=0;for(;n<e.length&&n<t.length;){let r=t[n]-e[n];if(r)return r;n++}return e.length<t.length?e.length===1&&e[0]===80?-1:1:e.length>t.length?t.length===1&&t[0]===80?1:-1:0}function zl(e,t){let n=0,r=e.score,i=t.score;for(;n<r.length&&n<i.length;){let e=Rl(r[n],i[n]);if(e)return e;n++}if(Math.abs(i.length-r.length)===1){if(Bl(r))return 1;if(Bl(i))return-1}return i.length-r.length}function Bl(e){let t=e[e.length-1];return e.length>0&&t[t.length-1]<0}var Vl={strict:!1,end:!0,sensitive:!1};function Hl(e,t,n){let r=Q(Ll(Nl(e.path),n),{record:e,parent:t,children:[],alias:[]});return t&&!r.record.aliasOf==!t.record.aliasOf&&t.children.push(r),r}function Ul(e,t){let n=[],r=new Map;t=mc(Vl,t);function i(e){return r.get(e)}function a(e,n,r){let i=!r,s=Gl(e);s.aliasOf=r&&r.record;let l=mc(t,e),u=[s];if(`alias`in e){let t=typeof e.alias==`string`?[e.alias]:e.alias;for(let e of t)u.push(Gl(Q({},s,{components:r?r.record.components:s.components,path:e,aliasOf:r?r.record:s})))}let d,f;for(let t of u){let{path:u}=t;if(n&&!cc(u)){let e=n.record.path,r=e[e.length-1]===`/`?``:`/`;t.path=n.record.path+(u&&r+u)}if(d=Hl(t,n,l),r?r.alias.push(d):(f||=d,f!==d&&f.alias.push(d),i&&e.name&&!ql(d)&&o(e.name)),Zl(d)&&c(d),s.children){let e=s.children;for(let t=0;t<e.length;t++)a(e[t],d,r&&r.children[t])}r||=d}return f?()=>{o(f)}:fc}function o(e){if(_l(e)){let t=r.get(e);t&&(r.delete(e),n.splice(n.indexOf(t),1),t.children.forEach(o),t.alias.forEach(o))}else{let t=n.indexOf(e);t>-1&&(n.splice(t,1),e.record.name&&r.delete(e.record.name),e.children.forEach(o),e.alias.forEach(o))}}function s(){return n}function c(e){let t=Yl(e,n);n.splice(t,0,e),e.record.name&&!ql(e)&&r.set(e.record.name,e)}function l(e,t){let i,a={},o,s;if(`name`in e&&e.name){if(i=r.get(e.name),!i)throw gc(1,{location:e});s=i.record.name,a=Q(Wl(t.params,i.keys.filter(e=>!e.optional).concat(i.parent?i.parent.keys.filter(e=>e.optional):[]).map(e=>e.name)),e.params&&Wl(e.params,i.keys.map(e=>e.name))),o=i.stringify(a)}else if(e.path!=null)o=e.path,i=n.find(e=>e.re.test(o)),i&&(a=i.parse(o),s=i.record.name,i.keys.forEach(e=>{e.optional&&!a[e.name]&&delete a[e.name]}));else{if(i=t.name?r.get(t.name):n.find(e=>e.re.test(t.path)),!i)throw gc(1,{location:e,currentLocation:t});s=i.record.name,a=Q({},t.params,e.params),o=i.stringify(a)}let c=[],l=i;for(;l;)c.unshift(l.record),l=l.parent;return{name:s,path:o,params:a,matched:c,meta:Jl(c)}}e.forEach(e=>a(e));function u(){n.length=0,r.clear()}return{addRoute:a,resolve:l,removeRoute:o,clearRoutes:u,getRoutes:s,getRecordMatcher:i}}function Wl(e,t){let n={};for(let r of t)r in e&&(n[r]=e[r]);return n}function Gl(e){let t={path:e.path,redirect:e.redirect,name:e.name,meta:e.meta||{},aliasOf:e.aliasOf,beforeEnter:e.beforeEnter,props:Kl(e),children:e.children||[],instances:{},leaveGuards:new Set,updateGuards:new Set,enterCallbacks:{},components:`components`in e?e.components||null:e.component&&{default:e.component}};return Object.defineProperty(t,"mods",{value:{}}),t}function Kl(e){let t={},n=e.props||!1;if(`component`in e)t.default=n;else for(let r in e.components)t[r]=typeof n==`object`?n[r]:n;return t}function ql(e){for(;e;){if(e.record.aliasOf)return!0;e=e.parent}return!1}function Jl(e){return e.reduce((e,t)=>Q(e,t.meta),{})}function Yl(e,t){let n=0,r=t.length;for(;n!==r;){let i=n+r>>1;zl(e,t[i])<0?r=i:n=i+1}let i=Xl(e);return i&&(r=t.lastIndexOf(i,r-1)),r}function Xl(e){let t=e;for(;t=t.parent;)if(Zl(t)&&zl(e,t)===0)return t}function Zl({record:e}){return!!(e.name||e.components&&Object.keys(e.components).length||e.redirect)}function Ql(e){let t=pr(bc),n=pr(xc),r=Bo(()=>{let n=B(e.to);return t.resolve(n)}),i=Bo(()=>{let{matched:e}=r.value,{length:t}=e,i=e[t-1],a=n.matched;if(!i||!a.length)return-1;let o=a.findIndex($c.bind(null,i));if(o>-1)return o;let s=ru(e[t-2]);return t>1&&ru(i)===s&&a[a.length-1].path!==s?a.findIndex($c.bind(null,e[t-2])):o}),a=Bo(()=>i.value>-1&&nu(n.params,r.value.params)),o=Bo(()=>i.value>-1&&i.value===n.matched.length-1&&el(n.params,r.value.params));function s(n={}){if(tu(n)){let n=t[B(e.replace)?`replace`:`push`](B(e.to)).catch(fc);return e.viewTransition&&typeof document<`u`&&`startViewTransition`in document&&document.startViewTransition(()=>n),n}return Promise.resolve()}return{route:r,href:Bo(()=>r.value.href),isActive:a,isExactActive:o,navigate:s}}function $l(e){return e.length===1?e[0]:e}var eu=Yr({name:`RouterLink`,compatConfig:{MODE:3},props:{to:{type:[String,Object],required:!0},replace:Boolean,activeClass:String,exactActiveClass:String,custom:Boolean,ariaCurrentValue:{type:String,default:`page`},viewTransition:Boolean},useLink:Ql,setup(e,{slots:t}){let n=_n(Ql(e)),{options:r}=pr(bc),i=Bo(()=>({[iu(e.activeClass,r.linkActiveClass,`router-link-active`)]:n.isActive,[iu(e.exactActiveClass,r.linkExactActiveClass,`router-link-exact-active`)]:n.isExactActive}));return()=>{let r=t.default&&$l(t.default(n));return e.custom?r:Vo(`a`,{"aria-current":n.isExactActive?e.ariaCurrentValue:null,href:n.href,onClick:n.navigate,class:i.value},r)}}});function tu(e){if(!(e.metaKey||e.altKey||e.ctrlKey||e.shiftKey)&&!e.defaultPrevented&&(e.button===void 0||e.button===0)){if(e.currentTarget&&e.currentTarget.getAttribute){let t=e.currentTarget.getAttribute(`target`);if(/\b_blank\b/i.test(t))return}return e.preventDefault&&e.preventDefault(),!0}}function nu(e,t){for(let n in t){let r=t[n],i=e[n];if(pc(r)){if(!pc(i)||i.length!==r.length||r.some((e,t)=>e.valueOf()!==i[t].valueOf()))return!1}else if(r!==i)return!1}return!0}function ru(e){return e?e.aliasOf?e.aliasOf.path:e.path:``}var iu=(e,t,n)=>e??t??n,au=Yr({name:`RouterView`,inheritAttrs:!1,props:{name:{type:String,default:`default`},route:Object},compatConfig:{MODE:3},setup(e,{attrs:t,slots:n}){let r=pr(Sc),i=Bo(()=>e.route||r.value),a=pr(yc,0),o=Bo(()=>{let e=B(a),{matched:t}=i.value,n;for(;(n=t[e])&&!n.components;)e++;return e}),s=Bo(()=>i.value.matched[o.value]);fr(yc,Bo(()=>o.value+1)),fr(vc,s),fr(Sc,i);let c=new Set;fr(Cc,c);let l=On(),u=il,{app:d}=To().appContext;return gr(()=>[l.value,s.value,e.name],([e,t,n],[r,i,a])=>{t&&(t.instances[n]=e,i&&i!==t&&e&&e===r&&(t.leaveGuards.size||(t.leaveGuards=i.leaveGuards),t.updateGuards.size||(t.updateGuards=i.updateGuards))),e&&t&&(!i||!$c(t,i)||!r)&&(t.enterCallbacks[n]||[]).forEach(t=>t(e))},{flush:`post`}),()=>{let r=i.value,a=e.name,o=s.value,f=o&&o.components[a];if(!f)return ou(n.default,{Component:f,route:r});let p=o.props[a],m=p?p===!0?r.params:typeof p==`function`?p(r):p:null,h=e=>{e.component.isUnmounted&&(o.instances[a]=null)},g=e=>$n(()=>{if(u===r||i.value!==r||e.el.getRootNode()!==d._container.getRootNode())return;let t=u;u=r;for(let e of c)e(r,t)}),_=Vo(f,Q({},m,t,{onVnodeUnmounted:h,onVnodeMounted:g,onVnodeUpdated:g,ref:l}));return ou(n.default,{Component:_,route:r})||_}}});function ou(e,t){if(!e)return null;let n=e(t);return n.length===1?n[0]:n}var su=au;function cu(e){let t=e.matcher||Ul(e.routes,e),n=e.parseQuery||vl,r=e.stringifyQuery||yl,i=e.history,a=xl(),o=xl(),s=xl(),c=kn(il),l=kn(0),u=il;Tc&&e.scrollBehavior&&`scrollRestoration`in history&&(history.scrollRestoration=`manual`);let d=dc.bind(null,e=>``+e),f=dc.bind(null,Gc),p=dc.bind(null,Kc);function m(e,n){let r,i;_l(e)?(r=t.getRecordMatcher(e),i=n):i=e;let a=t.addRoute(i,r);return l.value++,()=>{a(),l.value++}}function h(e){let n=t.getRecordMatcher(e);n&&(t.removeRoute(n),l.value++)}function g(){t.clearRoutes(),l.value++}function _(){return t.getRoutes().map(e=>e.record)}function v(e){return!!t.getRecordMatcher(e)}function y(e,a){if(l.value,typeof e==`string`){a||=e.startsWith(`/`)?il:c.value;let r=Yc(n,e,a.path),o=t.resolve({path:r.path},a),s=i.createHref(r.fullPath);return Q(r,o,{params:p(o.params),redirectedFrom:void 0,href:s})}a=Q({},a||(e.path!=null&&e.path.startsWith(`/`)&&!(`name`in e&&e.name)?il:c.value));let o;if(e.path!=null)o=Q({},e,{path:Yc(n,e.path,a.path).path});else{let t=Q({},e.params);for(let e in t)t[e]??delete t[e];o=Q({},e,{params:f(t)}),a.params=f(a.params)}let s=t.resolve(o,a),u=e.hash||``;s.params=d(p(s.params));let m=Xc(r,Q({},e,{hash:Vc(u),path:s.path})),h=i.createHref(m);return Q({fullPath:m,hash:u,query:r===yl?bl(e.query):e.query||{}},s,{redirectedFrom:void 0,href:h})}function b(e){return typeof e==`string`?Yc(n,e,c.value.path):Q({},e)}function x(e,t){if(u!==e)return gc(8,{from:t,to:e})}function S(e){return te(e)}function ee(e){return S(Q(b(e),{replace:!0}))}function C(e,t){let n=e.matched[e.matched.length-1];if(n&&n.redirect){let{redirect:r}=n,i=typeof r==`function`?r(e,t):r;return typeof i==`string`&&(i=i.includes(`?`)||i.includes(`#`)?i=b(i):{path:i},i.params={}),Q({query:e.query,hash:e.hash,params:i.path==null?e.params:{}},i)}}function te(e,t){let n=u=y(e),i=c.value,a=e.state,o=e.force,s=e.replace===!0,l=C(n,i);if(l)return te(Q(b(l),{state:typeof l==`object`?Q({},a,l.state):a,force:o,replace:s}),t||n);let d=n;d.redirectedFrom=t;let f;return!o&&Qc(r,i,n)&&(f=gc(16,{to:d,from:i}),D(i,i,!0,!1)),(f?Promise.resolve(f):ne(d,i)).catch(e=>_c(e)?_c(e,2)?e:de(e):le(e,d,i)).then(e=>{if(e){if(_c(e,2))return te(Q({replace:s},b(e.to),{state:typeof e.to==`object`?Q({},a,e.to.state):a,force:o}),t||d)}else e=ie(d,i,!0,s,a);return re(d,i,e),e})}function w(e,t){let n=x(e,t);return n?Promise.reject(n):Promise.resolve()}function T(e){let t=me.values().next().value;return t&&typeof t.runWithContext==`function`?t.runWithContext(e):e()}function ne(e,t){let n,[r,i,s]=wl(e,t);n=Cl(r.reverse(),`beforeRouteLeave`,e,t);for(let i of r)i.leaveGuards.forEach(r=>{n.push(Sl(r,e,t))});let c=w.bind(null,e,t);return n.push(c),ge(n).then(()=>{n=[];for(let r of a.list())n.push(Sl(r,e,t));return n.push(c),ge(n)}).then(()=>{n=Cl(i,`beforeRouteUpdate`,e,t);for(let r of i)r.updateGuards.forEach(r=>{n.push(Sl(r,e,t))});return n.push(c),ge(n)}).then(()=>{n=[];for(let r of s)if(r.beforeEnter){if(pc(r.beforeEnter))for(let i of r.beforeEnter)n.push(Sl(i,e,t));else n.push(Sl(r.beforeEnter,e,t))}return n.push(c),ge(n)}).then(()=>(e.matched.forEach(e=>e.enterCallbacks={}),n=Cl(s,`beforeRouteEnter`,e,t,T),n.push(c),ge(n))).then(()=>{n=[];for(let r of o.list())n.push(Sl(r,e,t));return n.push(c),ge(n)}).catch(e=>_c(e,8)?e:Promise.reject(e))}function re(e,t,n){s.list().forEach(r=>T(()=>r(e,t,n)))}function ie(e,t,n,r,a){let o=x(e,t);if(o)return o;let s=t===il,l=Tc?history.state:{};n&&(r||s?i.replace(e.fullPath,Q({scroll:s&&l&&l.scroll},a)):i.push(e.fullPath,a)),c.value=e,D(e,t,n,s),de()}let E;function ae(){E||=i.listen((e,t,n)=>{if(!he.listening)return;let r=y(e),a=C(r,he.currentRoute.value);if(a){te(Q(a,{replace:!0,force:!0}),r).catch(fc);return}u=r;let o=c.value;Tc&&n.delta&&pl(dl(o.fullPath,n.delta)),ne(r,o).catch(e=>_c(e,12)?e:_c(e,2)?(te(Q(b(e.to),{force:!0}),r).then(e=>{_c(e,20)&&!n.delta&&n.type===`pop`&&i.go(-1,!1)}).catch(fc),Promise.reject()):(n.delta&&i.go(-n.delta,!1),le(e,r,o))).then(e=>{e||=ie(r,o,!1),e&&(n.delta&&!_c(e,8)?i.go(-n.delta,!1):n.type===`pop`&&_c(e,20)&&i.go(-1,!1)),re(r,o,e)}).catch(fc)})}let oe=xl(),se=xl(),ce;function le(e,t,n){de(e);let r=se.list();return r.length?r.forEach(r=>r(e,t,n)):console.error(e),Promise.reject(e)}function ue(){return ce&&c.value!==il?Promise.resolve():new Promise((e,t)=>{oe.add([e,t])})}function de(e){return ce||(ce=!e,ae(),oe.list().forEach(([t,n])=>e?n(e):t()),oe.reset()),e}function D(t,n,r,i){let{scrollBehavior:a}=e;if(!Tc||!a)return Promise.resolve();let o=!r&&ml(dl(t.fullPath,0))||(i||!r)&&history.state&&history.state.scroll||null;return $n().then(()=>a(t,n,o)).then(e=>t===c.value&&e&&ul(e)).catch(e=>t===c.value&&le(e,t,n))}let fe=e=>i.go(e),pe,me=new Set,he={currentRoute:c,listening:!0,addRoute:m,removeRoute:h,clearRoutes:g,hasRoute:v,getRoutes:_,resolve:y,options:e,push:S,replace:ee,go:fe,back:()=>fe(-1),forward:()=>fe(1),beforeEach:a.add,beforeResolve:o.add,afterEach:s.add,onError:se.add,isReady:ue,install(e){e.component(`RouterLink`,eu),e.component(`RouterView`,su),e.config.globalProperties.$router=he,Object.defineProperty(e.config.globalProperties,"$route",{enumerable:!0,get:()=>B(c)}),Tc&&!pe&&c.value===il&&(pe=!0,S(i.location).catch(e=>{}));let t={};for(let e in il)Object.defineProperty(t,e,{get:()=>c.value[e],enumerable:!0});e.provide(bc,he),e.provide(xc,vn(t)),e.provide(Sc,c);let n=e.unmount;me.add(e),e.unmount=function(){me.delete(e),me.size<1&&(u=il,E&&E(),E=null,c.value=il,pe=!1,ce=!1),n()}}};function ge(e){return e.reduce((e,t)=>e.then(()=>T(t)),Promise.resolve())}return he}function lu(e){return document.readyState===`loading`?new Promise(t=>{document.addEventListener(`DOMContentLoaded`,()=>t(e))}):Promise.resolve(e)}var uu=Yr({setup(e,{slots:t}){let n=On(!1);return Di(()=>n.value=!0),()=>n.value?t.default&&t.default({}):t.placeholder&&t.placeholder({})}});function du(e){try{return JSON.parse(e||`{}`)}catch(t){return console.error(`[SSG] On state deserialization -`,t,e),{}}}function fu(e,t,n,r){let{transformState:i,registerComponents:a=!0,useHead:o=!0,rootContainer:s=`#app`}=r??{};async function c(s){let c=r?.hydration?nc(e):tc(e),l;o&&c.use(l=sc());let u=cu({history:Al(t.base),...t}),{routes:d}=t;a&&c.component(`ClientOnly`,uu);let f=[],p={app:c,head:l,isClient:!0,router:u,routes:d,onSSRAppRendered:()=>{},triggerOnSSRAppRendered:()=>Promise.all(f.map(e=>e())),initialState:{},transformState:i,routePath:s};await lu(),p.initialState=i?.(window.__INITIAL_STATE__||{})||du(window.__INITIAL_STATE__),await n?.(p),c.use(u);let m,h=!0;u.beforeEach((e,t,n)=>{(h||m&&m===e.path)&&(h=!1,m=e.path,e.meta.state=p.initialState),n()});let g=p.initialState;return{...p,initialState:g}}return(async()=>{let{app:e,router:t}=await c();await t.isReady(),e.mount(s,!0)})(),c}var pu=`M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20z`,mu={"arrow-right":[`M5 12h14`,`m12 5 7 7-7 7`],book:[`M4 19.5A2.5 2.5 0 0 1 6.5 17H20`,`M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z`],check:[`M20 6 9 17l-5-5`],"check-circle":[pu,`m9 12 2 2 4-4`],code:[`m16 18 6-6-6-6`,`m8 6-6 6 6 6`],download:[`M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4`,`m7 10 5 5 5-5`,`M12 15V3`],"exclamation-circle":[pu,`M12 8v4M12 16h.01`],"exclamation-triangle":[`m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3`,`M12 9v4M12 17h.01`],"info-circle":[pu,`M12 16v-4M12 8h.01`],link:[`M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71`,`M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71`],server:[`M4 3h16a1 1 0 0 1 1 1v6a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1z`,`M4 13h16a1 1 0 0 1 1 1v6a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-6a1 1 0 0 1 1-1z`,`M7 7.5h.01M7 17.5h.01`],spinner:[`M21 12a9 9 0 1 1-6.219-8.56`],tag:[`M12.59 2.59A2 2 0 0 0 11.17 2H4a2 2 0 0 0-2 2v7.17a2 2 0 0 0 .59 1.42l8.7 8.7a2 2 0 0 0 2.82 0l7.18-7.18a2 2 0 0 0 0-2.82z`,`M7 7h.01`],times:[`M18 6 6 18M6 6l12 12`],bars:[`M4 6h16M4 12h16M4 18h16`],github:[`M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.08-1.25-.27-2.48-1-3.5.28-1.15.28-2.35 0-3.5 0 0-1 0-3 1.5-2.64-.5-5.36-.5-8 0C6 2 5 2 5 2c-.3 1.15-.3 2.35 0 3.5A5.403 5.403 0 0 0 4 9c0 3.5 3 5.5 6 5.5-.39.49-.68 1.05-.85 1.65-.17.6-.22 1.23-.15 1.85v4`,`M9 18c-4.51 2-5-2-7-2`],sitemap:[`M10 3h4v5h-4z`,`M3 16h4v5H3z`,`M10 16h4v5h-4z`,`M17 16h4v5h-4z`,`M12 8v4M5 16v-4h14v4M12 12v4`]},hu=[`data-icon`],gu=[`d`],$=Yr({__name:`UiIcon`,props:{name:{}},setup(e){return(t,n)=>(K(),q(`svg`,{class:`inline-block shrink-0 align-[-0.125em]`,width:`1em`,height:`1em`,viewBox:`0 0 24 24`,fill:`none`,stroke:`currentColor`,"stroke-width":`2`,"stroke-linecap":`round`,"stroke-linejoin":`round`,"data-icon":e.name,"aria-hidden":`true`,focusable:`false`},[(K(!0),q(W,null,Li(B(mu)[e.name],(e,t)=>(K(),q(`path`,{key:t,d:e},null,8,gu))),128))],8,hu))}}),_u=[`aria-label`],vu={class:`flex items-center justify-between gap-3 px-4 py-3 border-b border-white/10 shrink-0`},yu={class:`flex-1 overflow-auto p-4`},bu=`a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])`,xu=Yr({__name:`UiDrawer`,props:{modelValue:{type:Boolean},label:{}},emits:[`update:modelValue`],setup(e,{emit:t}){let n=e,r=t,i=On(null),a=null;function o(){r(`update:modelValue`,!1)}function s(e){if(e.key===`Escape`){e.stopPropagation(),o();return}if(e.key!==`Tab`)return;let t=[...i.value.querySelectorAll(bu)],n=t[0]??i.value,r=t[t.length-1]??i.value,a=document.activeElement;e.shiftKey&&(a===n||a===i.value)?(e.preventDefault(),r.focus()):!e.shiftKey&&a===r&&(e.preventDefault(),n.focus())}return gr(()=>n.modelValue,async e=>{e?(a=document.activeElement,await $n(),i.value?.focus()):(a?.focus(),a=null)}),(t,n)=>(K(),oo(jr,{to:`body`},[Y(ns,{name:`ui-drawer`},{default:V(()=>[e.modelValue?(K(),q(`div`,{key:0,class:`fixed inset-0 z-50 flex justify-end`,onKeydown:s},[J(`div`,{class:`absolute inset-0 bg-black/50 backdrop-blur-sm`,onClick:o}),J(`aside`,{ref_key:`panel`,ref:i,role:`dialog`,"aria-modal":`true`,"aria-label":e.label,tabindex:`-1`,class:`relative flex flex-col w-72 h-full bg-[#0d0d14] border-l border-white/10 shadow-2xl overflow-hidden focus:outline-none`},[J(`header`,vu,[Ri(t.$slots,`header`,{},void 0,!0),J(`button`,{type:`button`,class:`text-slate-500 hover:text-white transition-colors`,"aria-label":`Close`,onClick:o},[Y($,{name:`times`,class:`text-sm`})])]),J(`div`,yu,[Ri(t.$slots,`default`,{},void 0,!0)])],8,_u)],32)):go(``,!0)]),_:3})]))}}),Su=(e,t)=>{let n=e.__vccOpts||e;for(let[e,r]of t)n[e]=r;return n},Cu=Su(xu,[[`__scopeId`,`data-v-0a8f9b18`]]),wu={key:0,class:`fixed top-0 left-0 right-0 z-[60] flex items-center justify-center gap-3 px-4 py-1.5 text-xs font-medium bg-amber-500/10 border-b border-amber-500/30 text-amber-300`},Tu=[`href`],Eu={class:`max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`},Du={class:`flex items-center justify-between h-16`},Ou={class:`hidden lg:flex items-center gap-6 text-sm font-medium list-none`},ku={class:`flex items-center gap-3`},Au=[`href`],ju={href:`https://github.com/el-j/nexus-orchestrator`,target:`_blank`,rel:`noopener`,class:`hidden sm:flex items-center gap-1.5 px-3 py-1.5 text-sm border border-white/10 rounded-lg text-slate-300 hover:border-violet-500/50 hover:text-white transition-all`},Mu={class:`flex flex-col gap-1 mt-4`},Nu=Yr({__name:`AppNav`,setup(e){let t=On(!1),n=`/nexus-orchestrator/`,r=[{to:`/`,label:`Home`},{to:`/architecture`,label:`Architecture`},{to:`/downloads`,label:`Downloads`},{to:`/api-reference`,label:`API Reference`},{to:`/getting-started`,label:`Getting Started`},{to:`/guides`,label:`Guides`},{to:`/mcp-integration`,label:`MCP Integration`}];return(e,i)=>(K(),q(W,null,[(K(),q(`div`,wu,[Y($,{name:`exclamation-triangle`,class:`text-amber-400`}),i[3]||=X(` You're viewing `,-1),i[4]||=J(`strong`,{class:`text-amber-200`},`beta / develop`,-1),i[5]||=X(` docs — features may change. `,-1),J(`a`,{href:B(n),class:`underline underline-offset-2 hover:text-white transition-colors`},`View stable docs →`,8,Tu)])),J(`nav`,{class:Ye([`fixed left-0 right-0 z-50 backdrop-blur-md bg-[#050508]/80 border-b border-white/5`,`top-8`])},[J(`div`,Eu,[J(`div`,Du,[Y(B(eu),{to:`/`,class:`flex items-center gap-2 text-lg font-bold`},{default:V(()=>[...i[6]||=[J(`img`,{src:`/nexus-orchestrator/beta/favicon.svg`,alt:`nexusOrchestrator`,class:`w-8 h-8`},null,-1),J(`span`,{class:`text-white`},`nexus-`,-1),J(`span`,{class:`gradient-text`},`orchestrator`,-1)]]),_:1}),J(`ul`,Ou,[(K(),q(W,null,Li(r,e=>J(`li`,{key:e.to},[Y(B(eu),{to:e.to,class:`text-slate-400 hover:text-white transition-colors`,"active-class":`text-violet-400`},{default:V(()=>[X(P(e.label),1)]),_:2},1032,[`to`])])),64))]),J(`div`,ku,[(K(),q(`a`,{key:1,href:B(n),class:`hidden sm:flex items-center gap-1.5 px-2.5 py-1 text-xs border border-violet-500/30 rounded-md text-violet-400 hover:border-violet-400 hover:text-violet-300 transition-all`,title:`Switch to stable docs`},[Y($,{name:`check-circle`,class:`text-xs`}),i[8]||=X(` stable `,-1)],8,Au)),J(`a`,ju,[Y($,{name:`github`,class:`text-xs`}),i[9]||=X(` GitHub `,-1)]),Y(B(eu),{to:`/downloads`,class:`px-3 py-1.5 text-sm font-semibold rounded-lg bg-violet-600 hover:bg-violet-500 text-white transition-colors`},{default:V(()=>[...i[10]||=[X(` Download `,-1)]]),_:1}),J(`button`,{onClick:i[0]||=e=>t.value=!0,class:`lg:hidden p-2 text-slate-400 hover:text-white`,"aria-label":`Open menu`},[Y($,{name:`bars`})])])])]),Y(Cu,{modelValue:t.value,"onUpdate:modelValue":i[2]||=e=>t.value=e,label:`Navigation menu`},{header:V(()=>[...i[11]||=[J(`span`,{class:`text-white font-bold`},[X(`nexus-`),J(`span`,{class:`gradient-text`},`orchestrator`)],-1)]]),default:V(()=>[J(`nav`,Mu,[(K(),q(W,null,Li(r,e=>Y(B(eu),{key:e.to,to:e.to,onClick:i[1]||=e=>t.value=!1,class:`px-4 py-3 rounded-lg text-slate-300 hover:bg-white/5 hover:text-white transition-all`,"active-class":`bg-violet-600/10 text-violet-400`},{default:V(()=>[X(P(e.label),1)]),_:2},1032,[`to`])),64))])]),_:1},8,[`modelValue`])],2),J(`div`,{class:Ye(`h-24`)},null,2)],64))}}),Pu={class:`border-t border-white/5 bg-[#050508] mt-24 py-12`},Fu={class:`max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`},Iu={class:`grid grid-cols-1 md:grid-cols-4 gap-8`},Lu={class:`text-xs font-semibold uppercase tracking-wider text-slate-500`},Ru={class:`space-y-2 list-none p-0`},zu=[`href`],Bu={class:`mt-10 pt-8 border-t border-white/5 flex flex-col sm:flex-row items-center justify-between gap-4`},Vu={class:`text-xs text-slate-600`},Hu={href:`https://github.com/el-j/nexus-orchestrator`,target:`_blank`,rel:`noopener`,class:`text-xs text-slate-500 hover:text-white transition-colors flex items-center gap-1.5`},Uu=Yr({__name:`AppFooter`,setup(e){let t=new Date().getFullYear(),n=[{heading:`Docs`,links:[{label:`Getting Started`,to:`/getting-started`},{label:`Guides`,to:`/guides`},{label:`Architecture`,to:`/architecture`},{label:`API Reference`,to:`/api-reference`},{label:`MCP Integration`,to:`/mcp-integration`}]},{heading:`Download`,links:[{label:`Desktop App`,to:`/downloads`},{label:`CLI + Daemon`,to:`/downloads`},{label:`GitHub Releases`,href:`https://github.com/el-j/nexus-orchestrator/releases`}]},{heading:`Community`,links:[{label:`GitHub`,href:`https://github.com/el-j/nexus-orchestrator`},{label:`Issues`,href:`https://github.com/el-j/nexus-orchestrator/issues`},{label:`Releases`,href:`https://github.com/el-j/nexus-orchestrator/releases`},{label:`License (AGPL-3.0)`,href:`https://github.com/el-j/nexus-orchestrator/blob/main/LICENSE`}]}];return(e,r)=>(K(),q(`footer`,Pu,[J(`div`,Fu,[J(`div`,Iu,[r[0]||=ho(`<div class="md:col-span-1"><div class="text-lg font-bold mb-2"><span class="text-white">nexus-</span><span class="gradient-text">orchestrator</span></div><p class="text-sm text-slate-500"> Local AI task orchestration with multi-provider routing and MCP support. </p></div>`,1),(K(),q(W,null,Li(n,e=>J(`div`,{key:e.heading,class:`space-y-3`},[J(`h4`,Lu,P(e.heading),1),J(`ul`,Ru,[(K(!0),q(W,null,Li(e.links,e=>(K(),q(`li`,{key:e.label},[e.href?(K(),q(`a`,{key:0,href:e.href,target:`_blank`,rel:`noopener`,class:`text-sm text-slate-400 hover:text-violet-400 transition-colors`},P(e.label),9,zu)):(K(),oo(B(eu),{key:1,to:e.to,class:`text-sm text-slate-400 hover:text-violet-400 transition-colors`},{default:V(()=>[X(P(e.label),1)]),_:2},1032,[`to`]))]))),128))])])),64))]),J(`div`,Bu,[J(`p`,Vu,[r[1]||=X(` Built with Go 🔷 + Wails · `,-1),r[2]||=J(`a`,{href:`https://github.com/el-j/nexus-orchestrator/blob/main/LICENSE`,target:`_blank`,rel:`noopener`,class:`text-slate-500 hover:text-violet-400 transition-colors underline decoration-slate-700 underline-offset-2`},` AGPL-3.0 License `,-1),X(` · © `+P(B(t))+` nexus-orchestrator contributors `,1)]),J(`a`,Hu,[Y($,{name:`github`}),r[3]||=X(` View on GitHub `,-1)])])])]))}}),Wu={class:`min-h-screen bg-[#050508] text-[#f0f0f8]`},Gu=Yr({__name:`App`,setup(e){let t=wc();return Di(()=>{let e=new IntersectionObserver(t=>{t.forEach(t=>{t.isIntersecting&&(t.target.classList.add(`visible`),e.unobserve(t.target))})},{threshold:.1}),n=()=>{document.querySelectorAll(`.reveal:not(.visible)`).forEach(t=>e.observe(t))};n(),gr(t,async()=>{await $n(),n()})}),(e,t)=>(K(),q(`div`,Wu,[Y(Nu),J(`main`,null,[Y(B(su))]),Y(Uu)]))}}),Ku=[`aria-label`],qu=[`id`,`aria-selected`,`aria-controls`,`tabindex`,`onClick`],Ju=[`id`,`aria-labelledby`,`hidden`],Yu=Yr({__name:`UiTabs`,props:{tabs:{},label:{}},setup(e){let t=e,n=Xr(),r=On(0),i=On([]);async function a(e){let n=t.tabs.length-1,a={ArrowRight:r.value+1,ArrowLeft:r.value-1,Home:0,End:n}[e.key];a!==void 0&&(e.preventDefault(),r.value=(a+n+1)%(n+1),await $n(),i.value[r.value].focus())}return(t,o)=>(K(),q(`div`,null,[J(`div`,{role:`tablist`,"aria-label":e.label,class:`flex border-b border-white/10`,onKeydown:a},[(K(!0),q(W,null,Li(e.tabs,(e,t)=>(K(),q(`button`,{id:`${B(n)}-tab-${t}`,key:e,ref_for:!0,ref_key:`tabEls`,ref:i,type:`button`,role:`tab`,"aria-selected":r.value===t,"aria-controls":`${B(n)}-panel-${t}`,tabindex:r.value===t?0:-1,class:Ye([`px-4 py-2 text-sm border-b-2 transition-colors`,r.value===t?`text-violet-400 border-violet-500`:`text-slate-400 border-transparent hover:text-slate-200`]),onClick:e=>r.value=t},P(e),11,qu))),128))],40,Ku),(K(!0),q(W,null,Li(e.tabs,(e,i)=>(K(),q(`div`,{id:`${B(n)}-panel-${i}`,key:e,role:`tabpanel`,"aria-labelledby":`${B(n)}-tab-${i}`,hidden:r.value!==i,class:`py-4`},[Ri(t.$slots,`panel-${i}`)],8,Ju))),128))]))}}),Xu={class:`rounded-xl border border-white/10 bg-[#0a0a10] overflow-hidden shadow-2xl shadow-violet-500/10`},Zu={class:`p-5 font-mono text-sm leading-relaxed min-h-[280px]`,"aria-live":`polite`},Qu={key:0,class:`terminal-cursor`},$u=Yr({__name:`TerminalDemo`,setup(e){let t=[{text:`$ nexus-daemon`,type:`cmd`},{text:`  HTTP API   → :63987`,type:`output`},{text:`  MCP Server → :63988`,type:`output`},{text:`  Dashboard  → :63987/ui`,type:`output`},{text:``,type:`blank`},{text:`$ curl -X POST localhost:63987/api/tasks \\`,type:`cmd`},{text:`    -d '{"instruction":"Add auth middleware"}'`,type:`output`},{text:``,type:`blank`},{text:`  {"task_id":"a1b2c3","status":"QUEUED"}`,type:`info`},{text:``,type:`blank`},{text:`  Task routed → LM Studio (codellama)`,type:`output`},{text:`  Completed in 4.2s ✓`,type:`success`}],n=On([]),r=On(!1),i;function a(e){return e.type===`cmd`?`text-violet-400`:e.type===`success`?`text-emerald-400`:e.type===`info`?`text-cyan-400`:e.type===`blank`?`h-3`:`text-slate-400`}function o(){n.value=[],r.value=!1;let e=0;function a(){e>=t.length?(r.value=!0,i=setTimeout(o,4e3)):(n.value.push(t[e]),e++,i=setTimeout(a,e===1?400:200))}a()}return Di(()=>{i=setTimeout(o,800)}),ji(()=>clearTimeout(i)),(e,t)=>(K(),q(`div`,Xu,[t[0]||=ho(`<div class="flex items-center gap-2 px-4 py-3 bg-[#111118] border-b border-white/5"><span class="w-3 h-3 rounded-full bg-red-500/70"></span><span class="w-3 h-3 rounded-full bg-yellow-500/70"></span><span class="w-3 h-3 rounded-full bg-green-500/70"></span><span class="ml-3 text-xs text-slate-500 font-mono">nexus-daemon</span></div>`,1),J(`div`,Zu,[(K(!0),q(W,null,Li(n.value,(e,t)=>(K(),q(`div`,{key:t,class:Ye(a(e))},[X(P(e.text),1),t===n.value.length-1&&!r.value?(K(),q(`span`,Qu,`▋`)):go(``,!0)],2))),128))])]))}}),ed={class:`relative group`},td={class:`!mt-0`},nd=Yr({__name:`CodeBlock`,props:{code:{},language:{}},setup(e){let t=e,n=On(!1);async function r(){try{await navigator.clipboard.writeText(t.code)}catch{let e=document.createElement(`textarea`);e.value=t.code,document.body.appendChild(e),e.select(),document.execCommand(`copy`),document.body.removeChild(e)}n.value=!0,setTimeout(()=>{n.value=!1},2e3)}return(t,i)=>(K(),q(`div`,ed,[J(`pre`,td,[J(`code`,{class:Ye(`language-${e.language}`)},P(e.code),3)]),J(`button`,{onClick:r,class:`absolute top-3 right-3 opacity-0 group-hover:opacity-100 transition-opacity px-2 py-1 text-xs rounded bg-white/10 hover:bg-violet-600/40 text-slate-300 font-mono cursor-pointer`},P(n.value?`✓ copied`:`copy`),1)]))}}),rd=[{value:`10+`,label:`LLM Providers (local, API, subscriptions)`},{value:`46`,label:`MCP tools`},{value:`Live`,label:`Streamed output`},{value:`1`,label:`Project brain per repo`},{value:`0`,label:`Telemetry`}],id=[{icon:`🔀`,title:`Any model, one queue`,desc:`LM Studio, Ollama, OpenAI, Anthropic, Gemini and any OpenAI-compatible endpoint, with discovery, health checks, role-based routing and automatic failover.`},{icon:`🎟️`,title:`Your subscriptions`,desc:`Delegate to Claude Pro/Max through the logged-in claude CLI, and to GitHub Copilot and other editor models through the VS Code model bridge. No API key.`},{icon:`📡`,title:`Live output`,desc:`The reply streams to the UI, VS Code and MCP clients while the model writes it. A failing provider hands over to the next one; partial text never reaches your file.`},{icon:`🧠`,title:`Project brain`,desc:`SQLite FTS5 knowledge per repository, learned from CLAUDE.md, AGENTS.md, GEMINI.md and what agents ingest. Every session starts with a token-budgeted briefing.`},{icon:`📐`,title:`Rules that are enforced`,desc:`.nexus/policy.json: default verification command, file-size limit, tests first, free-text rules. The engine enforces them on its own runs and remembers each outcome.`},{icon:`🗂️`,title:`Plans in any folder`,desc:`PLAN-n / TASK-n files are found anywhere in the project (or in the folders you configure) and linked to each other automatically, whichever agent wrote them.`},{icon:`🔌`,title:`MCP server, 52 tools`,desc:`Claude Code, Claude Desktop, Cursor, Antigravity and VS Code Copilot all use the same tools; wait_for_task streams progress. nexus-cli connect wires up the agents on your machine.`},{icon:`🤝`,title:`Agents report here`,desc:`Agents register, claim a task and report its status through MCP, so what you see is what happened. Hand-edited state is shown as such: a task says who ran it.`},{icon:`🖥️`,title:`Full UI, everywhere`,desc:`Mission Control, Agents, Providers, Projects (activity, plans, history, backlog, brain) and Settings, served by the daemon at /app/ and as a desktop app for macOS, Windows and Linux.`},{icon:`🧩`,title:`VS Code extension`,desc:`Task queue, live output, plan view and brain commands in your editor; shares the editor models with Nexus and connects the editor's own agent (VS Code 1.101+, Antigravity).`},{icon:`🌐`,title:`Standalone CLIs & Microservices`,desc:`Modular binaries: nexus-brain for RAG/MCP, nexus-router for OpenAI-compatible gateway proxy, nexus-runner for verification gates, plus the unified nexus CLI and REST API.`},{icon:`🛡️`,title:`Safe by default`,desc:`Loopback only, origin and host guards, pre-flight context guard (TOO_LARGE), plan-first gate, verification with self-healing turns, zero telemetry.`}],ad=[`LM Studio`,`Ollama`,`OpenAI`,`Anthropic`,`Google Gemini`,`Claude (subscription)`,`GitHub Copilot`,`vLLM / LocalAI`,`Any OpenAI-compatible`],od=[{title:`Start Nexus`,desc:`make start — daemon, REST on :63987, MCP on :63988, full UI at /app/ (or install the desktop app)`},{title:`Connect your agents`,desc:`nexus-cli connect --write adds Nexus to Antigravity, Cursor and Claude Code; the VS Code extension connects its own editor`},{title:`Add a provider`,desc:`LM Studio or Ollama are found automatically; add a cloud key, the claude CLI or the editor models`},{title:`Introduce a project and submit a task`,desc:`make init-project PROJECT=/path/to/repo, then submit via the UI, MCP, CLI or your editor`}],sd=`# From source (Node >= 22 builds the full UI)
make start
# REST      → http://localhost:63987
# Full UI   → http://localhost:63987/app/
# MCP       → http://localhost:63988/mcp

# macOS desktop app, no Gatekeeper dialog
curl -sSfL https://raw.githubusercontent.com/el-j/nexus-orchestrator/main/scripts/install.sh | sh -s -- --desktop`,cd=`# Which agents on this machine can call Nexus? (changes nothing)
nexus-cli connect

# Connect them: Antigravity, Cursor, Claude Code
nexus-cli connect --write

# Teach Nexus a project once
make init-project PROJECT=/path/to/your/repo`,ld=`curl -X POST http://localhost:63987/api/tasks \\
  -H "Content-Type: application/json" \\
  -d '{
    "projectPath": "/path/to/project",
    "targetFile": "auth.go",
    "instruction": "Add JWT auth middleware",
    "command": "execute"
  }'`,ud=`{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "submit_task",
    "arguments": {
      "projectPath": "/path/to/project",
      "targetFile": "auth.go",
      "instruction": "Add JWT auth middleware"
    }
  }
}`,dd=`┌─────────────────────────────────────┐
│         Inbound Adapters            │
│  HTTP API │ MCP (JSON-RPC) │ CLI   │
├─────────────────────────────────────┤
│           Core Services             │
│  OrchestratorService │ Discovery   │
├─────────────────────────────────────┤
│          Port Interfaces            │
│  LLMClient │ TaskRepo │ Session   │
├─────────────────────────────────────┤
│         Outbound Adapters           │
│  LM Studio │ Ollama │ SQLite      │
└─────────────────────────────────────┘`,fd={class:`relative overflow-hidden min-h-[90vh] flex items-center`},pd={class:`max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20 w-full`},md={class:`grid grid-cols-1 lg:grid-cols-2 gap-12 items-center`},hd={class:`flex flex-wrap gap-3 mb-8`},gd={href:`https://github.com/el-j/nexus-orchestrator`,target:`_blank`,rel:`noopener`,class:`inline-flex items-center gap-2 px-5 py-2.5 rounded-lg border border-white/10 hover:border-violet-500/40 text-slate-300 hover:text-white font-semibold text-sm transition-all`},_d={class:`flex flex-wrap gap-4 text-xs text-slate-500`},vd={class:`flex items-center gap-1`},yd={class:`flex items-center gap-1`},bd={class:`flex items-center gap-1`},xd={class:`flex items-center gap-1`},Sd={class:`reveal`},Cd={class:`border-y border-white/5 bg-[#0d0d14] py-6`},wd={class:`max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`},Td={class:`grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-6 text-center`},Ed={class:`text-2xl font-black gradient-text mb-1`},Dd={class:`text-xs text-slate-500`},Od={class:`py-24 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`},kd={class:`grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5`},Ad={class:`text-2xl mb-3`},jd={class:`font-bold text-sm mb-2 text-white group-hover:text-violet-300 transition-colors`},Md={class:`text-xs text-slate-500 leading-relaxed`},Nd={class:`py-16 bg-[#0d0d14] border-y border-white/5`},Pd={class:`max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`},Fd={class:`flex flex-wrap justify-center gap-3 reveal`},Id={class:`py-24 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`},Ld={class:`grid grid-cols-1 lg:grid-cols-2 gap-12 items-start`},Rd={class:`reveal`},zd={class:`space-y-6 list-none p-0`},Bd={class:`flex-shrink-0 w-7 h-7 rounded-full bg-violet-600/20 border border-violet-500/30 text-violet-300 text-xs font-bold flex items-center justify-center`},Vd={class:`font-semibold text-sm text-white mb-1`},Hd={class:`text-xs text-slate-500`},Ud={class:`reveal space-y-3`},Wd={class:`py-16 bg-[#0d0d14] border-y border-white/5`},Gd={class:`max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`},Kd={class:`grid grid-cols-1 lg:grid-cols-2 gap-10 items-center`},qd={class:`reveal`},Jd={class:`reveal font-mono text-xs text-slate-500 bg-[#0a0a10] rounded-xl border border-white/5 p-6`},Yd={class:`!border-0 !bg-transparent !p-0 text-xs`},Xd={class:`py-24 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`},Zd={class:`reveal animated-border rounded-2xl bg-gradient-to-br from-[#14141f] to-[#1a1a2e] p-12 text-center`},Qd={class:`flex flex-wrap justify-center gap-4`},$d={href:`https://github.com/el-j/nexus-orchestrator`,target:`_blank`,rel:`noopener`,class:`px-6 py-3 rounded-xl border border-white/10 hover:border-violet-500/40 text-slate-300 hover:text-white font-bold text-sm transition-all`},ef=Yr({__name:`HomeView`,setup(e){return(e,t)=>(K(),q(`div`,null,[J(`section`,fd,[t[8]||=ho(`<div class="absolute inset-0 -z-10"><div class="absolute inset-0 bg-gradient-to-br from-[#050508] via-[#0d0814] to-[#050508]"></div><div class="absolute top-1/4 left-1/4 w-96 h-96 bg-violet-600/10 rounded-full blur-3xl"></div><div class="absolute bottom-1/4 right-1/4 w-64 h-64 bg-cyan-500/8 rounded-full blur-3xl"></div><div class="absolute inset-0 opacity-[0.03]" style="background-image:linear-gradient(rgba(255, 255, 255, 0.1) 1px, transparent 1px),
              linear-gradient(90deg, rgba(255, 255, 255, 0.1) 1px, transparent 1px);background-size:50px 50px;"></div></div>`,1),J(`div`,pd,[J(`div`,md,[J(`div`,null,[t[7]||=ho(`<div class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-violet-500/30 bg-violet-500/5 text-sm text-violet-300 mb-6"><span class="w-1.5 h-1.5 rounded-full bg-violet-400 animate-pulse"></span> Open Source · AGPL-3.0 · Go 1.27+ </div><h1 class="text-4xl sm:text-5xl xl:text-6xl font-black leading-tight mb-6"> Run AI tasks on<br><span class="gradient-text">any model</span> —<br><span class="text-slate-300">and remember the project.</span></h1><p class="text-lg text-slate-400 leading-relaxed mb-8 max-w-lg"> Nexus runs coding tasks on the models you already have — local, API, or your Claude and Copilot subscriptions — streams the result while it is written, verifies it, and remembers each project. Agents that work on their own report through the same MCP tools, so one place knows what happened. </p>`,3),J(`div`,hd,[Y(B(eu),{to:`/downloads`,class:`inline-flex items-center gap-2 px-5 py-2.5 rounded-lg bg-violet-600 hover:bg-violet-500 text-white font-semibold text-sm transition-all glow-purple hover:scale-105`},{default:V(()=>[Y($,{name:`download`,class:`text-xs`}),t[0]||=X(` Download free `,-1)]),_:1}),J(`a`,gd,[Y($,{name:`github`,class:`text-xs`}),t[1]||=X(` View on GitHub `,-1)]),Y(B(eu),{to:`/getting-started`,class:`inline-flex items-center gap-2 px-5 py-2.5 rounded-lg text-slate-400 hover:text-violet-400 font-semibold text-sm transition-all`},{default:V(()=>[t[2]||=X(` Get Started `,-1),Y($,{name:`arrow-right`,class:`text-xs`})]),_:1})]),J(`div`,_d,[J(`span`,vd,[Y($,{name:`check-circle`,class:`text-emerald-500`}),t[3]||=X(` Open Source`,-1)]),J(`span`,yd,[Y($,{name:`check-circle`,class:`text-emerald-500`}),t[4]||=X(` Zero telemetry`,-1)]),J(`span`,bd,[Y($,{name:`check-circle`,class:`text-emerald-500`}),t[5]||=X(` Local-first`,-1)]),J(`span`,xd,[Y($,{name:`check-circle`,class:`text-emerald-500`}),t[6]||=X(` AGPL-3.0 License`,-1)])])]),J(`div`,Sd,[Y($u)])])])]),J(`section`,Cd,[J(`div`,wd,[J(`div`,Td,[(K(!0),q(W,null,Li(B(rd),e=>(K(),q(`div`,{key:e.label,class:`py-2`},[J(`div`,Ed,P(e.value),1),J(`div`,Dd,P(e.label),1)]))),128))])])]),J(`section`,Od,[t[9]||=J(`div`,{class:`text-center mb-16 reveal`},[J(`h2`,{class:`text-3xl sm:text-4xl font-black mb-4`},[X(` Everything you need to`),J(`br`),J(`span`,{class:`gradient-text`},`orchestrate AI at scale`)]),J(`p`,{class:`text-slate-500 max-w-2xl mx-auto`},` From local LLMs to cloud providers, single tasks to complex pipelines — nexus-orchestrator handles the routing, memory, and orchestration so you can focus on building. `)],-1),J(`div`,kd,[(K(!0),q(W,null,Li(B(id),(e,t)=>(K(),q(`div`,{key:e.title,style:We({transitionDelay:`${t*60}ms`}),class:`reveal rounded-xl border border-white/5 bg-[#0d0d14] hover:border-violet-500/30 hover:bg-[#14141f] p-6 transition-all group cursor-default`},[J(`div`,Ad,P(e.icon),1),J(`h3`,jd,P(e.title),1),J(`p`,Md,P(e.desc),1)],4))),128))])]),J(`section`,Nd,[J(`div`,Pd,[t[10]||=J(`div`,{class:`text-center mb-10 reveal`},[J(`h2`,{class:`text-2xl font-black mb-2`},[X(` Works with the `),J(`span`,{class:`gradient-text`},`models you already use`)]),J(`p`,{class:`text-sm text-slate-500`},` Local or cloud — any OpenAI-compatible endpoint supported `)],-1),J(`div`,Fd,[(K(!0),q(W,null,Li(B(ad),e=>(K(),q(`span`,{key:e,class:`px-4 py-2 rounded-full border border-white/10 text-sm text-slate-400 hover:border-violet-500/40 hover:text-white transition-all bg-[#14141f]`},P(e),1))),128))])])]),J(`section`,Id,[J(`div`,Ld,[J(`div`,Rd,[t[12]||=J(`h2`,{class:`text-3xl font-black mb-6`},[X(` Up and running `),J(`span`,{class:`gradient-text`},`in 60 seconds`)],-1),J(`ol`,zd,[(K(!0),q(W,null,Li(B(od),(e,t)=>(K(),q(`li`,{key:t,class:`flex gap-4`},[J(`span`,Bd,P(t+1),1),J(`div`,null,[J(`div`,Vd,P(e.title),1),J(`div`,Hd,P(e.desc),1)])]))),128))]),Y(B(eu),{to:`/getting-started`,class:`inline-flex items-center gap-2 mt-8 text-sm text-violet-400 hover:text-violet-300 transition-colors font-semibold`},{default:V(()=>[t[11]||=X(` Full installation guide `,-1),Y($,{name:`arrow-right`,class:`text-xs`})]),_:1})]),J(`div`,Ud,[Y(Yu,{tabs:[`Start`,`Connect agents`,`Submit Task`,`MCP (JSON-RPC)`],label:`Quick start`},{"panel-0":V(()=>[Y(nd,{language:`bash`,code:B(sd)},null,8,[`code`])]),"panel-1":V(()=>[Y(nd,{language:`bash`,code:B(cd)},null,8,[`code`])]),"panel-2":V(()=>[Y(nd,{language:`bash`,code:B(ld)},null,8,[`code`])]),"panel-3":V(()=>[Y(nd,{language:`json`,code:B(ud)},null,8,[`code`])]),_:1})])])]),J(`section`,Wd,[J(`div`,Gd,[J(`div`,Kd,[J(`div`,qd,[t[14]||=J(`h2`,{class:`text-2xl font-black mb-4`},[X(` Hexagonal architecture, `),J(`span`,{class:`gradient-text`},`ports & adapters`)],-1),t[15]||=J(`p`,{class:`text-slate-500 text-sm mb-6`},` The core business logic never imports adapter code. All external concerns — LLMs, SQLite, filesystem — are abstracted behind interfaces for maximum testability and replaceability. `,-1),Y(B(eu),{to:`/architecture`,class:`inline-flex items-center gap-2 text-sm text-violet-400 hover:text-violet-300 font-semibold transition-colors`},{default:V(()=>[t[13]||=X(` Explore the architecture `,-1),Y($,{name:`arrow-right`,class:`text-xs`})]),_:1})]),J(`div`,Jd,[J(`pre`,Yd,P(B(dd)),1)])])])]),J(`section`,Xd,[J(`div`,Zd,[t[18]||=J(`h2`,{class:`text-3xl font-black mb-4`},[X(` Ready to orchestrate your `),J(`span`,{class:`gradient-text`},`AI workflows?`)],-1),t[19]||=J(`p`,{class:`text-slate-500 mb-8 max-w-xl mx-auto`},` Download the desktop app or run the headless daemon. Open source, AGPL-3.0 licensed, zero telemetry. `,-1),J(`div`,Qd,[Y(B(eu),{to:`/downloads`,class:`px-6 py-3 rounded-xl bg-violet-600 hover:bg-violet-500 text-white font-bold text-sm transition-all glow-purple hover:scale-105`},{default:V(()=>[...t[16]||=[X(` Download for free → `,-1)]]),_:1}),J(`a`,$d,[Y($,{name:`github`}),t[17]||=X(` View on GitHub `,-1)])])])])]))}}),tf=[{slug:`using-nexus`,title:`Using Nexus`,summary:`Run one orchestrator for all your projects: start it, connect your agents, introduce a project.`,file:`using-nexus.md`},{slug:`how-work-reaches-nexus`,title:`How work reaches Nexus`,summary:`What Nexus really does, the one way in for each thing, and what is not a way in.`,file:`how-work-reaches-nexus.md`},{slug:`delegating-subscriptions`,title:`Delegating to your subscriptions`,summary:`Claude Pro/Max through the claude CLI, Copilot and other editor models through the VS Code bridge.`,file:`delegating-subscriptions.md`},{slug:`streaming`,title:`Live output`,summary:`See the reply while the model writes it: events, where it shows up, what happens on failure.`,file:`streaming.md`},{slug:`rulebased-workflow`,title:`Rule-based workflow`,summary:`The project policy (.nexus/policy.json): verification, file limits, tests first, rules, task memory.`,file:`rulebased-workflow.md`},{slug:`plan-files`,title:`Plans and tasks`,summary:`Where plan and task files may live, how they are found and linked, and how to configure it.`,file:`plan-files.md`},{slug:`vscode-model-bridge`,title:`VS Code model bridge`,summary:`Share the models your editor offers (Copilot and others) with the orchestrator.`,file:`vscode-model-bridge.md`},{slug:`token-economy`,title:`Token economy`,summary:`Spend fewer tokens: lean Claude calls, outlines for big files, history limits, budgets per provider.`,file:`token-economy.md`},{slug:`switching-providers`,title:`Switching providers at a limit`,summary:`A real run: Claude hits its limit, the task moves to a local model, and the cooldown shows.`,file:`switching-providers.md`},{slug:`subscription-bridges`,title:`Subscription bridges`,summary:`Which of your Claude, Copilot and Antigravity subscriptions Nexus can use, and how.`,file:`subscription-bridges.md`},{slug:`standalone-clis`,title:`Standalone CLIs & microservices`,summary:`Run RAG (nexus-brain), LLM Gateway (nexus-router), and Runner Gates (nexus-runner) independently.`,file:`standalone-clis.md`},{slug:`unified-orchestration`,title:`Unified Autonomous Orchestration`,summary:`End-to-end pipeline combining dynamic RAG, affinity routing, TDD harness, and continuous learning.`,file:`unified-orchestration.md`}],nf={"using-nexus":{html:`<h1 id="using-nexusorchestrator-across-all-your-projects">Using nexusOrchestrator across all your projects</h1>
<p>One daemon serves every project and every agent. You set it up once, introduce each project once,
and from then on agents ask the orchestrator for the project&#39;s context instead of you explaining it
again in every session.</p>
<h2 id="1-start-it-once">1. Start it once</h2>
<pre><code class="language-sh">make start      # builds, then runs the daemon with ONE shared database: ~/.nexus/nexus.db
make status     # in another terminal: is it up, and which LLM providers does it see?
</code></pre>
<ul>
<li>The full UI (Mission Control, agents, providers, plans, history, brain, settings) is at
<a href="http://localhost:63987/app/">http://localhost:63987/app/</a>; the root redirects there. <code>make start</code> builds it when Node &gt;= 22 is
active (<code>nvm use</code>); without Node it serves only the light dashboard at <a href="http://localhost:63987/ui">http://localhost:63987/ui</a>
(queue and providers, nothing about agents or history). <code>make web</code> rebuilds the embedded UI by hand.
MCP endpoint: <a href="http://localhost:63988/mcp">http://localhost:63988/mcp</a>.</li>
<li><strong>Mission Control</strong> answers &quot;what is going on right now&quot;. The strip on top counts what runs, what is
queued, what waits for a provider to recover (with the time) and what needs you. Below it, one card per
task that is being worked on: its project, a running timer, the provider and why it was chosen, the agent
turn, the latest step, the verification state and the last lines of the model&#39;s output (it holds still
while the pointer is over it). A card turns amber after three minutes without activity. Switch to compact
rows with <strong>Rows</strong> (remembered). <strong>Next up</strong> says why each queued task is not running, <strong>Needs you</strong>
lists failures of the last day with Retry, and <strong>All history</strong> opens the full list. Press <strong>n</strong> (or
<strong>New task</strong>) to submit a task. The same data is <code>GET /api/missions</code>, the MCP tool <code>get_missions</code> and
<code>nexus-cli missions</code>.</li>
<li>The same UI is the desktop app (<code>make build-gui</code>); the desktop app starts its own daemon, so do not run
it next to <code>make start</code>.</li>
<li>Every way of starting Nexus (<code>make start</code>, a bare <code>nexus-daemon</code>, the desktop app) now uses the
same database, <code>~/.nexus/nexus.db</code>, unless <code>NEXUS_DB_PATH</code> says otherwise. (An older setup with a
<code>nexus.db</code> in the current directory keeps using it until <code>~/.nexus/nexus.db</code> exists.)</li>
<li>Prefer the desktop app or the VS Code extension? They run the same daemon; skip this step.</li>
</ul>
<h2 id="2-connect-your-agents-once">2. Connect your agents once</h2>
<pre><code class="language-sh">make connect                    # shows which agents on this machine can call Nexus (changes nothing)
nexus-cli connect --write       # adds the nexus MCP server to Antigravity, Cursor and Claude Code
</code></pre>
<p>An agent that is not connected cannot use Nexus: it can only edit files and the database around it,
which Nexus then shows as state it never ran. <a href="/nexus-orchestrator/beta/guides/how-work-reaches-nexus/">how-work-reaches-nexus.md</a>
explains what each way in does. The VS Code extension connects the editor&#39;s own agent (below); Claude Desktop
uses <code>{&quot;mcpServers&quot;: {&quot;nexusOrchestrator&quot;: {&quot;url&quot;: &quot;http://localhost:63988/mcp&quot;}}}</code>.</p>
<p><strong>With the VS Code extension installed</strong> the editor&#39;s own agent is connected for you: in VS Code (1.101+)
the extension registers the Nexus server with VS Code&#39;s MCP support (Chat → Configure Tools); in
Antigravity it offers once to add the server to <code>~/.gemini/.../mcp_config.json</code> (setting
<code>nexus.mcp.autoConnect</code>: <code>ask</code>, <code>always</code>, <code>never</code>; command <em>Nexus: Connect This Editor&#39;s Agent</em>).
Reload the window afterwards.</p>
<h2 id="3-introduce-each-project-once">3. Introduce each project once</h2>
<pre><code class="language-sh">make init-project PROJECT=/absolute/path/to/your/repo
</code></pre>
<p>This reads the project&#39;s <code>CLAUDE.md</code> (or <code>.claude/CLAUDE.md</code>), <code>AGENTS.md</code>, <code>GEMINI.md</code>, Copilot instructions, <code>README.md</code> and documentation files under <code>docs/**/*.md</code> (skipping <code>archive/</code>, <code>testdata/</code> and hidden folders), and stores each <code>## Section</code> as
knowledge, classified as architecture, file map, convention, learning or glossary. Notes:</p>
<ul>
<li>Sections with fewer than 20 characters of body are skipped, so a very short <code>CLAUDE.md</code> can
produce <code>entryCount: 0</code>. Check with <code>nexus-cli brain status --project &lt;path&gt;</code>.</li>
<li>Search within a project or across all registered projects using <code>nexus-cli brain search --all &lt;query&gt;</code> or the Web UI &quot;All projects&quot; toggle. Natural-language questions use tokenized FTS5 BM25 search, seamlessly enhanced with vector embeddings and Reciprocal Rank Fusion (RRF) when <code>NEXUS_EMBEDDING_URL</code> is configured.</li>
<li>Add what the agents keep forgetting to instruction or documentation files, then re-run <code>make init-project</code>. Further knowledge can
be added by an agent through the <code>ingest_knowledge</code> tool.</li>
</ul>
<p><code>make init-project</code> also writes <code>.nexus/policy.json</code> (default verification command, file-size limit,
tests-first, your rules); commit it and edit it. See <a href="/nexus-orchestrator/beta/guides/rulebased-workflow/">rulebased-workflow.md</a>.</p>
<h2 id="4-work">4. Work</h2>
<p>Agents pull context instead of you pasting it:</p>
<table>
<thead>
<tr>
<th>Need</th>
<th>MCP tool</th>
</tr>
</thead>
<tbody><tr>
<td>Start-of-session summary for a project</td>
<td><code>get_onboarding_context</code></td>
</tr>
<tr>
<td>Relevant knowledge for the task at hand</td>
<td><code>get_focused_context</code>, <code>search_knowledge</code></td>
</tr>
<tr>
<td>Project knowledge within a token budget</td>
<td><code>get_project_context</code></td>
</tr>
<tr>
<td>Where things live</td>
<td><code>get_file_map</code></td>
</tr>
<tr>
<td>Instructions for the agent itself</td>
<td><code>howto</code>, <code>howto_brief</code></td>
</tr>
</tbody></table>
<p>Two ways to run tasks:</p>
<ul>
<li><strong>Agents coordinate through the queue.</strong> An agent calls <code>register_session</code>, then <code>claim_task</code>,
reports with <code>update_task_status</code> and keeps alive with <code>heartbeat_task</code>. Several agents can share
one queue without taking the same task. <code>delegate_to_nexus</code> hands work to the orchestrator.</li>
<li><strong>The orchestrator runs the task with a model.</strong> Submit with <code>submit_task</code> (or
<code>nexus-submit --project . --target path/file.go --task-file task.md --verify &quot;go test ./...&quot;</code>),
watch it with <code>nexus-cli queue list</code> or the dashboard. Use <code>create_draft</code> and <code>promote_task</code> to
park ideas in the backlog first.</li>
</ul>
<p>Running tasks itself needs at least one LLM provider. LM Studio and Ollama on localhost are found
automatically; for hosted models set <code>NEXUS_ANTHROPIC_API_KEY</code>, <code>NEXUS_OPENAI_API_KEY</code>,
<code>NEXUS_GEMINI_API_KEY</code> or <code>NEXUS_GITHUBCOPILOT_TOKEN</code> before <code>make start</code>. <code>make status</code> lists what the
daemon found. Without a provider the queue and the agent-coordination flow still work.</p>
<h2 id="optional-run-a-model-directly">Optional: run a model directly</h2>
<p><code>nexus-model</code> is a separate, opt-in Go inference service. It does not replace LM Studio or
Ollama. Build it with <code>make build-model</code>, then start it in a terminal:</p>
<pre><code class="language-sh"># Local GGUF file or a compatible safetensors checkpoint directory:
build/native/nexus-model --model /absolute/path/to/model.gguf

# Or explicitly download a compatible model on first start:
build/native/nexus-model --model hf:Qwen/Qwen2.5-Coder-0.5B-Instruct-GGUF:q4_k_m
</code></pre>
<p>The service listens only on loopback, by default at <code>127.0.0.1:63989</code>, and exposes an
OpenAI-compatible API. <code>--addr</code> can select another loopback address and port. While
the model downloads and loads, requests return HTTP 503; stop the process and start it
with another <code>--model</code> to switch. A shutdown during loading exits the service, but the
runtime does not support canceling an in-progress download in-process. Model downloads
are managed and verified by the
<a href="https://github.com/townsendmerino/goinfer">goinfer runtime</a>; check model licenses
and disk and memory requirements first. On Apple Silicon the build includes its Metal
backend; unsupported architectures, quantizations or hardware may fail or use CPU.
Some quantized MLX formats are not supported. The runtime can create model-sized
sidecar files next to local weights. This service is unauthenticated and is intended
only for a trusted local machine.</p>
<p>Register it using the existing provider configuration UI, MCP tool or REST API.
For example, after starting it:</p>
<pre><code class="language-sh">curl -X POST http://127.0.0.1:63987/api/providers/config \\
  -H &#39;Content-Type: application/json&#39; \\
  -d &#39;{&quot;name&quot;:&quot;Nexus Local&quot;,&quot;kind&quot;:&quot;openaicompat&quot;,&quot;baseUrl&quot;:&quot;http://127.0.0.1:63989/v1&quot;,&quot;model&quot;:&quot;nexus-local&quot;,&quot;enabled&quot;:true}&#39;
</code></pre>
<p>If the daemon uses <code>NEXUS_API_TOKEN</code>, include its bearer token in the request. This
first version selects one model at service startup; the existing provider configuration
surfaces connect to it, but do not yet manage its download or lifecycle.</p>
<h2 id="troubleshooting">Troubleshooting</h2>
<table>
<thead>
<tr>
<th>Symptom</th>
<th>Cause</th>
</tr>
</thead>
<tbody><tr>
<td><code>no such module: fts5</code> at start-up</td>
<td>Binary built without <code>CGO_CFLAGS=-DSQLITE_ENABLE_FTS5</code>. The Makefile now sets it; rebuild with <code>make build</code>.</td>
</tr>
<tr>
<td>Queue or knowledge looks empty after a restart</td>
<td>The daemon was started from another folder without <code>NEXUS_DB_PATH</code>. Use <code>make start</code>.</td>
</tr>
<tr>
<td><code>connection refused</code> from <code>nexus-cli</code></td>
<td>Daemon not running: <code>make start</code>.</td>
</tr>
</tbody></table>
<p>To delegate to the models your editor subscriptions provide (Copilot and others), see <a href="/nexus-orchestrator/beta/guides/vscode-model-bridge/">vscode-model-bridge.md</a>.</p>
`,toc:[{id:`1-start-it-once`,label:`1. Start it once`,depth:2},{id:`2-connect-your-agents-once`,label:`2. Connect your agents once`,depth:2},{id:`3-introduce-each-project-once`,label:`3. Introduce each project once`,depth:2},{id:`4-work`,label:`4. Work`,depth:2},{id:`optional-run-a-model-directly`,label:`Optional: run a model directly`,depth:2},{id:`troubleshooting`,label:`Troubleshooting`,depth:2}]},"how-work-reaches-nexus":{html:`<h1 id="what-nexus-does-and-how-work-reaches-it">What Nexus does, and how work reaches it</h1>
<p>Nexus is <strong>not</strong> a window onto what your AI agents are doing. It does four things, and each has one
way in. If an agent does not use that way in, Nexus does not know about the work, whatever the
screens say.</p>
<table>
<thead>
<tr>
<th>What Nexus does</th>
<th>How work gets there</th>
<th>What you see</th>
</tr>
</thead>
<tbody><tr>
<td><strong>Runs a task itself</strong> on one of its providers (a local model, an API, your Claude subscription through the <code>claude</code> CLI, the editor&#39;s Copilot models through the VS Code bridge), writes the result and runs your verification command</td>
<td><code>submit_task</code> (MCP), <code>POST /api/tasks</code>, <code>nexus-submit</code>, the UI form</td>
<td>The task moves QUEUED → PROCESSING → COMPLETED; its log says <code>completed via &lt;provider&gt;</code>, the API field <code>ranBy</code> names the provider, live text streams while the model writes</td>
</tr>
<tr>
<td><strong>Lets an agent report its own work</strong> as a task</td>
<td>the agent registers (<code>register_session</code>), claims a task (<code>claim_task</code>), reports (<code>update_task_status</code>)</td>
<td>The task carries the agent&#39;s session; Nexus did not run it, the UI says &quot;Status set by an agent&quot;</td>
</tr>
<tr>
<td><strong>Watches</strong> what some agents do</td>
<td>nothing to do: it reads Claude Code&#39;s transcripts, Continue and network activity</td>
<td>Activity feed and Projects (only for agents it can read)</td>
</tr>
<tr>
<td><strong>Remembers a project</strong> (the brain): architecture, conventions, file map, what was tried</td>
<td><code>init_project</code>, <code>ingest_knowledge</code>, <code>search_knowledge</code>, <code>get_onboarding_context</code>; with <code>&quot;remember&quot;: true</code> in the policy, finished tasks are remembered too</td>
<td>Project Brain, and the briefing every new session gets</td>
</tr>
</tbody></table>
<h2 id="what-is-not-a-way-in">What is <em>not</em> a way in</h2>
<ul>
<li>Editing <code>.claude/orchestrator.json</code>, the plan and task markdown files, or the SQLite database by
hand. Plan files are read (see <a href="/nexus-orchestrator/beta/guides/plan-files/">plan-files.md</a>) and shown, but nothing is <em>executed</em>
or <em>remembered</em> because a file changed. A task an agent sets to &quot;in progress&quot; in the database is
only a label: no worker picks it up, no provider is involved, no brain entry is written.</li>
<li>Having an agent installed. The VS Code extension lists the agents it sees in the editor; that
is presence, not work.</li>
</ul>
<h2 id="connect-the-agents">Connect the agents</h2>
<p>An agent calls Nexus through MCP. Check which agents on this machine can:</p>
<pre><code class="language-sh">make connect                       # or: nexus-cli connect      (changes nothing)
nexus-cli connect --write          # adds the nexus server to each agent&#39;s MCP config
nexus-cli connect --write --agent antigravity
</code></pre>
<p>It knows Antigravity (<code>~/.gemini/.../mcp_config.json</code>, through the <code>nexus-mcp-stdio</code> proxy), Cursor
(<code>~/.cursor/mcp.json</code>) and Claude Code (<code>claude mcp add</code>). Other servers in a config stay, the
previous file is kept as <code>&lt;file&gt;.nexus-backup</code>, and a config that is not valid JSON is never touched.
Restart the agent afterwards. With the VS Code extension installed this is done for the editor&#39;s own
agent: VS Code (1.101+) gets the server through its MCP support, and Antigravity is offered the config
change once (<em>Nexus: Connect This Editor&#39;s Agent</em>, setting <code>nexus.mcp.autoConnect</code>).</p>
<p>Then tell the agent to use it. <code>nexus init</code> (the <code>init_project</code> tool) writes the rule into the project&#39;s
<code>.nexus/policy.json</code>, which every session receives in its briefing: <em>report progress through the Nexus
tools; never edit the Nexus database or task states by hand.</em> For an existing policy add that rule
yourself.</p>
<h2 id="a-working-session-end-to-end">A working session, end to end</h2>
<ol>
<li><code>get_onboarding_context</code> for the project: stack, rules, active plan, plan files, what was learned.</li>
<li><code>register_session</code>, then <code>claim_task</code> for the task, or <code>submit_task</code> to have Nexus run it.</li>
<li>Work. <code>update_task_status</code> with a short result when done.</li>
<li><code>ingest_knowledge</code> (kind <code>learning</code>) for anything the next session should know.</li>
</ol>
`,toc:[{id:`what-is-not-a-way-in`,label:`What is _not_ a way in`,depth:2},{id:`connect-the-agents`,label:`Connect the agents`,depth:2},{id:`a-working-session-end-to-end`,label:`A working session, end to end`,depth:2}]},"delegating-subscriptions":{html:`<h1 id="delegating-to-your-ai-subscriptions">Delegating to your AI subscriptions</h1>
<p>Nexus can hand tasks to the subscriptions you already pay for, without API keys. There are two
routes.</p>
<h2 id="claude-pro-max-through-the-claude-command-line-tool">Claude Pro / Max: through the <code>claude</code> command-line tool</h2>
<p>If <code>claude</code> is installed and logged in on this machine (<code>claude</code> once, then <code>/login</code>), Nexus can run
it for each task: the prompt goes to <code>claude -p</code> on stdin and the printed reply is the result.</p>
<ul>
<li><p><strong>From discovery</strong>: the scan finds <code>claude</code> and <code>copilot</code> on the PATH (status <code>installed</code>). Promote
them in the Discovery panel, or <code>promote_provider</code> over MCP, or
<code>POST /api/providers/promote/{id}</code>.</p>
</li>
<li><p><strong>In the UI</strong>: open <strong>Providers → Add Provider</strong>, select <strong>CLI Tool (Claude / Copilot subscription)</strong>,
and enter the command line (<code>claude -p --output-format stream-json</code> or <code>copilot -s --no-ask-user</code>).</p>
</li>
<li><p><strong>By hand</strong>: add a provider config of kind <code>cli</code> whose <code>baseUrl</code> is the command line:</p>
<pre><code class="language-sh">curl -X POST localhost:63987/api/providers/config -H &#39;Content-Type: application/json&#39; -d &#39;{
  &quot;kind&quot;: &quot;cli&quot;, &quot;name&quot;: &quot;Claude (subscription)&quot;, &quot;baseUrl&quot;: &quot;claude -p --output-format stream-json&quot;,
  &quot;model&quot;: &quot;sonnet&quot;, &quot;enabled&quot;: true }&#39;
</code></pre>
</li>
</ul>
<h3 id="usage-and-quota-output-format-stream-json">Usage and quota: <code>--output-format stream-json</code></h3>
<p>Promoting the discovered Claude CLI creates the command line
<code>claude -p --output-format stream-json</code>. In that mode Nexus reads more than the text:</p>
<ul>
<li><strong>Live text</strong>: the reply streams as the model writes it, instead of arriving as one chunk.</li>
<li><strong>Usage</strong>: input, output and cached tokens and the list-price cost of every call.</li>
<li><strong>The plan&#39;s own quota reading</strong> (<code>rate_limit_event</code>): which window (<code>five_hour</code>, <code>seven_day</code>), how much
is used (<code>utilization</code>, 0 to 1) and when it resets. No API key is needed for this; it is what the
client itself reports.</li>
<li><strong>Typed limit errors</strong>: a refused call (limit reached) becomes a rate-limit or quota error with the reset
time, so the engine skips the provider until then instead of failing every task.</li>
</ul>
<p>The call is made lean: no tools, no saved session, no slash commands, no settings and no MCP servers
(<code>--tools &quot;&quot;</code>, <code>--no-session-persistence</code>, <code>--disable-slash-commands</code>, <code>--setting-sources &quot;&quot;</code>,
<code>--strict-mcp-config</code>), because Nexus runs its own tool loop and uses Claude as a completion engine. Your own
hooks, plugins, memory files and skills would otherwise be loaded into every call: measured with claude
2.1.301, a one-word call read about <strong>15 500 input tokens</strong> with a typical setup and about <strong>3 700</strong> with
these flags (76 % fewer; cost per call about half). Your login is not a setting, so the subscription still
applies. Flags you already put in the command are not repeated. A command line
without <code>--output-format stream-json</code> keeps the old behaviour (plain text on stdout).</p>
<p>The error shapes for a refused call are modelled on the fields the client prints for a successful one;
they have not been captured from a real refusal yet.</p>
<h2 id="github-copilot-through-the-copilot-cli-or-the-vs-code-bridge">GitHub Copilot: through the <code>copilot</code> CLI or the VS Code bridge</h2>
<ul>
<li><strong>Headless CLI (<code>copilot</code>)</strong>: promoting a discovered <code>copilot</code> binary (or adding a <code>cli</code> provider for
<code>copilot</code>) runs <code>copilot -s --no-ask-user --no-color</code> with the prompt on stdin (plus <code>--model &lt;model&gt;</code>
when configured; <code>auto</code> lets Copilot pick). Do not add <code>-p</code>: Copilot&#39;s <code>-p</code> wants the prompt text as its
value and fails with &quot;a value is required&quot; when the prompt arrives on stdin, so Nexus drops a bare <code>-p</code>
from older configs. Tools that need approval stay denied. Quota, rate-limit and authentication errors
printed by the CLI are classified as typed provider errors so routing cools down or switches providers
automatically. Verified against <code>@github/copilot</code> 1.0.100.</li>
<li><strong>VS Code model bridge (<code>vscode.lm</code>)</strong>: the VS Code extension can share whatever models your editor offers
(Copilot and others) with Nexus. See <a href="/nexus-orchestrator/beta/guides/vscode-model-bridge/">vscode-model-bridge.md</a>. Each model shows up as
a provider named <code>vscode-&lt;vendor&gt;-&lt;model&gt;</code>, with the context length the editor reports, and quota/rate-limit
or auth errors returned mid-stream carry their HTTP status (<code>429</code>, <code>403</code>) into the routing engine.</li>
<li><strong>Antigravity IDE note</strong>: Antigravity IDE 2.5.5 bundles no <code>languageModelChatProviders</code> extension and does
not expose <code>vscode.lm</code> models to extensions; use MCP pull delegation (<code>claim_task</code> / <code>update_task_status</code>)
for Antigravity sessions (see <a href="/nexus-orchestrator/beta/guides/subscription-bridges/">subscription-bridges.md</a>).</li>
</ul>
<h3 id="things-to-know">Things to know</h3>
<ul>
<li>Only known tools may run: <code>claude</code>, <code>copilot</code>, <code>aichat</code>, <code>llm</code>, <code>gemini</code>, <code>codex</code>. Add more executable names
with <code>NEXUS_CLI_PROVIDERS=mytool,other</code> (the config API must not become a way to run any program).</li>
<li>The tool runs in an empty temporary directory, so an agentic CLI cannot touch a project; Nexus
still writes the result and runs your verification command itself.</li>
<li><code>ANTHROPIC_API_KEY</code> and <code>ANTHROPIC_AUTH_TOKEN</code> are removed from the environment of <code>claude</code> in
stream-json mode: with an API key set, <code>claude</code> bills the API instead of your subscription.</li>
<li>Subscription limits apply; a call the client refuses fails the task and the fallback chain moves on.</li>
<li>Use this for your own work on your own machine, with the real vendor program. Nexus never reads or
copies the login; see <a href="/nexus-orchestrator/beta/guides/subscription-bridges/">subscription-bridges.md</a> for the terms.</li>
</ul>
`,toc:[{id:`claude-pro-max-through-the-claude-command-line-tool`,label:`Claude Pro / Max: through the claude command-line tool`,depth:2},{id:`usage-and-quota-output-format-stream-json`,label:`Usage and quota: --output-format stream-json`,depth:3},{id:`github-copilot-through-the-copilot-cli-or-the-vs-code-bridge`,label:`GitHub Copilot: through the copilot CLI or the VS Code bridge`,depth:2},{id:`things-to-know`,label:`Things to know`,depth:3}]},streaming:{html:`<h1 id="live-output-while-a-task-runs">Live output while a task runs</h1>
<p>While a model writes its reply, the daemon publishes it on the event stream (<code>GET /api/events</code>,
server-sent events) next to the usual task status events. Subscribe once and you see the text as
it is generated instead of waiting for the task to finish.</p>
<h2 id="events">Events</h2>
<table>
<thead>
<tr>
<th><code>type</code></th>
<th>Fields</th>
<th>Meaning</th>
</tr>
</thead>
<tbody><tr>
<td><code>task.restart</code></td>
<td><code>taskId</code></td>
<td>A new attempt starts: throw away the text you collected for this task so far.</td>
</tr>
<tr>
<td><code>task.chunk</code></td>
<td><code>taskId</code>, <code>text</code>, <code>seq</code></td>
<td>The next piece of the reply. <code>seq</code> counts from 1 within an attempt.</td>
</tr>
</tbody></table>
<p>A restart is sent before <strong>every</strong> attempt: the first try, a retry, the next provider in the
fallback chain after a failure, and each turn of an agentic task. So a client needs only one rule:
on <code>task.restart</code> clear the buffer, on <code>task.chunk</code> append <code>text</code>.</p>
<h2 id="replaying-task-statuses">Replaying task statuses</h2>
<p>Task status notifications have an increasing numeric SSE <code>id:</code> and JSON <code>id</code>. This includes
the existing status-type notification emitted by a successful task metadata edit, even when
the status is unchanged; it is recorded atomically with the edit. To start at the
current position, get <code>{&quot;id&quot;: N}</code> from <code>GET /api/events/latest</code>, then subscribe with
<code>GET /api/events?since=N</code>. On reconnect, send the last processed ID as <code>Last-Event-ID</code>;
the header takes precedence over <code>since</code>. Cursors must be non-negative integers. Both
endpoints use the existing API authentication and origin policy.</p>
<p>Replay returns retained status notifications after the cursor in ID order, then follows live
events. Delivery is at least once: save the last processed ID and deduplicate by ID. If the
cursor is older than retained history, a named <code>replay-gap</code> event reports <code>since</code>, <code>oldestId</code>
and <code>latestId</code>; reconcile affected tasks using <code>GET /api/tasks/{id}</code> rather than assuming
the replay is complete. A gap can also occur within the retained range after a clock adjustment.
<code>oldestId</code> is zero when no events remain. The high-water mark
survives a restart, including when all retained events have expired.</p>
<p>A quiet stream sends the comment line <code>: keep-alive</code> every 15 seconds, so a proxy or client with an idle limit does not close it; clients ignore comment lines (EventSource does).</p>
<p>Retention defaults to 10,000 status events or 24 hours, whichever limit is reached first.
Set <code>NEXUS_EVENT_REPLAY_MAX_EVENTS</code> to a positive integer and
<code>NEXUS_EVENT_REPLAY_MAX_AGE</code> to a Go duration of at least <code>1ms</code>, such as <code>24h</code>, to configure it.
Without a cursor the stream begins at the current high-water mark and remains a live feed.
Status wakeups and periodic catch-up are resolved through the journal in commit order; duplicate, stale or uncommitted
wakeups are logged and do not produce status frames. A store read failure closes the stream (or
returns 503 before it starts); it never falls back to unnumbered status frames. <code>task.chunk</code>,
<code>task.restart</code> and non-status <code>task.updated</code> events remain live-only and unnumbered.</p>
<h2 id="where-you-see-it">Where you see it</h2>
<ul>
<li><strong>VS Code</strong>: the <code>Nexus Live Output</code> channel (command <code>Nexus: Show Live Task Output</code>) prints each
running task&#39;s text under a <code>[task-id]</code> header and marks a restart with a line. Turn it off with
<code>nexus.liveOutput.enabled</code>.</li>
<li><strong>Desktop / web UI</strong>: the task detail drawer shows a &quot;Live output&quot; block while the task is
processing.</li>
<li><strong>REST</strong>: subscribe to <code>GET /api/events</code> yourself.</li>
<li><strong>MCP</strong>: the <code>wait_for_task</code> tool blocks until the task has finished. Send <code>_meta.progressToken</code>
in the <code>tools/call</code> request and <code>Accept: text/event-stream</code>, and the response becomes an event
stream: one <code>notifications/progress</code> per piece of the reply (<code>message</code> is the text, <code>progress</code>
counts up, a restart sends <code>↻ new attempt</code>), then the normal result as the last event. Without
the token or the header you get plain JSON when the task ends. A timeout (<code>timeoutSeconds</code>,
default 300, max 3600) returns the task as it is with <code>&quot;timedOut&quot;: true</code>; call it again to keep
waiting. The legacy <code>/sse</code> transport and <code>nexus-mcp-stdio</code> return the final result only.</li>
</ul>
<h2 id="guarantees-and-limits">Guarantees and limits</h2>
<ul>
<li>The default task result and target-file behavior are unchanged. When <code>captureOutput: true</code> was
explicitly requested for a single-shot task, Nexus separately persists the exact final extracted
output after successful verification/correction; see the <a href="https://github.com/el-j/nexus-orchestrator/blob/main/docs/api-reference.md#get-captured-task-output">durable output contract</a>.</li>
<li>Live <code>task.chunk</code> text is lossy progress, may include an attempt later replaced by a retry or
correction, and is never the durable result. Subscribers can miss chunks; do not reconstruct or
treat an SSE buffer as final output. Only a connected subscriber sees those live events.</li>
<li>A subscriber that reads too slowly may miss events (the hub drops instead of blocking). A gap in
<code>seq</code> tells you so; the finished task still holds the full result.</li>
<li>Pieces that arrive within 50 ms of each other are joined into one chunk.</li>
<li>A provider that cannot stream sends its whole reply as one chunk after it finishes.</li>
<li>Providers that stream: OpenAI-compatible endpoints (OpenAI, the VS Code model bridge and other
servers speaking <code>stream: true</code>), Ollama, Anthropic (Messages API <code>stream</code>), Gemini
(<code>streamGenerateContent?alt=sse</code>) and LM Studio.</li>
<li>A server that ignores the stream request and answers with a normal JSON reply still works: its
reply arrives as one chunk.</li>
<li>A stream that ends without its terminator (<code>[DONE]</code> / <code>done</code> / <code>message_stop</code> / a Gemini
<code>finishReason</code>) counts as a failure, so the next provider takes over and a <code>task.restart</code>
precedes its text.</li>
<li>The same holds when no session store is configured (the single-prompt path): a provider that
can stream receives the prompt as one user message and streams its reply.</li>
</ul>
<h2 id="real-service-contract-checks">Real-service contract checks</h2>
<p>Unit tests drive deterministic local SSE servers. Before a release, run the opt-in real-service
contract checks by supplying credentials or a local endpoint:</p>
<pre><code class="language-sh">NEXUS_TEST_ANTHROPIC_KEY=sk-ant-... go test -v -run TestAnthropic_ChatStream_RealContract ./internal/adapters/outbound/llm_anthropic/
NEXUS_TEST_GEMINI_KEY=AIza...       go test -v -run TestGemini_ChatStream_RealContract ./internal/adapters/outbound/llm_gemini/
NEXUS_TEST_LMSTUDIO_URL=http://127.0.0.1:1234 go test -v -run TestLMStudio_ChatStream_RealContract ./internal/adapters/outbound/llm_lmstudio/
</code></pre>
`,toc:[{id:`events`,label:`Events`,depth:2},{id:`replaying-task-statuses`,label:`Replaying task statuses`,depth:2},{id:`where-you-see-it`,label:`Where you see it`,depth:2},{id:`guarantees-and-limits`,label:`Guarantees and limits`,depth:2},{id:`real-service-contract-checks`,label:`Real-service contract checks`,depth:2}]},"rulebased-workflow":{html:`<h1 id="rule-based-workflow-nexuspolicyjson">Rule-based workflow: <code>.nexus/policy.json</code></h1>
<p>A project states its working rules once, in the repository. From then on every agent and every
model that works on the project through the orchestrator gets the same rules, including a fresh
session that remembers nothing.</p>
<pre><code class="language-json">{
  &quot;version&quot;: 1,
  &quot;verify&quot;: &quot;go vet ./... &amp;&amp; go test ./...&quot;,
  &quot;maxFileLines&quot;: 500,
  &quot;testsFirst&quot;: true,
  &quot;remember&quot;: true,
  &quot;rules&quot;: [&quot;Plan first, then one small step at a time.&quot;, &quot;Document every exported item.&quot;]
}
</code></pre>
<p><code>make init-project PROJECT=/path</code> (or <code>brain init</code>, or the <code>init_project</code> MCP tool) creates this file
for a stack-appropriate default when it is missing. It never overwrites an existing file. Commit it.</p>
<h2 id="what-each-field-does">What each field does</h2>
<table>
<thead>
<tr>
<th>Field</th>
<th>Effect</th>
<th>Enforced?</th>
</tr>
</thead>
<tbody><tr>
<td><code>verify</code></td>
<td>Default verification command for tasks that do not set their own. Self-healing re-prompts on failure; an agentic task cannot <code>finish</code> until it passes.</td>
<td>Yes, every task</td>
</tr>
<tr>
<td><code>maxFileLines</code></td>
<td>A source-file write that would exceed the limit is refused and the model is told to split it.</td>
<td>Yes, agentic tasks</td>
</tr>
<tr>
<td><code>testsFirst</code></td>
<td>Source-file writes and edits are refused until the run has written a test file.</td>
<td>Yes, agentic tasks</td>
</tr>
<tr>
<td><code>remember</code></td>
<td>After each completed or failed task a short entry (outcome, instruction, target, verification command) is stored in the project knowledge, newest 30 kept.</td>
<td>Yes</td>
</tr>
<tr>
<td><code>rules</code></td>
<td>Free text, shown to the model verbatim in every task prompt and in the onboarding.</td>
<td>Advisory (the model must follow)</td>
</tr>
<tr>
<td><code>quotaThreshold</code></td>
<td>Share (0 to 1, default 0.9) of a provider&#39;s plan allowance at which routing tries the other providers of the chain first. It uses the plan&#39;s own reading, where the provider&#39;s client reports it (today <code>claude</code> in stream-json mode); a provider is never removed, only tried later, and a task that names its provider is left alone.</td>
<td>Yes, every task</td>
</tr>
<tr>
<td><code>ladder</code></td>
<td>Per role, the models it may use, <strong>cheapest first</strong>, as <code>provider/model</code> patterns (<code>*</code> matches anything), for example <code>&quot;coder&quot;: [&quot;Ollama/*&quot;, &quot;Anthropic/claude-sonnet*&quot;, &quot;Anthropic/claude-opus*&quot;]</code>. A task starts on the first rung that is available (not cooling down, under <code>quotaThreshold</code>); a failed verification asks the next rung up for the correction instead of the same model; providers outside the ladder come after its rungs. The key <code>default</code> serves roles without an entry. A task that names its provider is left alone.</td>
<td>Yes, every task</td>
</tr>
<tr>
<td><code>contextBudget</code>, <code>historyBudget</code></td>
<td>Token caps for a task&#39;s context files and for the session history sent with it (0 = no cap). Over the cap the largest files become outlines, then are shortened, each marked; old messages are dropped first. See <a href="/nexus-orchestrator/beta/guides/token-economy/">token-economy.md</a>.</td>
<td>Yes, every task</td>
</tr>
<tr>
<td><code>budgets</code></td>
<td>Per provider name, the tokens (input plus output, from the usage ledger) it may use per local day: <code>{&quot;Claude (subscription)&quot;: {&quot;dailyTokens&quot;: 300000}}</code>. A provider over its budget is skipped until the next local midnight like one that hit a limit; if every candidate is over budget the task waits, and it starts again within a minute once the budget is raised or removed. Needs the usage ledger (it is on by default in the daemon).</td>
<td>Yes, every task</td>
</tr>
<tr>
<td><code>planFiles</code></td>
<td>Where the project keeps its plan and task markdown files (<code>plans</code>, <code>tasks</code> folders, <code>discover</code>); see <a href="/nexus-orchestrator/beta/guides/plan-files/">plan-files.md</a>.</td>
<td>Used by onboarding and the editor</td>
</tr>
</tbody></table>
<p>Test and source files are told apart by name and directory (<code>*_test.go</code>, <code>*.test.ts</code>, <code>*.spec.*</code>,
<code>test_*.py</code>, <code>tests/</code>, <code>__tests__/</code>, <code>e2e/</code> are tests; documentation, configuration, fixtures and
<code>testdata/</code> are neither and are never refused). Limits keep the file cheap to send: at most 30 rules
of 300 characters, 64 KB.</p>
<p>A policy that exists but cannot be used (invalid JSON, an unknown field such as a misspelt
<code>maxFileLine</code>, a bad value) is never skipped silently: the task fails before any model call with the
reason, and the onboarding shows the problem.</p>
<h2 id="what-a-model-receives">What a model receives</h2>
<p>For every task the engine puts in front of the instruction, in this order:</p>
<ol>
<li>A briefing of the project (stack, active plan, task counts, architecture, conventions), at most
800 tokens and at most one eighth of the model&#39;s context window. Models with a context window
under 4000 tokens get no briefing, only the rules.</li>
<li>The rules block built from the policy (stated once).</li>
<li><code>## Task</code> and the instruction.</li>
</ol>
<p>Session history is capped to the newest 20 messages, so a long-running project does not grow the prompt.</p>
<p>A fresh session that is not run by the orchestrator (an editor agent) gets the same rules by calling
<code>get_onboarding_context</code>; they come first so a tight token budget cuts the tail, not the rules.</p>
<h2 id="what-this-does-not-do">What this does not do</h2>
<ul>
<li>It does not control an agent that edits files itself (for example Claude Code in your editor):
those agents only receive the rules as advice through the onboarding. To have them enforced, hand
the work to the orchestrator (<code>submit_task</code>, <code>agentic: true</code>).</li>
<li><code>maxFileLines</code> and <code>testsFirst</code> apply to agentic tasks. A single-shot task writes one target file;
it gets the default <code>verify</code>, the rules text and the self-healing loop.</li>
<li>&quot;Document everything&quot; and &quot;black-box tests&quot; are rules the model is told, not checks. Put what can
be checked into <code>verify</code> (a linter, a doc-comment check, the e2e suite).</li>
</ul>
`,toc:[{id:`what-each-field-does`,label:`What each field does`,depth:2},{id:`what-a-model-receives`,label:`What a model receives`,depth:2},{id:`what-this-does-not-do`,label:`What this does not do`,depth:2}]},"plan-files":{html:`<h1 id="plans-and-tasks-where-the-files-live">Plans and tasks: where the files live</h1>
<p>An agent plans in markdown files. Nexus reads them so the VS Code <strong>Workspace Agents</strong> view, the
daemon&#39;s onboarding context and every new session know the active plan and what is left to do. The
files may sit in any folder and be written by any agent (Claude, Gemini, Copilot, a person); nothing
needs an <code>orchestrator.json</code>.</p>
<h2 id="what-is-found-by-itself">What is found by itself</h2>
<p>Without any configuration, in this order (the first file with an id wins):</p>
<ol>
<li><code>.claude/plans</code>, <code>.claude/tasks</code>, <code>.nexus/plans</code>, <code>.nexus/tasks</code>;</li>
<li>anywhere else in the project (up to six levels deep): a markdown file whose name is <code>PLAN-n…</code> or
<code>TASK-n…</code>, whose folder is called <code>plans</code>/<code>plan</code> or <code>tasks</code>/<code>task</code>, or whose front matter says
<code>type: plan</code> or <code>type: task</code>.</li>
</ol>
<p><code>node_modules</code>, <code>vendor</code>, build output and hidden folders (except <code>.claude</code>, <code>.nexus</code>, <code>.github</code>)
are not searched; <code>README.md</code>, <code>index.md</code> and <code>CHANGELOG.md</code> are never plans.</p>
<h2 id="telling-nexus-where-they-are">Telling Nexus where they are</h2>
<p>If the project keeps plans and tasks elsewhere under free file names, say so in <code>.nexus/policy.json</code>
(committed, so every tool and teammate agrees):</p>
<pre><code class="language-json">{
  &quot;planFiles&quot;: {
    &quot;plans&quot;: [&quot;design/specs&quot;],
    &quot;tasks&quot;: [&quot;design/work&quot;],
    &quot;discover&quot;: true
  }
}
</code></pre>
<ul>
<li><code>plans</code> / <code>tasks</code>: project-relative folders; every markdown file in them (three levels deep) is a
plan or a task, whatever it is called. Paths must stay inside the project.</li>
<li><code>discover</code> (default <code>true</code>): also search the whole project as above. <code>false</code> limits the search to
the listed folders (or to the defaults when none are listed).</li>
</ul>
<p>In VS Code you can do the same without editing JSON: <strong>Nexus: Choose Plan and Task Folders</strong> (add a
folder with a folder picker, remove one, switch the project-wide search, open <code>policy.json</code>), or the
user settings <code>nexus.planFiles.plans</code>, <code>nexus.planFiles.tasks</code>, <code>nexus.planFiles.discover</code>, which are
added to the project&#39;s. The view shows which folders it read in the tooltip of the project node.</p>
<h2 id="what-is-read-from-a-file">What is read from a file</h2>
<p>Front matter when present (<code>id</code>, <code>title</code>, <code>status</code>, <code>role</code>, <code>planId</code> / <code>plan</code> / <code>plan_id</code>, and for a
plan <code>tasks: [TASK-1, TASK-2]</code> or a <code>- item</code> list). Otherwise: the id from the file name
(<code>TASK-010-foo.md</code> → <code>TASK-010</code>, else the file name), the title from the first <code>#</code> heading (a leading
<code>TASK-010 —</code> is dropped), the status from a <code>Status:</code> or <code>**Status:**</code> line.</p>
<p>Active plan: the plan <code>orchestrator.json</code> names if there is one, else a plan whose status is
active / in progress / doing / wip, else the newest plan that is not done.</p>
<h2 id="how-tasks-are-linked-to-plans">How tasks are linked to plans</h2>
<p>A task belongs to the first of these that applies:</p>
<ol>
<li>the plan it names (<code>planId</code>, <code>plan</code> or <code>plan_id</code>, matched against a plan&#39;s id or file name),</li>
<li>the plan that lists it in its front matter,</li>
<li>the plan whose name its folder carries (<code>tasks/PLAN-2/TASK-5.md</code>),</li>
<li>the first <code>PLAN-n</code> its text mentions,</li>
<li>a plan whose text mentions the task id.</li>
</ol>
<p>Tasks no plan claims show up under &quot;Unassigned tasks&quot;; a task a plan names but that has no file is
still listed under the plan.</p>
<p>The daemon and the extension implement the same rules and are tested against the same cases
(<code>testdata/planfiles/cases.json</code>), so they cannot drift apart.</p>
`,toc:[{id:`what-is-found-by-itself`,label:`What is found by itself`,depth:2},{id:`telling-nexus-where-they-are`,label:`Telling Nexus where they are`,depth:2},{id:`what-is-read-from-a-file`,label:`What is read from a file`,depth:2},{id:`how-tasks-are-linked-to-plans`,label:`How tasks are linked to plans`,depth:2}]},"vscode-model-bridge":{html:`<h1 id="use-your-editors-models-copilot-and-others-from-the-orchestrator">Use your editor&#39;s models (Copilot and others) from the orchestrator</h1>
<p>The daemon runs outside the editor, so it cannot call the chat models your subscriptions give
you. The VS Code extension closes that gap: it serves a small OpenAI-compatible endpoint on
<code>127.0.0.1</code> in front of VS Code&#39;s language-model API (<code>vscode.lm</code>) and registers every model the
editor offers as a provider in the daemon. Tasks, roles and the fallback chain can then use them
like any other provider, and the project rules from <code>.nexus/policy.json</code> apply as usual.</p>
<h2 id="turn-it-on">Turn it on</h2>
<ol>
<li>Install the extension and start the daemon (<code>make dogfood</code>, or <code>make start</code>).</li>
<li>In the editor settings set <code>nexus.lmBridge.enabled</code> to <code>true</code>. It is <strong>off by default</strong>:
requests are billed to the signed-in subscription, so sharing is your decision.</li>
<li>Optional: <code>nexus.lmBridge.vendors</code>, for example <code>[&quot;copilot&quot;]</code>, to share only those vendors.
Empty shares every vendor the editor offers.</li>
<li>VS Code may ask for your consent the first time a model is used.</li>
</ol>
<p>The editor&#39;s own helper models (<code>copilot-utility*</code>, <code>copilot-dictation-cleanup-*</code>) are never shared.</p>
<p>Each model appears as its own provider named <code>vscode-&lt;vendor&gt;-&lt;model&gt;</code> (for example
<code>vscode-copilot-gpt-4o</code>). Pick it with <code>providerHint</code> on a task, in the task form, or by role.</p>
<h2 id="how-it-behaves">How it behaves</h2>
<ul>
<li>The endpoint listens on a random loopback port and needs a bearer token created when it starts;
nothing else on the machine can use it without the token.</li>
<li>The daemon keeps these providers in memory only. The extension checks every 30 seconds and
registers them again after a daemon restart or when the editor&#39;s model list changes.</li>
<li>Switching the setting off, or closing the window, removes them from the daemon.</li>
<li>A cancelled or abandoned task cancels the model request, so no quota is spent on it.</li>
<li>Failures map to what the fallback chain understands: no consent is 403, a missing model 404,
quota, rate limit or blocked content 429, anything else 502.</li>
<li>With several editor windows open the last one to start owns the <code>vscode-</code> providers.</li>
</ul>
<h2 id="limits-checked-not-assumed">Limits (checked, not assumed)</h2>
<ul>
<li>The daemon assumes a 128K context window for these providers, whatever the model really has.</li>
<li>The bridge streams when asked (<code>&quot;stream&quot;: true</code>, OpenAI-style server-sent events); the daemon asks, so the text of a task shows up live (see <a href="/nexus-orchestrator/beta/guides/streaming/">streaming.md</a>). System messages are sent as user messages, because the
editor&#39;s chat API has no system role.</li>
<li><strong>Copilot</strong>: works through <code>vscode.lm</code>. <strong>Antigravity</strong> and <strong>Claude Pro</strong>: see below.</li>
<li>Which models you see depends on the editor and your plan. Open <code>Nexus: Show Providers</code> or
<code>GET /api/providers</code> to see what was registered.</li>
</ul>
<h2 id="antigravity-and-claude-pro">Antigravity and Claude Pro</h2>
<ul>
<li>Antigravity IDE is a VS Code fork, so the extension installs there, but its bundled extensions contribute
no language models to <code>vscode.lm</code> (checked in version 2.5.5), so the bridge finds none from it. Use the
Antigravity CLI (<code>agy</code>) instead, see <a href="/nexus-orchestrator/beta/guides/subscription-bridges/">subscription-bridges.md</a>.</li>
<li>Claude Pro and Max have no model API. They are used through the <code>claude</code> command-line tool, which the
<code>cli</code> provider kind runs (see <a href="/nexus-orchestrator/beta/guides/delegating-subscriptions/">delegating-subscriptions.md</a>). Claude models
appear in the bridge only if the editor lists them.</li>
</ul>
`,toc:[{id:`turn-it-on`,label:`Turn it on`,depth:2},{id:`how-it-behaves`,label:`How it behaves`,depth:2},{id:`limits-checked-not-assumed`,label:`Limits (checked, not assumed)`,depth:2},{id:`antigravity-and-claude-pro`,label:`Antigravity and Claude Pro`,depth:2}]},"token-economy":{html:`<h1 id="spending-fewer-tokens">Spending fewer tokens</h1>
<p>Subscriptions and API plans have limits, and the expensive models run into them first. Nexus has four
levers, each switched on in the project&#39;s <code>.nexus/policy.json</code> (see <a href="/nexus-orchestrator/beta/guides/rulebased-workflow/">rulebased-workflow.md</a>)
and each measurable with <code>nexus-cli usage</code> (tokens per provider, model and role).</p>
<table>
<thead>
<tr>
<th>Lever</th>
<th>What it does</th>
<th>Setting</th>
</tr>
</thead>
<tbody><tr>
<td>Lean Claude calls</td>
<td><code>claude</code> is started without your settings, hooks, plugins, skills and MCP servers, so every call does not carry them</td>
<td>always on (stream-json mode)</td>
</tr>
<tr>
<td>Model ladder</td>
<td>Cheap models first; the expensive one is asked only when a cheaper one failed verification or is limited</td>
<td><code>ladder</code></td>
</tr>
<tr>
<td>Context budget</td>
<td>A task&#39;s context files are capped in tokens: the largest are sent as outlines (declarations only), then shortened, each marked as such</td>
<td><code>contextBudget</code></td>
</tr>
<tr>
<td>Strict context</td>
<td>With <code>contextStrict</code>, files over the context budget fail the task instead of being trimmed</td>
<td><code>contextStrict</code></td>
</tr>
<tr>
<td>History budget</td>
<td>Old session messages are dropped until the history fits the budget</td>
<td><code>historyBudget</code></td>
</tr>
<tr>
<td>Quota-aware routing</td>
<td>A provider whose plan is nearly used up is tried after the others</td>
<td><code>quotaThreshold</code></td>
</tr>
<tr>
<td>MCP Tool Compaction</td>
<td>MCP listing tools (<code>get_queue</code>, <code>get_all_tasks</code>, <code>get_backlog</code>) offer <code>compact: true</code>, omitting bulky results and context arrays</td>
<td>tool parameter <code>compact</code></td>
</tr>
</tbody></table>
<p>A starting point for a project that uses a local model, Claude Sonnet and Claude Opus:</p>
<pre><code class="language-json">{
  &quot;ladder&quot;: {
    &quot;default&quot;: [&quot;Ollama/*&quot;, &quot;Claude (subscription)/sonnet&quot;, &quot;Claude (subscription)/opus&quot;]
  },
  &quot;contextBudget&quot;: 8000,
  &quot;historyBudget&quot;: 4000,
  &quot;quotaThreshold&quot;: 0.85
}
</code></pre>
<h2 id="what-was-measured-and-what-was-not">What was measured, and what was not</h2>
<ul>
<li><strong>Measured</strong> (claude 2.1.301, one-word prompt, this machine, 2026-10-16): the fixed part of a <code>claude -p</code>
call read about 15 500 input tokens with a typical setup and about 3 700 with the lean flags (<code>--setting-sources &quot;&quot;</code>
and <code>--strict-mcp-config</code>), 76 % fewer, at about half the cost per call. The number depends on how much
your own setup loads; on a bare installation the difference is smaller. A short <code>--system-prompt</code> did not
help: the weight was the user&#39;s setup, not the client&#39;s own prompt. <code>go test -tags realclaude ./internal/adapters/outbound/llm_cli/</code>
repeats the check and fails if a call reads more than 8 000 tokens.</li>
<li><strong>Measured</strong> (tests): the context budget keeps the prompt at about the budget (an 60-method Go file went
from about 2 500 to about 500 tokens as an outline); the history budget drops the oldest messages first.</li>
<li><strong>Not measured</strong>: how much the ladder saves in a real project. That depends on how often the cheap model
passes verification. Use <code>nexus-cli usage --since 7d</code> before and after; the numbers per model and role are
in the ledger. Outlines can cost quality when the model needs a body it does not see: raise the budget, or
list the file in an agentic task, where the model reads files itself.</li>
<li><strong>Not done</strong>: summarising old history with a cheap model, and Anthropic prompt caching for the rules and
briefing (Nexus puts them in the user message today; caching them needs a restructure that mostly helps API
keys, not subscriptions, which cache on their own).</li>
</ul>
`,toc:[{id:`what-was-measured-and-what-was-not`,label:`What was measured, and what was not`,depth:2}]},"switching-providers":{html:`<h1 id="switching-to-another-provider-when-a-limit-is-reached">Switching to another provider when a limit is reached</h1>
<p>Nexus keeps working when one subscription runs out: the task moves to the next provider, the limited one is
left alone until its reset, and if every provider is limited the task waits and resumes by itself. This page
is a run of exactly that with real providers, so you can repeat it. It was run on 2026-10-17 with the daemon
built from <code>develop</code> (v0.10.0 plus PLAN-074), a logged-in <code>claude</code> and a local model in LM Studio.</p>
<h2 id="set-up-nothing-here-touches-your-own-daemon-or-database">Set up (nothing here touches your own daemon or database)</h2>
<pre><code class="language-sh">make build   # or: go build -o /tmp/nexus-daemon ./cmd/nexus-daemon &amp;&amp; go build -o /tmp/nexus-cli ./cmd/nexus-cli
NEXUS_DB_PATH=/tmp/nexus-demo.db NEXUS_LISTEN_ADDR=127.0.0.1:64987 NEXUS_MCP_ADDR=127.0.0.1:64988 /tmp/nexus-daemon &amp;
export NEXUS_ADDR=http://127.0.0.1:64987
lms load &lt;a small model&gt; --context-length 8192     # LM Studio is picked up by itself on :1234
curl -X POST $NEXUS_ADDR/api/providers/config -H &#39;Content-Type: application/json&#39; -d &#39;{
  &quot;name&quot;: &quot;Claude (subscription)&quot;, &quot;kind&quot;: &quot;cli&quot;,
  &quot;baseUrl&quot;: &quot;claude -p --output-format stream-json --model haiku&quot;, &quot;model&quot;: &quot;haiku&quot;, &quot;enabled&quot;: true }&#39;
</code></pre>
<p>Put a <code>.nexus/policy.json</code> in the project, for example <code>{&quot;quotaThreshold&quot;: 0.85}</code>, and look at the order the
providers would be tried in:</p>
<pre><code>$ nexus-cli routing --project /path/to/project --role architect
  #  Provider                Model          Rung  State
  1  Claude (subscription)   haiku             -  ready
  2  LM Studio               nexus-local       -  ready
</code></pre>
<h2 id="what-happened">What happened</h2>
<ol>
<li><p><strong>A task for the architect role</strong> ran on Claude (<code>ranBy: Claude (subscription)</code>). <code>nexus-cli usage</code> then showed
the call: 2 input, 293 output, 3 933 cached tokens, $0.0008. The provider list showed the plan reading
<code>{&quot;window&quot;:&quot;five_hour&quot;,&quot;status&quot;:&quot;allowed&quot;,&quot;utilization&quot;:-1,...}</code>: <strong>a plan far from its limit reports no
share used</strong> (<code>-1</code>); the share appears once the client starts warning. So <code>quotaThreshold</code> acts only
when the client reports one, and the reliable switch is the refusal below.</p>
</li>
<li><p><strong>A second Claude provider whose limit was used up.</strong> A real refusal cannot be produced on demand, so a stand-in
<code>claude</code> script printed what the client prints on a refusal (a <code>rate_limit_event</code> with status <code>rejected</code>,
<code>seven_day</code>, a reset time, and an error result with HTTP status 429). <strong>This is a simulation; the refusal
shape is modelled on the success fields and has not been captured from a real refusal.</strong> A task pinned to that provider:</p>
<pre><code>provider Claude (limit simulated) failed: seven_day limit reached, resets Sat 09:30
[failover: primary provider failed, executed via LM Studio]
verification passed ... completed via LM Studio
</code></pre>
<p>The file was written by the local model and the verification command passed.</p>
</li>
<li><p><strong>The next task</strong> logged <code>Claude (limit simulated) is cooling down until 09:30:46 (...); skipped</code> and went
to the next provider without asking the limited one again. <code>nexus-cli routing</code> showed the state:
<code>cooling down until Sat 09:30 (...)</code>. A task that is cancelled while it runs is aborted (<code>204</code>, then <code>CANCELLED</code>).</p>
</li>
<li><p><strong>LM Studio showed up in the usage ledger</strong> only after its adapter reported tokens (it did not before this
run: the ledger listed Claude only). Now: 235 input, 97 output for one small task.</p>
</li>
</ol>
<h2 id="what-to-expect-and-what-not">What to expect and what not</h2>
<ul>
<li>With <strong>several providers</strong>, a limit moves work to the next one at once, and <code>nexus-cli routing</code> and
<code>GET /api/providers</code> show who is cooling down and until when.</li>
<li>With <strong>one provider</strong>, or when <strong>all are limited</strong>, the task is <code>WAITING</code> until the earliest reset and then
queued again by the daemon (see <a href="/nexus-orchestrator/beta/guides/token-economy/">token-economy.md</a> for the other levers).</li>
<li>A small local model is slower and weaker: the third task of this run (a plain function) kept the model
generating for more than eight minutes before it was cancelled, and a task in a project with earlier
conversation includes that history. Put a <strong>model ladder</strong> in the policy so the local model is the cheap
first rung and Claude the later one, or the other way round, as you prefer.</li>
<li>Subscriptions are for one person on one machine; Nexus runs the official <code>claude</code> program and never touches
the login (see <a href="/nexus-orchestrator/beta/guides/subscription-bridges/">subscription-bridges.md</a>).</li>
</ul>
`,toc:[{id:`set-up-nothing-here-touches-your-own-daemon-or-database`,label:`Set up (nothing here touches your own daemon or database)`,depth:2},{id:`what-happened`,label:`What happened`,depth:2},{id:`what-to-expect-and-what-not`,label:`What to expect and what not`,depth:2}]},"subscription-bridges":{html:`<h1 id="using-your-subscriptions-together-the-bridge-design">Using your subscriptions together: the bridge design</h1>
<p>Goal: one orchestrator that can hand a task to <strong>Claude Pro/Max</strong>, <strong>GitHub Copilot</strong> and <strong>Google
Antigravity</strong> with the logins you already have, so no separate API subscriptions are needed, and that
switches between them when a quota runs out. This page is what was investigated on 2026-10-16, what is
verified and what is not, and the plan. It extends <a href="/nexus-orchestrator/beta/guides/delegating-subscriptions/">delegating-subscriptions.md</a>.</p>
<p>Legend: <strong>verified</strong> = run on this machine; <strong>documented</strong> = in the vendor&#39;s own docs or changelog, not run
here; <strong>unverified</strong> = assumed, must be tested before it is built on.</p>
<h2 id="the-one-rule-that-makes-this-possible">The one rule that makes this possible</h2>
<p>A subscription has no API. What every vendor does offer is its <strong>own official client</strong>, and each client can
run without a person at the keyboard. Nexus therefore never touches the login (no token copying, no replaying
OAuth, no private protocols). It starts the vendor&#39;s program, the same one you would start, and reads its
answer. That is also the only form the vendors&#39; terms allow.</p>
<table>
<thead>
<tr>
<th>Vendor</th>
<th>Official headless client</th>
<th>Status</th>
</tr>
</thead>
<tbody><tr>
<td>Claude</td>
<td><code>claude -p</code> (<code>--output-format json</code> / <code>stream-json</code>)</td>
<td><strong>verified</strong> (v2.1.301 here): one call returned the reply, token usage, cost and a rate-limit event</td>
</tr>
<tr>
<td>Antigravity</td>
<td><code>agy</code> (Antigravity CLI), prompt on stdin</td>
<td><strong>verified</strong> (1.4.12): <code>echo hi | agy --model &lt;id&gt;</code> answers on stdout; a used-up model exits 3 with <code>AGY_ERROR</code> JSON and &quot;Resets in 43h54m&quot;</td>
</tr>
<tr>
<td>Copilot</td>
<td><code>copilot -s</code> (Copilot CLI) and <code>vscode.lm</code> in the editor</td>
<td><code>vscode.lm</code> bridge exists in Nexus; <code>copilot</code> <strong>verified</strong> (1.0.100): prompt on stdin with <code>-s</code>, one call returned the reply</td>
</tr>
</tbody></table>
<h2 id="what-each-route-can-and-cannot-do">What each route can and cannot do</h2>
<h3 id="1-claude-claude-p-works-today-can-be-much-better">1. Claude: <code>claude -p</code> (works today, can be much better)</h3>
<p>Nexus already runs it (<code>llm_cli</code>, kind <code>cli</code>). It treats the CLI as a text pipe: one invocation per request,
the whole conversation re-sent as one transcript, the reply read from stdout. What the real output gives that
Nexus throws away (<strong>verified</strong>, <code>--output-format json</code>, one tiny call):</p>
<ul>
<li><code>rate_limit_event</code>: <code>status</code> (<code>allowed_warning</code>), <code>rateLimitType</code> (<code>seven_day</code>), <code>utilization</code> (<strong>0.93</strong>),
<code>resetsAt</code> (epoch seconds), overage state. This is the live quota reading that PLAN-074 A and B need, for
free, with no API key. On this account the weekly limit was at 93 % and resets 2026-10-17 06:00 CEST.</li>
<li><code>usage</code> (input, output, cache read/created tokens) and <code>total_cost_usd</code> per call, per model.</li>
<li><code>terminal_reason</code> and <code>api_error_status</code>, so a limit is a typed error and not a string in stderr.</li>
<li><code>stream-json</code> with <code>--include-partial-messages</code> gives real token streaming (today the reply arrives as one
chunk).</li>
</ul>
<p>Costs and limits to design for:</p>
<ul>
<li>A trivial call still read ~15 000 cached input tokens, the client&#39;s own system prompt and tools. Use
<code>--tools &quot;&quot;</code>, <code>--no-session-persistence</code>, <code>--disable-slash-commands</code>, a minimal <code>--setting-sources</code>, and an
empty working directory (Nexus already uses a temp dir). <code>--bare</code> is <strong>not</strong> an option: it never reads the
subscription login.</li>
<li><code>ANTHROPIC_API_KEY</code> in the environment silently switches billing to the API. The adapter must remove it
from the child&#39;s environment (and say so in the provider status).</li>
<li>The CLI is an agent, not a model endpoint. Nexus keeps its own tool loop, so tools stay off and the CLI is
used as a completion engine.</li>
</ul>
<p><strong>Terms.</strong> Anthropic&#39;s documentation says subscription OAuth tokens are for Claude Code and claude.ai only
and that other products must use API keys (reported by several outlets in February 2026; check Anthropic&#39;s
current usage policy before relying on this). Running the real <code>claude</code> binary yourself, on your own machine,
for your own work is the use that policy describes. Reading its token, serving other people through it, or
running unattended bulk jobs is not. Nexus must stay on the right side: local, single user, official binary,
never the token.</p>
<h3 id="2-antigravity-agy-p-not-the-ide">2. Antigravity: <code>agy -p</code>, not the IDE</h3>
<ul>
<li><strong>Verified (read from the installed app):</strong> Antigravity IDE 2.5.5 bundles no extension that contributes
language models (<code>languageModelChatProviders</code>) and its product config has no model API for extensions. So
the <code>vscode.lm</code> bridge cannot reach Antigravity&#39;s models, even with the Nexus extension installed. The
extension can reach the editor, not the agent inside it.</li>
<li><strong>Verified (agy 1.4.12, <code>brew install --cask antigravity-cli</code>):</strong> the Antigravity CLI runs the same agent
engine with the Google sign-in. Headless use is the equivalent of <code>claude -p</code>:<ul>
<li>The prompt goes on stdin (<code>echo &quot;say pong&quot; | agy --model gemini-3.8-flash-low</code> prints <code>pong</code>, exit 0).
<code>-p</code> / <code>--print</code> / <code>--prompt</code> want the prompt as their value (<code>-p=text</code>) and swallow the next flag, so
Nexus does not use them. <code>agy models</code> lists the ids, one per line, id first.</li>
<li>The allowance is counted per model: with the default model used up the same account still answered on
<code>gemini-3.8-flash-low</code>. Nexus therefore passes the configured model as <code>--model</code>.</li>
<li>A used-up model exits 3 with nothing on stdout and on stderr <code>error: &lt;text&gt;</code> and
<code>AGY_ERROR: {&quot;status&quot;:&quot;RESOURCE_EXHAUSTED&quot;,&quot;error_code&quot;:429,&quot;short_error&quot;:&quot;... Resets in 43h54m17s.&quot;}</code>.
The driver types it (quota, rate limit, auth, overloaded) and reads the reset time, so routing cools the
provider until then.</li>
<li>Still unknown: the shape of <code>--output-format json</code> / <code>stream-json</code> (a call that succeeds on a model
with allowance was only recorded as text), and whether the same quota is drawn as by the IDE.</li>
</ul>
</li>
<li><strong>Not recommended:</strong> the IDE&#39;s language server speaks a private gRPC API (<code>LanguageServerService</code>, seen in
its logs). Driving it is reverse engineering of an undocumented, changing interface and is outside what
Google&#39;s terms allow for the subscription. Nexus will not do it.</li>
<li><strong>Pull route, available now:</strong> the connected IDE agent can pull work itself over MCP (<code>claim_task</code>,
<code>report_task_status</code>, the delegation prompt in <code>delegate sessions</code>). Nexus cannot push into it; the agent has
to call. Good for &quot;let the agent that is already open do it&quot;, not for automatic routing.</li>
</ul>
<h3 id="3-copilot-vscodelm-and-the-copilot-cli">3. Copilot: <code>vscode.lm</code> and the <code>copilot</code> CLI</h3>
<ul>
<li><code>vscode.lm</code> already works (the model bridge): Nexus lists Copilot&#39;s models and sends prompts through the
editor, with the editor&#39;s consent dialog. It only works while an editor window with the extension is open,
and quota and context length are not reported (Nexus assumes 128K).</li>
<li><code>copilot</code> works without an editor (verified with 1.0.100): the prompt goes in on stdin, <code>-s</code> prints the
answer only, <code>--no-ask-user</code> stops it asking questions, <code>--model auto</code> (or a model your plan has) selects the
model. <code>-p</code> is not used: it needs the prompt as its value. Premium-request accounting for non-interactive use
is not documented in what was found; test one call and watch the usage page.</li>
</ul>
<h3 id="4-what-cannot-be-done">4. What cannot be done</h3>
<ul>
<li>Nexus cannot read a vendor&#39;s balance from outside the vendor&#39;s client. Only the Claude CLI reports it per
call; for the others the usage ledger and observed errors are the only signal (cooldown after the first
limit error, with the reset time if the client prints one).</li>
<li>A subscription is for one person. Nexus is for one person&#39;s machine. Nothing here shares a login.</li>
</ul>
<h2 id="design">Design</h2>
<p>One new idea, <strong>provider transports</strong>, and two reused ones:</p>
<table>
<thead>
<tr>
<th>Transport</th>
<th>Provider kinds</th>
<th>Notes</th>
</tr>
</thead>
<tbody><tr>
<td><code>cli</code></td>
<td><code>claude</code>, <code>agy</code>, <code>copilot</code> (and <code>gemini</code>, <code>codex</code>)</td>
<td>headless client per request; one <strong>driver</strong> per tool parses its output</td>
</tr>
<tr>
<td><code>editor</code></td>
<td><code>vscode-&lt;vendor&gt;-&lt;model&gt;</code></td>
<td>exists; only while the editor is open</td>
</tr>
<tr>
<td><code>pull</code></td>
<td>any MCP-connected agent</td>
<td>exists; the agent claims tasks</td>
</tr>
</tbody></table>
<p>The change is inside <code>cli</code>: replace the single text-pipe adapter with a small <strong>driver</strong> per tool, each
answering the same questions: how to build the command line (model, no tools, no persistence), how to read the
stream (text deltas, final text), what usage the call reported, whether the call hit a limit and until when,
which environment variables to drop. The core only sees the existing <code>LLMClient</code> port plus the two things
PLAN-074 adds: typed errors with a reset time (A1) and usage (C1). New vendors then cost one driver, not a
new adapter.</p>
<p>Allow-list: <code>agy</code> and <code>copilot</code> are known tools next to <code>claude</code>, <code>aichat</code>, <code>llm</code>, <code>gemini</code> and <code>codex</code> (
the <code>NEXUS_CLI_PROVIDERS</code> variable already extends it). Discovery already finds installed tools; it should
report installed, signed in (from a cheap <code>--version</code> / status call) and, for Claude, the last seen limit.</p>
<h2 id="plan-extends-plan-074-the-f-items-are-described-here-they-are-added-to-the-plan-once-plan-074-is-on-develop">Plan (extends PLAN-074 (the F items are described here; they are added to the plan once PLAN-074 is on develop))</h2>
<ol>
<li><strong>F1 Claude driver</strong>: <code>--output-format stream-json --include-partial-messages</code>, parse reply, usage, cost,
<code>rate_limit_event</code>, <code>terminal_reason</code>; drop <code>ANTHROPIC_API_KEY</code>; minimal-overhead flags. Tests against a
recorded real output (kept as a fixture) and a fake CLI. Feeds A1, A2, C1.</li>
<li><strong>F2 Quota from the client</strong>: store <code>utilization</code> and <code>resetsAt</code> per provider; show them in Providers,
Mission Control and the extension; route away at a configurable threshold (default 0.9) before the limit is
hit, and wait for <code>resetsAt</code> when every candidate is above it (A4).</li>
<li><strong>F3 Antigravity driver</strong> (done, TASK-599): <code>agy</code> installed, its real headless output recorded, driver in
<code>llm_cli/agy_driver.go</code> with a typed-failure test from the recorded output and an opt-in real test
(<code>-tags realagy</code>).</li>
<li><strong>F4 Copilot CLI driver</strong>, plus the editor bridge reporting quota errors as typed errors (A1).</li>
<li><strong>F5 Honest status</strong>: one screen that says, per vendor, which route is live, what was last seen (limit,
reset, last error) and what is not possible, so a missing capability is visible instead of silent.</li>
<li><strong>F6 Terms note in the UI and docs</strong>: local, single user, official binary, no token handling.</li>
</ol>
<p>Order: F1, F2 first (the only part verified end to end, and it unlocks quota-aware routing for Claude, the
account that is at 93 % today); then F3 (needs the CLI installed), F4, F5, F6.</p>
`,toc:[{id:`the-one-rule-that-makes-this-possible`,label:`The one rule that makes this possible`,depth:2},{id:`what-each-route-can-and-cannot-do`,label:`What each route can and cannot do`,depth:2},{id:`1-claude-claude-p-works-today-can-be-much-better`,label:`1. Claude: claude -p (works today, can be much better)`,depth:3},{id:`2-antigravity-agy-p-not-the-ide`,label:`2. Antigravity: agy -p, not the IDE`,depth:3},{id:`3-copilot-vscodelm-and-the-copilot-cli`,label:`3. Copilot: vscode.lm and the copilot CLI`,depth:3},{id:`4-what-cannot-be-done`,label:`4. What cannot be done`,depth:3},{id:`design`,label:`Design`,depth:2},{id:`plan-extends-plan-074-the-f-items-are-described-here-they-are-added-to-the-plan-once-plan-074-is-on-develop`,label:`Plan (extends PLAN-074 (the F items are described here; they are added to the plan once PLAN-074 is on develop))`,depth:2}]},"standalone-clis":{html:`<h1 id="standalone-clis-microservices">Standalone CLIs &amp; Microservices</h1>
<p>nexus-orchestrator provides both a unified control plane and modular, standalone CLI binaries. Each core subsystem can run completely standalone without background daemon dependencies, or connect seamlessly to a shared <code>nexus-daemon</code>.</p>
<hr>
<h2 id="overview-of-standalone-binaries">Overview of Standalone Binaries</h2>
<table>
<thead>
<tr>
<th>Binary</th>
<th>Subsystem</th>
<th>Modes</th>
<th>Typical Use Case</th>
</tr>
</thead>
<tbody><tr>
<td><code>nexus-brain</code></td>
<td>Knowledge &amp; RAG Engine</td>
<td>Local SQLite FTS5 or Remote API</td>
<td>Dedicated MCP server, repository indexing, semantic doc retrieval</td>
</tr>
<tr>
<td><code>nexus-router</code></td>
<td>LLM Gateway &amp; Proxy</td>
<td>Standalone Gateway or Remote API</td>
<td>OpenAI-compatible proxy (<code>/v1/chat/completions</code>), prompt execution, multi-provider fallbacks</td>
</tr>
<tr>
<td><code>nexus-runner</code></td>
<td>Execution &amp; Policy Gates</td>
<td>Standalone Policy Engine</td>
<td>CI/CD verification gates, self-healing code generation, invariant audits</td>
</tr>
<tr>
<td><code>nexus-cli</code> (or <code>nexus</code>)</td>
<td>Unified Control Plane</td>
<td>Remote Daemon Client</td>
<td>All-in-one management of tasks, brain, runner, and sessions</td>
</tr>
</tbody></table>
<hr>
<h2 id="1-nexus-brain-knowledge-rag-cli">1. nexus-brain: Knowledge &amp; RAG CLI</h2>
<p><code>nexus-brain</code> provides standalone semantic indexing, full-text search (SQLite FTS5), and context synthesis for codebases and project documentation.</p>
<h3 id="operating-modes">Operating Modes</h3>
<ol>
<li><strong>Standalone Local Mode</strong> (default): Operates directly against an embedded SQLite database (defaults to <code>~/.nexus/nexus.db</code> or custom <code>--db &lt;path&gt;</code>). No daemon required.</li>
<li><strong>Remote Mode</strong>: Connects to an existing daemon when <code>--addr &lt;url&gt;</code> or <code>NEXUS_ADDR</code> is provided.</li>
</ol>
<h3 id="key-commands">Key Commands</h3>
<pre><code class="language-sh"># Initialize project knowledge from documentation and guidelines
nexus-brain init --project /path/to/repo

# Ingest an individual markdown file into the knowledge store
nexus-brain ingest --file docs/architecture.md --project /path/to/repo

# Query relevant knowledge snippets with relevance scoring
nexus-brain search &quot;database schema migrations&quot; --limit 5

# Synthesize focused context for an AI prompt
nexus-brain context --query &quot;how to add a new provider&quot;

# Generate a structural file map of the repository
nexus-brain map --dir . --max-depth 3

# Check knowledge database status and indexed document counts
nexus-brain status
</code></pre>
<h3 id="dedicated-mcp-server-for-ides">Dedicated MCP Server for IDEs</h3>
<p>Run <code>nexus-brain</code> as a dedicated, lightweight Model Context Protocol (MCP) server for agents such as Claude Code, Cursor, or Antigravity without running the full task orchestrator daemon:</p>
<pre><code class="language-sh">nexus-brain serve-mcp
</code></pre>
<p>Configure your editor&#39;s MCP configuration (<code>.mcp.json</code> or <code>claude_desktop_config.json</code>):</p>
<pre><code class="language-json">{
  &quot;mcpServers&quot;: {
    &quot;nexus-brain&quot;: {
      &quot;command&quot;: &quot;nexus-brain&quot;,
      &quot;args&quot;: [&quot;serve-mcp&quot;]
    }
  }
}
</code></pre>
<hr>
<h2 id="2-nexus-router-llm-gateway-openai-compatible-proxy">2. nexus-router: LLM Gateway &amp; OpenAI-Compatible Proxy</h2>
<p><code>nexus-router</code> provides a standalone model gateway with automatic multi-provider discovery, fallback ladder execution, provider rate-limit cooldowns, and real-time streaming.</p>
<blockquote>
<p>With <code>NEXUS_ADDR</code> set, <code>status</code>, <code>providers</code> and <code>routing</code> show the daemon, but <code>prompt</code> and <code>serve</code> still use the router&#39;s own providers and share no usage or cooldowns with it. See <a href="https://github.com/el-j/nexus-orchestrator/blob/main/docs/router-vs-daemon.md">router versus daemon</a>.</p>
</blockquote>
<h3 id="standalone-proxy-server">Standalone Proxy Server</h3>
<p>Start an OpenAI-compatible HTTP proxy on a dedicated port:</p>
<pre><code class="language-sh">nexus-router serve --port 8080 --default-role coder
</code></pre>
<p>Once running, any OpenAI-compatible client (curl, Python <code>openai</code> SDK, LiteLLM, LangChain, or custom agents) can use Nexus as its backend:</p>
<pre><code class="language-sh">curl http://localhost:8080/v1/chat/completions \\
  -H &quot;Content-Type: application/json&quot; \\
  -d &#39;{
    &quot;model&quot;: &quot;auto&quot;,
    &quot;messages&quot;: [
      {&quot;role&quot;: &quot;user&quot;, &quot;content&quot;: &quot;Explain Go concurrency patterns&quot;}
    ]
  }&#39;
</code></pre>
<h3 id="direct-cli-prompt-execution">Direct CLI Prompt Execution</h3>
<p>Test prompt generation and verify model routing from the terminal:</p>
<pre><code class="language-sh"># Run a quick prompt using the default role ladder
nexus-router prompt &quot;Write a Go function to compute Fibonacci numbers&quot;

# Target a specific agent role profile
nexus-router prompt &quot;Refactor this function for maximum throughput&quot; --role architect
</code></pre>
<h3 id="provider-inspection">Provider Inspection</h3>
<p>List all discovered local and cloud providers with their status and supported model tiers:</p>
<pre><code class="language-sh">nexus-router providers
</code></pre>
<hr>
<h2 id="3-nexus-runner-verification-gates-self-healing-execution">3. nexus-runner: Verification Gates &amp; Self-Healing Execution</h2>
<p><code>nexus-runner</code> enforces architectural policies, runs verification checks, and executes automated self-healing loops for code generation in local development and CI/CD pipelines.</p>
<h3 id="verification-gate-verify">Verification Gate (<code>verify</code>)</h3>
<p>Execute verification commands (such as tests, linting, or coverage gates) against repository policies:</p>
<pre><code class="language-sh"># Run tests with verification checks
nexus-runner verify --command &quot;go test -v ./...&quot;

# Apply a custom policy file
nexus-runner verify --policy .nexus/policy.json --command &quot;make test&quot;
</code></pre>
<h3 id="self-healing-execution-execute">Self-Healing Execution (<code>execute</code>)</h3>
<p>Run a command in a loop. When a failure occurs, the runner captures compiler/test errors, constructs a targeted correction prompt, delegates repair to an available LLM provider, applies extracted patch code, and re-runs verification:</p>
<pre><code class="language-sh">nexus-runner execute \\
  --command &quot;go test -v ./internal/core/...&quot; \\
  --max-attempts 3 \\
  --prompt &quot;Fix failing unit tests in core services&quot;
</code></pre>
<h3 id="invariant-policy-audit-inspect">Invariant Policy Audit (<code>inspect</code>)</h3>
<p>Audit the repository against clean architecture constraints, line-count limits (400 lines source / 600 lines tests), test-first adherence, and uncommitted git modifications:</p>
<pre><code class="language-sh"># Inspect current working tree
nexus-runner inspect

# Inspect a specific target directory with custom policy
nexus-runner inspect --dir ./pkg --policy .nexus/policy.json
</code></pre>
<hr>
<h2 id="4-unified-access-via-nexus-cli">4. Unified Access via <code>nexus-cli</code></h2>
<p>For convenience, the root <code>nexus-cli</code> binary (aliased as <code>nexus</code>) embeds all subcommands from the modular micro-CLIs:</p>
<pre><code class="language-sh"># Brain operations
nexus brain init --project .
nexus brain search &quot;verification&quot;

# Runner operations
nexus verify --command &quot;npm test&quot;
nexus execute --command &quot;make test&quot; --max-attempts 3
nexus inspect

# Task orchestration &amp; monitoring
nexus list
nexus submit --title &quot;Implement feature X&quot;
nexus status
</code></pre>
<p>This architecture ensures complete flexibility: use standalone binaries in focused microservices or CI pipelines, and use the unified CLI for interactive day-to-day development.</p>
<p><code>nexus-cli get &lt;task-id&gt;</code> and <code>nexus-cli list</code> report task status/logs only; they do not fetch captured
result content. To opt in to durable single-shot output, submit <code>captureOutput: true</code> through the REST
API and explicitly retrieve <code>GET /api/tasks/{id}/output</code> (or use the bounded MCP <code>get_task_output</code>
tool). See the <a href="https://github.com/el-j/nexus-orchestrator/blob/main/docs/api-reference.md#get-captured-task-output">API reference</a>.</p>
`,toc:[{id:`overview-of-standalone-binaries`,label:`Overview of Standalone Binaries`,depth:2},{id:`1-nexus-brain-knowledge-rag-cli`,label:`1. nexus-brain: Knowledge & RAG CLI`,depth:2},{id:`operating-modes`,label:`Operating Modes`,depth:3},{id:`key-commands`,label:`Key Commands`,depth:3},{id:`dedicated-mcp-server-for-ides`,label:`Dedicated MCP Server for IDEs`,depth:3},{id:`2-nexus-router-llm-gateway-openai-compatible-proxy`,label:`2. nexus-router: LLM Gateway & OpenAI-Compatible Proxy`,depth:2},{id:`standalone-proxy-server`,label:`Standalone Proxy Server`,depth:3},{id:`direct-cli-prompt-execution`,label:`Direct CLI Prompt Execution`,depth:3},{id:`provider-inspection`,label:`Provider Inspection`,depth:3},{id:`3-nexus-runner-verification-gates-self-healing-execution`,label:`3. nexus-runner: Verification Gates & Self-Healing Execution`,depth:2},{id:`verification-gate-verify`,label:`Verification Gate (verify)`,depth:3},{id:`self-healing-execution-execute`,label:`Self-Healing Execution (execute)`,depth:3},{id:`invariant-policy-audit-inspect`,label:`Invariant Policy Audit (inspect)`,depth:3},{id:`4-unified-access-via-nexus-cli`,label:`4. Unified Access via nexus-cli`,depth:2}]},"unified-orchestration":{html:`<h1 id="unified-autonomous-orchestration-adaptive-harness">Unified Autonomous Orchestration &amp; Adaptive Harness</h1>
<p><code>nexus orchestrate</code> provides a single, unified pipeline command combining dynamic RAG context retrieval, model-tier context tailoring, cost-to-capability affinity routing, test-driven self-healing execution, and continuous project memory digestion.</p>
<hr>
<h2 id="the-5-pillar-architecture">The 5-Pillar Architecture</h2>
<pre><code>                       +-------------------------------+
                       |  Spec File / Prompt Input     |
                       +---------------+---------------+
                                       |
                                       v
                       +-------------------------------+
                       |  1. Dynamic RAG Synthesis     |  &lt;-- Tailors context by model tier
                       |     (Frontier / Standard /    |      (Invariant, Arch, Avoid rules)
                       |      Local compact headers)   |      Saves 40-70% prompt tokens
                       +---------------+---------------+
                                       |
                                       v
                       +-------------------------------+
                       |  2. Affinity Matching Router  |  &lt;-- Complexity estimation (O(1)-O(N))
                       |     (Cost vs Capability Score)|      Headroom pre-flight checks
                       +---------------+---------------+
                                       |
                                       v
                       +-------------------------------+
                       |  3. Test-Driven Execution     |  &lt;-- Configurable turn budget
                       |     (Adaptive TDD Harness &amp;   |      Quality gates (Permissive/Strict)
                       |      AST Diagnostic Filter)   |      Deterministic model simulator
                       +---------------+---------------+
                                       |
                                       v
                       +-------------------------------+
                       |  4. Continuous Project Memory |  &lt;-- Ingests outcomes, conventions,
                       |     (SQLite FTS5 Knowledge)   |      file maps, and pitfalls
                       +-------------------------------+
</code></pre>
<hr>
<h2 id="1-dynamic-rag-synthesis-model-tier-context-tailoring">1. Dynamic RAG Synthesis &amp; Model-Tier Context Tailoring</h2>
<p>Different language models require different context densities:</p>
<ul>
<li><strong>Frontier Models</strong> (<code>claude-3-5-sonnet</code>, <code>gpt-4o</code>): Receive concise rule invariants (<code>* INVARIANT: ...</code>), architecture boundaries, and critical pitfalls. Detailed prose is pruned to save high-value tokens.</li>
<li><strong>Standard Models</strong> (<code>gemini-1.5-flash</code>, <code>deepseek-chat</code>): Receive balanced architectural notes, targeted conventions, and relevant file paths.</li>
<li><strong>Local Models</strong> (<code>qwen2.5-coder</code>, <code>llama3.2</code>): Receive compact, prioritized guidelines with minimal prose overhead, preserving small context windows.</li>
</ul>
<p>Context synthesis automatically deducts redundant token overhead while preserving exact architectural constraints.</p>
<hr>
<h2 id="2-cost-to-capability-affinity-routing">2. Cost-to-Capability Affinity Routing</h2>
<p>The affinity engine evaluates tasks before dispatching:</p>
<ul>
<li><strong>Task Complexity Estimation</strong>: Scans instruction for high-impact keywords (<code>refactor</code>, <code>migrate</code>, <code>concurrency</code>, <code>deadlock</code>, <code>race</code>) and verification rigor to classify complexity as <code>Trivial</code>, <code>Standard</code>, or <code>High</code>.</li>
<li><strong>Context Headroom Pre-flight</strong>: Verifies that the provider&#39;s active model has sufficient context capacity for the prompt plus output tokens before invocation.</li>
<li><strong>Affinity Scoring</strong>: Ranks models by matching role capability, complexity tier, and token cost.</li>
</ul>
<hr>
<h2 id="3-test-driven-adaptive-harness-ast-diagnostics">3. Test-Driven Adaptive Harness &amp; AST Diagnostics</h2>
<p>The autonomous harness wraps code generation in a rigorous feedback loop:</p>
<ul>
<li><strong>Verification Command Ladder</strong>: Runs commands such as <code>go test ./...</code> or <code>npm test</code> after code changes.</li>
<li><strong>Quality Gates</strong>:<ul>
<li><code>QualityGatePermissive</code>: Accepts task completion if verification passes.</li>
<li><code>QualityGateStrict</code>: Enforces zero lint warnings, zero uncovered branches, and strict pass criteria.</li>
</ul>
</li>
<li><strong>AST Diagnostic Filter</strong>: When tests fail, raw compiler and linter outputs are parsed and distilled to relevant line-numbered diagnostics, saving up to 80% token overhead across self-healing retry turns.</li>
<li><strong>Simulation Mode</strong>: Supports deterministic in-memory simulation (<code>ModelSimulator</code>, <code>ScriptedSimulator</code>) for fast CI/CD validation without external API dependencies.</li>
</ul>
<hr>
<h2 id="4-continuous-autonomous-project-memory">4. Continuous Autonomous Project Memory</h2>
<p>When tasks complete or fail, outcomes are automatically digested into the project&#39;s knowledge base:</p>
<ul>
<li><strong>Convention Mining</strong>: Detects patterns like &quot;use errors.Is&quot;, &quot;table-driven tests&quot;, or &quot;strict permissions&quot; and records them as <code>convention</code> knowledge entries.</li>
<li><strong>Pitfall Avoidance</strong>: Records failures and root causes as <code>pitfall</code> knowledge entries to prevent subsequent agents from repeating identical errors.</li>
<li><strong>File Map Tracking</strong>: Updates structural project relationships in SQLite FTS5 for rapid multi-turn lookup.</li>
</ul>
<hr>
<h2 id="5-cli-usage-pipeline-command">5. CLI Usage &amp; Pipeline Command</h2>
<p>Execute the complete end-to-end pipeline with <code>nexus orchestrate</code>:</p>
<h3 id="from-an-inline-instruction">From an Inline Instruction</h3>
<pre><code class="language-sh">nexus orchestrate &quot;implement rate limiting middleware&quot; \\
  --project . \\
  --role coder \\
  --target internal/adapters/inbound/http/ratelimit.go \\
  --verify &quot;go test -v ./internal/adapters/inbound/http/&quot; \\
  --max-turns 5
</code></pre>
<h3 id="from-a-specification-file">From a Specification File</h3>
<pre><code class="language-sh">nexus orchestrate specs/auth-feature.md \\
  --project /path/to/project \\
  --model claude-3-5-sonnet \\
  --role architect
</code></pre>
<h3 id="output-formats">Output Formats</h3>
<p>Standard human-readable progress:</p>
<pre><code class="language-text">[1/4] RAG Retrieval: tailored for frontier tier (saved 320 tokens)
[2/4] Affinity Routing: role=coder, complexity=standard, target=internal/adapters/inbound/http/ratelimit.go
[3/4] Task Dispatched: ID=task-8f92b, status=QUEUED
[4/4] Knowledge Digested: 2 entries ingested into project memory
Pipeline Finished: status=COMPLETED, elapsed=1.45s
</code></pre>
<p>Structured JSON telemetry (<code>--json</code>):</p>
<pre><code class="language-json">{
  &quot;task_id&quot;: &quot;task-8f92b&quot;,
  &quot;status&quot;: &quot;COMPLETED&quot;,
  &quot;prompt_tokens&quot;: 850,
  &quot;rag_tokens_saved&quot;: 320,
  &quot;model_tier&quot;: &quot;frontier&quot;,
  &quot;assigned_model&quot;: &quot;claude-3-5-sonnet&quot;,
  &quot;turns_executed&quot;: 1,
  &quot;duration&quot;: &quot;1.45s&quot;,
  &quot;learnings_saved&quot;: 2,
  &quot;suggested_files&quot;: [&quot;internal/adapters/inbound/http/server.go&quot;]
}
</code></pre>
`,toc:[{id:`the-5-pillar-architecture`,label:`The 5-Pillar Architecture`,depth:2},{id:`1-dynamic-rag-synthesis-model-tier-context-tailoring`,label:`1. Dynamic RAG Synthesis & Model-Tier Context Tailoring`,depth:2},{id:`2-cost-to-capability-affinity-routing`,label:`2. Cost-to-Capability Affinity Routing`,depth:2},{id:`3-test-driven-adaptive-harness-ast-diagnostics`,label:`3. Test-Driven Adaptive Harness & AST Diagnostics`,depth:2},{id:`4-continuous-autonomous-project-memory`,label:`4. Continuous Autonomous Project Memory`,depth:2},{id:`5-cli-usage-pipeline-command`,label:`5. CLI Usage & Pipeline Command`,depth:2},{id:`from-an-inline-instruction`,label:`From an Inline Instruction`,depth:3},{id:`from-a-specification-file`,label:`From a Specification File`,depth:3},{id:`output-formats`,label:`Output Formats`,depth:3}]}},rf=tf.map(e=>({...e,page:nf[e.slug]})),af=`modulepreload`,of=function(e){return`/nexus-orchestrator/beta/`+e},sf={},cf=function(e){return e.pathname.endsWith(`.css`)},lf=function(e,t,n){if(t in e)return e[t];let r=n();if(!r){e[t]=void 0;return}let i=r.then(()=>{e[t]=void 0},n=>{throw e[t]=void 0,n});return e[t]=i,i},uf=function(e,t,n){let r=Promise.resolve();if(t&&t.length>0){let e,i=document.querySelector(`meta[property=csp-nonce]`),a=i?.nonce||i?.getAttribute(`nonce`);function o(e){return Promise.all(e.map(e=>Promise.resolve(e).then(e=>({status:`fulfilled`,value:e}),e=>({status:`rejected`,reason:e}))))}function s(e){return import.meta.resolve?new URL(import.meta.resolve(e)):new URL(e,import.meta.url)}r=o(t.map(t=>{t=of(t,n);let r=s(t),i=cf(r);return lf(sf,r.href,()=>{if(e===void 0){e={all:new Set,styles:new Set};let t=document.getElementsByTagName(`link`);for(let n=t.length-1;n>=0;n--){let r=t[n];e.all.add(r.href),r.rel===`stylesheet`&&e.styles.add(r.href)}}if((i?e.styles:e.all).has(r.href))return;let t=document.createElement(`link`);if(t.rel=i?`stylesheet`:af,i||(t.as=`script`),t.crossOrigin=``,t.href=r.href,a&&t.setAttribute(`nonce`,a),document.head.appendChild(t),i)return new Promise((e,n)=>{t.addEventListener(`load`,e),t.addEventListener(`error`,()=>n(Error(`Unable to preload CSS for ${r}`)))})})}).filter(e=>e!==void 0))}function i(e){let t=new Event(`vite:preloadError`,{cancelable:!0});if(t.payload=e,window.dispatchEvent(t),!t.defaultPrevented)throw e}return r.then(t=>{for(let e of t||[])e.status===`rejected`&&i(e.reason);return e().catch(i)})};fu(Gu,{routes:[{path:`/`,component:ef,meta:{title:`nexus-orchestrator — Local AI Task Orchestrator`}},{path:`/downloads`,component:()=>uf(()=>import(`./DownloadsView-nrtT49Vg.js`),[]),meta:{title:`Downloads — nexus-orchestrator`}},{path:`/getting-started`,component:()=>uf(()=>import(`./GettingStartedView-Ts2t9CgC.js`),__vite__mapDeps([0,1])),meta:{title:`Getting Started — nexus-orchestrator`}},{path:`/architecture`,component:()=>uf(()=>import(`./ArchitectureView-CAtEG4c1.js`),__vite__mapDeps([2,1,3])),meta:{title:`Architecture — nexus-orchestrator`}},{path:`/api-reference`,component:()=>uf(()=>import(`./ApiReferenceView-DzRupeMM.js`),__vite__mapDeps([4,1,5])),meta:{title:`API Reference — nexus-orchestrator`}},{path:`/mcp-integration`,component:()=>uf(()=>import(`./McpIntegrationView-BpZ88J97.js`),__vite__mapDeps([6,1,3])),meta:{title:`MCP Integration — nexus-orchestrator`}},{path:`/guides`,component:()=>uf(()=>import(`./GuidesView-Dfcp28yK.js`),[]),meta:{title:`Guides — nexus-orchestrator`}},...rf.map(e=>({path:`/guides/${e.slug}`,component:()=>uf(()=>import(`./GuideView-Bncjkcte.js`),__vite__mapDeps([7,1,8])),meta:{title:`${e.title} — nexus-orchestrator`,slug:e.slug}}))],base:`/nexus-orchestrator/beta/`},({router:e,isClient:t})=>{t&&e.afterEach(e=>{let t=e.meta?.title;t&&(document.title=t)})});export{V as C,P as D,Ye as E,Ri as S,B as T,Y as _,$ as a,K as b,Ys as c,J as d,oo as f,X as g,ho as h,Su as i,W as l,q as m,nd as n,eu as o,go as p,Yu as r,wc as s,rf as t,Bo as u,Yr as v,On as w,Li as x,Di as y};