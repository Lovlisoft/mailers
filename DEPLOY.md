# Despliegue con Docker

Despliegue automático de Mailpit con Docker Compose: base de datos SQLite persistente, puertos y variables de entorno configurables.

## Requisitos

- Docker
- Docker Compose v2 (o `docker compose` integrado)

## Despliegue rápido

```bash
# Clonar o entrar en el directorio del proyecto (raíz del repo)
cd /ruta/al/proyecto

# (Opcional) Configurar variables: copiar ejemplo y editar
cp .env.example .env

# Construir y levantar
docker compose up -d
```

- **Web UI:** http://localhost:8025  
- **SMTP:** `localhost:1025`  
- **POP3:** `localhost:1110`

La base de datos SQLite se persiste en el volumen `mailpit-data`. No hace falta instalar ni configurar la base de datos aparte.

## Variables de entorno

Puedes usar un archivo `.env` en la raíz del proyecto (o exportar las variables en el shell). Las que usa el `docker-compose.yml` son:

| Variable | Por defecto | Descripción |
|----------|-------------|-------------|
| `MP_UI_PORT` | 8025 | Puerto de la interfaz web |
| `MP_SMTP_PORT` | 1025 | Puerto SMTP |
| `MP_POP3_PORT` | 1110 | Puerto POP3 |
| `MP_SAAS_MODE` | false | Activar modo SaaS (usuarios, buzones, invitaciones) |
| `MP_SESSION_SECRET` | — | **Requerido en producción si SaaS:** secreto para cookies de sesión |
| `MP_MAX_MESSAGES` | 500 | Máximo de mensajes por buzón |
| `MP_MAX_AGE` | — | Antigüedad máxima (ej. `7d`, `24h`) |
| `MP_LABEL` | — | Etiqueta de la instancia |

Más opciones en `.env.example` y en la documentación de Mailpit (variables `MP_*`).

## Modo SaaS

Para usar la funcionalidad SaaS (mail.ers.lat):

1. En `.env`:
   ```env
   MP_SAAS_MODE=true
   MP_SESSION_SECRET=un-secreto-largo-y-aleatorio-en-produccion
   ```
2. Reiniciar:
   ```bash
   docker compose up -d
   ```

## Comandos útiles

```bash
# Ver logs
docker compose logs -f mailpit

# Parar
docker compose down

# Parar y eliminar volumen (borra la base de datos)
docker compose down -v

# Reconstruir imagen tras cambios
docker compose up -d --build
```

## Estructura del despliegue

- **Imagen:** construida con el `Dockerfile` (Go + frontend empaquetado).
- **Volumen:** `mailpit-data` → montado en `/data`; ahí se crea `mailpit.db` (SQLite).
- **Healthcheck:** el propio binario expone `readyz`; Docker lo usa para comprobar que el servicio está listo.

No se requiere base de datos externa: todo se instala y persiste con el propio `docker compose up -d`.

---

## Despliegue en Dokploy

[Dokploy](https://dokploy.com) es un PaaS autoalojado que puede desplegar esta aplicación desde un repositorio Git usando Docker Compose.

### Requisitos en Dokploy

- Una instancia de Dokploy en marcha (con Traefik y red `dokploy-network`).
- Repositorio Git accesible (GitHub, GitLab, Gitea, Bitbucket).

### Pasos en la UI de Dokploy

1. **Nuevo proyecto**  
   Crear un proyecto y dentro de él un nuevo servicio de tipo **Docker Compose**.

2. **Origen del código**  
   - **Compose Path:** `./docker-compose.dokploy.yml`  
   - **Rama:** la que uses (p. ej. `main` o `develop`).  
   - Conectar el repositorio (Git/GitHub/etc.) del proyecto.

3. **Variables de entorno**  
   En la pestaña **Environment** definir al menos:
   - `MP_SAAS_MODE` = `true` o `false`.
   - Si `MP_SAAS_MODE=true`: `MP_SESSION_SECRET` (secreto largo y aleatorio).  
   Opcionales: `MP_MAX_MESSAGES`, `MP_MAX_AGE`, `MP_LABEL`, etc. (ver tabla más arriba).

4. **Dominio (Web UI)**  
   - **Recomendado:** en la pestaña **Domains** añadir el dominio para la aplicación (p. ej. `mail.tudominio.com`) y puerto **8025**. Dokploy configurará Traefik y Let’s Encrypt.  
   - **Alternativa:** editar `docker-compose.dokploy.yml`, descomentar el bloque `labels` de Traefik y sustituir `mail.tudominio.com` por tu dominio.

5. **SMTP y POP3**  
   Los puertos 1025 (SMTP) y 1110 (POP3) se exponen en el servicio. Para que clientes externos envíen o recojan correo, en la configuración del servicio en Dokploy expón esos puertos (o usa el proxy TCP de tu proveedor si aplica).

6. **Desplegar**  
   Pulsar **Deploy**. La primera vez se construye la imagen y se crea el volumen `mailpit-data` para SQLite.

### Notas

- El archivo `docker-compose.dokploy.yml` usa la red externa `dokploy-network` y **no** define `container_name`, tal como recomienda Dokploy (logs y métricas).
- Los volúmenes con nombre (`mailpit-data`) son compatibles con las copias de seguridad de volúmenes de Dokploy.
- Para redeploy automático desde Git, configura el **webhook** que Dokploy te proporciona en tu repositorio.
