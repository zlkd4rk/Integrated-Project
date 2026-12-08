import os, sqlite3, secrets, smtplib, logging
from email.message import EmailMessage
from datetime import datetime, timedelta, timezone
from fastapi import FastAPI, HTTPException, Request
from pydantic import BaseModel
import bcrypt, jwt

BASE=os.path.dirname(os.path.abspath(__file__))
DB=os.getenv('AUTH_DB',os.path.join(BASE,'usuarios.db'))
SECRET=os.getenv('JWT_SECRET','dev-only-change-this-secret-32chars')
app=FastAPI(title='Servicio de autenticación - Correos internos')
logging.basicConfig(level=logging.INFO)
challenges={}

def valid_email(value):
    return '@' in value and '.' in value.rsplit('@',1)[-1] and len(value) <= 254

def db():
    c=sqlite3.connect(DB); c.row_factory=sqlite3.Row; return c

def init():
    with db() as c:
        c.execute('''CREATE TABLE IF NOT EXISTS usuarios(id INTEGER PRIMARY KEY AUTOINCREMENT,email TEXT UNIQUE NOT NULL,nombre TEXT NOT NULL DEFAULT '',password_hash TEXT NOT NULL,rol TEXT NOT NULL DEFAULT 'empleado',activo INTEGER NOT NULL DEFAULT 1)''')
        c.commit()
        email=os.getenv('BOOTSTRAP_ADMIN_EMAIL'); password=os.getenv('BOOTSTRAP_ADMIN_PASSWORD')
        if email and password and not c.execute('SELECT id FROM usuarios WHERE email=?',(email.lower(),)).fetchone():
            h=bcrypt.hashpw(password.encode(),bcrypt.gensalt()).decode()
            c.execute('INSERT INTO usuarios(email,nombre,password_hash,rol) VALUES(?,?,?,?)',(email.lower(),'Administrador',h,'admin'));c.commit()
init()
class Credentials(BaseModel): email: str; password: str
class OTP(BaseModel): challenge_id: str; code: str
class NewUser(BaseModel): email: str; nombre: str; password: str; rol: str='empleado'
class UpdateUser(BaseModel): nombre: str|None=None; rol: str|None=None

def send_code(email,code):
    host=os.getenv('SMTP_HOST'); user=os.getenv('SMTP_USER'); password=os.getenv('SMTP_PASSWORD'); sender=os.getenv('SMTP_FROM',user or '')
    if not host:
        if os.getenv('OTP_DEV_MODE','true').lower()!='true': raise RuntimeError('SMTP no configurado')
        logging.warning('OTP DEV para %s: %s (solo entorno de pruebas)',email,code);return
    msg=EmailMessage();msg['Subject']='Código de acceso - Correos internos';msg['From']=sender;msg['To']=email;msg.set_content(f'Tu código de acceso es {code}. Expira en 5 minutos.')
    with smtplib.SMTP(host,int(os.getenv('SMTP_PORT','587')),timeout=8) as s:
        s.starttls();s.login(user,password);s.send_message(msg)

def current_user(request:Request):
    h=request.headers.get('authorization','')
    if not h.startswith('Bearer '): raise HTTPException(401,'Token requerido')
    try:
        data=jwt.decode(h[7:],SECRET,algorithms=['HS256']);return data
    except jwt.PyJWTError: raise HTTPException(401,'Token inválido o expirado')

def admin(request):
    u=current_user(request)
    if u.get('rol')!='admin': raise HTTPException(403,'Se requiere rol administrador')
    return u

@app.get('/health')
def health(): return {'status':'ok'}
@app.post('/register',status_code=201)
def register(user:Credentials):
    if not valid_email(user.email) or len(user.password)<8: raise HTTPException(400,'Correo inválido o contraseña menor a 8 caracteres')
    hashed=bcrypt.hashpw(user.password.encode(),bcrypt.gensalt()).decode()
    try:
        with db() as c: cur=c.execute('INSERT INTO usuarios(email,password_hash) VALUES(?,?)',(str(user.email).lower(),hashed));c.commit();return {'mensaje':'Usuario registrado','user_id':cur.lastrowid}
    except sqlite3.IntegrityError: raise HTTPException(400,'El correo ya está registrado')
