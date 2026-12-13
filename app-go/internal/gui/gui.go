package gui

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"app-go/internal/config"
)

type GUI struct {
	cfg    config.Config
	client *http.Client
}

func New(c config.Config) *GUI { return &GUI{cfg: c, client: &http.Client{Timeout: 8 * time.Second}} }
func (g *GUI) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /app", g.page)
	m.HandleFunc("GET /app/", g.page)
	m.HandleFunc("POST /ui/auth/{action}", g.auth)
	return m
}
func (g *GUI) page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, pageHTML)
}
func (g *GUI) auth(w http.ResponseWriter, r *http.Request) {
	action := r.PathValue("action")
	if action != "login" && action != "verify-otp" {
		http.Error(w, "Operación de autenticación no permitida", 404)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "No se pudo leer la solicitud", 400)
		return
	}
	var payload map[string]any
	if err = json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "Datos JSON inválidos", 400)
		return
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, strings.TrimRight(g.cfg.AuthURL, "/")+"/"+action, bytes.NewReader(b))
	if err != nil {
		http.Error(w, "No se pudo preparar la autenticación", 500)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		http.Error(w, "FastAPI no responde. Comprueba que el servicio esté iniciado.", 502)
		return
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(data)
}

const pageHTML = `<!doctype html>
<html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Correos Internos</title>
<style>
:root{font-family:Inter,Segoe UI,Arial,sans-serif;color:#172033;background:#f3f6fb}*{box-sizing:border-box}body{margin:0}.hidden{display:none!important}.login-wrap{min-height:100vh;display:grid;place-items:center;padding:24px;background:linear-gradient(135deg,#eaf1ff,#f8faff)}.login{width:min(440px,100%);background:white;padding:34px;border-radius:18px;box-shadow:0 18px 55px #243b641c}.brand{font-weight:800;color:#244d91;font-size:14px;letter-spacing:.08em}.login h1{margin:10px 0 6px;font-size:27px}.muted{color:#667085}.field{display:flex;flex-direction:column;gap:7px;margin:15px 0}.field label{font-size:14px;font-weight:650}.field input,.field textarea,.field select{width:100%;padding:12px 13px;border:1px solid #cbd5e1;border-radius:9px;font:inherit;background:white}.field textarea{min-height:115px;resize:vertical}.btn{border:0;border-radius:9px;padding:11px 16px;background:#2457a7;color:white;font-weight:700;cursor:pointer}.btn:hover{background:#193f7d}.btn.secondary{background:#e8eef8;color:#244d91}.btn.danger{background:#a82d39}.btn:focus,input:focus,textarea:focus,select:focus{outline:3px solid #8bb7ff;outline-offset:2px}.app{min-height:100vh}.top{height:68px;background:#173d76;color:white;display:flex;align-items:center;justify-content:space-between;padding:0 24px}.top strong{font-size:18px}.layout{display:grid;grid-template-columns:235px 1fr;min-height:calc(100vh - 68px)}aside{background:#fff;border-right:1px solid #e3e9f2;padding:18px 12px}.nav{display:flex;flex-direction:column;gap:6px}.nav button{text-align:left;background:transparent;color:#344054;padding:11px 12px;border-radius:8px;border:0;font:inherit;cursor:pointer}.nav button.active,.nav button:hover{background:#eaf1fc;color:#174a91;font-weight:700}main{padding:28px;max-width:1200px;width:100%;margin:0 auto}.panel{background:#fff;border:1px solid #e4eaf2;border-radius:14px;padding:22px;box-shadow:0 5px 20px #263e6208}.panel h2{margin:0 0 6px}.grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:16px}.actions{display:flex;gap:9px;flex-wrap:wrap;margin-top:12px}.notice{padding:12px 14px;border-radius:9px;margin:0 0 16px;background:#eef4ff;color:#194785}.notice.error{background:#fff0f0;color:#9b2525}.notice.ok{background:#eaf8ef;color:#176b36}.table-wrap{overflow:auto;margin-top:16px}table{width:100%;border-collapse:collapse;font-size:14px}th,td{text-align:left;padding:11px;border-bottom:1px solid #e9edf3;vertical-align:top}th{background:#f7f9fc;color:#475467}.tag{display:inline-block;padding:4px 8px;border-radius:20px;background:#edf2fa;font-size:12px}.small{font-size:13px}.toolbar{display:flex;gap:10px;flex-wrap:wrap;align-items:end}.toolbar .field{flex:1;min-width:150px}.statgrid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px}.stat{padding:17px;background:#f5f8fd;border-radius:12px}.stat b{display:block;font-size:27px;color:#214e8e;margin-top:5px}.foot{color:#667085;font-size:12px;margin-top:18px}@media(max-width:760px){.layout{grid-template-columns:1fr}aside{border-right:0;border-bottom:1px solid #e3e9f2}.nav{display:grid;grid-template-columns:repeat(2,minmax(0,1fr))}main{padding:16px}.grid,.statgrid{grid-template-columns:1fr}.top{padding:0 14px}}
</style></head><body>
<section id="loginView" class="login-wrap"><div class="login"><div class="brand">SISTEMA DE CORREOS INTERNOS</div><h1 id="loginTitle">Iniciar sesión</h1><p class="muted">Accede con tu cuenta institucional.</p><div id="loginMsg" role="alert" aria-live="polite"></div>
<form id="loginForm"><div class="field"><label for="email">Correo electrónico</label><input id="email" type="email" autocomplete="username" required></div><div class="field"><label for="password">Contraseña</label><input id="password" type="password" autocomplete="current-password" required></div><button class="btn" type="submit">Continuar</button></form>
<form id="otpForm" class="hidden"><p class="muted">Ingresa el código de seis dígitos enviado a tu correo. Tiene una vigencia de cinco minutos.</p><div class="field"><label for="otp">Código de verificación</label><input id="otp" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" required></div><div class="actions"><button class="btn" type="submit">Verificar código</button><button class="btn secondary" id="backLogin" type="button">Volver</button></div></form></div></section>
<section id="appView" class="app hidden"><header class="top"><strong>✉ Correos Internos</strong><div><span id="who" class="small"></span> &nbsp; <button id="logout" class="btn secondary">Cerrar sesión</button></div></header><div class="layout"><aside><nav class="nav" aria-label="Navegación principal">
<button data-page="home" class="active">Inicio</button><button data-page="send">Enviar correo</button><button data-page="inbox">Bandeja de entrada</button><button data-page="search">Buscar / filtrar</button><button data-page="read">Leer correo</button><button data-page="mark">Marcar como leído</button><button data-page="sent">Correos enviados</button><button data-page="delete">Eliminar correo</button><button data-page="stats" class="admin-only">Estadísticas</button><button data-page="users" class="admin-only">Administrar usuarios</button>
</nav></aside><main><div id="globalMsg" role="status" aria-live="polite"></div>
<section id="page-home" class="panel page"><h2>Bienvenido al sistema</h2><p class="muted">Selecciona una operación del menú. Las acciones se procesan mediante el servidor Go y la sesión se valida con FastAPI.</p><div class="grid"><div class="stat"><span>Sesión</span><b style="font-size:18px">Activa</b></div><div class="stat"><span>Usuario</span><b id="homeUser" style="font-size:18px">—</b></div></div></section>
<section id="page-send" class="panel page hidden"><h2>Enviar correo</h2><form id="sendForm"><div class="field"><label for="to">Correo del destinatario</label><input id="to" type="email" required></div><div class="field"><label for="subject">Asunto</label><input id="subject" maxlength="160" required></div><div class="field"><label for="content">Contenido</label><textarea id="content" required></textarea></div><button class="btn">Enviar correo</button></form></section>
<section id="page-inbox" class="panel page hidden"><h2>Bandeja de entrada</h2><button class="btn secondary" id="loadInbox">Actualizar bandeja</button><div id="inboxTable" class="table-wrap"></div></section>
<section id="page-search" class="panel page hidden"><h2>Buscar y filtrar correos</h2><form id="searchForm" class="toolbar"><div class="field"><label for="fSender">Remitente</label><input id="fSender"></div><div class="field"><label for="fSubject">Asunto</label><input id="fSubject"></div><div class="field"><label for="fDate">Fecha</label><input id="fDate" type="date"></div><div class="field"><label for="fRead">Estado</label><select id="fRead"><option value="">Todos</option><option value="true">Leído</option><option value="false">No leído</option></select></div><button class="btn">Buscar</button></form><div id="searchTable" class="table-wrap"></div></section>
<section id="page-read" class="panel page hidden"><h2>Leer correo</h2><form id="readForm" class="toolbar"><div class="field"><label for="readID">Identificador del correo</label><input id="readID" type="number" min="1" required></div><button class="btn">Consultar</button></form><div id="readResult"></div></section>
<section id="page-mark" class="panel page hidden"><h2>Marcar como leído</h2><form id="markForm" class="toolbar"><div class="field"><label for="markID">Identificador del correo</label><input id="markID" type="number" min="1" required></div><button class="btn">Marcar como leído</button></form></section>
<section id="page-sent" class="panel page hidden"><h2>Correos enviados</h2><button class="btn secondary" id="loadSent">Actualizar enviados</button><div id="sentTable" class="table-wrap"></div></section>
<section id="page-delete" class="panel page hidden"><h2>Eliminar correo</h2><p class="muted">La eliminación es lógica; el registro no se borra físicamente.</p><form id="deleteForm" class="toolbar"><div class="field"><label for="deleteID">Identificador del correo</label><input id="deleteID" type="number" min="1" required></div><button class="btn danger">Eliminar correo</button></form></section>
<section id="page-stats" class="panel page hidden"><h2>Estadísticas</h2><button class="btn secondary" id="loadStats">Actualizar estadísticas</button><div id="statsResult" class="statgrid" style="margin-top:16px"></div></section>
<section id="page-users" class="panel page hidden"><h2>Administración de usuarios</h2><form id="userForm" class="grid"><div class="field"><label for="newName">Nombre</label><input id="newName" required></div><div class="field"><label for="newEmail">Correo</label><input id="newEmail" type="email" required></div><div class="field"><label for="newRole">Rol</label><select id="newRole"><option value="empleado">Empleado</option><option value="admin">Administrador</option></select></div><div><button class="btn">Enviar invitación</button></div></form><button class="btn secondary" id="loadUsers" style="margin-top:18px">Actualizar usuarios</button><div id="usersTable" class="table-wrap"></div></section>
<p class="foot">Sistema de Gestión de Correos Internos · Interfaz web Go · Accesible mediante teclado.</p></main></div></section>
<script>
const $=id=>document.getElementById(id);let token='',challenge='',userEmail='';
function message(target,text,type=''){const el=$(target);el.className='notice '+type;el.textContent=text;}
function clearMessage(target){$(target).className='';$(target).textContent='';}
async function request(url,opts={}){const headers={'Content-Type':'application/json',...(opts.headers||{})};if(token)headers.Authorization='Bearer '+token;let res;try{res=await fetch(url,{...opts,headers});}catch(e){throw new Error('El servidor Go no responde. Comprueba la conexión.');}const raw=await res.text();let data;try{data=raw?JSON.parse(raw):{};}catch{data={mensaje:raw};}if(!res.ok){if(res.status===401){token='';showLogin();throw new Error('La sesión venció o no es válida. Inicia sesión nuevamente.');}throw new Error(data.detail||data.mensaje||raw||('HTTP '+res.status));}return data;}
function showLogin(){ $('appView').classList.add('hidden');$('loginView').classList.remove('hidden');$('loginForm').classList.remove('hidden');$('otpForm').classList.add('hidden');$('password').value='';$('otp').value='';challenge='';}
function showApp(){ $('loginView').classList.add('hidden');$('appView').classList.remove('hidden');$('who').textContent=userEmail;$('homeUser').textContent=userEmail;document.querySelectorAll('.admin-only').forEach(x=>x.classList.toggle('hidden',window.userRole!=='admin'));go('home');}
function go(name){document.querySelectorAll('.page').forEach(x=>x.classList.add('hidden'));$('page-'+name).classList.remove('hidden');document.querySelectorAll('.nav button').forEach(x=>x.classList.toggle('active',x.dataset.page===name));clearMessage('globalMsg');}
document.querySelectorAll('.nav button').forEach(b=>b.addEventListener('click',()=>go(b.dataset.page)));
$('loginForm').addEventListener('submit',async e=>{e.preventDefault();clearMessage('loginMsg');const btn=e.submitter;btn.disabled=true;try{const r=await request('/ui/auth/login',{method:'POST',body:JSON.stringify({email:$('email').value.trim(),password:$('password').value})});challenge=r.challenge_id;userEmail=$('email').value.trim();$('loginForm').classList.add('hidden');$('otpForm').classList.remove('hidden');$('loginTitle').textContent='Verificación de identidad';message('loginMsg',r.mensaje||'Código enviado. Revisa tu correo.','ok');}catch(err){message('loginMsg',err.message,'error');}finally{btn.disabled=false;}});
$('otpForm').addEventListener('submit',async e=>{e.preventDefault();const btn=e.submitter;btn.disabled=true;try{const r=await request('/ui/auth/verify-otp',{method:'POST',body:JSON.stringify({challenge_id:challenge,code:$('otp').value.trim()})});token=r.access_token;const payload=JSON.parse(atob(token.split('.')[1].replace(/-/g,'+').replace(/_/g,'/')));window.userRole=payload.rol||'empleado';showApp();}catch(err){message('loginMsg',err.message,'error');}finally{btn.disabled=false;}});
$('backLogin').onclick=()=>{ $('otpForm').classList.add('hidden');$('loginForm').classList.remove('hidden');$('loginTitle').textContent='Iniciar sesión';clearMessage('loginMsg');};
$('logout').onclick=()=>{token='';userEmail='';window.userRole='';showLogin();message('loginMsg','Sesión cerrada correctamente.','ok');};
function esc(v){return String(v??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));}
function table(items){if(!items||!items.length)return '<p class="muted">No hay correos para mostrar.</p>';return '<table><thead><tr><th>ID</th><th>Remitente</th><th>Destinatario</th><th>Asunto</th><th>Fecha</th><th>Estado</th></tr></thead><tbody>'+items.map(x=>'<tr><td>'+x.id+'</td><td>'+esc(x.remitente)+'</td><td>'+esc(x.destinatario)+'</td><td>'+esc(x.asunto)+'</td><td>'+esc(x.fecha)+'</td><td><span class="tag">'+(x.leido?'Leído':'No leído')+'</span></td></tr>').join('')+'</tbody></table>';}
async function loadList(path,target){try{$(target).innerHTML=table(await request(path));}catch(e){message('globalMsg',e.message,'error');}}
$('sendForm').onsubmit=async e=>{e.preventDefault();try{const r=await request('/correos',{method:'POST',body:JSON.stringify({destinatario:$('to').value.trim(),asunto:$('subject').value.trim(),contenido:$('content').value.trim()})});message('globalMsg',r.mensaje||'Correo enviado correctamente.','ok');$('sendForm').reset();}catch(err){message('globalMsg',err.message,'error');}};
$('loadInbox').onclick=()=>loadList('/bandeja','inboxTable');$('loadSent').onclick=()=>loadList('/enviados','sentTable');
$('searchForm').onsubmit=async e=>{e.preventDefault();const q=new URLSearchParams();if($('fSender').value)q.set('remitente',$('fSender').value);if($('fSubject').value)q.set('asunto',$('fSubject').value);if($('fDate').value)q.set('fecha',$('fDate').value);if($('fRead').value)q.set('leido',$('fRead').value);await loadList('/bandeja?'+q.toString(),'searchTable');};
$('readForm').onsubmit=async e=>{e.preventDefault();try{const x=await request('/correos/'+encodeURIComponent($('readID').value));$('readResult').innerHTML='<div class="notice"><b>'+esc(x.asunto)+'</b><p>De: '+esc(x.remitente)+' · Para: '+esc(x.destinatario)+'</p><p>'+esc(x.contenido)+'</p><small>'+esc(x.fecha)+'</small></div>';}catch(err){message('globalMsg',err.message,'error');}};
$('markForm').onsubmit=async e=>{e.preventDefault();try{const r=await request('/correos/'+encodeURIComponent($('markID').value)+'/leido',{method:'PATCH'});message('globalMsg',r.mensaje||'Correo marcado como leído.','ok');}catch(err){message('globalMsg',err.message,'error');}};
$('deleteForm').onsubmit=async e=>{e.preventDefault();if(!confirm('¿Deseas eliminar este correo?'))return;try{const r=await request('/correos/'+encodeURIComponent($('deleteID').value),{method:'DELETE'});message('globalMsg',r.mensaje||'Correo eliminado.','ok');$('deleteForm').reset();}catch(err){message('globalMsg',err.message,'error');}};
$('loadStats').onclick=async()=>{try{const x=await request('/estadisticas');$('statsResult').innerHTML=[['Mensajes enviados',x.mensajes_enviados],['Usuarios activos',x.usuarios_activos],['Leídos',x.leidos],['No leídos',x.no_leidos]].map(([a,b])=>'<div class="stat">'+a+'<b>'+b+'</b></div>').join('');}catch(e){message('globalMsg',e.message,'error');}};
$('userForm').onsubmit=async e=>{e.preventDefault();try{const r=await request('/usuarios',{method:'POST',body:JSON.stringify({nombre:$('newName').value,email:$('newEmail').value,rol:$('newRole').value})});message('globalMsg',r.mensaje||'Invitación enviada.','ok');$('userForm').reset();$('loadUsers').click();}catch(err){message('globalMsg',err.message,'error');}};
$('loadUsers').onclick=async()=>{try{const xs=await request('/usuarios');$('usersTable').innerHTML=xs.length?'<table><thead><tr><th>ID</th><th>Nombre</th><th>Correo</th><th>Rol</th><th>Estado</th><th>Acción</th></tr></thead><tbody>'+xs.map(x=>'<tr><td>'+x.id+'</td><td>'+esc(x.nombre)+'</td><td>'+esc(x.email)+'</td><td>'+esc(x.rol)+'</td><td>'+(x.activo?'Activo':'Inactivo')+'</td><td>'+(x.activo?'<button class="btn secondary" onclick="editUser('+x.id+', '+JSON.stringify(x.nombre)+', '+JSON.stringify(x.rol)+')">Editar</button> <button class="btn danger" onclick="deactivate('+x.id+')">Desactivar</button>':'—')+'</td></tr>').join('')+'</tbody></table>':'<p class="muted">No hay usuarios.</p>';}catch(e){message('globalMsg',e.message,'error');}};
window.editUser=async(id)=>{try{const users=await request('/usuarios');const current=users.find(x=>x.id===id);if(!current)throw new Error('Usuario no encontrado');const nombre=prompt('Nombre del usuario:',current.nombre);if(nombre===null)return;const rol=prompt('Rol (empleado/admin):',current.rol);if(rol===null)return;if(!nombre.trim()||!['empleado','admin'].includes(rol.trim())){message('globalMsg','Nombre o rol inválido.','error');return;}const r=await request('/usuarios/'+id,{method:'PATCH',body:JSON.stringify({nombre:nombre.trim(),rol:rol.trim()})});message('globalMsg',r.mensaje||'Usuario actualizado.','ok');$('loadUsers').click();}catch(e){message('globalMsg',e.message,'error');}};
window.deactivate=async id=>{if(!confirm('¿Desactivar este usuario?'))return;try{const r=await request('/usuarios/'+id,{method:'DELETE'});message('globalMsg',r.mensaje||'Usuario desactivado.','ok');$('loadUsers').click();}catch(e){message('globalMsg',e.message,'error');}};
</script></body></html>`
