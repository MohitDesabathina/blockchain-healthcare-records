import {mkdtempSync,writeFileSync} from 'node:fs';
const folder=mkdtempSync('.runtime/browser-');
console.log(folder);
const server=spawn(resolve('.runtime/relay'+(process.platform==='win32'?'.exe':'')),[],{windowsHide:true,env:{...process.env,RECORDS_TEST:'1'}});
const url=await new Promise((ok,fail)=>{
server.once('error',fail);server.once('exit',()=>fail(Error('server stopped')));
server.stdout.once('data',data=>ok(String(data).trim()));
});
import {spawn} from 'node:child_process';
import {resolve} from 'node:path';
import {setTimeout as sleep} from 'node:timers/promises';
import assert from 'node:assert/strict';

const exe=process.platform==="darwin"?"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome":"C:/Program Files/Google/Chrome/Application/chrome.exe";
const chrome=spawn(exe,[
  '--headless','--disable-gpu','--no-first-run','--disable-background-networking','--disable-sync',
  '--remote-debugging-pipe','--user-data-dir='+resolve(folder+'/profile'),'about:blank'
],{windowsHide:true,stdio:['ignore','ignore','ignore','pipe','pipe']});
let serial=0,buffer='';
const pending=new Map();
chrome.stdio[4].setEncoding('utf8');
chrome.stdio[4].on('data',chunk=>{
  buffer+=chunk;
  while(buffer.includes('\0')){
    const end=buffer.indexOf('\0');
    const packet=JSON.parse(buffer.slice(0,end));
    buffer=buffer.slice(end+1);
    const callback=pending.get(packet.id);
    if(callback)callback(packet);
  }
});
function send(method,params={},sessionId){
  return new Promise((resolve,reject)=>{
    const id=++serial;
    const timeout=setTimeout(()=>reject(Error('Timeout '+method)),8000);
    pending.set(id,packet=>{
      clearTimeout(timeout);
      pending.delete(id);
      if(packet.error)reject(Error(packet.error.message)); else resolve(packet.result);
    });
    chrome.stdio[3].write(JSON.stringify({id,method,params,sessionId})+'\0');
  });
}
try{
  const {targetId}=await send('Target.createTarget',{url:'about:blank'});
  const {sessionId}=await send('Target.attachToTarget',{targetId,flatten:true});
  const page=(method,params)=>send(method,params,sessionId);
  async function read(expression){
    const response=await page('Runtime.evaluate',{expression,returnByValue:true});
    return response.result.value;
  }
  async function waitFor(expression){
    for(let i=0;i<300;i++){
      if(await read(expression))return;
      await sleep(50);
    }
    throw Error('Timeout '+expression);
  }
  async function key(key,code){
    for(const type of ['keyDown','keyUp']){
      await page('Input.dispatchKeyEvent',{type,key,code:key,windowsVirtualKeyCode:code,
        ...(type==='keyDown'&&key==='Enter'?{text:'\r'}:{})});
    }
  }
  async function tab(selector){
    for(let n=0;n<16;n++){
      await key('Tab',9);
      if(await read('document.activeElement.matches('+JSON.stringify(selector)+')')){
        assert.ok(await read('parseFloat(getComputedStyle(document.activeElement).outlineWidth)>=2'),selector);
        return;
      }
    }
    throw Error('Unreachable '+selector);
  }

  async function theme(value){
    await page('Emulation.setEmulatedMedia',{features:[{name:'prefers-color-scheme',value}]});
    await sleep(100);
  }
  async function shot(name){
    const {data}=await page('Page.captureScreenshot',{format:'png',captureBeyondViewport:true});
    writeFileSync(folder+'/'+name+'.png',Buffer.from(data,'base64'));
  }
  const size=(width,height)=>page('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:false});
  const go=url=>page('Page.navigate',{url});
  const until=expression=>waitFor("document.querySelector('fieldset')?.disabled===false && ("+expression+")");
  const role=async org=>{
    await read("(()=>{const el=document.querySelector('#role');el.value='"+org+"';el.dispatchEvent(new Event('change',{bubbles:true}))})()");
    await until("document.querySelector('#role').value==='"+org+"'");
  };
  const click=async(name,expected)=>{
    const text=JSON.stringify(name);
    await until("[...document.querySelectorAll('button')].some(b=>!b.disabled&&b.textContent==="+text+")");
    await read("[...document.querySelectorAll('button')].find(b=>b.textContent==="+text+").click()");
    await until(expected);
  };
  const message=prefix=>"document.querySelector('[role=status]').textContent.startsWith("+JSON.stringify(prefix)+")";
  await size(1100,1020);
  await go(url);
  await until(message('Ready'));
  await tab('#open');await key('Enter',13);
  await until(message('Personal read'));
  await tab('#grant');await key('Enter',13);
  await until(message('Access granted'));
  await until("document.querySelector('.permissions')?.innerText.includes('Active')");
  await shot('patient');
  await role('doctor-a');
  await click('Open record',message('Read with consent'));
  await role('patient-a');
  await click('Revoke',message('Access revoked'));
  await role('doctor-a');
  await click('Open record',message('Read denied'));
  await click('Urgent transfer',"document.body.innerText.includes('Confirm once')");
  await click('Confirm once',message('Emergency read'));
  await theme('dark');await shot('urgent');
  await click('Open record',message('Read denied'));
  assert.ok(await read("!document.querySelector('.value')"));
  await role('patient-a');
  await until("document.querySelectorAll('article').length===7");
  assert.ok(await read("document.querySelector('.permissions').innerText.includes('Revoked')"));
  await read("document.querySelector('[data-filter=emergency]').click()");
  await until("document.querySelectorAll('article').length===1");
  assert.ok(await read("document.querySelector('article').innerText.includes('Urgent transfer')"));
  await read("document.querySelector('[data-filter=deny]').click()");
  await until("document.querySelectorAll('article').length===2");
  await read("document.querySelector('[data-filter=\"\"]').click()");
  await until("document.querySelectorAll('article').length===7");
  await size(390,1640);await sleep(150);
  assert.ok(await read('document.documentElement.scrollWidth<=390'));
  await shot('activity');
  console.log('PASS keyboard grant, revoke, emergency, denial and patient history');
} finally {
  try{await send('Browser.close');}finally{
    if(chrome.exitCode===null)chrome.kill();
    server.kill();
  }
}
