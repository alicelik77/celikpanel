// Written by scripts/translations.mjs; do not edit by hand.
export const shell: Record<string, string> = {
    'app.name': 'CelikPanel', // e5b380d6
    'recovery.checkingTitle': 'Comprobando el acceso al panel', // 511b6285
    'recovery.checkingHelp': 'Se están confirmando su sesión y la disponibilidad del panel. Esta comprobación no inicia ninguna operación en el servidor.', // f0cea365
    'recovery.authTitle': 'No se pudo comprobar su sesión', // 6231b8af
    'recovery.authHelp': 'CelikPanel no puede confirmar su sesión en este momento. Esta página vuelve a comprobarlo por sí sola; también puede comprobarlo ahora. La administración permanece cerrada hasta que se verifiquen su sesión y el acceso al panel.', // ad8ca77a
    'recovery.startingTitle': 'El panel se está iniciando', // ed84b980
    'recovery.startingHelp': 'El servidor está preparando el acceso al panel. Esta página comprueba automáticamente si ya está listo.', // 0b4bc029
    'recovery.availabilityTitle': 'No se pudo comprobar si el panel está listo', // 7a05219b
    'recovery.availabilityHelp': 'Su sesión se ha verificado, pero no se sabe si el panel está listo. Esta página vuelve a comprobarlo por sí sola y se abre cuando el servidor confirma que está listo y que usted tiene acceso. También puede comprobarlo ahora o recargar la página.', // f63c735e
    'recovery.handoverTitle': 'El panel se reinicia una vez durante la configuración inicial', // edf2c156
    'recovery.handoverHelp': 'La configuración inicial ha protegido el acceso al panel para {host}, y el panel se reinicia una vez para empezar a usar su nuevo certificado. La configuración inicial continúa en el servidor. Esta página lo comprueba por sí sola y se abre cuando el panel está listo; usted no tiene que hacer nada.', // be736734
    'recovery.handoverAddress': 'También puede continuar en la dirección segura del panel:', // 1a46377d
    'recovery.licenseTitle': 'No se pudo comprobar el estado de la licencia', // c1495017
    'recovery.licenseHelp': 'El resultado de la licencia no está disponible. Esto no demuestra que su licencia falte o haya caducado. Esta página vuelve a comprobarlo por sí sola, y la administración se abre cuando el servidor confirma el acceso. También puede comprobarlo ahora.', // 3dab56cf
    'recovery.licenseOfflineEndedTitle': 'Comprobación de la licencia atrasada: administración en pausa', // 7750c2e0
    'recovery.licenseOfflineEndedHelp': 'Este servidor lleva más de 7 días sin poder contactar con el servicio de licencias (celikpanel.net). Esto no significa que su licencia se haya retirado o haya caducado; los sitios, el correo, el DNS y las tareas programadas siguen funcionando. El administrador del servidor debe asegurarse de que este servidor pueda abrir https://celikpanel.net (HTTPS saliente por el puerto 443 y DNS en funcionamiento) y volver a comprobarlo. La administración se abre en cuanto una comprobación tiene éxito; esta página también vuelve a comprobarlo por sí sola.', // 3582f38e
    'recovery.licenseClockBehindTitle': 'El reloj de este servidor está mal: administración en pausa', // 62edea8a
    'recovery.licenseClockBehindHelp': 'El reloj de este servidor marca una hora anterior a la última comprobación de la licencia, o se ha atrasado. Los sitios, el correo, el DNS y las tareas programadas siguen funcionando. El administrador del servidor debe activar la sincronización horaria (por ejemplo: timedatectl set-ntp true) o corregir el reloj y volver a comprobarlo.', // e5e79cfb
    'recovery.bundleTitle': 'No se pudo cargar la interfaz del panel', // 00d8b46d
    'recovery.bundleHelp': 'Recargue CelikPanel para cargar su interfaz actual. El ID de su operación se conserva. Esta vista de recuperación puede leer la misma operación sin volver a iniciarla.', // 2518884b
    'recovery.retry': 'Comprobar el acceso al panel', // 85f79c01
    'recovery.checking': 'Comprobando…', // ec963ffc
    'recovery.operationTitle': 'Estado de la actualización y la recuperación', // 7a17ae68
    'recovery.noOperation': 'En este navegador no hay guardado ningún ID de operación de actualización. Sin el ID exacto, esta página no puede asociar el resultado de una actualización.', // 09841284
    'recovery.operationId': 'ID de operación', // 05a6857f
    'recovery.observationUnavailable': 'No se pudo leer el estado más reciente; se vuelve a leer por sí solo. Si abajo aparece un estado, es el último verificado, no una prueba de que el trabajo siga en curso. No inicie una segunda actualización.', // 8a7b0054
    'recovery.observedAt': 'Última observación verificada', // 12ae3fcf
    'recovery.previousFailure': 'Fallo registrado anteriormente', // 99383f28
    'recovery.checkStatus': 'Comprobar esta operación', // 6378818d
    'recovery.phase.accepted': 'Solicitud de actualización registrada', // ebe42e99
    'recovery.phase.running': 'Último paso registrado: actualización en curso', // 70e8a7c6
    'recovery.phase.recovering': 'Último paso registrado: recuperación en curso', // ac2a61c2
    'recovery.phase.recovered': 'Reversión verificada', // e00ede9e
    'recovery.phase.succeeded': 'Actualización verificada', // 0e286b01
    'recovery.phase.failed': 'La actualización falló', // ee51964d
    'recovery.phase.recovery_required': 'La recuperación requiere atención', // cff0ef5f
    'recovery.next.accepted': 'El servidor registró esta solicitud. Esta página comprueba la misma operación automáticamente; no la envía de nuevo.', // 18bd061e
    'recovery.next.running': 'Lo último que informó el servidor es que trabajaba en esta actualización. Espere al siguiente resultado registrado; consultar esta página no la reinicia.', // c9cd6286
    'recovery.wait.initializing': 'Último paso registrado: esperando a que se prepare el sistema operativo', // 607b6d86
    'recovery.wait.starting': 'Último paso registrado: esperando a que el servidor termine de arrancar', // 2e1ad8d3
    'recovery.wait.stopping': 'Último paso registrado: esperando a que el sistema operativo termine de detenerse', // 545bc200
    'recovery.automatic.pausedTitle': 'Último estado registrado: recuperación automática en pausa', // c1627ca8
    'recovery.automatic.pausedHelp': 'Se usaron los tres intentos de recuperación automática sin un resultado verificado. La recuperación automática no iniciará otro intento. Debe actuar el propietario del servidor.', // 599e28e1
    'recovery.automatic.cause.panel_start_unverified': 'La actualización se aplicó, pero el panel de la nueva versión no arrancó, y se reintentó completar la actualización hasta el límite. El propietario del servidor debe leer el registro del panel en el servidor con sudo journalctl -u celikpanel-panel -n 50. Reintentar repite el mismo arranque mientras no se corrija esa causa. Desde este punto no existe una vuelta a la versión anterior que tenga soporte.', // 86148175
    'recovery.automatic.cause.update_finishing_scheduler': 'La nueva versión está instalada y en ejecución, pero tras los intentos automáticos no se confirmó que la renovación automática de certificados (Certbot) se haya vuelto a activar, así que la renovación puede estar desactivada hasta que esto termine. El registro de recuperación indica qué lo detuvo, por ejemplo un cambio hecho en certbot.timer durante la actualización.', // d9fa91d1
    'recovery.automatic.cause.candidate_panel_startup_check_failed': 'El panel de la nueva versión no superó la comprobación de arranque antes de que se activara nada, y la vuelta automática a la versión anterior no terminó. El registro de recuperación muestra qué la detuvo; reintentar continúa esa misma vuelta a la versión anterior.', // 443aeeab
    'recovery.automatic.inspect': 'En este servidor, abra un terminal y revise el registro de recuperación (si ha iniciado sesión como root, omita sudo):', // 988b7b24
    'recovery.automatic.resume': 'Resuelva la causa indicada y use después el comando de reintento de un solo uso que ese registro muestra para esta operación. Continúa la recuperación existente. Esta página comprueba su resultado; comprobar o recargar no reinicia la recuperación.', // 2fd5616f
    'recovery.automatic.retryTitle': 'Último estado registrado: la recuperación automática lo intentará de nuevo', // 53f75932
    'recovery.automatic.retryHelp': 'El último intento de recuperación automática no terminó. El servidor vuelve a intentar esta misma operación por sí solo, normalmente unos 30 segundos después de que acabe el intento anterior, hasta tres intentos en total. Ahora no hace falta nada: el propietario del servidor solo tiene que actuar si la recuperación automática se detiene. Esta página comprueba el resultado; comprobar o recargar no inicia nada.', // f7427c25
    'recovery.automatic.renewal': 'La renovación automática de certificados (Certbot) se detuvo para esta actualización. El registro de recuperación indica si volvió a como estaba antes de la actualización o si sigue detenida hasta que termine esta operación.', // 658a432f
    'recovery.automatic.renewalOff': 'La renovación de Certbot ya estaba desactivada antes de esta actualización; la actualización no la detuvo.', // 9b879df4
    'recovery.automatic.pausingTitle': 'Último estado registrado: la recuperación automática está terminando su último intento', // 3dbeb4ec
    'recovery.automatic.pausingHelp': 'No quedan intentos automáticos. En un minuto aproximadamente, el servidor registra la pausa con el siguiente paso y el comando de reintento; hasta entonces no hace falta nada.', // 110a890b
    'recovery.reason.update_preflight_refused': 'Detenida por una comprobación de solo lectura antes de cualquier cambio', // 331ce60c
    'recovery.automatic.cause.recovery_runtime_preflight_failed': 'La actualización se detuvo en su comprobación de solo lectura, antes de cambiar la versión instalada; esa detención no necesita recuperación.', // 5ba27f4c
    'recovery.reason.recovery_runtime_preflight_failed': 'La actualización se detuvo en su comprobación de solo lectura, antes de cambiar la versión instalada', // 88c38628
    'recovery.failure.recovery_runtime_preflight_failed.stopped': 'La actualización se detuvo en su comprobación de solo lectura, antes de cambiar la versión instalada o detener ningún servicio. El servidor sigue ejecutando la versión que tenía, y no ocurre nada más con esta operación. El motivo se muestra junto a esta actualización en la página de actualizaciones del panel; el propietario del servidor solo tiene que actuar si ese motivo señala una situación de este servidor. Es seguro iniciar la actualización de nuevo.', // 6ab6de9f
    'recovery.wait.next': 'Esta espera no requiere ninguna acción. El temporizador de recuperación del servidor volverá a comprobar la misma operación cuando el sistema operativo esté listo. La recuperación aún no ha terminado; esta página comprueba su resultado automáticamente.', // bb0138f1
    'recovery.next.recovering': 'Lo último que informó el servidor es una recuperación automática. Espere a un resultado de recuperación verificado antes de iniciar otra operación.', // 6baef990
    'recovery.next.recovered': 'El servidor verificó que se restauró la versión anterior. Recargue CelikPanel para comprobar el acceso al panel.', // bdb911a3
    'recovery.next.succeeded': 'El servidor verificó esta actualización. Recargue CelikPanel para cargar la interfaz instalada.', // 2e5c5ad3
    'recovery.next.failed': 'El propietario del servidor debe revisar el registro de la actualización con este ID de operación. Conserve el ID y compruebe el resultado de la recuperación antes de reintentar una actualización.', // f1519ed5
    'recovery.next.recovery_required': 'El propietario del servidor debe revisar el registro de recuperación de esta operación. Conserve el ID de operación; no inicie otra actualización hasta que se verifique la recuperación.', // 5513f9ff
    'recovery.reason.update_failed': 'La actualización falló', // e58282fd
    'recovery.reason.recovery_failed': 'La recuperación falló', // f8ec24c5
    'recovery.reason.recovery_incomplete': 'La recuperación no está verificada', // 0f7c4993
    'recovery.reason.candidate_panel_startup_check_failed': 'El panel de la nueva versión no superó la comprobación de arranque', // 53ab6616
    'recovery.reason.panel_start_unverified': 'El panel de la nueva versión no arrancó después de la actualización', // 1348e9a7
    'recovery.reason.update_finishing_scheduler': 'En el primer intento no se confirmó que la renovación automática de certificados se haya vuelto a activar', // a4103e38
    'recovery.failure.candidate_panel_startup_check_failed.returning': 'El panel de la nueva versión no superó la comprobación de arranque antes de que se activara nada. El servidor está volviendo automáticamente a la versión anterior; no hay que hacer nada en el servidor. Esta página consulta la misma operación hasta tener el resultado verificado.', // 88c59f61
    'recovery.failure.candidate_panel_startup_check_failed.recovered': 'El panel de la nueva versión no superó la comprobación de arranque antes de que se activara nada, por lo que el servidor volvió automáticamente a la versión anterior. La versión anterior sigue en ejecución y no hay que hacer nada en el servidor. Cuando informe de esto, incluya la línea del motivo que aparece para esta actualización en la página de actualizaciones.', // 950d31e6
    'recovery.failure.panel_start_unverified.pending': 'La actualización se aplicó, pero el panel de la nueva versión no arrancó. El propietario del servidor debe leer el registro del panel en el servidor con sudo journalctl -u celikpanel-panel -n 50. Se reintenta completarla automáticamente hasta el límite; después, el registro de recuperación muestra un comando de reintento de un solo uso. Desde este punto no existe una vuelta a la versión anterior que tenga soporte.', // d0dbcf78
    'recovery.failure.update_finishing_scheduler.pending': 'La nueva versión está instalada y en ejecución. El último paso, volver a activar la renovación automática de certificados, no se confirmó en el primer intento y el servidor lo está repitiendo por sí solo. No hay que hacer nada.', // a1792bec
    'app.pageLoadFailed': 'No se pudo cargar esta sección. Es posible que CelikPanel se haya actualizado mientras esta pestaña estaba abierta.', // cf4edb27
    'app.reload': 'Recargar CelikPanel', // b33b5a60
    'recovery.waitingHelp': 'El panel todavía no ha respondido. CelikPanel se abre en cuanto lo haga; usted no tiene que hacer nada.', // 85407447
    'recovery.waitingProlonged': 'Esto ha tardado más de medio minuto. También puede recargar CelikPanel; si el panel sigue sin responder, el administrador del servidor debe comprobar que el servicio de CelikPanel está en ejecución.', // f753a29b
    'recovery.loadingTitle': 'Abriendo CelikPanel', // 74e25e99
    'recovery.loadingHelp': 'Su sesión está confirmada y el panel está listo. La interfaz todavía se está cargando y se abre por sí sola.', // 37f33f36
    'nav.dashboard': 'Inicio', // 67b69646
    'nav.domains': 'Dominios', // ced67718
    'nav.databases': 'Bases de datos', // 61d2afe2
    'nav.services': 'Componentes', // a150ce22
    'nav.users': 'Usuarios', // 6b0cc904
    'nav.audit': 'Registro de auditoría', // e4d36f9a
    'nav.addons': 'Tienda', // ee7da936
    'login.totpLabel': 'Código de autenticación', // 4369e05c
    'login.totpHint': 'Introduzca el código de 6 dígitos de su aplicación de autenticación.', // 535dec14
    'login.useRecovery': 'Usar un código de recuperación', // 883b556c
    'login.useAuthenticator': 'Usar el código de autenticación', // 1a4fb78e
    'login.recoveryLabel': 'Código de recuperación', // 5bda8302
    'login.recoveryHint': 'Escriba uno de los códigos de recuperación que guardó. Solo funciona una vez.', // 3964ff52
    'login.invalidCode': 'El código no es válido. Inténtelo de nuevo.', // 497de255
    'login.verify': 'Verificar', // eea2745e
    'panelUpdate.title': 'Actualizaciones de CelikPanel', // bd653f01
    'panelUpdate.notice.sidebar': 'Actualización disponible · {version}', // 7ab9024c
    'panelUpdate.targetVersion': 'Versión de destino', // 2acb4eb2
    'panelUpdate.sessionExpired': 'La sesión terminó. Cuando vuelva a iniciar sesión, se seguirá la misma operación.', // 10be2ec8
    'panelUpdate.sessionExpiredBeforeStart': 'La sesión terminó antes de que se aceptara la actualización. Inicie sesión de nuevo y busque actualizaciones.', // a57bcb49
    'panelUpdate.adminOnly': 'Esta operación solo está disponible para la cuenta de administrador principal.', // 76178ae9
    'panelUpdate.timeout': 'Se agotó el tiempo de espera de la respuesta; se sigue consultando la misma solicitud.', // e6e2cd80
    'panelUpdate.busy': 'Hay otra operación en curso en el servidor.', // a2d15da4
    'err.PANEL_UPDATE_UNAVAILABLE': 'La confianza en actualizaciones firmadas no está disponible en esta instalación. Abra Servidor → Seguridad y revise Confianza en actualizaciones firmadas.', // bd5dbd07
    'err.PANEL_UPDATE_BUSY': 'Hay otra operación en curso en el servidor. Espere a que termine y vuelva a comprobarlo.', // 80943435
    'err.PANEL_UPDATE_TARGET_CHANGED': 'El destino de la actualización firmada ha cambiado. Busque actualizaciones de nuevo antes de confirmar.', // ca17500b
    'panelUpdate.rateLimited': 'Se enviaron demasiadas solicitudes. El seguimiento se reintentará en breve.', // d2054dea
    'panelUpdate.restarting': 'Es posible que el panel o el agente se estén reiniciando; se sigue consultando la misma operación.', // 906ab236
    'panelUpdate.invalidResponse': 'No se pudo verificar la solicitud de actualización.', // 52fa5ac8
    'panelUpdate.notFoundYet': 'El registro de la solicitud aún no aparece; se sigue consultando automáticamente la misma solicitud.', // 9a64868b
    'panelUpdate.notAccepted': 'No apareció ninguna solicitud guardada dentro del plazo de verificación seguro. La actualización no se aceptó; vuelva a buscar actualizaciones.', // 9679869f
    'panelUpdate.identityMismatchCleared': 'La actualización que seguía este navegador ya había terminado en el servidor, así que el navegador dejó de seguirla. No cambió nada más. Busque actualizaciones de nuevo para ver en qué estado está el panel.', // 8c65526f
    'panelUpdate.succeeded': 'La actualización terminó. El panel y el agente se reiniciaron con la nueva versión.', // a9bb2d3e
    'panelUpdate.reloading': 'La actualización terminó. Recargando esta página con {version}…', // 07b0d09a
    'panelUpdate.failed': 'No se pudo completar la actualización.', // 5ba6e342
    'panelUpdate.dismissFailure': 'Cerrar aviso', // 345ebd39
    'panelUpdate.failureAcknowledgement': 'Al cerrar este aviso podrá volver a revisar las actualizaciones. No se inicia otra actualización.', // a1e509b7
    'panelUpdate.packageManagerBusy': 'El servidor estaba ejecutando una operación de paquetes. CelikPanel se detuvo antes de cambiar la versión instalada o sus datos. Espere a que termine esa operación y reinténtelo desde Ajustes → Actualizaciones de CelikPanel.', // e6cca3ca
    'panelUpdate.running': 'La actualización se está aplicando; es posible que el panel no esté disponible durante unos momentos.', // 0fb57040
    'panelUpdate.queued': 'La actualización está en cola.', // 8efb946a
    'panelUpdate.connectionLost': 'Se interrumpió la conexión; es posible que el panel se esté reiniciando. Se seguirá la misma operación.', // d1057939
    'panelUpdate.markerFailed': 'No se pudo guardar la identificación de la solicitud en el navegador; la actualización no se inició.', // 2be5a911
    'panelUpdate.sending': 'Enviando la solicitud de actualización…', // 63f80ebf
    'panelUpdate.accepted': 'La solicitud se aceptó; comenzó el seguimiento seguro del estado.', // 7d114a7e
    'panelUpdate.watch': 'Puede navegar; las actualizaciones están bloqueadas.', // e6c60200
    'panelUpdate.tracking.reading': 'Leyendo del servidor el estado de esta actualización…', // 0dda01cf
    'panelUpdate.tracking.verifyingTitle': 'Actualización instalada, en verificación', // 58236310
    'panelUpdate.tracking.verifying': '{version} está instalada y este panel ya la ejecuta. La actualización se está verificando y aún no ha terminado; este aviso la sigue por sí solo. Usted no tiene que hacer nada.', // d982f7c2
    'panelUpdate.tracking.unknown': 'El estado de esta actualización no se pudo leer ahora mismo, así que no se sabe si sigue en curso o ya ha terminado. Este aviso vuelve a leerlo por sí solo; no inicie otra actualización.', // f3413410
    'panelUpdate.tracking.restarting': 'El panel se está reiniciando como parte de la actualización. Esta página se vuelve a conectar por sí sola; no hay que pulsar nada.', // 405644e6
    'panelUpdate.tracking.restartOverdue': 'El panel lleva sin responder más tiempo del que una actualización necesita normalmente para reiniciarlo. Esto no significa que la actualización haya fallado: el servidor conserva el registro de la actualización y este aviso sigue leyéndolo por sí solo. Si el panel sigue sin responder, compruebe en el servidor si está en ejecución: sudo systemctl status celikpanel-panel.', // c60b1156
    'panelUpdate.lastRead': 'Última lectura', // 6c1b8968
    'panelUpdate.steps.label': 'Pasos de la actualización', // bfadb7b8
    'panelUpdate.steps.title': 'Actualizando a {version}', // c42820b8
    'panelUpdate.steps.download': 'Descargar el paquete de actualización', // 0f536e0b
    'panelUpdate.steps.verify': 'Comprobar la firma y las sumas de verificación', // fae6524e
    'panelUpdate.steps.prepare': 'Comprobar el servidor antes de instalar', // f52d8fbe
    'panelUpdate.steps.restart': 'Instalar la nueva versión y reiniciar el panel', // 7843a9a2
    'panelUpdate.steps.confirm': 'Verificar la nueva versión', // b8a36d0a
    'panelUpdate.steps.prepareWaits': 'Si todavía hay en curso otro cambio en el servidor o el gestor de paquetes del servidor está trabajando (por ejemplo, con actualizaciones automáticas), la actualización espera (hasta un minuto en cada comprobación) y después continúa por sí sola o se detiene sin cambiar nada. No hay que hacer nada.', // ed478b4e
    'panelUpdate.steps.restarting': 'El panel se está reiniciando; este paso puede tardar unos minutos. Esta página se vuelve a conectar por sí sola.', // e9c50351
    'panelUpdate.steps.locked': 'Las demás páginas permanecen bloqueadas durante la actualización.', // d18dbb66
    'panelUpdate.steps.updated': 'Actualizado a {version}', // da0fcccd
    'panelUpdate.steps.state.done': 'hecho', // a4c3ed04
    'panelUpdate.steps.state.running': 'en curso', // 2b6b853c
    'panelUpdate.steps.state.pending': 'aún no iniciado', // e87e60a7
    'panelUpdate.steps.state.retrying': 'repitiéndose automáticamente', // e16949ee
    'panelUpdate.steps.retrying': 'Repitiéndose automáticamente (intento {attempt} de {max})', // 585d3344
    'panelUpdate.steps.retryingPlain': 'Repitiéndose automáticamente', // d78d4d71
    'panelUpdate.steps.repeated': 'Un paso se repitió automáticamente; no hay que hacer nada.', // 7dac2c4e
    'panelUpdate.canonicalChecking': 'Comprobando si hay actualizaciones sin terminar...', // 5b0f042e
    'panelUpdate.interactionLocked': 'La navegación está bloqueada temporalmente mientras se comprueba esta actualización. Se desbloquea por sí sola a los dos minutos; mientras se sepa que la actualización está en curso, sigue bloqueada hasta que termine y, como máximo, seis minutos después del inicio. El seguimiento continúa.', // b472b151
    'panelUpdate.ambiguous': 'La respuesta al inicio no es clara. Esta solicitud no se repetirá; se seguirá su estado exacto en el servidor.', // b191cc8a
    'panelUpdate.outcome.rolledBackTitle': 'Actualización no completada; versión anterior restaurada', // cd20f0e0
    'panelUpdate.outcome.rolledBack': 'La actualización a {target} no se completó. El servidor volvió automáticamente a {previous} y la está ejecutando ahora. Los datos del panel se recuperan de la copia hecha antes de la actualización, así que no se conservan los cambios hechos en el panel después de que comenzara.', // be9fcd53
    'panelUpdate.outcome.cause.candidate_panel_startup_check_failed': 'Causa: el panel de la nueva versión no superó la comprobación de arranque antes de que se activara nada.', // 3c7522fe
    'panelUpdate.outcome.cause.panel_start_unverified': 'Causa: el panel de la nueva versión no arrancó ni respondió después de aplicar la actualización.', // 63cdb128
    'panelUpdate.outcome.cause.update_finishing_scheduler': 'Causa: después de instalar la nueva versión no se confirmó que la renovación automática de certificados se haya vuelto a activar.', // 94f268a2
    'panelUpdate.finishing.title': 'Terminando la actualización', // d3b23957
    'panelUpdate.finishing.body': '{version} está instalada y en ejecución. El último paso, volver a activar la renovación automática de certificados, no se confirmó en el primer intento. El servidor lo está repitiendo por sí solo. No hay que hacer nada; esta página se actualiza por sí sola.', // 172bcd46
    'panelUpdate.outcome.checkingTitle': 'Comprobando el resultado de la actualización', // fe122a4f
    'panelUpdate.details': 'Detalles', // 45989de4
    'panelUpdate.outcome.cause.generic': 'Causa: la actualización falló antes de completarse; el servidor no registró una causa más concreta.', // c9cef32d
    'panelUpdate.outcome.rolledBackNext': 'No hay que hacer nada en el servidor, y la actualización se puede iniciar de nuevo: ejecuta la misma actualización, así que el resultado solo cambia si la causa estaba en este servidor y se ha corregido.', // ff2d1e00
    'panelUpdate.outcome.rolledBackResume': 'Nada se reanuda por sí solo: el servidor sigue ejecutando {previous}. Cuando se publique una versión más reciente, “Buscar actualizaciones” la ofrecerá.', // 943abc66
    'panelUpdate.outcome.followsRecovery': 'Este aviso sigue el registro de recuperación que el servidor guarda de esta actualización y se actualiza por sí solo. No inicia nada.', // 2f8f03f1
    'panelUpdate.outcome.unknownResult': 'El servidor todavía no ha informado de un resultado de recuperación para esta actualización, así que no se sabe qué versión ejecuta ahora. Este aviso vuelve a comprobarlo por sí solo; no inicie otra actualización hasta que aparezca un resultado.', // 64c88e8d
    'panelUpdate.outcome.checking': 'Leyendo el registro de recuperación del servidor para esta actualización…', // 6776948a
    'panelUpdate.outcome.serverMessage': 'El servidor informó: {message}', // ee1cca3b
    'panelUpdate.outcome.cause.recovery_runtime_preflight_failed': 'Causa: la actualización se detuvo en su comprobación de solo lectura, antes de cambiar la versión instalada.', // dcd98da7
    'panelUpdate.outcome.stoppedTitle': 'Actualización detenida antes de cambiar la versión instalada', // fad92618
    'panelUpdate.outcome.stopped': 'La actualización a {target} se detuvo en su comprobación de solo lectura, antes de cambiar la versión instalada o detener ningún servicio. El servidor ejecuta {previous} como antes.', // bf54fd47
    'panelUpdate.outcome.preflightStep.mode': 'Motivo: se pidió a la herramienta de recuperación un tipo de comprobación que no conoce, así que no comprobó la instalación.', // 720c0a95
    'panelUpdate.outcome.preflightStep.owner': 'Motivo: la comprobación de solo lectura no se ejecutaba con los permisos de administrador (root) del servidor, así que no pudo leer la instalación.', // fb325118
    'panelUpdate.outcome.preflightStep.panel_database_check': 'Motivo: la comprobación de solo lectura de la base de datos del panel no se superó.', // f05be063
    'panelUpdate.outcome.preflightStep.agent_ledger_check': 'Motivo: la comprobación de solo lectura del registro de operaciones del agente no se superó; puede que todavía haya otra operación en curso.', // 01ae6b23
    'panelUpdate.outcome.preflightStep.owner_metadata_probe': 'Motivo: no se pudieron verificar el propietario o los permisos de los archivos instalados de CelikPanel.', // 1cd98538
    'panelUpdate.outcome.preflightStep.runtime_selection': 'Motivo: no se pudo verificar el entorno de recuperación seleccionado.', // 82446eca
    'panelUpdate.outcome.preflightStep.runtime_revalidation': 'Motivo: no se pudo verificar de nuevo el entorno de recuperación seleccionado durante la comprobación.', // f89e8b20
    'panelUpdate.outcome.preflightStep.release_boundary': 'Motivo: no se pudo verificar el bloqueo de actualización, o que no haya otra actualización pendiente.', // 426e427e
    'panelUpdate.outcome.preflightStep.material_support': 'Motivo: el entorno de recuperación seleccionado no admite los datos de recuperación de esta actualización.', // d1ec5048
    'panelUpdate.outcome.preflightStep.database_support': 'Motivo: el entorno de recuperación seleccionado no admite la migración de base de datos de esta actualización.', // 4b9d0b0b
    'panelUpdate.outcome.preflightStep.database_metadata': 'Motivo: los metadatos de la base de datos del panel no son compatibles con la migración de esta actualización.', // 239061d2
    'panelUpdate.outcome.reasonLoading': 'Leyendo el motivo…', // 752ef5f1
    'panelUpdate.outcome.preflightStep.generic': 'Motivo: una comprobación de solo lectura no pudo verificar la instalación actual.', // 82d77493
    'panelUpdate.outcome.stoppedNext': 'No hay que hacer nada en el servidor, salvo que el mensaje del servidor que aparece abajo señale una situación de este servidor, como otra operación todavía en curso o el gestor de paquetes ocupado: en ese caso, espere a que termine o corríjala primero.', // dce7588e
    'panelUpdate.outcome.stoppedResume': 'Nada se reanuda por sí solo. Es seguro iniciar de nuevo la actualización a {target}.', // f3a3e4cc
    'panelUpdate.outcome.preflightNext.application_compatibility': 'Sus sitios, su correo y su DNS siguen funcionando con {previous}. No hay que hacer nada en el servidor; deje como están sus archivos de correo y DNS. Si inicia {target} de nuevo, se detendrá de la misma manera.', // 1b228da2
    'panelUpdate.outcome.preflightResume.application_compatibility': 'Esto se corrige en CelikPanel, no en su servidor: cuando se publique una versión más reciente, la tarjeta de actualización la ofrecerá y usted la iniciará como siempre. Cuando informe de esto, incluya la línea que aparece en Detalles.', // 8d57377a
    'nav.settings': 'Ajustes', // 74a883a0
    'nav.menu': 'Menú', // 99af6606
    'nav.collapse': 'Contraer el menú', // d6b66785
    'nav.expand': 'Expandir el menú', // cbe9ba79
    'common.sudoNote': 'Si ha iniciado sesión como root, omita sudo.', // 558f545f
    'nav.monitoring': 'Supervisión', // 1dc83f60
    'nav.serverSetup': 'Configuración del servidor', // 69cac9ff
    'nav.dnsPeers': 'DNS y servidores asociados', // c4fc6cd6
    'nav.security': 'Seguridad', // 8f6fb4eb
    'nav.maintenance': 'Mantenimiento', // 17ccfa5b
    'nav.mailBackups': 'Copias del correo', // 954df952
    'nav.account': 'Mi cuenta', // b53181a4
    'nav.help': 'Guía de uso', // 86a2a9ba
    'nav.group.hosting': 'Alojamiento', // b4ec9bba
    'nav.group.server': 'Servidor', // aef7de28
    'login.subtitle': 'Inicie sesión en su panel de control', // f3f98056
    'login.username': 'Nombre de usuario', // e3b89e9d
    'login.password': 'Contraseña', // e7cf3ef4
    'login.showPassword': 'Mostrar contraseña', // 6aeaa6a5
    'login.hidePassword': 'Ocultar contraseña', // a60a56c5
    'login.signIn': 'Iniciar sesión', // bfd402b2
    'login.forgot': '¿Olvidó su contraseña?', // 30c1d8d3
    'login.signingIn': 'Iniciando sesión…', // 8b9d3de8
    'login.invalid': 'El nombre de usuario o la contraseña no son válidos.', // 45b71fe9
    'login.failed': 'No se pudo iniciar sesión. Inténtelo de nuevo.', // d067d2d3
    'login.tooMany': 'Demasiados intentos. Espere un momento e inténtelo de nuevo.', // c21bdfaa
    'theme.label': 'Tema', // efb52e71
    'theme.light': 'Claro', // dbcd5e7b
    'theme.dark': 'Oscuro', // 60acc53f
    'theme.system': 'Sistema', // 6725e7bb
    'theme.skin': 'Estilo', // 7e744141
    'theme.skin.celik': 'Celik', // ca23b986
    'theme.skin.sky': 'Cielo', // b72804af
    'theme.skin.forest': 'Bosque', // eed88b3a
    'theme.skin.amber': 'Ámbar', // a5cccbce
    'lang.label': 'Idioma', // a4fe6526
    'user.logout': 'Cerrar sesión', // 48f0d3d3
    'role.admin': 'Administrador', // e7d3e769
    'role.reseller': 'Revendedor', // 6171ba98
    'role.customer': 'Cliente', // bf376338
    'role.additional_user': 'Usuario', // b512d97e
    'dashboard.serverInfo': 'Información del servidor', // 07879276
    'dashboard.hostname': 'Nombre del servidor', // 2db53355
    'dashboard.ipv4': 'Dirección IPv4', // fa2e69b5
    'common.days': 'd', // 18ac3e73
    'common.hours': 'h', // aaa94026
    'common.minutes': 'm', // 62c66a7a
    'common.loading': 'Cargando…', // ba3bbbe1
    'common.error': 'Algo salió mal.', // 0c953ab3
    'common.goFix': 'Corregirlo', // 8c6c8d92
    'common.andMore': '+{n} más', // 405502ba
    'err.license_required': 'Para usar el panel se necesita una licencia de servidor activa. Los servicios existentes y las tareas programadas siguen funcionando. El administrador de su servidor debe activar o renovar la licencia.', // 999f9754
    'err.AUTH_REQUIRED': 'Su sesión ha caducado: inicie sesión de nuevo.', // 5b3ca855
    'err.ADMIN_ONLY': 'Esta acción requiere un administrador.', // b5ee473a
    'err.ACCOUNT_SUSPENDED': 'Esta cuenta está suspendida.', // 904a64bb
    'err.INTERNAL': 'Se produjo un error interno en el servidor. Inténtelo de nuevo; si continúa, revise los registros del panel.', // b1791654
    'err.AGENT_UNREACHABLE': 'No se puede contactar con el agente de CelikPanel de este servidor, así que esta solicitud no se llevó a cabo y no se cambió nada. El propietario del servidor lo comprueba con sudo systemctl status celikpanel-agent y lo reinicia con sudo systemctl restart celikpanel-agent (solo se reinicia el agente). Después, inténtelo de nuevo.', // e73c3c2c
    'err.PLATFORM_CAPABILITY_UNAVAILABLE': 'Esta operación no está disponible para la plataforma del servidor conectado.', // 0ece60bb
    'err.PLATFORM_IDENTITY_UNAVAILABLE': 'No se pudo verificar la identidad de la plataforma del servidor conectado. Inténtelo de nuevo; si continúa, compruebe la conexión con el agente.', // 63ffb5c7
    'err.SERVICE_STATE_UNVERIFIED': 'No se pudo verificar el registro guardado de los componentes de este servidor, así que no se muestra y no se cambió nada. CelikPanel vuelve a comprobar los componentes por sí solo mientras están abiertas las páginas Inicio, Componentes o la de un componente; abra de nuevo esta página después de esa comprobación.', // eceabd50
    'err.HOST_MUTATION_BUSY': 'Todavía hay en curso otro cambio en el servidor o una tarea de paquetes del sistema operativo. Espere a que termine e inténtelo de nuevo.', // b947cb18
    'err.HOST_MUTATION_BUSY.package_manager_active': 'El gestor de paquetes de este servidor está ocupado: todavía hay una tarea de paquetes en curso. Espere a que termine e inténtelo de nuevo.', // 9d5800a2
    'err.HOST_MUTATION_BUSY.agent_mutation_active': 'Todavía hay otro cambio de CelikPanel en curso en este servidor. Espere a que termine e inténtelo de nuevo.', // 041a3228
    'err.HOST_MUTATION_BUSY.panel_operation_active': 'Todavía hay otra operación de CelikPanel en curso. Espere a que termine e inténtelo de nuevo.', // e3e03b69
    'err.HOST_MUTATION_BUSY.host_lock_busy': 'Un cambio que no terminó sigue reteniendo este servidor, y no se resolverá esperando. Al reiniciar el servidor se libera; si vuelve a ocurrir, hay que revisarlo.', // 0989899e
    'err.HOST_MUTATION_UNAVAILABLE': 'CelikPanel no pudo verificar de forma segura que el servidor esté listo para cambios. Recargue la página e inténtelo de nuevo.', // 4332d822
    'err.service_operation_busy': 'Ya hay otra operación de paquetes en curso. Espere a que termine.', // bdd3f3ad
    'err.service_operation_busy.agent_startup': 'El servidor está terminando sus tareas de arranque después de la actualización o el reinicio. No hay que hacer nada: esto acaba por sí solo en uno o dos minutos. Después, pulse de nuevo el mismo botón.', // afde54bb
    'err.service_operation_busy.agent_held': 'No se inició nada: el agente del servidor retiene todos los cambios, porque no pudo demostrar qué dejó en este servidor un cambio sin terminar. Los sitios web, el correo y el DNS siguen funcionando. Usted, propietario del servidor: ejecute en el servidor sudo systemctl restart celikpanel-agent. Solo se reinicia el agente, y termina su comprobación al arrancar. Después, pulse de nuevo el mismo botón.', // b9170217
    'err.service_operation_busy.agent_held_provider': 'No se cambió nada: este servidor retiene todos los cambios hasta que su administrador haya comprobado uno que quedó sin terminar. Los sitios web, el correo y el DNS siguen funcionando. Pida a su administrador o proveedor que lo revise; cuando esté resuelto, pulse de nuevo el mismo botón.', // 3e9a498e
    'err.service_operation_request_conflict': 'Este identificador de solicitud ya pertenece a otra operación de paquetes. Recargue la página e inténtelo de nuevo.', // a483966e
    'err.service_operation_runner_panicked': 'La operación de paquetes se detuvo de forma inesperada. Hay que verificar el estado final del servidor antes de otra acción.', // b209c04d
    'err.operation_state_persist_failed': 'No se pudo guardar el estado de la operación de paquetes. Verifique el estado del servidor antes de otra acción.', // fbd5ddd8
    'err.operation_start_failed': 'No se pudo iniciar la operación de paquetes.', // e456a849
    'err.service_install_failed': 'No se pudo instalar y verificar el servicio.', // 4ff5459c
    'err.node_runtime_install_failed': 'No se pudo instalar y verificar el entorno de ejecución de Node.js.', // f8e88d16
    'err.vpn_users_not_applied': 'WireGuard está instalado, pero CelikPanel no pudo confirmar que se aplicara su lista de usuarios. Usted, propietario del servidor: corrija lo que indica la línea de abajo; después abra la página VPN y pulse «Volver a sincronizar de forma segura». No hace falta instalar WireGuard de nuevo.', // 534494a6
    'err.vpn_users_held': 'WireGuard está instalado, pero no se pudo aplicar su lista de usuarios, y el agente del servidor no pudo demostrar qué dejó el intento en la VPN en funcionamiento. Hasta que lo haya comprobado, retiene todos los cambios en este servidor. Cuando el agente vuelva a aceptar cambios, abra la página VPN y pulse «Volver a sincronizar de forma segura». No hace falta instalar WireGuard de nuevo.', // b0459a7e
    'err.vpn_users_held.on_page': 'No se pudo aplicar la lista de dispositivos de la VPN, y el agente del servidor no pudo demostrar qué dejó el intento en la VPN en funcionamiento, así que retiene todos los cambios en este servidor. Los sitios web, el correo y el DNS siguen funcionando. Usted, propietario del servidor: ejecute en el servidor sudo systemctl restart celikpanel-agent. Solo se reinicia el agente, y termina su comprobación al arrancar. Después, pulse «Volver a sincronizar de forma segura» en esta página.', // 3102dad3
    'err.vpn_users_held.provider': 'No se pudo aplicar la lista de dispositivos de la VPN, y este servidor retiene todos los cambios hasta que su administrador lo haya comprobado. Los sitios web, el correo y el DNS siguen funcionando. Pida a su administrador o proveedor que lo revise; cuando esté resuelto, recargue esta página para ver sus dispositivos.', // 8d3f7bad
    'err.mail_profile_install_failed': 'No se pudo instalar y verificar el perfil de correo.', // 81b9c75a
    'common.buildHint': 'La revisión de git que ejecuta este panel. Procede del servidor en funcionamiento, así que cambia cuando una nueva compilación está realmente activa.', // e010199d
    'common.fullCommit': 'commit completo {commit}', // 07032aab
    'common.agentMismatch': 'el agente no coincide', // d861842d
    'common.agentMismatchHint': 'El servicio en segundo plano ejecuta una compilación ({commit}) distinta de la del panel. Vuelva a ejecutar la actualización para que ambas partes coincidan; hasta entonces pueden discrepar sobre lo que está permitido.', // 7a02c23a
    'common.retry': 'Reintentar', // 942087cc
    'common.staleNotice': 'No se pudo volver a leer esto del servidor ahora mismo, así que lo que se muestra abajo es como estaba a las {time}. No se cambió nada. Los controles que quitan o cambian algo están desactivados hasta que se vuelva a leer.', // 9766527f
    'common.resultUnknown': 'La conexión se cortó antes de que llegara la respuesta, así que no se sabe si el cambio se hizo. No se envía nada por segunda vez. Lo que se muestra se está leyendo de nuevo; revíselo antes de repetir la acción.', // cd71a43b
    'common.resultUnknownRead': 'La conexión se cortó antes de que llegara la respuesta, así que no se sabe si el cambio se hizo. No se envió nada por segunda vez. Lo que se muestra aquí se volvió a leer a las {time}: revíselo antes de repetir la acción.', // 12347f57
    'common.resultUnknownMade': 'La conexión se cortó antes de que llegara la respuesta, y no se envió nada por segunda vez. Lo que se volvió a leer a las {time} muestra el cambio, así que se guardó. No hace falta enviar nada de nuevo.', // 3473e121
    'common.resultUnknownNotMade': 'La conexión se cortó antes de que llegara la respuesta, y no se envió nada por segunda vez. Lo que se volvió a leer a las {time} no muestra el cambio, así que no consta que se haya guardado. Lo que introdujo sigue aquí. Si el servidor todavía estaba trabajando cuando se cortó la conexión, el cambio puede aparecer más tarde: compruébelo de nuevo antes de enviarlo por segunda vez.', // c891ef8e
    'common.resultUnknownUnread': 'La conexión se cortó antes de que llegara la respuesta, así que no se sabe si el cambio se hizo. No se envió nada por segunda vez. Tampoco se pudo volver a leer el estado actual, así que los controles que cambian o quitan algo siguen desactivados. Compruébelo de nuevo.', // 4a5ae3f2
    'common.checkAgain': 'Comprobar de nuevo', // fb7099ad
    'common.technicalDetails': 'Detalles técnicos', // 890ab358
    'common.cancel': 'Cancelar', // 19766ed6
    'common.continue': 'Continuar', // 31fbef16
    'common.delete': 'Eliminar', // e2d0a549
    'operation.working': 'Trabajando en el servidor…', // 555d31de
    'rights.grantor.administrator': 'al administrador', // 3633d78a
    'rights.grantor.provider': 'a su proveedor ({name})', // be4fbbc5
    'common.close': 'Cerrar', // 7d9eb7ac
    'common.back': 'Atrás', // 76900f1b
    'common.itemsTotalOne': '1 elemento', // d1ecad4a
    'common.itemsTotal': '{n} elementos', // 9d073515
    'common.remove': 'Quitar', // c3812fc4
    'common.home': 'Inicio', // 3a786953
    'services.notChecked': 'Aún sin comprobar', // 881d23f6
    'common.copy': 'Copiar', // e21f935f
    'nav.vpn': 'VPN', // 2762a067
    'dnssrv.continue': 'Continuar', // 31fbef16
    'services.install': 'Instalar', // 569ca49f
    'services.installed': '{name}: instalado.', // 1b88c332
    'services.operation.title': 'Instalando {name}', // cdcbe249
    'services.operation.removeTitle': 'Quitando {name}', // 84acd2f6
    'services.operation.removeFailedTitle': '{name}: desinstalación detenida', // adce3808
    'services.operation.removeHint': 'Nadie tiene que hacer nada. Se quitan primero: {together}. Continúa aunque cierre esta página o el panel se reinicie.', // 832f06af
    'services.operation.phase.removing': 'Quitando {name}…', // 6adf7b35
    'services.operation.phase.removeSetting': 'Desactivando los análisis programados…', // 5646a17f
    'services.operation.phase.installingStep': 'Instalando {name}…', // 9a6d1018
    'services.operation.installTogetherHint': 'Nadie tiene que hacer nada. Se instalan primero, en esta misma operación: {together}. Continúa aunque cierre esta página o el panel se reinicie.', // 4dac5e59
    'services.operation.installTogetherKept': 'Instalados antes del paso que falló y conservados: {names}. Pulse Instalar de nuevo después de corregir el motivo; solo se instala lo que aún falta.', // 9eb28986
    'services.operation.activeCheckInProgress': 'El panel todavía está comprobando si hay una operación de paquetes activa. Inténtelo de nuevo en un momento.', // 5869b007
    'services.operation.actionLocked': 'Ya hay otra operación de paquetes o comprobación de seguridad en curso.', // 0df1303f
    'services.operation.starting': 'Iniciando la operación en el servidor…', // c8c790f3
    'services.operation.running': 'La instalación está en curso…', // ce9c4dee
    'services.operation.recoveringRequest': 'Comprobando si la solicitud de instalación anterior llegó al servidor…', // 53885bec
    'common.reloadPage': 'Recargar la página', // 437d0d63
    'login.panelAddressHint': 'Dirección HTTPS configurada para este panel:', // b817f232
    'license.connectionRetry': 'La última comprobación de acceso falló. Se reintenta automáticamente; la página actual se conserva mientras siga siendo válido el último acceso verificado.', // 97b993b1
    'services.operation.reloadHelp': 'Al recargar se vuelve a conectar con la operación registrada. No se inicia otra instalación.', // b7a98f28
    'services.operation.reconnecting': 'Conexión interrumpida. Volviendo a conectar sin desbloquear el panel…', // d8de1714
    'services.operation.reconnectingAuto': 'Esta página vuelve a consultar al servidor cada pocos segundos por sí sola; usted no tiene que pulsar nada.', // d3b01c97
    'services.operation.reconnectSlow': 'Esta página lleva más de un minuto sin recibir una respuesta válida del panel, así que aún no se sabe el resultado de esta operación. Esto no significa que haya fallado: el servidor conserva el registro de la operación y esta página sigue consultando por sí sola. No inicie la operación de nuevo. Si el panel sigue sin responder, compruebe en el servidor si está en ejecución: sudo systemctl status celikpanel-panel. Si está detenido, inícielo con sudo systemctl start celikpanel-panel y recargue esta página.', // af6b9a48
    'services.operation.refreshing': 'La operación en el servidor terminó. Verificando el estado actual del servicio…', // 3f0cf1f1
    'services.operation.backgroundHint': 'La instalación continúa en el servidor aunque cierre o recargue esta página. Cuando vuelva, esta página encuentra la misma instalación y muestra cómo va; nunca inicia una segunda. Los demás cambios en el panel esperan hasta que se sepa el resultado.', // 3d24a42f
    'services.operation.id': 'Operación: {id}', // f9fbf513
    'services.operation.dismiss': 'Cerrar el error de instalación', // 399c6e91
    'services.operation.startFailed': 'No se pudo iniciar la instalación. El servidor no devolvió ninguna operación activa.', // 11a1d23f
    'services.operation.recoveryStorageUnavailable': 'La instalación no se inició. Este navegador no permite que el panel guarde la pequeña nota que necesita para seguir una instalación si se recarga la página. Permita que este sitio guarde datos en su navegador e inténtelo de nuevo.', // 69394af3
    'services.operation.failedTitle': '{name}: la instalación falló', // 8c734dae
    'services.operation.stoppedTitle': '{name}: la instalación se detuvo', // 31e77313
    'services.operation.failedChecking': 'La instalación falló. Comprobando el estado en que quedó el servicio.', // 61527721
    'services.operation.failedCheckingHint': 'El error está registrado. CelikPanel está comprobando qué cambió antes de permitir otra operación. La instalación no se reiniciará automáticamente.', // fddc1542
    'services.operation.failedConnectionHint': 'La instalación falló, y ahora no se puede comprobar el estado en que quedó el servicio. Compruebe el panel y la conexión con el agente. CelikPanel reintentará la comprobación del estado, no la instalación.', // 325a2363
    'services.operation.stepLeftTitle': '{name}: instalado, falta un paso', // 99980f50
    'services.operation.stepLeftChecking': 'La instalación en sí ha terminado; un paso posterior no. Se está comprobando el estado en que quedó el servicio.', // 75fde470
    'services.operation.held': 'El agente del servidor retiene todos los cambios en este servidor.', // 89e39461
    'services.operation.heldHint': 'Los sitios web, el correo y el DNS siguen funcionando. Usted, propietario del servidor: ejecute en el servidor sudo systemctl restart celikpanel-agent. Solo se reinicia el agente; termina su comprobación al arrancar y después vuelve a aceptar cambios. Esta ventana vuelve a comprobarlo por sí sola y se cierra; nada se instala por segunda vez. Si un minuto después sigue aquí, el agente dice por qué: sudo journalctl -u celikpanel-agent -n 50.', // 263ed984
    'services.operation.uncertainHint': 'El estado más reciente del servidor no está confirmado. CelikPanel está comprobando la misma solicitud; no inicie una segunda instalación. Si esto continúa, compruebe la conexión con el servidor y use el ID de operación para revisar sus registros.', // d4c93b10
    'services.operation.verifyingHint': 'La operación en el servidor terminó. CelikPanel está verificando el estado actual del servicio antes de permitir otro cambio. Esperar a esta comprobación no vuelve a ejecutar la instalación.', // b35ffc09
    'services.operation.failureNextStep': 'Siga las instrucciones de recuperación de arriba. Antes de iniciar otro cambio, revise el estado del componente y los detalles indicados. Cerrar este mensaje no reintenta la operación.', // ab8e3fe0
    'services.operation.phase.scanning': 'Comprobando los servicios instalados…', // c1fd803a
    'services.operation.phase.syncing': 'Aplicando la configuración relacionada del servicio…', // bd7532e4
    'services.operation.phase.syncing_dns': 'Publicando la configuración DNS necesaria…', // 4a7c76df
    'services.operation.phase.firewall_waiting': 'En espera: otro cambio o el gestor de paquetes tiene ocupado este servidor, así que la actualización del cortafuegos espera y no ha iniciado nada. Nadie tiene que hacer nada: continúa por sí sola cuando el servidor queda libre.', // 13060a34
    'services.operation.phase.package_manager_waiting': 'En espera: en este servidor hay una tarea de paquetes en curso, por ejemplo la comprobación de actualizaciones del propio sistema. Esta operación no ha empezado y no ha cambiado nada. Nadie tiene que hacer nada: empieza por sí sola cuando la tarea termina. Si tarda más de medio minuto, se detiene y lo indica.', // ce7f090d
    'services.operation.failed': 'La instalación falló en el servidor.', // dee8a39f
    'services.operation.resultUnknown': 'CelikPanel no pudo confirmar el resultado de un paso de esta instalación, así que se detuvo en lugar de suponerlo. No hay que comprobar ni reparar nada en el servidor por esto. Lo que debe hacer: inicie de nuevo la misma instalación; lo que ya está terminado se conserva y este paso se aplica una vez más. Si se detiene en el mismo paso por segunda vez, envíe la línea que aparece en Detalles al administrador del servidor o al soporte.', // fa34bca0
    'services.operation.phase.queued': 'En cola en el servidor…', // a1bcfd2d
    'services.operation.phase.running': 'La instalación está en curso…', // ce9c4dee
    'services.operation.phase.preparing': 'Preparando los paquetes…', // 4ca0d085
    'services.operation.phase.downloading': 'Descargando los paquetes…', // 47622a26
    'services.operation.phase.installing': 'Instalando los paquetes…', // 95de7a5b
    'services.operation.phase.configuring': 'Configurando el servicio…', // b10e30a9
    'services.operation.phase.starting': 'Iniciando el servicio…', // 7d86ad11
    'services.operation.phase.verifying': 'Verificando el servicio…', // 2d28b633
    'services.operation.phase.finalizing': 'Terminando la instalación…', // 18893c16
    'users.cancel': 'Cancelar', // 19766ed6
    'imp.banner': 'Está navegando como {name}.', // fd2d1100
    'imp.bannerBy': 'Está viendo el panel como {name}. Usted es {operator}; todo lo que haga aquí queda registrado a su nombre.', // facafac1
    'imp.return': 'Volver a mi cuenta', // d25cdda2
    'profile.changePassword': 'Cambiar contraseña', // 3f9c991f
    'profile.changeEmail': 'Cambiar correo', // ff2ec261
    'profile.current': 'Contraseña actual', // 72ed2bd7
    'profile.new': 'Nueva contraseña', // 3dd9df44
    'profile.new2': 'Nueva contraseña (otra vez)', // 2b88114d
    'profile.mismatch': 'Las contraseñas nuevas no coinciden.', // 8298ff58
    'profile.changed': 'Contraseña cambiada.', // a768c77b
    'profile.wrongCurrent': 'La contraseña actual no es correcta.', // 7bd90cab
    'nav.import': 'Importar', // 2cff9baa
    'err.REQUEST_ID_REQUIRED': 'Esta página se abrió antes de que se actualizara CelikPanel, así que el servidor no aceptó el cambio y no se cambió nada. Recargue la página y haga el cambio de nuevo.', // 7da7f7b9
    'err.REQUEST_ID_REUSED': 'Este cambio se envió con un identificador que el servidor ya había usado para otro cambio, así que no se llevó a cabo. Recargue la página y haga el cambio de nuevo.', // 00a4acae
    'err.REQUEST_IN_PROGRESS': 'Este cambio todavía está en curso en el servidor. No se inició por segunda vez. Espere un poco y recargue la página para ver el resultado; no lo envíe de nuevo.', // 096f0bdd
    'err.REQUEST_OUTCOME_UNKNOWN': 'CelikPanel se reinició o falló mientras este cambio estaba en curso, así que no se sabe si se completó. No se volverá a ejecutar por sí solo. Recargue la página y compruebe el estado actual; haga el cambio de nuevo solo si falta.', // 86d80130
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED': 'Este cambio ya se hizo; no se hizo por segunda vez. Su resultado se mostró una sola vez y no se conserva. Recargue la página para ver el estado actual; si todavía necesita lo que se mostró una vez (una contraseña o un archivo de configuración), cree uno nuevo.', // fc8cd3cc
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed': 'Este cambio ya terminó con un error, y esa respuesta no se conserva; no se intentó por segunda vez. Recargue la página y compruebe el estado actual; haga el cambio de nuevo solo si falta.', // aafea473
    'common.lostAsked': 'No llegó ninguna respuesta a este cambio, y tampoco al pedir una vez más al servidor la misma respuesta, así que no se sabe si el cambio se hizo. Volver a preguntar nunca hace el cambio por segunda vez.', // c551ae4b
    'common.lostInterrupted': 'CelikPanel se reinició o falló mientras este cambio estaba en curso, así que no se sabe si se completó. No se volverá a ejecutar por sí solo.', // 5e4b2211
    'common.lostRunning': 'Este cambio todavía está en curso en el servidor, así que aún no se sabe su resultado. No se inició por segunda vez.', // 5240880f
    'common.lostStateReading': 'Lo que se muestra aquí se está leyendo de nuevo. Los controles que cambian o quitan algo permanecen desactivados hasta que se haya leído.', // 2a9dd0f3
    'common.lostStateRead': 'Lo que se muestra aquí se volvió a leer a las {time}. Revíselo antes de hacer el cambio de nuevo; si es posible que el cambio siga en curso, compruébelo otra vez dentro de un rato.', // d1a15ad2
    'common.lostStateUnread': 'No se pudo volver a leer el estado actual, así que los controles que cambian o quitan algo siguen desactivados. Compruébelo de nuevo.', // b4e5f661
    'common.lostStateMade': 'La respuesta a este cambio no llegó a esta página, pero lo que se volvió a leer a las {time} muestra el cambio, así que se hizo. No hace falta enviar nada de nuevo.', // 67475d28
    'common.lostStateNotMade': 'Lo que se volvió a leer a las {time} no muestra el cambio, así que no consta que se haya hecho. Lo que introdujo sigue aquí. Si el servidor todavía está trabajando en ello, el cambio puede aparecer más tarde: compruébelo de nuevo antes de enviarlo por segunda vez.', // 93bdbcf2
    'recovery.waitingProlongedLoading': 'CelikPanel todavía se está cargando; se abre por sí solo. Si esta página se queda así, recárguela.', // 92af90c6
    'recovery.waitingLong': 'El panel lleva un rato sin responder. CelikPanel sigue comprobándolo por sí solo; también puede comprobarlo ahora.', // 6ed33a30
    'recovery.checkNow': 'Comprobar ahora', // 2937cffb
    'recovery.failure.network': 'La conexión con el panel falló antes de que respondiera (rechazada, cerrada o inaccesible). Si esto continúa, el administrador del servidor debe comprobar que el servicio de CelikPanel está en ejecución.', // fd460c26
    'recovery.failure.status': 'El servidor respondió con el error HTTP {status}. Si esto continúa, el administrador del servidor debe revisar el servicio de CelikPanel y su registro.', // 8f294f36
    'recovery.lastKnown': 'Lo último que se supo antes de esta espera: {cause}', // 5e831246
    'recovery.failure.invalid': 'El panel respondió, pero esta página no pudo leer la respuesta. Al recargar CelikPanel se carga la interfaz que corresponde al panel.', // 47407155
};
