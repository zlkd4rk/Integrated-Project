import sqlite3
from datetime import datetime, timedelta, timezone
import bcrypt
import jwt
from fastapi import FastAPI, HTTPException, Request, status
from pydantic import BaseModel
from slowapi import Limiter, _rate_limit_exceeded_handler
from slowapi.errors import RateLimitExceeded
from slowapi.util import get_remote_address

SECRET_KEY = "clavedeprueba_hola1234567890"  # Clave secreta para JWT 
ALGORITHM = "HS256"

app = FastAPI()
limiter = Limiter(key_func=get_remote_address)
app.state.limiter = limiter
app.add_exception_handler(RateLimitExceeded, _rate_limit_exceeded_handler)

def init_db():
    conn = sqlite3.connect("usuarios.db")
    conn.execute("""
        CREATE TABLE IF NOT EXISTS usuarios (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            email TEXT UNIQUE NOT NULL,
            password_hash TEXT NOT NULL,
            rol TEXT DEFAULT 'empleado'
        )
    """)
    conn.commit()
    conn.close()

init_db()

class UserCredentials(BaseModel):
    email: str
    password: str

@app.post("/register", status_code=status.HTTP_201_CREATED)
def register(user: UserCredentials):
    # Generar hash con salt aleatorio usando bcrypt
    hashed = bcrypt.hashpw(user.password.encode("utf-8"), bcrypt.gensalt()).decode("utf-8")
    try:
        conn = sqlite3.connect("usuarios.db")
        cursor = conn.cursor()
        cursor.execute(
            "INSERT INTO usuarios (email, password_hash) VALUES (?, ?)",
            (user.email, hashed)
        )
        conn.commit()
        user_id = cursor.lastrowid
        conn.close()
        return {"mensaje": "Usuario registrado", "user_id": user_id}
    except sqlite3.IntegrityError:
        raise HTTPException(status_code=400, detail="El correo ya está registrado")

@app.post("/login")
@limiter.limit("5/minute")  # Control C-05: Rate Limiting
def login(request: Request, user: UserCredentials):
    conn = sqlite3.connect("usuarios.db")
    cursor = conn.cursor()
    cursor.execute("SELECT id, password_hash, rol FROM usuarios WHERE email = ?", (user.email,))
    row = cursor.fetchone()
    conn.close()

    if not row or not bcrypt.checkpw(user.password.encode("utf-8"), row[1].encode("utf-8")):
        raise HTTPException(status_code=401, detail="Credenciales inválidas")

    user_id, _, rol = row
    payload = {
        "user_id": user_id,
        "rol": rol,
        "exp": datetime.now(timezone.utc) + timedelta(minutes=30)
    }
    token = jwt.encode(payload, SECRET_KEY, algorithm=ALGORITHM)
    return {"access_token": token, "token_type": "bearer"}