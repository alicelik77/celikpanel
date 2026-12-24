---
id: apps-wordpress
title: Aplicaciones, herramientas de WordPress y análisis de software malicioso
roles: [admin, reseller, customer]
topics: [domain.applications#catalogue, domain.security.malware#malware]
keywords: [wordpress, prestashop, nextcloud, drupal, joomla, mediawiki, instalar, plugin, actualizar, sitio de pruebas, software malicioso, malware, virus, clamav, cuarentena]
---

**Aplicaciones**, la sección que va justo después de **Sitio** en la página de un dominio, instala una aplicación preparada en un sitio PHP y ofrece herramientas para WordPress. En un sitio de otro tipo explica cómo convertirlo en un sitio PHP; cuando su suscripción no incluye el instalador de aplicaciones, dice quién puede añadirlo. El análisis de software malicioso está en la sección **Seguridad**.

## Instalar una aplicación {#catalogue}

El catálogo puede contener WordPress, PrestaShop, Nextcloud, Drupal, Joomla y MediaWiki; el administrador decide cuáles se ofrecen. Cada una es la versión oficial, que se comprueba antes de descomprimirla.

Un sitio contiene una sola aplicación, y solo se instala en un sitio vacío, para no sobrescribir nada suyo. Un sitio que solo contiene la página de bienvenida de CelikPanel cuenta como vacío, también si se creó para archivos estáticos y se cambió después a PHP. Debajo de cada aplicación, la página dice si este sitio está listo o qué falta:

- **Necesita PHP …**: cambie la versión de PHP del sitio en **Ajustes de PHP**, en la sección **Sitio**.
- Faltan extensiones de PHP: el administrador instala los paquetes indicados.
- La carpeta pública del sitio ya contiene archivos: muévalos o elimínelos, o use un subdominio nuevo como `blog.magaza.celikpanel.net`.
- No se pudo leer la carpeta pública del sitio: el administrador del servidor comprueba la carpeta del sitio.
- No está disponible para este sitio: pida a su proveedor que la ofrezca.

Pulse **Instalar** y confirme. El panel crea la base de datos y ejecuta la configuración de la propia aplicación.

Cuando el sitio ya contiene una aplicación, el catálogo deja de mostrarse: la sección muestra la aplicación instalada con sus acciones. Para instalar otra, quite primero la actual, si la sección ofrece **Quitar**, o use otro dominio o subdominio.

## La contraseña de administrador, que se muestra una vez {#password-once}

Al terminar la configuración, la página muestra el **Administrador** y la **Contraseña** de la aplicación. Guarde la contraseña en ese momento y pulse **La he guardado**: después, CelikPanel no la conserva. **Abrir administración** abre la página de inicio de sesión de la aplicación. Si la página se cerró antes de que viera la contraseña, **Mostrar la contraseña (una vez)** la muestra una vez más.

WordPress es diferente: abre su propia página de configuración, donde usted elige el nombre del sitio y su administrador.

## Cuando la configuración no termina {#setup-failed}

- **Reintentar configuración**: los archivos están en su sitio, pero la configuración de la aplicación se detuvo. Continúa donde se detuvo.
- No se sabe el resultado (se perdió una respuesta): pulse **Quitar** para limpiar y después instale de nuevo.
- La instalación falló: no quedó nada en el sitio; lea el motivo e inténtelo de nuevo.

## Quitar una aplicación {#removing}

**Quitar** le pide que escriba el dominio. Los archivos de la aplicación desaparecen y el sitio muestra su página provisional. Su base de datos se conserva salvo que marque **Eliminar también su base de datos**; lo mismo ocurre con la carpeta de datos de Nextcloud.

## Herramientas de WordPress {#wordpress}

Las **Herramientas de WordPress** aparecen cuando WordPress está en el sitio. Muestran la versión de WordPress, los plugins y los temas, con las actualizaciones de wordpress.org.

- **Actualizar a …** actualiza WordPress; **Actualizar los plugins seleccionados** actualiza los plugins marcados.
- Antes de cada actualización se hace una copia de seguridad. Si la actualización falla, el sitio vuelve a quedar como estaba.
- Si no se sabe el resultado, abra el sitio. Si no funciona, restaure en la sección **Copias de seguridad** la copia que indica el mensaje.
- Temas: actualícelos desde el Escritorio de WordPress, después de hacer una copia de seguridad. CelikPanel no los instala, porque wordpress.org no publica sumas de comprobación para los temas.
- **Instalar automáticamente las versiones de seguridad y mantenimiento de WordPress** lo comprueba una vez al día. Las versiones principales siguen siendo decisión suya.

**Copiar a otro sitio (sitio de pruebas)** copia los archivos y la base de datos a un sitio PHP vacío de la misma suscripción y cambia la dirección en su contenido. Elija el **Sitio de destino** y pulse **Copiar**. La copia cuenta para sus límites; no se ofrece copiar de vuelta al sitio en producción.

## Análisis de software malicioso {#malware}

En la sección **Seguridad**, **Análisis de software malicioso** comprueba los archivos del sitio con ClamAV. Pulse **Analizar este sitio** o **Analizar todos los sitios de la suscripción**. En el servidor se ejecuta un solo análisis a la vez, con prioridad baja; la página muestra su avance.

Nada se elimina automáticamente. Cada archivo infectado se puede apartar con **Poner en cuarentena**, devolver a su lugar con **Reponer** o borrar con **Eliminar definitivamente**. Después de un hallazgo, cambie las contraseñas del sitio y actualice su software.

Si ClamAV no está instalado o aún no tiene firmas, el análisis no se puede ejecutar; con firmas antiguas se ejecuta, pero el resultado advierte de que pueden pasarse por alto amenazas más recientes. En ambos casos, el administrador actúa en **Componentes** y usted inicia de nuevo el análisis.