@app.post('/login')
def login(user:Credentials,request:Request):
    if not valid_email(user.email): raise HTTPException(400,'Correo inválido')
    with db() as c: row=c.execute('SELECT * FROM usuarios WHERE email=?',(str(user.email).lower(),)).fetchone()
    if not row or not row['activo'] or not bcrypt.checkpw(user.password.encode(),row['password_hash'].encode()): raise HTTPException(401,'Credenciales inválidas')
    code=f'{secrets.randbelow(1000000):06d}'; cid=secrets.token_urlsafe(24)
    try: send_code(row['email'],code)
    except Exception as e: logging.exception('Fallo envío OTP');raise HTTPException(503,'No se pudo enviar el código de acceso')
    challenges[cid]={'user_id':row['id'],'rol':row['rol'],'code':code,'expires':datetime.now(timezone.utc)+timedelta(minutes=5),'attempts':0}
    return {'challenge_id':cid,'mensaje':'Código enviado; expira en 5 minutos'}
@app.post('/verify-otp')
def verify_otp(data:OTP):
    ch=challenges.get(data.challenge_id)
    if not ch: raise HTTPException(401,'Desafío inexistente o ya utilizado')
    ch['attempts']+=1
    if ch['attempts']>5: challenges.pop(data.challenge_id,None);raise HTTPException(429,'Demasiados intentos')
    if datetime.now(timezone.utc)>=ch['expires']: challenges.pop(data.challenge_id,None);raise HTTPException(401,'Código expirado')
    if not secrets.compare_digest(data.code,ch['code']): raise HTTPException(401,'Código incorrecto')
    challenges.pop(data.challenge_id,None)
    token=jwt.encode({'user_id':ch['user_id'],'rol':ch['rol'],'exp':datetime.now(timezone.utc)+timedelta(minutes=30)},SECRET,algorithm='HS256')
    return {'access_token':token,'token_type':'bearer'}
@app.get('/users/lookup')
def lookup(email:str):
    with db() as c: row=c.execute('SELECT id,email FROM usuarios WHERE email=? AND activo=1',(email.lower(),)).fetchone()
    if not row: raise HTTPException(404,'Usuario no encontrado')
    return dict(row)
@app.get('/users/{user_id}')
def user_by_id(user_id:int):
    with db() as c: row=c.execute('SELECT id,email,nombre,rol,activo FROM usuarios WHERE id=?',(user_id,)).fetchone()
    if not row: raise HTTPException(404,'Usuario no encontrado')
    return dict(row)
@app.get('/admin/users')
def list_users(request:Request):
    admin(request)
    with db() as c: rows=c.execute('SELECT id,email,nombre,rol,activo FROM usuarios ORDER BY id').fetchall()
    return [dict(x) for x in rows]
@app.post('/admin/users',status_code=201)
def create_user(data:NewUser,request:Request):
    admin(request)
    if not valid_email(data.email): raise HTTPException(400,'Correo inválido')
    if data.rol not in ('empleado','admin') or len(data.password)<8: raise HTTPException(400,'Rol inválido o contraseña menor a 8 caracteres')
    h=bcrypt.hashpw(data.password.encode(),bcrypt.gensalt()).decode()
    try:
        with db() as c: cur=c.execute('INSERT INTO usuarios(email,nombre,password_hash,rol) VALUES(?,?,?,?)',(str(data.email).lower(),data.nombre,h,data.rol));c.commit();return {'id':cur.lastrowid,'mensaje':'Usuario creado'}
    except sqlite3.IntegrityError: raise HTTPException(400,'El correo ya está registrado')
@app.patch('/admin/users/{user_id}')
def update_user(user_id:int,data:UpdateUser,request:Request):
    admin(request)
    with db() as c:
        if not c.execute('SELECT id FROM usuarios WHERE id=?',(user_id,)).fetchone(): raise HTTPException(404,'Usuario no encontrado')
        if data.rol and data.rol not in ('empleado','admin'): raise HTTPException(400,'Rol inválido')
        if data.nombre is not None:c.execute('UPDATE usuarios SET nombre=? WHERE id=?',(data.nombre,user_id))
        if data.rol is not None:c.execute('UPDATE usuarios SET rol=? WHERE id=?',(data.rol,user_id))
        c.commit()
    return {'mensaje':'Usuario actualizado'}
@app.delete('/admin/users/{user_id}')
def deactivate_user(user_id:int,request:Request):
    admin(request)
    with db() as c:
        cur=c.execute('UPDATE usuarios SET activo=0 WHERE id=?',(user_id,));c.commit()
        if not cur.rowcount: raise HTTPException(404,'Usuario no encontrado')
    return {'mensaje':'Usuario desactivado'}
