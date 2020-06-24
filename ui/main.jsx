import React,{useState,useEffect} from 'react'
import {createRoot} from 'react-dom/client'
const labels={'patient-a':'Patient A','patient-b':'Patient B','doctor-a':'Clinician A','doctor-b':'Clinician B'}
const names={deny:'Read denied',consent:'Read with consent',grant:'Access granted',revoke:'Access revoked',owner:'Personal read',emergency:'Emergency read'}
const fmt=s=>new Date(s*1000).toLocaleString()
function Workspace({role,setRole}){
 const own=role.startsWith('patient')
 const [id,choose]=useState(role==='patient-b'?'obs-0002':'obs-0001')
 const [doctor,pick]=useState('doctor-a')
 const [ttl,setTTL]=useState(60)
 const [review,setReview]=useState(null)
 const [filter,setFilter]=useState('')
 const history=review?.History??[]
 const filtered=filter?history.filter(row=>row.Decision===filter):history
 const [note,msg]=useState('Ready')
 const [resource,show]=useState(null)
 const [busy,lock]=useState(own)
 const [confirm,ask]=useState(false)
 async function api(path,data){
 const r=await fetch('/'+path,{method:'POST',headers:{'Content-Type':'application/json','X-Synthetic-Role':role},body:JSON.stringify(data)})
 if(!r.ok)throw Error(({403:'Read denied',409:'Already processed'})[r.status]||'Unavailable. Check activity before retrying.')
 return r.json()
 }
 async function refresh(){
   try{setReview(await api('review',{}))}
   catch{setReview(null);msg('Activity unavailable. Refresh to check permissions.')}
   finally{lock(false)}
 }
 useEffect(()=>{if(own)refresh()},[])
 async function act(op,reason=''){
 lock(true);show(null);ask(false)
 const c={ID:id,Token:crypto.randomUUID(),Op:op,Reason:reason}
 if(op!=='read'){c.Doctor=doctor;c.Until=op==='grant'?Math.floor(Date.now()/1000)+ttl*60:0}
 try{const result=await api('act',c);msg(names[result.Decision]);show(result.Resource)}
 catch(e){msg(e.message)}
 finally{if(own)await refresh();else lock(false)}
 }
 return <main>
 <header><strong><i>+</i> Relay</strong><span>LOCAL LAB · SYNTHETIC DATA</span></header>
 <fieldset disabled={busy}>
 <div className="top"><h1>{own?'Your record':'Record access'}</h1>
 <label>Simulated role<select id="role" value={role} onChange={e=>setRole(e.target.value)}>{Object.entries(labels).map(([k,v])=><option key={k} value={k}>{v}</option>)}</select></label></div>
 <p>Roles are simulated on this computer. Use fictional data only.</p>
 <div className="grid"><section>
 <small>OBSERVATION</small><h2>Activity count</h2>
 {own?<p>{id} · Final</p>:<label>Record<select value={id} onChange={e=>{choose(e.target.value);show(null);ask(false);msg('Ready')}}><option>obs-0001</option><option>obs-0002</option></select></label>}
 <button id="open" onClick={()=>act('read')}>Open record</button>
 {resource&&<div className="value"><strong>{resource.valueInteger}</strong> synthetic units<p>{resource.id} · {resource.subject.reference}</p></div>}
 <div role="status">{busy?'Working…':note}</div>
 </section><section>
 {own?<><small>CONSENT</small><h2>Manage access</h2>
 {review&&<div className="permissions">
   <p>As of {fmt(review.AsOf)}</p>
   {review.Permissions.map(p=><div key={p.Clinician}>
     <b>{labels[p.Clinician]}</b> · {p.Status}
     {p.Until>0&&<div>{p.Status==='Active'?'Until':'Expired at'} {fmt(p.Until)}</div>}
   </div>)}
 </div>}
 <label>Clinician<select value={doctor} onChange={e=>pick(e.target.value)}><option value="doctor-a">Clinician A</option><option value="doctor-b">Clinician B</option></select></label>
 <label>Allow reads for<select value={ttl} onChange={e=>setTTL(+e.target.value)}>{[5,60,1440].map(n=><option key={n} value={n}>{n===5?'5 minutes':n===60?'1 hour':'24 hours'}</option>)}</select></label>
 <button id="grant" onClick={()=>act('grant')}>Grant access</button><button className="alt" onClick={()=>act('revoke')}>Revoke</button></>:
 <><small>EXCEPTION</small><h2>Emergency access</h2><p>One read for an urgent transfer. The patient can see the reason and who accessed the record.</p>
 {confirm?<><p>Confirm an urgent transfer for {id}?</p><button onClick={()=>act('read','urgent-transfer')}>Confirm once</button><button className="alt" onClick={()=>ask(false)}>Cancel</button></>:<button className="alt" onClick={()=>ask(true)}>Urgent transfer</button>}</>}
 </section></div>
 {own&&<section className="log"><button className="alt" onClick={()=>{lock(true);msg('Ready');refresh()}}>Refresh</button><h2>Activity</h2>
 <p>Latest 100 decisions · Local time</p>
 {review&&<><div className="filters" role="group" aria-label="Activity type">
 {Object.entries({'':'All',emergency:'Emergency',deny:'Denied',consent:'With consent',grant:'Granted',revoke:'Revoked',owner:'Personal'}).map(([key,label])=>
   <button key={key} data-filter={key} aria-pressed={filter===key} className={filter===key?'':'alt'}
     onClick={()=>setFilter(key)}>{label} · {key?history.filter(r=>r.Decision===key).length:history.length}</button>)}
 </div>
 <p aria-live="polite">{filtered.length?filtered.length+' decisions shown':'No decisions match this view.'}</p>
 {filtered.map(row=><article key={row.Actor+row.Token}><b>{names[row.Decision]}</b><span>{labels[row.Doctor||row.Actor]}{row.Reason?' · Urgent transfer':''}{row.Until?' · Until '+fmt(row.Until):''}</span><time>{fmt(row.Now)}</time></article>)}</>}
 </section>}
 </fieldset></main>
}
function App(){const [role,setRole]=useState('patient-a');return <Workspace key={role} role={role} setRole={setRole}/>}
createRoot(document.querySelector('#root')).render(<App/>)
