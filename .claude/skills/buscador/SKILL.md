---
name: buscador
description: Lanza el agente investigador-restaurantero para investigar con fuentes lo que un sprint de Umami necesita de terceros (SAT y CFDI 4.0, PAC, pasarelas y terminales, plataformas de reparto, WhatsApp, mapas, impresoras) antes de escribir código.
argument-hint: "[sprint, sesión o tema, ej. 3.1 o 'factura global CFDI 4.0']"
disable-model-invocation: true
context: fork
agent: investigador-restaurantero
---

# Investigar

Tema o sprint que se pidió:

$ARGUMENTS

(Si está vacío, toma el sprint actual de la sección «Estado» de `CLAUDE.md` y dilo al inicio de tu respuesta.)

Si la información ya existe en `docs/src/adr/`, `docs/src/conceptos/` o `contracts/` y está vigente, dilo al inicio,
investiga solo lo que falte y no repitas lo que ya hay.

Sigue tus instrucciones de agente completas. No escribas archivos: entrega el paquete y el destino propuesto para
cada pieza.
