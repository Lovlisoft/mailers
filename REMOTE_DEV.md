# Desarrollo remoto con Cursor (Remote SSH)

Esta guía te permite trabajar en el proyecto con **Cursor** desde tu máquina local mientras el código y los agentes se ejecutan en un **servidor remoto** (Linux, VM, cluster, etc.).

**Varias instancias de Cursor:** Si usas distintas aplicaciones/instancias de Cursor por proyecto o cuenta, conecta por Remote-SSH desde la instancia que uses para este repo. Los hosts SSH y la sesión remota son independientes por instancia.

## 1. Requisitos en el servidor remoto

En la máquina remota debe estar instalado:

- **Git**
- **Node.js** (v18+) y **npm**
- **Go** (1.21+) — recomendado para desarrollo; si no, Docker
- **SSH** con acceso por clave (tu usuario debe poder hacer `ssh usuario@host-remoto`)

Ejemplo en Ubuntu/Debian:

```bash
sudo apt update
sudo apt install -y git nodejs npm golang-go
```

## 2. Configurar SSH en tu máquina local

En tu **computadora local** (donde abres Cursor), configura el acceso SSH.

**Para este proyecto** el host ya está definido en `~/.ssh/config` como:

```sshconfig
Host mailer-dev
    HostName 192.168.68.69
    User abimael
    IdentityFile ~/.ssh/mando-github
    IdentitiesOnly yes
```

(Si usas otro usuario o IP, edita ese bloque.)

Para no escribir la contraseña cada vez, configura acceso por clave en el remoto:

```bash
ssh-copy-id mailer-dev
```

Te pedirá la contraseña una vez; después podrás usar `ssh mailer-dev` y rsync sin volver a introducirla. **No guardes nunca la contraseña en ningún archivo del repositorio.**

Comprueba la conexión:

```bash
ssh mailer-dev
```

## 3. Subir el proyecto al servidor remoto

Tienes dos opciones.

### Opción A: Clonar el repo en el remoto

Si el código está en GitHub/GitLab:

```bash
ssh mailer-dev
cd ~  # o el directorio donde quieras el proyecto
git clone https://github.com/tu-org/mailer.git
# o: git clone git@github.com:tu-org/mailer.git
exit
```

### Opción B: Sincronizar desde tu máquina local

Desde tu máquina local (en la carpeta del proyecto):

```bash
rsync -avz --exclude node_modules --exclude .git ./ mailer-dev:~/apps/mailer/
```

Para este proyecto el host `mailer-dev` apunta a `192.168.68.69` (usuario `abimael`). La ruta en el remoto es la misma que en local: `~/apps/mailer/`. Luego en el remoto instala dependencias (ver paso 5).

## 4. Conectar Cursor al servidor remoto

1. Abre **Cursor** en tu máquina local.
2. `Cmd+Shift+P` (Mac) o `Ctrl+Shift+P` (Windows/Linux) → **Command Palette**.
3. Escribe: **Remote-SSH: Connect to Host…**
4. Elige el host que configuraste (ej. `mailer-dev`).
5. Se abrirá una nueva ventana de Cursor conectada al remoto. La primera vez instalará el **Cursor Server** en el remoto (puede tardar un poco).
6. **File → Open Folder** y selecciona la carpeta del proyecto en el remoto: **`/home/abimael/apps/mailer`** (misma estructura que en local: `~/apps/mailer/`).

A partir de aquí, el código, la terminal y los agentes de Cursor trabajan **en el servidor remoto**.

## 5. Configurar el proyecto en el remoto

Con la carpeta del proyecto abierta en Cursor (ya conectado por SSH):

**Terminal 1 – dependencias y entorno:**

```bash
npm install
cp .env.example .env
# Edita .env si necesitas (MP_SAAS_MODE, etc.)
```

**Terminal 2 – backend:**

```bash
npm run dev:backend
# o con SaaS: npm run dev:backend:saas
```

**Terminal 3 – frontend (Vite):**

```bash
npm run dev
```

El backend escucha en el puerto **8026** y Vite en **8025**. En el remoto, el proxy de Vite (`localhost:8026`) es correcto porque ambos procesos corren en la misma máquina.

## 6. Acceder a la app desde tu navegador local

Para abrir la UI en **tu** navegador (en tu PC), Cursor debe reenviar los puertos del remoto a tu máquina.

1. Con la sesión Remote SSH abierta, en la **barra inferior** de Cursor verás algo como **Ports** o un icono de puertos.
2. O bien: **View → Ports** (o `Cmd+Shift+P` → “Ports: Focus on Ports View”).
3. Pulsa **Forward a Port** y añade:
   - **8025** (UI de Mailpit)
   - Opcional: **8026** (API), **1025** (SMTP) si quieres usarlos desde tu máquina.

4. Cursor mostrará un enlace tipo `localhost:8025`. Ábrelo en tu navegador **local** y estarás usando la app que corre en el remoto.

