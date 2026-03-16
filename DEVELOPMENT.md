# Desarrollo con Hot Reload

Para ver los cambios de la UI al instante (sin rebuild completo).

> **Desarrollo remoto:** Si quieres correr Cursor contra un servidor remoto (código y agentes en otra máquina), sigue [REMOTE_DEV.md](REMOTE_DEV.md).

## Requisitos

- **Node.js** y npm
- **Backend**: Go instalado **o** Docker

## Dos terminales

**Terminal 1 – Backend (API + SMTP):**

*Si tienes Go instalado:*
```bash
npm run dev:backend
```

*Para probar el modo SaaS (mail.ers.lat: homepage, login, buzones, invitaciones):*
```bash
npm run dev:backend:saas
```
Con esto verás la landing de registro/login y, tras crear cuenta, el selector de buzón y la gestión de invitaciones en la esquina superior derecha.

*Si NO tienes Go (usa Docker):*
```bash
# Primero construye la imagen (una vez):
docker build -t mailpit-dev .

# Luego ejecuta:
npm run dev:backend:docker
```

**Terminal 2 – Frontend con HMR:**
```bash
npm run dev
```

Abre **http://localhost:8025/** en el navegador. Los cambios en `.vue`, CSS y JS se aplican sin recargar.

**Importante:** El backend DEBE estar corriendo en el puerto 8026. Si no lo inicias, verás errores de WebSocket y la API no funcionará.

### Instalar Go (recomendado para desarrollo)

En macOS con Homebrew: `brew install go`

## Flujo

- **Vite** sirve la UI en el puerto **8025** con Hot Module Replacement (HMR)
- **Mailpit** corre en el puerto **8026** solo con la API y SMTP
- Las peticiones a `/api/*` se reenvían al backend en el 8026
- Para probar correo: SMTP sigue en el puerto 1025

## Producción

Cuando termines el desarrollo, haz el build normal:

```bash
npm run build
go build -o mailpit .
./mailpit
```
