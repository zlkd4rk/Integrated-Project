# Integrated-Project
# Plataforma Empresarial Distribuida: Sistema de Gestión de Correos

Este repositorio contiene el código fuente (servidor HTTP REST y cliente con interfaz gráfica en Go), el microservicio de autenticación en FastAPI, la configuración de infraestructura de red y la documentación técnica del proyecto integrador (Grupo 5).

## Presentación del Proyecto
- **[Enlace al video de presentación](https://drive.google.com/drive/folders/1nvStXRS_E7MsvUriILg4JqHhyJCze5G3?usp=sharing)**

## Documentación Académica (POO)
- **[Fase 2 — Especificación y Arquitectura](https://github.com/zlkd4rk/Integrated-Project/blob/main/docs/POO%20Fase%202%20PI.pdf)**
- **[Fase 3 — Diseño Detallado y Plan de Pruebas](https://github.com/zlkd4rk/Integrated-Project/blob/main/docs/Fase3_POO_Grupo_5.pdf)**
- **[Fase 4 — Informe Final de Implementación y Pruebas](https://github.com/zlkd4rk/Integrated-Project/blob/main/docs/Fase4_POO_Grupo5.pdf)**
- **[Entrega Final — Interfaz Gráfica, Accesibilidad y Usabilidad](https://github.com/zlkd4rk/Integrated-Project/blob/main/docs/Interfaz_POO_Grupo5.pdf)**

---

## Interfaz gráfica
El menú de consola inicial fue reemplazado por una interfaz gráfica implementada en el paquete `app-go/internal/gui` (`gui.go` y `gui_test.go`) y arrancada desde `app-go/cmd/cliente/main.go`, reutilizando las clases y el cliente HTTP de `app-go/internal/cliente` sin duplicar lógica de negocio.

El informe completo con las capturas en ejecución distribuida (equipo cliente y equipo servidor distintos con direcciones IP visibles), la matriz de verificación de accesibilidad (`RNF-05`) y los resultados de evaluación de usabilidad con participantes externos se encuentra en:
- **[docs/Interfaz_POO_Grupo5.pdf](https://github.com/zlkd4rk/Integrated-Project/blob/main/docs/Interfaz_POO_Grupo5.pdf)**

---

## Arquitectura del Proyecto

El proyecto implementa una solución tecnológica distribuida entre dos sedes (Sede A y Sede B), integrando desarrollo de software, seguridad e infraestructura de comunicaciones:
- **App-Go (`app-go/`):** Servidor HTTP REST (`cmd/servidor`) y cliente con interfaz gráfica (`cmd/cliente` + `internal/gui`) desarrollados en Go para la gestión de correos internos, control de propiedad (anti-IDOR), administración por roles y manejo controlado de fallos de red.
- **Auth-Service (`auth-service/`):** API REST desarrollada en FastAPI (Python) para el registro, activación de cuentas por invitación, autenticación con contraseña (*bcrypt*), verificación en dos pasos mediante código OTP de 6 dígitos enviado por correo electrónico y emisión de tokens JWT (`HS256`).
- **Network (`network/`):** Infraestructura de red segmentada mediante VLANs, enrutamiento OSPFv2, Router-on-a-Stick con OpenWrt y switches Cisco, conectando ambas sedes a través de un enlace inalámbrico.

---

## Requisitos de Ejecución
- **Software:** Go 1.23+, Python 3.10+, Git.
- **Dependencias Python (`auth-service/requirements.txt`):** `fastapi`, `uvicorn`, `bcrypt`, `PyJWT` (y librerías declaradas en `requirements.txt`).
- **Infraestructura (simulación de red):** Cisco Packet Tracer e imágenes de OpenWrt.
- **Despliegue:** WSL (Windows Subsystem for Linux) o entorno Linux/Windows nativo en equipos separados dentro de la misma red.

---

## Estructura del Repositorio

```text
Integrated-Project/
├── app-go/
│   ├── cmd/
│   │   ├── cliente/main.go         # Punto de entrada de la interfaz gráfica
│   │   └── servidor/main.go        # Punto de entrada del servidor HTTP
│   ├── data/.gitkeep               # Directorio de almacenamiento local
│   ├── internal/
│   │   ├── cliente/cliente.go      # Cliente HTTP con inyección de token Bearer JWT
│   │   ├── config/config.go        # Lectura de configuración desde variables de entorno
│   │   ├── gui/
│   │   │   ├── gui.go              # Interfaz gráfica completa y manejo de errores en pantalla
│   │   │   └── gui_test.go         # Pruebas unitarias de la interfaz gráfica
│   │   ├── handler/handler.go      # Rutas REST, validaciones IDOR y proxy hacia FastAPI
│   │   ├── middleware/
│   │   │   ├── jwt.go              # Validación de firma HMAC-SHA256 y control de rol admin
│   │   │   └── jwt_test.go         # Pruebas unitarias de tokens JWT
│   │   ├── modelo/modelo.go        # Estructuras Correo, Usuario, FiltroCorreo y Estadisticas
│   │   ├── repositorio/
│   │   │   ├── repositorio.go      # Persistencia atómica en JSON con bloqueo mutex
│   │   │   └── repositorio_test.go # Pruebas unitarias de persistencia
│   │   └── servicio/servicio.go    # Validaciones de reglas de dominio
│   ├── go.mod
│   └── go.sum
├── auth-service/
│   ├── main.py                     # Servicio FastAPI (/login, /verify-otp, /register, /activate, /admin/users)
│   └── requirements.txt            # Dependencias Python
├── network/
│   ├── addressing/                 # Tablas de direccionamiento VLSM
│   ├── configs/                    # Respaldos de configuración Cisco y OpenWrt
│   └── diagrams/                   # Topología lógica y física
├── docs/                           # Entregables PDF (Fases 2, 3, 4 e Interfaz Gráfica)
├── .env.example                    # Plantilla de variables de entorno
├── LICENSE
└── README.md
```

## Análisis estadístico 
- **Tabla 1** Tiempo de respuesta del backend en Go al enviar correos (ms)
![alt text](image.png)
- **Tabla 2** Tiempo de autenticación con código de 6 dígitos en FastAPI (s)
![alt text](image-1.png)
- **Tabla 3** Correos enviados por día por empleado
![alt text](image-2.png)
![alt text](image-3.png)

## Créditos y Herramientas Utilizadas
## Librerías de Go: 
Biblioteca estándar de Go (net/http, html/template, encoding/json, sync) / paquetes declarados en app-go/go.mod.

## Librerías de Python (auth-service):
FastAPI, Uvicorn, bcrypt, PyJWT (listadas en auth-service/requirements.txt).

## Asistencia de Inteligencia Artificial:
Gemini (Google AI): Apoyo a la redacción y corrección de ortografía, junto con el apoyo a la creación y orientación básica para el proyecyo
ChatGpt (Google AI): Apoyo para corrección de errores en codigo como en otras áreas del proyectos 

## Instalación y Ejecución

### 1. Clonar el repositorio y configurar variables de entorno
Ejecutar en ambos equipos (Equipo Servidor y Equipo Cliente):
```bash
git clone [https://github.com/zlkd4rk/Integrated-Project.git](https://github.com/zlkd4rk/Integrated-Project.git)
cd Integrated-Project
cp .env.example .env
``` 

### 2. Instalar dependencias y compilar 
## En el Equipo Servidor:
# Microservicio de autenticación FastAPI
```bash
cd auth-service
python3 -m venv venv
source venv/bin/activate        # En Windows: venv\Scripts\activate
pip install -r requirements.txt
cd ..
```
# Servidor HTTP en Go
```bash
cd app-go
go mod download
go test ./...
go build ./...
cd ..
```
## En el Equipo Cliente (Interfaz Gráfica):
```bash
cd app-go
go mod download
go test ./...
go build ./...
cd ..
```
### 3. Ejecución en dos equipos 
# En el Equipo Servidor:
Iniciar FastAPI:
```bash
cd auth-service && source venv/bin/activate
uvicorn main:app --host 0.0.0.0 --port 8000
```
Iniciar servidor Go:
```bash
cd app-go && go run ./cmd/servidor
```
# En el Equipo Cliente:

* Configurar en .env la IP del servidor y ejecutar la interfaz gráfica: 
```bash
cd app-go && go run ./cmd/cliente
```