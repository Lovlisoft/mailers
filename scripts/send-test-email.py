#!/usr/bin/env python3
"""
Envía correos de prueba a Mailpit (SMTP localhost:1025).
Soporta buzón específico vía token cuando se usa modo SaaS.

Uso:
  python3 scripts/send-test-email.py
  python3 scripts/send-test-email.py iesLPXBRhy3wsacyhqJoW5
"""
import smtplib
import sys
from email.mime.text import MIMEText
from email.mime.multipart import MIMEMultipart

SMTP_HOST = "localhost"
SMTP_PORT = 1025

# Plantillas de correo (subject, from, text, html)
EMAILS = [
    {
        "subject": "Correo de prueba - Mailpit",
        "from": "prueba@ejemplo.com",
        "text": """¡Hola!
Este es un correo de prueba enviado a Mailpit.
Puedes usar Mailpit para capturar correos, ver HTML, inspeccionar encabezados.""",
        "html": """
<style>body{font-family:system-ui;max-width:600px;margin:0 auto;padding:20px;}
.header{background:linear-gradient(135deg,#667eea 0%,#764ba2 100%);color:white;padding:24px;border-radius:8px;}
.content{padding:20px 0;}.footer{color:#6c757d;font-size:12px;margin-top:24px;}</style>
<div class="header"><h1>📬 Correo de prueba</h1><p>Verificación de la interfaz</p></div>
<div class="content"><p>¡Hola!</p><p>Este es un correo de prueba para ver cómo se renderiza en Mailpit.</p></div>
<div class="footer">Generado por scripts/send-test-email.py</div>""",
    },
    {
        "subject": "Bienvenida a tu buzón",
        "from": "noreply@sistema.com",
        "text": """Bienvenido!
Tu buzón está listo. Recibirás aquí los correos capturados.
Puedes organizarlos con etiquetas y buscar por contenido.""",
        "html": """
<style>body{font-family:system-ui;max-width:600px;margin:0 auto;padding:20px;}
.box{background:#f0f9ff;border-left:4px solid #0284c7;padding:16px;margin:16px 0;border-radius:4px;}
.btn{display:inline-block;background:#0284c7;color:white;padding:10px 20px;text-decoration:none;border-radius:6px;margin-top:12px;}</style>
<h2>Bienvenido a tu buzón</h2>
<div class="box"><strong>Tu buzón está activo.</strong><br>Los correos se guardarán aquí automáticamente.</div>
<a href="#" class="btn">Abrir Mailpit</a>""",
    },
    {
        "subject": "Recordatorio: Reunión mañana 10:00",
        "from": "calendario@empresa.com",
        "text": """Recordatorio de reunión
Tienes una reunión programada para mañana a las 10:00.
Lugar: Sala de conferencias A.""",
        "html": """
<style>body{font-family:system-ui;max-width:600px;margin:0 auto;padding:20px;}
.card{background:#fefce8;border:1px solid #eab308;padding:20px;border-radius:8px;}
.time{font-size:1.2em;font-weight:bold;color:#854d0e;}</style>
<h2>📅 Recordatorio de reunión</h2>
<div class="card">
  <p class="time">Mañana 10:00</p>
  <p><strong>Lugar:</strong> Sala de conferencias A</p>
  <p><strong>Asunto:</strong> Revisión del proyecto</p>
</div>""",
    },
]


def build_message(template: dict, to_addr: str) -> MIMEMultipart:
    msg = MIMEMultipart("alternative")
    msg["Subject"] = template["subject"]
    msg["From"] = template["from"]
    msg["To"] = to_addr
    msg.attach(MIMEText(template["text"].strip(), "plain", "utf-8"))
    msg.attach(MIMEText(template["html"].strip(), "html", "utf-8"))
    return msg


def send_batch(mailbox_token: str | None = None) -> None:
    # Destinatario: token@localhost para enrutar a buzón SaaS, o genérico
    to_addr = f"{mailbox_token}@localhost" if mailbox_token else "inbox@localhost"

    try:
        with smtplib.SMTP(SMTP_HOST, SMTP_PORT) as server:
            # En modo SaaS, el token en To (token@localhost) enruta al buzón
            sent = 0
            # Envío 1, 2, 3: correos diferentes
            for i, t in enumerate(EMAILS, 1):
                msg = build_message(t, to_addr)
                server.send_message(msg)
                sent += 1
                print(f"  ✅ ({sent}) {t['subject']}")

            # Repetir el primero 3 veces para simular buzón lleno
            for _ in range(3):
                msg = build_message(EMAILS[0], to_addr)
                server.send_message(msg)
                sent += 1
                print(f"  ✅ ({sent}) {EMAILS[0]['subject']} (réplica)")

            # Una réplica más del segundo
            msg = build_message(EMAILS[1], to_addr)
            server.send_message(msg)
            sent += 1
            print(f"  ✅ ({sent}) {EMAILS[1]['subject']} (réplica)")

        print(f"\n✅ {sent} correos enviados correctamente.")
        print("   Abre http://localhost:8025/ para ver tu buzón.")
        if mailbox_token:
            print(f"   (Buzón: token {mailbox_token[:8]}...)")
    except Exception as e:
        print(f"❌ Error: {e}")
        raise SystemExit(1)


if __name__ == "__main__":
    token = sys.argv[1].strip() if len(sys.argv) > 1 else None
    if token:
        print(f"Enviando correos al buzón con token {token[:8]}...\n")
    else:
        print("Enviando correos (buzón por defecto)...\n")
    send_batch(token)