Si prefieres que los puertos se reenvíen solos al arrancar el backend/frontend, en **Settings** busca “Remote: Auto Forward Ports” y activa el reenvío automático (o añade `8025` y `8026` en “Remote: Forwarded Ports”).

## 7. Resumen del flujo

| Dónde        | Qué ocurre |
|-------------|------------|
| **Tu PC**   | Cursor (ventana, teclado, extensiones), navegador en `localhost:8025` |
| **Remoto**  | Código, `npm run dev`, `go run`, agentes de Cursor, base de datos |

- Editas en Cursor → los archivos se modifican en el remoto.
- Los agentes leen y escriben código en el remoto.
- La terminal de Cursor ejecuta comandos en el remoto.
- El navegador local accede a la app gracias al reenvío del puerto 8025.

## 8. Problemas frecuentes

- **"Terminal sandbox could not start" (AppArmor, kernel 6.2+):** El mensaje aparece en el **servidor remoto** (Linux). Tienes dos opciones:
  1. **Desactivar la restricción en el servidor** (solución rápida; requiere sudo en 192.168.68.69). Conéctate por SSH y ejecuta:
     ```bash
     ssh mailer-dev
     sudo sysctl -w kernel.unprivileged_userns_clone=1
     sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0
     ```
     Para que sea permanente: `echo 'kernel.unprivileged_userns_clone=1' | sudo tee -a /etc/sysctl.d/99-cursor.conf` y lo mismo con `kernel.apparmor_restrict_unprivileged_userns=0`, luego `sudo sysctl --system`.
  2. **Perfil AppArmor oficial de Cursor** (más correcto, sin relajar el sistema): en el remoto instala el paquete que proporciona Cursor. En Ubuntu/Debian:
     ```bash
     curl -fsSL https://downloads.cursor.com/lab/enterprise/cursor-sandbox-apparmor_0.4.0_all.deb -o /tmp/cursor-sandbox-apparmor.deb
     sudo dpkg -i /tmp/cursor-sandbox-apparmor.deb
     ```
     Reinicia Cursor (cierra la ventana Remote-SSH y vuelve a conectar). Si sigue fallando, en los foros de Cursor hay parches adicionales para el perfil en Ubuntu 24.04.
- **Los archivos de la aplicación no se ven** (carpeta vacía o solo unos pocos):
  1. **Comprueba que el proyecto está en el remoto:** en tu Mac ejecuta `ssh mailer-dev "ls -la ~/apps/mailer/"`. Deberías ver `package.json`, `go.mod`, `server/`, etc. Si no, sincroniza antes: `rsync -avz --exclude node_modules --exclude .git ./ mailer-dev:~/apps/mailer/`.
  2. **Abre la carpeta correcta en Cursor:** tras conectar por Remote-SSH, usa **File → Open Folder** y escribe o elige **`/home/abimael/apps/mailer`** (ruta absoluta). No abras solo `/home/abimael` ni `~`; tiene que ser la carpeta del proyecto.
  3. **Recarga la ventana:** a veces el servidor remoto de Cursor tarda. `Cmd+Shift+P` → **Developer: Reload Window**. Vuelve a abrir la carpeta `/home/abimael/apps/mailer` si hace falta.
  4. **Revisa la conexión:** en la barra inferior debe decir algo como “SSH: mailer-dev”. En **View → Output** elige el canal “Remote - SSH” y mira si hay errores al conectar o al listar archivos.
- **“Broken pipe” o desconexiones:** En `~/.ssh/config` para ese host, desactiva multiplexing (`ControlPath none`, `ControlMaster no`, `ControlPersist no`).
- **La extensión Remote SSH no aparece:** Asegúrate de usar la de Cursor (no la de VS Code). En extensiones busca “Remote - SSH” y que sea de Cursor/Anysphere.
- **Puerto 8025 no abre en local:** Revisa la vista **Ports** y que el puerto 8025 esté en “Forwarded” y con visibilidad “Public” o “Private” según quieras.
- **API/WebSocket fallan:** El proxy de Vite apunta a `localhost:8026` en el remoto; está bien. Comprueba que el backend esté en marcha en el remoto y que hayas reenviado el puerto 8026 si accedes a la API desde fuera de Cursor.
- **"permission denied" con Docker (dial unix /var/run/docker.sock):** Tu usuario en el remoto no está en el grupo `docker`. En el servidor (como usuario con sudo):
  ```bash
  sudo usermod -aG docker abimael
  ```
  Cierra sesión SSH y vuelve a entrar (o ejecuta `newgrp docker` en la misma sesión) para que el grupo tenga efecto. Después `docker compose up -d` debería funcionar sin `sudo`.

Para el flujo de desarrollo con hot reload (sin remoto), sigue [DEVELOPMENT.md](DEVELOPMENT.md).
