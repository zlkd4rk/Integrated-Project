# Integrated-Project
# Plataforma Empresarial Distribuida: Sistema de Gestión de Correos

Este repositorio contiene el código fuente (cliente y servidor en Go), el microservicio de autenticación en FastAPI, la configuración de infraestructura de red y la documentación técnica del proyecto integrador.

## Presentación del Proyecto
- **[Enlace al video de presentación](https://drive.google.com/drive/folders/1nvStXRS_E7MsvUriILg4JqHhyJCze5G3?usp=sharing)**

## Documentación Académica (POO)
- **[Fase 2 — Especificación y Arquitectura](https://github.com/zlkd4rk/Integrated-Project/blob/main/docs/POO%20Fase%202%20PI.pdf)**
- **[Fase 3 — Diseño Detallado y Plan de Pruebas](https://github.com/zlkd4rk/Integrated-Project/blob/main/docs/Fase3_POO_Grupo_5.pdf)**
- **[Fase 4 — Informe Final de Implementación y Pruebas](https://github.com/zlkd4rk/Integrated-Project/blob/main/docs/Fase4_POO_Grupo5.pdf)**

---

## Arquitectura del Proyecto

El proyecto implementa una solución tecnológica distribuida entre dos sedes (Sede A y Sede B), integrando desarrollo de software, seguridad e infraestructura de comunicaciones:
- **App-Go:** Servidor HTTP REST y cliente de consola desarrollados en Go para la gestión de correos internos, control de propiedad (anti-IDOR) y administración por roles.
- **Auth-Service:** API REST desarrollada en FastAPI (Python) para el registro, autenticación con contraseña (*bcrypt*), verificación en dos pasos mediante código OTP de 6 dígitos (vigencia de 5 minutos) y emisión de tokens JWT (`HS256`).
- **Network:** Infraestructura de red segmentada mediante VLANs, enrutamiento OSPFv2, Router-on-a-Stick con OpenWrt y switches Cisco, conectando ambas sedes a través de un enlace inalámbrico.

## Requisitos de Ejecución
- **Software**: Go 1.23+, Python 3.10+, Cisco Packet Tracer.
- **Dependencias Python**: fastapi, uvicorn, bcrypt, PyJWT (listadas en auth-service/requirements.txt).
- **Infraestructura**: Imágenes de OpenWrt, switches Cisco (LACP/PAgP, RSTP).
- **Despliegue**: WSL (Windows Subsystem for Linux) o entorno Linux/Windows nativo.

## Estructura del Repositorio

Integrated-Project/
├── app-go/
│   ├── cmd/
│   │   ├── cliente/
│   │   │   └── main.go             # Arranca la interfaz gráfica (llama a internal/gui)
│   │   └── servidor/
│   │       └── main.go             # Arranca el servidor HTTP REST
│   ├── data/
│   │   └── .gitkeep                # Mantiene la carpeta data/ en Git sin subir los .json locales
│   ├── internal/
│   │   ├── cliente/
│   │   │   └── cliente.go          # Cliente HTTP hacia servidor Go y FastAPI
│   │   ├── config/
│   │   │   └── config.go           # Lectura de variables desde .env (sin secretos en código)
│   │   ├── gui/
│   │   │   ├── gui.go              # Interfaz gráfica completa (Login, OTP, Bandejas, Admin, Errores)
│   │   │   └── gui_test.go         # Pruebas unitarias de la interfaz gráfica
│   │   ├── handler/
│   │   │   └── handler.go          # Rutas REST, anti-IDOR y manejo de FastAPI caído
│   │   ├── middleware/
│   │   │   ├── jwt.go              # Validación HMAC-SHA256 con JWT_SECRET
│   │   │   └── jwt_test.go         # Pruebas unitarias JWT
│   │   ├── modelo/
│   │   │   └── modelo.go           # Structs Correo, Usuario, FiltroCorreo, Estadisticas
│   │   ├── repositorio/
│   │   │   ├── repositorio.go      # Persistencia atómica en JSON con mutex
│   │   │   └── repositorio_test.go # Pruebas unitarias de persistencia
│   │   └── servicio/
│   │       └── servicio.go         # Reglas de negocio
│   ├── go.mod
│   └── go.sum
├── auth-service/
│   ├── main.py                     # API FastAPI (/login, /verify-otp, /register, /activate, /admin/users)
│   └── requirements.txt            # Dependencias Python (74 bytes, ya poblado en el .zip)
├── network/                        # SE CONSERVA de tu repositorio actual
│   ├── addressing/
│   ├── configs/
│   └── diagrams/
├── docs/                           
│   ├── POO Fase 2 PI.pdf
│   ├── Fase3_POO_Grupo_5.pdf
│   ├── Fase4_POO_Grupo5.pdf        
│   └── Interfaz_POO_Grupo5.pdf     
├── .env.example                    # Plantilla de variables de entorno 
├── .gitignore                      # Ignora .env, binarios y archivos de datos 
├── LICENSE
└── README.md                       # Fusionado 