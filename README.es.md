# SportLibre

[English](README.md) · **Español**

Un frontend propio para ver deporte. Lee los partidos del día de Rojadirecta, encuentra el vídeo dentro de la página a la que lleve cada enlace y lo reproduce en una interfaz limpia, sin abrir la página original en tu navegador.

La idea viene de [SafeTwitch](https://codeberg.org/SafeTwitch/safetwitch), que hace lo mismo con Twitch: tu servidor habla con la web y tú solo hablas con tu servidor. Esto es más pequeño y tiene un problema que SafeTwitch no tiene, porque aquí cada enlace lleva a una página distinta.

![Portada con los partidos del día agrupados por deporte y competición](docs/home.png)

## Cómo funciona

```mermaid
flowchart TB
  R[Rojadirecta] -->|HTML| E["/api/events"]
  E --> H[Portada: partidos por deporte]
  H -->|eliges uno| V["/api/resolve"]
  V --> C[Chromium sin ventana<br/>abre la página del reproductor]
  C -->|primer .m3u8 que pide| V
  V --> P[hls.js en tu navegador]
  P <-->|playlist y segmentos| X["/api/proxy"]
  X <--> N[CDN del vídeo]
```

Las páginas de los reproductores montan la dirección del vídeo con JavaScript y caduca pronto, así que leer el HTML no basta. El backend abre la página en un Chromium sin ventana, escucha su tráfico de red, iframes incluidos, y se queda con el primer `.m3u8` que pide. Cada intento usa un perfil de usar y tirar y se rinde a los 45 segundos.

Muchos servidores de vídeo solo responden si la petición lleva el mismo `Referer` y `User-Agent` que mandó el reproductor, y una página web no puede poner esas cabeceras por su cuenta. Por eso el vídeo pasa por `/api/proxy`: el backend pide la playlist con las cabeceras que vio al resolver, y la reescribe para que cada segmento también pase por el proxy.

![Reproductor con la barra de partidos del día encima](docs/watch.jpg)

## Probarlo

Hacen falta Go, Node y `ungoogled-chromium` en `/usr/bin/ungoogled-chromium` (la ruta está en `streams.go`).

```sh
cd frontend && npm install && cd ..
make dev
```

El frontend está en `http://localhost:5173` y el backend en el puerto 8080.

Está pensado para correr en tu máquina. El proxy descarga cualquier dirección https que le pasen y no hay usuarios, así que no dejes el puerto 8080 abierto a internet.

## API

| Método | Ruta | Qué hace |
|---|---|---|
| GET | `/api/events/` | Partidos de hoy con sus enlaces |
| POST | `/api/resolve/` | Recibe `{"url": "..."}` con la página del reproductor, devuelve la dirección del stream |
| GET | `/api/proxy/` | Playlists y segmentos, con las cabeceras que espera el CDN |

Las respuestas son siempre `{status, data}`, un formato que también viene de SafeTwitch.

## Lo que se rompe

Esto depende de páginas de otros, así que se rompe. Rojadirecta cambia de dominio cada cierto tiempo, y sus distintas versiones no siempre tienen la lista de partidos. Los reproductores también cambian a menudo, y cuando pasa hay que ajustar el resolver a mano.

SportLibre no aloja ni guarda ningún vídeo. Lo que hay detrás de cada enlace, y si puedes verlo donde vives, te toca comprobarlo a ti.

## Pendiente

- Sacar del código las estrategias para resolver, y que adaptarse a un cambio no obligue a sacar versión nueva
- Un cliente de terminal, al estilo de [livescore-cli](https://github.com/codeezer/livescore-cli)
- Tests del parser de la lista de partidos

## Hecho con

Go, Gin, goquery y chromedp en el backend. SvelteKit, Svelte 5, Tailwind 4 y hls.js en el frontend.
