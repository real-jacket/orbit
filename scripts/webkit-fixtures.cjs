const fs = require('node:fs');
const path = require('node:path');
const root = path.resolve(__dirname, '..');
const dir = path.resolve(process.argv[2] || path.join(root, '.review/webkit'));
fs.mkdirSync(dir, { recursive: true });
const icon = 'data:image/png;base64,' + fs.readFileSync(path.join(root, 'assets/AppIcon-256.png')).toString('base64');
const group = (id, name, path, size, tier = 'safe') => ({ id, name, path, sizeGb: size, origSizeGb: size, items: 2, filesCount: '12 个文件 · 2 个路径', category: '测试目录', lastMod: '测试时间', rebuildTime: '可重新生成', impact: '隔离测试目录，仅用于页面验收。', tier, checked: tier === 'safe', subpaths: [{ path: path + '/one', sizeGb: size / 3, size: (size / 3).toFixed(2) + ' GB', checked: tier === 'safe', tier, isDir: true }, { path: path + '/two', sizeGb: size * 2 / 3, size: (size * 2 / 3).toFixed(2) + ' GB', checked: tier === 'safe', tier, isDir: true }] });
const version = (id, name, path, size, tier, reason) => ({ ...group(id, name, path, size, tier), band: '程序版本', safetyReason: reason, impact: reason || '隔离测试：不是当前或备用版本，执行前再次核验。', items: 1, filesCount: '1 个程序文件 · 1 个路径', subpaths: [{ path, sizeGb: size, size: size.toFixed(2) + ' GB', tier, checked: false, isDir: false, reason }] });
const fixture = {
  homePath: '/Users/orbit-fixture', freeDiskGb: 128, totalDiskGb: 512, memTotalGb: 32, cpuModel: '隔离测试处理器', whitelist: ['~/Documents/Protected'], whitelistWarnings: [],
  cleanGroups: [group('cache', '应用运行缓存', '~/Library/Caches/Canvas', 3), group('logs', '应用日志', '~/Library/Logs/Canvas', 1), group('review', '需要检查的项目缓存', '~/Projects/Canvas/target', 2, 'review')],
  aiMoonBands: [{ ...group('ai-runtime', 'AI 运行缓存与日志', '~/Library/Caches/Assistant', 1), band: '运行缓存' },
    version('ai-old', 'Claude Code · 2.0.0', '~/.local/share/claude/versions/2.0.0', 0.2, 'review', ''),
    version('ai-current', 'Claude Code · 2.1.0', '~/.local/share/claude/versions/2.1.0', 0.3, 'protected', '当前启动器指向的版本，保持原状'),
    version('ai-spare', 'Claude Code · 2.2.0', '~/.local/share/claude/versions/2.2.0', 0.3, 'protected', '保留最近的非当前版本作为备用'),
    { ...group('ai-worktree', 'Codex · 未提交的工作成果', '~/.codex/worktrees/fixture', 2, 'protected'), band: '工作成果（仅检查）', gitState: '存在未提交或未跟踪内容，保留工作成果' },
    { ...group('ai-models', '共享模型缓存（仅检查）', '~/.cache/huggingface/hub', 3, 'protected'), band: '模型资源', safetyReason: '共享模型与离线资源不能整目录清理' }],
  appsList: Array.from({ length: 12 }, (_, i) => ({ id: 'fixture-app-' + i, bundleId: 'org.example.canvas.' + i, name: i ? '测试编辑工具 ' + i : 'Canvas Editor', appPath: '/Applications/' + (i ? 'Test Tool ' : 'Canvas Editor ') + i + '.app', version: '1.2.0', category: 'Mac 应用', icon, lastUsedAt: i % 3 === 1 ? null : Math.floor(Date.now() / 1000) - (i * 23 + 3) * 86400, lastUsed: i % 3 === 1 ? '未记录' : '2026-01-01', running: i === 2, runningPid: i === 2 ? 4242 : undefined, runningPath: i === 2 ? '/Applications/Test Tool 2.app/Contents/MacOS/Tool' : undefined, appSizeGb: 1.5, cacheSizeGb: 0.3, configSizeGb: 0.2, leftoverSizeGb: 0.5, checked: false, keepPersonal: true, subpaths: [{ path: '/Applications/' + (i ? 'Test Tool ' : 'Canvas Editor ') + i + '.app', kind: 'app', sizeGb: 1.5, size: '1.50 GB', checked: true }, { path: '~/Library/Caches/Canvas ' + i, kind: 'cache', sizeGb: 0.3, size: '0.30 GB', checked: true }, { path: '~/Library/Application Support/Canvas ' + i, kind: 'config', sizeGb: 0.2, size: '0.20 GB', checked: false }].concat(i === 1 ? [{ path: '~/Library/LaunchAgents/org.example.canvas.1.plist', kind: 'launch', sizeGb: 0, size: '1 KB', checked: true }, { path: '/Library/LaunchDaemons/org.example.canvas.1.helper.plist', kind: 'launch', sizeGb: 0, size: '1 KB', checked: false, tier: 'protected', reason: '需要管理员权限，仅列出' }] : []) })),
  orphanLeftoversList: [{ ...group('orphan-fixture', '遗留编辑工具', '~/Library/Caches/Legacy Canvas', 1), leftoverSizeGb: 1, statusText: '未发现主程序', bundleId: 'org.example.legacy', checked: false }],
  purgeItems: [{ id: 'build', project: 'Canvas', path: '~/Projects/Canvas/node_modules', artifact: 'node_modules', sizeGb: 2, origSizeGb: 2, checked: true, kind: 'Node.js 依赖', age: '测试时间', gitClean: '仅用于测试', rebuildNote: '重新安装依赖' }],
  installerFiles: [{ id: 'installer', name: 'Canvas Setup.dmg', path: '~/Downloads/Canvas Setup.dmg', location: '~/Downloads', sizeGb: 1, age: '测试时间', checked: false }],
  largeFiles: [{ id: 'large', name: '测试视频.mov', path: '~/Downloads/测试视频.mov', sizeGb: 3, kind: '视频', age: '测试时间' }],
};
const tiles = [{ name: 'Projects', path: '~/Projects', diskGb: 8, sizeGb: 8, pct: 40, isDir: true, files: 12, modified: 1761739200, preview: [{ name: 'Canvas', path: '~/Projects/Canvas', diskGb: 5, isDir: true }, { name: 'Shared', path: '~/Projects/Shared', diskGb: 2, isDir: true }, { name: 'notes.bin', path: '~/Projects/notes.bin', diskGb: 1, isDir: false }], children: [{ name: 'Canvas', path: '~/Projects/Canvas', diskGb: 8, sizeGb: 8, pct: 100, isDir: true, files: 6, modified: 1761739200, children: [{ name: 'target', path: '~/Projects/Canvas/target', diskGb: 2, sizeGb: 2, pct: 100, isDir: true, files: 2 }] }] }, { name: 'Downloads', path: '~/Downloads', diskGb: 5, sizeGb: 5, pct: 25, isDir: true, files: 7, modified: 1761652800, preview: [{ name: 'Video.mov', path: '~/Downloads/Video.mov', diskGb: 3, isDir: false }, { name: 'Archive', path: '~/Downloads/Archive', diskGb: 2, isDir: true }], children: [{ name: 'Video.mov', path: '~/Downloads/Video.mov', diskGb: 5, sizeGb: 5, pct: 100, isDir: false, files: 1 }] }, { name: 'Library', path: '~/Library', diskGb: 7, sizeGb: 7, pct: 35, isDir: true, files: 5, modified: 1761566400, preview: [{ name: 'Caches', path: '~/Library/Caches', diskGb: 4, isDir: true }, { name: 'Application Support', path: '~/Library/Application Support', diskGb: 2, isDir: true }, { name: 'Mail', path: '~/Library/Mail', diskGb: 1, isDir: true }], children: [] }];
const dominantTiles = [
  { name: 'Documents', path: '~/Documents', diskGb: 527.1, pct: 73.5, isDir: true, files: 108668, modified: 1793435520, preview: [
    { name: '资料', path: '~/Documents/资料', diskGb: 412.2, isDir: true },
    { name: '项目', path: '~/Documents/项目', diskGb: 72.5, isDir: true },
    { name: '归档', path: '~/Documents/归档', diskGb: 28.4, isDir: true },
    { name: 'design.fig', path: '~/Documents/design.fig', diskGb: 14, isDir: false },
  ] },
  { name: 'Library', path: '~/Library', diskGb: 49.5, pct: 6.9, isDir: true, files: 466487, preview: [{ name: 'Containers', path: '~/Library/Containers', diskGb: 20, isDir: true }, { name: 'Application Support', path: '~/Library/Application Support', diskGb: 15, isDir: true }, { name: 'Caches', path: '~/Library/Caches', diskGb: 14.5, isDir: true }] },
  { name: 'code', path: '~/code', diskGb: 49.1, pct: 6.8, isDir: true, files: 433753, preview: [{ name: 'github', path: '~/code/github', diskGb: 31, isDir: true }, { name: 'worktrees', path: '~/code/worktrees', diskGb: 18.1, isDir: true }] },
  { name: 'Pictures', path: '~/Pictures', diskGb: 21, pct: 2.9, isDir: true, files: 1972 },
  { name: '.hermes', path: '~/.hermes', diskGb: 15.3, pct: 2.1, isDir: true, files: 220001 },
  { name: '.volta', path: '~/.volta', diskGb: 8.5, pct: 1.2, isDir: true, files: 339903 },
];
const telemetry = { cpu: 24, freeDiskGb: 128, memUsedGb: 16, memTotalGb: 32, processes: [{ pid: 8123, name: 'Canvas Editor', cpu: 12, memory_mb: 384, path: '/Applications/Canvas Editor.app', power: null }, { pid: 8234, name: 'Canvas Helper', cpu: 4, memory_mb: 128, path: '/Applications/Canvas Helper.app', power: null }], power: { thermal: 'nominal', memPressure: 'normal', battery: { percent: 80, healthPct: 84, cycles: 439, charging: false, source: 'battery' } }, net: { rxBytesPerSec: 1048576, txBytesPerSec: 131072 }, diskIo: { readBytesPerSec: 2097152, writeBytesPerSec: 1048576 }, gpuPct: 20, cpuTempC: 52, fans: [1200] };
const setup = `const style=document.createElement('style');style.textContent='*,*::before,*::after{transition:none!important;animation:none!important}';document.head.appendChild(style);window.qaFixture=${JSON.stringify(fixture)}; window.qaTelemetry=${JSON.stringify(telemetry)}; window.qaTiles=${JSON.stringify(tiles)}; window.qaDominantTiles=${JSON.stringify(dominantTiles)};
window.qaAssert=(condition,message)=>{if(!condition)throw new Error(message)};
window.qaReset=()=>{ I18N.setLang('zh',false); document.querySelector('.permission-toast')?.remove();document.getElementById('qa-refold-style')?.remove();document.body.classList.remove('menubar-mode');closeCommandPalette();closeConfirmSheet();closeDoctorModal();closeRuntimePanel();closeProcDrawer();clearTimeout(window._runtimeTimer); clearTimeout(window._toastTimer); document.getElementById('toastBanner').style.display='none'; document.getElementById('searchInput').value=''; STATE=structuredClone(DEFAULT_STATE); STATE.softwarePanelMode='apps'; window._doctorWaitingForReport=false;clearTimeout(window._docTimer);clearInterval(window._basketTick);pendingTrashRequests.clear();pendingRestoreRequests.clear();pendingProcessQuits.clear();recentMoves.clear();clearTimeout(refreshTimer);clearTimeout(refreshGuard);refreshTimer=refreshGuard=0;refreshing=false;scanStartedAt=lastMoveAt=0;clearTimeout(window._killTimer); window.__qa.actions=[]; window._analyzeFocusSelector=""; sendNativeBridge=message=>window.__qa.actions.push(structuredClone(message)); onNativeRealScanComplete(structuredClone(qaFixture)); onNativeRealTelemetry(structuredClone(qaTelemetry)); Object.assign(STATE,{analyzeAllocGb:20,analyzeLogicalGb:22,totalAnalyzedGb:20,analyzeFileCount:24,treemap2D:structuredClone(qaTiles),analyzeSource:'隔离测试',analyzeStatus:'ok',analyzeRoot:'~',analyzeLargeFiles:structuredClone(qaFixture.largeFiles)}); STATE.historyLogs=[{id:'fixture-1',action:'测试缓存清理',time:'测试时间',sizeGb:1,items:1,status:'已移入废纸篓',restoreData:{type:'clean',paths:[qaFixture.homePath+'/Library/Caches/Canvas/one'],trashedPaths:{[qaFixture.homePath+'/Library/Caches/Canvas/one']:qaFixture.homePath+'/.Trash/one'}}}]; renderRuntimeBanner();switchModule('clean');renderModule();};`;
// English walk helpers (installed into the page). The fixture is Chinese user data plus Chinese backend
// sentences; backend sentences without a dictionary entry get a placeholder so only the page's own text is judged.
function installEnglishWalk() {
  const CJK = /[㐀-鿿]/;
  const userData = /测试编辑工具 \d+|测试视频\.mov/g;   // fixture file and app names are user data, never translated
  const fixtureStrings = () => {
    const out = new Set();
    const visit = v => { if (typeof v === 'string') { if (CJK.test(v.replace(userData, ''))) out.add(v); } else if (v && typeof v === 'object') Object.values(v).forEach(visit); };
    [qaFixture, qaTelemetry, qaTiles].forEach(visit);
    ['隔离测试', '测试缓存清理', '测试时间', '测试拒绝结果', '隔离测试结果', '已移入废纸篓'].forEach(x => out.add(x));
    return out;
  };
  window.qaEnglishFixture = () => {
    const add = {};
    fixtureStrings().forEach(x => { if (t(x) === x && CJK.test(x.replace(userData, ''))) add[x] = 'Fixture text'; });
    I18N.add(add);
  };
  const visible = el => { const st = getComputedStyle(el); return st.display !== 'none' && st.visibility !== 'hidden' && el.getClientRects().length > 0; };
  window.qaLeaks = () => {
    const leaks = [];
    const bad = (where, text) => { const clean = String(text).replace(userData, ''); if (CJK.test(clean)) leaks.push(where + ': ' + String(text).trim().slice(0, 60)); };
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    for (let n = walker.nextNode(); n; n = walker.nextNode()) {
      const el = n.parentElement;
      if (!el || el.closest('script,style,#btnLang') || !visible(el)) continue;
      bad(el.tagName.toLowerCase() + (el.className ? '.' + String(el.className).split(' ')[0] : ''), n.nodeValue);
    }
    document.querySelectorAll('[title],[placeholder],[aria-label],[alt]').forEach(el => {
      if (el.closest('#btnLang') || !visible(el)) return;
      ['title', 'placeholder', 'aria-label', 'alt'].forEach(a => { if (el.hasAttribute(a)) bad('@' + a, el.getAttribute(a)); });
    });
    document.querySelectorAll('input,textarea').forEach(el => { if (visible(el) && el.value) bad('value', el.value); });
    return leaks;
  };
  const settle = () => new Promise(r => setTimeout(r, 80));
  // Switch live to English, run the scenario step, and fail on any CJK left on screen.
  window.qaEn = async (label, step) => {
    qaEnglishFixture();
    I18N.setLang('en', false);
    qaAssert(document.documentElement.lang === 'en', 'html lang follows the language');
    if (step) await step();
    await settle();
    const leaks = qaLeaks();
    qaAssert(leaks.length === 0, label + ' leaks Chinese in English mode: ' + leaks.slice(0, 6).join(' | '));
  };
  window.qaStageText = () => document.getElementById('moduleStage').textContent + '|' + document.querySelector('.top-header').textContent;
  window.qaSettle = settle;
}
const setupEn = '(' + installEnglishWalk.toString() + ')();';
fs.writeFileSync(dir + '/fixtures.js', setup + setupEn);
const scenarios = [];
const modules = ['clean', 'ai_moon', 'software', 'optimize', 'analyze', 'status', 'purge', 'history'];
for (const width of [1380, 1060, 880]) for (const theme of ['dark', 'light']) for (const mod of modules) scenarios.push({ name: `${width}-${theme}-${mod}`, width, height: width === 880 ? 620 : 860, script: `qaReset(); document.documentElement.dataset.theme='${theme}'; switchModule('${mod}');` });
const add = (name, script) => scenarios.push({ name, width: 1380, height: 860, script: 'qaReset();window.isNativeMacApp=false;closeMemoryMaintenance();clearTimeout(window._memoryMaintenanceTimer);clearTimeout(window._cachePurgeStatusTimer);await Promise.resolve(); ' + script });
const historyFooterScript = `
  STATE.historyLogs=Array.from({length:16},(_,idx)=>({...structuredClone(STATE.historyLogs[0]),id:'fixture-history-'+idx}));
  STATE.whitelist=[qaFixture.homePath+'/.ollama/models',qaFixture.homePath+'/Library/Caches/com.apple.e5rt.e5bundlecache',qaFixture.homePath+'/Library/Logs'];
  switchModule('history');setHistoryTab('whitelist');await qaSettle();
  const scrollArea=document.getElementById('historyWhitelistPane'),note=scrollArea.querySelector('[data-history-core-note]');
  scrollArea.querySelector('.list-body').scrollTop=scrollArea.querySelector('.list-body').scrollHeight;await qaSettle();
  document.querySelector('.workspace-body').scrollTop=document.querySelector('.workspace-body').scrollHeight;await qaSettle();
  const text=document.createRange();text.selectNodeContents(note);
  const bounds=note.getBoundingClientRect(),textBounds=text.getBoundingClientRect(),viewport=scrollArea.getBoundingClientRect();
  qaAssert(note.clientHeight>=note.scrollHeight,'the footer note is not compressed or clipped: '+note.clientHeight+' < '+note.scrollHeight);
  qaAssert(textBounds.top>=bounds.top-1&&textBounds.bottom<=bounds.bottom+1,'the footer contains the full text height');
  qaAssert(bounds.top>=viewport.top-1&&bounds.bottom<=viewport.bottom+1,'scrolling to the end fully reveals the footer note');
  qaAssert(bounds.top>=document.querySelector('.top-header').getBoundingClientRect().bottom-1&&bounds.bottom<=innerHeight+1,'the complete footer note is visible inside the window');
`;
for(const width of [880,1380])for(const theme of ['dark','light'])for(const lang of ['zh','en'])scenarios.push({name:'history-footer-'+width+'-'+theme+'-'+lang,width,height:width===880?620:860,script:'qaReset();document.documentElement.dataset.theme="'+theme+'";'+(lang==='en'?'await qaEn("history footer",async()=>{});':'')+historyFooterScript});
const historyCompactPrep = `
  STATE.historyLogs=Array.from({length:16},(_,idx)=>({...structuredClone(STATE.historyLogs[0]),id:'fixture-history-'+idx,action:['深度清理','AI 清理','应用卸载','构建清理'][idx%4],time:'2026-11-14 08:'+String(45-idx),sizeGb:(idx+1)*0.12}));
  STATE.historyLogs[1].partialRestoreAt=Date.now();
  STATE.historyLogs[1].failedPaths=[{path:qaFixture.homePath+'/Library/Caches/Canvas/two',error:'Permission denied'}];
  STATE.historyLogs[2].restoreData.unavailableReason='这条记录没有保存原始路径';
  STATE.whitelist=Array.from({length:40},(_,idx)=>qaFixture.homePath+'/Documents/Protected/'+String(idx+1).padStart(2,'0'));
  STATE.whitelistWarnings=['/tmp/fixture-rule: Permission denied'];
  switchModule('history');await qaSettle();
`;
const historyCompactSteps = {
  list: `
    const rows=Array.from(document.querySelectorAll('.history-record'));
    qaAssert(rows.length===16&&rows.every(d=>!d.open),'records start as compact summaries');
    qaAssert(rows.every(d=>d.querySelector('summary').getBoundingClientRect().height<=72),'summary rows stay compact');
    qaAssert(!document.getElementById('historyWhitelistPane').getClientRects().length,'protected paths are in their own tab');
    qaAssert(!document.querySelector('.summary-banner').getClientRects().length&&!document.querySelector('.search-box').getClientRects().length,'history removes duplicate summary and unused search');
    qaAssert(document.querySelector('[data-history-copy]').getClientRects().length,'copy is available for records');
    qaAssert(rows[1].querySelector('.badge').textContent===t('部分完成')&&rows[2].querySelector('.badge').textContent===t('清单未保存'),'partial and unavailable records stay visible in summaries');
  `,
  details: `
    document.querySelectorAll('.history-record')[1].open=true;
    document.querySelectorAll('.history-record')[1].querySelector('.history-paths').open=true;
    qaAssert(document.querySelector('.history-record[open] .history-failure').textContent.includes('Permission denied'),'expanded record keeps the failure path and reason');
    qaAssert(document.querySelector('.history-record[open] button').disabled===false,'the saved manifest remains available for retry');
  `,
  protection: `
    setHistoryTab('whitelist');await qaSettle();
    qaAssert(document.querySelectorAll('.history-whitelist-row').length===40,'all authoritative protected paths remain available');
    qaAssert(!document.getElementById('historyRestorePane').getClientRects().length&&!document.querySelector('[data-history-copy]').getClientRects().length,'protection view hides history and its copy action');
    const note=document.querySelector('[data-history-core-note]'),bounds=note.getBoundingClientRect();
    qaAssert(note.clientHeight>=note.scrollHeight&&bounds.bottom<=innerHeight,'the core protection note remains complete with a long list');
    qaAssert(document.querySelector('.history-tab-warning').getClientRects().length&&document.querySelector('.history-warning').getClientRects().length,'inactive protection rules stay visible');
  `,
  empty: `
    STATE.historyLogs=[];STATE.whitelist=[];STATE.whitelistWarnings=[];renderModule();await qaSettle();
    qaAssert(document.querySelector('#historyRestorePane .empty-title').textContent===t('还没有清理记录'),'empty history has its own truthful state');
    qaAssert(document.querySelector('[data-history-copy]').disabled,'empty history cannot copy records');
    setHistoryTab('whitelist');
    qaAssert(document.querySelector('#historyWhitelistPane .empty-title').textContent===t('还没有自定义保护路径'),'empty protection list has its own state');
    qaAssert(document.querySelector('[data-history-core-note]').getClientRects().length&&document.getElementById('customWhitelistInput').getClientRects().length,'empty protection keeps system rules and add control visible');
  `,
};
const historyContrastCheck = `
  const rgb=value=>value.match(/[0-9.]+/g).map(Number);
  const luminance=values=>values.slice(0,3).map(v=>v/255).map(v=>v<=0.04045?v/12.92:Math.pow((v+0.055)/1.055,2.4)).reduce((n,v,i)=>n+v*[0.2126,0.7152,0.0722][i],0);
  const panelRGB=rgb(getComputedStyle(document.querySelector('.history-panel')).backgroundColor);
  document.querySelectorAll('.history-note,.history-record-main .row-sub,.history-record .badge,.history-warning').forEach(node=>{
    if(!node.getClientRects().length)return;
    const style=getComputedStyle(node),foreground=rgb(style.color),background=rgb(style.backgroundColor),alpha=background[3]??1;
    const base=background.slice(0,3).map((v,i)=>v*alpha+panelRGB[i]*(1-alpha)),a=luminance(foreground),b=luminance(base);
    qaAssert((Math.max(a,b)+0.05)/(Math.min(a,b)+0.05)>=4.5,'history small text meets 4.5 contrast: '+node.className);
  });
`;
for(const width of [880,1380])for(const theme of ['dark','light'])for(const lang of ['zh','en'])for(const [kind,steps] of Object.entries(historyCompactSteps))scenarios.push({name:'history-compact-'+kind+'-'+width+'-'+theme+'-'+lang,width,height:width===880?620:860,script:'qaReset();document.documentElement.dataset.theme="'+theme+'";'+(lang==='en'?'await qaEn("history compact",async()=>{});':'')+historyCompactPrep+steps+'await qaSettle();'+historyContrastCheck+(lang==='en'?'qaAssert(qaLeaks().length===0,"compact history has no untranslated text");':'')+'qaAssert(!__qa.actions.some(a=>["trashRealPaths","restoreTrashSnapshot","addWhitelist","removeWhitelist"].includes(a.action)),"viewing records and tabs never mutates files or protection");'});
add('history-tabs-preserve-state', historyCompactPrep + `
  let record=document.querySelector('.history-record');record.open=true;record.querySelector('.history-paths').open=true;record.querySelector('summary').focus();
  renderModule();await qaSettle();
  record=document.querySelector('.history-record');
  qaAssert(record.open&&record.querySelector('.history-paths').open&&document.activeElement===record.querySelector('summary'),'rendering preserves disclosure and keyboard focus');
  document.querySelectorAll('.history-record')[1].open=true;
  qaAssert(document.querySelectorAll('.history-record[open]').length===1,'only one record expands at a time');
  const tab=document.getElementById('historyRestoreTab');tab.focus();tab.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowRight',bubbles:true}));
  qaAssert(document.activeElement===document.getElementById('historyWhitelistTab'),'arrow key reaches protection tab');
  document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:' ',bubbles:true}));
  qaAssert(STATE.historyTab==='whitelist'&&document.getElementById('historyWhitelistTab').getAttribute('aria-selected')==='true','space activates the tab and accessible state');
  let input=document.getElementById('customWhitelistInput');input.value='~/Documents/Unsubmitted';input.focus();
  document.querySelector('.history-warning').open=true;renderModule();await qaSettle();
  input=document.getElementById('customWhitelistInput');
  qaAssert(STATE.historyTab==='whitelist'&&input.value==='~/Documents/Unsubmitted'&&document.activeElement===input,'rendering preserves tab, draft and input focus');
  qaAssert(document.querySelector('.history-warning').open,'expanded protection reasons survive rendering');
  setHistoryTab('restore');setHistoryTab('whitelist');
  qaAssert(input.value==='~/Documents/Unsubmitted','tab switching keeps the draft');
  setHistoryTab('invalid');qaAssert(STATE.historyTab==='restore','unknown tab safely falls back to records');
  qaAssert(!__qa.actions.some(a=>['addWhitelist','removeWhitelist','restoreTrashSnapshot','trashRealPaths'].includes(a.action)),'navigation never sends mutation requests');
`);
add('history-protection-awaits-receipt', `
  switchModule('history');setHistoryTab('whitelist');
  const before=STATE.whitelist.slice(),input=document.getElementById('customWhitelistInput');
  input.value='relative/path';input.form.requestSubmit();
  qaAssert(!__qa.actions.some(a=>a.action==='addWhitelist'),'form retains absolute path validation');
  input.value='~/Documents/New Protection';input.form.requestSubmit();
  const request=__qa.actions.find(a=>a.action==='addWhitelist');
  qaAssert(request.path===qaFixture.homePath+'/Documents/New Protection'&&STATE.whitelist.length===before.length,'form submits exact path and waits for native receipt');
  onNativeWhitelistChanged({ok:false,action:'addWhitelist',path:request.path,error:'Permission denied',whitelist:before});
  qaAssert(STATE.historyTab==='whitelist'&&document.querySelectorAll('.history-whitelist-row').length===before.length,'failed addition retains the protection list and tab');
  document.querySelector('.history-whitelist-row .row-remove').click();
  qaAssert(__qa.actions.some(a=>a.action==='removeWhitelist'&&a.path===absolutePath(before[0]))&&STATE.whitelist.length===before.length,'remove waits for authoritative receipt');
  onNativeWhitelistChanged({ok:false,action:'removeWhitelist',path:absolutePath(before[0]),error:'Permission denied',whitelist:before});
  qaAssert(STATE.whitelist[0]===before[0]&&document.querySelectorAll('.history-whitelist-row').length===before.length,'failed removal keeps the protected path');
`);
add('apps-search', `switchModule('software'); handleSearch('canvas editor'); qaAssert(document.querySelectorAll('#moduleStage .list-row').length===1,'app search filters rows'); qaAssert(STATE.appsList.every(a=>!a.checked),'search does not authorize deletion');`);
add('apps-selection-confirm', `switchModule('software'); toggleAppCheck(0); openConfirmSheet(); await new Promise(r=>setTimeout(r,80)); qaAssert(document.querySelector('.app-shell').inert,'modal isolates background'); qaAssert(document.activeElement.textContent.includes('取消'),'cancel is initial focus'); qaAssert(document.getElementById('confirmModalItemsList').textContent.includes('Canvas Editor 0.app'),'exact app path is previewed');`);
add('apps-no-bundle-confirm', `switchModule('software'); toggleAppCheck(0); toggleAppSubpathCheck(0,0); openConfirmSheet(); qaAssert(!document.getElementById('confirmModalItemsList').textContent.includes('/Applications/'),'unchecked bundle not previewed');qaAssert(document.getElementById('confirmModalTitle').textContent.includes('缓存与配置'),'preview cannot claim the app will be uninstalled');qaAssert(document.getElementById('heroStatSub').textContent.includes('保留应用'),'selection summary describes the actual selected paths');`);
add('apps-cache-only', `switchModule('software'); setUninstallMode('cache_only'); toggleAppCheck(0); qaAssert(selectedSubpaths(STATE.appsList[0],STATE.uninstallMode).every(p=>p.kind==='cache'),'cache mode preserves config and app'); openConfirmSheet();`);
const appsScanningSetup = `
  window.isNativeMacApp=false;onNativeRealScanStarted();
  STATE.appSort='name';STATE.selectedAppIdx=1;
`;
const appsScanCases = {
  cold: `
    STATE.appsList=[];switchModule('software');await qaSettle();
    const skeleton=document.querySelector('.app-scan-skeleton');
    qaAssert(skeleton&&skeleton.getAttribute('aria-busy')==='true','cold startup displays the uninstall skeleton');
    const panes=[...skeleton.children].filter(el=>el.classList.contains('panel-card'));
    qaAssert(panes.length===2&&panes.every(el=>el.clientWidth>0&&el.clientHeight>0)&&skeleton.querySelectorAll('.skel-row').length===6,'both panes and six application rows are visible');
    qaAssert(!skeleton.querySelector('.empty-state'),'generic empty-list decoration preserves the app skeleton');
    qaAssert(skeleton.querySelectorAll('.bento-cell').length===4,'the inspector includes four measured-value placeholders');
    qaAssert([...skeleton.querySelectorAll('.skel-row .skel-app-icon')].every(el=>el.clientWidth===38&&el.clientHeight===38),'icon placeholders reserve the real row size');
    qaAssert(skeleton.textContent.includes(t('正在扫描已安装应用与关联残留…')),'the status describes the pending app scan');
    qaAssert(!document.getElementById('moduleStage').textContent.includes(t('当前没有可显示的应用'))&&!document.getElementById('moduleStage').textContent.includes(t('所选应用已处理完毕')),'pending apps never show a completed or empty state');
    qaAssert(!skeleton.querySelector('img,input'),'the skeleton contains neither broken images nor active selections');
    qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'cold startup cannot preview removal');
  `,
  cached: `
    const missing='orbit-icon://localhost/0000000000000000.png';
    STATE.appsList=structuredClone(qaFixture.appsList.slice(0,2));STATE.appsList[1].icon=missing;
    switchModule('software');
    for(let i=0;i<100&&document.querySelector('img[src="'+missing+'"]');i++)await new Promise(r=>setTimeout(r,20));
    qaAssert(failedAppIcons.has(missing)&&!document.querySelector('img[src="'+missing+'"]'),'a real 404 image event removes every broken image');
    const row=document.querySelectorAll('#moduleStage .list-row')[1],slot=row.querySelector('.app-icon-slot');
    qaAssert(slot.clientWidth===38&&slot.clientHeight===38&&!slot.classList.contains('has-icon'),'the failed image keeps the same row geometry');
    qaAssert(getComputedStyle(slot.querySelector('.app-icon-fallback')).visibility==='visible','the vector fallback remains visible');
    const detail=document.querySelector('.inspector-content .app-icon-slot');
    qaAssert(detail.clientWidth===46&&detail.clientHeight===46&&!detail.querySelector('img'),'the detail has a full-size vector fallback');
    qaAssert(document.querySelector('.app-scan-status').textContent===t('正在更新列表…'),'a cached list names its refresh state');
    qaAssert([...document.querySelectorAll('#moduleStage input[type="checkbox"]')].every(el=>el.disabled),'cached app and path checkboxes are read-only');
    qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'a cached list cannot preview removal');
    toggleAppCheck(1);qaAssert(STATE.appsList.every(app=>!app.checked),'an old list cannot authorize a new choice');
    renderModule();qaAssert(!document.querySelector('img[src="'+missing+'"]'),'rerendering does not retry a known failed image');
  `,
  ready: `
    STATE.appsList=structuredClone(qaFixture.appsList.slice(0,2));switchModule('software');
    const selected=STATE.appsList[1].id,apps=structuredClone([qaFixture.appsList[3],qaFixture.appsList[0],qaFixture.appsList[1]]);
    onNativeAppsScanReady({appsList:apps,homePath:qaFixture.homePath});await qaSettle();
    qaAssert(STATE.appsScanReady&&!STATE.scanCompleted&&STATE.scanRunning,'the apps section is ready while other modules still scan');
    qaAssert(!scanResultsUsable()&&softwareAppsUsable(),'early readiness preserves the full-scan authorization contract');
    qaAssert(STATE.appsList[STATE.selectedAppIdx].id===selected,'the inspected application survives the reordered receipt');
    qaAssert(document.getElementById('navMetaSoftware').textContent===t('{n} 应用',{n:3}),'the sidebar publishes the actual app count immediately');
    qaAssert(document.querySelector('.app-scan-status').textContent===t('已就绪 · 其他模块扫描中'),'the list explains that the rest of the scan is still running');
    const idx=STATE.selectedAppIdx;toggleAppCheck(idx);toggleAppSubpathCheck(idx,0);
    qaAssert(STATE.appsList[idx].checked&&!STATE.appsList[idx].subpaths[0].checked,'the user can choose cache and keep the bundle before the full receipt');
    const button=document.getElementById('primaryBtnText').closest('button');
    qaAssert(!button.disabled,'an early app choice enables preview');
    openConfirmSheet();await qaSettle();
    qaAssert(document.getElementById('confirmModal').classList.contains('open'),'the early app choice opens a preview');
    qaAssert(!document.getElementById('confirmModalItemsList').textContent.includes('/Applications/'),'the preview respects the unchecked bundle');
    closeConfirmSheet();
    qaAssert(!__qa.actions.some(a=>a.action==='trashRealPaths'),'opening and closing the preview never removes files');
    const slots=[...document.querySelectorAll('#moduleStage .app-icon-slot')];
    for(let i=0;i<100&&slots.some(slot=>!slot.classList.contains('has-icon'));i++)await new Promise(r=>setTimeout(r,20));
    qaAssert(slots.every(slot=>slot.classList.contains('has-icon')&&getComputedStyle(slot.querySelector('.app-icon-fallback')).visibility==='hidden'),'successful app images replace their vector plates');
  `,
};
for(const width of [880,1380])for(const theme of ['light','dark'])for(const lang of ['zh','en'])for(const [kind,steps] of Object.entries(appsScanCases)){
  scenarios.push({name:'apps-scan-'+kind+'-'+width+'-'+theme+'-'+lang,width,height:width===880?620:860,
    script:'qaReset();document.documentElement.dataset.theme="'+theme+'";'+appsScanningSetup+(lang==='en'?'qaEnglishFixture();I18N.setLang("en",false);':'')+steps+(lang==='en'?'await qaEn("app scan state");':'')});
}
const uninstallApp = { ...fixture.appsList[0], subpaths: [
  fixture.appsList[0].subpaths[0],
  { path: '~/Library/Containers/org.example.canvas.0/Data/Library/Caches', kind: 'cache', sizeGb: 0.3, size: '0.30 GB', checked: true, collapseRoot: '~/Library/Containers/org.example.canvas.0' },
  { path: '~/Library/Containers/org.example.canvas.0/Data/Library/Preferences', kind: 'config', sizeGb: 0.2, size: '0.20 GB', checked: false, collapseRoot: '~/Library/Containers/org.example.canvas.0' },
  { path: '~/Library/LaunchAgents/org.example.canvas.0.plist', kind: 'launch', sizeGb: 0, size: '0 B', checked: true },
  { path: '/Library/Application Support/org.example.canvas.0', kind: 'config', sizeGb: 0, size: '0 B', checked: false, tier: 'protected', reason: '需要管理员权限，仅列出' },
] };
const uninstallPrep = `window.qaUninstallApp=${JSON.stringify(uninstallApp)};window.qaUninstallScan=()=>onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[structuredClone(qaUninstallApp)]});switchModule('software');`;
add('apps-complete-rescan-sections', uninstallPrep + `
  setUninstallMode('complete');qaUninstallScan();
  const app=STATE.appsList[0];
  qaAssert(!app.keepPersonal&&app.subpaths.filter(p=>p.tier!=='protected').every(p=>p.checked),'a new scan keeps complete-mode path defaults');
  qaAssert(!app.checked,'a new scan cannot authorize app removal');
  qaAssert(document.querySelector('.uninstall-summary').textContent.includes('彻底卸载将移入废纸篓'),'an unselected app still describes its complete-mode preset');
  toggleAppCheck(0);
  qaAssert(document.querySelector('.bento-4').textContent.includes('清除配置')&&document.querySelector('.bento-4').textContent.includes('彻底卸载'),'the bento card follows complete mode');
  qaAssert(document.querySelector('.uninstall-summary').textContent.includes('彻底卸载将移入废纸篓')&&!document.querySelector('.uninstall-summary').textContent.includes('仅清缓存只处理'),'the summary describes the selected mode');
  const remove=document.querySelector('[data-uninstall-section="remove"]'),protectedPaths=document.querySelector('[data-uninstall-section="protected"]');
  qaAssert(remove.querySelectorAll('input[type=checkbox]').length>0&&!protectedPaths.querySelector('input'),'protected paths are separate from selectable rows');
  qaAssert(protectedPaths.querySelector('svg')&&protectedPaths.textContent.includes('需要管理员权限，仅列出')&&protectedPaths.querySelector('.finder-action').textContent.includes('在访达中显示'),'locked paths show a reason and a Finder action');
  protectedPaths.querySelector('.finder-action').click();
  qaAssert(__qa.actions.some(a=>a.action==='revealInFinder'&&a.path===qaUninstallApp.subpaths[4].path),'Finder receives the exact protected path');
  let merged=remove.querySelector('[data-collapse-root]');
  merged.querySelector('summary .path-label').click();
  qaAssert(!merged.open&&__qa.actions.some(a=>a.action==='revealInFinder'&&a.path===qaUninstallApp.subpaths[1].collapseRoot),'root path reveals in Finder without expanding the details');
  merged.open=true;
  qaAssert(merged.textContent.includes('含缓存与配置')&&merged.querySelectorAll('.app-path-entry').length===2,'the merged root exposes both partitions');
  merged.querySelector('.app-path-entry .path-label').click();
  qaAssert(merged.open&&app.subpaths[1].checked&&__qa.actions.some(a=>a.action==='revealInFinder'&&a.path===app.subpaths[1].path),'child Finder clicks preserve details and selection');
  merged.querySelectorAll('.app-path-entry input')[1].click();
  merged=document.querySelector('[data-collapse-root]');
  let rootCheck=merged.querySelector('summary input');
  qaAssert(!app.subpaths[2].checked&&!rootCheck.checked&&rootCheck.indeterminate&&rootCheck.getAttribute('aria-checked')==='mixed','a partially selected root stays grouped and visibly mixed');
  const mixedStyle=getComputedStyle(rootCheck),mixedMark=getComputedStyle(rootCheck,'::after');
  qaAssert(mixedStyle.backgroundColor===getComputedStyle(document.querySelector('[data-uninstall-section="remove"] input:checked')).backgroundColor&&mixedMark.content==='""'&&mixedMark.borderTopWidth==='2px'&&mixedMark.borderTopStyle==='solid','a mixed root has an accent background and visible horizontal mark');
  rootCheck.click();
  rootCheck=document.querySelector('[data-collapse-root] summary input');
  qaAssert(app.subpaths.filter(p=>p.collapseRoot).every(p=>p.checked)&&rootCheck.checked&&!rootCheck.indeterminate&&rootCheck.getAttribute('aria-checked')==='true','clicking a mixed root selects every child');
  rootCheck.click();
  qaAssert(app.subpaths.filter(p=>p.collapseRoot).every(p=>!p.checked),'the root checkbox deselects every child');
  merged=document.querySelector('[data-collapse-root]');rootCheck=merged.querySelector('summary input');
  qaAssert(!merged.open&&!rootCheck.checked&&!rootCheck.indeterminate&&rootCheck.getAttribute('aria-checked')==='false','root deselection keeps a compact unchecked details row');
  rootCheck.click();
  qaAssert(app.subpaths.filter(p=>p.collapseRoot).every(p=>p.checked)&&document.querySelector('[data-collapse-root] summary input').checked,'an unchecked root can select every child again');
  qaAssert(!__qa.actions.some(a=>a.action==='trashRealPaths'),'mode and checkbox interactions never move files');
`);
add('apps-standard-cache-rescan-sections', uninstallPrep + `
  for(const mode of ['standard','cache_only']){
    setUninstallMode(mode);qaUninstallScan();
    const app=STATE.appsList[0],keep=document.querySelector('[data-uninstall-section="keep"]');
    qaAssert(app.keepPersonal&&!app.subpaths[2].checked,'retained config survives a new scan');
    qaAssert(keep&&!keep.querySelector('input')&&keep.textContent.includes('保留'),'retained paths use labels without disabled checkboxes');
    const hint=mode==='cache_only'?'切换至「标准卸载」或「彻底卸载」可一并处理应用与数据。':'切换至「彻底卸载」可一并清理个人配置与容器。';
    qaAssert(keep.textContent.includes(t(hint)),'retained guidance describes everything the current mode preserves');
    keep.querySelector('.path-label').click();
    const keptPath=mode==='cache_only'?app.subpaths[0].path:app.subpaths[2].path;
    qaAssert(__qa.actions.some(a=>a.action==='revealInFinder'&&a.path===keptPath),'retained paths can be revealed in Finder');
    qaAssert(app.subpaths[0].checked===(mode==='standard')&&app.subpaths[3].checked===(mode==='standard'),'bundle and launch selection follow the preset');
  }
`);
add('apps-complete-admin-warning', uninstallPrep + `
  setUninstallMode('complete');qaUninstallApp.needsAdmin=true;Object.assign(qaUninstallApp.subpaths[0],{tier:'protected',reason:'需要管理员权限，仅列出'});qaUninstallScan();toggleAppCheck(0);
  const warning=document.querySelector('.uninstall-summary.warning');
  qaAssert(warning&&warning.getAttribute('role')==='status'&&warning.textContent.includes('无法自动删除主程序')&&warning.textContent.includes('本次仅清理')&&warning.textContent.includes('访达'),'complete mode clearly warns that the main bundle remains');
  qaAssert(!selectedSubpaths(STATE.appsList[0],'complete').some(p=>p.kind==='app')&&!document.querySelector('[data-uninstall-section="protected"] input'),'the protected bundle cannot join automatic removal');
`);
add('apps-complete-root-receipt-restore', uninstallPrep + `
  setUninstallMode('complete');qaUninstallScan();toggleAppCheck(0);openConfirmSheet();
  const before=STATE.appsList[0];window.executeConfirmedClean();
  const request=__qa.actions.find(a=>a.action==='trashRealPaths');
  qaAssert(request&&request.paths.some(p=>p.endsWith('/Data/Library/Preferences')),'review submits the selected partitions');
  const root=qaFixture.homePath+'/Library/Containers/org.example.canvas.0';
  const moved=[qaUninstallApp.appPath,root,qaFixture.homePath+qaUninstallApp.subpaths[3].path.slice(1)].map((original,i)=>({original,trashed:qaFixture.homePath+'/.Trash/uninstall-'+i}));
  onNativeTrashResult({requestId:request.requestId,moved,movedCount:moved.length,failed:[],skipped:[]});
  qaAssert(before.subpaths.filter(p=>p.collapseRoot).every(p=>p.cleaned&&!p.checked)&&before.cacheSizeGb===0&&before.configSizeGb===0&&!STATE.appsList.length,'a root receipt updates every partition, total, and app row');
  const history=STATE.historyLogs.find(h=>h.restoreData?.requestId===request.requestId);
  qaAssert(history.restoreData.paths.includes(root)&&!history.restoreData.paths.some(p=>p.startsWith(root+'/'))&&history.restoreData.trashedPaths[root]===moved[1].trashed,'history records the actual atomic root and Trash location');
  submitRestore(history,history.restoreData.paths);
  const restore=__qa.actions.find(a=>a.action==='restoreTrashSnapshot');
  qaAssert(restore.paths.includes(root)&&!STATE.appsList.length,'restore waits for the actual native receipt');
  onNativeRestoreResult({requestId:restore.requestId,restored:restore.paths,failed:[]});
  qaAssert(STATE.appsList.length===1&&STATE.appsList[0].cacheSizeGb===0.3&&STATE.appsList[0].configSizeGb===0.2&&!STATE.appsList[0].subpaths.some(p=>p.cleaned),'restoration recovers the original app metadata and children');
`);
add('apps-complete-english', uninstallPrep + `
  await qaEn('complete uninstall',async()=>{setUninstallMode('complete');qaUninstallScan();toggleAppCheck(0);});
  qaAssert(document.querySelector('.uninstall-summary').textContent.includes('Trash')&&!qaLeaks().length,'complete mode and every section are translated');
  qaUninstallApp.needsAdmin=true;Object.assign(qaUninstallApp.subpaths[0],{tier:'protected',reason:'需要管理员权限，仅列出'});qaUninstallScan();toggleAppCheck(0);
  await qaEn('administrator uninstall warning',async()=>{});
  qaAssert(document.querySelector('.uninstall-summary.warning')&&!qaLeaks().length,'the protected-bundle warning is translated');
`);
add('clean-empty', `onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[]}); switchModule('clean'); qaAssert(document.querySelector('.empty-title').textContent.includes('未发现'),'empty scan has truthful state'); qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'empty scan cannot remove');`);
add('clean-filter', `switchModule('clean'); setCleanFilter('review'); qaAssert(document.querySelectorAll('#moduleStage .list-row').length===1,'tier filter works');`);
add('purge-installers-only', `onNativeRealScanComplete({...structuredClone(qaFixture),purgeItems:[]}); switchModule('purge'); qaAssert(document.getElementById('moduleStage').textContent.includes('Canvas Setup.dmg'),'installers remain selectable when no build artifacts exist');`);
add('clean-installer-entry', `
  const files=STATE.installerFiles;
  const entry=document.querySelector('[data-clean-installer-entry]');
  qaAssert(!entry.querySelector('.panel-blank')&&entry.clientHeight<=entry.firstElementChild.offsetHeight+2,'the installer entry stays compact without an empty inspector placeholder');
  const summary=document.querySelector('[data-clean-installer-summary]');
  qaAssert(summary.textContent.includes('1 项')&&summary.textContent.includes(fmtDiskSizeGb(1)),'deep cleanup discloses the shared installer scan');
  __qa.actions=[];document.querySelector('[data-clean-installers]').click();
  qaAssert(STATE.module==='purge'&&STATE.installerFiles===files&&document.getElementById('moduleStage').textContent.includes('Canvas Setup.dmg'),'the entry opens the existing installer results');
  qaAssert(!__qa.actions.some(action=>['requestRealSystemScan','trashRealPaths'].includes(action.action)),'opening installers cannot rescan or move files');
  qaAssert(!files[0].checked,'opening installers preserves their existing selection');
  toggleInstallerCheck(0);openConfirmSheet();
  qaAssert(document.getElementById('confirmModalItemsList').textContent.includes('Canvas Setup.dmg'),'installers retain exact-path preview');
`);
add('clean-installer-entry-empty-caches', `
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[],purgeItems:[]});switchModule('clean');
  qaAssert(document.querySelector('[data-clean-installer-summary]').textContent.includes('1 项'),'installers remain discoverable when no caches exist');
  document.querySelector('[data-clean-installers]').click();
  qaAssert(document.getElementById('moduleStage').textContent.includes('Canvas Setup.dmg'),'installer-only results remain selectable');
`);
add('clean-installer-entry-refresh', `
  onNativeRealScanComplete({...structuredClone(qaFixture),installerFiles:[]});switchModule('clean');
  qaAssert(document.querySelector('[data-clean-installer-summary]').textContent.includes('0 项'),'a later receipt clears the installer count');
  await qaEn('installer entry',async()=>{});
  qaAssert(document.querySelector('[data-clean-installer-summary]').textContent.includes('0 items'),'the installer summary follows the selected language');
`);
add('analyze-drill', `switchModule('analyze'); drillTile(0); qaAssert(STATE.drillStack.length===1,'directory drill works'); qaAssert(currentTiles()[0].name==='Canvas','drill shows children'); drillUp(); qaAssert(STATE.drillStack.length===0,'drill-up works');`);
add('status-search', `switchModule('status'); handleSearch('8123'); qaAssert(document.querySelectorAll('#topProcList .tp-row').length===1,'PID search filters the compact list');openProcDrawer();qaAssert(document.querySelectorAll('#procTbody tr').length===1&&document.getElementById('procSearch').value==='8123','the drawer shares the query');`);
add('doctor-wait', `openDoctorModal(true); qaAssert(document.getElementById('btnDoctorReRun').disabled,'diagnosis awaits receipt'); qaAssert(__qa.actions.some(a=>a.action==='runDoctorReCheck'&&a.requestId),'request is correlated');`);
add('doctor-result', `openDoctorModal(true); onNativeDoctorReport({requestId:_doctorRequestId,checks:[{id:'disk',title:'磁盘剩余空间',detail:'隔离测试结果',passed:true},{id:'permission',title:'完全磁盘访问',detail:'隔离测试结果',passed:false}]}); qaAssert(!document.getElementById('btnDoctorReRun').disabled,'receipt ends wait');`);
add('menu-tray', `document.body.classList.add('menubar-mode'); renderMenuBarTrayContent(); qaAssert(document.getElementById('menubarTrayShell').textContent.length>20,'tray renders');`);
scenarios[scenarios.length-1].width=356;scenarios[scenarios.length-1].height=480;
add('tray-doctor-single-request', `document.body.classList.add('menubar-mode');renderMenuBarTrayContent();__qa.actions=[];document.querySelector('#menubarTrayShell [data-tray-key="doctor"]').click();qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='runDoctorReCheck','tray diagnosis posts one correlated check');qaAssert(document.getElementById('doctorModal').classList.contains('open'),'diagnosis stays inside the tray');`);
scenarios[scenarios.length-1].width=356;scenarios[scenarios.length-1].height=480;
add('modal-keyboard', `switchModule('software'); toggleAppCheck(0); const opener=document.getElementById('primaryBtnText').closest('button');opener.focus();openConfirmSheet();await new Promise(r=>setTimeout(r,80));const cancel=document.activeElement;cancel.dispatchEvent(new KeyboardEvent('keydown',{key:'Tab',shiftKey:true,bubbles:true}));qaAssert(document.activeElement.id==='confirmModalConfirmBtn','Shift-Tab stays inside confirmation');document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Tab',bubbles:true}));qaAssert(document.activeElement===cancel,'Tab cycles to cancel');document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'3',metaKey:true,bubbles:true}));qaAssert(STATE.module==='software','modal blocks module shortcut');document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}));await new Promise(r=>setTimeout(r,50));qaAssert(!document.querySelector('.app-shell').inert,'Escape releases background');qaAssert(document.activeElement===opener,'Escape restores opener focus');`);
add('palette-navigation', `openCommandPalette('系统加速');qaAssert(document.querySelectorAll('#cmdPaletteList .list-row').length===1,'palette filters');document.querySelector('#cmdPaletteList .list-row').click();qaAssert(STATE.module==='optimize','palette reaches maintenance');`);
add('keyboard-module-doctor', `document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'6',metaKey:true,bubbles:true}));qaAssert(STATE.module==='status','module shortcut works');document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'d',metaKey:true,bubbles:true}));qaAssert(document.getElementById('doctorModal').classList.contains('open'),'doctor shortcut works');`);
add('partial-trash-receipt', `switchModule('clean');openConfirmSheet();executeConfirmedClean();const request=__qa.actions.find(a=>a.action==='trashRealPaths');qaAssert(request,'confirmation posts request');onNativeTrashResult({requestId:request.requestId,moved:[{original:request.paths[0],trashed:'/trash/one'}],movedCount:1,failed:request.paths.slice(1).map(path=>({path,error:'Permission denied',pane:'fullDiskAccess'}))});qaAssert(STATE.historyLogs[0].restoreData.paths.length===1,'partial success recorded');qaAssert(document.getElementById('permHint'),'permission failure has recovery action');`);
add('apps-no-matches', `switchModule('software');handleSearch('unmatched-keyword');qaAssert(document.querySelectorAll('#moduleStage .list-row').length===0,'no-match list is empty');qaAssert(getComputedStyle(document.querySelector('.master-detail-grid > .panel-card:nth-child(2)')).display==='none','unmatched inspector is hidden');`);
add('apps-sort-keeps-selection', `switchModule('software');selectAppRow(4);const id=STATE.appsList[4].id;
  const rows=()=>[...document.querySelectorAll('#moduleStage .list-row .row-name')].map(n=>n.textContent);
  document.querySelector('.analysis-sort[onclick*="recent"]').click();
  qaAssert(STATE.appSort==='recent'&&STATE.appsList[STATE.selectedAppIdx].id===id,'sorting keeps the selected app by id, not index');
  const used=STATE.appsList.map(a=>Number.isFinite(a.lastUsedAt)?a.lastUsedAt:null);const firstUnknown=used.indexOf(null);
  qaAssert(firstUnknown>0&&used.slice(0,firstUnknown).every((v,k,all)=>v!==null&&(k===0||all[k-1]>=v))&&used.slice(firstUnknown).every(v=>v===null),'recent sort is newest first with unknown last');
  qaAssert(document.querySelector('.analysis-sort[onclick*="recent"]').getAttribute('aria-pressed')==='true','active sort is exposed');
  const subs=[...document.querySelectorAll('#moduleStage .list-row .row-sub')].map(n=>n.textContent);qaAssert(subs.some(t=>/^最近使用 [0-9]+ 个月前$/.test(t)),'rows show relative time');qaAssert([...document.querySelectorAll('#moduleStage .list-row .row-sub')].some(n=>n.textContent==='最近使用 未记录'),'rows show relative time, unknown as 未记录');
  setAppSort('name');const names=STATE.appsList.map(a=>a.name);qaAssert(names.every((n,k)=>k===0||names[k-1].localeCompare(n,'zh')<=0)&&STATE.appsList[STATE.selectedAppIdx].id===id,'name sort keeps selection');
  const big=STATE.appsList.find(a=>a.id==='fixture-app-5');big.appSizeGb=2.5;big.subpaths[0].sizeGb=2.5;setAppSort('size');qaAssert(STATE.appsList[0].id==='fixture-app-5'&&STATE.appsList[STATE.selectedAppIdx].id===id,'size sort puts the biggest app first');
  qaAssert(!__qa.actions.some(a=>['trashRealPaths','killProcess'].includes(a.action)),'sorting is read only');`);
add('apps-running-blocked', `switchModule('software');const idx=STATE.appsList.findIndex(a=>a.running);selectAppRow(idx);
  const row=document.querySelectorAll('#moduleStage .list-row')[idx];
  qaAssert(row.textContent.includes('运行中')&&document.querySelectorAll('#moduleStage .list-row .badge').length>=1,'running app shows a badge');
  qaAssert(row.querySelector('input[type=checkbox]').disabled,'a running app cannot be selected for removal');
  toggleAppCheck(idx);qaAssert(!STATE.appsList[idx].checked,'direct toggles cannot select a running app');
  const quit=document.querySelector('[data-quit-app]');qaAssert(quit&&!quit.disabled,'the inspector offers 退出应用');
  qaAssert(!STATE.appsList.some((a,k)=>k!==idx&&a.running),'only the running app is flagged');
  quit.click();const request=__qa.actions.find(a=>a.action==='killProcess');
  qaAssert(request&&request.pid===4242&&request.path.endsWith('/Contents/MacOS/Tool')&&request.name==='Tool','quit reuses the killProcess bridge with the main executable');
  qaAssert(document.querySelector('[data-quit-app]').disabled,'a pending quit cannot be repeated');
  onNativeProcessQuitResult({requestId:request.requestId,pid:4242,ok:true});
  qaAssert(STATE.appsList[idx].running&&document.querySelector('[data-quit-app]').textContent.includes('已请求退出'),'the page does not claim the app quit before a rescan');
  qaAssert(!__qa.actions.some(a=>a.action==='trashRealPaths'),'quitting never trashes anything');`);
add('apps-launch-items', `switchModule('software');const idx=STATE.appsList.findIndex(a=>a.subpaths.some(sp=>sp.kind==='launch'));selectAppRow(idx);
  const text=document.getElementById('moduleStage').textContent;
  qaAssert(text.includes('启动项')&&text.includes('需要管理员权限，仅列出'),'user launch item and the admin-only reason are listed');
  const protectedPaths=document.querySelector('[data-uninstall-section="protected"]');
  qaAssert(protectedPaths&&!protectedPaths.querySelector('input')&&protectedPaths.querySelector('svg')&&protectedPaths.querySelector('button'),'root-owned launch items use a lock and Finder action without disabled checkboxes');
  toggleAppCheck(idx);openConfirmSheet();const preview=document.getElementById('confirmModalItemsList').textContent;
  qaAssert(preview.includes('LaunchAgents/org.example.canvas.1.plist')&&!preview.includes('/Library/LaunchDaemons'),'only the user-level launch item joins the removal');`);
add('clean-no-matches', `switchModule('clean');handleSearch('unmatched-keyword');qaAssert(getComputedStyle(document.querySelector('.master-detail-grid > .panel-card:nth-child(2)')).display==='none','unmatched cache inspector is hidden');`);
add('purge-installer-search', `switchModule('purge');handleSearch('Canvas Setup');qaAssert(document.getElementById('moduleStage').textContent.includes('Canvas Setup.dmg'),'installer-only search remains visible');qaAssert(document.querySelector('.inspector-content').querySelectorAll('.bento-cell').length===0,'unmatched build metadata is absent');`);
add('status-missing-sensors', `switchModule('status');STATE.hw={};STATE.power={thermal:'nominal',memPressure:'normal'};renderModule();qaAssert(document.getElementById('statusCardNet').textContent.includes('本机不提供'),'missing network sensor is not zero');qaAssert(document.getElementById('statusCardGpu').textContent.includes('本机不提供'),'missing GPU sensor is not invented');`);
add('frozen-restore-metadata', `switchModule('software');toggleAppCheck(0);openConfirmSheet();executeConfirmedClean();const request=__qa.actions.find(a=>a.action==='trashRealPaths');setSoftwarePanelMode('leftovers');onNativeTrashResult({requestId:request.requestId,moved:request.paths.map(original=>({original,trashed:'/trash/fixture'})),movedCount:request.paths.length,failed:[]});qaAssert(STATE.historyLogs[0].restoreData.type==='software','receipt keeps approved panel context');qaAssert(STATE.historyLogs[0].restoreData.uninstallMode==='standard','receipt keeps approved mode');`);
add('doctor-copy-report', `openDoctorModal(true);onNativeDoctorReport({requestId:_doctorRequestId,checks:[{id:'permission',title:'权限',detail:'测试拒绝结果',passed:false}]});document.querySelector('#doctorModal button[onclick^="copyTextToClipboard"]').click();const request=__qa.actions.find(a=>a.action==='copyText');qaAssert(request&&JSON.parse(request.text).checks[0].passed===false,'copy contains the actual diagnostic results');`);
const unusualPath = "~/Library/Caches/Owner's &quot;cache\nfile\\name";
add('measured-volume-bars', `switchModule('clean');qaAssert(document.querySelector('.prop-bar-fill').style.width==='50%','bar uses the real scan denominator');const item=structuredClone(qaFixture.cleanGroups[0]);item.sizeGb=0.01;onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[item]});qaAssert(document.querySelector('.prop-bar-fill').style.width==='100%','small measured totals are not clamped to a fictional baseline');`);
add('quoted-path-actions', `const item=structuredClone(qaFixture.cleanGroups[0]);item.name="Owner's <cache> &quot;";item.path=${JSON.stringify(unusualPath)};item.subpaths[0].path=${JSON.stringify(unusualPath)};onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[item]});switchModule('clean');qaAssert(!document.querySelector('cache'),'directory names cannot create markup');document.querySelector('.inspector-content .subpath-left span[onclick]').click();const request=__qa.actions.find(a=>a.action==='revealInFinder');qaAssert(request.path===${JSON.stringify(unusualPath)},'Finder receives the unmodified path');`);
add('whitelist-awaits-receipt', `switchModule('clean');const count=STATE.cleanGroups.length;addPathToWhitelist(STATE.cleanGroups[0].path);qaAssert(STATE.cleanGroups.length===count,'adding protection cannot hide paths before receipt');onNativeWhitelistChanged({ok:false,action:'addWhitelist',path:STATE.cleanGroups[0].path,error:'测试拒绝',whitelist:qaFixture.whitelist});qaAssert(STATE.cleanGroups.length===count,'failed whitelist update keeps candidate visible');`);
add('sensors-become-unavailable', `switchModule('status');const data=structuredClone(qaTelemetry);delete data.net;delete data.diskIo;delete data.gpuPct;delete data.cpuTempC;delete data.fans;data.processes[0].memory_mb=null;onNativeRealTelemetry(data);qaAssert(document.getElementById('statusCardNet').textContent.includes('本机不提供'),'missing sensor replaces old reading');qaAssert(document.getElementById('statusCardGpu').textContent.includes('本机不提供'),'missing GPU does not keep stale value');qaAssert(STATE.processes[0].memory_mb===null,'unreported process memory cannot become zero');`);
add('status-live-preserves-page', `switchModule('status');const panel=document.querySelector('.top-procs');const row=document.querySelector('#topProcList .tp-row');const data=structuredClone(qaTelemetry);data.processes[0].cpu=16;onNativeRealTelemetry(data);qaAssert(document.querySelector('.top-procs')===panel,'telemetry does not rebuild the process panel');qaAssert(document.querySelector('#topProcList .tp-row')===row,'unchanged process set preserves row identity');qaAssert(row.querySelector('.tp-cpu').textContent==='16.0%','current CPU is patched');`);
add('startup-missing-data', `STATE=structuredClone(DEFAULT_STATE);switchModule('status');qaAssert(memPercent()===null&&diskUsedPercent()===null,'unmeasured capacities are unknown');qaAssert(document.getElementById('sidebarFreeDisk').textContent.includes('未知'),'sidebar cannot show fabricated free space');qaAssert(!buildMenuBarTrayHTML().includes('已用 0.0 / 0 GB'),'tray never invents zero memory');`);
add('scan-permission-partial', `onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[],readWarnings:[{path:qaFixture.homePath+'/Library/Caches/Unread',reason:'目录读取超时，未计入本次扫描'}]});switchModule('clean');qaAssert(document.querySelector('.empty-title').textContent.includes('未能读取'),'restricted scan cannot claim an empty directory');qaAssert(document.getElementById('scanSourceBadge').textContent.includes('受限'),'summary discloses partial data');const detail=document.querySelector('#moduleStage details');qaAssert(detail&&detail.textContent.includes('Library/Caches'),'restricted paths within this module are inspectable');detail.open=true;`);
for (const module of ['clean', 'ai_moon', 'software', 'purge']) {
  add(`${module}-failure-state`, `switchModule('${module}');${module === 'software' ? 'toggleAppCheck(0);' : ''}openConfirmSheet();executeConfirmedClean();const request=__qa.actions.find(a=>a.action==='trashRealPaths');qaAssert(request,'selected paths produce a request');onNativeTrashResult({requestId:request.requestId,moved:[],movedCount:0,failed:request.paths.map(path=>({path,error:'隔离测试：读取被拒绝'}))});qaAssert(document.getElementById('moduleStage').textContent.includes('隔离测试：读取被拒绝'),'receipt shows the failed path reason');onNativeRealScanComplete(structuredClone(qaFixture));qaAssert(!document.getElementById('moduleStage').textContent.includes('隔离测试：读取被拒绝'),'automatic rescan clears the stale failed path reason');`);
}
add('ai-protected-inspector', `switchModule('ai_moon');selectMoonRow(4);qaAssert(document.querySelector('.inspector-content').textContent.includes('未提交'),'worktree state is explicit');qaAssert(!document.querySelector('.inspector-content input[type=checkbox]'),'worktree inspection has no removal checkbox');const before=STATE.aiMoonBands[4].checked;toggleMoonCheck(4);qaAssert(STATE.aiMoonBands[4].checked===before,'protected group cannot be selected');qaAssert(document.getElementById('heroDesc').textContent.includes('不是 CLI'),'UI distinguishes local scanner from CLI');`);
add('ai-version-filter', `switchModule('ai_moon');setAIFilter('review');qaAssert(document.querySelectorAll('#moduleStage .list-row').length===1,'only eligible old version is reviewable');qaAssert(document.querySelector('.inspector-content').textContent.includes('2.0.0'),'inspector follows filter');toggleMoonCheck(1);openConfirmSheet();const text=document.getElementById('confirmModalItemsList').textContent;qaAssert(text.includes('versions/2.0.0')&&!text.includes('versions/2.1.0'),'preview never expands to the current version');`);
add('ai-current-version-small-window', `document.documentElement.dataset.theme='light';switchModule('ai_moon');setAIFilter('protected');selectMoonRow(2);qaAssert(document.querySelector('.inspector-content').textContent.includes('当前启动器'),'current version has a keep reason');qaAssert(!document.querySelector('.inspector-content input'),'protected version has no checkbox');`);
scenarios[scenarios.length-1].width=880;scenarios[scenarios.length-1].height=620;
add('ai-mixed-subpath-selection', `const row=structuredClone(qaFixture.aiMoonBands[0]);row.tier='review';row.checked=false;row.subpaths.forEach(sp=>sp.checked=false);row.subpaths[0].tier='protected';row.subpaths[0].checked=false;row.subpaths[0].reason='隔离测试：工具正在运行';onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:[row]});switchModule('ai_moon');toggleMoonCheck(0);qaAssert(!STATE.aiMoonBands[0].subpaths[0].checked,'select-all preserves the protected cache');openConfirmSheet();qaAssert(!document.getElementById('confirmModalItemsList').textContent.includes('/one'),'frozen preview excludes protected paths');`);
add('clean-unknown-small-allocation', `const row=structuredClone(qaFixture.cleanGroups[0]);row.tier='review';row.checked=false;row.sizeGb=0.000004096;row.items=1;row.filesCount='1 个文件 · 1 个路径';row.lastMod='2026-10-30 12:34';row.subpaths=[{path:row.path+'/small',sizeGb:row.sizeGb,size:'4.1 KB',tier:'review',checked:false}];onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[row]});switchModule('clean');qaAssert(document.querySelector('.size-cell').textContent==='4.1 KB','small cache is not inflated to 0.01 GB');qaAssert(document.querySelector('.inspector-content').textContent.includes('1 个文件'),'actual file facts are displayed');qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'unknown cache needs explicit selection');toggleSubpathCheck(0,0);openConfirmSheet();qaAssert(document.getElementById('confirmModalItemsList').textContent.includes('/small'),'selection previews the real child');`);
add('clean-partial-path-protected', `const row=structuredClone(qaFixture.cleanGroups[0]);row.tier='protected';row.checked=false;row.partial=true;row.subpaths.forEach(sp=>{sp.tier='protected';sp.checked=false;sp.partial=true;sp.reason='达到文件测量上限；只计入已读取部分'});onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[row],readWarnings:[{path:row.path,reason:row.subpaths[0].reason}]});switchModule('clean');qaAssert(!document.querySelector('.inspector-content input'),'partial inventory cannot be selected');qaAssert(document.getElementById('moduleStage').textContent.includes('未完成测量'),'partial state does not claim complete totals');`);
add('analyze-correlated-refresh', `switchModule('analyze');handlePrimaryAction();const request=__qa.actions.find(a=>a.action==='requestDiskAnalyze');qaAssert(request&&request.refresh===true&&request.requestId,'rescan explicitly requests a fresh correlated scan');const oldTotal=STATE.analyzeAllocGb;onNativeDiskAnalyze({requestId:'old',totalGb:999,treemap2D:[]});qaAssert(STATE.analyzeLoading&&STATE.analyzeAllocGb===oldTotal,'old result cannot replace the latest request');onNativeDiskAnalyze({requestId:request.requestId,root:'~',scanStatus:'ok',totalGb:2,totalSizeGb:2,totalLogicalGb:3,fileCount:4,treemap2D:[{name:'Fresh',path:'~/Fresh',sizeGb:2,diskGb:2,isDir:true}],largeFiles:[]});qaAssert(!STATE.analyzeLoading&&STATE.totalAnalyzedGb===2,'latest receipt supplies fresh totals');qaAssert(!document.getElementById('heroHeadline').textContent.includes('全机'),'home scope is not labeled whole machine');`);
add('analyze-scoped-large-files', `switchModule('analyze');const parent=STATE.treemap2D[0];parent.logicalGb=9;parent.files=6;parent.childrenLoaded=true;parent.aggregated={count:3,sizeGb:1};parent.largeFiles=[{name:'Project archive',path:'~/Projects/a.zip',sizeGb:1},{name:'Outside',path:'~/Downloads/b.zip',sizeGb:2}];drillTile(0);qaAssert(document.querySelector('.facts-bar').textContent.includes('文件 6'),'drill-down reports its own file count');qaAssert(document.querySelector('.facts-bar').textContent.includes('9.00 GB'),'drill-down reports its own logical size');qaAssert(currentLargeFiles().length===1,'outside large files are not mixed into the current directory');qaAssert(!document.getElementById('moduleStage').textContent.includes('Outside'),'outside file is not displayed');`);
add('analyze-aggregated-only', `switchModule('analyze');STATE.treemap2D=[];STATE.analyzeAllocGb=2;STATE.analyzeAggregated={count:14,sizeGb:2,items:[{name:'cache-a.bin',path:'~/Library/Caches/cache-a.bin',sizeGb:0.8,fileCount:1,isDir:false,modified:1761739200},{name:'logs',path:'~/Library/Logs',sizeGb:0.6,fileCount:4,isDir:true}]};STATE.analyzeFileCount=14;renderModule();qaAssert(document.querySelector('.treemap-tile.tt-others'),'backend aggregation remains in the area map');qaAssert(document.querySelector('.analysis-aggregate-only'),'aggregate-only layer has a specific state');qaAssert(!document.getElementById('moduleStage').textContent.includes('未发现可清理项目'),'space analysis never claims there are no cleanable items');toggleAnalyzeOtherItems(true);qaAssert(document.querySelectorAll('.analysis-other-row').length===2,'aggregate exposes its bounded inspectable sample');qaAssert(document.querySelector('.crumb-sel .insp-kind').textContent==='折叠项'&&!document.querySelector('.crumb-actions button[onclick^="revealInFinder"]'),'synthetic aggregate cannot reveal a fake path: the inspector describes the folded group only');`);
add('analyze-search-aggregated', `switchModule('analyze');STATE.analyzeAggregated={count:2,sizeGb:1.4,items:[{name:'cache-a.bin',path:'~/Library/Caches/cache-a.bin',sizeGb:0.8,fileCount:1,isDir:false,reason:''},{name:'other.bin',path:'~/Library/Caches/other.bin',sizeGb:0.6,fileCount:1,isDir:false}]};STATE.searchQuery='cache-a';const input=document.getElementById('searchInput');input.value='cache-a';renderModule();qaAssert(document.querySelectorAll('.analysis-children .list-row').length===1,'search filters the current analysis layer');qaAssert(document.querySelector('.treemap-stage').textContent.includes('cache-a.bin'),'search can surface an aggregated child');qaAssert(document.querySelector('.tt-size').textContent==='800.0MB','matched child keeps its measured size');clearAnalysisSearch();qaAssert(STATE.searchQuery==='','search can be cleared without rescanning');input.value='cache-a';handleSearch('cache-a');`);
add('analyze-no-match', `switchModule('analyze');handleSearch('no-such-path');qaAssert(document.querySelector('.analysis-no-match'),'empty search has a specific result state');qaAssert(document.querySelector('.analysis-no-match').textContent.includes('只覆盖这一层'),'search scope is explicit');document.querySelector('.analysis-no-match button[onclick="clearAnalysisSearch()"]').click();qaAssert(document.querySelectorAll('.analysis-children .list-row').length===3,'clearing search restores the current layer');document.getElementById('searchInput').value='no-such-path';handleSearch('no-such-path');`);
add('analyze-modified-metadata', `switchModule('analyze');selectTile(0);qaAssert(document.querySelector('.crumb-sel small').textContent.includes('12 个文件'),'selection exposes its file count');qaAssert(document.querySelector('.crumb-sel small').textContent.includes('修改于'),'selection exposes its latest modification');qaAssert(!document.querySelector('.treemap-split .rank-dot'),'removed duplicate decorative rank dots');`);
add('analyze-pointer-selection', `switchModule('analyze');const idx=analysisVisibleTiles().findIndex(t=>t.name==='Downloads');const tile=document.querySelector('.treemap-tile[data-idx="'+idx+'"]');tile.click();qaAssert(STATE.analyzeSel===idx,'single click inspects the clicked map item');qaAssert(tile.isConnected,'inspection preserves the click target for a native double click');qaAssert(document.querySelector('.crumb-sel').textContent.includes('Downloads'),'inspector matches the clicked tile');qaAssert(!STATE.collected.length,'inspection never adds a cleanup target');tile.dispatchEvent(new MouseEvent('dblclick',{bubbles:true}));qaAssert(STATE.drillStack[0].path==='~/Downloads','double click enters the same directory');drillUp();qaAssert(analysisVisibleTiles()[STATE.analyzeSel].path==='~/Downloads','going up selects the directory just left');`);
add('analyze-sorted-keyboard', `switchModule('analyze');setAnalyzeSort('name');const map=document.querySelector('.treemap-stage');let tile=map.querySelector('[data-idx="0"]');tile.focus();tile.dispatchEvent(new KeyboardEvent('keydown',{key:'f',bubbles:true,cancelable:true}));qaAssert(__qa.actions.some(a=>a.action==='revealInFinder'&&a.path.endsWith('/Downloads')),'Finder uses the sorted visible item, not the unsorted array');tile.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowRight',bubbles:true,cancelable:true}));qaAssert(!STATE.drillStack.length,'map arrows move instead of entering a directory');qaAssert(document.activeElement.classList.contains('treemap-tile')&&document.activeElement!==tile,'map arrows move focus');const current=document.activeElement;current.dispatchEvent(new KeyboardEvent('keydown',{key:' ',bubbles:true,cancelable:true}));qaAssert(current.isConnected&&document.activeElement===current,'Space inspects without rebuilding the focused tile');qaAssert(document.querySelector('.crumb-sel').textContent.includes(analysisVisibleTiles()[STATE.analyzeSel].name),'keyboard inspection and toolbar agree');current.dispatchEvent(new KeyboardEvent('keydown',{key:'End',bubbles:true,cancelable:true}));qaAssert(document.activeElement===map.querySelector('.treemap-tile:last-child'),'End reaches the last visible tile');document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Home',bubbles:true,cancelable:true}));qaAssert(document.activeElement===map.querySelector('.treemap-tile'),'Home reaches the first visible tile');`);
add('analyze-filtered-navigation', `switchModule('analyze');setAnalyzeSort('name');handleSearch('Projects');drillTile(0);qaAssert(STATE.searchQuery===''&&document.getElementById('searchInput').value==='','changing directories clears the current-layer filter');qaAssert(currentTiles()[0].name==='Canvas'&&document.querySelector('.treemap-tile'),'a parent filter cannot hide its children');drillUp();qaAssert(analysisVisibleTiles()[STATE.analyzeSel].name==='Projects','sorted parent restores the directory just left');setAnalyzeSort('size');qaAssert(analysisVisibleTiles()[STATE.analyzeSel].name==='Projects','sorting keeps the inspected path');handleSearch('Projects');drillTile(0);goBack();qaAssert(STATE.searchQuery===''&&!STATE.drillStack.length,'history navigation resets the old scope filter');goForward();qaAssert(STATE.searchQuery===''&&STATE.drillStack.length===1,'forward navigation returns to the child scope');qaAssert(document.querySelector('.crumb-left button.crumb-item'),'ancestor breadcrumbs are keyboard buttons');`);
add('analyze-keyboard-controls', `switchModule('analyze');qaAssert(!document.querySelector('.treemap-tile button'),'tiles carry no competing action buttons');const button=document.querySelector('.analysis-inspector [aria-label^="在访达中显示"]');button.focus();const key=new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true});button.dispatchEvent(key);qaAssert(!key.defaultPrevented&&!STATE.drillStack.length,'an inspector action keeps its own native keyboard activation');button.click();qaAssert(__qa.actions.some(a=>a.action==='revealInFinder'&&a.path.endsWith('/Projects')),'Finder button still opens its own path');`);
add('analyze-folded-keyboard', `switchModule('analyze');STATE.analyzeAggregated={count:2,sizeGb:1,items:[{name:'small.bin',path:'~/small.bin',sizeGb:0.5,isDir:false}]};renderModule();const tile=document.querySelector('.tt-others');tile.focus();tile.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}));qaAssert(STATE.analyzeOtherOpen,'Enter opens the folded sample');qaAssert(document.activeElement.classList.contains('analysis-other-toggle'),'folded-item keyboard navigation retains focus');`);
add('analyze-small-file-units', `switchModule('analyze');STATE.treemap2D=[{name:'small.bin',path:'~/small.bin',sizeGb:0.000004096,isDir:false}];STATE.analyzeAllocGb=0.000004096;STATE.analyzeAggregated=null;renderModule();qaAssert(document.querySelector('.tt-size').textContent==='4.1KB','map uses real units instead of rounding small files to zero GB');qaAssert(document.querySelector('.treemap-tile').getAttribute('aria-label').includes('4.1 KB'),'accessible size agrees with the visible size');STATE.treemap2D[0].sizeGb=0.04;STATE.analyzeAllocGb=0.04;renderModule();qaAssert(document.querySelector('.tt-size').textContent==='40.0MB','sub-GB map labels use MB');qaAssert(document.querySelector('.size-cell').textContent==='40.0 MB','one-decimal list labels do not show zero GB');qaAssert(document.querySelector('.crumb-sel').textContent.includes('40.0 MB'),'inspection agrees with the list and map size');`);
add('analyze-empty-directory-return', `switchModule('analyze');STATE.treemap2D[0].children=[];STATE.treemap2D[0].childrenLoaded=true;STATE.treemap2D[0].aggregated=null;drillTile(0);const back=document.querySelector('#moduleStage button[onclick="drillUp()"]');qaAssert(back,'empty directories keep a mouse and keyboard return path');back.click();qaAssert(!STATE.drillStack.length&&document.querySelector('.treemap-stage'),'return restores the parent map');`);
add('analyze-async-keyboard-focus', `switchModule('analyze');const parent=STATE.treemap2D[0];parent.children=[];parent.childrenLoaded=false;const tile=document.querySelector('.treemap-tile[data-idx="0"]');tile.focus();tile.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}));const request=__qa.actions.find(a=>a.action==='requestDiskAnalyze');qaAssert(request&&STATE.analyzeLoading,'keyboard entry requests an unloaded child');onNativeDiskAnalyze({requestId:request.requestId,path:parent.path,scanStatus:'ok',totalSizeGb:2,treemap2D:[{name:'loaded.bin',path:parent.path+'/loaded.bin',diskGb:2,isDir:false}],largeFiles:[]});qaAssert(document.activeElement.classList.contains('treemap-tile')&&document.activeElement.textContent.includes('loaded.bin'),'child receipt restores focus inside the loaded map');`);
add('analyze-list-keyboard', `switchModule('analyze');setAnalyzeSort('name');let row=document.querySelector('.analysis-children .list-row[data-idx="0"]');row.focus();row.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowDown',bubbles:true,cancelable:true}));qaAssert(document.activeElement.dataset.idx==='1'&&STATE.analyzeSel===1,'list arrows inspect the same sorted row they focus');document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowRight',bubbles:true,cancelable:true}));qaAssert(STATE.drillStack[0].name==='Library','list Right enters the focused directory');onNativeDiskAnalyze({requestId:STATE.analyzeRequestId,path:'~/Library',scanStatus:'ok',totalSizeGb:7,treemap2D:[{name:'Caches',path:'~/Library/Caches',diskGb:7,isDir:true,childrenLoaded:true}],largeFiles:[]});document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowLeft',bubbles:true,cancelable:true}));qaAssert(!STATE.drillStack.length&&analysisVisibleTiles()[STATE.analyzeSel].name==='Library','list Left restores the sorted parent');qaAssert(document.activeElement.classList.contains('selected')&&document.activeElement.dataset.idx===String(STATE.analyzeSel),'return retains focus on the inspected list row');`);
add('analyze-hover-details', `switchModule('analyze');const tile=document.querySelector('.treemap-tile[data-idx="1"]');tile.style.width='100px';const bar=document.querySelector('.breadcrumb-bar');const before=bar.getBoundingClientRect();tile.dispatchEvent(new MouseEvent('pointerover',{bubbles:true}));await new Promise(r=>setTimeout(r,140));const preview=document.getElementById('tilePreview');qaAssert(preview.classList.contains('show')&&preview.textContent.includes('Library'),'small-tile hover details remain readable below the map');qaAssert(preview.closest('.analysis-map-note'),'hover does not reserve breadcrumb space');const after=bar.getBoundingClientRect();qaAssert(before.width===after.width&&before.height===after.height,'hover does not reflow the context bar');tile.dispatchEvent(new MouseEvent('pointerout',{bubbles:true,relatedTarget:tile.querySelector('.tt-head')}));qaAssert(preview.classList.contains('show'),'moving within the tile does not flicker the preview');tile.dispatchEvent(new MouseEvent('pointerout',{bubbles:true}));qaAssert(!preview.classList.contains('show'),'leaving the tile clears its preview');`);
add('analyze-resize-focus', `switchModule('analyze');const tile=document.querySelector('.treemap-tile[data-idx="1"]');tile.focus();window.dispatchEvent(new Event('resize'));await new Promise(r=>setTimeout(r,180));qaAssert(!tile.isConnected,'resize recalculates map geometry against the current viewport');qaAssert(document.activeElement.classList.contains('treemap-tile')&&document.activeElement.dataset.idx==='1','resizing preserves the focused map item');qaAssert(!__qa.actions.some(a=>a.action==='requestDiskAnalyze'),'resizing never rescans the disk');`);
add('analyze-narrow-pointer', `switchModule('analyze');const map=document.querySelector('.treemap-stage');const before=map.getBoundingClientRect().top;const tile=map.querySelector('.treemap-tile[data-idx="1"]');tile.click();qaAssert(tile.isConnected&&map.getBoundingClientRect().top===before,'narrow-window inspection does not scroll the map out from under the pointer');qaAssert(map.clientHeight>=260,'narrow-window map remains usable');tile.dispatchEvent(new MouseEvent('dblclick',{bubbles:true}));qaAssert(STATE.drillStack[0].name==='Library','double click remains usable in the narrow window');`);
scenarios[scenarios.length-1].width=880;scenarios[scenarios.length-1].height=620;
add('analyze-countdown-escape', `switchModule('analyze');toggleCollect(0);startTrash();document.querySelector('.crumb-basket-btn').focus();document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true,cancelable:true}));qaAssert(!STATE.trashAt&&STATE.collected.length===1,'Escape cancels the countdown from a toolbar control without losing the draft');qaAssert(!__qa.actions.some(a=>a.action==='trashRealPaths'),'cancel never submits a removal');`);
for(const theme of ['light','dark'])scenarios.push({name:'1060-'+theme+'-analyze',width:1060,height:760,script:`qaReset();document.documentElement.dataset.theme='${theme}';switchModule('analyze');qaAssert(document.querySelector('.treemap-stage').clientHeight>=260,'intermediate width keeps the map readable');`});
add('analyze-nested-tiles', `switchModule('analyze');const tile=document.querySelector('.treemap-tile[data-idx="0"]');qaAssert(tile.querySelectorAll('.tt-preview-cell').length===3,'large directory tiles show a nested child map');qaAssert(getComputedStyle(tile.querySelector('.tt-preview')).display!=='none','nested map is visible at the normal window size');qaAssert([...document.querySelectorAll('.crumb-icon-btn')].every(b=>b.textContent.trim()||b.getAttribute('aria-label')),'compact path actions keep accessible names');`);
add('analyze-dominant-directory', `switchModule('analyze');STATE.analyzeAllocGb=717.61;STATE.totalAnalyzedGb=717.61;STATE.analyzeFileCount=2423088;STATE.treemap2D=structuredClone(qaDominantTiles);STATE.analyzeAggregated={count:183,sizeGb:47.1,items:[]};STATE.analyzeStatus='ok';STATE.analyzeSel=0;renderModule();const tile=document.querySelector('.treemap-tile[data-idx="0"]');qaAssert(tile.querySelector('.tt-preview-label b').textContent==='资料','dominant child stays labelled inside the hierarchy');qaAssert(tile.querySelector('.tt-preview-label small').textContent.includes('GB'),'nested label carries its measured size');qaAssert(getComputedStyle(tile.querySelector('.tt-preview')).top==='46px','nested map sits below the parent header');qaAssert(getComputedStyle(document.querySelector('.treemap-tile.tt-others')).opacity==='1','folded items do not look disabled');`);
add('analyze-permission-recovery', `switchModule('analyze');STATE.analyzeStatus='partial';STATE.analyzeRestricted=[{path:qaFixture.homePath+'/Library/Containers/com.example.a',reason:'权限不足'},{path:qaFixture.homePath+'/Library/Containers/com.example.b',reason:'权限不足'},{path:qaFixture.homePath+'/Documents/private',reason:'需要文件访问权限'}];STATE.analyzeRestrictedOpen=true;renderModule();qaAssert(document.querySelector('.permission-recovery'),'restricted paths open a recovery panel');qaAssert(document.querySelectorAll('.permission-group-row').length===2,'restricted paths are grouped by directory');document.querySelector('.permission-recovery-actions [onclick="revealCurrentApp()"]').click();qaAssert(__qa.actions.some(a=>a.action==='revealAppBundle'),'recovery panel can reveal the exact running app');const paneButton=document.querySelector('.permission-group-row .permission-group-pane');paneButton.click();qaAssert(__qa.actions.some(a=>a.action==='openPrivacySettings'&&a.pane==='fullDiskAccess'),'each path group opens its recommended permissions pane');`);
const treemapConcentricCheck = `
  switchModule('analyze');
  const initial=structuredClone(STATE.treemap2D);
  for(const items of [initial,[initial[0]]]){
    STATE.treemap2D=items;STATE.analyzeAggregated=null;renderModule();
    const frame=document.querySelector('.treemap-frame'),stage=frame.querySelector('.treemap-stage'),tile=stage.querySelector('.treemap-tile');tile.click();
    qaAssert(tile.classList.contains('active-tile')&&parseFloat(tile.style.left)===0&&parseFloat(tile.style.top)===0,'the first active tile really touches the top-left map corner');
    const frameStyle=getComputedStyle(frame),stageStyle=getComputedStyle(stage),tileStyle=getComputedStyle(tile);
    for(const side of ['Top','Right','Bottom','Left']){
      qaAssert(parseFloat(frameStyle['padding'+side])>=4&&parseFloat(frameStyle['border'+side+'Width'])===1,'the outer frame supplies padding and the border');
      qaAssert(parseFloat(stageStyle['padding'+side])===0&&parseFloat(stageStyle['border'+side+'Width'])===0,'map percentages use an unpadded, borderless stage');
    }
    for(const corner of ['TopLeft','TopRight','BottomRight','BottomLeft'])qaAssert(parseFloat(frameStyle['border'+corner+'Radius'])===12&&parseFloat(stageStyle['border'+corner+'Radius'])===6&&stageStyle['border'+corner+'Radius']===tileStyle['border'+corner+'Radius'],'the frame, map and active tile have concentric corners');
    const frameBox=frame.getBoundingClientRect(),stageBox=stage.getBoundingClientRect(),activeBox=tile.getBoundingClientRect();
    const inner={left:frameBox.left+parseFloat(frameStyle.borderLeftWidth)+parseFloat(frameStyle.paddingLeft),top:frameBox.top+parseFloat(frameStyle.borderTopWidth)+parseFloat(frameStyle.paddingTop),right:frameBox.right-parseFloat(frameStyle.borderRightWidth)-parseFloat(frameStyle.paddingRight),bottom:frameBox.bottom-parseFloat(frameStyle.borderBottomWidth)-parseFloat(frameStyle.paddingBottom)};
    qaAssert(stageBox.left>=inner.left-0.1&&stageBox.top>=inner.top-0.1&&stageBox.right<=inner.right+0.1&&stageBox.bottom<=inner.bottom+0.1,'the entire stage stays inside the padded frame');
    qaAssert(activeBox.left>=stageBox.left-0.1&&activeBox.top>=stageBox.top-0.1&&activeBox.right<=stageBox.right+0.1&&activeBox.bottom<=stageBox.bottom+0.1,'all active tile edges stay inside the map without clipping');
    qaAssert(tileStyle.boxShadow.includes('inset')&&tileStyle.boxShadow.includes('2px'),'the active white inset ring remains present');
    qaAssert(!frame.contains(document.getElementById('tilePreview')),'hover details remain outside the map frame');
    const noteBox=document.querySelector('.analysis-map-note').getBoundingClientRect();qaAssert(Math.abs(noteBox.left-stageBox.left)<1&&Math.abs(noteBox.right-stageBox.right)<1,'the external readout stays aligned with the unpadded map column');
    __qa.motionEvidence={frame:frameBox.toJSON(),stage:stageBox.toJSON(),active:activeBox.toJSON(),padding:frameStyle.padding,radius:stageStyle.borderRadius};
  }
`;
for(const [width,height] of [[1380,860],[880,620]])for(const theme of ['dark','light']){
  add('analyze-active-tile-frame-concentric-'+width+'-'+theme,`document.documentElement.dataset.theme='${theme}';`+treemapConcentricCheck);
  Object.assign(scenarios.at(-1),{width,height});
}
const restrictedAccessCheck = `
  switchModule('analyze');STATE.analyzeStatus='partial';
  const accessPath=qaFixture.homePath+"/Library/Services/Owner's <Workflow>.workflow";
  const access={path:accessPath,kind:'access',reason:'受目录自身权限或所有者限制（如缺少读取/进入权限），完全磁盘访问权限也无法放行'};
  const system={path:qaFixture.homePath+'/Library/Services/System.workflow',kind:'system',reason:'Protected by macOS'};
  STATE.analyzeRestricted=[access];STATE.analyzeRestrictedOpen=false;renderModule();
  document.querySelector('.facts-bar .as-link').click();
  let recovery=document.querySelector('.permission-recovery'),details=recovery.querySelector('.permission-groups');
  qaAssert(details.open&&details.querySelector('.permission-group-path b').textContent===displayPath(accessPath),'one click exposes a small restriction list with the exact denied path');
  qaAssert(recovery.querySelector('.permission-recovery-head p').textContent===t('这些目录受自身读写/进入权限或所有者限制，开启完全磁盘访问权限也无法放行。可点击「在访达中显示」检查「显示简介 → 共享与权限」，或移除无用目录后重新扫描。'),'directory access restrictions explain Finder permissions rather than privacy authorization');
  qaAssert(!recovery.textContent.includes(t('无需处理'))&&!recovery.textContent.includes(t('分层检查'))&&!recovery.querySelector('[onclick^="openPrivacySettingsForPane"]'),'access restrictions never claim system protection or suggest an unreadable drill-down');
  const actions=recovery.querySelectorAll('.permission-group-actions button');
  qaAssert(actions.length===2&&actions[0].textContent===t('在访达中显示')&&actions[1].textContent===t('复制路径'),'access restrictions offer both Finder and copy actions');
  __qa.actions=[];actions[0].click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='revealInFinder'&&__qa.actions[0].path===accessPath,'Finder receives the exact path including apostrophes and markup characters');
  const originalCopy=copyTextToClipboard;let copied='';copyTextToClipboard=text=>{copied=text;};
  try{actions[1].click();qaAssert(copied===accessPath,'copy receives the exact denied path without changing the system clipboard');}finally{copyTextToClipboard=originalCopy;}
  const show=items=>{STATE.analyzeRestricted=items;STATE.analyzeRestrictedOpen=true;renderModule();return document.querySelector('.permission-recovery');};
  recovery=show([system]);
  qaAssert(recovery.querySelector('.permission-recovery-head p').textContent===t('这些位置即使授予完全磁盘访问权限也无法读取，无需处理。')&&recovery.querySelector('.permission-group-row .row-sub').textContent===t('无需处理')&&!recovery.textContent.includes(t('分层检查')),'system-only paths need no action and cannot prescribe a drill-down');
  recovery=show([access,{path:qaFixture.homePath+'/Documents/Private',kind:'permission',reason:'permission denied'}]);
  qaAssert(recovery.querySelector('.permission-recovery-head p').textContent===t('完全磁盘访问权限要退出并重新打开 orbit 才生效，开关已打开也一样；之后再重新扫描。若设置列表里没有当前应用，先在访达中显示它，再用“+”添加。')&&recovery.querySelector('[onclick*="filesAndFolders"]'),'a mixed privacy denial retains the existing permission-panel guidance');
  recovery=show([{path:qaFixture.homePath+'/Projects/Timeout',kind:'timeout',reason:'read timeout'}]);
  qaAssert(recovery.querySelector('.permission-recovery-head p').textContent===t('这些路径未完成读取，可能达到上限、超时或发生读取错误；见各组原因。权限设置不会消除遍历上限，可进入目录分层检查。')&&recovery.querySelector('.permission-group-row .row-sub').textContent===t('分层检查'),'other read failures retain their existing guidance');
  recovery=show(Array.from({length:6},(_,i)=>({...access,path:'/Volumes/Fixture-'+i+'/Denied'})));
  qaAssert(!recovery.querySelector('.permission-groups').open,'more than five groups remain folded to bound the recovery panel');
  recovery=show([access,system]);
  qaAssert(recovery.querySelector('.permission-recovery-head p').textContent===t('部分目录受自身权限或所有者限制（可在访达中核对），其余受 macOS 系统保护，完全磁盘访问权限均无法放行；见各组原因。'),'mixed access and system restrictions explain both causes');
  const rows=recovery.querySelectorAll('.permission-group-row'),buttons=rows[0].querySelector('.permission-group-actions'),rowBox=rows[0].getBoundingClientRect(),buttonBox=buttons.getBoundingClientRect();
  qaAssert(rows.length===2&&buttons&&rows[1].querySelector('.row-sub').textContent===t('无需处理')&&!rows[0].textContent.includes(t('无需处理'))&&!recovery.textContent.includes(t('分层检查')),'access and system paths stay separate with accurate row actions');
  qaAssert(buttonBox.left>=rowBox.left&&buttonBox.right<=rowBox.right+1&&getComputedStyle(buttons).flexWrap==='nowrap','both access actions fit the narrow panel without wrapping or overflow');
  if(I18N.lang==='en')qaAssert(qaLeaks().length===0,'restriction guidance and actions are fully translated: '+qaLeaks().join(' | '));
`;
for(const [width,height] of [[1380,860],[880,620]])for(const theme of ['dark','light'])for(const lang of ['zh','en']){
  add('analyze-restricted-access-and-system-'+width+'-'+theme+'-'+lang,`document.documentElement.dataset.theme='${theme}';${lang==='en'?"qaEnglishFixture();I18N.setLang('en',false);":''}`+restrictedAccessCheck);
  Object.assign(scenarios.at(-1),{width,height});
}
add('analyze-coverage', `switchModule('analyze');STATE.analyzeVolume={totalGb:512,usedGb:384,freeGb:128};renderModule();qaAssert(document.querySelector('.facts-bar').textContent.includes('范围外约 364.00 GB'),'unscanned volume space is disclosed as an estimate');qaAssert(document.getElementById('heroStatSub').textContent.includes('卷容量 512.0 GB'),'volume capacity remains separate from scan scope');`);
for(const [width,height] of [[1380,860],[1060,760],[880,620]]){
  add('analyze-fits-viewport-'+width,`
    switchModule('analyze');
    const body=document.querySelector('.workspace-body'),stage=document.querySelector('.treemap-stage'),panel=document.querySelector('.analysis-inspector');
    const stageBox=stage.getBoundingClientRect(),panelBox=panel.getBoundingClientRect();
    __qa.motionEvidence={map:Math.round(stageBox.width)+'x'+Math.round(stageBox.height),inspector:Math.round(panelBox.width)+'x'+Math.round(panelBox.height)};
    if(innerWidth>960){
      qaAssert(body.scrollHeight<=body.clientHeight+1,'map plus inspector fit the window without page scroll; '+body.scrollHeight+'/'+body.clientHeight);
      const gridWidth=document.querySelector('.treemap-split').getBoundingClientRect().width,expected=innerWidth<=1100?300:Math.min(500,Math.max(340,gridWidth*0.3));
      qaAssert(Math.abs(panelBox.width-expected)<2&&stageBox.height>=360,'map takes the remaining space beside an inspector that scales with the window; '+__qa.motionEvidence.map+' '+__qa.motionEvidence.inspector);
    }else qaAssert(stageBox.height>=360&&stageBox.bottom<=panelBox.top,'narrow windows keep a useful map above the inspector');
    qaAssert(document.querySelectorAll('.analysis-inspector [data-tab]').length===3&&document.querySelectorAll('[onclick*="toggleAnalyzeOtherItems"]').length<=1,'tabs exist and the folded-items intent is not duplicated');
  `);
  Object.assign(scenarios.at(-1),{width,height});
}
add('analyze-narrow-priority', `switchModule('analyze');const map=document.querySelector('.treemap-stage').getBoundingClientRect();const list=document.querySelector('.analysis-inspector').getBoundingClientRect();qaAssert(map.left<list.left||map.top<list.top,'the map comes before the inspector');qaAssert(document.getElementById('searchInput').disabled===false,'space analysis supports current-layer search');qaAssert(map.top<innerHeight,'map starts within the first viewport');qaAssert(map.height>=260,'minimum window keeps a useful map height');`);
scenarios[scenarios.length-1].width=880;scenarios[scenarios.length-1].height=620;
add('analyze-protected-large-file', `switchModule('analyze');STATE.analyzeLargeFiles=[{name:'Active model',path:'~/.cache/huggingface/hub/model.bin',sizeGb:2,protectionReason:'共享模型保持原状'}];renderModule();const button=document.querySelector('#moduleStage button[onclick="removeLargeFile(0)"]');qaAssert(button.disabled&&button.textContent==='保留','protected large file cannot bypass the safety path');removeLargeFile(0);qaAssert(!__qa.actions.some(a=>a.action==='trashRealPaths'),'direct large-file action also respects protection');`);
add('permission-toast-path-actions', `switchModule('clean');const requestId='qa-permission-toast';const deniedPath=qaFixture.homePath+'/Documents/protected';pendingTrashRequests.set(requestId,{entries:[{label:'protected',sizeGb:1,paths:[deniedPath],basketOnFail:false}],options:{title:'隔离权限回执'},requested:1});onNativeTrashResult({requestId,moved:[],movedCount:0,failed:[{path:deniedPath,error:'权限不足',pane:'filesAndFolders'}]});qaAssert(document.querySelector('.permission-toast'),'permission failure exposes a recovery surface');qaAssert(document.querySelector('.permission-toast-path').textContent.includes('Documents/protected'),'the failed path stays visible');document.querySelector('[data-perm-reveal]').click();qaAssert(__qa.actions.some(a=>a.action==='revealAppBundle'),'permission toast can reveal the exact running app');`);
add('uninstall-app-management-refusal', `switchModule('software');const requestId='qa-am-refusal';const appPath='/Applications/Canvas Pro.app';pendingTrashRequests.set(requestId,{entries:[{label:'Canvas Pro',sizeGb:1,paths:[appPath],basketOnFail:false}],options:{title:'隔离卸载回执'},requested:1});onNativeTrashResult({requestId,moved:[],movedCount:0,failed:[{path:appPath,error:'macOS 拒绝移动应用',pane:'appManagement'}]});const hint=document.getElementById('permHint');qaAssert(hint&&hint.textContent.includes('需要先开启「应用管理」'),'a refused uninstall names the one switch it needs');const open=hint.querySelector('[data-perm-open]');qaAssert(open.textContent==='去开启','the receipt offers 去开启');__qa.actions=[];open.click();qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='openPrivacySettings'&&__qa.actions[0].pane==='appManagement','去开启 opens the App Management pane');qaAssert(!/TCC|probe|ad-hoc|本地签名/i.test(hint.textContent||'')&&!document.getElementById('permHint'),'plain copy, and the hint closes after the action');`);
add('scan-warning-paths-markup-safe', `
  const unusualRoot="/Volumes/Owner's <Disk>&quot;/Folder", unusualPath=unusualRoot+'/item';
  onNativeRealScanComplete({...structuredClone(qaFixture),purgeRoots:{paths:[unusualRoot],custom:true,roots:[],warnings:[]},readWarnings:[null,{},'invalid',{path:12},{path:'  '},{path:unusualPath,reason:'读取失败 <details> &quot;'}]});
  switchModule('purge');await qaSettle();
  const hint=[...document.querySelectorAll('#moduleStage details.panel-card')].find(d=>d.querySelector('summary'));
  qaAssert(STATE.scanReadWarnings.length===1&&hint,'only well-formed native warning paths reach the module footer');
  hint.open=true;
  qaAssert(!hint.querySelector('disk')&&hint.querySelectorAll('details').length===0,'unread paths and reasons cannot create markup');
  __qa.actions=[];hint.querySelector('.permission-group-path').click();
  qaAssert(__qa.actions[0].action==='revealInFinder'&&__qa.actions[0].path===unusualPath,'a single warning keeps its exact path, quotes and entities across the HTML and native message boundary');
`);
add('apps-cache-not-found', `
  const app=structuredClone(qaFixture.appsList[0]);app.cacheSizeGb=0;app.subpaths=app.subpaths.filter(sp=>sp.kind!=='cache');
  onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[app],readWarnings:[{path:qaFixture.homePath+'/Projects/Canvas/target',reason:'达到文件测量上限；只计入已读取部分'}]});
  switchModule('software');setUninstallMode('cache_only');
  qaAssert(document.querySelector('.app-cache-note').textContent.includes('不代表应用没有私有缓存'),'unrecognized private cache is not presented as zero');
  qaAssert(!document.querySelector('#moduleStage .permission-group-row'),'an unrelated project limit does not appear as an application read warning');
  qaAssert(document.getElementById('scanSourceBadge').textContent==='本机扫描已返回','unrelated read limits do not mark this application scan as incomplete');
  qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'no recognized cache cannot authorize a removal');
`);
add('apps-cache-discovery-denied', `
  await qaEn('apps-cache-discovery-denied',()=>{
  const app=structuredClone(qaFixture.appsList[0]);app.cachePartial=true;app.cacheSizeGb=0;app.subpaths=app.subpaths.filter(sp=>sp.kind!=='cache');
  const deniedPath=qaFixture.homePath+'/Library/Application Support/Canvas 0';
  onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[app],readWarnings:[{path:deniedPath,kind:'permission',reason:'目录读取被拒绝，未计入本次扫描；请检查完全磁盘访问权限和该目录的访问权限后重新扫描',modules:['software']}]});
  switchModule('software');setUninstallMode('cache_only');
  qaAssert(document.querySelector('.bento-4').textContent.includes(t('未读取')),'failed discovery cannot claim an empty cache');
  qaAssert(document.querySelector('.app-cache-note').textContent.includes(t('缓存路径未能全部读取，显示值只是已测量下限；请查看本模块的读取告警并重新扫描。')),'cache discovery uncertainty directs the user to the module warning');
  const warning=document.querySelector('.permission-group-path');
  qaAssert(warning.textContent.includes('~/Library/Application Support/Canvas 0'),'one warning displays the exact denied path');
  warning.closest('details').querySelector('summary').click();warning.scrollIntoView({block:'nearest'});
  qaAssert(warning.getBoundingClientRect().height>0,'the exact denied path is visible in the expanded warning');
  __qa.actions=[];warning.click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='revealInFinder'&&__qa.actions[0].path===deniedPath,'Finder receives the exact denied path');
  qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'no cache paths cannot authorize a removal');
  });
`);
add('apps-cache-protected', `
  const app=structuredClone(qaFixture.appsList[0]);const cache=app.subpaths.find(sp=>sp.kind==='cache');
  Object.assign(cache,{checked:false,tier:'protected',reason:'应用正在运行，暂缓清理'});
  onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[app]});switchModule('software');setUninstallMode('cache_only');
  qaAssert(document.querySelector('.app-cache-note').textContent.includes('正在运行'),'protected cache explains why its measured bytes are retained');
  qaAssert(document.querySelector('.bento-4').textContent.includes('300.0 MB'),'protected cache measurement remains visible');
  const idx=app.subpaths.findIndex(sp=>sp.kind==='cache');toggleAppSubpathCheck(0,idx);
  qaAssert(!STATE.appsList[0].subpaths[idx].checked,'direct toggles cannot authorize protected cache');
  qaAssert(document.querySelectorAll('.app-path-entry input:not(:disabled)').length===0,'cache-only keeps protected cache, application and config unselectable');
  qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'protected cache is not removable');
`);
add('apps-cache-unread', `
  const app=structuredClone(qaFixture.appsList[0]);app.cacheSizeGb=0;
  Object.assign(app.subpaths.find(sp=>sp.kind==='cache'),{sizeGb:null,size:'未读取',partial:true,tier:'protected',checked:false,reason:'目录读取权限不足'});
  onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[app]});switchModule('software');setUninstallMode('cache_only');
  qaAssert(document.querySelector('.bento-4').textContent.includes('未读取'),'unread cache is unknown rather than zero');
  qaAssert(document.querySelector('.app-cache-note').textContent.includes('未读取不等于没有缓存'),'partial measurement explains its lower bound');
  qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'incomplete cache cannot be removed');
`);
const slimDirectoryScript=`
  switchModule('analyze');
  const children=[{name:'pkg',path:'~/go/pkg',diskGb:2.154,sizeGb:2.154,pct:94.9,isDir:true,childrenLoaded:true,files:96690,preview:[{name:'mod',path:'~/go/pkg/mod',diskGb:2.154,isDir:true}]},{name:'bin',path:'~/go/bin',diskGb:0.1163,sizeGb:0.1163,pct:5.1,isDir:true,childrenLoaded:true,children:[],files:12}];
  STATE.treemap2D=[{name:'go',path:'~/go',diskGb:2.2703,sizeGb:2.2703,isDir:true,childrenLoaded:true,children,aggregated:{count:0,sizeGb:0,items:[]}}];
  STATE.analyzeAllocGb=2.2703;STATE.analyzeLargeFiles=[];drillTile(0);
  const tiles=[...document.querySelectorAll('.treemap-tile')];const bin=tiles.find(t=>t.getAttribute('aria-label').startsWith('bin '));
  qaAssert(tiles.length===2&&bin,'few slim directories preserve their actual identity');
  qaAssert(!document.querySelector('.tt-others'),'empty backend aggregation does not create a false Others tile');
  setAnalyzeTab('children');
  const detail=document.querySelector('.analysis-children .list-row[data-path="~/go/bin"]');
  qaAssert(detail&&detail.querySelector('.row-name').textContent.trim()==='bin'&&detail.textContent.includes('116.3 MB'),'small directory has a visible full-size name and measured size beside the map');
  qaAssert(detail.getBoundingClientRect().height>=28,'small directory has a usable target regardless of its area');
  qaAssert(document.querySelector('.insp-tab[data-tab="folded"]').getAttribute('aria-disabled')==='true','nothing folded: the folded tab is disabled instead of listing real tiles');
  const sizes=tiles.map(t=>{const r=t.getBoundingClientRect();return r.width*r.height});
  qaAssert(Math.abs(sizes[1]/(sizes[0]+sizes[1])-0.1163/2.2703)<0.001,'tile proportions match allocated bytes');
  qaAssert(detail.querySelector('.row-name').scrollWidth<=detail.querySelector('.row-name').clientWidth+1,'bin label remains readable in its side detail');
  {const m=document.querySelector('.analysis-map').getBoundingClientRect(),i=document.querySelector('.analysis-inspector').getBoundingClientRect();qaAssert(innerWidth>960?m.right<=i.left+1&&Math.abs(m.top-i.top)<2:m.bottom<=i.top+1,'inspector sits beside the map above 960px and below it on narrow windows');}
  qaAssert([...document.querySelectorAll('.breadcrumb-bar .btn')].every(b=>b.getBoundingClientRect().height===28),'navigation and inspection actions share one height');
  bin.click();qaAssert(document.querySelector('.crumb-sel').textContent.includes('bin')&&document.querySelector('.crumb-sel').textContent.includes('116.3 MB'),'slim directory has complete inspectable details');
  qaAssert(detail.classList.contains('selected'),'map selection highlights the matching small-item detail');
  detail.click();
  qaAssert(detail.isConnected,'small-item selection preserves its double-click target');
`;
for(const width of [880,1060,1380])for(const theme of ['light','dark'])scenarios.push({name:width+'-'+theme+'-analyze-slim',width,height:width===880?620:860,script:'qaReset();document.documentElement.dataset.theme="'+theme+'";'+slimDirectoryScript});
add('analyze-long-breadcrumb', `
  switchModule('analyze');STATE.drillStack=[{name:'很长的工作目录名称-Archive',path:'~/Archive'},{name:'嵌套工程目录名称-Projects',path:'~/Archive/Projects'},{name:'当前子目录-Current',path:'~/Archive/Projects/Current',diskGb:20,children:structuredClone(qaTiles),childrenLoaded:true}];renderModule();
  const location=document.querySelector('.crumb-location').getBoundingClientRect();const current=document.querySelector('.crumb-item.active').getBoundingClientRect();
  qaAssert(current.left>=location.left-1&&current.right<=location.right+1,'deep navigation keeps the current directory visible');
  document.querySelector('.crumb-left [onclick="drillUp()"]').click();qaAssert(STATE.drillStack.length===2,'icon-only up action still returns one level');
`);
const statusTrendScript=`
  switchModule('status');
  for(const cpu of [12,38,27,54,18,32]){const sample=structuredClone(qaTelemetry);sample.cpu=cpu;sample.memUsedGb=14+cpu/10;sample.gpuPct=cpu/2;sample.cpuTempC=50+cpu/5;sample.net.rxBytesPerSec=1048576+cpu*32768;sample.net.txBytesPerSec=cpu*8192;sample.diskIo.readBytesPerSec=2097152+cpu*65536;sample.diskIo.writeBytesPerSec=cpu*16384;onNativeRealTelemetry(sample);}
  for(const id of ['statusCardCpu','statusCardMem','statusCardGpu'])qaAssert(document.querySelector('#'+id+' .status-trend-scale').textContent.includes('100%'),'utilization charts share a 0-100% scale');
  qaAssert(document.querySelectorAll('#statusCardNet .status-trend-lines svg').length===2,'network plots real download and upload histories');
  qaAssert(document.querySelectorAll('#statusCardDiskIo .status-trend-lines svg').length===2,'disk I/O plots real read and write histories');
  qaAssert(document.querySelector('#statusCardThermal .status-trend-scale').textContent.includes('°C')&&!document.querySelector('#statusCardThermal .status-trend-scale').textContent.includes('%'),'temperature is not represented as utilization');
  qaAssert(document.querySelector('.status-capacity-track i').style.width==='75%','disk bar matches measured free and total capacity');
  qaAssert([...document.querySelectorAll('.status-trend')].every(el=>el.getAttribute('aria-label').includes('趋势')),'graphs keep accessible trend descriptions');
`;
for(const width of [880,1060,1380])for(const theme of ['light','dark'])scenarios.push({name:width+'-'+theme+'-status-trends',width,height:width===880?620:860,script:'qaReset();document.documentElement.dataset.theme="'+theme+'";'+statusTrendScript});
add('status-live-graphs-and-controls', statusTrendScript+`
  const button=document.querySelector('#statusCardPower button');button.focus();const panel=document.querySelector('.top-procs');const row=document.querySelector('#topProcList .tp-row');
  const sample=structuredClone(qaTelemetry);sample.power.battery.percent=61;onNativeRealTelemetry(sample);
  qaAssert(document.activeElement===button&&button.isConnected,'telemetry leaves the focused power action intact');
  qaAssert(document.querySelector('#statusCardBattery .tc-big').textContent==='61%','battery reading updates with the same live sample');
  qaAssert(document.querySelector('.top-procs')===panel&&document.querySelector('#topProcList .tp-row')===row,'new charts do not rebuild the process panel');
  delete sample.net;delete sample.diskIo;delete sample.gpuPct;delete sample.cpuTempC;onNativeRealTelemetry(sample);
  qaAssert(!document.querySelector('#statusCardNet .status-trend-lines svg')&&!document.querySelector('#statusCardThermal .status-trend-lines svg'),'missing sensors do not keep stale histories');
  qaAssert(STATE.hw.netRxSeries.length===0&&STATE.hw.tempSeries.length===0,'sensor absence resets the corresponding chart history');
`);
// 状态监控：进程按可用高度展示，保底 5 项；完整表格在右侧抽屉里。
const statusProcsSetup = `
    const data=structuredClone(qaTelemetry);
    data.processes=Array.from({length:30},(_,i)=>({pid:9000+i,name:'Worker '+i,cpu:40-i,memory_mb:i===7?4096:900-i*20,path:'/Applications/Worker '+i+'.app',power:null}));
    const pushSamples=()=>{for(const cpu of [12,38,27,54,18,32]){const sample=structuredClone(data);sample.cpu=cpu;sample.gpuPct=cpu/2;sample.cpuTempC=50+cpu/5;sample.net.rxBytesPerSec=1048576+cpu*32768;sample.diskIo.readBytesPerSec=2097152+cpu*65536;onNativeRealTelemetry(sample);}};
    const wait=ms=>new Promise(r=>setTimeout(r,ms));
    const topRows=()=>[...document.querySelectorAll('#topProcList .tp-row')];`;
for (const [width, height] of [[1440, 870], [1280, 720], [1060, 800], [880, 720]]) for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en']) {
  scenarios.push({ name: `status-top-procs-${width}x${height}-${theme}-${lang}`, width, height, script: `qaReset();window.isNativeMacApp=false;document.documentElement.dataset.theme='${theme}';
    switchModule('status');${statusProcsSetup}
    pushSamples();
    ${lang === 'en' ? `await qaEn('top processes');` : 'await qaSettle();'}
    const body=document.querySelector('.workspace-body');
    qaAssert(topRows().length>=5&&topRows().length===topProcLimit(),'the compact list follows available height with at least five rows, got '+topRows().length);
    qaAssert(document.querySelectorAll('.telemetry-card').length===9&&document.querySelectorAll('.telemetry-grid > .telemetry-card').length===9,'every metric card stays');
    ${width > 1160 ? `qaAssert(getComputedStyle(document.querySelector('.telemetry-grid')).gridTemplateColumns.split(' ').length===3,'wide windows keep three card columns');` : ''}
    qaAssert(!document.querySelector('.proc-table')||!document.querySelector('.proc-table').offsetParent,'the full table is not on the page');
    qaAssert(topRows().every(r=>r.getBoundingClientRect().height>=31&&r.getBoundingClientRect().height<=36&&r.scrollWidth<=r.clientWidth+1),'rows stay about 32px tall and do not overflow');
    qaAssert(topRows()[0].dataset.pid==='9000'&&topRows()[0].querySelector('.tp-bar > i').style.width==='40%','CPU bar is the share of 100%');
    qaAssert(STATE.procSortKey==='cpu'&&!document.querySelector('.top-procs .seg-tab')&&topRows()[0].querySelector('.tp-cpu').textContent==='40.0%'&&topRows()[0].querySelector('.tp-mem').textContent.includes('MiB'),'CPU sorts by default and each row shows CPU and memory');
    const kill=topRows()[1].querySelector('.btn-kill');
    qaAssert(getComputedStyle(kill).opacity==='0','terminate stays quiet until hover or focus');
    kill.focus();qaAssert(document.activeElement===kill,'terminate is keyboard focusable');kill.blur();
    sortProcessesBy('memory_mb');await qaSettle();
    qaAssert(STATE.procSortKey==='memory_mb'&&topRows()[0].dataset.pid==='9007'&&topRows()[0].querySelector('.tp-mem').textContent.includes('GiB')&&topRows()[0].querySelector('.tp-bar > i').style.width==='100%','memory sort reorders and scales the bar by memory');
    topRows()[2].querySelector('.proc-pin').click();await qaSettle();
    qaAssert(topRows()[0].querySelector('.proc-pin').classList.contains('on')&&getComputedStyle(topRows()[0].querySelector('.proc-pin')).opacity==='1','a pinned process moves to the top with its star visible');
    topRows()[0].querySelector('.proc-pin').click();
    sortProcessesBy('cpu');await qaSettle();
    qaAssert(STATE.procSortKey==='cpu'&&topRows()[0].dataset.pid==='9000','switching back to CPU restores the order');
    body.scrollTop=body.scrollHeight;await qaSettle();
    qaAssert(topRows()[4].getBoundingClientRect().bottom<=body.getBoundingClientRect().bottom+1&&topRows()[4].getBoundingClientRect().height>=31,'all five rows are reachable by scrolling, not squeezed');
    body.scrollTop=0;
  ` });
}
for (const theme of ['dark', 'light']) {
  scenarios.push({ name: `status-top-procs-tall-1440x1100-${theme}`, width: 1440, height: 1100, script: `qaReset();window.isNativeMacApp=false;document.documentElement.dataset.theme='${theme}';${statusProcsSetup}
    onNativeRealTelemetry(data);switchModule('status');
    qaAssert(topRows().length>5,'the first render already uses the tall viewport');
    await qaSettle();
    const body=document.querySelector('.workspace-body'),panel=document.querySelector('.top-procs');
    const bottomGap=()=>body.getBoundingClientRect().bottom-parseFloat(getComputedStyle(body).paddingBottom)-panel.getBoundingClientRect().bottom;
    qaAssert(Math.abs(bottomGap())<=2,'the process panel fills the bottom padding, gap '+bottomGap());
    qaAssert(topRows().length===topProcLimit()&&topRows().length<=20,'the tall list uses a bounded measured capacity');
    qaAssert(topRows().every(r=>r.getBoundingClientRect().height>=31&&r.getBoundingClientRect().height<=36&&r.scrollWidth<=r.clientWidth+1),'tall rows keep their compact height without horizontal overflow');
    qaAssert(topRows().at(-1).getBoundingClientRect().bottom<=panel.getBoundingClientRect().bottom,'all tall rows stay inside the panel');
    sortProcessesBy('memory_mb');qaAssert(topRows().length===topProcLimit()&&topRows()[0].dataset.pid==='9007','sorting preserves the dynamic row capacity');
    sortProcessesBy('cpu');
    const first=topRows()[0],sample=structuredClone(data);sample.processes[0].cpu=41;onNativeRealTelemetry(sample);
    qaAssert(document.querySelector('.top-procs')===panel&&topRows()[0]===first&&first.querySelector('.tp-cpu').textContent==='41.0%','live telemetry patches tall rows without rebuilding them');
    const power=document.querySelector('#statusCardPower button'),card=document.getElementById('statusCardCpu');power.focus();
    window.webkit.messageHandlers.moleNative.postMessage({action:'qaSetViewport',width:880,height:720});await wait(300);
    qaAssert(innerWidth===880&&innerHeight===720,'the isolated WebKit window really shrinks');
    qaAssert(topRows().length===5,'shrinking removes excess rows, got '+topRows().length);
    qaAssert(document.querySelector('.top-procs')===panel&&document.getElementById('statusCardCpu')===card&&document.activeElement===power,'resizing preserves the panel, telemetry card and focused action');
    body.scrollTop=body.scrollHeight;await qaSettle();
    const fifth=topRows()[4].getBoundingClientRect(),viewport=body.getBoundingClientRect();
    qaAssert(fifth.top>=viewport.top&&fifth.bottom<=viewport.bottom+1&&fifth.height>=31&&fifth.height<=36,'scrolling fully reveals the fifth compact row');
    const limit=topProcLimit();body.scrollTop=0;qaAssert(topProcLimit()===limit,'scrolling never expands the short list');
    window.webkit.messageHandlers.moleNative.postMessage({action:'qaSetViewport',width:1440,height:1100});await wait(300);body.scrollTop=0;await qaSettle();
    qaAssert(innerWidth===1440&&innerHeight===1100&&topRows().length>5,'growing restores the additional rows');
    qaAssert(document.querySelector('.top-procs')===panel&&document.getElementById('statusCardCpu')===card&&document.activeElement===power,'growing also preserves cards and focus');
    qaAssert(Math.abs(bottomGap())<=2,'the restored tall panel still fills the viewport');
  ` });
}
for (const [width, height] of [[1440, 870], [880, 720]]) for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en']) {
  scenarios.push({ name: `status-drawer-${width}x${height}-${theme}-${lang}`, width, height, script: `qaReset();window.isNativeMacApp=false;document.documentElement.dataset.theme='${theme}';
    switchModule('status');${statusProcsSetup}
    pushSamples();
    ${lang === 'en' ? `await qaEn('process drawer',async()=>{openProcDrawer();});` : 'openProcDrawer();await qaSettle();'}
    await wait(80);
    const modal=document.getElementById('procModal'),sheet=modal.querySelector('.proc-drawer'),scroller=document.getElementById('procScroll');
    qaAssert(modal.classList.contains('open')&&document.activeElement===document.getElementById('procSearch'),'the drawer opens with focus in its search field');
    const box=sheet.getBoundingClientRect();qaAssert(box.right<=innerWidth+1&&box.left>=0&&box.height>=innerHeight-2,'the drawer is a full height right side sheet');
    qaAssert(document.querySelectorAll('#procTbody tr').length===30,'the drawer lists every process');
    qaAssert(scroller.scrollHeight>scroller.clientHeight+20,'the table scrolls inside the drawer');
    scroller.scrollTop=200;await qaSettle();
    const th=document.querySelector('#procHead th');qaAssert(Math.abs(th.getBoundingClientRect().top-scroller.getBoundingClientRect().top)<=1,'the header stays pinned while rows scroll');
    scroller.scrollTop=0;
  ` });
}
add('status-drawer-behavior', `switchModule('status');${statusProcsSetup}
  pushSamples();await qaSettle();
  const opener=document.getElementById('procOpenBtn');opener.focus();opener.click();await wait(80);
  const modal=document.getElementById('procModal'),scroller=document.getElementById('procScroll'),search=document.getElementById('procSearch');
  const tr=()=>[...document.querySelectorAll('#procTbody tr')];
  const type=v=>{search.value=v;search.dispatchEvent(new Event('input',{bubbles:true}));};
  qaAssert(modal.classList.contains('open')&&document.activeElement===search&&document.querySelector('.app-shell').inert,'the drawer opens modally with focus in search');
  qaAssert(tr().length===30,'all processes are listed');
  type('worker 1');qaAssert(tr().length===11&&document.getElementById('searchInput').value==='worker 1'&&topRows().length===5,'search filters by name and mirrors the toolbar');
  type('9003');qaAssert(tr().length===1&&tr()[0].dataset.pid==='9003'&&topRows().length===1,'search filters by PID');
  type('');qaAssert(tr().length===30,'clearing the search restores every row');
  document.querySelector('#procHead th[data-pk="th:mem"]').focus();document.querySelector('#procHead th[data-pk="th:mem"]').click();await qaSettle();
  qaAssert(STATE.procSortKey==='memory_mb'&&tr()[0].dataset.pid==='9007'&&document.activeElement.dataset.pk==='th:mem','sortable headers work and keep focus');
  document.querySelector('#procHead th[data-pk="th:cpu"]').click();await qaSettle();
  tr()[5].querySelector('.proc-pin').click();await qaSettle();
  qaAssert(tr()[0].dataset.pid==='9005'&&tr()[0].querySelector('.proc-pin').classList.contains('on'),'pinning works in the drawer');
  tr()[0].querySelector('.proc-pin').click();await qaSettle();
  scroller.scrollTop=150;await qaSettle();const before=scroller.scrollTop;qaAssert(before>100,'drawer scrolled');
  const kill=document.querySelector('#procTbody tr[data-pid="9012"] .btn-kill');kill.focus();kill.click();await qaSettle();
  qaAssert(STATE.killArmed===9012&&document.activeElement.dataset.pk==='9012:kill'&&document.activeElement.textContent.includes('确认终止'),'terminate asks for a second confirmation and keeps keyboard focus');
  qaAssert(Math.abs(scroller.scrollTop-before)<=1,'arming terminate does not move the scroll position');
  const refreshed=structuredClone(data);refreshed.processes.reverse().forEach((p,i)=>{p.cpu=5+i;});onNativeRealTelemetry(refreshed);await qaSettle();
  qaAssert(STATE.killArmed===9012&&document.activeElement.dataset.pk==='9012:kill'&&Math.abs(scroller.scrollTop-before)<=1&&tr()[0].dataset.pid!=='9029','live refresh keeps the confirmation, focus, scroll and row order');
  qaAssert(document.getElementById('processLiveNote').textContent.includes('保持行序'),'the drawer says rows are held during an action');
  STATE.killArmed=null;onNativeRealTelemetry(structuredClone(data));
  search.focus();type('Worker 2');onNativeRealTelemetry(structuredClone(data));await qaSettle();
  qaAssert(search.value==='Worker 2'&&document.activeElement===search&&tr().length===11,'live refresh keeps the search text and focus');
  type('');
  document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}));await wait(200);
  qaAssert(!modal.classList.contains('open')&&document.activeElement.id==='procOpenBtn','Escape closes the drawer and returns focus to its button');
  document.getElementById('procOpenBtn').click();await wait(80);qaAssert(modal.classList.contains('open'),'the drawer reopens');
  modal.querySelector('.panel-header .btn').click();await wait(200);qaAssert(!modal.classList.contains('open')&&document.activeElement.id==='procOpenBtn','the close button closes the drawer');
`);
const processOwnersSetup = `
  const owners=structuredClone(qaTelemetry);
  owners.processes=[
    {pid:9123,name:'Electron',path:'/Applications/Renamed Bundle.app/Contents/MacOS/Electron',app_name:'Renamed Bundle',app_path:'/Applications/Renamed Bundle.app',cpu:12,memory_mb:384},
    {pid:9124,name:'node',path:'/usr/local/bin/node',app_name:'Renamed Bundle',app_path:'/Applications/Renamed Bundle.app',cpu:4,memory_mb:128},
    {pid:9125,name:'Chrome Helper (Renderer)',path:'/Applications/Google Chrome.app/Contents/Frameworks/Chrome Helper.app/Contents/MacOS/Chrome Helper (Renderer)',app_name:'Google Chrome',app_path:'/Applications/Google Chrome.app',cpu:3,memory_mb:96},
    {pid:9126,name:'com.apple.WebKit.WebContent',path:'/System/Library/Frameworks/WebKit.framework/XPCServices/com.apple.WebKit.WebContent.xpc/Contents/MacOS/com.apple.WebKit.WebContent',cpu:1,memory_mb:64}
  ];
  STATE.appsList=[];
  onNativeRealTelemetry(owners);
`;
for (const [width, height] of [[1380, 860], [880, 720]]) for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en']) {
  scenarios.push({name:`status-process-owners-${width}-${theme}-${lang}`,width,height,script:`qaReset();window.isNativeMacApp=false;document.documentElement.dataset.theme='${theme}';switchModule('status');${processOwnersSetup}
    ${lang === 'en' ? `await qaEn('process owners');` : 'await qaSettle();'}
    const row=()=>document.querySelector('#topProcList [data-pid="9123"]');
    qaAssert(row().querySelector('.proc-name').textContent==='Electron'&&row().querySelector('.proc-owner').textContent==='Renamed Bundle','an executable keeps its name and shows its owner before a disk scan');
    qaAssert([...document.querySelectorAll('#topProcList .tp-row')].every(el=>el.getBoundingClientRect().height<=36&&el.scrollWidth<=el.clientWidth+1),'owner labels keep compact rows within the window');
    qaAssert(!document.querySelector('#topProcList [data-pid="9126"] .proc-owner').textContent,'a shared service is not assigned an invented app');
    const nameButton=row().querySelector('.proc-name');nameButton.focus();
    STATE.appsList=[{name:'Canvas Workbench',appPath:'/Applications/Renamed Bundle.app'}];onNativeRealTelemetry(owners);
    qaAssert(row().querySelector('.proc-name')===nameButton&&document.activeElement===nameButton&&row().querySelector('.proc-owner').textContent==='Canvas Workbench','a display-name update preserves process focus and refreshes the owner');
    qaAssert(nameButton.title.includes('Canvas Workbench')&&nameButton.title.includes('/Contents/MacOS/Electron'),'the tooltip includes the owner and original executable');
    openProcDrawer();await new Promise(resolve=>setTimeout(resolve,80));
    const search=document.getElementById('procSearch');search.value='canvas workbench';search.dispatchEvent(new Event('input',{bubbles:true}));
    qaAssert([...document.querySelectorAll('#procTbody tr')].map(el=>el.dataset.pid).join(',')==='9123,9124','app-name search finds both the executable and its external child');
    qaAssert([...document.querySelectorAll('#procTbody .proc-owner')].every(el=>el.textContent.includes('Canvas Workbench')),'the drawer shows the same ownership as the compact list');
    search.value='';search.dispatchEvent(new Event('input',{bubbles:true}));
    ${lang === 'en' ? `await qaEn('owner drawer');` : 'await qaSettle();'}
  `});
}
// 记忆卡「查看内存进程」直接切到内存排序。
add('status-memory-button-sorts', `switchModule('status');openMemoryMaintenance();await qaSettle();document.querySelector('#memoryModal .memory-panel-footer .btn').click();await qaSettle();qaAssert(STATE.module==='status'&&STATE.procSortKey==='memory_mb'&&STATE.procSortKey==='memory_mb','the memory process button switches the compact list to memory');`);
add('restore-occupied-target', `
  switchModule('history');
  const snapshot=STATE.historyLogs[0];
  restoreHistorySnapshot(0);
  const request=__qa.actions.find(action=>action.action==='restoreTrashSnapshot');
  qaAssert(request&&request.trashedPaths[request.paths[0]],'restore sends the exact saved receipt');
  onNativeRestoreResult({requestId:request.requestId,restored:[],failed:[{path:request.paths[0],error:'还原目标已存在，原文件与废纸篓条目均保留'}]});
  qaAssert(STATE.historyLogs.includes(snapshot),'an occupied target keeps the retry record');
  qaAssert(document.getElementById('toastBanner').textContent.includes('还原目标已存在'),'restore failure explains the occupied destination');
  qaAssert(document.querySelector('#moduleStage button[onclick="restoreHistorySnapshot(0)"]').disabled===false,'the saved receipt remains available for retry');
`);
add('status-memory-pressure-reference', `
  switchModule('status');
  const sample=structuredClone(qaTelemetry);sample.memUsedGb=31;
  onNativeRealTelemetry(sample);
  qaAssert(STATE.healthScore===100,'high memory occupancy with normal native pressure does not reduce the reference score');
  qaAssert(document.getElementById('statusCardMem').textContent.includes('内存压力正常'),'memory occupancy and native pressure remain distinct');
  sample.power.memPressure='warn';onNativeRealTelemetry(sample);
  qaAssert(STATE.healthScore===94&&document.getElementById('statusCardMem').textContent.includes('内存压力偏高'),'the real pressure state still changes the reference');
`);
const leftoverIconsScript=`
  const names=['Docker','Android Studio','com.example.long-name.helper'];
  const orphans=names.map((name,index)=>({...structuredClone(qaFixture.orphanLeftoversList[0]),id:'icon-fixture-'+index,name,bundleId:index===0?'com.docker.docker':'com.example.'+index}));
  onNativeRealScanComplete({...structuredClone(qaFixture),orphanLeftoversList:orphans});
  switchModule('software');setSoftwarePanelMode('leftovers');
  for(const icon of document.querySelectorAll('.list-row .app-squircle-icon')){
    const bounds=icon.getBoundingClientRect();
    qaAssert(Math.abs(bounds.width-38)<1&&Math.abs(bounds.height-38)<1,'leftover icon stays 38px square and cannot grow with row text');
    qaAssert(getComputedStyle(icon).boxShadow==='none','residual icon uses the same quiet surface treatment');
  }
  const inspectorIcon=document.querySelector('.inspector-content .app-squircle-icon').getBoundingClientRect();
  qaAssert(inspectorIcon.width===46&&inspectorIcon.height===46,'inspector icon keeps its existing 46px size');
  handleSearch('com.example.long-name');
  qaAssert(document.querySelectorAll('#moduleStage .list-row').length===1,'icon correction preserves residual filtering');
  handleSearch('');
`;
for(const width of [880,1060,1380])for(const theme of ['light','dark'])scenarios.push({name:width+'-'+theme+'-leftover-icons',width,height:width===880?620:860,script:'qaReset();document.documentElement.dataset.theme="'+theme+'";'+leftoverIconsScript});
const tinyDirectoryScript=`
  switchModule('analyze');
  STATE.treemap2D=[{name:'主目录',path:'~/main',diskGb:10,isDir:true,childrenLoaded:true,children:[]},{name:'很小的缓存目录',path:'~/tiny',diskGb:0.000002048,pct:0,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeAllocGb=10.000002048;STATE.totalAnalyzedGb=10.000002048;STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('children');
  const detail=document.querySelector('.analysis-children .list-row[data-path="~/tiny"]');
  qaAssert(detail&&detail.textContent.includes('很小的缓存目录')&&detail.textContent.includes('2.0 KB'),'tiny directories remain visible without a minimum-area lie');
  qaAssert(detail.getBoundingClientRect().height>=28,'tiny directory has a usable row target');
  detail.click();qaAssert(document.querySelector('.crumb-sel').textContent.includes('很小的缓存目录'),'tiny item selects the actual directory');
  detail.dispatchEvent(new MouseEvent('dblclick',{bubbles:true}));qaAssert(STATE.drillStack.at(-1).path==='~/tiny'&&!STATE.analyzeLoading,'tiny directory enters with the existing scan tree');
  drillUp();
`;
for(const width of [880,1060,1380])for(const theme of ['light','dark'])scenarios.push({name:width+'-'+theme+'-analyze-tiny',width,height:width===880?620:860,script:'qaReset();document.documentElement.dataset.theme="'+theme+'";'+tinyDirectoryScript});
add('analyze-navigation-motion', `
  Object.defineProperty(document,'visibilityState',{value:'visible',configurable:true});
  document.body.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true}));
  switchModule('analyze');drillTile(0);
  const first=document.getAnimations().find(animation=>animation.id==='analysis-navigation');
  qaAssert(first&&first.effect.getTiming().duration===160,'directory navigation has one short native animation');
  first.pause();first.currentTime=80;
  const intermediate=getComputedStyle(document.querySelector('.analysis-map'));
  qaAssert(intermediate.transform!=='none'&&Number(intermediate.opacity)<1,'the rendered midpoint has real movement and opacity feedback');
  __qa.motionEvidence={duration:first.effect.getTiming().duration,midpointTransform:intermediate.transform,midpointOpacity:intermediate.opacity};
  const map=document.querySelector('.treemap-stage');const child=map.querySelector('.treemap-tile');
  child.click();qaAssert(child.isConnected&&map===document.querySelector('.treemap-stage'),'selection during motion preserves the native double-click target');
  drillUp();qaAssert(first.playState==='idle','rapid reverse cancels the old animation');
  qaAssert(document.getAnimations().filter(animation=>animation.id==='analysis-navigation').length===1,'rapid navigation cannot stack transitions');
  document.getAnimations().find(animation=>animation.id==='analysis-navigation').finish();
  qaAssert(!document.getAnimations().some(animation=>animation.id==='analysis-navigation'),'motion settles without persistent transforms');
  document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'Tab',bubbles:true}));drillTile(0);
  qaAssert(!document.getAnimations().some(animation=>animation.id==='analysis-navigation'),'keyboard navigation stays immediate');
  delete document.visibilityState;
`);
add('analyze-reduced-motion', `
  Object.defineProperty(document,'visibilityState',{value:'visible',configurable:true});
  for(const media of __qa.motionQueries)Object.defineProperty(media,'matches',{value:true,configurable:true});
  document.body.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true}));
  switchModule('analyze');drillTile(0);
  qaAssert(!document.getAnimations().some(animation=>animation.id==='analysis-navigation'),'reduced motion disables spatial directory movement');
  __qa.motionEvidence={reduced:true,navigationAnimations:0};
  for(const media of __qa.motionQueries)delete media.matches;
  delete document.visibilityState;
`);
for(const time of [0,80,160])add('analyze-motion-frame-'+time, `
  Object.defineProperty(document,'visibilityState',{value:'visible',configurable:true});
  document.body.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true}));switchModule('analyze');drillTile(0);
  const animation=document.getAnimations().find(item=>item.id==='analysis-navigation');
  qaAssert(animation,'directory transition is available for frame inspection');animation.pause();animation.currentTime=${time};
  __qa.motionEvidence={frameTime:${time},transform:getComputedStyle(document.querySelector('.analysis-map')).transform};
  delete document.visibilityState;
`);
add('analyze-hidden-window-motion', `
  Object.defineProperty(document,'visibilityState',{value:'hidden',configurable:true});
  document.body.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true}));switchModule('analyze');drillTile(0);
  qaAssert(!document.getAnimations().some(animation=>animation.id==='analysis-navigation'),'hidden windows show the final directory without a suspended animation');
  Object.defineProperty(document,'visibilityState',{value:'visible',configurable:true});drillUp();
  qaAssert(document.getAnimations().some(animation=>animation.id==='analysis-navigation'),'visible navigation can animate');
  Object.defineProperty(document,'visibilityState',{value:'hidden',configurable:true});document.dispatchEvent(new Event('visibilitychange'));
  qaAssert(!document.getAnimations().some(animation=>animation.id==='analysis-navigation'),'hiding the window cancels the in-flight spatial transition');
  __qa.motionEvidence={hidden:true,canceled:true};
  delete document.visibilityState;
`);
add('analyze-small-items-preserve-scroll', `
  switchModule('analyze');
  STATE.treemap2D=[{name:'Main',path:'~/Main',diskGb:90,isDir:true},...Array.from({length:30},(_,index)=>({name:'Small '+index,path:'~/small-'+index,diskGb:0.002,isDir:true,childrenLoaded:true,children:[]}))];
  STATE.analyzeAllocGb=90.06;STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('folded');
  const body=document.querySelector('.analysis-other-body');
  body.scrollTop=body.scrollHeight;
  const before=body.scrollTop;
  qaAssert(before>100,'dense small items have a real scroll position');
  const target=body.querySelectorAll('.analysis-other-row')[27];
  const path=target.dataset.path;
  target.querySelector('.analysis-other-actions .btn:last-child').focus({preventScroll:true});
  target.querySelector('.analysis-other-actions .btn:last-child').click();
  qaAssert(STATE.collected.some(item=>item.path===path),'scroll preservation keeps the actual selected path');
  qaAssert(Math.abs(document.querySelector('.analysis-other-body').scrollTop-before)<2,'adding a small item preserves its list scroll');
  window.dispatchEvent(new Event('resize'));await new Promise(resolve=>setTimeout(resolve,170));
  qaAssert(Math.abs(document.querySelector('.analysis-other-body').scrollTop-before)<2,'resize does not jump the small-item list to the top');
`);
add('analyze-small-directory-new-scan-root', `
  switchModule('analyze');
  const tiny={name:'Small Directory',path:'~/small-new-root',diskGb:0.000004096,isDir:true};
  STATE.analyzeAggregated={count:1,sizeGb:tiny.diskGb,items:[{...tiny,sizeGb:tiny.diskGb}]};renderModule();
  const row=document.querySelector('.analysis-other-row[data-path="~/small-new-root"]');
  row.querySelector('.analysis-other-actions .btn').click();
  const request=__qa.actions.filter(action=>action.action==='requestDiskAnalyze').at(-1);
  qaAssert(request?.path===tiny.path,'small directory requests its actual scan path');
  onNativeDiskAnalyze({requestId:request.requestId,root:tiny.path,scanStatus:'ok',totalSizeGb:tiny.diskGb,treemap2D:[{name:'tiny.txt',path:tiny.path+'/tiny.txt',diskGb:tiny.diskGb,isDir:false}],restricted:[],aggregated:{count:0,sizeGb:0,items:[]}});
  qaAssert(STATE.drillStack.at(-1)?.path===tiny.path,'an omitted native result path does not replace the navigation root');
  qaAssert(currentTiles()[0].name==='tiny.txt','the new scan result is attached to the requested small directory');
  drillUp();qaAssert(STATE.drillStack.length===0&&STATE.treemap2D.length===3,'return preserves the previous parent snapshot');
`);
add('analyze-small-directory-late-result-after-return', `
  switchModule('analyze');
  const parentPaths=STATE.treemap2D.map(tile=>tile.path).join('|');
  const beforeTotal=STATE.totalAnalyzedGb;
  STATE.analyzeAggregated={count:1,sizeGb:0.000004096,items:[{name:'Small Directory',path:'~/small-late-result',sizeGb:0.000004096,isDir:true}]};renderModule();
  document.querySelector('.analysis-other-row[data-path="~/small-late-result"] .analysis-other-actions .btn').click();
  const request=__qa.actions.filter(action=>action.action==='requestDiskAnalyze').at(-1);
  drillUp();
  onNativeDiskAnalyze({requestId:request.requestId,root:request.path,scanStatus:'ok',totalSizeGb:0.000004096,treemap2D:[{name:'tiny.txt',path:request.path+'/tiny.txt',diskGb:0.000004096,isDir:false}],restricted:[]});
  qaAssert(STATE.drillStack.length===0&&STATE.treemap2D.map(tile=>tile.path).join('|')===parentPaths,'a late path-less small directory result cannot replace the parent map');
  qaAssert(STATE.totalAnalyzedGb===beforeTotal&&!STATE.analyzeLoading,'late small result settles its request without replacing the root total');
`);
add('analyze-small-directory-scroll-scope', `
  switchModule('analyze');
  const children=Array.from({length:40},(_,index)=>({name:'Child '+index,path:'~/small-29/child-'+index,diskGb:0.00005,isDir:false}));
  STATE.treemap2D=[{name:'Main',path:'~/Main',diskGb:90,isDir:true},...Array.from({length:30},(_,index)=>({name:'Small '+index,path:'~/small-'+index,diskGb:0.002,isDir:true,childrenLoaded:true,children:index===29?children:[]}))];
  STATE.analyzeAllocGb=90.06;STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('folded');
  const body=document.querySelector('.analysis-other-body');body.scrollTop=body.scrollHeight;
  qaAssert(body.scrollTop>100,'parent has a scrolled small-item list');
  const row=document.querySelector('.analysis-other-row[data-path="~/small-29"]');
  row.querySelector('.analysis-other-actions .btn').click();
  qaAssert(STATE.drillStack.at(-1)?.path==='~/small-29'&&currentTiles().length===40,'small directory enters the child scope');
  {const folded=document.querySelector('.analysis-other-body');qaAssert(!folded||folded.scrollTop===0,'a new directory starts its own small-item list at the top');}
  qaAssert(document.querySelector('.analysis-children .list-body').scrollTop===0,'parent detail scrolling cannot move the new directory list');
`);
scenarios[scenarios.length-1].width=880;scenarios[scenarios.length-1].height=620;
add('analyze-small-items-keyboard-navigation', `
  switchModule('analyze');
  STATE.treemap2D=[{name:'Main',path:'~/Main',diskGb:90,isDir:true},...Array.from({length:12},(_,index)=>({name:'Small '+index,path:'~/small-'+index,diskGb:0.002,isDir:true,childrenLoaded:true,children:[]}))];
  STATE.analyzeAllocGb=90.024;STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('folded');
  const names=[...document.querySelectorAll('.analysis-other-path')];names[0].focus();
  names[0].dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowDown',bubbles:true,cancelable:true}));
  qaAssert(document.activeElement===names[1],'Down moves focus between small-item names');
  document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'End',bubbles:true,cancelable:true}));
  qaAssert(document.activeElement===names.at(-1),'End reaches the last small item');
  document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Home',bubbles:true,cancelable:true}));
  qaAssert(document.activeElement===names[0],'Home returns to the first small item');
  const path=names[0].closest('.analysis-other-row').dataset.path;
  names[0].dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}));
  qaAssert(STATE.drillStack.at(-1)?.path===path,'Enter enters the focused small directory');
  qaAssert(!__qa.actions.some(action=>action.action==='revealInFinder'),'arrow navigation does not open Finder');
  qaAssert(!STATE.collected.length,'keyboard navigation cannot authorize cleanup');
`);
const aggregateInspectionSetup=`
  switchModule('analyze');
  STATE.analyzeAggregated={count:2,sizeGb:0.007,items:[
    {name:'Sample Directory',path:'~/aggregate-sample-directory',sizeGb:0.004,isDir:true,fileCount:2},
    {name:'sample-notes.txt',path:'~/aggregate-sample-notes.txt',sizeGb:0.003,isDir:false,fileCount:1}
  ]};
  STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('folded');
`;
add('analyze-aggregate-sample-click-inspection', aggregateInspectionSetup+`
  const path='~/aggregate-sample-directory';
  const row=document.querySelector('.analysis-other-row[data-path="'+path+'"]');
  row.querySelector('.analysis-other-path').click();
  qaAssert(!__qa.actions.some(action=>action.action==='revealInFinder'),'single-clicking an aggregate sample inspects in the app instead of opening Finder');
  qaAssert(row.classList.contains('selected')&&document.querySelector('.crumb-sel').textContent.includes('Sample Directory'),'aggregate sample click updates its selected row and directory details');
  qaAssert(row.isConnected&&!STATE.collected.length,'aggregate inspection keeps its double-click target and never authorizes cleanup');
  renderModule();
  qaAssert(document.querySelector('.analysis-other-row[data-path="'+path+'"]').classList.contains('selected')&&document.querySelector('.crumb-sel').textContent.includes('Sample Directory'),'a normal rerender retains aggregate inspection by path');
`);
add('analyze-aggregate-sample-space-inspection', aggregateInspectionSetup+`
  const names=[...document.querySelectorAll('.analysis-other-path')];
  const file=names.find(button=>button.closest('.analysis-other-row').dataset.path==='~/aggregate-sample-notes.txt');
  const index=names.indexOf(file);names[Math.max(0,index-1)].focus();
  if(index>0)document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowDown',bubbles:true,cancelable:true}));
  qaAssert(document.activeElement===file,'arrow movement reaches the intended aggregate file');
  const key=new KeyboardEvent('keydown',{key:' ',bubbles:true,cancelable:true});file.dispatchEvent(key);
  if(!key.defaultPrevented)file.click();
  qaAssert(!__qa.actions.some(action=>action.action==='revealInFinder'),'Space on the focused aggregate sample inspects in the app instead of opening Finder');
  qaAssert(file.closest('.analysis-other-row').classList.contains('selected')&&document.querySelector('.crumb-sel').textContent.includes('sample-notes.txt'),'Space inspects the same aggregate file reached by keyboard');
  qaAssert(!STATE.collected.length,'keyboard aggregate inspection cannot authorize cleanup');
`);
add('analyze-aggregate-sample-double-click-entry', aggregateInspectionSetup+`
  const path='~/aggregate-sample-directory';
  const name=document.querySelector('.analysis-other-row[data-path="'+path+'"] .analysis-other-path');
  name.click();name.click();name.dispatchEvent(new MouseEvent('dblclick',{bubbles:true,cancelable:true}));
  qaAssert(!__qa.actions.some(action=>action.action==='revealInFinder'),'double-clicking an aggregate directory never opens Finder before entry');
  qaAssert(STATE.drillStack.at(-1)?.path===path&&__qa.actions.some(action=>action.action==='requestDiskAnalyze'&&action.path===path),'aggregate directory double-click enters and requests the exact sample path');
`);
add('analyze-aggregate-sample-toolbar-collect', aggregateInspectionSetup+`
  const path='~/aggregate-sample-directory';
  const name=document.querySelector('.analysis-other-row[data-path="'+path+'"] .analysis-other-path');
  name.click();
  qaAssert(name.isConnected,'sample selection preserves the exact name button for double click');
  document.querySelector('.crumb-actions .crumb-basket-btn').click();
  qaAssert(STATE.collected.length===1&&STATE.collected[0].path===path,'toolbar collection authorizes the inspected aggregate sample instead of the main map selection');
  qaAssert(document.querySelector('.analysis-other-row[data-path="'+path+'"]').classList.contains('selected'),'collection rerender preserves aggregate sample inspection');
`);
add('analyze-aggregate-sample-toolbar-entry', aggregateInspectionSetup+`
  const path='~/aggregate-sample-directory';
  document.querySelector('.analysis-other-row[data-path="'+path+'"] .analysis-other-path').click();
  document.querySelector('.crumb-actions .btn-primary').click();
  qaAssert(STATE.drillStack.at(-1)?.path===path&&__qa.actions.some(action=>action.action==='requestDiskAnalyze'&&action.path===path),'toolbar entry opens the inspected aggregate sample instead of the main map directory');
  qaAssert(!__qa.actions.some(action=>action.action==='revealInFinder'),'toolbar inspection and entry stay inside the app');
`);
const smallItemRefoldSetup=`
  document.getElementById('qa-refold-style')?.remove();
  switchModule('analyze');
  { const base=document.createElement('style');base.id='qa-refold-style';base.textContent='#moduleStage .analysis-map{width:720px;height:312px}';document.head.appendChild(base); }
  STATE.treemap2D=[{name:'Main',path:'~/Main',diskGb:50,isDir:true},
    ...[12,10,8,7,5,3,2,1].map((diskGb,index)=>({name:'Medium '+index,path:'~/medium-'+index,diskGb,isDir:true,childrenLoaded:true,children:[]})),
    {name:'Tiny Focus Target',path:'~/tiny-focus-target',diskGb:0.01,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeAllocGb=98.01;STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('folded');
`;
for(const role of ['name','collect'])add('analyze-small-items-refold-focus-'+role, smallItemRefoldSetup+`
  const path='~/tiny-focus-target';
  const selector=${JSON.stringify(role==='name'?'.analysis-other-path':'.analysis-other-actions .btn:last-child')};
  const row=document.querySelector('.analysis-other-row[data-path="'+path+'"]');
  qaAssert(row,'the stable tiny target is represented in small-item details');
  row.querySelector(selector).focus({preventScroll:true});
  ${role==='collect'?`row.querySelector(selector).click();qaAssert(STATE.collected.some(item=>item.path===path),'the focused action collects its actual path');`:''}
  const beforeCount=document.querySelectorAll('.treemap-tile').length;
  const resizeStyle=document.createElement('style');resizeStyle.id='qa-refold-style';resizeStyle.textContent='#moduleStage .analysis-map{width:420px;max-width:100%}';document.head.appendChild(resizeStyle);
  try{
  window.dispatchEvent(new Event('resize'));await new Promise(resolve=>setTimeout(resolve,180));
  const afterCount=document.querySelectorAll('.treemap-tile').length;
  qaAssert(beforeCount!==afterCount,'resize fixture actually changes the set of folded map nodes: '+beforeCount+' -> '+afterCount);
  const expected=document.querySelector('.analysis-other-row[data-path="'+path+'"] '+selector);
  qaAssert(document.activeElement===expected,'refolding preserves the same small-item path and ${role} role; before/after map nodes '+beforeCount+'/'+afterCount+', focused path '+document.activeElement.closest('.analysis-other-row')?.dataset.path+', action '+document.activeElement.getAttribute('onclick'));
  setAnalyzeSort('name');
  qaAssert(document.activeElement===document.querySelector('.analysis-other-row[data-path="'+path+'"] '+selector),'sorting retains the same small-item path and ${role} role');
  }finally{resizeStyle.remove();}
`);
add('analyze-aggregate-sample-return-selection', aggregateInspectionSetup+`
  const path='~/aggregate-sample-directory';
  document.querySelector('.analysis-other-row[data-path="'+path+'"] .analysis-other-path').click();
  document.querySelector('.crumb-actions .btn-primary').click();
  const request=__qa.actions.filter(action=>action.action==='requestDiskAnalyze').at(-1);
  qaAssert(request?.path===path,'toolbar entry requests the selected sample directory');
  onNativeDiskAnalyze({requestId:request.requestId,path,scanStatus:'ok',totalSizeGb:0.004,treemap2D:[{name:'child.txt',path:path+'/child.txt',diskGb:0.004,isDir:false}],restricted:[],aggregated:{count:0,sizeGb:0,items:[]}});
  qaAssert(currentTiles()[0]?.name==='child.txt','correct child receipt populates the sample directory');
  drillUp();
  const returned=document.querySelector('.analysis-other-row[data-path="'+path+'"]');
  qaAssert(STATE.drillStack.length===0&&returned?.classList.contains('selected')&&returned.querySelector('.analysis-other-path').getAttribute('aria-pressed')==='true'&&document.querySelector('.crumb-sel').textContent.includes('Sample Directory'),'returning from an aggregate sample keeps the departed sample selected with matching details and aria-pressed; actual details '+document.querySelector('.crumb-sel').textContent);
`);
add('analyze-small-items-refold-focus-visible', smallItemRefoldSetup+`
  const path='~/tiny-focus-target';
  const selector='.analysis-other-actions .btn:last-child';
  const button=document.querySelector('.analysis-other-row[data-path="'+path+'"] '+selector);
  button.focus();button.scrollIntoView({block:'nearest'});
  const viewport=document.querySelector('.analysis-other-body').getBoundingClientRect(),before=button.getBoundingClientRect();
  qaAssert(before.top>=viewport.top-1&&before.bottom<=viewport.bottom+1,'the focused action starts visible inside the small-item viewport');
  const beforeCount=document.querySelectorAll('.treemap-tile').length;
  const style=document.createElement('style');style.textContent='#moduleStage .analysis-map{width:420px;max-width:100%}';document.head.appendChild(style);
  try{
    window.dispatchEvent(new Event('resize'));await new Promise(resolve=>setTimeout(resolve,180));
    const afterCount=document.querySelectorAll('.treemap-tile').length;
    qaAssert(beforeCount===9&&afterCount===7,'width change refolds 9 map nodes into 7; actual '+beforeCount+'/'+afterCount);
    const expected=document.querySelector('.analysis-other-row[data-path="'+path+'"] '+selector);
    qaAssert(document.activeElement===expected,'refolding preserves the focused path and collect role');
    const bounds=document.querySelector('.analysis-other-body').getBoundingClientRect(),rect=expected.getBoundingClientRect();
    qaAssert(rect.top>=bounds.top-1&&rect.bottom<=bounds.bottom+1,'restored focus remains visible in the small-item viewport; button '+rect.top+'..'+rect.bottom+', viewport '+bounds.top+'..'+bounds.bottom);
  }finally{style.remove();}
`);
for(const width of [1380,880]){
add('analyze-small-items-collapse-space-'+width, `
  qaReset();switchModule('analyze');
  STATE.treemap2D=[{name:'主目录',path:'~/main',diskGb:10,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeAggregated={count:1,sizeGb:0.000002048,items:[{name:'很小的缓存目录',path:'~/tiny',sizeGb:0.000002048,isDir:true}]};
  STATE.analyzeAllocGb=10.000002048;STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('folded');
  const mapBefore=document.querySelector('.treemap-stage').getBoundingClientRect();
  document.querySelector('.analysis-other-toggle').click();
  const map=document.querySelector('.treemap-stage').getBoundingClientRect();
  const region=document.getElementById('analysisOtherHost').getBoundingClientRect();
  qaAssert(document.querySelector('.analysis-other-toggle').getAttribute('aria-expanded')==='false','details collapse');
  __qa.motionEvidence={beforeWidth:mapBefore.width,afterWidth:map.width,collapsedDetailsWidth:region.width,collapsedDetailsHeight:region.height};
  qaAssert(Math.abs(map.width-mapBefore.width)<2,'collapsing the folded list never reflows the map; actual '+mapBefore.width+'/'+map.width);
  qaAssert(document.querySelector('.analysis-other-toggle').getBoundingClientRect().height<=48,'collapsed details remain a compact, reachable disclosure');
  document.querySelector('.analysis-other-toggle').click();
  qaAssert(document.querySelector('.analysis-other-row[data-path="~/tiny"]'),'reopening retains the actual tiny directory');
`);
Object.assign(scenarios.at(-1),{width,height:width===1380?860:620});
}
const smallItemMotionInterruptSetup=`
  Object.defineProperty(document,'visibilityState',{value:'visible',configurable:true});
  document.body.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true}));
  switchModule('analyze');
  STATE.analyzeAggregated={count:1,sizeGb:0.005,items:[{name:'小目录',path:'~/small-motion',sizeGb:0.005,isDir:true}]};
  renderModule();toggleAnalyzeOtherItems(false);toggleAnalyzeOtherItems(true);
  const animation=document.getAnimations().find(animation=>animation.id==='analysis-small-items');
  qaAssert(animation,'small details have their purposeful opening motion');
  animation.pause();animation.currentTime=60;
  const panel=document.querySelector('.analysis-other-body');
  qaAssert(getComputedStyle(panel).transform!=='none','opening motion is rendered before interruption');
`;
add('analyze-small-items-motion-keyboard-interrupt',smallItemMotionInterruptSetup+`
  document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'Tab',bubbles:true}));
  qaAssert(animation.playState==='idle'&&!document.getAnimations().some(animation=>animation.id==='analysis-small-items'),'keyboard input ends in-flight details movement immediately');
  qaAssert(getComputedStyle(panel).transform==='none','keyboard users see final detail positions');
  delete document.visibilityState;
`);
add('analyze-small-items-motion-reduced-change',smallItemMotionInterruptSetup+`
  for(const media of __qa.motionQueries){Object.defineProperty(media,'matches',{value:true,configurable:true});media.dispatchEvent(new Event('change'));}
  qaAssert(animation.playState==='idle'&&!document.getAnimations().some(animation=>animation.id==='analysis-small-items'),'enabling reduced motion cancels ongoing detail movement');
  qaAssert(getComputedStyle(panel).transform==='none','reduced-motion users see final detail positions');
  for(const media of __qa.motionQueries)delete media.matches;
  delete document.visibilityState;
`);
for(const kind of ['zero','unknown'])add('analyze-aggregate-'+kind+'-sample-inspection',`
  switchModule('analyze');STATE.treemap2D=[];STATE.analyzeLargeFiles=[];
  STATE.analyzeAggregated={count:1,${kind==='zero'?'sizeGb:0,':''}items:[{name:'${kind} sample',path:'~/${kind}-sample',${kind==='zero'?'sizeGb:0,':''}isDir:true,childrenLoaded:true,children:[]}]};
  renderModule();
  const row=document.querySelector('.analysis-other-row[data-path="~/${kind}-sample"]');
  qaAssert(row,'the reported ${kind} allocation sample remains inspectable without invented map area');
  qaAssert(!document.querySelector('.treemap-stage .treemap-tile'),'${kind} allocation never receives invented map area');
  qaAssert(!document.querySelector('.treemap-stage').textContent.includes('未发现可清理项目'),'the analysis map does not confuse unplottable ${kind} allocation with cleanup candidates');
  qaAssert(row.querySelector('.analysis-other-meta').textContent.includes('${kind==='zero'?'0 B':'未知'}'),'the ${kind} sample size keeps its actual zero or unknown meaning');
  qaAssert(document.querySelector('.analysis-other-note').textContent.includes('共 ${kind==='zero'?'0 B':'未知'}'),'the ${kind} aggregate total keeps its actual zero or unknown meaning');
  row.querySelector('.analysis-other-path').click();
  qaAssert(document.querySelector('.crumb-sel').textContent.includes('${kind} sample'),'sample inspection preserves its identity');
  qaAssert(document.querySelector('.crumb-sel').textContent.includes('${kind==='zero'?'0 B':'未知'}'),'the inspection toolbar preserves the ${kind} sample size');
  qaAssert(!document.querySelector('.treemap-stage .treemap-tile'),'inspecting a ${kind} allocation sample adds no fabricated rectangle');
`);
for(const surface of ['map','list'])add('analyze-'+surface+'-sort-focus-path',`
  switchModule('analyze');
  STATE.treemap2D=[{name:'Zulu',path:'~/zulu',diskGb:8,isDir:true,childrenLoaded:true,children:[]},{name:'Alpha',path:'~/alpha',diskGb:5,isDir:true,childrenLoaded:true,children:[]},{name:'Middle',path:'~/middle',diskGb:2,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeLargeFiles=[];STATE.analyzeAggregated=null;renderModule();
  const selector='${surface==='map'?'.treemap-stage .treemap-tile':'.analysis-children .list-row'}';
  document.querySelector(selector+'[data-idx="0"]').focus({preventScroll:true});
  setAnalyzeSort('name');
  const focused=document.activeElement.closest('[data-idx]');
  const path=focused&&analysisVisibleTiles()[Number(focused.dataset.idx)]?.path;
  qaAssert(path==='~/zulu','sorting preserves the focused ${surface} path, actual '+path);
  for(const action of ${JSON.stringify(surface==='map'?['tile']:['toggleCollect'])}){
    const index=analysisVisibleTiles().findIndex(item=>item.path==='~/zulu');
    const row=document.querySelector(selector+'[data-idx="'+index+'"]');
    const button=action==='tile'?row:row.querySelector('[onclick*="'+action+'("]');
    qaAssert(button,'the intended ${surface} action is present before sorting');
    button.focus({preventScroll:true});
    setAnalyzeSort(STATE.analyzeSort==='name'?'size':'name');
    const active=document.activeElement,owner=active.closest('[data-idx]');
    const actual=owner&&analysisVisibleTiles()[Number(owner.dataset.idx)]?.path;
    qaAssert(actual==='~/zulu'&&(action==='tile'?active.classList.contains('treemap-tile'):active.getAttribute('onclick')?.includes(action+'(')),'sorting preserves the ${surface} '+action+' role for the same path, actual '+actual);
  }
`);
add('analyze-map-refold-focus-path',smallItemRefoldSetup+`
  const path='~/medium-6';
  const index=analysisVisibleTiles().findIndex(item=>item.path===path);
  const initial=document.querySelector('.treemap-stage .treemap-tile[data-idx="'+index+'"]');
  qaAssert(initial,'the intended path starts as a visible map tile');
  initial.focus({preventScroll:true});
  const style=document.createElement('style');style.textContent='#moduleStage .analysis-map{width:420px;max-width:100%}';document.head.appendChild(style);
  try{
    window.dispatchEvent(new Event('resize'));await new Promise(resolve=>setTimeout(resolve,180));
    qaAssert(!document.querySelector('.treemap-stage .treemap-tile[data-idx="'+index+'"]')&&document.querySelector('.analysis-other-row[data-path="'+path+'"]'),'resize actually moves the focused path into small-item details');
    const focus=document.activeElement,small=focus.closest('.analysis-other-row[data-path]'),row=focus.closest('[data-idx]');
    const actual=small?.dataset.path||(row&&analysisVisibleTiles()[Number(row.dataset.idx)]?.path);
    qaAssert(actual===path,'refolding preserves focused map path, actual '+actual);
  }finally{style.remove();}
`);
add('analyze-visible-map-reveal-refold-inspect',`
  const resizeMap=async()=>{
    const before=document.querySelector('.treemap-stage');
    window.dispatchEvent(new Event('resize'));
    for(let attempt=0;attempt<40&&document.querySelector('.treemap-stage')===before;attempt++)await new Promise(resolve=>setTimeout(resolve,25));
    qaAssert(document.querySelector('.treemap-stage')!==before,'the debounced resize completes before inspecting focus');
  };
  switchModule('analyze');
  STATE.treemap2D=[{name:'Main',path:'~/Main',diskGb:10,isDir:true,childrenLoaded:true,children:[]},...Array.from({length:20},(_,index)=>({name:'Medium '+index,path:'~/medium-'+index,diskGb:1,isDir:true,childrenLoaded:true,children:[]}))];
  STATE.analyzeAllocGb=30;STATE.analyzeAggregated=null;STATE.analyzeLargeFiles=[];renderModule();
  const path='~/medium-9';
  const button=document.querySelector('.treemap-tile[data-path="'+path+'"]');
  qaAssert(button&&button.getClientRects().length,'the map tile starts rendered; '+(document.querySelector('.treemap-tile[data-path="'+path+'"]')?.outerHTML||'no tile').slice(0,700)+' tiles '+document.querySelectorAll('.treemap-tile').length);
  button.click();button.focus({preventScroll:true});
  qaAssert(document.activeElement===button,'the visible map tile really receives focus');
  const rect=button.getBoundingClientRect();
  qaAssert(rect.width>0&&rect.height>0&&rect.left>=0&&rect.right<=innerWidth&&rect.top>=0&&rect.bottom<=innerHeight,'the focused map tile lies inside the viewport');
  const style=document.createElement('style');style.textContent='#moduleStage .analysis-map{width:300px;height:156px;max-width:100%}';document.head.appendChild(style);
  try{
    await resizeMap();
    qaAssert(!document.querySelector('.treemap-tile[data-path="'+path+'"]'),'the original map path really becomes folded');
    const small=document.querySelector('.analysis-other-row[data-path="'+path+'"]');
    qaAssert(small&&small.querySelector('.analysis-other-path'),'the same small path has a readable inspect target');
    const focused=document.activeElement,owner=focused.closest('[data-path]');
    qaAssert(owner?.dataset.path===path&&focused.dataset.analyzeAction==='inspect','a tile that folds away falls back to inspecting the same path, actual '+focused.outerHTML.slice(0,200));
    for(const intent of ['new-focus','body-pointer']){
      style.remove();await resizeMap();
      const next=document.querySelector('.treemap-tile[data-path="'+path+'"]');
      qaAssert(next&&next.getClientRects().length,'the same visible map tile is restored before the '+intent+' check');
      next.click();next.focus({preventScroll:true});
      qaAssert(document.activeElement===next,'the map tile is really visible and focused before '+intent);
      document.head.appendChild(style);
      let intended;
      if(intent==='new-focus'){
        intended=document.querySelector('.analysis-sort');intended.focus({preventScroll:true});
        qaAssert(document.activeElement===intended,'the user deliberately places focus on the sort control');
      }else{document.body.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true}));document.activeElement.blur();}
      await resizeMap();
      qaAssert(intent==='new-focus'?document.activeElement.matches('.analysis-sort')&&document.activeElement.getAttribute('onclick')===intended.getAttribute('onclick'):document.activeElement===document.body,'cached map focus does not override '+intent+' after reflow; actual '+document.activeElement.outerHTML.slice(0,180));
    }
  }finally{style.remove();}
`);
Object.assign(scenarios.at(-1),{width:1800,height:1000});
const renderedTinyAreaSetup=`
  switchModule('analyze');
  STATE.treemap2D=[{name:'主目录',path:'~/main-rendered-area',diskGb:90,isDir:true,childrenLoaded:true,children:[]},{name:'小目录',path:'~/tiny-rendered-area',diskGb:0.001,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeAllocGb=90.001;STATE.analyzeAggregated=null;STATE.analyzeLargeFiles=[];renderModule();
`;
const renderedTinyAreaCheck=`
  const map=document.querySelector('.treemap-stage'),tile=map.querySelector('[data-path="~/tiny-rendered-area"]');
  qaAssert(tile,'tiny map item preserves its actual identity');
  const bounds=tile.getBoundingClientRect();
  const expected={width:map.clientWidth*parseFloat(tile.style.width)/100,height:map.clientHeight*parseFloat(tile.style.height)/100};
  __qa.motionEvidence={actual:{width:bounds.width,height:bounds.height},expected};
  qaAssert(Math.abs(bounds.width-expected.width)<1&&Math.abs(bounds.height-expected.height)<1,'rendered tile respects measured dimensions, not padding minima: actual '+bounds.width+'x'+bounds.height+', expected '+expected.width+'x'+expected.height);
  qaAssert(document.querySelector('.analysis-children .list-row[data-path="~/tiny-rendered-area"] .row-name'),'a readable details target complements tiny honest map area');
`;
for(const width of [1380,880]){
  add(width===1380?'analyze-rendered-tiny-area':'analyze-rendered-narrow-area',renderedTinyAreaSetup+renderedTinyAreaCheck);
  Object.assign(scenarios.at(-1),{width,height:width===1380?860:620});
}
add('analyze-rendered-horizontal-tiny-area',renderedTinyAreaSetup+`
  const style=document.createElement('style');style.textContent='#moduleStage .analysis-map{width:450px;max-width:100%}';document.head.appendChild(style);
  try{
    renderModule();
    ${renderedTinyAreaCheck}
    qaAssert(expected.height<0.01&&expected.width>100,'the fixture actually creates a horizontal tiny strip');
  }finally{style.remove();}
`);
const smallNavigationSetup=`
  switchModule('analyze');
  STATE.treemap2D=[{name:'Main',path:'~/main',diskGb:10,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeLargeFiles=[];
  STATE.analyzeAggregated={count:2,sizeGb:0.009,items:[{name:'Sample Directory',path:'~/sample-directory',sizeGb:0.005,isDir:true},{name:'sample-notes.txt',path:'~/sample-notes.txt',sizeGb:0.004,isDir:false}]};renderModule();setAnalyzeTab('folded');
`;
add('analyze-aggregate-search-selection-roundtrip',smallNavigationSetup+`
  const path='~/sample-directory';
  document.querySelector('.analysis-other-row[data-path="'+path+'"] .analysis-other-path').click();
  handleSearch('Sample Directory');
  qaAssert(document.querySelector('.crumb-sel').title===path,'searching for the inspected sample keeps its toolbar identity');
  const index=analysisVisibleTiles().findIndex(item=>item.path===path);drillTile(index);
  const request=__qa.actions.filter(action=>action.action==='requestDiskAnalyze').at(-1);
  qaAssert(request?.path===path,'entering a searched aggregate directory requests that exact path');
  onNativeDiskAnalyze({requestId:request.requestId,path,scanStatus:'ok',totalSizeGb:0.005,treemap2D:[{name:'child.txt',path:path+'/child.txt',diskGb:0.005,isDir:false}],restricted:[],aggregated:{count:0,sizeGb:0,items:[]}});
  drillUp();
  qaAssert(document.querySelector('.crumb-sel').title===path&&document.querySelector('.analysis-other-row[data-path="'+path+'"] .analysis-other-path').getAttribute('aria-pressed')==='true','returning from the searched sample retains its identity');
  handleSearch('Sample Directory');handleSearch('');const clearedInput=document.querySelector('.crumb-sel').title;
  document.querySelector('.analysis-other-row[data-path="'+path+'"] .analysis-other-path').click();
  handleSearch('Sample Directory');clearAnalysisSearch();const clearedButton=document.querySelector('.crumb-sel').title;
  qaAssert(clearedInput===path&&clearedButton===path,'clearing a matching query preserves the inspected aggregate path; input '+clearedInput+', clear action '+clearedButton);
`);
add('analyze-small-keyboard-inspection-agreement',smallNavigationSetup+`
  const directory=document.querySelector('.analysis-other-row[data-path="~/sample-directory"] .analysis-other-path');
  const file=document.querySelector('.analysis-other-row[data-path="~/sample-notes.txt"] .analysis-other-path');
  directory.click();directory.focus();directory.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowDown',bubbles:true,cancelable:true}));
  qaAssert(document.activeElement===file,'Down reaches the aggregate file');
  const downMatches=document.querySelector('.crumb-sel').title==='~/sample-notes.txt'&&file.getAttribute('aria-pressed')==='true';
  for(const key of [' ','Enter']){
    const event=new KeyboardEvent('keydown',{key,bubbles:true,cancelable:true});file.dispatchEvent(event);if(!event.defaultPrevented)file.click();
    qaAssert(!__qa.actions.some(action=>action.action==='revealInFinder')&&document.querySelector('.crumb-sel').title==='~/sample-notes.txt','file '+key+' only inspects the focused path without Finder');
  }
  file.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowUp',bubbles:true,cancelable:true}));
  const upMatches=document.activeElement===directory&&document.querySelector('.crumb-sel').title==='~/sample-directory'&&directory.getAttribute('aria-pressed')==='true';
  qaAssert(downMatches&&upMatches,'arrow focus and inspection toolbar agree for each sample; Down '+downMatches+', Up '+upMatches);
`);
add('analyze-repeated-small-disclosure-focus',smallNavigationSetup+`
  STATE.treemap2D=[];renderModule();
  const name=document.querySelector('.analysis-other-row[data-path="~/sample-notes.txt"] .analysis-other-path');
  name.click();name.focus();name.scrollIntoView({block:'nearest'});
  qaAssert(document.activeElement===name,'a visible expanded row begins with focus');
  for(let repeat=0;repeat<2;repeat++){
    document.querySelector('.analysis-aggregate-only button').click();
    const current=document.querySelector('.analysis-other-row[data-path="~/sample-notes.txt"] .analysis-other-path');
    qaAssert(document.activeElement===current,'requesting already-open details preserves the current row focus; actual '+document.activeElement.outerHTML.slice(0,200));
  }
`);
add('analyze-tiny-basket-units',`
  switchModule('analyze');
  STATE.treemap2D=[{name:'小缓存',path:'~/tiny-basket',diskGb:0.000004096,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeAllocGb=0.000004096;STATE.analyzeAggregated=null;STATE.analyzeLargeFiles=[];renderModule();
  toggleCollect(0);STATE.basketOpen=true;renderBasket();
  const basket=document.getElementById('basketBar');
  qaAssert(basket.querySelector('.basket-item b').textContent==='4.1 KB','a tiny basket item retains readable measured units');
  qaAssert(basket.querySelector('summary').textContent.includes('4.1 KB'),'basket total agrees with the tiny measured item');
  qaAssert(!basket.textContent.includes('0.00 GB'),'tiny nonzero measurements cannot round to zero GB');
  qaAssert(!__qa.actions.some(action=>action.action==='trashRealPaths'),'adding a draft never submits cleanup');
  basket.querySelector('.basket-item button').click();
  qaAssert(STATE.collected.length===0,'removal from the draft still works');
`);
Object.assign(scenarios.at(-1),{width:880,height:620});
add('analyze-unknown-basket-size',`
  switchModule('analyze');
  STATE.analyzeAggregated={count:1,items:[{name:'未测量目录',path:'~/unknown-basket',isDir:true}]};renderModule();
  const row=document.querySelector('.analysis-other-row[data-path="~/unknown-basket"]');
  qaAssert(row,'an unmeasured sample has a real draft target');
  row.querySelector('[data-analyze-action="collect"]').click();STATE.basketOpen=true;renderBasket();
  const basket=document.getElementById('basketBar');
  qaAssert(basket.querySelector('.basket-item b').textContent==='未知','unmeasured draft size must remain unknown');
  qaAssert(basket.querySelector('summary').textContent.includes('总量未知'),'an entirely unmeasured draft cannot show a measured total');
  qaAssert(!basket.textContent.includes('0.00 GB'),'missing measurements cannot masquerade as zero');
  qaAssert(!__qa.actions.some(action=>action.action==='trashRealPaths'),'an unmeasured draft is not cleanup authorization');
`);
add('analyze-mixed-basket-measurements',`
  switchModule('analyze');
  STATE.treemap2D=[{name:'已测缓存',path:'~/known-basket',diskGb:0.000004096,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeAllocGb=0.000004096;STATE.analyzeAggregated={count:1,items:[{name:'未测量目录',path:'~/unknown-basket',isDir:true}]};
  STATE.analyzeLargeFiles=[];renderModule();toggleCollect(0);
  document.querySelector('.analysis-other-row[data-path="~/unknown-basket"] [data-analyze-action="collect"]').click();STATE.basketOpen=true;renderBasket();
  const basket=document.getElementById('basketBar'),summary=basket.querySelector('summary').textContent;
  qaAssert(summary.includes('已测 4.1 KB')&&summary.includes('1 项未测量'),'a mixed draft separates known allocation from unknown paths');
  qaAssert([...basket.querySelectorAll('.basket-item b')].map(item=>item.textContent).join('|')==='4.1 KB|未知','per-path measurements stay exact');
  qaAssert(!__qa.actions.some(action=>action.action==='trashRealPaths'),'draft totals do not submit cleanup');
`);
const microKeyboardSetup=`
  switchModule('analyze');
  STATE.treemap2D=[{name:'Main',path:'~/micro-main',diskGb:90,isDir:true,childrenLoaded:true,children:[]},{name:'Tiny',path:'~/micro-tiny',diskGb:0.000004096,isDir:true,childrenLoaded:true,children:[{name:'child.txt',path:'~/micro-tiny/child.txt',diskGb:0.000004096,isDir:false}]}];
  STATE.analyzeAllocGb=90.000004096;STATE.analyzeAggregated=null;STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('children');
  const micro=document.querySelector('.treemap-tile[data-path="~/micro-tiny"]');
  const rect=micro.getBoundingClientRect();
  qaAssert(rect.width===0||rect.height===0,'the fixture really renders a zero-pixel micro map tile');
`;
add('analyze-zero-pixel-map-keyboard-target',microKeyboardSetup+`
  const main=document.querySelector('.treemap-tile[data-path="~/micro-main"]');
  const targets=[];
  for(const key of ['End','ArrowRight']){
    main.focus();qaAssert(document.activeElement===main,'the readable map starts with actual focus');
    main.dispatchEvent(new KeyboardEvent('keydown',{key,bubbles:true,cancelable:true}));
    const focused=document.activeElement,bounds=focused.getBoundingClientRect();
    targets.push({key,path:focused.closest('[data-path]')?.dataset.path,width:bounds.width,height:bounds.height});
  }
  __qa.motionEvidence={microTabIndex:micro.tabIndex,targets};
  qaAssert(micro.tabIndex<0&&targets.every(target=>target.path==='~/micro-tiny'&&target.width>=24&&target.height>=24),'zero-pixel map nodes leave Tab order and map keys reach the same readable path; tabindex '+micro.tabIndex+', actual '+JSON.stringify(targets));
`);
for(const mode of ['command-up','backspace'])add('analyze-micro-directory-return-'+mode,microKeyboardSetup+`
  const button=document.querySelector('.analysis-children .list-row[data-path="~/micro-tiny"]');
  button.focus();
  qaAssert(document.activeElement===button&&button.getBoundingClientRect().width>=24,'the readable tiny name really receives focus');
  button.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}));
  qaAssert(STATE.drillStack.at(-1)?.path==='~/micro-tiny'&&document.activeElement.closest('[data-path]')?.dataset.path==='~/micro-tiny/child.txt','keyboard entry focuses the loaded child');
  document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'${mode==='command-up'?'ArrowUp':'Backspace'}',metaKey:${mode==='command-up'},bubbles:true,cancelable:true}));
  const focused=document.activeElement,bounds=focused.getBoundingClientRect();
  __qa.motionEvidence={path:focused.closest('[data-path]')?.dataset.path,action:focused.dataset.analyzeAction,width:bounds.width,height:bounds.height};
  qaAssert(!STATE.drillStack.length,'the parent scope is restored');
  qaAssert(focused.closest('[data-path]')?.dataset.path==='~/micro-tiny'&&bounds.width>=24&&bounds.height>=24,'return focuses the same readable tiny path instead of a zero-pixel tile; actual '+focused.outerHTML.slice(0,180)+', size '+bounds.width+'x'+bounds.height);
`);
add('analyze-aggregate-only-child-keyboard-focus',`
  switchModule('analyze');
  const path='~/SmallDirectory';
  STATE.treemap2D=[{name:'Main',path:'~/Main',diskGb:90,isDir:true,childrenLoaded:true,children:[]}];
  STATE.analyzeAggregated={count:1,sizeGb:0.000004096,items:[{name:'SmallDirectory',path,sizeGb:0.000004096,isDir:true}]};
  STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('folded');
  const name=document.querySelector('.analysis-other-row[data-path="'+path+'"] .analysis-other-path');
  name.focus();qaAssert(document.activeElement===name&&name.getBoundingClientRect().width>=24,'the unloaded small directory starts with readable keyboard focus');
  name.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}));
  const request=__qa.actions.filter(action=>action.action==='requestDiskAnalyze').at(-1);
  qaAssert(request?.path===path&&STATE.drillStack.at(-1)?.path===path,'keyboard entry requests the intended unloaded directory');
  onNativeDiskAnalyze({requestId:request.requestId,path,scanStatus:'ok',totalSizeGb:0.000004096,treemap2D:[],restricted:[],aggregated:{count:1,sizeGb:0.000004096,items:[{name:'fixture.bin',path:path+'/fixture.bin',sizeGb:0.000004096,isDir:false}]}});
  const child=STATE.drillStack.at(-1),focused=document.activeElement,bounds=focused.getBoundingClientRect();
  qaAssert(child?.childrenLoaded&&child.children.length===0&&document.querySelector('.analysis-other-row[data-path="'+path+'/fixture.bin"]'),'the loaded child really contains only aggregate samples');
  __qa.motionEvidence={focused:focused.outerHTML.slice(0,200),width:bounds.width,height:bounds.height};
  qaAssert(!!focused.closest('.treemap-stage,.analysis-small-items')&&bounds.width>=24&&bounds.height>=24,'aggregate-only child entry focuses readable child content instead of an earlier breadcrumb; actual '+focused.outerHTML.slice(0,200));
`);
const smallReturnKeyboardSetup=`
  switchModule('analyze');
  const path='~/return-small';
  const children=[{name:'Large child',path:path+'/large.bin',diskGb:0.004,isDir:false},{name:'Tiny note',path:path+'/note.txt',diskGb:0.000004096,isDir:false}];
  STATE.treemap2D=[{name:'Main',path:'~/return-main',diskGb:90,isDir:true,childrenLoaded:true,children:[]},{name:'Small parent',path,diskGb:0.004004096,isDir:true,childrenLoaded:true,children}];
  STATE.analyzeAllocGb=90.004004096;STATE.analyzeAggregated=null;STATE.analyzeLargeFiles=[];renderModule();setAnalyzeTab('children');
  const parent=document.querySelector('.analysis-children .list-row[data-path="'+path+'"]');
  parent.focus();qaAssert(document.activeElement===parent&&parent.getBoundingClientRect().width>=24,'the parent small directory has actual readable focus');
  parent.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}));
  qaAssert(STATE.drillStack.at(-1)?.path===path&&currentTiles().length===2,'keyboard entry loads the intended small directory');
  const input=document.getElementById('searchInput');input.focus();
  const edit=new KeyboardEvent('keydown',{key:'Backspace',bubbles:true,cancelable:true});input.dispatchEvent(edit);
  qaAssert(!edit.defaultPrevented&&STATE.drillStack.at(-1)?.path===path,'Backspace inside the search input stays native editing');
  const note=document.querySelector('.analysis-children .list-row[data-path="'+path+'/note.txt"]');
  note.click();note.focus();
  qaAssert(document.activeElement===note&&note.getBoundingClientRect().height>=24,'the loaded child small-item name really receives readable focus');
  for(const key of [' ','Enter']){
    const event=new KeyboardEvent('keydown',{key,bubbles:true,cancelable:true});note.dispatchEvent(event);if(!event.defaultPrevented)note.click();
    qaAssert(document.querySelector('.crumb-sel').title===path+'/note.txt'&&STATE.drillStack.at(-1)?.path===path,'file '+key+' inspects without changing the directory');
  }
`;
for(const key of ['Backspace','ArrowLeft'])add('analyze-small-item-return-'+(key==='Backspace'?'backspace':'left'),smallReturnKeyboardSetup+`
  const event=new KeyboardEvent('keydown',{key:'${key}',bubbles:true,cancelable:true});note.dispatchEvent(event);
  const focused=document.activeElement,bounds=focused.getBoundingClientRect();
  qaAssert(event.defaultPrevented&&!STATE.drillStack.length,'${key} from small-item details returns to the parent layer');
  qaAssert(focused.closest('[data-path]')?.dataset.path===path&&bounds.width>=24&&bounds.height>=24,'return keeps focus on the same readable parent path');
  qaAssert(document.querySelector('.crumb-sel').title===path,'parent inspection matches the directory just left');
  qaAssert(!STATE.collected.length&&!__qa.actions.some(action=>['revealInFinder','trashRealPaths'].includes(action.action)),'return navigation cannot open Finder or authorize cleanup');
  __qa.motionEvidence={key:'${key}',path:focused.closest('[data-path]')?.dataset.path,width:bounds.width,height:bounds.height};
`);
const compactTraySetup=`
  document.body.classList.add('menubar-mode');renderMenuBarTrayContent();
  const tray=document.getElementById('menubarTrayShell');
`;
for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en']) {
  scenarios.push({name:`tray-process-owners-${theme}-${lang}`,width:420,height:680,script:`qaReset();document.documentElement.dataset.theme='${theme}';${compactTraySetup}${processOwnersSetup}
    ${lang === 'en' ? `await qaEn('tray process owners');` : 'await qaSettle();'}
    qaAssert(tray.querySelector('[data-tray-pid="9124"] small').textContent==='Renamed Bundle','the overview shows the owning app for an external child');
    STATE.appsList=[{name:'Canvas Workbench',appPath:'/Applications/Renamed Bundle.app'}];onNativeRealTelemetry(owners);
    tray.querySelector('[data-tray-key="all-processes"]').click();
    const search=tray.querySelector('[data-tray-key="process-search"]');search.value='canvas workbench';search.dispatchEvent(new Event('input',{bubbles:true}));
    qaAssert([...tray.querySelectorAll('[data-tray-pid]')].map(el=>el.dataset.trayPid).join(',')==='9123,9124','tray app-name search finds the same children');
    const child=tray.querySelector('[data-tray-pid="9124"]');qaAssert(child.querySelector('small').textContent.includes('PID 9124')&&child.querySelector('small').textContent.includes('Canvas Workbench'),'app labels retain the PID');child.click();
    qaAssert(tray.querySelector('.tray-process-detail').textContent.includes(t('所属应用：{name}',{name:'Canvas Workbench'}))&&tray.querySelector('.tray-process-path').textContent==='/usr/local/bin/node','process details keep app ownership separate from executable identity');
    const changed=structuredClone(owners);delete changed.processes[1].app_name;delete changed.processes[1].app_path;setTraySearch('');onNativeRealTelemetry(changed);selectTrayProcess(9124);
    qaAssert(tray.querySelector('.tray-process-detail').textContent.includes(t('未识别所属应用')),'an orphaned child does not inherit stale app ownership');
    onNativeRealTelemetry(owners);selectTrayProcess(9124);
    ${lang === 'en' ? `await qaEn('owner process details');` : 'await qaSettle();'}
  `});
}
const trayScenarioStart=scenarios.length;
const trayGraphSetup=compactTraySetup+`
  STATE.cpuSeries=[4,24,65,20];
  STATE.memUsedGb=12;STATE.memTotalGb=32;
  STATE.memory={appGb:8,wiredGb:3,compressedGb:1,cacheGb:5};
  STATE.hw.netRxSeries=[0,1048576,524288,2097152];STATE.hw.netTxSeries=[0,131072,262144,131072];
  renderMenuBarTrayContent();
`;
for(const theme of ['dark','light'])add('tray-graphs-'+theme,trayGraphSetup+`
  document.documentElement.dataset.theme='${theme}';
  const cpu=tray.querySelector('[data-tray-metric="cpu"] .tray-chart');
  qaAssert(cpu?.querySelector('svg')&&cpu.getAttribute('aria-label').includes('刻度 0 至 100%'),'CPU keeps a fixed 0–100% chart scale');
  qaAssert(cpu.textContent.includes('峰值 65.0%')&&cpu.textContent.includes('4 次采样'),'CPU caption shows the real peak and sample count');
  qaAssert(cpu.getBoundingClientRect().width>120&&cpu.getAttribute('aria-label').includes('最近 4 次采样'),'the graph uses the card width and discloses real sample count');
  qaAssert([...tray.querySelectorAll('.tray-chart-caption')].every(caption=>caption.scrollWidth<=caption.clientWidth+1),'chart captions fit their card without clipping');
  const network=tray.querySelector('[data-tray-metric="network"] .tray-chart');
  qaAssert(network?.querySelectorAll('svg').length===2&&network.textContent.includes('峰值 2.0 MB/s'),'upload and download share one honest throughput scale labelled by its real peak');
  const memory=tray.querySelector('[data-tray-metric="memory"] .tray-capacity');
  qaAssert(memory?.querySelectorAll('[data-memory-part]').length===4,'memory displays app, wired, compressed and remaining capacity without adding cached files twice');
  const widths=[...memory.querySelectorAll('[data-memory-part]')].map(part=>parseFloat(part.style.width));
  qaAssert(Math.abs(widths.reduce((sum,value)=>sum+value,0)-100)<0.01&&Math.abs(widths[0]-25)<0.01,'memory segments preserve their native proportions');
  const disk=tray.querySelector('[data-tray-metric="disk"] .tray-capacity');
  qaAssert(disk?.getAttribute('aria-label').includes('已用')&&disk.querySelector('[data-capacity-used]'),'disk capacity has a measured usage bar');
  qaAssert(tray.scrollHeight<=tray.clientHeight+1,'graphs and cleaning tools fit the shipped popup');
`);
add('tray-graph-first-and-missing-samples',compactTraySetup+`
  STATE.cpuSeries=[24];STATE.hw.netRxSeries=[1024];STATE.hw.netTxSeries=[0];renderMenuBarTrayContent();
  qaAssert(!tray.querySelector('[data-tray-metric="cpu"] .tray-chart svg')&&tray.querySelector('[data-tray-metric="cpu"] .tray-chart').textContent.includes('下一次'),'one reading is not stretched into a fabricated history');
  qaAssert(!tray.querySelector('[data-tray-metric="network"] .tray-chart svg'),'one network reading is not a trend');
  onNativeRealTelemetry({...structuredClone(qaTelemetry),memory:null,net:null,cpu:null});
  qaAssert(!STATE.memory&&!tray.querySelector('[data-memory-part]'),'unavailable breakdown removes stale memory segments');
  qaAssert(!tray.querySelector('[data-tray-metric="network"] .tray-chart svg'),'a disappearing source removes its old graph');
`);
add('tray-telemetry-disk-capacity-before-scan',compactTraySetup+`
  STATE.totalDiskGb=null;STATE.scanCompleted=false;
  onNativeRealTelemetry({...structuredClone(qaTelemetry),freeDiskGb:25,totalDiskGb:100});
  const disk=tray.querySelector('[data-tray-metric="disk"]');
  qaAssert(disk.textContent.includes('100.0 GB')&&Math.abs(parseFloat(disk.querySelector('[data-capacity-used]').style.width)-75)<0.01,'disk visualization is available before a slow full file scan');
`);
add('tray-quick-clean-navigation-and-confirmation',`
  switchModule('status');__qa.actions=[];openQuickClean();
  qaAssert(STATE.module==='clean'&&!document.getElementById('confirmModal').classList.contains('open'),'quick entry opens the cleanup page without another preview');
  qaAssert(!__qa.actions.some(action=>action.action==='trashRealPaths'),'quick entry never deletes before confirmation');
  openConfirmSheet();
  const preview=document.getElementById('confirmModalItemsList').textContent;
  qaAssert(preview.includes('/one')&&!preview.includes('SessionStore'),'quick cleaning reuses selected cache paths and excludes protected assets');
  STATE.cleanGroups[0].subpaths.push({...structuredClone(STATE.cleanGroups[0].subpaths[0]),path:'~/Library/Caches/AddedAfterPreview',checked:true,tier:'safe',sizeGb:1});
  executeConfirmedClean();
  qaAssert(__qa.actions.find(action=>action.action==='trashRealPaths').paths.every(path=>!path.includes('AddedAfterPreview')),'background changes cannot enlarge the frozen quick-clean plan');
`);
add('memory-maintenance-consent-and-receipt',`
  window.isNativeMacApp=true;
  __qa.actions=[];openMemoryMaintenance();
  const modal=document.getElementById('memoryModal');
  qaAssert(modal.classList.contains('open')&&modal.textContent.includes('不会清空应用')&&modal.textContent.includes('变慢'),'file-cache scope and performance risk appear before authorization');
  qaAssert(modal.textContent.includes('同一会话复用系统授权')&&modal.textContent.includes('不读取或保存密码')&&modal.textContent.includes('授权过期'),'authorization reuse and its system-controlled expiration are explained');
  qaAssert(!__qa.actions.some(action=>action.action==='releaseFileCache'),'opening memory tools is read-only');
  releaseFileCache();releaseFileCache();
  const requests=__qa.actions.filter(action=>action.action==='releaseFileCache');
  qaAssert(requests.length===1&&requests[0].confirmed===true&&requests[0].requestId,'explicit confirmation posts one correlated native request');
  qaAssert(document.getElementById('memoryReleaseBtn').disabled&&STATE.memoryMaintenance.pending,'the command waits for a real receipt');
  onNativeCachePurgeResult({requestId:'obsolete',ok:true});
  qaAssert(STATE.memoryMaintenance.pending,'an old receipt cannot complete a new request');
  onNativeCachePurgeResult({requestId:requests[0].requestId,ok:true});
  qaAssert(!STATE.memoryMaintenance.pending&&document.getElementById('memoryMaintenanceStatus').textContent.includes('命令已完成'),'only a correlated native success completes the command');
  qaAssert(!/已释放.*(?:MB|GB)|加速.*%/.test(modal.textContent),'completion does not fabricate freed application memory or speed gains');
`);
for(const outcome of ['cancelled','failed','unknown'])add('memory-maintenance-'+outcome,`
  window.isNativeMacApp=true;
  openMemoryMaintenance();__qa.actions=[];releaseFileCache();
  const request=__qa.actions.find(action=>action.action==='releaseFileCache');
  onNativeCachePurgeResult({requestId:request.requestId,ok:false,cancelled:${outcome==='cancelled'},unknown:${outcome==='unknown'},error:'隔离测试：管理员未授权'});
  const status=document.getElementById('memoryMaintenanceStatus').textContent;
  qaAssert(!STATE.memoryMaintenance.pending&&!status.includes('命令已完成'),'${outcome} cannot be reported as success');
  qaAssert(${outcome==='unknown'}===document.getElementById('memoryReleaseBtn').disabled,'only an unknown running outcome refuses another purge');
  ${outcome==='cancelled'?"qaAssert(status.includes('已取消'),'native authorization cancellation is distinct from failure');":outcome==='unknown'?"qaAssert(status.includes('状态未知'),'timeout cannot claim the privileged command stopped');":"qaAssert(status.includes('管理员未授权'),'the actual native failure stays visible');"}
`);
add('memory-maintenance-lost-receipt',`
  window.isNativeMacApp=true;
  const original=window.setTimeout;let timeout;
  window.setTimeout=(callback,delay,...args)=>{if(delay===100000){timeout=callback;return 0;}return original(callback,delay,...args);};
  try{
    openMemoryMaintenance();__qa.actions=[];releaseFileCache();
    const request=__qa.actions.find(action=>action.action==='releaseFileCache');
    qaAssert(typeof timeout==='function','transport receipt waiting is bounded');timeout();releaseFileCache();
    qaAssert(STATE.memoryMaintenance.unknown&&document.getElementById('memoryReleaseBtn').disabled&&__qa.actions.filter(action=>action.action==='releaseFileCache').length===1,'missing receipt neither invents failure nor retries a possibly running privileged command');
    onNativeCachePurgeResult({requestId:request.requestId,ok:false,cancelled:true});
    qaAssert(!STATE.memoryMaintenance.pending&&!STATE.memoryMaintenance.unknown&&!document.getElementById('memoryReleaseBtn').disabled,'a late authoritative cancellation releases the uncertain UI state');
  }finally{window.setTimeout=original;clearTimeout(window._memoryMaintenanceTimer);}
`);
add('memory-maintenance-web-preview',`
  __qa.actions=[];openMemoryMaintenance();releaseFileCache();
  qaAssert(document.getElementById('memoryReleaseBtn').disabled&&!__qa.actions.some(action=>action.action==='releaseFileCache'),'a standalone web preview cannot request privileged maintenance');
  qaAssert(document.getElementById('memoryMaintenanceStatus').textContent.includes('网页预览不会运行系统命令'),'preview limitation is explained rather than pretending to clean RAM');
`);
add('memory-maintenance-keyboard',`
  window.isNativeMacApp=true;
  const opener=document.querySelector('.header-controls button');opener.focus();openMemoryMaintenance();
  await new Promise(resolve=>setTimeout(resolve,60));
  qaAssert(document.activeElement===document.getElementById('memoryCloseBtn')&&document.querySelector('.app-shell').inert,'confirmation defaults to Cancel and isolates the background');
  document.getElementById('memoryReleaseBtn').focus();document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Tab',bubbles:true,cancelable:true}));
  qaAssert(document.activeElement===document.querySelector('#memoryModal .memory-panel-footer > button'),'Tab stays inside the protected confirmation dialog');
  document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true,cancelable:true}));
  await new Promise(resolve=>setTimeout(resolve,60));
  qaAssert(!document.getElementById('memoryModal').classList.contains('open')&&!document.querySelector('.app-shell').inert&&document.activeElement===opener,'Escape closes the dialog and restores the original focus without executing');
`);
add('modal-hidden-native-handoff',`
  const style=[...document.querySelectorAll('style')].find(node=>node.textContent.includes('*,*::before,*::after{transition:none!important;animation:none!important}'));
  const originalStyle=style.textContent;style.textContent=originalStyle.replace('animation:none!important','');
  Object.defineProperty(document,'visibilityState',{configurable:true,get:()=> 'hidden'});document.documentElement.dataset.inputMode='pointer';
  try{
    openMemoryMaintenance();await Promise.resolve();
    const sheet=document.querySelector('#memoryModal .modal-sheet');
    qaAssert(getComputedStyle(sheet).opacity==='1'&&!sheet.getAnimations().length,'hidden native handoff must present the final dialog, not freeze at zero opacity');
    qaAssert(document.getElementById('memoryModal').classList.contains('open'),'skipping unavailable motion still opens the confirmation');
  }finally{delete document.visibilityState;style.textContent=originalStyle;closeMemoryMaintenance();}
`);
add('modal-hidden-motion-cancellation',`
  const style=[...document.querySelectorAll('style')].find(node=>node.textContent.includes('*,*::before,*::after{transition:none!important;animation:none!important}'));
  const originalStyle=style.textContent;style.textContent=originalStyle.replace('animation:none!important','');
  let visibility='visible';Object.defineProperty(document,'visibilityState',{configurable:true,get:()=>visibility});document.documentElement.dataset.inputMode='pointer';
  try{
    openMemoryMaintenance();await Promise.resolve();
    const sheet=document.querySelector('#memoryModal .modal-sheet');getComputedStyle(sheet).opacity;
    const animation=sheet.getAnimations()[0];qaAssert(animation,'a visible pointer entry keeps its authored motion');animation.pause();animation.currentTime=40;
    visibility='hidden';document.dispatchEvent(new Event('visibilitychange'));
    qaAssert(!sheet.getAnimations().length&&getComputedStyle(sheet).opacity==='1','hiding a dialog cancels its entrance into the visible final state');
    closeMemoryMaintenance();await Promise.resolve();visibility='visible';openMemoryMaintenance();await Promise.resolve();getComputedStyle(sheet).opacity;
    qaAssert(sheet.getAnimations().length===1,'a later visible entry can animate again without replaying a hidden entrance');
  }finally{delete document.visibilityState;style.textContent=originalStyle;closeMemoryMaintenance();}
`);
for(const theme of ['light','dark'])add('tray-essentials-'+theme,compactTraySetup+`
  document.documentElement.dataset.theme='${theme}';
  qaAssert(tray.querySelectorAll('[data-tray-metric]').length===4,'the compact tray contains only four core metric groups');
  qaAssert(tray.querySelector('[data-tray-metric="cpu"]').textContent.includes('24.0%'),'CPU uses the real sample');
  qaAssert(tray.querySelector('[data-tray-metric="memory"]').textContent.includes('内存压力')&&tray.querySelector('[data-tray-metric="memory"]').textContent.includes('正常'),'native memory pressure is explicit');
  qaAssert(tray.querySelector('[data-tray-metric="disk"]').textContent.includes('128.0 GB'),'disk shows available allocation');
  qaAssert(tray.querySelector('[data-tray-metric="network"]').textContent.includes('1.0 MB/s')&&tray.querySelector('[data-tray-metric="network"]').textContent.includes('128.0 KB/s'),'both network rates have their units');
  qaAssert(tray.querySelector('.tray-battery').textContent.includes('80%'),'battery is a small conditional summary');
  qaAssert(!/最大容量|循环.*次|状态 \d+.*100|已勾选清理量/.test(tray.textContent),'diagnostics and synthetic scores do not crowd the overview');
  const controls=[...tray.querySelectorAll('button')];
  qaAssert(controls.every(button=>{const rect=button.getBoundingClientRect();return rect.width>=24&&rect.height>=24&&rect.left>=0&&rect.right<=innerWidth+1;}),'tools are reachable and fit the popup');
  qaAssert(tray.scrollHeight<=tray.clientHeight+1,'the regular overview fits without clipping controls');
`);
add('tray-desktop-and-unavailable',compactTraySetup+`
  STATE.power={thermal:'nominal',memPressure:'normal'};renderMenuBarTrayContent();
  qaAssert(!tray.querySelector('.tray-battery')&&!tray.textContent.includes('已勾选清理量'),'desktop hardware does not get a filler battery card');
  STATE=structuredClone(DEFAULT_STATE);STATE.hw={};STATE.power={};renderMenuBarTrayContent();
  qaAssert([...tray.querySelectorAll('[data-tray-metric]')].every(metric=>metric.textContent.includes('未知')),'missing readings remain unknown');
  qaAssert(tray.querySelector('.tray-updated').textContent==='等待采样','an empty startup does not claim a live update');
  qaAssert(tray.querySelector('.tray-empty')&&!tray.textContent.includes('0.0%'),'no process sample is distinct from idle utilization');
  qaAssert(!tray.textContent.includes('undefined'),'the compact menu also handles absent CPU');
`);
add('tray-idle-rates-and-pressure',compactTraySetup+`
  const idle=structuredClone(qaTelemetry);idle.cpu=0;idle.net={rxBytesPerSec:0,txBytesPerSec:0};idle.memUsedGb=30;idle.memTotalGb=32;
  onNativeRealTelemetry(idle);
  qaAssert(tray.querySelector('[data-tray-metric="cpu"]').textContent.includes('0.0%'),'measured idle CPU remains zero');
  qaAssert(tray.querySelector('[data-tray-metric="network"]').textContent.split('0.0 B/s').length===3,'measured idle network is not an unsupported sensor');
  qaAssert(tray.querySelector('[data-tray-metric="memory"] .tray-metric-value').textContent==='正常','high memory occupancy does not invent pressure');
  idle.power.memPressure='warn';onNativeRealTelemetry(idle);
  qaAssert(tray.querySelector('[data-tray-metric="memory"] .tray-metric-value').textContent==='偏高','native pressure warnings have priority');
  delete idle.net;onNativeRealTelemetry(idle);
  qaAssert(tray.querySelector('[data-tray-metric="network"]').textContent.includes('本机不提供速率'),'a disappearing network source replaces its old reading');
`);
add('tray-safe-detail-routes',compactTraySetup+`
  __qa.actions=[];tray.querySelector('[data-tray-key="cpu"]').click();
  qaAssert(STATE.trayView==='processes'&&STATE.procSortKey==='cpu'&&!__qa.actions.length,'CPU opens local process tools');
  setTrayView('overview');tray.querySelector('[data-tray-key="memory"]').click();
  qaAssert(STATE.trayView==='processes'&&STATE.procSortKey==='memory_mb'&&!document.getElementById('memoryModal').classList.contains('open')&&!__qa.actions.length,'memory readings open local processes sorted by memory');setTrayView('overview');
  tray.querySelector('[data-tray-key="disk"]').click();qaAssert(STATE.trayView==='overview'&&__qa.actions.length===1&&__qa.actions[0].action==='menubarOpenAnalyze','disk opens main-window analysis without authorizing cleanup');
  setTrayView('overview');
  qaAssert(tray.querySelector('[data-tray-metric="network"]').tagName==='DIV','network rates do not imply a main-window route');
  const routes={main:'menubarShowMain',update:'checkForUpdates',quit:'menubarQuit'};
  for(const [key,action] of Object.entries(routes)){
    __qa.actions=[];tray.querySelector('[data-tray-key="'+key+'"]').click();
    qaAssert(__qa.actions.length===1&&__qa.actions[0].action===action,'each '+key+' tool posts one intended route');
  }
  __qa.actions=[];tray.querySelector('[data-tray-pid="8123"]').click();
  qaAssert(!__qa.actions.length&&STATE.trayProcess.pid===8123&&tray.querySelector('.tray-process-detail'),'a process opens its details locally without sending a command');
  qaAssert(!document.getElementById('confirmModal').classList.contains('open'),'process inspection cannot open a cleanup confirmation');
`);
add('tray-refresh-tool-focus',compactTraySetup+`
  const doctor=tray.querySelector('[data-tray-key="doctor"]');doctor.focus();
  qaAssert(document.activeElement===doctor,'the tool starts with actual keyboard focus');
  const update=structuredClone(qaTelemetry);update.cpu=42;onNativeRealTelemetry(update);
  qaAssert(tray.querySelector('[data-tray-key="doctor"]')===doctor&&document.activeElement===doctor,'sampling preserves the focused tool and its node identity');
  qaAssert(tray.querySelector('[data-tray-metric="cpu"]').textContent.includes('42.0%'),'preserving focus does not freeze readings');
`);
add('tray-refresh-process-identity',compactTraySetup+`
  const process=tray.querySelector('[data-tray-pid="8123"]');process.focus();
  const update=structuredClone(qaTelemetry);update.processes.reverse();update.processes[0].cpu=50;onNativeRealTelemetry(update);
  qaAssert(tray.querySelector('[data-tray-pid="8123"]')===process&&document.activeElement===process,'process reorder keeps the same PID button and focus');
  __qa.actions=[];process.click();qaAssert(!__qa.actions.length&&STATE.trayProcess.pid===8123,'the retained process button cannot act on the new row index');
  update.processes=update.processes.filter(item=>item.pid!==8123);onNativeRealTelemetry(update);
  qaAssert(document.activeElement===tray.querySelector('[data-tray-key="overview-back"]'),'a removed process falls back to overview navigation, not a different PID');
`);
add('tray-preventsleep-native-receipt',compactTraySetup+`
  STATE.caffeinateActive=false;STATE.caffeinatePending=null;renderMenuBarTrayContent();__qa.actions=[];
  tray.querySelector('[data-tray-key="caffeinate"]').click();
  qaAssert(!STATE.caffeinateActive&&STATE.caffeinatePending===true,'a request does not masquerade as native activation');
  qaAssert(tray.querySelector('[data-tray-key="caffeinate"]').disabled&&tray.querySelector('[data-tray-key="caffeinate"]').getAttribute('aria-checked')==='false','pending state stays unchecked and prevents repeated requests');
  toggleCaffeinateState();qaAssert(__qa.actions.length===1,'rapid toggles cannot overlap native requests');
  onNativeCaffeinate({active:false});qaAssert(!STATE.caffeinateActive&&STATE.caffeinatePending===null&&!tray.querySelector('[data-tray-key="caffeinate"]').disabled,'failure keeps the confirmed off state and allows retry');
  toggleCaffeinateState();onNativeCaffeinate({active:true});
  qaAssert(STATE.caffeinateActive&&tray.querySelector('[data-tray-key="caffeinate"]').getAttribute('aria-checked')==='true','only the native receipt turns the switch on');
  onNativeCaffeinate({active:false});qaAssert(!STATE.caffeinateActive&&tray.querySelector('[data-tray-key="caffeinate"]').getAttribute('aria-checked')==='false','automatic native expiry turns the switch off');
  qaAssert(__qa.actions.every(action=>action.action==='toggleCaffeinate'),'switch interaction cannot issue cleanup or process termination');
`);
add('tray-preventsleep-timeout',compactTraySetup+`
  const original=window.setTimeout;let timeout;
  window.setTimeout=(callback,delay,...args)=>{if(delay===15000){timeout=callback;return 0;}return original(callback,delay,...args);};
  try{
    STATE.caffeinateActive=false;STATE.caffeinatePending=null;toggleCaffeinateState();
    qaAssert(typeof timeout==='function','native confirmation has a bounded wait');timeout();
    qaAssert(!STATE.caffeinateActive&&STATE.caffeinatePending===null&&!tray.querySelector('[data-tray-key="caffeinate"]').disabled,'timeout keeps confirmed state and releases the pending control');
  }finally{window.setTimeout=original;clearTimeout(window._caffeinateTimer);}
`);
add('tray-compact-height-scroll',compactTraySetup+`
  const update=structuredClone(qaTelemetry);update.processes.push({pid:8333,name:'Very long application process title for compact layout',cpu:8,memory_mb:2048,path:'/Applications/Third.app'});onNativeRealTelemetry(update);
  tray.scrollTop=tray.scrollHeight;const before=tray.scrollTop;
  const quit=tray.querySelector('[data-tray-key="quit"]');quit.focus({preventScroll:true});
  onNativeRealTelemetry(update);
  qaAssert(Math.abs(tray.scrollTop-before)<2&&document.activeElement===quit,'a shorter popup preserves scrolling and tool focus');
  const bounds=quit.getBoundingClientRect();qaAssert(bounds.top>=0&&bounds.bottom<=innerHeight+1,'footer tools stay reachable inside the smaller height');
`);
const trayHeight=680;
for(const scenario of scenarios.slice(trayScenarioStart))Object.assign(scenario,{width:420,height:trayHeight});
Object.assign(scenarios.at(-1),{width:356,height:480});
for(const scenario of scenarios.slice(trayScenarioStart).filter(item=>item.name.startsWith('memory-')||item.name.startsWith('modal-hidden-')||item.name==='tray-quick-clean-navigation-and-confirmation'))Object.assign(scenario,{width:880,height:620});
const newTrayStart=scenarios.length;
const trayThreeProcesses=compactTraySetup+`
  const sample=structuredClone(qaTelemetry);sample.processes.push({pid:8333,name:'Canvas Renderer',cpu:8,memory_mb:2048,path:'/Applications/Canvas Renderer.app'});onNativeRealTelemetry(sample);
`;
for(const theme of ['light','dark'])add('tray-top-processes-'+theme,trayThreeProcesses+`
  document.documentElement.dataset.theme='${theme}';
  const head=tray.querySelector('.tray-proc-head span');
  qaAssert(head.textContent==='CPU 占用最高的进程'&&!tray.textContent.includes('单核 100%')&&head.title.includes('单核 100%'),'the header is plain and keeps the per-core note as a hint');
  qaAssert(tray.querySelector('.tray-proc-list').getAttribute('aria-label').includes('单核 100%'),'the per-core note is also available to assistive technology');
  const rows=[...tray.querySelectorAll('.tray-proc')];
  qaAssert(rows.length===3&&rows.every(row=>row.querySelector('.tray-proc-chev')),'three processes are listed and each row has a chevron');
  const lastBottom=tray.lastElementChild.getBoundingClientRect().bottom;qaAssert(tray.scrollHeight<=tray.clientHeight+1&&lastBottom<=innerHeight,'three processes fit the shipped popup without scrolling; '+tray.scrollHeight+'/'+tray.clientHeight+' last bottom '+lastBottom);
  qaAssert(rows[0].textContent.includes('384 MiB')&&rows[1].textContent.includes('2.0 GiB')&&rows[2].textContent.includes('128 MiB'),'process memory is labelled MiB, or GiB above 1024');
  switchModule('status');
  openProcDrawer();qaAssert(document.querySelector('#procTbody').textContent.includes('384 MiB')&&!document.querySelector('#procTbody').textContent.includes(' MB'),'the status table uses the same unit label as the tray');closeProcDrawer();
`);
add('tray-memory-legend-swatch',compactTraySetup+`
  STATE.memUsedGb=12;STATE.memTotalGb=32;STATE.memory={appGb:8,wiredGb:3,compressedGb:1,cacheGb:5};renderMenuBarTrayContent();
  const legend=[...tray.querySelectorAll('[data-tray-metric="memory"] .tray-memory-legend')];
  qaAssert(legend.length===4&&legend.every(item=>item.querySelector('i')),'every memory legend entry has a swatch');
  qaAssert(legend.at(-1).textContent==='剩余'&&legend.at(-1).querySelector('i').style.background.includes('--border-strong'),'the remaining swatch uses the empty track colour');
`);
for (const width of [880, 1380]) for (const theme of ['dark', 'light']) {
  add('theme-system-'+theme+'-'+width, `
    const button=document.getElementById('btnTheme');
    for(let attempts=0;button.textContent!==t('跟随系统')&&attempts<3;attempts++)button.click();
    const moduleContent=document.getElementById('moduleStage').firstElementChild;
    __qa.actions=[];
    const appearance=async theme=>{webkit.messageHandlers.moleNative.postMessage({action:'qaSetAppearance',theme});await new Promise(resolve=>setTimeout(resolve,200));};
    await appearance('${theme === 'dark' ? 'light' : 'dark'}');
    await appearance('${theme}');
    qaAssert(matchMedia('(prefers-color-scheme: dark)').matches===${theme === 'dark'},'WebKit inherits the test app appearance');
    qaAssert(STATE.theme==='${theme}'&&document.documentElement.dataset.theme==='${theme}','the system appearance updates the rendered page');
    qaAssert(button.textContent===t('跟随系统')&&localStorage.getItem('orbit_theme')===null,'following the system stays selected without saving a resolved colour');
    qaAssert(!__qa.actions.some(action=>action.action==='setTheme'),'appearance changes do not echo to the native bridge');
    button.click();qaAssert(STATE.theme==='light'&&button.textContent===t('浅色模式'),'the first click selects light');
    button.click();qaAssert(STATE.theme==='dark'&&button.textContent===t('深色模式'),'the second click selects dark');
    button.click();qaAssert(STATE.theme==='${theme}'&&button.textContent===t('跟随系统'),'the third click restores the current system appearance');
    qaAssert(document.getElementById('moduleStage').firstElementChild===moduleContent,'appearance changes preserve the current module content');
    qaAssert(__qa.actions.filter(action=>action.action==='setTheme').at(-1).theme==='system','returning to system clears the native override');
    I18N.setLang('${width === 880 ? 'en' : 'zh'}',false);
    qaAssert(button.textContent===t('跟随系统')&&button.title===t('切换外观：跟随系统、浅色、深色'),'the current mode and tooltip follow the language');
    qaAssert(getComputedStyle(document.body).backgroundColor==='${theme === 'dark' ? 'rgb(17, 17, 16)' : 'rgb(250, 248, 244)'}','the rendered background matches the effective theme');
  `);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
}
add('theme-manual-overrides-system', `
  const button=document.getElementById('btnTheme');
  for(let attempts=0;button.textContent!==t('跟随系统')&&attempts<3;attempts++)button.click();
  button.click();
  webkit.messageHandlers.moleNative.postMessage({action:'qaSetAppearance',theme:'dark'});
  await new Promise(resolve=>setTimeout(resolve,200));
  onNativeTheme('dark');
  qaAssert(STATE.theme==='light'&&document.documentElement.dataset.theme==='light','an explicit light choice survives real WebKit and native appearance changes');
  button.click();
  webkit.messageHandlers.moleNative.postMessage({action:'qaSetAppearance',theme:'light'});
  await new Promise(resolve=>setTimeout(resolve,200));
  onNativeTheme('light');
  qaAssert(STATE.theme==='dark'&&document.documentElement.dataset.theme==='dark','an explicit dark choice survives real WebKit and native appearance changes');
  button.click();
  qaAssert(STATE.theme==='light'&&localStorage.getItem('orbit_theme')===null,'returning to system immediately restores the inherited appearance');
`);
add('tray-follows-app-theme',compactTraySetup+`
  const original={theme:document.documentElement.dataset.theme,popover:window.isMenuBarPopover,render:window.renderMenuBarTrayContent};
  let renders=0;window.renderMenuBarTrayContent=()=>{renders++;original.render();};
  try{
    window.isMenuBarPopover=true;
    onNativeTheme('dark');
    qaAssert(document.documentElement.dataset.theme==='dark'&&renders===1,'a pushed dark theme restyles and re-renders the popover');
    const dark=getComputedStyle(tray).backgroundColor;
    onNativeTheme('light');
    qaAssert(document.documentElement.dataset.theme==='light'&&renders===2&&getComputedStyle(tray).backgroundColor!==dark,'a pushed light theme follows even after dark');
    onNativeTheme('system');
    qaAssert(document.documentElement.dataset.theme===(matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light'),'system falls back to the media query');
    window.isMenuBarPopover=false;renders=0;onNativeTheme('dark');
    qaAssert(STATE.theme==='dark'&&document.documentElement.dataset.theme==='dark','the main window follows native pushes while system mode is selected');
  }finally{window.renderMenuBarTrayContent=original.render;window.isMenuBarPopover=original.popover;onNativeTheme('system');document.documentElement.dataset.theme=original.theme;}
`);
add('tray-releases-focus-when-hidden',compactTraySetup+`
  const card=tray.querySelector('[data-tray-key="cpu"]');card.focus();
  qaAssert(document.activeElement===card,'the clicked card holds focus');
  window.dispatchEvent(new Event('blur'));
  qaAssert(!tray.contains(document.activeElement),'losing key status releases the highlighted card');
  card.focus();document.body.classList.remove('menubar-mode');window.dispatchEvent(new Event('blur'));
  qaAssert(document.activeElement===card,'the main window keeps focus when it blurs');
  card.blur();document.body.classList.add('menubar-mode');
`);
add('quick-clean-nothing-selected-navigation',`
  onNativeRealScanComplete(structuredClone(qaFixture));
  STATE.cleanGroups.forEach(group=>{group.checked=false;});
  switchModule('status');openQuickClean();
  const toast=document.getElementById('toastBanner');
  qaAssert(STATE.module==='clean'&&!document.getElementById('confirmModal').classList.contains('open'),'quick clean opens the list without a review sheet when nothing is selected');
  qaAssert(toast.style.display!=='block'&&!__qa.actions.some(action=>action.action==='trashRealPaths'),'navigation needs no toast or cleanup authorization');
`);
for(const scenario of scenarios.slice(newTrayStart).filter(item=>item.name.startsWith('tray-')))Object.assign(scenario,{width:420,height:trayHeight});
add('tray-tools-hidden-panels-stay-idle',`
  document.body.classList.remove('menubar-mode');
  const original=buildMenuBarTrayHTML;let builds=0;
  window.buildMenuBarTrayHTML=()=>{builds++;return original();};
  try{
    onNativeRealTelemetry({...structuredClone(qaTelemetry),cpu:37});
    qaAssert(builds===0&&stateCpuPct()===37,'hidden panels skip list construction while live telemetry stays current');
    document.body.classList.add('menubar-mode');renderMenuBarTrayContent();
    qaAssert(builds===1&&document.querySelector('#menubarTrayShell .tray-head'),'opening the tray builds the current local tools');
    document.body.classList.remove('menubar-mode');onNativeRealTelemetry(structuredClone(qaTelemetry));
    qaAssert(builds===1,'closing the tray leaves subsequent telemetry idle');
  }finally{window.buildMenuBarTrayHTML=original;document.body.classList.remove('menubar-mode');}
`);
const trayToolsStart=scenarios.length;
for(const theme of ['light','dark'])for(const lang of ['zh','en'])for(const view of ['overview','processes'])add('tray-tools-'+view+'-'+theme+'-'+lang,compactTraySetup+`
  document.documentElement.dataset.theme='${theme}';
  const sample=structuredClone(qaTelemetry);
  sample.processes=Array.from({length:32},(_,i)=>({pid:9000+i,name:i===0?'A long background worker process name that must truncate safely':'Background Worker '+i,cpu:50-i,memory_mb:2048-i*32,path:'/Applications/Canvas.app/Contents/Frameworks/Helpers/Worker '+i}));
  onNativeRealTelemetry(sample);setTrayView('${view}');
  ${view==='processes'?'selectTrayProcess(9000);':''}
  ${lang==='en'?"qaEnglishFixture();I18N.setLang('en',false);renderMenuBarTrayContent();":''}
  await qaSettle();
  qaAssert(!tray.querySelector('[role="tablist"],.tray-tabs,.tray-clean-view')&&tray.querySelector('[data-tray-key="clean-open"]'),'the panel has no top tabs or cleanup subview and keeps a bottom cleanup action');
  qaAssert(tray.querySelectorAll('.tray-footer button').length===3&&tray.querySelector('.tray-head [data-tray-key="update"]'),'updates live at the top right and the footer contains three actions');
  const buttons=[...tray.querySelectorAll('button')];
  qaAssert(buttons.every(button=>{const rect=button.getBoundingClientRect();return rect.width>=24&&rect.height>=24&&rect.left>=0&&rect.right<=innerWidth+1;}),'all menu actions meet their minimum target size and fit');
  ${view==='processes'?"qaAssert(getComputedStyle(tray.querySelector('.btn-kill')).opacity==='1','the local termination action stays visible without hovering a table row');":''}
  qaAssert(tray.scrollHeight<=tray.clientHeight+1,'the shipped panel keeps its actions visible without outer scrolling');
  ${view==='overview'?`const list=tray.querySelector('.tray-scroll-list'),bounds=list.getBoundingClientRect(),actions=tray.querySelector('.tray-actions').getBoundingClientRect(),clean=tray.querySelector('[data-tray-key="clean-open"]').getBoundingClientRect(),footer=tray.querySelector('.tray-footer').getBoundingClientRect();
  const visible=[...list.querySelectorAll('.tray-proc')].filter(row=>{const rect=row.getBoundingClientRect();return rect.top>=bounds.top&&rect.bottom<=bounds.bottom+1;});
  qaAssert(list.querySelectorAll('.tray-proc').length===20&&visible.length>=5,'overview uses the available height to display more than three real processes');
  qaAssert(actions.top-bounds.bottom<=14&&clean.top-actions.bottom<=10&&footer.top-clean.bottom<=10,'processes fill the panel and the bottom actions stay together');`:''}
  ${lang==='en'?"qaAssert(!qaLeaks().length,'menu tools have no untranslated interface text: '+qaLeaks().join(' | '));":''}
  qaAssert(!__qa.actions.some(a=>['menubarOpenStatus','menubarOpenClean','menubarOpenMemory','trashRealPaths','killProcess'].includes(a.action)),'navigation and inspection do not open the main app or execute a command');
  const rgb=value=>value.match(/[0-9.]+/g).map(Number);
  const luminance=values=>values.slice(0,3).map(v=>v/255).map(v=>v<=0.04045?v/12.92:Math.pow((v+0.055)/1.055,2.4)).reduce((sum,v,i)=>sum+v*[0.2126,0.7152,0.0722][i],0);
  tray.querySelectorAll('.tray-list-note,.tray-text-button,.tray-metric-head,.tray-proc-name,.tray-process-path,.tray-metric-value>b').forEach(node=>{
    if(!node.getClientRects().length||node.closest(':disabled'))return;
    const layers=[];for(let parent=node;parent&&parent!==tray;parent=parent.parentElement)layers.unshift(rgb(getComputedStyle(parent).backgroundColor));
    let background=rgb(getComputedStyle(tray).backgroundColor);
    for(const layer of layers){const alpha=layer[3]??1;background=layer.slice(0,3).map((v,i)=>v*alpha+background[i]*(1-alpha));}
    const a=luminance(rgb(getComputedStyle(node).color)),b=luminance(background);
    qaAssert((Math.max(a,b)+0.05)/(Math.min(a,b)+0.05)>=4.5,'menu text meets 4.5 contrast: '+node.className);
  });
`);
add('tray-tools-overview-scroll-and-inspect',compactTraySetup+`
  const sample=structuredClone(qaTelemetry);sample.processes=Array.from({length:32},(_,i)=>({pid:9000+i,name:'Background Worker '+i,cpu:50-i,memory_mb:512-i,path:'/usr/local/bin/worker-'+i}));
  onNativeRealTelemetry(sample);const list=tray.querySelector('.tray-scroll-list');list.scrollTop=list.scrollHeight;const before=list.scrollTop;
  qaAssert(before>0,'overview offers additional processes by scrolling its list');
  onNativeRealTelemetry({...sample,cpu:38});const updated=tray.querySelector('.tray-scroll-list');
  qaAssert(Math.abs(updated.scrollTop-before)<2,'telemetry retains the overview scroll position');
  const last=updated.querySelectorAll('.tray-proc')[19],bounds=updated.getBoundingClientRect(),row=last.getBoundingClientRect();
  qaAssert(row.bottom<=bounds.bottom+1&&row.top>=bounds.top,'the extra process is reachable without scrolling the footer away');
  __qa.actions=[];last.click();
  qaAssert(STATE.trayView==='processes'&&STATE.trayProcess.pid===9019&&tray.querySelector('.tray-process-detail').textContent.includes('/usr/local/bin/worker-19'),'an extra overview row opens its exact local details');
  qaAssert(!__qa.actions.length,'overview inspection never opens the main app or executes a command');
`);
add('tray-tools-search-all-and-sort',compactTraySetup+`
  const sample=structuredClone(qaTelemetry);sample.processes=Array.from({length:350},(_,i)=>({pid:9000+i,name:'Background Worker '+i,cpu:i/10,memory_mb:350-i,path:'/usr/local/bin/worker-'+i}));
  onNativeRealTelemetry(sample);setTrayView('processes');
  qaAssert(tray.querySelectorAll('.tray-proc').length===200&&tray.textContent.includes('200 / 350'),'rendering is bounded and the full match count is visible');
  tray.querySelector('[data-tray-key="sort:memory_mb"]').click();
  qaAssert(tray.querySelector('.tray-proc').dataset.trayPid==='9000','memory sorting uses the sampled RSS');
  const input=tray.querySelector('[data-tray-key="process-search"]');input.focus();input.value='9000';input.setSelectionRange(2,2);input.dispatchEvent(new Event('input',{bubbles:true}));
  qaAssert(tray.querySelectorAll('.tray-proc').length===1&&tray.querySelector('.tray-proc').dataset.trayPid==='9000','search finds a process beyond the first 200 CPU matches');
  onNativeRealTelemetry(sample);
  qaAssert(tray.querySelector('[data-tray-key="process-search"]')===input&&document.activeElement===input&&input.value==='9000'&&input.selectionStart===2,'telemetry preserves the search draft, node, caret and focus');
  setTraySearch('/usr/local/bin/worker-349');qaAssert(tray.querySelectorAll('.tray-proc').length===1&&tray.querySelector('.tray-proc').dataset.trayPid==='9349','executable paths are searchable');
  setTraySearch('not-present');qaAssert(tray.querySelector('.tray-empty').textContent.includes('没有匹配'),'no matches have an honest empty state');
  qaAssert(!__qa.actions.length,'search and sorting never send a native command');
`);
add('tray-sort-retains-draft-selection-and-focus',trayThreeProcesses+`
  setTrayView('processes');setTraySearch('Canvas');selectTrayProcess(8123);
  const search=tray.querySelector('[data-tray-key="process-search"]');search.focus();search.setSelectionRange(2,2);
  const before={render:window.renderModule,toast:window.showToast};let renders=0,toasts=0;
  window.renderModule=()=>{renders++;before.render();};window.showToast=()=>{toasts++;};
  try{
    sortProcessesBy('memory_mb');
    qaAssert(tray.querySelector('.tray-proc').dataset.trayPid==='8333','memory header sorts the same process list');
    qaAssert(STATE.traySearch==='Canvas'&&STATE.trayProcess.pid===8123&&tray.querySelector('.tray-process-detail'),'sorting retains the filter and inspected process');
    qaAssert(tray.querySelector('[data-tray-key="process-search"]')===search&&document.activeElement===search&&search.selectionStart===2,'sorting retains the search node, caret and focus');
    const header=tray.querySelector('[data-tray-key="sort:cpu"]');header.focus();header.click();
    qaAssert(tray.querySelector('[data-tray-key="sort:cpu"]')===header&&document.activeElement===header&&header.getAttribute('aria-pressed')==='true','the clicked sort header retains focus and shows the order');
    sortProcessesBy('cpu');sortProcessesBy('not-a-sort');
    qaAssert(STATE.procSortKey==='cpu'&&!renders&&!toasts&&!__qa.actions.length,'sorting never rebuilds the main module, raises a toast or sends a command');
  }finally{window.renderModule=before.render;window.showToast=before.toast;}
`);
add('tray-clean-entry-stays-bottom-and-preserves-selection',compactTraySetup+`
  STATE.cleanGroups=[{...structuredClone(qaFixture.cleanGroups[0]),tier:'review',sizeGb:90,partial:true,subpaths:[
    {path:'~/Library/Caches/Safe',sizeGb:1,tier:'safe'},
    {path:'~/Library/Caches/Review',sizeGb:2,tier:'review'},
    {path:'~/Library/Caches/Unknown',sizeGb:null,tier:'review',partial:true},
    {path:'~/Library/Caches/Protected',sizeGb:87,tier:'protected'}
  ]}];renderMenuBarTrayContent();
  const selection=JSON.stringify(STATE.cleanGroups),clean=tray.querySelector('[data-tray-key="clean-open"]'),bounds=clean.getBoundingClientRect();
  qaAssert(!tray.querySelector('.tray-clean-view,input[type="checkbox"]')&&!tray.textContent.includes('预览所选'),'menu cleanup has no extra view, selection or preview step');
  qaAssert(bounds.top>=tray.querySelector('.tray-actions').getBoundingClientRect().bottom&&bounds.bottom<=tray.querySelector('.tray-footer').getBoundingClientRect().top&&bounds.width>=tray.clientWidth-32,'cleanup is a full-width action at the bottom');
  __qa.actions=[];tray.querySelector('[data-tray-key="clean-open"]').click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='menubarOpenClean'&&!document.getElementById('confirmModal').classList.contains('open'),'open cleanup is a direct main-window route');
  qaAssert(JSON.stringify(STATE.cleanGroups)===selection,'entry preserves all partial measurements, protected paths and existing choices');
`);
add('tray-tools-process-read-actions',compactTraySetup+`
  const path=${JSON.stringify("/Applications/Canvas & Partner's.app/Contents/MacOS/Canvas")};
  STATE.processes[0].path=path;renderMenuBarTrayContent();selectTrayProcess(8123);__qa.actions=[];
  const detail=tray.querySelector('.tray-process-detail');
  qaAssert(detail.textContent.includes(path)&&detail.textContent.includes('PID 8123'),'PID and exact executable path stay in the panel');
  detail.querySelector('[data-tray-key^="copy:"]').click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='copyText'&&__qa.actions[0].text===path,'copy preserves spaces, quotes and ampersands');
  tray.querySelector('[data-tray-key^="reveal:"]').click();
  qaAssert(__qa.actions[1].action==='revealInFinder'&&__qa.actions[1].path===path,'Finder receives the selected executable');
  tray.querySelector('[data-tray-key^="pin:"]').click();
  qaAssert(STATE.processes.find(p=>p.pid===8123).pinned&&tray.querySelector('[data-tray-key^="pin:"]').getAttribute('aria-pressed')==='true','pinning is available locally');
  qaAssert(!__qa.actions.some(a=>['killProcess','trashRealPaths','menubarOpenStatus'].includes(a.action)),'read controls never terminate or navigate to the main app');
`);
add('tray-tools-quit-confirm-and-receipt',compactTraySetup+`
  selectTrayProcess(8123);__qa.actions=[];const quit=()=>tray.querySelector('[data-pk="8123:kill"]');
  quit().click();qaAssert(!__qa.actions.length&&quit().textContent.includes('确认终止')&&tray.textContent.includes('未保存'),'first click only arms an explicit warned confirmation');
  quit().click();const request=__qa.actions.find(a=>a.action==='killProcess');
  qaAssert(request&&request.pid===8123&&request.path===STATE.trayProcess.path&&quit().disabled,'second click sends one identity-bound request and waits');
  onNativeProcessQuitResult({requestId:'old',pid:8123,ok:true});qaAssert(quit().disabled,'unrelated receipts cannot settle a request');
  onNativeProcessQuitResult({requestId:request.requestId,pid:8123,ok:false,error:'Permission denied'});
  qaAssert(!quit().disabled&&tray.querySelector('.tray-process-detail').textContent.includes('Permission denied'),'a native refusal preserves the process and reports the reason');
  quit().click();quit().click();const second=__qa.actions.filter(a=>a.action==='killProcess').at(-1);
  onNativeProcessQuitResult({requestId:second.requestId,pid:8123,ok:true});
  qaAssert(quit().disabled&&STATE.processes.some(p=>p.pid===8123)&&quit().textContent.includes('已请求终止'),'a SIGTERM receipt never claims the process exited');
`);
add('tray-tools-process-path-unavailable',compactTraySetup+`
  STATE.processes[0].path='Canvas';selectTrayProcess(8123);__qa.actions=[];
  const detail=tray.querySelector('.tray-process-detail');
  qaAssert(detail.textContent.includes('未提供完整可执行路径'),'a command name is not presented as an executable path');
  qaAssert(!detail.querySelector('[data-tray-key^="reveal:"]')&&!detail.querySelector('[data-tray-key^="copy:"]'),'unknown paths cannot open Finder or copy an invented path');
  qaAssert(detail.querySelector('[data-pk="8123:kill"]').disabled,'unverified process identity disables termination');
  armKill(8123);killProcessByPid(8123);
  qaAssert(!__qa.actions.length&&STATE.killArmed===null,'programmatic termination also refuses a command name alone');
`);
add('tray-tools-quit-identity-change',compactTraySetup+`
  selectTrayProcess(8123);__qa.actions=[];const stale=tray.querySelector('[data-pk="8123:kill"]');stale.click();
  const sample=structuredClone(qaTelemetry);sample.processes[0].path='/Applications/Reused.app/Contents/MacOS/Reused';sample.processes[0].name='Reused';onNativeRealTelemetry(sample);
  qaAssert(!tray.querySelector('[onclick*="armKill"]')&&tray.querySelector('.tray-process-detail').textContent.includes('重新选择'),'a reused PID loses its old process actions');
  stale.click();qaAssert(!__qa.actions.some(a=>a.action==='killProcess')&&STATE.killArmed===null,'even a detached stale confirmation cannot terminate the replacement process');
`);
add('tray-tools-quit-hide-and-cancel',compactTraySetup+`
  selectTrayProcess(8123);__qa.actions=[];tray.querySelector('[data-pk="8123:kill"]').click();
  tray.querySelector('[data-tray-key="kill-cancel"]').click();qaAssert(STATE.killArmed===null&&!__qa.actions.length,'Cancel disarms without sending a command');
  tray.querySelector('[data-pk="8123:kill"]').click();window.dispatchEvent(new Event('blur'));
  qaAssert(STATE.killArmed===null&&!STATE.killArmedIdentity&&!tray.querySelector('[data-tray-key="kill-cancel"]'),'hiding the panel clears a pending confirmation');
  STATE.processes[0].name='Finder';selectTrayProcess(8123);
  qaAssert(tray.querySelector('[data-pk="8123:kill"]').disabled,'critical processes remain protected');
`);
add('tray-tools-process-scroll-and-disappearance',compactTraySetup+`
  const sample=structuredClone(qaTelemetry);sample.processes=Array.from({length:80},(_,i)=>({pid:9000+i,name:'Worker '+i,cpu:80-i,memory_mb:i+1,path:'/usr/local/bin/worker-'+i}));onNativeRealTelemetry(sample);setTrayView('processes');
  const list=tray.querySelector('.tray-scroll-list');list.scrollTop=400;const before=list.scrollTop;
  const process=tray.querySelector('[data-tray-pid="9010"]');process.focus({preventScroll:true});sample.processes.reverse();onNativeRealTelemetry(sample);
  qaAssert(document.activeElement===process&&Math.abs(tray.querySelector('.tray-scroll-list').scrollTop-before)<2,'process telemetry preserves nested scrolling and identity-based focus');
  selectTrayProcess(9010);sample.processes=sample.processes.filter(p=>p.pid!==9010);onNativeRealTelemetry(sample);
  qaAssert(tray.querySelector('.tray-process-detail').textContent.includes('重新选择')&&!tray.querySelector('[onclick*="armKill"]'),'a disappeared process keeps an honest explanation rather than another process actions');
`);
add('tray-tools-process-source-states',compactTraySetup+`
  setTrayView('processes');const sampledAt=STATE.processReceivedAt;
  const cached=structuredClone(qaTelemetry);delete cached.processes;onNativeRealTelemetry(cached);
  qaAssert(STATE.processReceivedAt===sampledAt&&tray.querySelectorAll('.tray-proc').length===2,'a metric-only update does not claim a fresh process sample');
  onNativeRealTelemetry({...cached,processes:[]});qaAssert(tray.textContent.includes('本次采样未列出进程'),'a measured empty list is distinct from an unavailable source');
  onNativeRealTelemetry({...cached,processes:null});qaAssert(tray.textContent.includes('尚未收到进程采样')&&!STATE.processReceivedAt,'a missing process source clears stale rows and its timestamp');
`);
add('tray-clean-entry-during-process-inspection',compactTraySetup+`
  STATE.cleanGroups.push({...structuredClone(qaFixture.cleanGroups[0]),id:'protected',name:'Protected Cache',tier:'protected',checked:true});
  selectTrayProcess(8123);__qa.actions=[];
  qaAssert(tray.querySelector('.tray-process-detail')&&tray.querySelector('[data-tray-key="clean-open"]')&&!tray.querySelector('input[type="checkbox"]'),'cleanup stays available while inspecting a process');
  qaAssert(!STATE.cleanGroups.find(g=>g.id==='review').checked,'menu navigation preserves the main selection');
  tray.querySelector('[data-tray-key="clean-open"]').click();await qaSettle();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='menubarOpenClean'&&!tray.inert&&!document.getElementById('confirmModal').classList.contains('open'),'cleanup opens its main page directly without previewing or deleting');
`);
add('tray-clean-entry-during-scan',compactTraySetup+`
  window.isNativeMacApp=true;__qa.actions=[];
  onNativeRealScanStarted();renderMenuBarTrayContent();
  const clean=tray.querySelector('[data-tray-key="clean-open"]');clean.focus();clean.click();
  qaAssert(!clean.disabled&&__qa.actions.length===1&&__qa.actions[0].action==='menubarOpenClean','a running scan keeps the navigation entry available without starting another scan');
  qaAssert(!tray.querySelector('[data-tray-key="scan"]')&&!document.getElementById('confirmModal').classList.contains('open'),'scanning and confirmation stay on the main cleanup page');
`);
add('tray-clean-entry-before-scan-and-after-read-denial',compactTraySetup+`
  STATE=structuredClone(DEFAULT_STATE);STATE.trayView='clean';renderMenuBarTrayContent();__qa.actions=[];
  qaAssert(tray.querySelector('.tray-metrics')&&tray.querySelector('[data-tray-key="clean-open"]')&&!tray.querySelector('input[type="checkbox"]'),'startup and a stale view value still show the overview and cleanup action');
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[],readWarnings:[{path:'~/Library/Caches/Restricted',kind:'permission',reason:'Permission denied',modules:['clean']}]});
  const clean=tray.querySelector('[data-tray-key="clean-open"]');qaAssert(clean&&!clean.disabled,'empty denied scans keep cleanup navigation available');
  clean.click();await qaSettle();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='menubarOpenClean'&&!document.getElementById('confirmModal').classList.contains('open'),'permission recovery is reached through the main cleanup page without executing');
`);
add('tray-tools-memory-passwordless',compactTraySetup+`
  window.isNativeMacApp=true;STATE.cachePurgeAuth={...DEFAULT_STATE.cachePurgeAuth,ready:true,passwordless:true,username:'orbit_test'};STATE.memory={appGb:12,wiredGb:3,compressedGb:1,cacheGb:6.2};renderMenuBarTrayContent();__qa.actions=[];
  const opener=tray.querySelector('[data-tray-key="memory-tools"]');opener.focus();opener.click();opener.click();await qaSettle();
  const request=__qa.actions.find(a=>a.action==='releaseFileCache');
  qaAssert(request?.confirmed&&request.requestId&&request.force===false&&__qa.actions.length===1,'the passwordless action sends one correlated request without bypassing cooldown');
  qaAssert(!tray.inert&&!document.getElementById('memoryModal').classList.contains('open')&&tray.querySelector('[data-tray-key="memory-tools"]').disabled,'authorization requires no intermediate app dialog and pending clicks cannot repeat it');
  onNativeCachePurgeResult({requestId:'old',ok:true});qaAssert(STATE.memoryMaintenance.pending,'a stale result cannot settle the direct action');
  onNativeCachePurgeResult({requestId:request.requestId,ok:true});
  qaAssert(!STATE.memoryMaintenance.pending&&tray.querySelector('.tray-memory-status').textContent.includes('命令已完成')&&!tray.querySelector('[data-tray-key="memory-tools"]').disabled,'a real result appears inline and permits another explicit action');
`);
for(const outcome of ['cancelled','failed','unknown'])add('tray-tools-memory-'+outcome,compactTraySetup+`
  window.isNativeMacApp=true;STATE.cachePurgeAuth={...DEFAULT_STATE.cachePurgeAuth,ready:true,passwordless:true,username:'orbit_test'};STATE.memory={appGb:12,wiredGb:3,compressedGb:1,cacheGb:6.2};renderMenuBarTrayContent();__qa.actions=[];tray.querySelector('[data-tray-key="memory-tools"]').click();
  const request=__qa.actions.find(a=>a.action==='releaseFileCache');
  onNativeCachePurgeResult({requestId:request.requestId,ok:false,cancelled:${outcome==='cancelled'},unknown:${outcome==='unknown'},error:'Permission denied'});
  qaAssert(!STATE.memoryMaintenance.pending&&tray.querySelector('.tray-memory-status').textContent.includes('${outcome==='cancelled'?'已取消':outcome==='unknown'?'状态未知':'Permission denied'}')&&!document.getElementById('memoryModal').classList.contains('open'),'native ${outcome} stays explicit inline without another dialog');
  qaAssert(!tray.querySelector('[data-tray-key="memory-tools"]').disabled,'an unknown outcome offers a read-only status check instead of repeating purge');
`);
add('tray-tools-memory-hidden-receipt',compactTraySetup+`
  window.isNativeMacApp=true;__qa.actions=[];releaseFileCache();const request=__qa.actions.find(a=>a.action==='releaseFileCache');
  Object.defineProperty(document,'visibilityState',{configurable:true,get:()=> 'hidden'});
  try{onNativeCachePurgeResult({requestId:request.requestId,ok:false,cancelled:true});}finally{delete document.visibilityState;}
  renderMenuBarTrayContent();await qaSettle();
  qaAssert(!STATE.memoryMaintenance.pending&&!tray.querySelector('[data-tray-key="memory-tools"]').disabled&&tray.querySelector('.tray-memory-status').textContent.includes('已取消'),'a hidden-panel receipt settles the retained operation before reopening');
`);
add('tray-tools-keyboard-search-and-navigation',compactTraySetup+`
  __qa.actions=[];document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'k',metaKey:true,bubbles:true,cancelable:true}));
  qaAssert(STATE.trayView==='processes'&&document.activeElement.dataset.trayKey==='process-search'&&!document.getElementById('cmdPaletteModal').classList.contains('open'),'Command-K focuses local process search');
  const back=tray.querySelector('[data-tray-key="overview-back"]');back.focus();back.click();
  qaAssert(STATE.trayView==='overview'&&tray.querySelector('.tray-metrics')&&document.activeElement.dataset.trayKey==='all-processes','the return action restores the overview and a useful focus target');
  tray.querySelector('[data-tray-key="cpu"]').focus();tray.querySelector('[data-tray-key="cpu"]').click();
  qaAssert(STATE.trayView==='processes'&&document.activeElement.dataset.trayKey==='overview-back','a disappearing metric moves focus to the return action');
  document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'1',metaKey:true,bubbles:true,cancelable:true}));
  qaAssert(STATE.trayView==='overview','Command-1 still returns to overview');
  document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'2',metaKey:true,bubbles:true,cancelable:true}));
  qaAssert(STATE.trayView==='processes'&&!__qa.actions.length,'Command-2 still opens local processes');
  const module=STATE.module;
  document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'3',metaKey:true,bubbles:true,cancelable:true}));
  qaAssert(STATE.trayView==='processes'&&STATE.module===module&&__qa.actions.length===1&&__qa.actions[0].action==='menubarOpenClean','Command-3 uses the same read-only route as the bottom cleanup button');
`);
for(const scenario of scenarios.slice(trayToolsStart))Object.assign(scenario,{width:420,height:trayHeight});
for(const view of ['processes','overview','memory','doctor']){
  const steps={processes:"setTrayView('processes');selectTrayProcess(8123);",overview:"setTrayView('overview');",memory:"window.isNativeMacApp=true;releaseFileCache();",doctor:'openDoctorModal(true);'}[view];
  add('tray-tools-short-'+view,compactTraySetup+steps+`
    await qaSettle();
    const modal=document.querySelector('.modal-backdrop.open');
    if(modal){const bounds=modal.querySelector('.modal-sheet').getBoundingClientRect();qaAssert(bounds.left>=0&&bounds.right<=innerWidth&&bounds.top>=0&&bounds.bottom<=innerHeight,'menu dialog stays inside a small viewport');}
    else{
      tray.scrollTop=tray.scrollHeight;
      const quit=tray.querySelector('[data-tray-key="quit"]').getBoundingClientRect();
      qaAssert(quit.top>=0&&quit.bottom<=innerHeight,'footer actions remain reachable by scrolling');
      const content=tray.querySelector('.tray-process-detail'),tools=tray.querySelector('.tray-actions').getBoundingClientRect();
      if(content){const bounds=content.getBoundingClientRect();qaAssert(bounds.bottom<=tools.top+1&&bounds.top>=0,'process actions stay reachable above the bottom tools without overlap');}
      const clean=tray.querySelector('[data-tray-key="clean-open"]').getBoundingClientRect();qaAssert(clean.top>=0&&clean.bottom<=quit.top,'the cleanup action stays reachable above the footer');
    }
  `);Object.assign(scenarios.at(-1),{width:356,height:480});
}
add('runtime-header-tools-reachable',`
  qaAssert(![...document.querySelectorAll('.header-controls button')].some(button=>button.textContent.includes('权限')||(button.getAttribute('onclick')||'').includes('openRuntimePanel')),'the toolbar has no permission button');
  openRuntimePanel();
  qaAssert(document.getElementById('runtimeModal').classList.contains('open')&&document.getElementById('runtimePanelTitle').textContent==='运行与权限','the app menu item still opens the status view');
  document.body.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}));
  qaAssert(!document.getElementById('runtimeModal').classList.contains('open'),'Escape closes the status view');
  __qa.actions=[];document.querySelector('.header-controls [aria-label="打开菜单栏工具"]').click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='menubarShowTools','the main header opens the real native tray');
`);
Object.assign(scenarios.at(-1),{width:880,height:620});
add('system-scan-native-startup', `
  STATE=structuredClone(DEFAULT_STATE);document.documentElement.dataset.theme='light';switchModule('clean');
  qaAssert(typeof window.onNativeRealScanStarted==='function','automatic native scans publish their running state');
  onNativeRealScanStarted();
  for(const module of ['clean','ai_moon','software','purge']){
    switchModule(module);
    qaAssert(document.getElementById('moduleStage').getAttribute('aria-busy')==='true','native startup marks '+module+' as scanning');
    qaAssert(document.querySelector('#moduleStage .skel-row'),'native startup shows loading rows instead of an empty '+module+' feature');
    qaAssert(document.getElementById('primaryBtnText').textContent==='预览所选'&&document.getElementById('primaryBtnText').closest('button').disabled,'native startup cannot offer a second scan');
    qaAssert(document.getElementById('btnRescanText').closest('button').disabled,'native startup disables repeated refresh requests');
    qaAssert(document.getElementById('scanSourceBadge').textContent==='正在读取本机','native startup names the actual operation');
    if(module==='software'){
      setSoftwarePanelMode('apps');
      qaAssert(document.querySelector('#moduleStage .skel-row'),'installed applications also show a loader before their native result');
      qaAssert(!document.getElementById('moduleStage').textContent.includes('当前没有可显示的应用'),'pending application results cannot claim an empty catalog');
    }
  }
  qaAssert(!__qa.actions.length,'a native scan notification does not request another scan');
  switchModule('clean');
`);
scenarios[scenarios.length-1].width=880;scenarios[scenarios.length-1].height=620;
add('system-scan-long-wait', `
  switchModule('clean');const previous=STATE.cleanGroups;const nativeSetTimeout=window.setTimeout;let slowNotice;
  window.setTimeout=(callback,delay,...args)=>delay===20000?(slowNotice=callback,0):nativeSetTimeout(callback,delay,...args);
  try{
    triggerNativeRescan();
    qaAssert(typeof slowNotice==='function','a long scan has a bounded waiting notice');slowNotice();
    qaAssert(document.getElementById('moduleStage').getAttribute('aria-busy')==='true','20 seconds does not pretend that the native scan stopped');
    qaAssert(document.getElementById('btnRescanText').closest('button').disabled,'a slow scan still blocks duplicate refresh requests');
    qaAssert(!document.getElementById('toastBanner').textContent.includes('重试'),'waiting is not reported as a failed scan');
    qaAssert(!STATE.scanCompleted&&STATE.cleanGroups===previous,'old measurements remain inspectable without authorizing a fresh cleanup');
    openConfirmSheet();qaAssert(!document.getElementById('confirmModal').classList.contains('open'),'a pending scan cannot authorize the previous selection');
    triggerNativeRescan();qaAssert(__qa.actions.filter(action=>action.action==='requestRealSystemScan').length===1,'a slow scan is submitted only once');
    onNativeRealScanComplete(structuredClone(qaFixture));
    qaAssert(STATE.scanCompleted&&!document.getElementById('btnRescanText').closest('button').disabled,'a late native completion ends the wait');
  }finally{window.setTimeout=nativeSetTimeout;}
`);
add('system-scan-invalid-completion', `
  STATE=structuredClone(DEFAULT_STATE);switchModule('clean');triggerNativeRescan();
  for(const payload of [null,undefined]){
    onNativeRealScanComplete(payload);
    qaAssert(document.getElementById('moduleStage').getAttribute('aria-busy')==='true','an empty receipt cannot end a running scan');
    qaAssert(!STATE.scanCompleted&&document.getElementById('btnRescanText').closest('button').disabled,'an empty receipt cannot authorize cleanup or retry');
  }
  onNativeRealScanComplete(structuredClone(qaFixture));
  qaAssert(STATE.scanCompleted&&document.getElementById('moduleStage').getAttribute('aria-busy')==='false','the actual receipt restores the settled state');
`);
add('system-scan-receipt-refresh', `
  switchModule('clean');onNativeRealScanStarted();onNativeRealScanComplete(structuredClone(qaFixture));
  scheduleRefresh(['~/Library/Caches/qa-already-trashed']);onNativeRealScanStarted();
  qaAssert(STATE.scanRunning&&!document.getElementById('primaryBtnText').closest('button').disabled,'the rescan after a Trash receipt keeps the receipt-updated list actionable');
  openConfirmSheet();qaAssert(document.getElementById('confirmModal').classList.contains('open'),'the remaining selection can be previewed while the receipt rescan runs');
  closeConfirmSheet();onNativeRealScanComplete(structuredClone(qaFixture));
  qaAssert(STATE.scanCompleted&&!STATE.scanRunning,'the receipt rescan settles normally');
`);
add('system-scan-queued-native-start', `
  switchModule('clean');qaAssert(typeof window.onNativeRealScanStarted==='function','queued scans have a native start receipt');
  onNativeRealScanStarted();onNativeRealScanComplete(structuredClone(qaFixture));
  qaAssert(STATE.scanCompleted,'the first native scan completes');const previous=STATE.cleanGroups;
  onNativeRealScanStarted();onNativeRealScanStarted();
  qaAssert(!STATE.scanCompleted&&STATE.cleanGroups===previous,'a follow-up scan retains the prior list for inspection');
  qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'a follow-up scan does not authorize stale measurements');
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[]});
  qaAssert(STATE.scanCompleted&&!STATE.cleanGroups.length,'the newest completion remains authoritative, including an empty result');
  qaAssert(document.getElementById('moduleStage').getAttribute('aria-busy')==='false'&&!document.getElementById('btnRescanText').closest('button').disabled,'native completion releases the loading controls');
  qaAssert(!__qa.actions.length,'native queue receipts never submit a redundant scan');
`);
add('uninstaller-default-installed-apps', `
  STATE=structuredClone(DEFAULT_STATE);document.documentElement.dataset.theme='light';
  onNativeRealScanComplete({...structuredClone(qaFixture),orphanLeftoversList:[]});
  document.querySelector('.nav-item[data-mod="software"]').click();
  qaAssert(STATE.softwarePanelMode==='apps','the uninstall entry opens installed applications by default');
  qaAssert(document.querySelectorAll('#moduleStage .list-row').length===qaFixture.appsList.length,'no residuals cannot hide the installed application catalog');
  qaAssert(!document.getElementById('moduleStage').textContent.includes('当前没有残留候选'),'the primary uninstall entry is not an empty residual panel');
  qaAssert(STATE.appsList.every(app=>!app.checked)&&document.getElementById('primaryBtnText').closest('button').disabled,'opening the application catalog never selects an uninstall');
  setSoftwarePanelMode('leftovers');
  qaAssert(document.getElementById('moduleStage').textContent.includes('当前没有残留候选'),'the separate residual panel remains available');
  setSoftwarePanelMode('apps');qaAssert(document.querySelectorAll('#moduleStage .list-row').length===qaFixture.appsList.length,'returning from residuals restores the installed catalog');
  qaAssert(!__qa.actions.length,'switching uninstall panels does not submit file operations or another scan');
`);
scenarios[scenarios.length-1].width=880;scenarios[scenarios.length-1].height=620;
add('uninstaller-missing-panel-mode', `
  delete STATE.softwarePanelMode;switchModule('software');
  qaAssert(document.querySelectorAll('#moduleStage .list-row').length===qaFixture.appsList.length,'a missing panel preference falls back to the installed application catalog');
  qaAssert(document.querySelector('.app-path-entry'),'the fallback inspector matches the installed-app cleanup path');
  qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'a missing preference never selects an application');
`);
for(const panel of ['apps','leftovers']){
  add('uninstaller-start-scan-'+panel, `
    STATE=structuredClone(DEFAULT_STATE);STATE.softwarePanelMode='${panel}';switchModule('software');
    const primary=document.getElementById('primaryBtnText').closest('button');
    qaAssert(!primary.disabled&&document.getElementById('primaryBtnText').textContent==='开始扫描','the first-use ${panel} action clearly offers a scan');
    primary.click();
    qaAssert(__qa.actions.filter(action=>action.action==='requestRealSystemScan').length===1,'the ${panel} first-use action requests one real scan');
    qaAssert(!document.getElementById('confirmModal').classList.contains('open')&&!pendingTrashRequests.size,'first-use scanning never enters an uninstall confirmation');
    qaAssert(primary.disabled&&document.getElementById('moduleStage').getAttribute('aria-busy')==='true','the ${panel} first-use action enters the shared pending state');
    primary.click();qaAssert(__qa.actions.length===1,'repeated ${panel} clicks cannot submit another scan');
    onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[],orphanLeftoversList:[]});
    qaAssert(primary.disabled&&document.getElementById('primaryBtnText').textContent==='预览所选','a completed empty scan cannot authorize uninstall');
    handlePrimaryAction();
    qaAssert(__qa.actions.length===1,'a completed empty catalog is not treated as an unstarted scan');
  `);
}
add('uninstaller-sidebar-unmeasured', `
  STATE=structuredClone(DEFAULT_STATE);switchModule('software');
  qaAssert(document.getElementById('navMetaSoftware').textContent==='待扫描','unmeasured installed applications are not presented as zero');
  onNativeRealScanStarted();
  qaAssert(document.getElementById('navMetaSoftware').textContent==='扫描中','native startup keeps the application count unknown until its result');
  onNativeRealScanComplete(structuredClone(qaFixture));
  qaAssert(document.getElementById('navMetaSoftware').textContent===qaFixture.appsList.length+' 应用','the actual result supplies the installed application count');
`);
add('analyze-folded-single-source', `switchModule('analyze');STATE.analyzeAggregated={count:14,sizeGb:2,items:[{name:'cache-a.bin',path:'~/Library/Caches/cache-a.bin',sizeGb:0.8,fileCount:1,isDir:false},{name:'logs',path:'~/Library/Logs',sizeGb:0.6,fileCount:4,isDir:true}]};renderModule();const folded=STATE.analyzeMapFolded;qaAssert(folded&&folded.count>=14,'folded tile exists');const n=fmtCount(folded.count);const tab=document.querySelector('.insp-tab[data-tab="folded"]');qaAssert(tab.textContent.replace(/\\s/g,'')==='折叠项'+n,'folded tab count is the folded tile count: '+tab.textContent);qaAssert(document.querySelector('.tt-others').dataset.tip.includes(n+' 个小项'),'tile label uses the same count');qaAssert(document.querySelector('.facts-bar').textContent.includes('合并 '+n+' 个小项'),'summary uses the same count');qaAssert(document.querySelectorAll('#analysisOtherHost .analysis-other-row').length===folded.items.length,'folded tab lists exactly the folded items');qaAssert(!document.getElementById('analysisOtherHost').textContent.includes('窄方块'),'no narrow-tile copy remains');qaAssert(document.querySelector('.facts-bar').scrollWidth<=document.querySelector('.facts-bar').clientWidth+1,'summary does not truncate');`);
add('analyze-others-inspector', `switchModule('analyze');STATE.analyzeAggregated={count:14,sizeGb:2,items:[{name:'cache-a.bin',path:'~/Library/Caches/cache-a.bin',sizeGb:0.8,fileCount:1,isDir:false}]};renderModule();const folded=STATE.analyzeMapFolded;document.querySelector('.tt-others').click();const head=document.querySelector('.crumb-sel').textContent;qaAssert(head.includes('其它')&&head.includes(fmtCount(folded.count)+' 个小项')&&head.includes(fmtDiskSizeGb(folded.sizeGb,1)),'inspector header describes the folded group: '+head);qaAssert(STATE.analyzeGroupSel&&document.querySelector('.tt-others').classList.contains('active-tile'),'the others tile is the active selection');qaAssert(document.querySelector('.insp-tab[data-tab="folded"]').classList.contains('active')||document.querySelector('.insp-tab[data-tab="folded"]').getAttribute('aria-selected')==='true','folded tab opens');renderModule();qaAssert(document.querySelector('.crumb-sel').textContent.includes('其它'),'group selection survives a re-render');selectTile(0);qaAssert(!STATE.analyzeGroupSel&&!document.querySelector('.crumb-sel').textContent.includes('折叠项'),'selecting a tile leaves the group');`);
add('ai-age-and-boundary-copy', `const row=structuredClone(qaFixture.aiMoonBands[2]);row.ageText='354–354 天前最后修改';const range=structuredClone(qaFixture.aiMoonBands[1]);range.ageText='3–9 天前最后修改';onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:[row,range]});switchModule('ai_moon');const text=document.getElementById('moduleStage').textContent;qaAssert(text.includes('354 天前最后修改')&&!/354\\s*[–-]\\s*354/.test(text),'equal bounds collapse to one number');qaAssert(text.includes('3–9 天前最后修改'),'real ranges are untouched');const box=document.querySelector('.inspector-box');qaAssert(box.textContent.split('当前启动器指向的版本，保持原状').length-1===1,'the boundary box says the reason once');const head=document.querySelector('.panel-header span:last-child').textContent.trim();qaAssert(document.querySelector('.inspector-content .subpath-right').textContent.trim()===fmtDiskSizeGb(row.subpaths[0].sizeGb),'path rows use the shared size formatter');qaAssert(/(MB|GB|KB| B)$/.test(head),'header keeps its size');`);
add('uninstaller-sort-follows-preset', `const mk=(id,app,cache,config,running)=>({...structuredClone(qaFixture.appsList[0]),id,name:id,appPath:'/Applications/'+id+'.app',running:!!running,appSizeGb:app,leftoverSizeGb:cache+config,cacheSizeGb:cache,configSizeGb:config,checked:false,keepPersonal:true,subpaths:[Object.assign({path:'/Applications/'+id+'.app',kind:'app',sizeGb:app,size:app+' GB',checked:true},running?{tier:'protected',reason:'应用正在运行'}:{}),{path:'~/Library/Caches/'+id,kind:'cache',sizeGb:cache,size:cache+' GB',checked:true},{path:'~/Library/Application Support/'+id,kind:'config',sizeGb:config,size:config+' GB',checked:false}]});onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[mk('A',3,0.1,0),mk('B',1,0.2,4),mk('C',10,0.00008,0,true)]});switchModule('software');setSoftwarePanelMode('apps');const order=()=>STATE.appsList.map(a=>a.id).join();qaAssert(order()==='C,A,B','standard sorts by the displayed removal size: '+order());selectAppRow(STATE.appsList.findIndex(a=>a.id==='B'));setUninstallMode('complete');qaAssert(order()==='C,B,A','complete re-sorts: '+order());qaAssert(STATE.appsList[STATE.selectedAppIdx].id==='B','selection follows the app id');setUninstallMode('cache_only');qaAssert(order()==='B,A,C','cache only re-sorts: '+order());setUninstallMode('standard');const first=document.querySelector('#moduleStage .list-row');qaAssert(first.textContent.includes('退出后可卸载')&&first.textContent.includes('应用 10.00 GB')&&!/(^|\\s)0 B|81\\.9 KB|80 B/.test(first.querySelector('.size-cell').textContent),'a running app is not shown with its leftover size: '+first.querySelector('.size-cell').textContent);`);
add('uninstaller-caption-follows-preset', `onNativeRealScanComplete(structuredClone(qaFixture));switchModule('software');setSoftwarePanelMode('apps');const sub=()=>document.getElementById('heroStatSub').textContent;qaAssert(sub()==='移除应用 · 保留个人配置','standard caption: '+sub());setUninstallMode('cache_only');qaAssert(sub()==='只清理所选缓存，保留应用','cache caption: '+sub());setUninstallMode('complete');qaAssert(sub()==='移除应用及所选数据','complete caption: '+sub());const toast=document.getElementById('toastBanner');toast.style.display='none';setSoftwarePanelMode('leftovers');qaAssert(toast.style.display!=='block','switching tabs does not toast');qaAssert(sub().includes('移入废纸篓'),'leftover caption: '+sub());`);
add('scan-state-single-message', `STATE=structuredClone(DEFAULT_STATE);switchModule('clean');onNativeRealScanStarted();const stage=document.getElementById('moduleStage');qaAssert(document.getElementById('primaryBtnText').textContent==='预览所选'&&document.getElementById('primaryBtnText').closest('button').disabled,'the CTA keeps the module action but is disabled');const refresh=document.getElementById('btnRescanText').closest('button');qaAssert(refresh.disabled&&refresh.classList.contains('busy')&&refresh.getAttribute('aria-busy')==='true','refresh shows a busy state');qaAssert(document.getElementById('navMetaClean').textContent==='扫描中','sidebar says scanning');qaAssert(!/\\(0\\)/.test(stage.textContent),'no zero counts while scanning');const visible=[...document.querySelectorAll('button,.summary-headline,.summary-eyebrow,#moduleStage')].map(e=>e.innerText||'').join('\\n');qaAssert((visible.match(/正在扫描/g)||[]).length===1,'one visible scanning message: '+(visible.match(/正在扫描/g)||[]).length);switchModule('history');qaAssert(document.getElementById('scanSourceBadge').parentElement.hidden,'history has no scan-source kicker');`);
add('purge-rows-use-home-paths', `onNativeRealScanComplete({...structuredClone(qaFixture),purgeItems:[{...structuredClone(qaFixture.purgeItems[0]),project:'/Users/orbit-fixture/Projects/Canvas'}],installerFiles:[{...structuredClone(qaFixture.installerFiles[0]),location:'/Users/orbit-fixture/Downloads'}]});switchModule('purge');const title=document.querySelector('.row-title');qaAssert(title.textContent==='~/Projects/Canvas/node_modules','purge row shows a home-relative path: '+title.textContent);qaAssert(title.querySelector('span').textContent==='node_modules','artifact suffix keeps its own highlight');qaAssert(document.getElementById('moduleStage').textContent.includes('~/Downloads/Canvas Setup.dmg'),'installer row is home-relative');`);
const largeFileScrollSetup=`
  STATE.analyzeLargeFiles=Array.from({length:50},(_,index)=>({id:'large-scroll-'+index,name:'大文件 '+String(index+1).padStart(2,'0')+'.bin',path:'~/Library/ScrollFixture/'+String(index+1).padStart(2,'0')+'.bin',sizeGb:0.25,kind:'文件',protectionReason:'隔离验收保留，不执行移除'}));
  switchModule('analyze');setAnalyzeTab('large');
  const panel=document.querySelector('.analysis-large-files');
  const body=panel.querySelector('.list-body');
`;
for(const width of [1380,1424,880])for(const theme of ['dark','light']){
  add('analyze-large-files-scroll-'+width+'-'+theme,largeFileScrollSetup+`
    document.documentElement.dataset.theme='${theme}';
    qaAssert(body.querySelectorAll('.list-row').length===50,'all measured large files remain available');
    body.scrollTop=body.scrollHeight;
    qaAssert(body.scrollTop>0&&body.clientHeight<body.scrollHeight,'the bottom list scrolls instead of clipping rows inside its panel');
    qaAssert(getComputedStyle(body).overflowY==='auto'&&body.getBoundingClientRect().bottom<=panel.closest('.analysis-inspector').getBoundingClientRect().bottom+1,'the file list has a bounded independent viewport inside the inspector');
    qaAssert(body.getAttribute('role')==='region'&&body.getAttribute('tabindex')==='0'&&body.getAttribute('aria-label').includes('大文件'),'keyboard users can focus the scrollable region');
    const workspace=document.querySelector('.workspace-body');workspace.scrollTop=workspace.scrollHeight;
    const header=panel.querySelector('.insp-note').getBoundingClientRect(),last=body.lastElementChild.getBoundingClientRect(),bounds=body.getBoundingClientRect();
    qaAssert(last.bottom<=bounds.bottom+1&&last.top>=bounds.top-1&&last.bottom<=innerHeight+1,'the fiftieth file is visible after scrolling to the end');
    qaAssert(header.top>=0&&header.bottom<=bounds.top+1,'the count header stays visible while rows scroll');
    {const bar=document.getElementById('basketBar');qaAssert(!bar.getClientRects().length||last.bottom<=bar.getBoundingClientRect().top+1,'the cleanup bar does not cover the last file at the end of scrolling');}
    qaAssert(!__qa.actions.some(action=>['trashRealPaths','executeClean','killProcess'].includes(action.action)),'scrolling never submits cleanup');
    __qa.motionEvidence={rows:50,bodyHeight:body.clientHeight,scrollHeight:body.scrollHeight,scrollTop:body.scrollTop,lastRow:last.top,header:header.top};
  `);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:width===1424?1053:860});
}
add('analyze-large-files-scroll-retained',largeFileScrollSetup+`
  body.scrollTop=360;body.focus({preventScroll:true});
  const before=body.scrollTop;
  renderModule();
  const next=document.querySelector('.analysis-large-files .list-body');
  qaAssert(next&&before>0&&Math.abs(next.scrollTop-before)<1,'same-layer re-render preserves the large-file scroll offset');
  qaAssert(document.activeElement===next,'same-layer refresh preserves focus on the named scroll region');
  document.querySelector('.analysis-sort').click();
  qaAssert(Math.abs(document.querySelector('.analysis-large-files .list-body').scrollTop-before)<1,'changing directory sort does not reset the independent file list');
`);
const runtimePermissionFixture=`
  const permNow=Date.now();
  const permissionStatus={requestId:'',packaged:true,adhoc:false,appPath:'/Applications/orbit.app',executablePath:'/Applications/orbit.app/Contents/MacOS/orbit',identifier:'com.mymoles.mole-studio',version:'0.1.0',menuBarRegistered:true,checkedAt:permNow,readAccess:{passed:false,status:'denied',detail:'未授权：系统拒绝读取受保护数据',checkedAt:permNow,checks:[]}};
  const grantedAccess={passed:true,status:'granted',detail:'已授权',checkedAt:permNow,checks:[]};
  const effectiveRecord={state:'effective',app:'/Applications/Canvas Pro.app',at:permNow-3600000,identity:'x'};
  const deniedRecord={state:'denied',app:'/Applications/Canvas Pro.app',at:permNow-60000,identity:'x'};
  const permRow=key=>document.querySelector('#runtimePanelBody [data-runtime-permission="'+key+'"]');
  const permBtn=action=>document.querySelector('#runtimePanelBody [data-runtime-action="'+action+'"]');
  const sheetText=()=>document.getElementById('runtimePanelBody').textContent;
  const sheetTitle=()=>document.getElementById('runtimePanelTitle').textContent;
  const liveLine=()=>document.querySelector('#runtimePanelBody [data-runtime-live]');
  const probeRequests=()=>__qa.actions.filter(action=>action.action==='requestRuntimeStatus');
  const answer=extra=>{if(!STATE.runtimeRequestId)requestRuntimeCheck();onNativeRuntimeStatus({...permissionStatus,requestId:STATE.runtimeRequestId,...extra});};
  const plain=text=>!/TCC|probe|ad-hoc|adhoc|go run|make run|临时签名|探测/i.test(text);
  const fits=()=>{const sheet=document.querySelector('#runtimeModal .modal-sheet').getBoundingClientRect(),close=document.getElementById('runtimeCloseBtn').getBoundingClientRect();return sheet.left>=0&&sheet.right<=innerWidth&&sheet.top>=0&&sheet.bottom<=innerHeight&&close.bottom<=innerHeight;};
`;
add('runtime-banner-fda-only',`
  ${runtimePermissionFixture}
  const banner=document.getElementById('runtimeBanner');
  qaAssert(banner.hidden,'no banner before the first check');
  answer({});
  qaAssert(!banner.hidden&&banner.textContent.includes('授予完全磁盘访问权限后，orbit 才能扫描到全部缓存。'),'one calm line says what is missing and why');
  qaAssert(banner.querySelectorAll('button').length===1&&banner.querySelector('button').textContent==='去授权'&&banner.querySelector('button').classList.contains('btn-primary'),'the banner has one primary action');
  qaAssert(plain(banner.textContent),'the banner uses plain words');
  answer({packaged:false,readAccess:{passed:null,status:'unknown',detail:''}});
  qaAssert(banner.hidden,'a check that cannot decide does not nag');
  answer({readAccess:grantedAccess});
  qaAssert(banner.hidden,'a granted state shows nothing about permissions');
  onNativeRealScanComplete({...structuredClone(qaFixture),readWarnings:[{path:qaFixture.homePath+'/Library/Mail',reason:'读取被拒绝（permission denied）',kind:'permission'}]});
  qaAssert(banner.hidden,'scan warnings belong to the module footer, not the banner');
  answer({});
  banner.querySelector('button').click();
  qaAssert(document.getElementById('runtimeModal').classList.contains('open')&&sheetTitle()==='授予完全磁盘访问权限','the banner opens the guide');
`);
add('runtime-guide-flow',`
  ${runtimePermissionFixture}
  answer({});document.querySelector('#runtimeBanner button').click();
  const steps=[...document.querySelectorAll('#runtimePanelBody .perm-steps > li')];
  qaAssert(steps.length===2,'the guide has two numbered steps');
  qaAssert(permBtn('open-fda').textContent==='打开系统设置'&&steps[1].textContent.includes('打开 orbit 的开关；列表里没有 orbit 时，点「在访达中显示」把它拖进去'),'the steps say exactly what to do');
  __qa.actions=[];permBtn('open-fda').click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='openPrivacySettings'&&__qa.actions[0].pane==='fullDiskAccess','step 1 opens the Full Disk Access pane');
  __qa.actions=[];permBtn('reveal').click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='revealAppBundle','step 2 reveals the app in Finder');
  qaAssert(liveLine().dataset.state==='waiting'&&liveLine().textContent.trim()==='等待授权…'&&!document.querySelector('[data-runtime-relaunch]'),'the live line waits and offers no relaunch yet');
  qaAssert(plain(sheetText())&&!sheetText().includes('/Applications/orbit.app')&&!document.querySelector('[data-runtime-adhoc]'),'no jargon, no app path, no dev note for a signed build');
  answer({readAccess:grantedAccess});
  qaAssert(liveLine().dataset.state==='relaunch'&&liveLine().textContent.includes('重新打开 orbit 后生效'),'a grant noticed while the guide is open asks for a relaunch');
  __qa.actions=[];document.querySelector('[data-runtime-relaunch] button').click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='relaunchApp','the relaunch button asks the native side to quit and reopen');
  qaAssert(document.getElementById('runtimeBanner').hidden,'the banner is gone once access is granted');
  qaAssert(!__qa.actions.some(action=>['trashRealPaths','killProcess','releaseFileCache'].includes(action.action)),'the guide cannot mutate user resources');
`);
add('runtime-guide-already-granted',`
  ${runtimePermissionFixture}
  answer({readAccess:grantedAccess});openRuntimeSheet('guide');
  qaAssert(liveLine().dataset.state==='granted'&&liveLine().textContent.trim()==='已授权 ✓'&&!document.querySelector('[data-runtime-relaunch]'),'access that was already on needs no relaunch');
`);
add('runtime-status-two-rows',`
  ${runtimePermissionFixture}
  openRuntimePanel();
  qaAssert(permRow('fullDiskAccess').textContent.includes('检查中…'),'before the first answer the row says it is checking');
  answer({appPath:'<img src=x onerror=window.__pwn=1>',executablePath:'<img src=x onerror=window.__pwn=1>'});
  qaAssert(sheetTitle()==='运行与权限','the app menu view keeps its name');
  const rows=[...document.querySelectorAll('#runtimePanelBody .perm-row')];
  qaAssert(rows.length===2&&rows[0].dataset.runtimePermission==='fullDiskAccess'&&rows[1].dataset.runtimePermission==='appManagement','exactly two rows');
  qaAssert(permBtn('fda').textContent==='去开启'&&permRow('appManagement').textContent.includes('卸载应用时才需要'),'denied access offers 去开启 and App Management is marked as uninstall-only');
  qaAssert(!/文件与文件夹|管理员|菜单栏|最近本机扫描|版本/.test(sheetText())&&plain(sheetText()),'nothing else is shown');
  qaAssert(!document.querySelector('#runtimePanelBody img')&&!sheetText().includes('onerror')&&!window.__pwn,'an app path with markup is neither shown nor injected');
  permBtn('fda').click();
  qaAssert(sheetTitle()==='授予完全磁盘访问权限'&&permBtn('open-fda'),'去开启 leads to the guide');
  openRuntimePanel();
  answer({readAccess:grantedAccess,appManagement:effectiveRecord});
  qaAssert(permRow('fullDiskAccess').textContent.includes('已开启 ✓')&&permRow('appManagement').textContent.includes('已生效 ✓')&&!permRow('fullDiskAccess').querySelector('button')&&!permRow('appManagement').querySelector('button'),'granted and effective rows are plain confirmations');
  answer({readAccess:grantedAccess,appManagement:deniedRecord});
  qaAssert(permRow('appManagement').textContent.includes('未生效')&&permBtn('appManagement').textContent==='去开启','a refused removal shows App Management as not working, with the way to turn it on');
  __qa.actions=[];permBtn('appManagement').click();
  qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='openPrivacySettings'&&__qa.actions[0].pane==='appManagement','去开启 opens the App Management pane');
`);
add('runtime-dev-build-note',`
  ${runtimePermissionFixture}
  openRuntimePanel();
  answer({packaged:false,appPath:'/tmp/go-build123/b001/exe/mole-studio',executablePath:'/tmp/go-build123/b001/exe/mole-studio',identifier:'',readAccess:{passed:null,status:'unknown',detail:''}});
  qaAssert(document.querySelector('[data-runtime-gorun]')?.textContent.includes('开发测试版')&&plain(sheetText()),'a raw launch gets one muted dev-build line in plain words');
  qaAssert(document.getElementById('runtimeBanner').hidden,'an undecidable check raises no banner');
  answer({packaged:true,adhoc:true});
  qaAssert(document.querySelector('[data-runtime-adhoc]')?.textContent.includes('不会沿用到这里')&&!document.querySelector('[data-runtime-gorun]'),'a locally signed build explains that the installed app grants do not carry over');
`);
add('runtime-relaunch-after-settings',`
  Object.defineProperty(document,'visibilityState',{configurable:true,get:()=>'visible'});
  ${runtimePermissionFixture}
  answer({});openRuntimeSheet('guide');
  window.dispatchEvent(new Event('focus'));
  answer({});
  qaAssert(!document.querySelector('[data-runtime-relaunch]'),'focus without a Settings visit shows no relaunch');
  openPrivacySettingsForPane('appManagement');window.dispatchEvent(new Event('focus'));
  const amRecheck=probeRequests().at(-1);
  onNativeRuntimeStatus({...permissionStatus,requestId:amRecheck.requestId});
  qaAssert(!document.querySelector('[data-runtime-stale]'),'returning from App Management settings does not trigger stale FDA guidance');
  __qa.actions=[];permBtn('open-fda').click();window.dispatchEvent(new Event('focus'));
  const recheck=probeRequests().at(-1);
  qaAssert(recheck,'returning to the window re-checks immediately');
  onNativeRuntimeStatus({...permissionStatus,requestId:recheck.requestId});
  qaAssert(liveLine().dataset.state==='relaunch'&&liveLine().textContent.includes('重新打开 orbit 后生效'),'back from Settings with the check still negative, the relaunch line appears');
  qaAssert(document.querySelector('[data-runtime-stale]')&&fits(),'stale FDA guidance renders and fits inside the runtime sheet');
  delete document.visibilityState;
`);
add('runtime-poll-while-open',`
  ${runtimePermissionFixture}
  openRuntimeSheet('guide');const first=probeRequests();qaAssert(first.length===1,'opening checks once');
  onNativeRuntimeStatus({...permissionStatus,requestId:first[0].requestId});
  await new Promise(r=>setTimeout(r,2300));
  qaAssert(probeRequests().length===2&&probeRequests().every(request=>request.checkFolders===false),'an open sheet re-checks every two seconds without reading user folders');
  closeRuntimePanel();const after=probeRequests().length;
  await new Promise(r=>setTimeout(r,2300));
  qaAssert(probeRequests().length===after,'closing the sheet stops the polling');
`);
add('runtime-late-receipt-ignored',`
  ${runtimePermissionFixture}
  openRuntimePanel();
  const first=probeRequests().at(-1);STATE.runtimeRequestId='';requestRuntimeCheck();const second=probeRequests().at(-1);
  onNativeRuntimeStatus({...permissionStatus,requestId:first.requestId,readAccess:grantedAccess});
  qaAssert(STATE.runtimeStatus===null,'a stale receipt cannot replace the newer request');
  onNativeRuntimeStatus({...permissionStatus,requestId:second.requestId});
  qaAssert(!document.getElementById('runtimeBanner').hidden,'only the current receipt decides the state');
`);
add('runtime-poll-keeps-focus',`
  ${runtimePermissionFixture}
  answer({});openRuntimeSheet('guide');
  const open=permBtn('open-fda');open.focus();
  answer({});
  qaAssert(permBtn('open-fda')===open&&document.activeElement===open,'an unchanged poll result does not rebuild the sheet or move focus');
  answer({readAccess:grantedAccess});
  qaAssert(document.querySelector('#runtimeModal').contains(document.activeElement),'when the sheet changes, focus stays inside it');
`);
for(const width of [1380,880])for(const theme of ['dark','light']){
  add('runtime-guide-'+width+'-'+theme,`
    document.documentElement.dataset.theme='${theme}';${runtimePermissionFixture}
    answer({adhoc:true});openRuntimeSheet('guide');
    qaAssert(liveLine().dataset.state==='waiting'&&document.querySelector('[data-runtime-adhoc]'),'the guide waits and carries the dev-build line');
    qaAssert(fits(),'the guide fits the window with Close visible');
  `);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
  add('runtime-status-'+width+'-'+theme,`
    document.documentElement.dataset.theme='${theme}';${runtimePermissionFixture}
    answer({appManagement:deniedRecord});openRuntimePanel();
    qaAssert(permBtn('fda')&&permBtn('appManagement'),'both rows offer their way to turn it on');
    qaAssert(fits(),'the status view fits the window with Close visible');
  `);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
}
for(const theme of ['dark','light'])add('runtime-admin-app-inspector-'+theme,`
  document.documentElement.dataset.theme='${theme}';switchModule('software');
  const reason='这个应用由 App Store 或安装器以管理员身份安装，移动需要管理员密码；orbit 不申请管理员权限。可在访达中把它拖到废纸篓（会要求输入密码），或在启动台中删除。';
  const app=STATE.appsList[0];app.needsAdmin=true;app.subpaths[0]={...app.subpaths[0],tier:'protected',checked:false,reason};selectAppRow(0);renderModule();
  qaAssert([...document.querySelectorAll('#moduleStage .list-row')].some(row=>row.textContent.includes('需管理员')),'the uninstall list marks apps that need an administrator');
  qaAssert(document.getElementById('moduleStage').textContent.includes('orbit 不申请管理员权限'),'the inspector gives the plain reason');
  qaAssert([...document.querySelectorAll('#moduleStage button')].some(button=>button.textContent.includes('在访达中显示')),'the inspector can reveal the bundle in Finder');
  qaAssert(!selectedSubpaths(app,'standard').some(sp=>sp.kind==='app'),'a root-owned bundle is never queued for removal');
`);
add('clean-coverage-not-selection',`
  const rows=${JSON.stringify([group('known-safe','闲置缓存','~/Library/Caches/Idle',2),group('known-review','需检查缓存','~/.cache/uv',4,'review'),group('known-kept','运行中缓存','~/Library/Caches/Active',4,'protected')])};
  rows.forEach(row=>{row.checked=false;row.subpaths.forEach(path=>{path.checked=false;});});
  rows[1].subpaths=[{path:'~/.cache/uv/ready',sizeGb:3,size:'3 GB',tier:'review',checked:false},{path:'~/.cache/uv/incomplete',sizeGb:1,size:'1 GB',tier:'protected',partial:true,checked:false}];rows[1].partial=true;
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:rows,cleanExcludedRoots:[],readWarnings:[]});switchModule('clean');
  const summary=document.querySelector('.clean-scan-coverage');
  qaAssert(summary&&summary.querySelector('[data-clean-measured]').textContent.includes('10.00 GB'),'cleanup reports measured space independently of the zero selected amount');
  qaAssert(summary.querySelector('[data-clean-reviewable]').textContent.includes('5.00 GB')&&summary.querySelector('[data-clean-retained]').textContent.includes('5.00 GB'),'complete reviewable paths remain separate from protected or incomplete measurements');
  qaAssert(document.getElementById('heroStatValue').textContent==='0 B'&&document.getElementById('primaryBtnText').closest('button').disabled,'showing reviewable space never silently selects paths');
  qaAssert(!__qa.actions.some(action=>['trashRealPaths','addWhitelist','removeWhitelist'].includes(action.action)),'coverage information cannot change cleanup permissions');
`);
add('clean-excluded-roots-empty',`
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[],readWarnings:[],cleanExcludedRoots:[{path:'~/Library/Caches',name:'用户缓存与诊断日志',reason:'白名单排除：~/Library/Caches'},{path:'~/Library/Logs',name:'用户缓存与诊断日志',reason:'白名单排除：~/Library/Logs'}]});switchModule('clean');
  const detail=document.querySelector('.clean-exclusions');
  qaAssert(detail&&detail.querySelector('summary').textContent.includes('2 个')&&detail.textContent.includes('体积未测量'),'excluded known roots are disclosed without assigning zero bytes');
  qaAssert(document.querySelector('.empty-title').textContent.includes('排除')&&document.getElementById('heroHeadline').textContent.includes('排除'),'an excluded scan scope is not mistaken for a clean disk or an unstarted scan');
  qaAssert(!detail.querySelector('input')&&document.getElementById('primaryBtnText').closest('button').disabled,'excluded roots can never enter the selection list');
  __qa.actions=[];detail.querySelector('[data-clean-whitelist]').click();
  qaAssert(STATE.module==='history'&&!__qa.actions.some(action=>['addWhitelist','removeWhitelist','trashRealPaths','requestRealSystemScan'].includes(action.action)),'the whitelist entrance reviews existing rules rather than disabling them');
`);
for(const theme of ['dark','light']){
  add('clean-exclusions-long-'+theme,`
    document.documentElement.dataset.theme='${theme}';
    const roots=Array.from({length:30},(_,index)=>({path:'~/Library/Caches/Excluded-'+index+'-'+('LongName'.repeat(12)),name:'受保护缓存',reason:'白名单排除：<img src=x onerror="window.__cleanScopeInjected=true">'+('读取边界保持原状。'.repeat(10))}));
    onNativeRealScanComplete({...structuredClone(qaFixture),cleanExcludedRoots:[null,{path:3},...roots],readWarnings:[]});switchModule('clean');
    const detail=document.querySelector('.clean-exclusions');
    qaAssert(detail,'the cleanup scope disclosure is rendered');detail.open=true;await new Promise(resolve=>setTimeout(resolve,30));
    const body=detail.querySelector('.permission-group-list');body.scrollTop=body.scrollHeight;
    qaAssert(body.scrollTop>0&&getComputedStyle(body).overflowY==='auto','many excluded roots remain reachable inside a bounded scroll region');
    qaAssert(body.querySelectorAll('.permission-group-row').length===30&&!detail.querySelector('img')&&!window.__cleanScopeInjected,'invalid roots are discarded and native reasons remain escaped text');
    for(const label of body.querySelectorAll('b,small'))qaAssert(label.scrollWidth<=label.clientWidth+1&&getComputedStyle(label).overflowWrap==='anywhere','long excluded paths and causes wrap instead of overflowing');
    const last=body.lastElementChild.querySelector('button');window.isNativeMacApp=true;__qa.actions=[];last.click();
    qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='revealInFinder'&&__qa.actions[0].path.includes('Excluded-29'),'the path action keeps the exact excluded directory, not its parent');
  `);
  Object.assign(scenarios.at(-1),{width:880,height:620});
}
add('clean-exclusions-refresh',`
  const payload={...structuredClone(qaFixture),cleanExcludedRoots:[{path:'~/Library/Caches',name:'缓存',reason:'白名单排除'}],readWarnings:[]};
  onNativeRealScanComplete(payload);switchModule('clean');
  const detail=document.querySelector('.clean-exclusions');qaAssert(detail,'excluded scope is visible before refresh');detail.open=true;await new Promise(resolve=>setTimeout(resolve,30));
  const summary=detail.querySelector('summary');summary.focus({preventScroll:true});renderModule();
  qaAssert(document.querySelector('.clean-exclusions').open&&document.activeElement.matches('.clean-exclusions > summary'),'same-module updates preserve scope disclosure and keyboard focus');
  onNativeRealScanComplete({...payload,cleanExcludedRoots:undefined});
  qaAssert(!document.querySelector('.clean-exclusions')&&STATE.cleanExcludedRoots.length===0,'a new receipt without excluded-root evidence does not retain stale scope exclusions');
`);
const agentDataFixture=[
  {...group('claude-code-cache','Claude Desktop · 可重建缓存','~/Library/Application Support/Claude/Code Cache',1,'review'),tool:'Claude Desktop',band:'可重建缓存'},
  {...group('copilot-diagnostics','GitHub Copilot CLI · 诊断日志','~/.copilot/logs',2,'review'),tool:'GitHub Copilot CLI',band:'诊断日志',impact:'保留最近 30 天、最新一份和仍被打开的日志；移除后无法用于历史排障。',subpaths:[{path:'~/.copilot/logs/process-old.log',sizeGb:1,size:'1 GB',tier:'review',checked:false,isDir:false},{path:'~/.copilot/logs/process-current.log',sizeGb:1,size:'1 GB',tier:'protected',checked:false,isDir:false,reason:'最新诊断日志保持原状'}]},
  {...group('gemini-data','Gemini CLI · 会话资料','~/.gemini/tmp',3,'protected'),tool:'Gemini CLI',band:'会话与配置（仅检查）',safetyReason:'会话与凭据保持原状'}
];
for(const theme of ['dark','light']){
  add('ai-agent-data-overview-'+theme,`
    document.documentElement.dataset.theme='${theme}';onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)}});switchModule('ai_moon');
    const summary=document.querySelector('.ai-scan-coverage');
    qaAssert(summary&&summary.querySelector('[data-ai-tools]').textContent.includes('3'),'AI cleanup shows its detected tool coverage rather than a generic cache group');
    qaAssert(summary.querySelector('[data-ai-reviewable]').textContent.includes('2.00 GB')&&summary.querySelector('[data-ai-retained]').textContent.includes('4.00 GB'),'rebuildable and diagnostic data stay separate from retained resources');
    qaAssert(document.getElementById('heroStatValue').textContent==='0 B'&&document.getElementById('primaryBtnText').closest('button').disabled,'new AI data categories remain unchecked until explicit selection');
    const filter=document.querySelector('.ai-tool-filter select');
    qaAssert(filter&&filter.getAttribute('aria-label')&&filter.options.length===4,'tool selection has a native accessible control and only detected tools');
    qaAssert(document.getElementById('heroDesc').textContent.includes('不是 CLI')&&!document.getElementById('heroDesc').textContent.includes('删除会话'),'the page does not overpromise deleting protected histories');
  `);
  Object.assign(scenarios.at(-1),{width:880,height:620});
}
add('ai-agent-tool-filter-and-log-preview',`
  onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)}});switchModule('ai_moon');
  const filter=document.querySelector('.ai-tool-filter select');qaAssert(filter,'AI tools have an explicit filter');filter.value='GitHub Copilot CLI';filter.dispatchEvent(new Event('change',{bubbles:true}));
  qaAssert(STATE.aiToolFilter==='GitHub Copilot CLI'&&document.querySelectorAll('#moduleStage .list-row').length===1,'the selected tool scopes both its rows and inspector');
  const inspector=document.querySelector('.inspector-content');
  qaAssert(inspector.textContent.includes('30 天')&&inspector.textContent.includes('process-current.log')&&inspector.querySelectorAll('input').length===1,'diagnostic retention is inspectable and current logs have no removal control');
  toggleMoonCheck(1);openConfirmSheet();
  qaAssert(confirmedClean.entries.length===1&&confirmedClean.entries[0].paths.length===1&&confirmedClean.entries[0].paths[0].endsWith('/process-old.log'),'selecting diagnostic cleanup freezes only the old closed file, never its directory');
  qaAssert(!pendingTrashRequests.size,'viewing the data preview never executes real cleanup');closeConfirmSheet();
  const retained=document.querySelector('.ai-tool-filter select');retained.value='Gemini CLI';retained.dispatchEvent(new Event('change',{bubbles:true}));
  qaAssert(!document.querySelector('.inspector-content input')&&document.querySelector('.inspector-content').textContent.includes('会话与凭据'),'retained session data has no removal checkbox');
`);
add('ai-agent-tool-filter-receipt-and-focus',`
  const payload={...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)}};
  onNativeRealScanComplete(payload);switchModule('ai_moon');const select=document.querySelector('.ai-tool-filter select');qaAssert(select,'tool filter exists before the native refresh');
  select.value='Claude Desktop';select.dispatchEvent(new Event('change',{bubbles:true}));
  document.querySelector('.ai-tool-filter select').focus({preventScroll:true});renderModule();
  qaAssert(document.activeElement.matches('.ai-tool-filter select')&&document.activeElement.value==='Claude Desktop','same-module rendering preserves native filter focus and its current tool');
  onNativeRealScanComplete({...payload,aiMoonBands:payload.aiMoonBands.filter(item=>item.tool!=='Claude Desktop')});
  qaAssert(STATE.aiToolFilter==='all'&&document.querySelectorAll('#moduleStage .list-row').length===2,'a receipt removing a tool resets only its obsolete filter rather than hiding all results');
`);
const tierSummaryLayoutCheck = `
  const summary=document.querySelector('.tier-summary'),summaryRect=summary.getBoundingClientRect();
  for(const child of summary.children){
    const rect=child.getBoundingClientRect();
    qaAssert(rect.top>=summaryRect.top-1&&rect.bottom<=summaryRect.bottom+1,'the tier summary contains every wrapped chip and button');
  }
  const following=summary.nextElementSibling;
  if(following?.getClientRects().length)qaAssert(summaryRect.bottom<=following.getBoundingClientRect().top+1,'the tier summary reserves its full height before the next section');
  for(const coverage of document.querySelectorAll('.ai-scan-coverage,.clean-scan-coverage')){
    for(const source of [summary,summary.querySelector('.tier-select')])for(const target of [coverage,...coverage.querySelectorAll('*')]){
      const a=source.getBoundingClientRect(),b=target.getBoundingClientRect();
      qaAssert(a.right<=b.left+1||b.right<=a.left+1||a.bottom<=b.top+1||b.bottom<=a.top+1,'the tier summary and its button never overlap coverage or its children');
    }
  }
`;
for(const width of [880,1060])for(const theme of ['dark','light'])for(const lang of ['zh','en']){
  add('ai-session-retention-'+width+'-'+theme+'-'+lang,`
    document.documentElement.dataset.theme='${theme}';
    const payload={...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)},aiSessionRetentionDays:90};
    onNativeRealScanComplete(payload);switchModule('ai_moon');
    const tools=document.querySelector('.ai-tool-filter select');tools.focus();tools.value='Claude Desktop';tools.dispatchEvent(new Event('change',{bubbles:true}));
    qaAssert(document.activeElement.matches('.ai-tool-filter select')&&document.activeElement.value==='Claude Desktop','tool focus survives filtering with the retention control present');
    ${lang==='en'?'await qaEn("AI session retention",async()=>{});':''}
    const retention=document.querySelector('.ai-session-retention select');
    qaAssert(retention.value==='90'&&[...retention.options].map(option=>option.value).join(',')==='14,30,90','retention defaults to 90 and offers exactly the native supported periods');
    qaAssert(retention.getAttribute('aria-label')===t('AI 会话保留期')&&retention.getAttribute('aria-describedby')==='aiRetentionNote','retention has an accessible label and safety explanation');
    qaAssert(document.getElementById('aiRetentionNote').textContent===t('仅影响过期会话；每个项目仍保留最新 5 个，移入废纸篓可还原。'),'retention copy explains scope, newest-five protection and restoration');
    __qa.actions=[];
    for(const days of [14,30,90]){
      const select=document.querySelector('.ai-session-retention select');select.focus();select.value=String(days);select.dispatchEvent(new Event('change',{bubbles:true}));
      const action=__qa.actions.at(-1);
      qaAssert(action.action==='setAISessionRetention'&&action.days===days&&STATE.aiSessionRetentionDays===days,'a retention change sends the validated native action');
      qaAssert(document.activeElement.matches('.ai-session-retention select')&&document.activeElement.value===String(days),'retention focus survives its own rerender');
      qaAssert(STATE.aiToolFilter==='Claude Desktop'&&document.querySelector('.ai-tool-filter select').value==='Claude Desktop','retention does not reset the selected tool');
      qaAssert(document.getElementById('toastBanner').textContent.includes(t('正在按 {days} 天会话保留期重新扫描…',{days})),'the rescan notice follows the selected period and language');
    }
    qaAssert(__qa.actions.length===3&&STATE.aiMoonBands.every(row=>!row.checked),'retention changes never select cleanup candidates');
    onNativeRealScanComplete({...payload,aiSessionRetentionDays:14});
    qaAssert(document.activeElement.matches('.ai-session-retention select')&&document.activeElement.value==='14','native scan receipts update retention and preserve focus');
    onNativeRealScanComplete({...payload,aiSessionRetentionDays:7});
    qaAssert(STATE.aiSessionRetentionDays===14&&document.querySelector('.ai-session-retention select').value==='14','invalid native retention leaves the current period intact');
    document.querySelector('.ai-tool-filter select').focus();renderModule();
    qaAssert(document.activeElement.matches('.ai-tool-filter select')&&document.activeElement.value==='Claude Desktop','native tool focus remains independently restorable');
    for(const element of document.querySelectorAll('.ai-filter-controls,.ai-filter-controls label,.ai-filter-controls select,#aiRetentionNote')){
      const rect=element.getBoundingClientRect();qaAssert(rect.left>=0&&rect.right<=innerWidth+1&&element.scrollWidth<=element.clientWidth+1,'retention and tool controls fit the narrow layout');
    }
    ${lang==='en'?'await qaEn("AI session retention after scans",async()=>{});':''}
    ${tierSummaryLayoutCheck}
  `);Object.assign(scenarios.at(-1),{width,height:620});
}
add('ai-agent-excluded-only-tool',`
  onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:[],readWarnings:[],aiExcludedRoots:[{tool:'Claude Desktop',path:'~/Library/Application Support/Claude/Code Cache',reason:'白名单排除：~/Library/Application Support'}]});switchModule('ai_moon');
  const summary=document.querySelector('.ai-scan-coverage'),filter=document.querySelector('.ai-tool-filter select');
  qaAssert(summary.querySelector('[data-ai-tools]').textContent.includes('1')&&filter.options.length===2,'an excluded but recognized cache still counts as a detected tool');
  filter.value='Claude Desktop';filter.dispatchEvent(new Event('change',{bubbles:true}));
  qaAssert(STATE.aiToolFilter==='Claude Desktop'&&document.querySelector('.ai-exclusions').textContent.includes('体积未测量'),'the excluded tool remains filterable without inventing cleanup bytes');
  qaAssert(document.getElementById('heroHeadline').textContent.includes('排除')&&document.querySelector('.empty-title').textContent.includes('排除'),'an excluded AI tool is not reported as an absent tool or a cleaned disk');
  qaAssert(!document.querySelector('#moduleStage input')&&document.getElementById('primaryBtnText').closest('button').disabled,'a detected excluded tool never becomes a selectable cache');
`);
const expiredSessionFixture=[
  {...group('codex-expired-2025-09','Codex · 过期会话 · 2025-09','~/.codex/sessions/2025/09/26',0.5,'review'),tool:'Codex',band:'过期会话',ageText:'402–407 天前最后修改',impact:'这些是超过 90 天未修改的 Codex 对话历史，不能重建；会移入废纸篓，可在“历史”中还原。',checked:false,subpaths:[{path:'~/.codex/sessions/2025/09/26/rollout-a.jsonl',sizeGb:0.2,size:'0.20 GB',tier:'review',checked:false,isDir:false},{path:'~/.codex/sessions/2025/09/26/rollout-b.jsonl',sizeGb:0.3,size:'0.30 GB',tier:'review',checked:false,isDir:false}]},
  {...group('copilot-expired-logs','GitHub Copilot CLI · 诊断日志','~/.copilot/logs',0.1,'review'),tool:'GitHub Copilot CLI',band:'诊断日志',uninstalled:true,checked:false,subpaths:[{path:'~/.copilot/logs/old.log',sizeGb:0.1,size:'0.10 GB',tier:'review',checked:false,isDir:false}]}
];
add('ai-expired-sessions-and-uninstalled-tool',`
  onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(expiredSessionFixture)}});switchModule('ai_moon');
  qaAssert(STATE.aiMoonBands.every(item=>!item.checked)&&document.getElementById('heroStatValue').textContent==='0 B','expired conversations are never preselected');
  const options=[...document.querySelectorAll('.ai-tool-filter select option')].map(option=>option.textContent);
  qaAssert(options.includes('GitHub Copilot CLI · 已卸载')&&options.includes('Codex'),'only a tool detected as uninstalled carries the marker');
  const rows=[...document.querySelectorAll('#moduleStage .list-row .row-sub')].map(row=>row.textContent);
  qaAssert(rows.some(text=>text.includes('过期会话')&&text.includes('402–407 天前'))&&rows.some(text=>text.includes('诊断日志 · 已卸载')),'the band header shows age text and the uninstalled marker');
  selectMoonRow(0);
  qaAssert(document.querySelector('.inspector-content').textContent.includes('不能重建'),'expired history says it cannot be rebuilt');
  setAIToolFilter('GitHub Copilot CLI');selectMoonRow(1);
  qaAssert(document.querySelector('.inspector-content').textContent.includes('凭据')&&document.querySelector('.inspector-content').textContent.includes('已卸载'),'uninstalled copy says credentials stay protected');
  setAIToolFilter('all');toggleMoonSubpathCheck(0,1);openConfirmSheet();
  qaAssert(confirmedClean.entries.length===1&&confirmedClean.entries[0].paths.length===1&&confirmedClean.entries[0].paths[0].endsWith('/rollout-b.jsonl')&&!pendingTrashRequests.size,'review freezes only the explicitly selected expired session and never executes cleanup');closeConfirmSheet();
`);
Object.assign(scenarios.at(-1),{width:1380,height:760});
add('ai-tool-scope-statistics',`
  onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)}});switchModule('ai_moon');setAIToolFilter('GitHub Copilot CLI');
  const coverage=()=>document.querySelector('.ai-scan-coverage');
  qaAssert(coverage().querySelector('[data-ai-measured]').textContent.includes('2.00 GB')&&coverage().querySelector('[data-ai-reviewable]').textContent.includes('1.00 GB')&&coverage().querySelector('[data-ai-retained]').textContent.includes('1.00 GB'),'tool-filtered measurements must not include another tool’s caches or sessions');
  const tabs=()=>[...document.querySelectorAll('#moduleStage .seg-tab')].map(tab=>tab.textContent.trim());
  qaAssert(tabs()[0]==='全部 (1)'&&tabs()[2]==='需确认 (1)'&&tabs()[3]==='受保护 (0)','safety-category counts follow the current tool rather than the full AI inventory');
  qaAssert(coverage().querySelector('[data-ai-scope]').textContent.includes('当前筛选'),'filtered capacity explicitly names its scope');
  document.getElementById('searchInput').value='Gemini';handleSearch('Gemini');
  qaAssert(coverage().querySelector('[data-ai-measured]').textContent.includes('0 B')&&tabs()[0]==='全部 (0)'&&!document.querySelector('#moduleStage .list-row'),'search and tool scope compose without silently reusing global totals');
  setAIToolFilter('all');
  qaAssert(coverage().querySelector('[data-ai-measured]').textContent.includes('3.00 GB')&&tabs()[3]==='受保护 (1)','keyword scope reports the measured session row without claiming it is removable');
  qaAssert(STATE.aiMoonBands.every(item=>!item.checked),'scope and capacity changes do not authorize cleanup');
`);
add('ai-tool-scope-exclusions',`
  const excluded=[{tool:'Claude Desktop',path:'~/Library/Application Support/Claude/Cache',reason:'白名单排除'},{tool:'Windsurf',path:'~/Library/Caches/Windsurf',reason:'白名单排除'}];
  onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)},aiExcludedRoots:excluded,readWarnings:[]});switchModule('ai_moon');setAIToolFilter('Gemini CLI');
  qaAssert(!document.querySelector('.ai-exclusions'),'an unrelated tool’s exclusions cannot appear to be part of the current tool');
  setAIToolFilter('Windsurf');
  const detail=document.querySelector('.ai-exclusions');
  qaAssert(detail&&detail.querySelector('summary').textContent.includes('1 个')&&detail.querySelector('.permission-group-list').textContent.includes('Windsurf')&&!detail.querySelector('.permission-group-list').textContent.includes('Claude'),'excluded roots follow the same tool scope as the list and counts');
  qaAssert(document.querySelector('.empty-title').textContent.includes('排除')&&!document.querySelector('#moduleStage .list-row'),'an excluded-only tool explains its own empty results even when other tools have candidates');
  qaAssert(document.getElementById('primaryBtnText').closest('button').disabled&&!__qa.actions.some(action=>['addWhitelist','removeWhitelist','trashRealPaths'].includes(action.action)),'scope disclosure does not remove a whitelist rule or enable cleanup');
`);
for(const theme of ['dark','light']){
  add('ai-hidden-selection-tool-'+theme,`
    document.documentElement.dataset.theme='${theme}';onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)}});switchModule('ai_moon');
    toggleMoonCheck(0);toggleMoonCheck(1);setAIToolFilter('Gemini CLI');
    const notice=document.querySelector('.ai-selection-notice');
    qaAssert(notice&&notice.getAttribute('role')==='status'&&notice.textContent.includes('3 个已选路径')&&notice.textContent.includes('2.00 GB'),'the filtered-out selected cache and old log remain explicitly counted before review');
    qaAssert(notice.textContent.includes('全部已选')&&document.getElementById('heroStatLabel').textContent.includes('全部已选'),'filtering is not presented as limiting the frozen selection to the current tool');
    qaAssert(!document.querySelector('.inspector-content input')&&!document.getElementById('primaryBtnText').closest('button').disabled,'protected current-tool rows and the prior global selection remain separate intents');
    openConfirmSheet();
    const paths=confirmedClean.entries.flatMap(entry=>entry.paths);
    qaAssert(paths.length===3&&paths.some(path=>path.endsWith('/process-old.log'))&&paths.every(path=>!path.includes('/.gemini/')),'review preserves all explicitly selected paths and never includes the inspected protected tool');
    qaAssert(!pendingTrashRequests.size,'showing hidden selections or their review never submits cleanup');closeConfirmSheet();
  `);
  Object.assign(scenarios.at(-1),{width:880,height:620});
}
add('ai-hidden-selection-search-tier-recovery',`
  onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)}});switchModule('ai_moon');toggleMoonCheck(0);
  setAIToolFilter('GitHub Copilot CLI');setAIFilter('protected');document.getElementById('searchInput').value='Gemini';handleSearch('Gemini');
  const notice=document.querySelector('.ai-selection-notice');
  qaAssert(notice&&notice.textContent.includes('2 个已选路径')&&notice.textContent.includes('1.00 GB'),'keyword and safety filtering retain the hidden selection warning');
  const restore=notice.querySelector('button');qaAssert(restore,'hidden selections have an explicit review recovery action');restore.focus({preventScroll:true});__qa.actions=[];restore.click();
  qaAssert(STATE.aiToolFilter==='all'&&STATE.aiFilter==='all'&&!STATE.searchQuery&&!document.getElementById('searchInput').value,'showing the previous selection clears the tool, safety and keyword display filters');
  qaAssert(document.querySelectorAll('#moduleStage .list-row').length===3&&!document.querySelector('.ai-selection-notice'),'restored scope contains the chosen cache without duplicate hidden-selection messages');
  qaAssert(document.activeElement.matches('.ai-tool-filter select'),'focus returns to a surviving native filter rather than a vanished notice');
  qaAssert(STATE.aiMoonBands[0].checked&&!STATE.aiMoonBands[1].checked&&!STATE.aiMoonBands[2].checked&&!__qa.actions.length,'display recovery preserves the exact previous selection and does not send native actions');
`);
add('ai-tool-scope-filter-focus',`
  const payload={...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(agentDataFixture)},aiExcludedRoots:[{tool:'Claude Desktop',path:'~/Library/Application Support/Claude/Cache',reason:'白名单排除'}],readWarnings:[]};
  onNativeRealScanComplete(payload);switchModule('ai_moon');
  const disclosure=document.querySelector('.ai-exclusions');disclosure.open=true;await new Promise(resolve=>setTimeout(resolve,30));
  const filter=document.querySelector('.ai-tool-filter select');filter.focus({preventScroll:true});filter.value='Gemini CLI';filter.dispatchEvent(new Event('change',{bubbles:true}));
  qaAssert(document.activeElement.matches('.ai-tool-filter select')&&document.activeElement.value==='Gemini CLI','removing unrelated exclusion controls keeps focus on the same native tool filter');
  onNativeRealScanComplete({...payload,aiExcludedRoots:[...payload.aiExcludedRoots,{tool:'Gemini CLI',path:'~/.gemini/cache',reason:'白名单排除'}]});
  qaAssert(document.activeElement.matches('.ai-tool-filter select')&&document.activeElement.value==='Gemini CLI','new corresponding exclusion evidence cannot shift filter focus to another action');
`);
const partialReason = '测量未完成，体积只是已读取部分；重新扫描完整后再处理';
add('measure-full-orphan', `
  const reason=${JSON.stringify(partialReason)};
  const sub={path:'~/Library/Application Support/Legacy Canvas',kind:'config',size:'0.40 GB',sizeGb:0.4,partial:true,checked:false,tier:'protected',reason};
  onNativeRealScanComplete({...structuredClone(qaFixture),orphanLeftoversList:[{...structuredClone(qaFixture.orphanLeftoversList[0]),partial:true,leftoverSizeGb:0.4,tier:'protected',safetyReason:reason,subpaths:[sub]}]});
  switchModule('software');setSoftwarePanelMode('leftovers');
  const button=()=>document.querySelector('[data-measure-path]');
  const stage=()=>document.getElementById('moduleStage');
  const post=()=>__qa.actions.filter(a=>a.action==='measurePathFully');
  qaAssert(button()&&button().textContent.trim()==='完整测量'&&!button().disabled,'a partial leftover offers a full measurement');
  qaAssert(stage().querySelector('input[type=checkbox][onchange*="toggleOrphanSubpathCheck"]').disabled,'a partial leftover stays unselectable before measuring');
  button().click();
  qaAssert(post().length===1&&post()[0].path===sub.path&&post()[0].requestId,'the click posts one correlated request');
  qaAssert(button().disabled&&button().getAttribute('aria-busy')==='true'&&button().textContent.includes('测量中'),'the button shows a busy state');
  button().click();qaAssert(post().length===1,'a busy button cannot post a second request');
  onNativeMeasureResult({requestId:'stale',path:sub.path,ok:true,bytes:1,sizeGb:1,partial:false});
  qaAssert(button().disabled&&STATE.orphanLeftoversList[0].subpaths[0].partial,'an unknown receipt settles nothing');
  onNativeMeasureResult({requestId:post()[0].requestId,path:sub.path,ok:false,reason:'受保护路径，不能测量'});
  qaAssert(!button().disabled&&stage().textContent.includes('受保护路径，不能测量'),'a refusal shows its reason and frees the button');
  qaAssert(STATE.orphanLeftoversList[0].subpaths[0].partial&&STATE.orphanLeftoversList[0].tier==='protected','a refusal leaves the row protected');
  button().click();
  onNativeMeasureResult({requestId:post()[1].requestId,path:sub.path,ok:true,bytes:1500000000,sizeGb:1.5,files:3,partial:true,reason:'超过 2 分钟仍未读完，体积只是已读取部分'});
  qaAssert(stage().textContent.includes('超过 2 分钟仍未读完')&&button(),'a still-partial result keeps the honest reason and the button');
  qaAssert(STATE.orphanLeftoversList[0].subpaths[0].partial&&STATE.orphanLeftoversList[0].subpaths[0].sizeGb===1.5,'a still-partial result only raises the measured lower bound');
  button().click();
  onNativeMeasureResult({requestId:post()[2].requestId,path:sub.path,ok:true,bytes:5830000000,sizeGb:5.83,files:90000,partial:false});
  const row=STATE.orphanLeftoversList[0];
  qaAssert(!button()&&!row.partial&&!row.subpaths[0].partial&&row.tier!=='protected'&&!row.subpaths[0].reason,'a complete measurement clears the partial state');
  qaAssert(row.leftoverSizeGb===5.83&&row.subpaths[0].size==='5.83 GB'&&stage().textContent.includes('5.83 GB'),'the row shows the measured size');
  const box=stage().querySelector('input[type=checkbox][onchange*="toggleOrphanSubpathCheck"]');
  qaAssert(!box.disabled&&!box.checked&&!row.subpaths[0].checked,'a measured path becomes selectable but is never pre-selected');
  toggleOrphanSubpathCheck(0,0);
  qaAssert(selectedSubpaths(row).length===1,'selection follows the normal rules afterwards');
  qaAssert(__qa.actions.every(a=>a.action==='measurePathFully'),'measuring never submits a move');
`);
add('measure-full-app-subpath', `
  const reason=${JSON.stringify(partialReason)};
  const app=structuredClone(qaFixture.appsList[0]);
  app.subpaths=[{path:app.appPath,kind:'app',size:'0.10 GB',sizeGb:0.1,checked:false},{path:'~/Library/Caches/org.example.canvas.0',kind:'cache',size:'2.00 GB',sizeGb:2,checked:false,partial:true,tier:'protected',reason}];
  Object.assign(app,{appSizeGb:0.1,cacheSizeGb:2,configSizeGb:0,leftoverSizeGb:2,partial:false});
  onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[app,...structuredClone(qaFixture.appsList.slice(1))]});
  switchModule('software');setSoftwarePanelMode('apps');selectAppRow(STATE.appsList.findIndex(a=>a.id===app.id));
  const button=()=>document.querySelector('.app-path-entry [data-measure-path]');
  qaAssert(button()&&document.querySelectorAll('[data-measure-path]').length===1,'only the partial app path offers a full measurement');
  button().click();
  const request=__qa.actions.find(a=>a.action==='measurePathFully');
  qaAssert(request&&request.path==='~/Library/Caches/org.example.canvas.0'&&button().disabled,'the app subpath request is correlated and busy');
  onNativeMeasureResult({requestId:request.requestId,path:request.path,ok:true,bytes:6580000000,sizeGb:6.58,files:120000,partial:false});
  const row=STATE.appsList.find(a=>a.id===app.id);
  qaAssert(!button()&&row.cacheSizeGb===6.58&&row.leftoverSizeGb===6.58&&row.appSizeGb===0.1,'the app totals are recomputed from measured subpaths');
  qaAssert(document.getElementById('moduleStage').textContent.includes('6.58 GB')&&!row.subpaths[1].partial&&!row.subpaths[1].reason,'the cache subpath shows its measured size');
  qaAssert(!row.subpaths[1].checked&&!selectedSubpaths(row,'standard').includes(row.subpaths[1]),'the measured cache is not pre-selected');
`);
add('measure-full-purge', `
  const reason=${JSON.stringify(partialReason)};
  const p='~/code/deepseek-harness/node_modules';
  const item={...structuredClone(qaFixture.purgeItems[0]),id:'partial-build',path:p,project:'deepseek-harness',partial:true,checked:false,tier:'protected',safetyReason:reason,sizeGb:0.5,origSizeGb:0.5,subpaths:[{path:p,sizeGb:0.5,size:'0.50 GB',partial:true,tier:'protected',checked:false,reason}]};
  onNativeRealScanComplete({...structuredClone(qaFixture),purgeItems:[item]});
  switchModule('purge');
  const button=()=>document.querySelector('[data-measure-path]');
  const post=()=>__qa.actions.filter(a=>a.action==='measurePathFully');
  qaAssert(button()&&button().textContent.trim()==='完整测量','a partial build folder offers a full measurement');
  button().click();
  qaAssert(post().length===1&&post()[0].path===p,'the click posts the build folder path');
  onNativeMeasureResult({requestId:post()[0].requestId,path:p,ok:true,bytes:4200000000,sizeGb:4.2,files:120000,partial:false});
  const row=STATE.purgeItems[0];
  qaAssert(!button()&&!row.partial&&!row.subpaths[0].partial&&row.tier!=='protected'&&!row.safetyReason&&!row.subpaths[0].reason,'a complete measurement clears the partial state');
  qaAssert(row.sizeGb===4.2&&row.origSizeGb===4.2,'the build folder keeps the measured size');
  qaAssert(!row.checked&&!row.subpaths[0].checked&&document.getElementById('navMetaPurge').textContent==='未勾选','a measured build folder is never pre-selected');
  togglePurgeCheck(0);
  qaAssert(row.checked&&document.getElementById('navMetaPurge').textContent==='4.2 GB','selecting the measured folder updates the sidebar badge');
  qaAssert(__qa.actions.every(a=>a.action==='measurePathFully'),'measuring never submits a move');
`);
add('measure-full-clean-and-ai', `
  const reason=${JSON.stringify(partialReason)};
  const mk=(id,baseTier)=>({...structuredClone(qaFixture.cleanGroups[0]),id,tier:'protected',baseTier,checked:false,partial:true,safetyReason:reason,sizeGb:1.5,origSizeGb:1.5,subpaths:[
    {path:'~/Library/Caches/'+id+'/done',sizeGb:1,size:'1.00 GB',tier:'protected',checked:false,reason:'当前正在使用'},
    {path:'~/Library/Caches/'+id+'/pnpm',sizeGb:0.5,size:'0.50 GB',partial:true,tier:'protected',checked:false,reason}]});
  const group=mk('pnpm','review'), locked=mk('keep','protected'), band={...mk('ai-cache','review'),band:'运行缓存'};
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[group,locked],aiMoonBands:[band]});
  switchModule('clean');
  const buttons=()=>[...document.querySelectorAll('[data-measure-path]')].map(b=>b.dataset.measurePath);
  const post=()=>__qa.actions.filter(a=>a.action==='measurePathFully');
  selectCleanRow(0);
  qaAssert(buttons().length===1&&buttons()[0]===group.subpaths[1].path,'only the partial path of a non-protected group offers a measurement');
  selectCleanRow(1);qaAssert(!buttons().length,'a group protected by design never offers a measurement');
  selectCleanRow(0);
  document.querySelector('[data-measure-path]').click();
  onNativeMeasureResult({requestId:post()[0].requestId,path:group.subpaths[1].path,ok:true,bytes:3000000000,sizeGb:3,files:900,partial:false});
  const g=STATE.cleanGroups[0];
  qaAssert(!g.partial&&!g.subpaths[1].partial&&!g.subpaths[1].reason&&!g.subpaths[1].checked,'the measured subpath is cleared but never pre-checked');
  qaAssert(g.sizeGb===4&&g.origSizeGb===4&&!g.safetyReason&&g.tier==='review'&&!g.checked,'the group total follows its subpaths and stays unchecked');
  qaAssert(STATE.cleanGroups[1].partial&&STATE.cleanGroups[1].tier==='protected','a group protected by design stays untouched');
  switchModule('ai_moon');
  qaAssert(buttons().length===1,'a partial AI band path offers a measurement');
  document.querySelector('[data-measure-path]').click();
  onNativeMeasureResult({requestId:post()[1].requestId,path:band.subpaths[1].path,ok:true,bytes:2000000000,sizeGb:2,files:10,partial:false});
  qaAssert(STATE.aiMoonBands[0].sizeGb===3&&!STATE.aiMoonBands[0].partial,'the AI band total is recomputed');
  qaAssert(__qa.actions.every(a=>a.action==='measurePathFully'),'measuring never submits a move');
`);
add('purge-installer-empty-state', `
  onNativeRealScanComplete({...structuredClone(qaFixture),installerFiles:[]});switchModule('purge');
  const note=document.querySelector('[data-installer-empty]');
  qaAssert(note&&note.textContent.includes('下载、桌面、文稿')&&note.textContent.includes('mpkg'),'an empty installer list says what was checked');
  onNativeRealScanComplete({...structuredClone(qaFixture)});switchModule('purge');
  qaAssert(!document.querySelector('[data-installer-empty]'),'the empty state disappears when installers exist');
`);
add('analyze-hover-readout-outside-map', `
  switchModule('analyze');
  const stage=document.querySelector('.treemap-stage'), preview=document.getElementById('tilePreview');
  const tile=document.querySelector('.treemap-tile[data-idx="1"]');tile.style.width='100px';
  tile.dispatchEvent(new MouseEvent('pointerover',{bubbles:true}));await new Promise(r=>setTimeout(r,140));
  qaAssert(preview.classList.contains('show'),'hovering a small tile fills the readout');
  const pr=preview.getBoundingClientRect(), sr=stage.getBoundingClientRect(), before=sr.height;
  qaAssert(pr.top>=sr.bottom-0.5,'the readout sits below the map, not over a tile');
  qaAssert(pr.right<=sr.right+0.5&&pr.left>=sr.left-0.5,'the readout stays inside the map column');
  tile.dispatchEvent(new MouseEvent('pointerout',{bubbles:true}));
  qaAssert(stage.getBoundingClientRect().height===before,'showing and hiding the readout never resizes the map');
`);
scenarios[scenarios.length-1].width=880;scenarios[scenarios.length-1].height=620;
add('clean-inspector-scan-skeleton', `
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[]});switchModule('clean');
  const text=()=>document.getElementById('moduleStage').textContent;
  qaAssert(text().includes('选择左侧任一项查看详情')||!document.querySelector('.panel-blank'),'a finished empty scan renders without a scan skeleton');
  qaAssert(!document.querySelector('[data-inspector-scanning]'),'no skeleton after the scan finished');
  onNativeRealScanStarted();
  const blank=document.querySelector('[data-inspector-scanning]');
  qaAssert(blank&&blank.querySelectorAll('.skel').length>=3&&blank.getAttribute('role')==='status','a running scan shows skeleton lines in the inspector');
  qaAssert(!text().includes('选择左侧任一项查看详情'),'a running scan never asks for a selection');
`);

const purgeScopeFixture = `
  const config={custom:true,error:'',paths:['~/Projects','~/GitHub','~/dev'],roots:[
    {path:'~/Projects',status:'readable',reason:''},
    {path:'~/GitHub',status:'missing',reason:'目录不存在，已跳过'},
    {path:'~/dev',status:'missing',reason:'目录不存在，已跳过'}
  ],warnings:[]};
`;
for (const [width,lang] of [[1380,'zh'],[880,'en']]) {
  add('purge-custom-scope-'+lang, `${purgeScopeFixture}
    onNativeRealScanComplete({...structuredClone(qaFixture),purgeRoots:config,readWarnings:[{path:qaFixture.homePath+'/Library/Containers/Denied App/Data',kind:'permission',reason:'读取被拒绝',modules:['software']}]});
    switchModule('purge');const scope=document.querySelector('[data-purge-scan-roots]');scope.querySelector('summary').click();
    qaAssert(scope.open&&scope.textContent.includes('自定义')&&scope.textContent.includes('~/Projects'),'build scope discloses the saved project roots');
    qaAssert(scope.textContent.includes('~/GitHub')&&scope.textContent.includes('目录不存在 · 已跳过'),'missing roots are shown as skipped');
    qaAssert(!scope.textContent.includes('~/code'),'saved roots do not silently expand to native defaults');
    qaAssert(!document.querySelector('#moduleStage .permission-group-row')&&document.getElementById('scanSourceBadge').textContent==='本机扫描已返回','an unrelated app denial cannot mark readable build roots as denied');
    qaAssert(STATE.scanReadWarnings.length===1,'global runtime evidence retains the other module warning');
    ${lang==='en' ? "await qaEn('custom build scope');document.querySelector('[data-purge-scan-roots]').open=true;STATE.purgeRootsOpen=true;qaAssert(document.querySelector('[data-purge-scan-roots]').open,'the saved scope is inspectable in English');" : ''}
    qaAssert(!__qa.actions.some(a=>a.action==='trashRealPaths'),'opening scan scope only inspects data');
  `);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
}
add('purge-default-scope', `${purgeScopeFixture}
  config.custom=false;config.paths=['~/www','~/dev','~/Projects','~/GitHub','~/Code','~/Workspace','~/Repos','~/Development','~/Developer','~/src'];
  config.roots=config.paths.map((path,index)=>({path,status:index?'missing':'readable',reason:index?'目录不存在，已跳过':''}));
  onNativeRealScanComplete({...structuredClone(qaFixture),purgeRoots:config});switchModule('purge');
  const scope=document.querySelector('[data-purge-scan-roots]');scope.open=true;
  qaAssert(scope.textContent.includes('默认')&&scope.textContent.includes('10 个')&&scope.textContent.includes('~/Code'),'fallback coverage is disclosed separately from saved paths');
`);
add('purge-timeout-does-not-request-permission', `${purgeScopeFixture}
  onNativeRealScanComplete({...structuredClone(qaFixture),purgeRoots:config,readWarnings:[
    {path:qaFixture.homePath+'/Projects/Canvas',kind:'timeout',reason:'目录读取超时，可能正在等待 macOS 授权；未计入本次扫描',modules:['purge']},
    {path:qaFixture.homePath+'/Library/Containers/Denied App',kind:'permission',reason:'读取被拒绝',modules:['software']}
  ]});switchModule('purge');
  const rows=document.querySelectorAll('#moduleStage .permission-group-row');
  qaAssert(rows.length===1&&rows[0].textContent.includes('超时'),'the build page shows only its timeout');
  qaAssert(!document.querySelector('#moduleStage [onclick*="openPrivacySettings"]'),'a typed timeout mentioning authorization offers no permission action');
  qaAssert(document.getElementById('scanSourceBadge').textContent==='部分测量受限','the real incomplete read remains visible');
`);
add('purge-project-denial-does-not-request-fda', `${purgeScopeFixture}
  config.roots[0]={path:'~/Projects',status:'denied',reason:'目录读取被拒绝，请检查目录的访问控制'};
  onNativeRealScanComplete({...structuredClone(qaFixture),purgeRoots:config,readWarnings:[{path:qaFixture.homePath+'/Projects/Canvas',kind:'permission',reason:'读取被拒绝',modules:['purge']}]});switchModule('purge');
  document.querySelector('[data-purge-scan-roots]').open=true;
  qaAssert(document.querySelector('#moduleStage .permission-group-row').textContent.includes('读取被拒绝'),'an actual project denial retains its exact evidence');
  qaAssert(!document.querySelector('#moduleStage [onclick*="openPrivacySettings"]'),'an ordinary project access-control denial does not prescribe Full Disk Access');
`);
const supportCacheFixture = `
  const app={...structuredClone(qaFixture.appsList[0]),id:'code-cache-fixture',name:'Code',bundleId:'com.microsoft.VSCode',appPath:'/Applications/Visual Studio Code.app',cacheSizeGb:0.01096,configSizeGb:0.2,leftoverSizeGb:0.21096,subpaths:[
    {path:'/Applications/Visual Studio Code.app',kind:'app',sizeGb:1.5,size:'1.50 GB',checked:true},
    {path:'~/Library/Application Support/Code/GPUCache',kind:'cache',sizeGb:0.004,size:'4.0 MB',checked:true},
    {path:'~/Library/Application Support/Code/Partitions/vscode-browser/Cache',kind:'cache',sizeGb:0.00696,size:'7.0 MB',checked:true},
    {path:'~/Library/Application Support/Code/User',kind:'config',sizeGb:0.2,size:'200.0 MB',checked:false}
  ]};
`;
for (const [width,lang] of [[1380,'zh'],[880,'en']]) {
  add('apps-support-cache-preview-'+lang, `${supportCacheFixture}
    onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[app]});switchModule('software');
    ${lang==='en' ? "await qaEn('Application Support cache options');" : ''}
    setUninstallMode('cache_only');toggleAppCheck(0);
    qaAssert(document.querySelector('.bento-4').textContent.includes('11.0 MB'),'Application Support cache has a measured nonzero size');
    openConfirmSheet();const preview=document.getElementById('confirmModalItemsList').textContent;
    qaAssert(preview.includes('Code/GPUCache')&&preview.includes('Partitions/vscode-browser/Cache'),'the preview contains the precise regenerable leaves');
    qaAssert(!preview.includes('Code/User')&&!preview.includes('/Applications/'),'the cache preview preserves app and personal settings');
    ${lang==='en' ? "await qaEn('Application Support cache preview');" : ''}
    qaAssert(!__qa.actions.some(a=>a.action==='trashRealPaths'),'a cache preview never removes data');
  `);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
}
add('apps-running-ego-cache-measurement', `${supportCacheFixture}
  Object.assign(app,{id:'ego-cache-fixture',name:'ego lite',bundleId:'com.citrolabs.ego.lite',appPath:'/Applications/ego lite.app',running:true,runningPid:4242,cacheSizeGb:0.09529,configSizeGb:0.2,leftoverSizeGb:0.29529});
  app.subpaths=[{path:app.appPath,kind:'app',sizeGb:1.5,size:'1.50 GB',tier:'protected',checked:false},
    {path:'~/Library/Application Support/Citro Labs/ego lite/component_crx_cache',kind:'cache',sizeGb:0.09529,size:'95.3 MB',tier:'protected',checked:false,reason:'ego lite 正在运行，暂缓清理'},
    {path:'~/Library/Application Support/Citro Labs/ego lite/Local Storage',kind:'config',sizeGb:0.2,size:'200.0 MB',tier:'protected',checked:false}];
  onNativeRealScanComplete({...structuredClone(qaFixture),appsList:[app]});switchModule('software');setUninstallMode('cache_only');
  qaAssert(document.querySelector('.bento-4').textContent.includes('95.3 MB')&&document.querySelector('.app-cache-note').textContent.includes('正在运行'),'running Ego cache bytes remain visible with the protection reason');
  qaAssert([...document.querySelectorAll('.app-path-entry input')].every(input=>input.disabled&&!input.checked),'running cache and personal data stay unselectable');
  toggleAppCheck(0);openConfirmSheet();qaAssert(!document.getElementById('confirmModal').classList.contains('open'),'a protected running cache cannot open a removal preview');
  qaAssert(!__qa.actions.some(a=>a.action==='trashRealPaths'),'protected cache interaction never removes data');
`);
for (const [width,lang] of [[1380,'zh'],[880,'en']]) {
  add('apps-unclaimed-data-'+lang, `
    const orphan={...structuredClone(qaFixture.orphanLeftoversList[0]),id:'unclaimed-vendor',name:'Unclaimed Vendor',path:'~/Library/Application Support/Unclaimed Vendor',category:'未归属应用数据',statusText:'归属未确认 · 待核对',ownershipStatus:'unclaimed',checked:false,
      impact:'未匹配到已安装应用的名称或标识；目录可能属于共享厂商数据、外置卷或自定义安装位置，仅列为待核对候选，不能证明应用已卸载或数据已经弃用。',
      subpaths:[{path:'~/Library/Application Support/Unclaimed Vendor',kind:'config',sizeGb:1,size:'1.00 GB',checked:false,tier:'review'}]};
    onNativeRealScanComplete({...structuredClone(qaFixture),orphanLeftoversList:[orphan]});switchModule('software');setSoftwarePanelMode('leftovers');
    const tabs=document.querySelector('#moduleStage .segmented-tabs');
    qaAssert(tabs.textContent.includes('待核对数据')&&!tabs.textContent.includes('已卸载残留'),'unmatched ownership is not labelled a verified uninstall');
    qaAssert(document.getElementById('moduleStage').textContent.includes('归属未确认 · 待核对')&&document.getElementById('heroDesc').textContent.includes('不代表应用已卸载'),'unknown ownership remains explicit in details and guidance');
    qaAssert([...document.querySelectorAll('#moduleStage input[type=checkbox]')].every(input=>!input.checked),'unknown data starts unselected');
    qaAssert(document.getElementById('primaryBtnText').closest('button').disabled,'unknown ownership does not authorize deletion');
    ${lang==='en' ? "await qaEn('unclaimed app data');" : ''}
  `);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
}
// English: every module, live-switched from Chinese, at a wide and a narrow window. Fails on any CJK left on screen
// (user data and the 中 / EN toggle are exempt) and checks the usual overflow rules.
for (const [width, theme] of [[1380, 'dark'], [880, 'light']]) for (const mod of modules) {
  scenarios.push({ name: `en-${width}-${mod}`, width, height: width === 880 ? 620 : 860, script: `qaReset(); document.documentElement.dataset.theme='${theme}'; switchModule('${mod}'); await qaEn('${mod}');` });
}
add('en-live-roundtrip', `const modules=${JSON.stringify(modules)};for(const mod of modules){switchModule(mod);await qaSettle();const zh=qaStageText();qaAssert(/[㐀-鿿]/.test(zh),mod+' starts in Chinese');await qaEn(mod);qaAssert(!/[㐀-鿿]/.test(qaStageText().replace(/测试编辑工具 \\d+|测试视频\\.mov/g,'')),mod+' header and stage are English');I18N.setLang('zh',false);await qaSettle();qaAssert(document.documentElement.lang==='zh-CN','html lang returns to zh-CN');qaAssert(qaStageText()===zh,mod+' returns to the same Chinese text');}`);
add('en-modal-doctor', `openDoctorModal(true);onNativeDoctorReport({requestId:_doctorRequestId,checks:[{id:'disk',title:'磁盘剩余空间',detail:'隔离测试结果',passed:true},{id:'permission',title:'完全磁盘访问',detail:'隔离测试结果',passed:false}]});await qaEn('doctor',async()=>{});qaAssert(document.getElementById('doctorModal').classList.contains('open'),'doctor stays open across the language switch');`);
add('en-modal-doctor-waiting', `await qaEn('doctor waiting',async()=>{openDoctorModal(true);});`);
for(const width of [1380,880])for(const theme of ['dark','light']){
  add('en-modal-permissions-guide-'+width+'-'+theme, `document.documentElement.dataset.theme='${theme}';${runtimePermissionFixture}answer({adhoc:true});openRuntimeSheet('guide');await qaEn('permissions guide',async()=>{});qaAssert(document.getElementById('runtimeModal').classList.contains('open')&&fits(),'the guide stays open and fits across the switch');qaAssert(permBtn('open-fda').textContent==='Open System Settings'&&liveLine().textContent.trim()==='Waiting for access…','English steps and live line');`);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
  add('en-modal-permissions-status-'+width+'-'+theme, `document.documentElement.dataset.theme='${theme}';${runtimePermissionFixture}answer({readAccess:grantedAccess,appManagement:effectiveRecord});openRuntimePanel();await qaEn('permissions status',async()=>{});qaAssert(fits()&&permRow('fullDiskAccess').textContent.includes('On ✓')&&permRow('appManagement').textContent.includes('Working ✓'),'English confirmations');`);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
}
add('en-modal-permissions-relaunch', `${runtimePermissionFixture}answer({});openRuntimeSheet('guide');answer({readAccess:grantedAccess});await qaEn('permissions relaunch',async()=>{});qaAssert(document.querySelector('[data-runtime-relaunch] button').textContent==='Reopen','English relaunch button');`);
add('en-modal-permissions-dev', `${runtimePermissionFixture}openRuntimePanel();answer({packaged:false,appPath:'/tmp/go-build123/b001/exe/mole-studio',identifier:'',readAccess:{passed:null,status:'unknown',detail:''}});await qaEn('permissions (dev run)',async()=>{});qaAssert(document.querySelector('[data-runtime-gorun]').textContent.includes('development build'),'English dev-build line');`);
add('en-permission-banner', `${runtimePermissionFixture}answer({});await qaEn('permission banner',async()=>{});qaAssert(!document.getElementById('runtimeBanner').hidden&&document.querySelector('#runtimeBanner button').textContent==='Grant access','English banner');`);
add('en-uninstall-admin-app', `switchModule('software');const app=STATE.appsList[0];app.needsAdmin=true;app.subpaths[0]={...app.subpaths[0],tier:'protected',checked:false,reason:'这个应用由 App Store 或安装器以管理员身份安装，移动需要管理员密码；orbit 不申请管理员权限。可在访达中把它拖到废纸篓（会要求输入密码），或在启动台中删除。'};selectAppRow(0);await qaEn('uninstall (admin app)',async()=>{renderModule();});qaAssert(document.getElementById('moduleStage').textContent.includes('Needs admin')&&document.getElementById('moduleStage').textContent.includes('does not ask for administrator rights'),'English admin badge and reason');`);
add('en-modal-confirm-clean', `switchModule('clean');await qaEn('confirm clean',async()=>{openConfirmSheet();});qaAssert(document.querySelector('.modal-backdrop.open'),'confirm sheet is open');`);
add('en-modal-confirm-apps', `switchModule('software');toggleAppCheck(0);await qaEn('confirm uninstall',async()=>{openConfirmSheet();});`);
add('en-modal-palette', `await qaEn('palette',async()=>{openCommandPalette('');});qaAssert(document.querySelectorAll('#cmdPaletteList .list-row').length>=8,'palette lists every module');`);
add('en-modal-palette-search', `await qaEn('palette search',async()=>{openCommandPalette('Optimize');});qaAssert(document.querySelectorAll('#cmdPaletteList .list-row').length===1,'palette filters by the English module name');document.querySelector('#cmdPaletteList .list-row').click();qaAssert(STATE.module==='optimize','palette reaches Optimize by its English name');`);
// Sidebar at the smallest window: all 8 modules visible without scrolling; a nav value is whole or not shown.
for (const lang of ['zh', 'en']) for (const theme of ['dark', 'light']) {
  add(`nav-fits-880-${lang}-${theme}`, `document.documentElement.dataset.theme='${theme}';switchModule('history');${lang === 'en' ? "await qaEn('sidebar',async()=>{});" : ''}await qaSettle();
  const list=document.querySelector('.nav-list'),items=list.querySelectorAll('.nav-item'),box=list.getBoundingClientRect();
  qaAssert(items.length===8&&items[0].getBoundingClientRect().top>=box.top-0.5&&items[7].getBoundingClientRect().bottom<=box.bottom+0.5,'all 8 modules are visible without scrolling');
  qaAssert([...document.querySelectorAll('.nav-meta')].every(m=>{const r=m.getBoundingClientRect(),b=m.closest('.nav-item').getBoundingClientRect();return r.top>=b.bottom-1||(r.bottom<=b.bottom+0.5&&r.right<=b.right+0.5);}),'a nav value is shown whole or not at all');`);
  Object.assign(scenarios.at(-1), { width: 880, height: 620 });
}
add('sidebar-health-telemetry-score', `const sub=()=>document.getElementById('sidebarHealthSub');
  qaAssert(STATE.healthScore!=null&&!STATE.doctorChecks.length&&sub().textContent==='实时评分'&&sub().scrollWidth<=sub().clientWidth,'a live score without a check is labelled as a live score and fits the narrow sidebar');
  STATE.healthScore=null;updateSidebarBadges();qaAssert(sub().textContent==='尚未体检','no score keeps the not-checked text');
  onNativeRealTelemetry(structuredClone(qaTelemetry));await qaEn('sidebar health',async()=>{});
  qaAssert(sub().textContent==='Live score'&&sub().scrollWidth<=sub().clientWidth,'the English label fits the narrow sidebar');`);
Object.assign(scenarios.at(-1), { width: 880, height: 620 });
add('en-status-io-one-line', `switchModule('status');await qaEn('status',async()=>{});
  const big=document.querySelector('#statusCardDiskIo .tc-big'),range=document.createRange();range.selectNodeContents(big);
  qaAssert(big.textContent.startsWith('R ')&&new Set([...range.getClientRects()].map(r=>Math.round(r.top))).size===1,'the disk I/O headline stays on one line: '+big.textContent);
  const rescan=document.getElementById('btnRescanText').closest('button');
  qaAssert(rescan.hidden,'status has no rescan button');switchModule('optimize');qaAssert(rescan.hidden,'optimize has no rescan button');switchModule('status');`);
Object.assign(scenarios.at(-1), { width: 880, height: 620 });
add('palette-arrow-enter', `openCommandPalette('');const input=document.getElementById('cmdPaletteInput');input.value='清理';input.dispatchEvent(new Event('input'));
  const key=k=>input.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true,cancelable:true}));
  const rows=()=>[...document.querySelectorAll('#cmdPaletteList .list-row')];
  key('ArrowUp');qaAssert(rows()[0].classList.contains('selected'),'ArrowUp stops at the first row');
  key('ArrowDown');qaAssert(rows()[1].getAttribute('aria-selected')==='true'&&input.getAttribute('aria-activedescendant')===rows()[1].id,'ArrowDown selects the next row');
  key('Enter');qaAssert(STATE.module==='ai_moon'&&!document.getElementById('cmdPaletteModal').classList.contains('open'),'Enter runs the selected row and closes the palette');`);
add('shortcut-cmd-f-focuses-search', `switchModule('clean');document.activeElement?.blur();
  const ev=new KeyboardEvent('keydown',{key:'f',metaKey:true,bubbles:true,cancelable:true});document.body.dispatchEvent(ev);
  qaAssert(ev.defaultPrevented&&document.activeElement===document.getElementById('searchInput'),'⌘F focuses the search box');document.activeElement.blur();`);
add('en-popover', `document.body.classList.add('menubar-mode');renderMenuBarTrayContent();await qaEn('popover',async()=>{});const shell=document.getElementById('menubarTrayShell');const over=[];shell.querySelectorAll('button,[data-tray-key]').forEach(el=>{const r=el.getBoundingClientRect();if(!r.width)return;if(r.left<-1||r.right>innerWidth+1)over.push('viewport:'+(el.dataset.trayKey||el.className));if(el.scrollWidth>el.clientWidth+2)over.push('clipped:'+(el.dataset.trayKey||el.className)+' '+el.scrollWidth+'>'+el.clientWidth);});qaAssert(over.length===0,'popover overflow: '+over.join(', '));qaAssert(shell.scrollHeight<=innerHeight+1,'popover fits its fixed height: '+shell.scrollHeight+'>'+innerHeight);qaAssert(shell.querySelector('[data-tray-key="update"]'),'popover has the update button');`);
scenarios[scenarios.length-1].width=356;scenarios[scenarios.length-1].height=588;
add('en-popover-follows-main', `document.body.classList.add('menubar-mode');window.isMenuBarPopover=true;try{renderMenuBarTrayContent();qaAssert(/[㐀-鿿]/.test(document.getElementById('menubarTrayShell').textContent),'popover starts in Chinese');onNativeLanguage('en');await qaSettle();qaAssert(document.documentElement.lang==='en','popover html lang follows');const leaks=qaLeaks();qaAssert(leaks.length===0,'popover leaks: '+leaks.join(' | '));onNativeLanguage('zh');await qaSettle();qaAssert(/[㐀-鿿]/.test(document.getElementById('menubarTrayShell').textContent),'popover returns to Chinese');}finally{window.isMenuBarPopover=false;}`);
scenarios[scenarios.length-1].width=356;scenarios[scenarios.length-1].height=588;
const emptyAll = `onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[],aiMoonBands:[],appsList:[],orphanLeftoversList:[],purgeItems:[],installerFiles:[],largeFiles:[]});STATE.historyLogs=[];STATE.treemap2D=[];STATE.analyzeLargeFiles=[];STATE.analyzeAllocGb=0;STATE.totalAnalyzedGb=0;STATE.analyzeFileCount=0;`;
for (const mod of modules) scenarios.push({ name: `en-empty-${mod}`, width: 1380, height: 860, script: `qaReset();${emptyAll}switchModule('${mod}');await qaEn('empty ${mod}');` });
add('en-no-matches', `switchModule('software');handleSearch('unmatched-keyword');await qaEn('no matches');switchModule('clean');handleSearch('unmatched-keyword');await qaEn('no matches clean');switchModule('analyze');handleSearch('no-such-path');await qaEn('no matches analyze');`);
add('en-trash-failure', `switchModule('clean');await qaEn('partial trash failure',async()=>{openConfirmSheet();executeConfirmedClean();const request=__qa.actions.find(a=>a.action==='trashRealPaths');onNativeTrashResult({requestId:request.requestId,moved:[{original:request.paths[0],trashed:'/trash/one'}],movedCount:1,failed:request.paths.slice(1).map(path=>({path,error:'Permission denied',pane:'fullDiskAccess'}))});});qaAssert(document.getElementById('permHint'),'recovery action is still offered in English');`);
add('en-scan-permission-partial', `I18N.add({'目录读取超时，未计入本次扫描':'Fixture text'});onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[],readWarnings:[{path:qaFixture.homePath+'/Desktop',reason:'目录读取超时，未计入本次扫描'}]});switchModule('clean');await qaEn('scan permission partial');`);
// ── 分级汇总 / ≥ 下限 / 受保护解锁 / 按 kind 的测量告警 / 清理后的刷新态（赛道 C）──
// 载荷在场景内就地构造：reason、unlock、partial 都是 Go 侧才有的字段，基础夹具保持旧形态以覆盖旧载荷的兜底。
const tierEnglish = {
  '与当前项目绑定，确认不再需要后再清理。': 'Tied to the current project. Clean it once you are sure it is no longer needed.',
  '正在被运行中的应用使用，保持原状。': 'In use by a running app, so it stays as it is.',
  '退出相关应用后重新扫描即可解锁。': 'Quit the related apps and rescan to unlock.',
  '构建产物可由依赖清单重新生成。': 'Build output can be regenerated from the dependency manifest.',
  '安装包已经装过，确认后再删除。': 'Already installed. Confirm before deleting the installer.',
};
const tierSetup = `
  const R_REVIEW='与当前项目绑定，确认不再需要后再清理。',R_PROT='正在被运行中的应用使用，保持原状。',UNLOCK='退出相关应用后重新扫描即可解锁。';
  I18N.add(${JSON.stringify(tierEnglish)});
  const tp=structuredClone(qaFixture),mark=(row,extra)=>{Object.assign(row,extra);row.subpaths.forEach(sp=>Object.assign(sp,extra,{checked:row.tier==='safe'}));return row;};
  tp.cleanGroups[1].partial=true;tp.cleanGroups[1].subpaths[0].partial=true;
  mark(tp.cleanGroups[2],{reason:R_REVIEW});
  tp.cleanGroups.push(mark({...tp.cleanGroups[0],id:'locked',name:'应用运行缓存',path:'~/Library/Caches/Locked',sizeGb:4,tier:'protected',checked:false,subpaths:[{...tp.cleanGroups[0].subpaths[0],path:'~/Library/Caches/Locked/one',sizeGb:4}]},{reason:R_PROT,unlock:UNLOCK}));
  tp.aiMoonBands[0].partial=true;tp.aiMoonBands[0].subpaths[0].partial=true;
  tp.aiMoonBands[2].unlock=UNLOCK;tp.aiMoonBands[2].reason='正在被运行中的应用使用，保持原状。';
  const pi=tp.purgeItems[0];
  tp.purgeItems=[{...pi,tier:'safe',checked:true,reason:'构建产物可由依赖清单重新生成。'},{...pi,id:'p2',artifact:'target',path:'~/Projects/Canvas/target',sizeGb:3,origSizeGb:3,tier:'review',checked:false,reason:R_REVIEW},{...pi,id:'p3',artifact:'.venv',path:'~/Projects/Canvas/.venv',sizeGb:1.5,origSizeGb:1.5,tier:'protected',checked:false,reason:R_PROT,unlock:UNLOCK},{...pi,id:'p4',artifact:'build',path:'~/Projects/Canvas/build',sizeGb:0.6,origSizeGb:0.6,tier:'safe',checked:true,partial:true,reason:'构建产物可由依赖清单重新生成。'}];
  tp.installerFiles=[{...tp.installerFiles[0],tier:'review',checked:false,reason:'安装包已经装过，确认后再删除。'}];
  onNativeRealScanComplete(tp);
`;
for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en']) {
  add(`system-scan-background-silent-${theme}-${lang}`, `
    const baseline=structuredClone(qaFixture);
    baseline.purgeItems[0].id='artifact_0';baseline.installerFiles[0].id='installer_0';
    onNativeRealScanComplete(structuredClone(baseline));switchModule('clean');
    ${lang === 'en' ? "await qaEn('background baseline');" : ''}
    document.documentElement.dataset.theme='${theme}';
    const appId=qaFixture.appsList[0].id,appIndex=STATE.appsList.findIndex(app=>app.id===appId);
    toggleAppCheck(appIndex);toggleAppSubpathCheck(appIndex,0);
    const tabs=document.querySelector('#moduleStage .segmented-tabs').textContent;
    const softwareMeta=document.getElementById('navMetaSoftware').textContent;
    const nativeSetTimeout=window.setTimeout;let slowNotices=0;
    window.setTimeout=(callback,delay,...args)=>delay===20000?(++slowNotices,0):nativeSetTimeout(callback,delay,...args);
    try{
      onNativeRealScanStarted({background:true});await qaSettle();
      qaAssert(STATE.scanRunning&&STATE.scanBackground&&STATE.scanRefresh&&STATE.scanCompleted&&STATE.appsScanReady,'background refresh retains usable complete results');
      qaAssert(slowNotices===0,'background refresh never registers a slow-scan toast');
      qaAssert(document.getElementById('scanSourceBadge').textContent==='${lang === 'zh' ? '正在后台更新' : 'Updating in background'}','background source badge is localized');
      qaAssert(document.getElementById('moduleStage').getAttribute('aria-busy')==='false','background refresh does not lock the stage');
      qaAssert(!document.getElementById('primaryBtnText').closest('button').disabled,'the selected preview stays available');
      qaAssert([...document.querySelectorAll('#moduleStage input[type=checkbox]')].every(input=>!input.disabled),'background checkboxes stay available');
      qaAssert(document.getElementById('btnRescanText').closest('button').disabled,'background refresh still blocks duplicate refresh requests');
      qaAssert(document.querySelector('#moduleStage .segmented-tabs').textContent===tabs,'background refresh retains tab counts');
      qaAssert(document.getElementById('navMetaSoftware').textContent===softwareMeta,'background refresh retains the application badge');
      for(const id of ['navMetaClean','navMetaMoon','navMetaSoftware','navMetaPurge'])qaAssert(document.getElementById(id).textContent!==t('扫描中'),'background refresh keeps settled '+id);
      const cancelled=document.querySelector('#moduleStage input[onclick^="toggleCleanCheck(0,"]');
      const reviewed=document.querySelector('#moduleStage input[onclick^="toggleCleanCheck(2,"]');
      qaAssert(cancelled&&reviewed,'safe and review choices are visible');cancelled.click();
      document.querySelector('#moduleStage input[onclick^="toggleCleanCheck(2,"]').click();
      const aiReview=STATE.aiMoonBands.findIndex(row=>row.tier==='review');toggleMoonCheck(aiReview);
      toggleOrphanCheck(0);togglePurgeCheck(0);toggleInstallerCheck(0);
      qaAssert(!STATE.cleanGroups[0].checked&&STATE.cleanGroups[2].checked,'users can change both safe and review choices during refresh');
      for(const [module,keys] of [['clean',['cleanGroups']],['ai_moon',['aiMoonBands']],['software',['appsList']],['purge',['purgeItems','installerFiles']]]){
        const saved=keys.map(key=>STATE[key]);keys.forEach(key=>STATE[key]=[]);switchModule(module);await qaSettle();
        qaAssert(document.getElementById('moduleStage').getAttribute('aria-busy')==='false','a background empty '+module+' is settled');
        qaAssert(!document.querySelector('#moduleStage .skel-row,#moduleStage [data-inspector-scanning]'),'an existing empty '+module+' does not flash skeletons');
        qaAssert(document.getElementById('heroHeadline').textContent!==t('正在扫描本机目录'),'an empty '+module+' keeps its settled headline');
        keys.forEach((key,index)=>STATE[key]=saved[index]);
      }
      switchModule('clean');
      const next=structuredClone(baseline),locked=structuredClone(next.cleanGroups[0]),newReview=structuredClone(next.cleanGroups[2]);
      Object.assign(locked,{id:'new-protected',path:'~/Library/Caches/New Protected',tier:'protected',checked:true});
      locked.subpaths.forEach((sp,index)=>Object.assign(sp,{path:locked.path+'/'+index,checked:true}));
      Object.assign(newReview,{id:'new-review',path:'~/Projects/New/target'});
      newReview.subpaths.forEach((sp,index)=>sp.path=newReview.path+'/'+index);
      next.cleanGroups[0].subpaths.push({path:'~/Library/Caches/Canvas/new-review',tier:'review',sizeGb:0.1,checked:false},{path:'~/Library/Caches/Canvas/new-protected',tier:'protected',sizeGb:0.1,checked:true});
      next.cleanGroups[2].subpaths[0].path=baseline.homePath+next.cleanGroups[2].subpaths[0].path.slice(1)+'/';
      next.cleanGroups=[locked,...next.cleanGroups,newReview];
      next.purgeItems[0].id='artifact_1';next.purgeItems.unshift({...next.purgeItems[0],id:'artifact_0',path:'~/Projects/New/target',checked:false});
      next.installerFiles[0].id='installer_1';next.installerFiles.unshift({...next.installerFiles[0],id:'installer_0',path:'~/Downloads/New Setup.dmg',checked:false});
      next.appsList.find(app=>app.id===appId).subpaths.push({path:'~/Library/Caches/Canvas/new-app-cache',kind:'cache',sizeGb:0.1,checked:true});
      onNativeRealScanComplete(structuredClone(next));await qaSettle();
      const safe=STATE.cleanGroups.find(row=>row.id==='cache'),review=STATE.cleanGroups.find(row=>row.id==='review'),protectedRow=STATE.cleanGroups.find(row=>row.id==='new-protected');
      qaAssert(!safe.checked&&safe.subpaths.every(sp=>sp.checked===false),'the cancelled safe group remains unselected including new review/protected paths');
      qaAssert(review.checked&&review.subpaths.every(sp=>sp.checked),'the review choice survives normalized child paths');
      qaAssert(!protectedRow.checked&&protectedRow.subpaths.every(sp=>sp.checked===false),'a new protected row and its children are never selected');
      qaAssert(!STATE.cleanGroups.find(row=>row.id==='new-review').checked,'a new review row retains its unselected default');
      qaAssert(STATE.aiMoonBands.find(row=>row.id===baseline.aiMoonBands[aiReview].id).checked&&STATE.orphanLeftoversList[0].checked,'AI and orphan selections survive the same background receipt');
      qaAssert(!STATE.purgeItems.find(row=>row.path===baseline.purgeItems[0].path).checked&&STATE.installerFiles.find(row=>row.path===baseline.installerFiles[0].path).checked,'build and installer choices survive positional id changes');
      qaAssert(!STATE.purgeItems[0].checked&&!STATE.installerFiles[0].checked,'new file paths cannot inherit reused positional ids');
      const app=STATE.appsList.find(row=>row.id===appId);
      qaAssert(app.checked&&app.subpaths[0].checked===false&&app.subpaths[1].checked&&app.subpaths.at(-1).checked===false,'uninstall selection survives while new paths stay out');
      qaAssert(STATE.scanCompleted&&!STATE.scanRunning&&!STATE.scanBackground&&!STATE.scanRefresh,'completion resets all transient scan flags after merging');
      qaAssert(document.getElementById('scanSourceBadge').textContent==='${lang === 'zh' ? '本机扫描已返回' : 'Local scan returned'}','completion restores the settled source badge');
      qaAssert(!document.getElementById('primaryBtnText').closest('button').disabled&&!document.getElementById('btnRescanText').closest('button').disabled,'completion retains selection and restores refresh');
      ${lang === 'en' ? "await qaEn('background final');" : ''}
      onNativeRealScanStarted();await qaSettle();
      qaAssert(!STATE.scanCompleted&&!STATE.scanBackground&&!STATE.scanRefresh&&STATE.scanRunning,'a no-argument start remains an explicit blocking scan');
      qaAssert(document.getElementById('moduleStage').getAttribute('aria-busy')==='true'&&document.getElementById('primaryBtnText').closest('button').disabled,'explicit scanning locks stale results');
      qaAssert(document.getElementById('scanSourceBadge').textContent==='${lang === 'zh' ? '正在读取本机' : 'Reading this Mac'}'&&slowNotices===1,'explicit scanning restores its source badge and slow-scan notice');
      qaAssert(__qa.actions.every(action=>action.action==='setLanguage'&&action.language==='en'&&action.explicit===true),'native scan receipts and selection changes never request another scan or mutate files: '+JSON.stringify(__qa.actions));
      onNativeRealScanComplete(structuredClone(next));
    }finally{window.setTimeout=nativeSetTimeout;}
  `);
  Object.assign(scenarios.at(-1),{width:1060,height:760});
}
const tierExpect = {
  clean: { safe: 4, review: 2, protected: 4, rows: 'STATE.cleanGroups' },
  ai_moon: { safe: 1, review: 0.2, protected: 5.6, rows: 'STATE.aiMoonBands' },
  purge: { safe: 2.6, review: 4, protected: 1.5, rows: '[].concat(STATE.purgeItems,STATE.installerFiles)' },
};
for (const width of [880,1380]) for (const mod of Object.keys(tierExpect)) for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en']) {
  const e = tierExpect[mod];
  add(`tier-summary-${mod}-${theme}-${lang}${width===880?'-880':''}`, `
    document.documentElement.dataset.theme='${theme}';${tierSetup}switchModule('${mod}');await qaSettle();
    const bar=document.querySelector('[data-tier-summary="${mod}"]');
    qaAssert(bar,'${mod} shows the recommendation summary');
    const chip=k=>bar.querySelector('[data-tier-'+k+']').textContent;
    qaAssert(chip('safe').includes(fmtDiskSizeGb(${e.safe})),'recommended size is the sum of safe paths: '+chip('safe'));
    qaAssert(chip('review').includes(fmtDiskSizeGb(${e.review})),'review size: '+chip('review'));
    qaAssert(chip('protected').includes(fmtDiskSizeGb(${e.protected})),'protected size: '+chip('protected'));
    qaAssert(chip('safe').includes('≥ ')&&bar.querySelector('[data-tier-partial-note]'),'a partial safe path turns the recommended size into a lower bound');
    qaAssert(!chip('review').includes('≥ ')&&!chip('protected').includes('≥ '),'tiers without partial paths keep exact sizes');
    const rows=${e.rows};
    qaAssert(rows.filter(r=>r.tier==='safe').every(r=>r.checked)&&rows.filter(r=>r.tier!=='safe').every(r=>!r.checked),'safe rows arrive checked and nothing else does');
    qaAssert(document.querySelectorAll('#moduleStage .tier-unlock').length>=1,'a protected row says how to unlock it');
    qaAssert(document.querySelector('#moduleStage .lock-glyph'),'protected rows show a lock instead of a checkbox');
    qaAssert(/≥ /.test(document.getElementById('moduleStage').textContent),'a partial size is shown as a lower bound');
    // 勾上需确认项再点「只选推荐项」：恰好回到推荐集合。
    rows.forEach(r=>{if(r.tier==='review'){r.checked=true;(r.subpaths||[]).forEach(sp=>{sp.checked=true;});}});
    bar.querySelector('[data-tier-select]').click();await qaSettle();
    qaAssert(rows.filter(r=>r.tier==='safe').every(r=>r.checked)&&rows.filter(r=>r.tier!=='safe').every(r=>!r.checked&&(r.subpaths||[]).every(sp=>!sp.checked)),'select recommended leaves exactly the safe set checked');
    ${lang === 'en' ? `await qaEn('tier summary ${mod}');qaAssert(document.querySelector('[data-tier-summary="${mod}"] [data-tier-safe]').textContent.startsWith('Recommended'),'English summary reads Recommended');` : `qaAssert(document.querySelector('[data-tier-summary="${mod}"] [data-tier-safe]').textContent.startsWith('推荐清理'),'summary headline');`}
    ${tierSummaryLayoutCheck}
  `);
  Object.assign(scenarios.at(-1),{width,height:width===880?620:860});
}
add('tier-partial-does-not-block-clean', `
  ${tierSetup}switchModule('clean');await qaSettle();
  qaAssert(!document.getElementById('btnPrimary')?.disabled&&!document.querySelector('.top-header .btn-primary:disabled'),'a partial path never disables the primary action');
  openConfirmSheet();await qaSettle();qaAssert(document.querySelector('.modal-backdrop.open'),'confirm opens with a partial path selected');
  executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='trashRealPaths');
  qaAssert(req&&req.paths.some(p=>p.endsWith('/Canvas/one')),'the partial path is sent to the Trash like any other');
  qaAssert(!req.paths.some(p=>p.includes('/Locked/')||p.endsWith('/target/one')),'protected and review paths are never sent');
`);
add('tier-legacy-payload-no-summary', `
  const lp=structuredClone(qaFixture);lp.cleanGroups.forEach(g=>{delete g.tier;g.subpaths.forEach(sp=>delete sp.tier);});
  onNativeRealScanComplete(lp);switchModule('clean');await qaSettle();
  qaAssert(!document.querySelector('[data-tier-summary]'),'a payload without tiers gets no invented summary');
  qaAssert(!document.querySelector('#moduleStage .tier-note'),'and no invented per-row tier note');
`);
add('tier-generic-sentence-without-reason', `
  ${tierSetup}tp.cleanGroups[2].reason='';tp.cleanGroups[2].subpaths.forEach(sp=>{sp.reason='';});onNativeRealScanComplete(tp);switchModule('clean');selectCleanRow(2);await qaSettle();
  qaAssert(document.querySelector('[data-tier-note="review"]')?.textContent.includes('用途需要你确认'),'a review row without reason gets the generic per-tier sentence');
  await qaEn('generic tier sentence',async()=>{});
  qaAssert(document.querySelector('[data-tier-note="review"]')?.textContent.includes('confirm'),'the generic sentence is translated');
`);
// 测量告警按 kind 分组：每种 kind 的标题、徽章、模块内提示、运行时横幅各自独立。
const warnKinds = {
  permission: { warnings: `[{path:qaFixture.homePath+'/Library/Caches/Denied App',reason:'读取被拒绝（permission denied）',kind:'permission'},{path:qaFixture.homePath+'/Library/Logs/Denied App',reason:'读取被拒绝（permission denied）',kind:'permission'}]`, head: '2 个路径读取被拒绝，请按路径核对权限', badge: '部分路径无读取权限', pane: true },
  limit: { warnings: `[{path:qaFixture.homePath+'/Library/Caches/Very Large Cache',reason:'达到目录探索上限，未完成测量',kind:'limit'},{path:qaFixture.homePath+'/Library/Logs/Huge Logs',reason:'达到目录探索上限，未完成测量',kind:'limit'}]`, head: '权限正常；2 个较大目录只测量了部分体积（不影响清理）', badge: '部分体积为下限', pane: false },
  system: { warnings: `[{path:qaFixture.homePath+'/Library/Caches/SystemProtected',reason:'macOS 系统保护，无法读取',kind:'system'}]`, head: '1 个位置受 macOS 系统保护，无需处理', badge: '', pane: false },
  error: { warnings: `[{path:qaFixture.homePath+'/Library/Caches/Broken',reason:'读取失败（i/o error）',kind:'error'}]`, head: '部分路径未完成测量，请先查看原因', badge: '部分测量受限', pane: false },
  legacy: { warnings: `[{path:qaFixture.homePath+'/Library/Caches/Denied App/Data',reason:'读取被拒绝（permission denied）'},{path:qaFixture.homePath+'/Library/Logs/Very Large Logs',reason:'达到目录探索上限，未完成测量'}]`, head: '本模块扫描：2 个路径未完成测量，按目录查看原因', badge: '部分测量受限', pane: true },
};
for (const kind of Object.keys(warnKinds)) for (const lang of ['zh', 'en']) {
  const w = warnKinds[kind];
  add(`warnings-kind-${kind}-${lang}`, `
    I18N.add({'读取被拒绝（permission denied）':'Read denied (permission denied)','达到目录探索上限，未完成测量':'Hit the folder exploration cap; not fully measured','macOS 系统保护，无法读取':'Protected by macOS; cannot be read','读取失败（i/o error）':'Read failed (i/o error)'});
    onNativeRealScanComplete({...structuredClone(qaFixture),readWarnings:${w.warnings}});switchModule('clean');await qaSettle();
    const hint=[...document.querySelectorAll('#moduleStage details.panel-card')].find(d=>d.querySelector('summary'));
    qaAssert(hint,'${kind}: the module shows a measurement hint');
    ${lang === 'zh' ? `
    qaAssert(hint.querySelector('summary').textContent.trim()==='${w.head}','${kind}: hint headline is "'+hint.querySelector('summary').textContent.trim()+'"');
    qaAssert(document.getElementById('scanSourceBadge').textContent==='${w.badge || '本机扫描已返回'}','${kind}: badge is "'+document.getElementById('scanSourceBadge').textContent+'"');
    qaAssert(document.getElementById('runtimeBanner').hidden,'${kind}: scan warnings alone never raise the permission banner');
    qaAssert(!!hint.querySelector('[onclick*="openPrivacySettings"]')===${w.pane},'${kind}: ${w.pane ? 'links' : 'does not link'} to a privacy pane');
    ${kind === 'limit' ? `qaAssert(!hint.textContent.includes('读取被拒绝')&&hint.textContent.includes('不影响清理'),'limit says cleanup is unaffected and never claims a denial');` : ''}
    ${kind === 'system' ? `qaAssert(hint.textContent.includes('无需处理'),'system locations are explained as needing no action');` : ''}
    ${kind === 'permission' ? `qaAssert(hint.querySelector('[onclick*="fullDiskAccess"]'),'permission links to Full Disk Access');` : ''}
    ` : `await qaEn('warnings ${kind}',async()=>{});`}
    hint.open=true;
    switchModule('clean');
  `);
  Object.assign(scenarios.at(-1), { width: 1060, height: 760 });
}
add('warnings-empty-state-limit', `
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[],readWarnings:[{path:qaFixture.homePath+'/Library/Caches/Very Large Cache',reason:'x',kind:'limit'}]});
  switchModule('clean');await qaSettle();
  qaAssert(document.getElementById('heroHeadline').textContent.includes('权限正常；1 个较大目录只测量了部分体积'),'an empty list with only limit warnings never says permission is missing: '+document.getElementById('heroHeadline').textContent);
`);
add('warnings-system-only-not-in-headline', `
  onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[],readWarnings:[{path:qaFixture.homePath+'/Library/Caches/SystemProtected',reason:'x',kind:'system'}]});
  switchModule('clean');await qaSettle();
  qaAssert(!/测量|权限/.test(document.getElementById('heroHeadline').textContent),'system-protected locations are not counted in the headline: '+document.getElementById('heroHeadline').textContent);
`);
// 清理之后：本地先结算、顶栏安静地显示刷新态、不切模块、不复活已移走的行；兜底重扫只发一次。
for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en']) add(`refresh-after-trash-${theme}-${lang}`, `
  document.documentElement.dataset.theme='${theme}';${tierSetup}switchModule('clean');await qaSettle();
  ${lang === 'en' ? "qaEnglishFixture();I18N.setLang('en',false);await qaSettle();" : ''}
  const modBefore=STATE.module;
  openConfirmSheet();executeConfirmedClean();
  const req=__qa.actions.find(a=>a.action==='trashRealPaths');
  onNativeTrashResult({requestId:req.requestId,moved:req.paths.map(p=>({original:p,trashed:'/trash'+p})),movedCount:req.paths.length,failed:[]});
  await qaSettle();
  qaAssert(STATE.module===modBefore,'refresh never switches module');
  ${lang === 'zh' ? `qaAssert(document.getElementById('scanSourceBadge').textContent==='正在刷新扫描结果','the header says the scan is refreshing');` : ''}
  qaAssert(document.getElementById('moduleStage').getAttribute('aria-busy')==='true','the stage is marked busy while refreshing');
  qaAssert(STATE.cleanGroups.filter(g=>g.tier==='safe').every(g=>g.cleaned||g.sizeGb===0),'trashed rows are settled locally before any rescan returns');
  ${lang === 'en' ? `await qaEn('refreshing',async()=>{});qaAssert(document.getElementById('scanSourceBadge').textContent==='Refreshing scan results','English refreshing badge');` : ''}
  // 迟到的旧扫描结果（里面还有已移走的路径）不能复活它们。
  onNativeRealScanComplete(structuredClone(tp));await qaSettle();
  qaAssert(STATE.cleanGroups.filter(g=>g.tier==='safe').every(g=>g.cleaned||g.sizeGb===0||g.subpaths.every(sp=>sp.cleaned)),'a stale scan cannot resurrect rows trashed after it began');
  qaAssert(refreshing===true,'still refreshing: the stale scan began before the move');
  // Go 的新扫描开始并返回：刷新态结束，结果原样采用。
  const fresh=structuredClone(tp);fresh.cleanGroups=fresh.cleanGroups.filter(g=>g.tier!=='safe');
  onNativeRealScanStarted({});onNativeRealScanComplete(fresh);await qaSettle();
  qaAssert(refreshing===false,'the authoritative scan ends the refreshing state');
  qaAssert(document.getElementById('scanSourceBadge').textContent!==${lang === 'zh' ? "'正在刷新扫描结果'" : "'Refreshing scan results'"},'badge leaves the refreshing state');
  endRefreshing();
`);
add('refresh-fallback-single-rescan', `
  ${tierSetup}switchModule('clean');await qaSettle();
  openConfirmSheet();executeConfirmedClean();
  const req=__qa.actions.find(a=>a.action==='trashRealPaths');
  onNativeTrashResult({requestId:req.requestId,moved:[{original:req.paths[0],trashed:'/trash/a'}],movedCount:1,failed:[]});
  scheduleRefresh([req.paths[1]]);scheduleRefresh([req.paths[2]]);
  __qa.actions=[];
  await new Promise(r=>setTimeout(r,REFRESH_DEBOUNCE_MS+300));
  qaAssert(__qa.actions.filter(a=>a.action==='requestRealSystemScan').length===1,'back-to-back operations cause exactly one fallback rescan, got '+__qa.actions.filter(a=>a.action==='requestRealSystemScan').length);
  endRefreshing();
`);
// 系统加速：诊断清单（需处理 / 需确认 / 无需处理 / 暂不处理 / 不可用）与执行回执。
const optimizePlan = [
  { id: 'cache_refresh', name: '刷新缩略图与图标缓存', detail: '重建 Quick Look 缩略图与图标服务缓存', status: 'needed', reason: '缩略图和图标缓存可以随时重建，刷新后预览会重新生成', tier: 'safe', undo: '无需撤销，缓存会按需重建', checked: true, runnable: true },
  { id: 'saved_state_cleanup', name: '清理旧的应用窗口状态', detail: '把 30 天以上没动过的应用窗口状态移入废纸篓', status: 'needed', reason: '有 3 个超过 30 天的应用窗口状态，移入废纸篓后应用会按需重新生成', tier: 'safe', undo: '在这里点撤销，或在访达的废纸篓里放回原处', checked: true, runnable: true, items: ['~/Library/Saved Application State/com.example.one.savedState', '~/Library/Saved Application State/com.example.two.savedState', '~/Library/Saved Application State/com.example.three.savedState'] },
  { id: 'prevent_network_dsstore', name: '禁止在网络与 U 盘上写 .DS_Store', detail: '设置 Finder 偏好，不再在网络共享和 U 盘上生成 .DS_Store', status: 'needed', reason: 'Finder 现在还会在网络共享和 U 盘上生成 .DS_Store', tier: 'safe', undo: '在这里点撤销，会恢复成设置前的值', checked: true, runnable: true },
  { id: 'login_items_audit', name: '检查失效的登录项', detail: '核对登录项指向的应用是否还在，只报告，不修改', status: 'needed', reason: '核对登录项指向的应用是否还在；首次检查时 macOS 可能询问是否允许 orbit 控制“系统事件”', tier: 'review', undo: '不改动任何东西，无需撤销', checked: false, runnable: true },
  { id: 'sqlite_vacuum', name: '整理邮件、Safari 与信息的数据库', detail: '先做完整性检查，再压缩数据库文件，不删除内容', status: 'skipped', reason: 'Mail, Safari 正在运行，数据库可能被占用，暂不整理', tier: 'protected', unlock: '退出 Mail, Safari 后重新扫描即可整理这些数据库', undo: '无需撤销，数据库内容不变', checked: false, runnable: false },
  { id: 'fix_broken_configs', name: '修复损坏的偏好设置', detail: '把无法读取的第三方偏好设置文件移入废纸篓，应用下次启动会重新生成', status: 'clear', reason: '第三方偏好设置文件都正常', tier: 'safe', undo: '在这里点撤销，或在访达的废纸篓里放回原处', checked: false, runnable: false },
  { id: 'network_optimization', name: '刷新 DNS 缓存', detail: '清空系统 DNS 缓存', status: 'unavailable', reason: '需要管理员权限，orbit 不执行', tier: 'protected', undo: '不执行，没有改动', checked: false, runnable: false },
  { id: 'quarantine_cleanup', name: '清理下载隔离记录', detail: '清除 Gatekeeper 的下载追踪历史', status: 'unavailable', reason: '会直接删除数据库里的记录，无法放进废纸篓还原，orbit 不执行', tier: 'protected', undo: '不执行，没有改动', checked: false, runnable: false },
];
const optimizeReceipts = [
  { id: 'cache_refresh', ok: true, outcome: 'applied', summary: '缩略图与图标缓存已刷新', undo: '无需撤销，缓存会按需重建', canUndo: false },
  { id: 'saved_state_cleanup', ok: true, outcome: 'attention', summary: '已把 2 项移入废纸篓，另有 1 项没有处理', details: ['~/Library/Saved Application State/com.example.one.savedState', '~/Library/Saved Application State/com.example.two.savedState'], failed: [{ path: '~/Library/Saved Application State/com.example.three.savedState', error: '这些项目都没能移入废纸篓' }], undo: '在这里点撤销，或在访达的废纸篓里放回原处', canUndo: true },
  { id: 'prevent_network_dsstore', ok: true, outcome: 'applied', summary: '已设置 2 项 Finder 偏好', details: ['com.apple.desktopservices DSDontWriteNetworkStores'], undo: '在这里点撤销，会恢复成设置前的值', canUndo: true },
];
const optimizeLoad = `STATE.optimize.status==='loading'||requestOptimizePlan();onNativeOptimizePlan({requestId:STATE.optimize.planId,items:${JSON.stringify(optimizePlan)}});`;
const optimizeChecks = `const rows=[...document.querySelectorAll('[data-optimize-task]')];qaAssert(rows.length===8,'every task is listed');qaAssert(rows.filter(r=>r.querySelector('input[type=checkbox]')).length===4,'only runnable tasks have a checkbox');qaAssert(STATE.optimize.items.filter(i=>i.runnable&&STATE.optimize.sel[i.id]).map(i=>i.id).join()==='cache_refresh,saved_state_cleanup,prevent_network_dsstore','safe tasks are checked, the review task is not');qaAssert(document.getElementById('primaryBtnText').textContent.length>0,'primary button has text');const tLefts=rows.map(r=>r.querySelector('.row-title').getBoundingClientRect().left);const lCenters=rows.map(r=>{const b=r.querySelector('.opt-lead').getBoundingClientRect();return b.left+b.width/2;});qaAssert(Math.max(...tLefts)-Math.min(...tLefts)<=0.5,'optimize titles align vertically across checkbox, dot, and lock rows');qaAssert(Math.max(...lCenters)-Math.min(...lCenters)<=0.5,'optimize leading indicators share one center axis');rows.forEach(r=>{const l=r.querySelector('.opt-lead').getBoundingClientRect();const tt=r.querySelector('.row-title').getBoundingClientRect();qaAssert(Math.abs((l.top+l.height/2)-(tt.top+tt.height/2))<=1.5,'optimize leading indicator aligns with title center');});`;
const optimizeReceiptStep = `STATE.optimize.receipts=Object.fromEntries(${JSON.stringify(optimizeReceipts)}.map(r=>[r.id,r]));renderModule();qaAssert(document.querySelectorAll('[data-optimize-receipt]').length===3,'each run task shows a receipt');qaAssert(document.querySelectorAll('[data-optimize-receipt] button').length===2,'only undoable receipts offer undo');`;
for (const theme of ['dark', 'light']) {
  const go = `document.documentElement.dataset.theme='${theme}';switchModule('optimize');${optimizeLoad}`;
  add(`optimize-zh-${theme}`, `${go}${optimizeChecks}`);
  add(`optimize-receipts-zh-${theme}`, `${go}${optimizeChecks}${optimizeReceiptStep}`);
  add(`en-optimize-${theme}`, `${go}await qaEn('optimize',async()=>{});${optimizeChecks}`);
  add(`en-optimize-receipts-${theme}`, `${go}await qaEn('optimize receipts',async()=>{${optimizeReceiptStep}});`);
}
const purgeRootsFixture = `const rootsOf=(paths,custom,error)=>({...structuredClone(qaFixture),purgeRoots:{paths,custom,error:error||''},installerFiles:[
  {id:'i1',name:'Canvas Setup.dmg',location:'~/Downloads',path:'~/Downloads/Canvas Setup.dmg',source:'Downloads',sizeGb:1,size:1073741824,mtime:1761739200,age:'3 个月前',checked:true,tier:'safe'},
  {id:'i2',name:'Tool.pkg',location:'~/Library/Caches/Homebrew/downloads',path:'~/Library/Caches/Homebrew/downloads/Tool.pkg',source:'Homebrew',sizeGb:0.4,size:429496729,mtime:1761739200,age:'3 个月前',checked:true,tier:'safe'},
  {id:'i3',name:'Archive.zip',location:'~/Desktop',path:'~/Desktop/Archive.zip',source:'Desktop',sizeGb:0.2,size:214748364,mtime:1761739200,age:'3 个月前',checked:false,tier:'review',reason:'压缩包里含有安装程序，但也可能是你想留的资料，请确认后再清理'}]});`;
for (const [state, args, extra] of [['default', "['~/Projects','~/GitHub'],false", "qaAssert(document.querySelector('.purge-roots summary').textContent.includes('2'),'summary counts the real roots');qaAssert(!document.querySelector('.purge-roots .row-remove'),'default roots cannot be removed');"],
  ['custom', "['~/Work/app-one','~/Work/app-two'],true", "qaAssert(document.querySelectorAll('.purge-roots .row-remove').length===2,'custom roots can be removed');"],
  ['error', "[],false,'无法读取 ~/.config/mole/purge_paths，已停止扫描构建产物：permission denied'", "qaAssert(document.querySelector('.purge-roots').open,'a read failure opens the control');"]])
  for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en'])
    scenarios.push({ name: `purge-roots-${state}-${lang}-${theme}`, width: 1380, height: 860, script: `qaReset();document.documentElement.dataset.theme='${theme}';${purgeRootsFixture}onNativeRealScanComplete(rootsOf(${args}));switchModule('purge');const d=document.querySelector('.purge-roots');qaAssert(d,'scan folders control renders');d.open=true;STATE.purgeRootsOpen=true;${extra}qaAssert(document.getElementById('moduleStage').textContent.includes('Homebrew'),'installer source shows per row');${lang === 'en' ? "await qaEn('purge roots " + state + "',async()=>{document.querySelector('.purge-roots').open=true;});" : ''}` });
add('purge-roots-bridge', `${purgeRootsFixture}onNativeRealScanComplete(rootsOf(['~/Projects'],false));switchModule('purge');document.getElementById('purgeRootInput').value='relative/dir';addPurgeRootInput();qaAssert(!__qa.actions.some(a=>a.action==='addPurgeRoot'),'relative paths never reach Go');document.getElementById('purgeRootInput').value='~/Work/app';addPurgeRootInput();const add=__qa.actions.find(a=>a.action==='addPurgeRoot');qaAssert(add&&add.path==='~/Work/app','add sends the typed path');onNativePurgeRootsChanged({ok:true,action:'addPurgeRoot',path:'~/Work/app',purgeRoots:{paths:['~/Work/app'],custom:true,error:''}});qaAssert(STATE.purgeRoots.custom&&STATE.purgeRoots.paths[0]==='~/Work/app','receipt drives the list');removePurgeRootIdx(0);qaAssert(__qa.actions.some(a=>a.action==='removePurgeRoot'),'remove sends a bridge action');`);
add('purge-installer-identity', `${purgeRootsFixture}onNativeRealScanComplete(rootsOf(['~/Projects'],false));switchModule('purge');STATE.installerFiles[2].checked=true;openConfirmSheet();executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='trashRealPaths');qaAssert(req,'trash request is sent');const key=req.paths.find(p=>p.endsWith('Canvas Setup.dmg'));qaAssert(key&&req.identities[key]&&req.identities[key].size===1073741824&&req.identities[key].mtime===1761739200,'installer identity travels with the request');`);
// App slimming and config references.
const slimApp = (id, name, version, intelBytes, intelSize, tier, reason, extra = {}) => ({ id, name: name + '.app', appPath: '/Applications/' + name + '.app', icon: '', bundleId: 'com.fixture.' + id, version, intelBytes, intelSize, intelGb: intelBytes / 1e9, files: 3, tier, reason, running: false, identity: id + '-identity', ...extra });
const slimReview = '原应用会移入废纸篓，瘦身后的副本只保留 Apple 芯片代码；应用更新会带回 Intel 代码。';
const slimScan = {
  apps: [
    slimApp('canvas', 'Canvas Editor', '3.2.1', 612e6, '612 MB', 'review', slimReview),
    slimApp('notes', 'Pixel Notes', '1.9.0', 148e6, '148 MB', 'review', slimReview),
    slimApp('legacy', 'Legacy Studio', '5.0', 96e6, '96 MB', 'protected', '已设为使用 Rosetta 打开，保持原状'),
    slimApp('helper', 'Canvas Helper Pro', '2.4', 74e6, '74 MB', 'protected', '应用正在运行', { running: true, unlock: '退出 Canvas Helper Pro 后重新扫描即可瘦身' }),
    slimApp('suite', 'Vendor Suite', '24.1', 51e6, '51 MB', 'protected', 'Adobe 的应用需要使用厂商官方的卸载程序，不处理'),
  ],
  noIntel: 7, unavailable: '',
};
const slimAfter = { ...slimScan, apps: slimScan.apps.filter(a => a.id !== 'canvas') };
const slimOutcome = { requested: 2, freedBytes: 612e6, freed: '612 MB', results: [
  { path: '/Applications/Canvas Editor.app', name: 'Canvas Editor.app', slimmed: true, reason: '', freedBytes: 612e6, freed: '612 MB', trashed: '/Users/test/.Trash/Canvas Editor.app' },
  { path: '/Applications/Pixel Notes.app', name: 'Pixel Notes.app', slimmed: false, reason: '瘦身后的签名检查没有通过', freedBytes: 0, freed: '', trashed: '' },
] };
const configRefs = [
  { file: '~/.zshrc', line: 12, path: '/Applications/Canvas Editor 0.app/Contents/MacOS' },
  { file: '~/.claude/settings.json', line: 34, path: '/Applications/Canvas Editor 0.app' },
  { file: '~/.config/fish/config.fish', line: 3, path: '/Applications/Canvas Editor 0.app/Contents/Resources/bin' },
];
const services = {
  stopped: [{ label: 'com.canvas.editor.agent', kind: 'agent' }, { label: 'com.canvas.editor.launcher', kind: 'helper' }],
  reloaded: [],
  failed: [{ label: 'com.canvas.editor.sync', error: 'launchctl 未能停止这个后台服务', detail: 'Boot-out failed: 5: Input/output error' }],
  casks: [{ app: 'Canvas Editor.app', token: 'canvas-editor', command: 'brew uninstall --cask canvas-editor' }],
  loginItemsManual: true,
};
const servicesReloaded = { ...services, stopped: [], reloaded: ['com.canvas.editor.agent'], failed: [], casks: [] };
const slimPrep = (theme, lang) => `document.documentElement.dataset.theme='${theme}';servicesReceipt=null;Object.assign(SLIM,{scan:null,loading:false,requestId:'',error:false,checked:{},receipt:null,applying:''});configRefsReceipt=null;switchModule('software');setSoftwarePanelMode('slim');qaAssert(__qa.actions.some(a=>a.action==='scanSlim'&&a.requestId),'slim scan is correlated');onNativeSlimScan({requestId:SLIM.requestId,scan:${JSON.stringify(slimScan)}});${lang === 'en' ? "qaEnglishFixture();I18N.setLang('en',false);await qaSettle();" : ''}`;
const slimWalk = (lang, label) => lang === 'en' ? `await qaEn('${label}',async()=>{});` : 'await qaSettle();';
const slimKinds = {
  list: lang => `qaAssert(document.querySelectorAll('[data-slim-app]').length===5,'five rows');qaAssert(document.querySelector('[data-slim-app="legacy"] input').disabled&&document.querySelector('[data-slim-app="helper"] input').disabled,'protected apps cannot be checked');qaAssert(!SLIM.checked.canvas,'nothing is checked by default');toggleSlimCheck('canvas');toggleSlimCheck('notes');qaAssert(slimSelected().length===2,'two selected');qaAssert(document.querySelectorAll('[data-slim-app] [data-tier-note]').length===5,'every row says why');${slimWalk(lang, 'slim list')}`,
  confirm: lang => `toggleSlimCheck('canvas');toggleSlimCheck('notes');openSlimConfirm();${slimWalk(lang, 'slim confirm')}qaAssert(document.getElementById('confirmModal').classList.contains('open'),'modal open');qaAssert(document.querySelectorAll('#confirmModalItemsList .confirm-entry').length===2,'both apps previewed');qaAssert(document.getElementById('confirmModalSummary').textContent.includes('Intel'),'summary says an update brings Intel code back');`,
  receipt: lang => `toggleSlimCheck('canvas');toggleSlimCheck('notes');openSlimConfirm();executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='slimApps');qaAssert(req&&req.requestId&&req.paths.length===2&&req.identities['/Applications/Canvas Editor.app']==='canvas-identity','slim request carries paths and identities');onNativeSlimResult({requestId:req.requestId,outcome:${JSON.stringify(slimOutcome)}});onNativeSlimScan({requestId:SLIM.requestId,scan:${JSON.stringify(slimAfter)}});${slimWalk(lang, 'slim receipt')}qaAssert(document.querySelectorAll('[data-slim-result="ok"]').length===1&&document.querySelectorAll('[data-slim-result="skip"]').length===1,'receipt shows one slimmed and one skipped');qaAssert(document.querySelectorAll('[data-slim-app]').length===4,'list is rescanned');`,
  config: lang => `switchModule('software');setSoftwarePanelMode('apps');toggleAppCheck(0);openConfirmSheet();executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='trashRealPaths');qaAssert(req.configRefs===true,'software uninstall asks for config references');onNativeTrashResult({requestId:req.requestId,moved:req.paths.map(p=>({original:p,trashed:'/trash'+p})),movedCount:req.paths.length,failed:[],configRefs:${JSON.stringify(configRefs)}});${slimWalk(lang, 'config refs receipt')}qaAssert(document.querySelectorAll('#configRefsCard [data-config-ref]').length===3,'card lists every reference');qaAssert(!document.getElementById('configRefsCard').textContent.includes('export'),'no file content is shown');`,
  services: lang => `switchModule('software');setSoftwarePanelMode('apps');toggleAppCheck(0);openConfirmSheet();executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='trashRealPaths');onNativeTrashResult({requestId:req.requestId,moved:req.paths.map(p=>({original:p,trashed:'/trash'+p})),movedCount:req.paths.length,failed:[],services:${JSON.stringify(services)}});${slimWalk(lang, 'uninstall services receipt')}const card=document.getElementById('servicesCard');qaAssert(card&&card.querySelectorAll('[data-service-line]').length===4,'card lists stopped, failed, Homebrew and login item lines');qaAssert(card.textContent.includes('brew uninstall --cask canvas-editor')&&card.textContent.includes('Input/output error'),'exact command and launchctl words are shown');`,
  serviceshistory: lang => `switchModule('software');setSoftwarePanelMode('apps');toggleAppCheck(0);openConfirmSheet();executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='trashRealPaths');onNativeTrashResult({requestId:req.requestId,moved:req.paths.map(p=>({original:p,trashed:'/trash'+p})),movedCount:req.paths.length,failed:[],services:${JSON.stringify(services)}});switchModule('history');await qaSettle();document.querySelector('.history-record').open=true;document.querySelectorAll('.history-paths').forEach(d=>{if(d.querySelector('[data-service-line]'))d.open=true});${slimWalk(lang, 'history services')}qaAssert(document.querySelectorAll('.history-paths [data-service-line]').length===4,'history entry keeps the service receipt');`,
  servicesrestore: lang => `switchModule('software');setSoftwarePanelMode('apps');toggleAppCheck(0);openConfirmSheet();executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='trashRealPaths');onNativeTrashResult({requestId:req.requestId,moved:req.paths.map(p=>({original:p,trashed:'/trash'+p})),movedCount:req.paths.length,failed:[],services:${JSON.stringify(services)}});switchModule('history');restoreHistorySnapshot(0);const rr=__qa.actions.find(a=>a.action==='restoreTrashSnapshot');qaAssert(rr&&rr.requestId,'restore request sent');onNativeRestoreResult({requestId:rr.requestId,restored:rr.paths,restoredCount:rr.paths.length,failed:[],restarted:['com.canvas.editor.agent'],restartFailed:[]});await qaSettle();${slimWalk(lang, 'restore restarts services')}qaAssert(/${lang === 'en' ? 'background service' : '后台服务'}/.test(document.getElementById('toastBanner').textContent),'toast says the service was loaded again');`,
  servicesreloaded: lang => `switchModule('software');setSoftwarePanelMode('apps');toggleAppCheck(0);openConfirmSheet();executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='trashRealPaths');onNativeTrashResult({requestId:req.requestId,moved:[],movedCount:0,failed:req.paths.map(p=>({path:p,error:'路径不存在'})),services:${JSON.stringify(servicesReloaded)}});${slimWalk(lang, 'services reloaded after a failed move')}qaAssert(document.querySelectorAll('#servicesCard [data-service-line]').length===2,'reloaded and login item lines');`,
  history: lang => `switchModule('software');setSoftwarePanelMode('apps');toggleAppCheck(0);openConfirmSheet();executeConfirmedClean();const req=__qa.actions.find(a=>a.action==='trashRealPaths');onNativeTrashResult({requestId:req.requestId,moved:req.paths.map(p=>({original:p,trashed:'/trash'+p})),movedCount:req.paths.length,failed:[],configRefs:${JSON.stringify(configRefs)}});switchModule('history');await qaSettle();document.querySelector('.history-record').open=true;document.querySelectorAll('.history-paths').forEach(d=>{if(d.textContent.includes('.zshrc'))d.open=true});${slimWalk(lang, 'history config refs')}qaAssert(document.querySelectorAll('.history-paths [data-config-ref]').length===3,'history entry keeps the references');`,
};
for (const lang of ['zh', 'en']) for (const theme of ['dark', 'light']) for (const [kind, body] of Object.entries(slimKinds)) {
  add((lang === 'en' ? 'en-' : '') + 'slim-' + kind + '-' + theme, slimPrep(theme, lang) + body(lang));
  if ((kind === 'list' || kind === 'receipt') && theme === 'light') { add((lang === 'en' ? 'en-' : '') + 'slim-' + kind + '-narrow', slimPrep(theme, lang) + body(lang)); const s = scenarios[scenarios.length - 1]; s.width = 880; s.height = 620; }
}
// Icon contact sheet: every module glyph on its real plates (sidebar gradient, palette/hero wash) at 28 and 56px.
for(const theme of ['light','dark'])for(const lang of ['zh','en']){
  add('slim-icons-404-'+theme+'-'+lang,slimPrep(theme,lang)+`
    const missing='orbit-icon://localhost/0000000000000000.png';SLIM.scan.apps[0].icon=missing;renderModule();
    for(let i=0;i<100&&document.querySelector('img[src="'+missing+'"]');i++)await new Promise(r=>setTimeout(r,20));
    const slot=document.querySelector('[data-slim-app] .app-icon-slot');
    qaAssert(failedAppIcons.has(missing)&&!slot.querySelector('img'),'slim rows remove a missing real icon');
    qaAssert(slot.clientWidth===38&&slot.clientHeight===38&&getComputedStyle(slot.querySelector('.app-icon-fallback')).visibility==='visible','slim rows keep a fixed vector fallback');
  `+(lang==='en'?'await qaEn("slim icon fallback");':''));
  add('status-icons-404-'+theme+'-'+lang,`
    document.documentElement.dataset.theme='${theme}';
    const missing='orbit-icon://localhost/0000000000000000.png',process=STATE.processes[0];
    Object.assign(STATE.appsList[0],{runningPid:process.pid,runningPath:process.path,icon:missing});switchModule('status');
    for(let i=0;i<100&&document.querySelector('img[src="'+missing+'"]');i++)await new Promise(r=>setTimeout(r,20));
    const slot=document.querySelector('[data-pid="'+process.pid+'"] .proc-icon-slot');
    qaAssert(failedAppIcons.has(missing)&&!slot.querySelector('img'),'process rows remove a missing real icon');
    qaAssert(slot.clientWidth===18&&slot.clientHeight===18&&getComputedStyle(slot.querySelector('.tp-icon-fallback')).visibility==='visible','process rows keep their CPU vector fallback');
  `+(lang==='en'?'await qaEn("process icon fallback");':''));
}
function iconSheet(theme) {
  document.documentElement.dataset.theme = theme;
  const kinds = ['clean', 'ai_moon', 'software', 'optimize', 'analyze', 'status', 'purge', 'history', 'file'];
  const side = (k) => (document.querySelector(`.nav-item[data-mod="${k === 'file' ? 'analyze' : k}"] .nav-svg-icon`) || {}).style.background;
  const cell = (k, px, plate, pad, r, i) => `<span style="display:inline-flex;width:${px}px;height:${px}px;padding:${pad}px;border-radius:${r}px;background:${plate};overflow:hidden">${get_skeuo_svg(k, 'sheet' + px + i + k)}</span>`;
  const rows = [
    ['sidebar 28', (k, i) => cell(k, 28, side(k), 1.5, 7, i)],
    ['sidebar 56', (k, i) => cell(k, 56, side(k), 3, 14, i)],
    ['palette 28', (k, i) => cell(k, 28, MODULE_PLATE[k] || MODULE_PLATE.analyze, 2, 7, i)],
    ['palette 56', (k, i) => cell(k, 56, MODULE_PLATE[k] || MODULE_PLATE.analyze, 4, 14, i)],
    ['sidebar 112', (k, i) => cell(k, 112, side(k), 6, 26, i)],
    ['row 20', (k, i) => `<span style="display:inline-flex;width:20px;height:20px;opacity:.85">${get_skeuo_svg(k, 'sheetrow' + i)}</span>`]
  ];
  const el = document.createElement('div');
  el.id = 'iconSheet';
  el.style.cssText = 'position:fixed;inset:0;z-index:99999;background:var(--bg-window);color:var(--text-secondary);font:11px var(--font-mono,monospace);padding:20px;display:grid;grid-template-columns:90px repeat(' + kinds.length + ',1fr);gap:14px 8px;align-items:center;justify-items:center';
  el.innerHTML = '<span></span>' + kinds.map((k) => `<span>${k}</span>`).join('') + rows.map(([label, fn]) => `<span>${label}</span>` + kinds.map((k, i) => fn(k, i)).join('')).join('');
  document.body.appendChild(el);
}
const noSheet = 'window.isNativeMacApp=false;';
// Trash in flight / just resolved: the submitting module locks, then rows leave the list from the receipt before the rescan lands.
const trashSubmit = `onNativeRealScanComplete({...structuredClone(qaFixture),cleanGroups:[structuredClone(qaFixture.cleanGroups[0])]});switchModule('clean');openConfirmSheet();executeConfirmedClean();const request=__qa.actions.find(a=>a.action==='trashRealPaths');qaAssert(request,'confirmation posts a request');`;
const trashPendingAsserts = `qaAssert('trashBusy' in document.getElementById('moduleStage').dataset,'stage is marked busy');qaAssert([...document.querySelectorAll('#moduleStage button, #moduleStage input')].every(el=>el.disabled),'every control in the submitting module is really disabled');qaAssert(document.querySelectorAll('#moduleStage [data-moving] .moving-note').length>0,'moving rows say so in place');qaAssert(document.getElementById('primaryBtnText').closest('button').getAttribute('aria-busy')==='true','primary action is aria-busy');`;
const trashResolved = reason => `onNativeTrashResult({requestId:request.requestId,moved:request.paths.slice(0,-1).map(p=>({original:p,trashed:'/trash'+p})),movedCount:request.paths.length-1,failed:[{path:request.paths[request.paths.length-1],error:${JSON.stringify(reason)}}]});qaAssert(!pendingTrashRequests.size,'receipt settles the request');qaAssert(document.getElementById('scanSourceBadge').textContent===t('正在刷新扫描结果'),'header says it is refreshing until the rescan lands');qaAssert(!('trashBusy' in document.getElementById('moduleStage').dataset),'module unlocks on the receipt');qaAssert(document.getElementById('moduleStage').textContent.includes(${JSON.stringify(reason)}),'failed path keeps its reason');`;
for (const theme of ['dark', 'light']) for (const lang of ['zh', 'en']) {
  const en = lang === 'en';
  const run = (body, label) => `qaReset();document.documentElement.dataset.theme='${theme}';${en ? `await qaEn('${label}',async()=>{});` : ''}${trashSubmit}${body}${en ? `await qaEn('${label}',async()=>{});` : ''}`;
  scenarios.push({ name: `${lang}-trash-pending-${theme}`, width: 1380, height: 860, script: noSheet + run(trashPendingAsserts, 'trash pending') });
  scenarios.push({ name: `${lang}-trash-resolved-${theme}`, width: 1380, height: 860, script: noSheet + run(trashResolved(en ? 'Fixture: read denied' : '隔离测试：读取被拒绝'), 'trash resolved') });
}
scenarios.push({ name: 'zh-trash-timeout-dark', width: 1380, height: 860, script: `${noSheet}qaReset();document.documentElement.dataset.theme='dark';${trashSubmit}[...pendingTrashRequests.values()].forEach(p=>{p.timedOut=true});renderModule();qaAssert(document.getElementById('heroDesc').textContent.includes('45'),'timeout explains why the module stays locked');` });
scenarios.push({ name: 'zh-trash-refreshing-empty-light', width: 1380, height: 860, script: `${noSheet}qaReset();document.documentElement.dataset.theme='light';${trashSubmit}onNativeTrashResult({requestId:request.requestId,moved:request.paths.map(p=>({original:p,trashed:'/trash'+p})),movedCount:request.paths.length,failed:[]});qaAssert(document.getElementById('moduleStage').textContent.includes('正在刷新扫描结果')||document.querySelector('.top-header').textContent.includes('正在刷新扫描结果'),'moved-everything state says it is refreshing, not empty');qaAssert(!document.getElementById('moduleStage').textContent.includes('未发现可清理项目'),'no false empty claim');` });
const worktreeSource = '~/code/shimo/zebra';
const worktreePath = worktreeSource + '-fix-sdk-subscription-event-routing';
const worktreeRows = [
  [worktreePath, worktreeSource, 1.5, 'review', 'fix/sdk-subscription-event-routing'],
  [worktreeSource + '-finished-task', worktreeSource, 0.2, 'review', 'fix/finished-task'],
  [worktreeSource + '-unfinished-task', worktreeSource, 0.4, 'protected', 'fix/unfinished-task'],
  ['~/.codex/worktrees/task/photo-manage', '~/code/github/photo-manage', 0.3, 'review', 'task/photo'],
].map(([path, source, size, tier, branch], i) => ({
  ...group('worktree-' + i, path.split('/').pop(), path, size, tier),
  sourceProject: source, worktreePath: path, branch, wholeWorktree: true, tool: 'Git 工作树', band: '关联工作树',
  gitState: tier === 'protected' ? '存在未提交或未跟踪内容，保留工作成果' : '工作区干净；未核验提交与会话状态',
  reason: tier === 'protected' ? '存在未提交或未跟踪内容，保留工作成果' : '工作区干净；确认任务已结束、不再需要此工作树后，可移入废纸篓。源仓库与提交保留',
  impact: '整个工作树移入废纸篓；源仓库、分支与提交保留，历史记录可原路还原。请先确认任务已结束。',
  items: 1, filesCount: '12 个文件 · 1 个路径', checked: false, subpaths: [{ path, sizeGb: size, tier, checked: false, isDir: true }],
}));
worktreeRows.splice(1, 0, ...[['node_modules', 1.4], ['build', 0.05]].map(([name, size]) => ({
  ...group('worktree-artifact-' + name, name, worktreePath + '/' + name, size),
  sourceProject: worktreeSource, worktreePath, branch: 'fix/sdk-subscription-event-routing', tool: 'Git 工作树', band: '依赖与构建产物',
  filesCount: '12 个文件 · 1 个路径',
  impact: '仅将选中的依赖与构建产物移入废纸篓；工作树、源码与提交保留。',
  subpaths: [{ path: worktreePath + '/' + name, sizeGb: size, tier: 'safe', checked: true, isDir: true }],
})));
worktreeRows.push({ ...fixture.aiMoonBands[0], checked: false, subpaths: fixture.aiMoonBands[0].subpaths.map(path => ({ ...path, checked: false })) });
const worktreeSetup = `onNativeRealScanComplete({...structuredClone(qaFixture),aiMoonBands:${JSON.stringify(worktreeRows)}});switchModule('ai_moon');`;
const openWorktreeSource = `document.querySelector('[data-ai-project="${worktreeSource}"] summary').click();await new Promise(r=>setTimeout(r,20));`;
for (const [theme, lang, width] of [['dark', 'zh', 1380], ['light', 'zh', 1380], ['light', 'en', 880]]) {
  add('ai-worktree-source-groups-' + lang + '-' + theme, `document.documentElement.dataset.theme='${theme}';${worktreeSetup}
    qaAssert(document.querySelectorAll('[data-ai-project]').length===2,'worktrees are grouped by their source repository');
    qaAssert(!document.querySelector('[data-ai-project="${worktreeSource}"]').open,'source groups start collapsed');
    ${openWorktreeSource}
    qaAssert(STATE.aiProjectsOpen.includes('${worktreeSource}'),'native details toggle saves expansion state');
    selectMoonRow(0);
    qaAssert(document.querySelector('[data-ai-project="${worktreeSource}"]').open,'inspecting a worktree preserves its open source group');
    qaAssert(document.querySelectorAll('[data-ai-project="${worktreeSource}"] .ai-worktree-rows > .ai-worktree').length===3,'each worktree has one main record');
    qaAssert(document.querySelectorAll('.ai-worktree-artifact-rows .list-row').length===2,'artifact rows are nested inside one worktree');
    qaAssert(document.querySelectorAll('.ai-inspector-artifacts .list-row').length===2,'whole-worktree inspection includes its artifact details');
    let details=document.querySelector('.ai-worktree-artifacts');
    qaAssert(!details.open,'internal artifact details start collapsed');
    details.querySelector('summary').click();await new Promise(r=>setTimeout(r,20));
    qaAssert(STATE.aiProjectsOpen.includes('${worktreePath}'),'artifact expansion is saved');
    details.querySelector('summary').click();await new Promise(r=>setTimeout(r,20));selectMoonRow(0);
    qaAssert(!document.querySelector('.ai-worktree-artifacts').open,'artifact collapse survives selecting the main record');
    document.querySelector('.ai-worktree-artifacts summary').click();await new Promise(r=>setTimeout(r,20));
    qaAssert(STATE.aiMoonBands.filter(row=>row.wholeWorktree).every(row=>!row.checked),'whole worktrees are never preselected');
    qaAssert(aiMeasuredGb(STATE.aiMoonBands).toFixed(2)==='3.40','the checkout and its artifacts are measured once');
    qaAssert(document.querySelector('[data-ai-measured]').textContent.includes('3.40 GB'),'coverage reports the deduplicated size');
    const tiers=tierSummary(STATE.aiMoonBands);
    qaAssert((tiers.safe.gb+tiers.review.gb+tiers.protected.gb).toFixed(2)==='3.40','tier subtotals match the deduplicated measurement');
    toggleMoonCheck(4);qaAssert(!STATE.aiMoonBands[4].checked,'dirty worktree selection stays blocked');
    ${lang === 'en' ? "await qaEn('worktree source groups');" : ''}
    ${width === 880 ? "document.querySelector('.ai-worktree-artifacts').scrollIntoView({block:'center'});" : ''}
  `);
  Object.assign(scenarios.at(-1), { width, height: width === 880 ? 620 : 860 });
}
add('ai-worktree-whole-confirmation', `${worktreeSetup}${openWorktreeSource}
  document.querySelector('.ai-worktree-rows [onclick="selectMoonRow(0)"] input').click();
  qaAssert(STATE.aiMoonBands[0].checked&&STATE.aiMoonBands.slice(1,3).every(row=>!row.checked),'selecting the whole checkout clears all artifact selections');
  qaAssert(STATE.aiMoonBands.slice(1,3).every(row=>row.subpaths.every(path=>!path.checked)),'overlapping child paths are cleared too');
  openConfirmSheet();
  qaAssert(document.getElementById('confirmModal').classList.contains('open'),'the real confirmation sheet opens');
  qaAssert(confirmedClean.entries.length===1&&confirmedClean.entries[0].sizeGb===1.5,'confirmation includes the complete checkout size');
  qaAssert(confirmedClean.entries[0].paths.join()===absolutePath('${worktreePath}'),'confirmation contains only the whole checkout path');
  qaAssert(document.querySelectorAll('#confirmModalItemsList .confirm-path').length===1,'the modal renders the same path count');
  qaAssert(!__qa.actions.some(action=>action.action==='trashRealPaths'),'preview never moves files');
`);
add('ai-worktree-artifact-confirmation', `${worktreeSetup}${openWorktreeSource}
  document.querySelector('.ai-worktree-rows [onclick="selectMoonRow(0)"] input').click();
  document.querySelector('.ai-worktree-artifacts summary').click();await new Promise(r=>setTimeout(r,20));
  document.querySelector('.ai-worktree-artifact-rows [onclick="selectMoonRow(1)"] input').click();
  qaAssert(STATE.aiMoonBands[1].checked&&!STATE.aiMoonBands[0].checked&&!STATE.aiMoonBands[2].checked,'nested artifact selection clears the whole checkout without selecting other artifacts');
  qaAssert(document.querySelector('.ai-worktree-artifacts').open,'selection preserves expanded artifact details');
  selectMoonRow(1);
  qaAssert(document.querySelector('.inspector-content').textContent.includes('node_modules'),'artifact inspection shows the concrete artifact');
  openConfirmSheet();
  qaAssert(confirmedClean.entries.length===1&&confirmedClean.entries[0].sizeGb===1.4,'artifact confirmation counts only the selected dependency');
  qaAssert(confirmedClean.entries[0].paths.join()===absolutePath('${worktreePath}/node_modules'),'artifact confirmation preserves the checkout');
  qaAssert(!__qa.actions.some(action=>action.action==='trashRealPaths'),'artifact preview never moves files');
`);
add('ai-worktree-source-branch-search', `${worktreeSetup}${openWorktreeSource}
  handleSearch('${worktreeSource}');
  qaAssert(document.querySelectorAll('[data-ai-project]').length===1,'source search excludes other repositories');
  handleSearch('sdk-subscription-event-routing');
  qaAssert(document.querySelector('[data-ai-project="${worktreeSource}"]').open,'search preserves source expansion');
  qaAssert(document.querySelectorAll('.ai-worktree-rows > .ai-worktree').length===1,'branch search retains one checkout record');
  qaAssert(document.querySelector('.ai-worktree-artifacts').open&&document.querySelectorAll('.ai-worktree-artifact-rows .list-row').length===2,'branch search reveals nested artifacts');
  selectMoonRow(1);toggleMoonSubpathCheck(1,0);
  qaAssert(!STATE.aiMoonBands[0].checked,'artifact-only selection cannot select the whole checkout');
`);
Object.assign(scenarios.at(-1), { width: 880, height: 620 });
add('ai-worktree-tier-filters', `${worktreeSetup}
  setAIFilter('safe');
  qaAssert(document.querySelector('[data-ai-project="${worktreeSource}"]').open&&document.querySelector('.ai-worktree-artifacts').open,'safe filter reveals matching internal artifacts');
  qaAssert(document.querySelectorAll('.ai-worktree-rows > .ai-worktree').length===1&&document.querySelectorAll('.ai-worktree-artifact-rows .list-row').length===2,'artifact filter retains its checkout as context');
  qaAssert(STATE.aiMoonBands[0].tier==='review'&&!STATE.aiMoonBands[0].checked,'context parent keeps its own review tier');
  selectMoonRow(1);qaAssert(STATE.selectedMoonIdx===1,'filtered artifact inspection retains its index');
  setAIFilter('review');
  qaAssert(document.querySelectorAll('.ai-worktree-rows > .ai-worktree').length===3&&!document.querySelector('.ai-worktree-artifacts'),'review filter only lists matching checkouts');
  setAIFilter('protected');
  qaAssert(document.querySelectorAll('.ai-worktree-rows > .ai-worktree').length===1&&!document.querySelector('.ai-worktree-rows input'),'protected filter retains locked unfinished worktrees');
  setAIFilter('all');selectMoonRow(0);
`);
add('ai-worktree-partial-measurement', `${worktreeSetup}
  STATE.aiMoonBands[0].sizeGb=STATE.aiMoonBands[0].subpaths[0].sizeGb=1;STATE.aiMoonBands[0].partial=true;renderModule();
  qaAssert(document.querySelector('[data-ai-measured]').textContent.includes('3.35 GB'),'larger artifact measurements survive a partial checkout measurement');
  const tiers=tierSummary(STATE.aiMoonBands);
  qaAssert((tiers.safe.gb+tiers.review.gb+tiers.protected.gb).toFixed(2)==='3.35'&&tiers.review.partial,'partial tier totals stay consistent and disclose the lower bound');
  qaAssert(STATE.aiMoonBands[0].sizeGb===1&&selectedSizeGb({...STATE.aiMoonBands[0],checked:true,subpaths:[{...STATE.aiMoonBands[0].subpaths[0],checked:true}]})===1,'subtotal deductions never change the checkout measurement');
  ${openWorktreeSource}
`);
for (const theme of ['light', 'dark']) scenarios.push({ name: 'icons-sheet-' + theme, width: 1300, height: 500, script: `qaReset();(${iconSheet.toString()})('${theme}');` });
for (const [width,height] of [[420,680],[420,560],[360,480]]) for (const theme of ['dark','light']) for (const lang of ['zh','en']) {
  scenarios.push({name:`tray-responsive-${width}x${height}-${theme}-${lang}`,width,height,script:`qaReset();window.isNativeMacApp=true;closeMemoryMaintenance();clearTimeout(window._memoryMaintenanceTimer);clearTimeout(window._cachePurgeStatusTimer);document.documentElement.dataset.theme='${theme}';${compactTraySetup}
    STATE.memory={appGb:12,wiredGb:3,compressedGb:1,cacheGb:6.2};onNativeCachePurgeAuthStatus({passwordless:false,username:'orbit_test'});
    ${lang==='en'?"await qaEn('responsive menu');":'await qaSettle();'}
    for(const passwordless of [false,true]){
      onNativeCachePurgeAuthStatus({passwordless,username:'orbit_test'});await qaSettle();
      const optimize=tray.querySelector('[data-tray-key="memory-tools"]'),settings=tray.querySelector('[data-tray-key="memory-settings"]');
      qaAssert(!settings.disabled&&settings.getAttribute('aria-label')===t('内存管理')&&settings.title===t('内存管理'),'memory settings stay available with an accessible label');
      qaAssert(settings.getBoundingClientRect().width>=24&&settings.getBoundingClientRect().left>=optimize.getBoundingClientRect().right-1,'settings fit beside the optimization button');
      qaAssert([optimize,...optimize.querySelectorAll('.tray-awake-label > span,small')].every(el=>el.scrollWidth<=el.clientWidth+1&&el.scrollHeight<=el.clientHeight+1),'memory title and subtitle wrap without clipping');
      qaAssert(tray.scrollWidth<=tray.clientWidth,'both authorization states fit the menu width');
    }
    qaAssert(document.documentElement.scrollWidth<=document.documentElement.clientWidth&&tray.scrollWidth<=tray.clientWidth,'the menu has no horizontal overflow');
    if(innerHeight>480)qaAssert(tray.querySelector('.tray-footer').getBoundingClientRect().bottom<=innerHeight,'the full footer is visible without scrolling');
    for(const button of tray.querySelectorAll('.tray-actions button,.tray-quick,.tray-footer button')){button.scrollIntoView({block:'nearest'});const r=button.getBoundingClientRect();qaAssert(r.top>=0&&r.bottom<=innerHeight,'all menu actions are reachable');}
  `});
}
const memoryAuthSetup=compactTraySetup+`
  window.isNativeMacApp=true;STATE.memory={appGb:12,wiredGb:3,compressedGb:1,cacheGb:6.2};
  onNativeCachePurgeAuthStatus({passwordless:false,ruleManaged:false,username:'orbit_test'});__qa.actions=[];
`;
const memoryLabelsCheck=`
  const memoryMain=document.querySelector('#memoryMaintenanceStats .memory-overview-main');
  qaAssert(memoryMain?.querySelector('small')?.textContent===t('已用内存'),'the large memory value has an explicit used-memory label');
  qaAssert(memoryMain.querySelector('b').textContent===fmtNum(STATE.memUsedGb,1)+' GiB','the labeled value remains total used memory');
  qaAssert(document.querySelector('#memoryModal .panel-header .runtime-status').textContent===t('内存概览与文件缓存'),'the header distinguishes the memory overview from file cache');
  qaAssert(document.getElementById('memoryMaintenanceStats').textContent.includes(t('文件缓存 {cache} GiB；',{cache:fmtNum(STATE.memory.cacheGb,1)})),'the actual file-cache value remains separate');
`;
for(const [width,height] of [[420,680],[420,560],[360,480]])for(const theme of ['dark','light'])for(const lang of ['zh','en']){
  add(`memory-tools-labels-${width}x${height}-${theme}-${lang}`,memoryAuthSetup+`
    document.documentElement.dataset.theme='${theme}';openMemoryMaintenance();
    ${lang==='en'?"await qaEn('memory labels');":'await qaSettle();'}
    ${memoryLabelsCheck}
    const sheet=document.querySelector('#memoryModal .memory-panel');
    qaAssert(sheet.scrollWidth<=sheet.clientWidth+1,'the memory overview fits narrow windows');
    for(const el of sheet.querySelectorAll('.panel-header,.memory-overview-main,small,b'))qaAssert(el.scrollWidth<=el.clientWidth+1,'memory labels and values do not clip');
  `);Object.assign(scenarios.at(-1),{width,height});
}
for(const lang of ['zh','en']){
  const checkEnglish=lang==='en'?"await qaEn('memory tools');":'await qaSettle();';
  add('memory-tools-settings-passwordless-'+lang,memoryAuthSetup+`
    ${lang==='en'?"qaEnglishFixture();I18N.setLang('en',false);":''}
    onNativeCachePurgeAuthStatus({passwordless:true,ruleManaged:true,username:'orbit_test'});
    for(const [pending,unknown,authPending] of [[false,false,false],[true,false,false],[true,true,false],[false,false,true]]){
      Object.assign(STATE.memoryMaintenance,{pending,unknown});STATE.cachePurgeAuth.pending=authPending;renderMenuBarTrayContent();
      const settings=tray.querySelector('[data-tray-key="memory-settings"]');qaAssert(!settings.disabled,'settings stay enabled during optimization and authorization');
      __qa.actions=[];settings.click();await qaSettle();
      qaAssert(document.getElementById('memoryModal').classList.contains('open'),'passwordless users can reopen memory management');
      ${memoryLabelsCheck}
      qaAssert(document.getElementById('memoryAuthBtn').textContent===t(authPending?'等待 macOS 授权…':'撤销免密授权'),'settings retain the appropriate authorization action');
      qaAssert(__qa.actions.length===1&&__qa.actions[0].action==='requestCachePurgeAuthStatus','opening settings only probes authorization');
      closeMemoryMaintenance();
    }
    Object.assign(STATE.memoryMaintenance,{pending:false,unknown:false});STATE.cachePurgeAuth.pending=false;renderMenuBarTrayContent();${checkEnglish}
  `);Object.assign(scenarios.at(-1),{width:420,height:680});
  add('memory-tools-unconfigured-'+lang,memoryAuthSetup+`
    tray.querySelector('[data-tray-key="memory-tools"]').click();await qaSettle();
    const modal=document.getElementById('memoryModal'),authButton=document.getElementById('memoryAuthBtn');
    qaAssert(modal.classList.contains('open')&&__qa.actions.every(a=>a.action==='requestCachePurgeAuthStatus'),'an unconfigured menu opens details and only performs a read-only probe');
    qaAssert(modal.textContent.includes('仅授权当前用户')&&modal.textContent.includes('/usr/sbin/purge')&&modal.textContent.includes('查看内存进程'),'the optional fixed-command authorization and process entry are visible');
    qaAssert(!authButton.disabled&&document.getElementById('memoryReleaseBtn').textContent.includes('需输入密码'),'explicit authorization is available before release');
    authButton.focus();const sample=structuredClone(qaTelemetry);sample.memory={appGb:12,wiredGb:3,compressedGb:1,cacheGb:7};onNativeRealTelemetry(sample);
    qaAssert(document.getElementById('memoryAuthBtn')===authButton&&document.activeElement===authButton,'live samples preserve the authorization button and its keyboard focus');
    qaAssert(document.getElementById('memoryMaintenanceStats').textContent.includes('7.0 GiB'),'live samples refresh actual cache data');
    ${checkEnglish}
    ${memoryLabelsCheck}
  `);Object.assign(scenarios.at(-1),{width:420,height:680});
  add('memory-tools-auth-actions-'+lang,memoryAuthSetup+`
    openMemoryMaintenance();__qa.actions=[];toggleCachePurgeAuth();toggleCachePurgeAuth();
    let request=__qa.actions.at(-1);qaAssert(request.action==='enablePasswordlessPurge'&&request.confirmed&&__qa.actions.length===1&&document.getElementById('memoryAuthBtn').disabled,'one confirmed enable action disables repeated authorization');
    onNativeCachePurgeAuthStatus({action:request.action,requestId:request.requestId,ok:false,passwordless:false,ruleManaged:false,username:'orbit_test',error:'Fixture failure'});
    qaAssert(!document.getElementById('memoryAuthBtn').disabled&&!STATE.cachePurgeAuth.pending&&STATE.memoryMaintenance.status.includes('Fixture failure'),'an installation error restores the button with the actual cause');
    qaAssert(STATE.cachePurgeAuth.error===''&&!document.getElementById('memoryAuthStatus').textContent.includes('Fixture failure'),'installation failure stays in the operation status');
    toggleCachePurgeAuth();request=__qa.actions.at(-1);onNativeCachePurgeAuthStatus({action:request.action,requestId:request.requestId,ok:false,cancelled:true,passwordless:false,username:'orbit_test',error:'exit status 1: User canceled. (-128)'});
    qaAssert(!STATE.cachePurgeAuth.pending&&STATE.memoryMaintenance.status.includes('已取消'),'cancellation never claims authorization succeeded');
    qaAssert(STATE.cachePurgeAuth.error===''&&!document.getElementById('memoryAuthStatus').textContent.includes('(-128)'),'cancellation does not become a verification failure');
    toggleCachePurgeAuth();request=__qa.actions.at(-1);onNativeCachePurgeAuthStatus({action:request.action,requestId:request.requestId,ok:true,passwordless:true,ruleManaged:true,username:'orbit_test'});
    qaAssert(STATE.cachePurgeAuth.passwordless&&document.getElementById('memoryAuthBtn').textContent.includes('撤销')&&!document.getElementById('memoryReleaseBtn').disabled,'a successful receipt enables revocation and manual release');
    toggleCachePurgeAuth();request=__qa.actions.at(-1);qaAssert(request.action==='disablePasswordlessPurge'&&request.confirmed,'revocation is separately confirmed');
    onNativeCachePurgeAuthStatus({action:request.action,requestId:request.requestId,ok:true,passwordless:false,ruleManaged:false,username:'orbit_test'});
    qaAssert(!STATE.cachePurgeAuth.passwordless&&!STATE.cachePurgeAuth.pending&&!__qa.actions.some(a=>a.action==='releaseFileCache'),'authorization changes never trigger purge automatically');
    ${checkEnglish}
  `);Object.assign(scenarios.at(-1),{width:420,height:680});
  for(const pressure of ['normal','warn']){
    add('memory-tools-small-cache-'+pressure+'-'+lang,memoryAuthSetup+`
      ${lang==='en'?"qaEnglishFixture();I18N.setLang('en',false);":''}
      STATE.memory.cacheGb=0.2;STATE.power.memPressure='${pressure}';onNativeCachePurgeAuthStatus({passwordless:true,username:'orbit_test'});
      const subtitle=tray.querySelector('[data-tray-key="memory-tools"] small').textContent;qaAssert(subtitle.includes('0.2 GiB')&&subtitle.includes(t('${pressure==='normal'?'无需释放':'已免密'}')),'subtitle uses the measured cache and pressure');
      optimizeMemory();qaAssert(!__qa.actions.some(a=>a.action==='releaseFileCache')&&STATE.memoryMaintenance.status.includes('${pressure==='normal'?'无需释放':'高内存进程'}'),'small caches do not trigger an unnecessary purge');
      qaAssert(document.getElementById('toastBanner').textContent.includes(t(STATE.memoryMaintenance.status,STATE.memoryMaintenance.statusArgs)),'small-cache guidance is rendered in the chosen language');
      openMemoryMaintenance();document.getElementById('memoryReleaseBtn').click();const request=__qa.actions.find(a=>a.action==='releaseFileCache');qaAssert(request?.force===true&&request.confirmed,'details permit an explicit forced release');
      onNativeCachePurgeResult({requestId:request.requestId,ok:false,cancelled:true});${checkEnglish}
    `);Object.assign(scenarios.at(-1),{width:420,height:680});
  }
  for(const freed of [1.2,0.03]){
    add('memory-tools-measurements-'+freed+'-'+lang,memoryAuthSetup+`
      onNativeCachePurgeAuthStatus({passwordless:true,username:'orbit_test'});optimizeMemory();optimizeMemory();
      const request=__qa.actions.find(a=>a.action==='releaseFileCache');qaAssert(request?.force===false&&__qa.actions.length===1&&!document.getElementById('memoryModal').classList.contains('open'),'passwordless optimization sends one request without an app dialog');
      onNativeCachePurgeResult({requestId:request.requestId,ok:true,beforeCacheGb:6.2,afterCacheGb:${6.2-freed},freedCacheGb:${freed},method:'sudoers'});
      qaAssert(tray.querySelector('.tray-memory-status').textContent.includes('${freed>=0.05?'已释放约 1.2 GiB':'变化不足 0.1 GiB'}'),'the inline result describes the measured file cache change');
      optimizeMemory();const second=__qa.actions.at(-1);onNativeCachePurgeResult({requestId:second.requestId,ok:false,skipped:true,reason:'cooldown',retryAfterSec:12});
      qaAssert(STATE.memoryMaintenance.statusArgs.seconds===12&&tray.querySelector('.tray-memory-status').textContent.includes('12'),'cooldown remains a skipped operation with an exact retry interval');
      openMemoryMaintenance();document.getElementById('memoryReleaseBtn').click();qaAssert(__qa.actions.at(-1).force===true,'explicit release in details can bypass cooldown');
      onNativeCachePurgeResult({requestId:__qa.actions.at(-1).requestId,ok:true,beforeCacheGb:6.2,afterCacheGb:${6.2-freed},freedCacheGb:${freed}});${checkEnglish}
    `);Object.assign(scenarios.at(-1),{width:420,height:680});
  }
  add('memory-tools-unknown-recovery-'+lang,memoryAuthSetup+`
    onNativeCachePurgeAuthStatus({passwordless:true,username:'orbit_test'});optimizeMemory();const request=__qa.actions.at(-1);
    onNativeCachePurgeResult({requestId:request.requestId,ok:false,unknown:true,error:'Fixture timeout'});
    optimizeMemory();optimizeMemory();let check=__qa.actions.at(-1);qaAssert(check.action==='checkFileCachePurgeStatus'&&__qa.actions.filter(a=>a.action==='checkFileCachePurgeStatus').length===1&&tray.querySelector('[data-tray-key="memory-tools"]').disabled,'unknown requests check once without repeating purge');
    onNativeCachePurgeStatus({requestId:'obsolete',ok:true});qaAssert(STATE.memoryMaintenance.checking,'stale status replies cannot unlock a request');
    onNativeCachePurgeStatus({requestId:check.requestId,ok:true,running:true,pending:false,unknown:true});qaAssert(STATE.memoryMaintenance.unknown&&!STATE.memoryMaintenance.checking,'running purge remains locked while allowing another check');
    optimizeMemory();check=__qa.actions.at(-1);onNativeCachePurgeStatus({requestId:check.requestId,ok:false,error:'Fixture read failure'});qaAssert(STATE.memoryMaintenance.unknown,'a failed status query cannot unlock purge');
    optimizeMemory();check=__qa.actions.at(-1);onNativeCachePurgeStatus({requestId:check.requestId,ok:true,running:false,pending:false,unknown:false});qaAssert(!STATE.memoryMaintenance.unknown&&!STATE.memoryMaintenance.pending&&!tray.querySelector('[data-tray-key="memory-tools"]').disabled,'an absent-process receipt restores explicit optimization');
    qaAssert(__qa.actions.filter(a=>a.action==='releaseFileCache').length===1,'recovery itself never repeats purge');${checkEnglish}
  `);Object.assign(scenarios.at(-1),{width:420,height:680});
}
fs.writeFileSync(dir + '/suite.json', JSON.stringify(scenarios));
console.log(`${scenarios.length} scenarios generated, isolated fixture data only.`);
