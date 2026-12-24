// sw.js: el service worker de apps/web, lo mínimo para que la app se pueda instalar (PWA).
//
// Cómo funciona: un service worker es un script que el navegador corre aparte de la página y que puede interceptar
// sus peticiones. Este NO intercepta nada (no tiene oyente de `fetch`): todo va a la red como si no existiera. Solo se
// instala y toma el control en cuanto hay una versión nueva, para que una tablet no se quede con una vieja.
//
// Por qué tan poco: qué funciona sin conexión es una decisión propia (3.6, modo sin conexión), con su ADR. Guardar en
// caché respuestas de la API sin esa decisión podría mostrar una sesión o un menú que ya no son ciertos. Lo que sí
// queda listo es el lugar donde vivirá.

// `install`: la versión nueva se activa sin esperar a que se cierren las pestañas de la anterior.
self.addEventListener('install', () => {
  void self.skipWaiting();
});

// `activate`: toma el control de las pestañas abiertas desde ya.
self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim());
});
