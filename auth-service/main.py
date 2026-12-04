import sqlite3
import secrets
import time
import bcrypt
from fastapi import FastAPI, HTTPException, Request
from pydantic import BaseModel

app = FastAPI()

sesiones = {}
intentos = {}
roles_validos = ["Administrador", "Desarrollo", "Soporte"]

conexion = sqlite3.connect("usuarios.db")
conexion.execute("""
    CREATE TABLE IF NOT EXISTS usuarios (
        usuario TEXT PRIMARY KEY,
        rol TEXT,
        clave_hash TEXT
    )
""")
conexion.close()

class UsuarioNuevo(BaseModel):
    usuario: str
    rol: str
    clave: str

class DatosLogin(BaseModel):
    usuario: str
    clave: str

@app.post("/registro", status_code=201)
def registrar(datos: UsuarioNuevo, request: Request):
    if request.client.host != "127.0.0.1":
        raise HTTPException(status_code=403, detail="El registro solo se permite desde el servidor de autenticacion")
    if datos.usuario == "":
        raise HTTPException(status_code=400, detail="El usuario no puede estar vacio")
    if datos.rol not in roles_validos:
        raise HTTPException(status_code=400, detail="Rol no valido")
    if len(datos.clave) < 8:
        raise HTTPException(status_code=400, detail="La clave debe tener al menos 8 caracteres")
    clave_hash = bcrypt.hashpw(datos.clave.encode(), bcrypt.gensalt()).decode()
    conexion = sqlite3.connect("usuarios.db")
    try:
        conexion.execute(
            "INSERT INTO usuarios (usuario, rol, clave_hash) VALUES (?, ?, ?)",
            (datos.usuario, datos.rol, clave_hash)
        )
        conexion.commit()
    except sqlite3.IntegrityError:
        raise HTTPException(status_code=400, detail="El usuario ya existe")
    finally:
        conexion.close()
    return {"mensaje": "Usuario creado", "usuario": datos.usuario, "rol": datos.rol}

@app.post("/login")
def login(datos: DatosLogin):
    usuario = datos.usuario
    ahora = time.time()

    lista = [t for t in intentos.get(usuario, []) if ahora - t < 60]
    intentos[usuario] = lista

    if len(lista) >= 5:
        raise HTTPException(status_code=429, detail="Bloqueado por demasiados intentos fallidos")

    conexion = sqlite3.connect("usuarios.db")
    fila = conexion.execute(
        "SELECT rol, clave_hash FROM usuarios WHERE usuario = ?",
        (datos.usuario,)
    ).fetchone()
    conexion.close()

    if not fila or not bcrypt.checkpw(datos.clave.encode(), fila[1].encode()):
        intentos[usuario].append(ahora)
        raise HTTPException(status_code=401, detail="Credenciales invalidas")

    intentos[usuario] = []
    token = secrets.token_hex(8)
    sesiones[token] = {"usuario": datos.usuario, "rol": fila[0]}
    return {"mensaje": "Acceso permitido", "rol": fila[0], "token": token}

@app.get("/historial")
def ver_historial(token: str):
    if token not in sesiones:
        raise HTTPException(status_code=401, detail="Debe iniciar sesion")
    return {"mensaje": "Historial consultado", "usuario": sesiones[token]["usuario"]}

# 4. Acción restringida solo para Administrador
@app.delete("/historial")
def borrar_historial(token: str):
    if token not in sesiones:
        raise HTTPException(status_code=401, detail="Debe iniciar sesion")
    if sesiones[token]["rol"] != "Administrador":
        raise HTTPException(status_code=403, detail="Acceso denegado para su rol")
    return {"mensaje": "Historial borrado por Administrador"}