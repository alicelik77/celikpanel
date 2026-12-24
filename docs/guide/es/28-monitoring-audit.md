---
id: monitoring-audit
title: Supervisión, registro de auditoría y avisos
roles: [admin]
topics: [monitoring, audit]
keywords: [procesador, cpu, memoria, disco, carga, gráfico, auditoría, registro, historial, quién hizo qué, aviso, alerta, tiempo de actividad, servicios, correo]
---

## Supervisión {#monitoring}

**Supervisión** empieza con **Problemas actuales** y **Alertas**, y después dibuja **Procesador**, **Memoria**, **Disco (/)** y **Carga (1 min)**: cada punto es la media de 30 segundos y se conserva 30 días; elija entre **1 hora** y **30 días**. La tarjeta del disco añade la velocidad de lectura y escritura; la de la carga, la red de entrada y de salida. Cuando el procesador o la memoria llegan al 90%, debajo del gráfico aparecen los cinco procesos más activos de ese momento.

**Servicios** muestra cada servicio instalado: desde cuándo está en ejecución, los reinicios de la última hora, el procesador y la memoria. **Sitios web** pide a cada sitio su página de inicio desde este servidor cada 5 minutos y muestra si responde y cuántos días le quedan a su certificado.

Un problema que dura más que el plazo fijado en **Ajustes de alertas** (10 minutos de forma predeterminada) se convierte en una alerta. Las alertas se envían por correo solo a los administradores con la dirección confirmada en **Mi cuenta**, como máximo cuatro mensajes por hora. Mientras el panel o el servidor están detenidos no hay alertas: para los sitios importantes, use además un servicio externo que compruebe su disponibilidad.

## Registro de auditoría {#audit}

**Registro de auditoría** muestra quién hizo qué, empezando por lo más reciente: **Hora**, **Usuario**, **Acción**, **Detalle** e **IP**. Lo que se hace con **Entrar como** muestra ambos nombres. La página muestra las últimas 200 entradas, todavía sin filtro ni búsqueda; Inicio muestra las más recientes en **Actividad reciente**.

Si el registro parece vacío en un servidor que ya se ha usado, recargue la página: es posible que no se haya leído la lista.

## Avisos {#notices}

| Dónde | Qué |
|---|---|
| Inicio, **Requiere atención** | Un servicio detenido, el cortafuegos desactivado o sin guardar, problemas de renovación de certificados, correo sin filtro antispam. |
| Inicio | Una versión nueva del panel, actualizaciones del sistema, problemas de licencia. |
| **Usuarios**, **Avisos de tráfico y disco** | Cuentas y cupos de revendedor al 80% o al 100%. |
| **Supervisión**, **Alertas** | Problemas que duraron más que el plazo de alerta; Inicio muestra cuántas son nuevas. |
| Correo | Alertas de supervisión a los administradores confirmados, avisos de uso, hallazgos de software malicioso, avisos de emergencia de seguridad a los clientes. |
