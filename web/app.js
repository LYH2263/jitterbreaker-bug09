async function refresh(){const[s,t]=await Promise.all([fetch('/api/stats').then(r=>r.json()),fetch('/api/targets').then(r=>r.json())]);
document.getElementById('stats').textContent=JSON.stringify(s,null,2);
document.getElementById('targets').textContent=JSON.stringify(t,null,2);}
document.getElementById('btn-register').onclick=async()=>{await fetch('/api/register',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:document.getElementById('reg-name').value})});await refresh();};
document.getElementById('btn-trial').onclick=async()=>{const r=await fetch('/api/trial',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({target:document.getElementById('trial-target').value,fail:document.getElementById('trial-fail').checked})});document.getElementById('trial-out').textContent=await r.text();await refresh();};
refresh();
