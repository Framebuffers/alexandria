# alexandria

Una capa de integración para la [Biblioteca del Congreso Nacional de Chile](https://www.bcn.cl) (BCN) y su API de Ley Chile. No es oficial: la BCN no la creó ni la respalda.

## Qué hace

La API de la BCN necesita una clave personal. Alexandria te permite guardar esa clave en un solo lugar y dar acceso a la API a tus propias aplicaciones sin entregarles la clave.

- Cada usuario inicia sesión y guarda su clave de la BCN en una bóveda cifrada. La primera cuenta se crea en el navegador, en `/setup`, o desde una terminal.
- Cada usuario emite tokens de API, y cada token se limita a los permisos que necesita (leer leyes, exportar leyes, leer el catálogo).
- Las aplicaciones llaman a `/api/v1/bcn/...` con un token. Alexandria llama a la BCN con la clave del dueño del token: búsqueda, listados, texto de las leyes, artículos, versiones, relaciones, proyectos de ley, comisiones y exportación a PDF, HTML, JSON y XML.
- Guarda un registro de auditoría, cuenta el uso por usuario y mantiene un catálogo de las normas que el usuario ha consultado. Los errores del lado de la BCN se devuelven como un 503 simple, sin detalles.

## Cómo ejecutarla

Necesitas Docker con Compose y una clave de la BCN.

1. Copia `bcn-services.example.json` a `bcn-services.json` y escribe el número de servicio de la BCN para cada operación. Los números están en la documentación de la API de la BCN.
2. Ejecuta `./setup`. Crea `.env` con una `APP_KEY` y una contraseña de base de datos nuevas, construye e inicia el stack (la aplicación, la base de datos, un worker de colas y un scheduler) y espera hasta que el servidor responda. Es seguro ejecutarlo de nuevo.
3. Abre `http://localhost:8000`, crea la primera cuenta en `/setup` e ingresa tu clave de la BCN. Si ejecutaste `./setup` desde una terminal, te pide estos datos ahí.

La BCN limita cada clave a una cantidad diaria de solicitudes (unas 500 al momento de escribir esto). Revisa los términos de la BCN para ver el límite actual.

La configuración vive en `.env`. Después de cambiarlo, ejecuta `docker compose up -d` para aplicar el cambio. Registros: `docker compose logs -f alexandria-app` (o `alexandria-worker`, `alexandria-scheduler`).

## Detrás de un proxy inverso

La aplicación habla HTTP plano en el puerto 8000. Para servirla por HTTPS, pon un proxy inverso delante y define esto en `.env`:

```
APP_URL=https://alexandria.example.com
APP_BIND=127.0.0.1
TRUSTED_PROXIES=*
SESSION_SECURE_COOKIE=true
```

- `APP_URL` debe ser la dirección que usa la gente. En producción la aplicación responde solo a las solicitudes para ese host y sus subdominios, y a cualquier otro host le responde 400. Eso incluye la dirección `http://localhost:8000` que muestra `./setup`, así que abre la dirección nueva.
- `APP_BIND=127.0.0.1` publica el puerto solo en esta máquina, así que solo un proxy de esta máquina puede llegar a él.
- `TRUSTED_PROXIES` nombra los proxies cuyos encabezados `X-Forwarded-*` la aplicación acepta como ciertos. Sin él, la aplicación ve a todos los visitantes con la dirección del proxy, y los inicios de sesión fallidos de uno bloquearían a todos.
- `SESSION_SECURE_COOKIE=true` envía las cookies de sesión y de la bóveda solo por HTTPS.

Ejecuta el proxy en la misma máquina que Alexandria y usa `TRUSTED_PROXIES=*` junto con `APP_BIND=127.0.0.1`. Docker muestra a un proxy de la misma máquina como la puerta de enlace de Docker (por ejemplo `172.18.0.1`) y no como `127.0.0.1`, así que escribir `127.0.0.1` en la lista no funciona. Nunca definas `*` mientras otras personas puedan llegar al puerto: podrían enviar encabezados falsos y elegir su propia dirección, lo que anula los límites de inicio de sesión. Si el proxy está en otra máquina, mantén el puerto de la aplicación cerrado para todos los demás con un firewall o una VPN. Un firewall en el host es recomendable en cualquier caso.

Con [Caddy](https://caddyserver.com) instalado en la misma máquina, que obtiene su certificado por sí solo, el proxy son tres líneas en `Caddyfile`:

```
alexandria.example.com {
	reverse_proxy 127.0.0.1:8000
}
```

Otro proxy debe enviar `X-Forwarded-For`, `X-Forwarded-Proto` y `Host`. Caddy lo hace por defecto. Si el proxy corre en un contenedor, `127.0.0.1` es ese contenedor y no esta máquina.

## Stack

- Go, sobre [Laravel for Go](https://laravel.com/go/docs) (`go.laravel.com`)
- PostgreSQL 17
- Inertia 3, React 19, TypeScript, Tailwind CSS 4, compilados con Vite
- Docker Compose

## Licencia y datos

El código está bajo la Licencia Pública General de Affero de GNU, versión 3 (`LICENSE.md`). Si ejecutas una versión modificada para otras personas a través de una red, la AGPL te obliga a ofrecerles su código fuente. Las partes que vienen de la plantilla inicial de Laravel for Go están bajo la licencia MIT; véase `NOTICE.md`.

Los datos de la BCN se publican bajo CC BY-NC-ND 4.0: cita a la BCN, no los uses con fines comerciales y no los alteres. Este proyecto no incluye ninguno de ellos. Solo los hace pasar.
