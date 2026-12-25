// Written by scripts/translations.mjs; do not edit by hand.
export const routes: Record<string, Record<string, string>> = {
    apiTokens: {
        'apitok.title': 'Tokens de API', // fa884c0e
        'apitok.desc': 'Permita que sus propios programas y scripts trabajen con esta cuenta: ver y cambiar dominios, registros DNS, buzones, bases de datos y copias de seguridad. Un token nunca da acceso a las contraseñas, la verificación en dos pasos, otros tokens ni los ajustes del servidor.', // 4ec9de4c
        'apitok.checking': 'Leyendo sus tokens de API…', // 43c7f883
        'apitok.readFailed': 'No se pudieron leer sus tokens de API, así que no se muestra ninguno. Esto no significa que no haya. No se cambió nada.', // 49570aa8
        'apitok.off.admin': 'La API remota está desactivada en este servidor, así que ahora no funciona ningún token. Actívela en Ajustes, Panel.', // cfc25162
        'apitok.off.other': 'La API remota está desactivada en este servidor, así que ahora no funciona ningún token. El administrador puede activarla.', // 8ef627bc
        'apitok.off.open': 'Abrir Ajustes', // 3f940108
        'apitok.refused.plan': 'Su plan no incluye la API remota, así que no puede crear un token y los que ya existen no funcionan. Pida {grantor} que incluya “API remota (tokens de API)” en su plan.', // 89560f67
        'apitok.refused.noSubscription': 'Esta cuenta aún no tiene ninguna suscripción, así que no puede usar la API remota. Pida {grantor} que le asigne un plan.', // a7151af7
        'apitok.refused.impersonation': 'Los tokens los crea el propietario de la cuenta con su propio inicio de sesión, no con “Entrar como”. Aun así, aquí puede quitar un token.', // 9bd920e0
        'apitok.grantor.admin': 'al administrador', // 3633d78a
        'apitok.grantor.provider': 'a su proveedor ({name})', // be4fbbc5
        'apitok.name': 'Nombre', // dcd1d522
        'apitok.namePlaceholder': 'Por ejemplo: script de copias', // 730987f4
        'apitok.scope': 'Qué puede hacer', // e4d4e49f
        'apitok.scope.read': 'Solo leer', // 8ac76735
        'apitok.scope.manage': 'Leer y cambiar', // 216c1101
        'apitok.expiry': 'Termina después de', // 9826e25b
        'apitok.days': '{n} días', // 901bac8a
        'apitok.password': 'Su contraseña actual', // 4e2baa8d
        'apitok.code': 'Código de verificación en dos pasos', // 1f5531e2
        'apitok.reauthHint': 'Un token es una llave duradera de su cuenta, así que se le pide de nuevo la contraseña (y el código de verificación en dos pasos, si está activada).', // 12c0b5a6
        'apitok.reauthNeeded': 'Introduzca su contraseña actual para crear un token.', // 7ded400f
        'apitok.reauthNeededCode': 'Introduzca su contraseña actual y el código de 6 dígitos de su aplicación de autenticación para crear un token.', // f1ae647a
        'apitok.reauthFailed': 'La contraseña o el código de verificación en dos pasos no es correcto, así que no se creó ningún token. Introdúzcalos de nuevo.', // af494ea5
        'apitok.reauthLimited': 'Demasiados intentos de contraseña, así que no se creó ningún token. Espere unos minutos y después inténtelo de nuevo.', // 7e5cc1f5
        'apitok.create': 'Crear token', // 854dc3db
        'apitok.creating': 'Creando el token…', // 5efb70f1
        'apitok.nameRequired': 'Dé un nombre al token (hasta 64 caracteres) para saber después dónde se usa.', // 80c7048c
        'apitok.limit': 'Tiene {n} tokens que funcionan, el máximo de una cuenta. Quite antes uno que ya no use.', // 0d26cca5
        'apitok.made.title': 'Copie ahora su token nuevo', // 013cadca
        'apitok.made.desc': 'Se muestra solo esta vez y CelikPanel no lo guarda. Guárdelo como una contraseña. Envíelo en la cabecera Authorization: Bearer <token>.', // 614b240c
        'apitok.made.copy': 'Copiar', // e21f935f
        'apitok.made.copied': 'Copiado', // 8d525e5f
        'apitok.made.done': 'La he guardado', // d8163198
        'apitok.unknown': 'La respuesta no llegó, así que no se sabe si se creó un token. La lista se leyó de nuevo: si aparece un token que nunca vio, quítelo y cree uno nuevo.', // 136e28bd
        'apitok.notRetained': 'Se creó un token, pero su respuesta se perdió por el camino y no se puede mostrar de nuevo. Quite el token más reciente de la lista y cree uno nuevo.', // fcb0eb55
        'apitok.empty': 'Aún no hay tokens de API.', // 6fb7242c
        'apitok.state.active': 'Funciona', // a92f0449
        'apitok.state.expired': 'Caducado', // 424a2551
        'apitok.state.ended': 'Terminó: su contraseña, su dirección de correo o su verificación en dos pasos cambió después de crearlo, o un administrador cambió la cuenta', // 8f48ecfa
        'apitok.created': 'Creado el {date}', // 76ea75f3
        'apitok.expires': 'termina el {date}', // c41d2792
        'apitok.lastUsed': 'último uso el {date} desde {ip}', // 08f0ad52
        'apitok.neverUsed': 'nunca usado', // dd57c281
        'apitok.remove': 'Quitar', // c3812fc4
        'apitok.remove.title': '¿Quitar el token “{name}”?', // e7d7f6d8
        'apitok.remove.message': 'Los programas que lo usan dejan de funcionar de inmediato. Un token quitado no se puede recuperar; puede crear uno nuevo.', // f5020c77
        'apitok.remove.progress': 'Quitando el token', // 10e5831a
        'apitok.remove.done': 'El token se quitó. Ya no funciona.', // 590d5db6
        'apitok.remove.failed': 'El token no se quitó. {reason}', // 47ec0926
        'apitok.remove.unknown': 'La respuesta no llegó, así que no se sabe si se quitó el token. La lista se leyó de nuevo; quítelo otra vez si sigue apareciendo.', // 327f963c
        'apitok.error.generic': 'El servidor no aceptó la solicitud, así que no se cambió nada. Inténtelo de nuevo; si se repite, el administrador puede revisar el registro del panel.', // 1d436298
        'apitok.error.disabled': 'Mientras tanto, la API remota se desactivó en este servidor, así que no se creó ningún token.', // f8b3dfa8
        'apitok.error.permission': 'Su plan no incluye la API remota, así que no se creó ningún token.', // 30f52307
        'apitok.switch.title': 'API remota', // b624938a
        'apitok.switch.desc': 'Permite que las cuentas creen en Mi cuenta tokens de API para sus propios programas. Está desactivada hasta que usted la active.', // f4ffbbc6
        'apitok.switch.checking': 'Leyendo si la API remota está activada…', // 8e5c2f47
        'apitok.switch.readFailed': 'No se pudo leer si la API remota está activada. No se cambió nada.', // 814d9cc5
        'apitok.switch.on': 'Activada: {n} {n|one=token que funciona|other=tokens que funcionan} en este servidor.', // c6f5dd72
        'apitok.switch.off': 'Desactivada: en este servidor no funciona ningún token de API.', // 80bc6921
        'apitok.switch.turnOn': 'Activar', // 5a1f096a
        'apitok.switch.turnOff': 'Desactivar', // 06f0e210
        'apitok.switch.onTitle': '¿Activar la API remota?', // f34c5b6a
        'apitok.switch.onMessage': 'Las cuentas cuyo plan incluya “API remota (tokens de API)” (lo incluyen todos los planes con todos los permisos) podrán entonces crear tokens en Mi cuenta. Un token solo da acceso a los dominios, registros DNS, buzones, bases de datos y copias de seguridad de su propia cuenta, nunca a las contraseñas, a otras cuentas ni a los ajustes del servidor. Puede desactivarla en cualquier momento.', // d6a164c5
        'apitok.switch.offTitle': '¿Desactivar la API remota?', // 2eb49cd3
        'apitok.switch.offMessage': 'Todos los tokens de API de este servidor dejan de funcionar de inmediato. Los tokens se conservan y funcionan de nuevo cuando vuelva a activarla.', // 3c2e0b8c
        'apitok.switch.progressOn': 'Activando la API remota', // 26069a03
        'apitok.switch.progressOff': 'Desactivando la API remota', // bb897e5d
        'apitok.switch.doneOn': 'La API remota está activada.', // 11222076
        'apitok.switch.doneOff': 'La API remota está desactivada. Ahora no funciona ningún token.', // e01ccac7
        'apitok.switch.failed': 'El ajuste no se cambió. {reason}', // f077a231
        'apitok.switch.unknown': 'La respuesta no llegó, así que no se sabe si el ajuste cambió. Se leyó de nuevo; mire la línea de arriba.', // c2777f93
    },
    appsWords: {
        'appsw.db.notOffered': 'Las bases de datos no forman parte de esta suscripción, y esta aplicación necesita una. Pida {grantor} que las incluya.', // 8f82e717
        'appsw.db.notOffered.you': 'Las bases de datos no forman parte de esta suscripción, y esta aplicación necesita una. Usted las incluye para este cliente en la página Usuarios.', // 65100fef
        'appsw.db.limit': 'Se alcanzó el límite de bases de datos de esta suscripción, y esta aplicación necesita una propia. Elimine una base de datos que ya no se use o pida a su proveedor un plan mayor.', // 0e5518a0
        'appsw.db.limit.administrator': 'Se alcanzó el límite de bases de datos de esta suscripción, y esta aplicación necesita una propia. Elimine una base de datos que ya no se use o asigne a la suscripción un plan mayor.', // f63d87a8
        'appsw.disk.subscription': 'A esta suscripción no le queda suficiente espacio de disco para esta aplicación. Libere espacio o pida a su proveedor un plan mayor.', // b60f8b38
        'appsw.disk.subscription.administrator': 'A esta suscripción no le queda suficiente espacio de disco para esta aplicación. Libere espacio o asigne a la suscripción un plan mayor.', // 40115c45
        'appsw.disk.server': 'El servidor no tiene espacio para esta aplicación. El administrador del servidor puede liberar espacio.', // b188804e
        'appsw.disk.server.administrator': 'El servidor tiene {free} MB libres donde se guardan los sitios, y esta aplicación necesita unos {needed} MB. Libere espacio en el servidor y después instálela.', // cf35a0fd
        'appsw.unmet': 'Este sitio no cumple uno de los requisitos de esta aplicación. Pregunte a su proveedor cuál.', // 1d68a621
        'appsw.unmet.administrator': 'Este sitio no cumple uno de los requisitos de esta aplicación, y el servidor no indicó cuál.', // 8cd51508
        'appsw.removedDatabaseKept': '{name} se quitó, pero no se pudo quitar su base de datos {database}. Quítela en Bases de datos.', // 345ee41a
        'appsw.removedDatabaseKept.unnamed': '{name} se quitó, pero no se pudo quitar su base de datos. Quítela en Bases de datos.', // 92016d92
    },
    dataTools: {
        'dbt.size': 'Tamaño', // 1af85190
        'dbt.tables': 'Tablas', // e3fe2a3f
        'dbt.connections': 'Conexiones abiertas', // 93a2bb5e
        'dbt.reading': 'Leyendo el tamaño y las tablas…', // a94809ae
        'dbt.unread': 'Ahora mismo no se pudieron leer el tamaño ni las tablas; la base de datos en sí no se ve afectada.', // 16082189
        'dbt.connection': 'Datos de conexión', // 51bfffbc
        'dbt.host': 'Servidor', // aef7de28
        'dbt.port': 'Puerto', // 72e9a59f
        'dbt.database': 'Base de datos', // fa7fe671
        'dbt.user': 'Nombre de usuario', // b82e11da
        'dbt.password': 'Contraseña', // e7cf3ef4
        'dbt.passwordMade': 'Se estableció al crear la base de datos; ponga una nueva con Nueva contraseña, en Usuarios, más abajo.', // 49668b57
        'dbt.userMade': 'Se creó con la base de datos.', // f56e0d9a
        'dbt.otherUsers': 'Se creó con la base de datos; los demás usuarios aparecen en Usuarios, más abajo.', // 5fae5f56
        'dbt.export': 'Exportar', // 36648955
        'dbt.import': 'Importar', // 2cff9baa
        'dbt.copy': 'Copiar', // e21f935f
        'dbt.check': 'Comprobar', // 9d60841e
        'dbt.repair': 'Reparar tablas', // 1769133d
        'dbt.exportTitle': 'Exportando {name}', // ae0a23d4
        'dbt.exportReady': 'La exportación de {name} se está descargando ({size}).', // 115193b5
        'dbt.importHeading': 'Importar un volcado en {name}', // 1a71f52a
        'dbt.importHint': 'Elija un archivo .sql o .sql.gz (hasta 4 GiB). Antes se crea una copia de seguridad previa de la base de datos, que aparece en Copias de seguridad; si la carga se detiene en un error, la base de datos se deja como estaba.', // 695d26c8
        'dbt.importEmpty': 'Vaciar antes la base de datos (recomendado para un volcado completo)', // 671d4079
        'dbt.importEmptyHint': 'Desactivado: el archivo se carga sobre lo que ya hay; las tablas con el mismo nombre se sustituyen por las del archivo.', // 157974a6
        'dbt.importFile': 'Archivo de volcado', // b33f0a95
        'dbt.importStart': 'Importar', // 2cff9baa
        'dbt.importConfirm': '¿Cargar {file} en {name}? Antes se crea una copia de seguridad previa.', // 9fddfb6d
        'dbt.importConfirmEmpty': '¿Vaciar {name} y cargar en ella {file}? Antes se crea una copia de seguridad previa, así que esto se puede deshacer desde la sección Copias de seguridad.', // b357dfd0
        'dbt.importTitle': 'Importando en {name}', // b1b50c37
        'dbt.imported': '{file} se cargó en {name}. La copia de seguridad previa {safety} se conserva en Copias de seguridad.', // 237c1717
        'dbt.importBlockedClient': 'El cliente de MariaDB de este servidor es demasiado antiguo para cargar un archivo de forma segura, así que aquí la importación está desactivada. El administrador actualiza los paquetes de MariaDB del servidor; después, Importar funciona.', // 4429642a
        'dbt.importBlockedUser': 'Esta base de datos no tiene ningún usuario con una contraseña guardada con el que cargar el archivo. Añádale un usuario en la sección Bases de datos de su dominio; después, Importar funciona.', // 5cad9de0
        'dbt.tooBig': 'El archivo supera los 4 GiB; divídalo o consulte con su administrador.', // d1f6e081
        'dbt.uploadNote': '{done} de {total} enviados', // 8992b2fb
        'dbt.copyHeading': 'Copiar {name} en una base de datos nueva', // 355d4ed2
        'dbt.copyHint': 'Para probar cambios sin riesgo. La copia es una base de datos nueva con su propio usuario y cuenta para el límite de bases de datos del plan.', // eab8fb91
        'dbt.copyName': 'Nombre de la copia', // da50c072
        'dbt.copyStart': 'Crear la copia', // a631e0b7
        'dbt.copyTitle': 'Copiando {name}', // a26e7f39
        'dbt.copied': 'La copia {copy} está lista (usuario {user}).', // b287d48a
        'dbt.checkTitle': 'Comprobando {name}', // 290d4263
        'dbt.repairTitle': 'Reparando {name}', // abd230b9
        'dbt.checkedOK': '{n} {n|one=tabla comprobada|other=tablas comprobadas}; no se encontró ningún problema.', // 78c9832a
        'dbt.checkedProblems': '{n} {n|one=tabla comprobada|other=tablas comprobadas}; requieren atención: {p}', // a2b1e269
        'dbt.selfRepairing': '{n} {n|one=tabla usa|other=tablas usan} un motor que se repara a sí mismo (InnoDB); no {n|one=tiene|other=tienen} paso de reparación.', // aafc8829
        'dbt.pgCheckOK': 'Se actualizaron las estadísticas y se recuperó espacio en {n} {n|one=tabla|other=tablas} (VACUUM ANALYZE). PostgreSQL mantiene por sí mismo la coherencia de sus tablas, así que no hay paso de reparación.', // 4a97f1f6
        'dbt.close': 'Cerrar', // 7d9eb7ac
        'opstep.dbExport.check': 'Comprobando la base de datos', // be13860b
        'opstep.dbExport.dump': 'Escribiendo el volcado de {name}', // 66f42b17
        'opstep.dbExport.ready': 'Preparando la descarga', // 8c2ba9ce
        'opstep.dbImport.upload': 'Enviando el archivo al servidor', // f745a176
        'opstep.dbImport.check': 'Comprobando la base de datos y el plan', // ad308a1a
        'opstep.dbImport.safety': 'Creando la copia de seguridad previa', // 1b15184c
        'opstep.dbImport.load': 'Cargando el archivo en {name}', // 9054df08
        'opstep.dbImport.finish': 'Finalizando', // 0052205c
        'opstep.dbCopy.check': 'Comprobando el nombre y el plan', // 8dedaf47
        'opstep.dbCopy.create': 'Creando {copy}', // 73370a88
        'opstep.dbCopy.copy': 'Copiando los datos', // c82a6251
        'opstep.dbCheck.check': 'Comprobando la base de datos', // be13860b
        'opstep.dbCheck.check_tables': 'Comprobando todas las tablas', // 273ceb13
        'opstep.dbCheck.repair_tables': 'Reparando las tablas', // b4d50e47
        'vst.title': 'Visitantes', // 68f7d7fb
        'vst.hint': 'Se cuentan a partir del registro de accesos de este sitio: páginas vistas en navegadores, con los bots aparte. Los visitantes son direcciones distintas por día (sumadas en una semana o un mes); no se guarda ninguna dirección. Las páginas se muestran sin su consulta y los sitios de procedencia, por su nombre.', // c878f8b1
        'vst.reading': 'Leyendo las estadísticas de visitantes…', // 2d896dc2
        'vst.unread': 'Ahora mismo no se pudieron leer las estadísticas de visitantes. El sitio en sí no se ve afectado.', // 8bdce1a9
        'vst.readFailed': 'Ahora mismo no se pudo leer el registro de accesos, así que pueden faltar hoy y los días más recientes; se muestran los días guardados antes.', // fd7c4ba5
        'vst.partial': 'El registro de accesos es muy grande, así que solo se leyó su parte más reciente; los días anteriores pueden estar incompletos.', // 4ed671e7
        'vst.today': 'Hoy', // 2b065c7c
        'vst.week': 'Últimos 7 días', // 0603deca
        'vst.month': 'Últimos 30 días', // f8f03fb4
        'vst.visitorsViews': 'visitantes · {views} páginas vistas', // 2ea874da
        'vst.day': 'Día', // 8f2364e1
        'vst.visitors': 'Visitantes', // 68f7d7fb
        'vst.views': 'Páginas vistas', // fbd70afd
        'vst.hits': 'Solicitudes', // ada27592
        'vst.sent': 'Enviado', // c16bc82b
        'vst.none': 'No hay visitas registradas en los últimos 7 días.', // 068d5653
        'vst.topPages': 'Páginas más vistas (7 días)', // 28bcab54
        'vst.topReferrers': 'Principales sitios de procedencia (7 días)', // 48284c51
        'vst.noneYet': 'Aún nada.', // bd3ce633
        'ipl.title': 'Direcciones IP', // 5cd222d9
        'ipl.hint': 'Las direcciones de este servidor. Todos los sitios responden en todas las direcciones, así que cada una la comparten todos los sitios. Aún no se ofrece una dirección dedicada para un solo sitio.', // 1df24849
        'ipl.reading': 'Leyendo las direcciones…', // f1f16a0f
        'ipl.unread': 'Ahora mismo no se pudieron leer las direcciones del servidor. No se cambió nada.', // 16803269
        'ipl.public': 'pública', // efa1f375
        'ipl.private': 'red privada', // b9501d0b
        'ipl.shared': 'compartida por {n} {n|one=sitio|other=sitios}', // ba962444
        'dbu.newPassword': 'Nueva contraseña', // 3dd9df44
        'dbu.newPasswordFor': 'Nueva contraseña para {user}', // db343aaa
        'dbu.newPasswordHint': 'La contraseña nueva funciona de inmediato y se cierran las conexiones abiertas de este usuario. Todo lo que se conecte con la contraseña anterior deja de funcionar hasta que reciba la nueva.', // 330c5f90
        'dbu.change': 'Cambiar contraseña', // 3f9c991f
        'dbu.title': 'Cambiando la contraseña de {user}', // b11c45c4
        'dbu.done': 'Se cambió la contraseña de {user}. Los sitios y programas que se conectan como {user} necesitan la contraseña nueva en su propia configuración (en WordPress, DB_PASSWORD en wp-config.php); hasta que la tengan no pueden llegar a la base de datos.', // d400b0de
        'dbu.doneApp': 'Se cambió la contraseña de {user}, y el sitio de {app} en {domain} la recibió en su archivo de configuración, así que sigue funcionando. Cualquier otro programa que se conecte como {user} también necesita la contraseña nueva.', // d6018e72
        'dbu.doneAppKept': 'Se cambió la contraseña de {user}, pero el archivo de configuración del sitio de {app} en {domain} no se actualizó ({detail}). Ponga ahora en él la contraseña nueva; hasta entonces, el sitio no puede llegar a su base de datos.', // b7729fc1
        'dbu.failed': 'La contraseña no se cambió.', // 4bbd7368
        'dbu.unknown': 'La respuesta no llegó, así que no se sabe si cambió la contraseña de {user}. La lista se leyó de nuevo; si el sitio dejó de funcionar, establezca otra vez una contraseña nueva.', // cc922552
        'opstep.dbUserPassword.check': 'Comprobando {user} y la contraseña nueva', // ad17ac9e
        'opstep.dbUserPassword.password': 'Estableciendo la contraseña nueva en el servidor de bases de datos', // baedcd0f
        'dbu.users': 'Usuarios', // 6b0cc904
        'dbu.noUsers': 'Ningún usuario puede acceder a esta base de datos.', // 368a1fe3
        'dbu.accessOwner': 'se creó con la base de datos', // e3412b7d
        'dbu.accessRead': 'solo lectura', // 1e5e3ce2
        'dbu.accessWrite': 'lectura y escritura', // f685a358
        'dbu.add': 'Añadir usuario', // eec5c73a
        'dbu.addHeading': 'Un usuario nuevo para {database}', // af6f2a00
        'dbu.name': 'Nombre', // dcd1d522
        'dbu.nameHint': 'Hasta 16 letras minúsculas, dígitos o guiones bajos. El nombre de la base de datos se pone delante, para que el nombre completo sea único en este servidor.', // afa2f9c0
        'dbu.access': 'Acceso', // ec5ba0ab
        'dbu.accessReadHint': 'Puede leer todas las tablas, también las que se añadan después; no puede cambiar nada. Para informes, copias de seguridad hechas por otro programa o un segundo sitio que solo muestre datos.', // 1474d235
        'dbu.accessWriteHint': 'Puede leer y cambiar los datos y añadir tablas, como el usuario creado con la base de datos. No puede crear bases de datos ni usuarios.', // 820496cb
        'dbu.addStart': 'Añadir el usuario', // 9130990e
        'dbu.addTitle': 'Añadiendo {user}', // be3f289c
        'dbu.addedRead': '{user} se añadió y puede leer {database}. Se conecta con la contraseña que usted estableció; no puede cambiar nada.', // 461c2284
        'dbu.addedWrite': '{user} se añadió y puede leer y cambiar {database}. Se conecta con la contraseña que usted estableció.', // d6181091
        'dbu.addFailed': 'El usuario no se añadió.', // b44f9f15
        'dbu.addUnknown': 'La respuesta no llegó, así que no se sabe si se añadió {user}. La lista se leyó de nuevo: si {user} está en ella, se añadió; si no, añádalo otra vez.', // bd52efee
        'dbu.remove': 'Quitar usuario', // 84a18f0e
        'dbu.removeUser': 'Quitar {user}', // fa93a819
        'dbu.removeConfirm': '¿Quitar {user}? Ya no podrá conectarse a {database}. La base de datos, sus tablas y sus datos se quedan como están; todo lo que se conecte como {user} deja de funcionar.', // d6bc2212
        'dbu.removeTitle': 'Quitando {user}', // a83467de
        'dbu.removed': '{user} se quitó. {database} y sus datos no se cambiaron.', // fdf730de
        'dbu.removeFailed': 'El usuario no se quitó.', // 33d89126
        'dbu.removeUnknown': 'La respuesta no llegó, así que no se sabe si se quitó {user}. La lista se leyó de nuevo: si {user} sigue en ella, quítelo otra vez.', // 853aab9d
        'opstep.dbUserAdd.check': 'Comprobando el nombre, la contraseña y el plan', // 80746991
        'opstep.dbUserAdd.create': 'Creando {user} en el servidor de bases de datos y dándole su acceso', // aa5010a0
        'opstep.dbUserRemove.check': 'Comprobando {user}', // a7bea27c
        'opstep.dbUserRemove.delete': 'Quitando {user} y su acceso del servidor de bases de datos', // fc23bd79
        'err.DATABASE_USER_EXISTS': 'Ya existe en este servidor de bases de datos un usuario con este nombre. Elija otro nombre; no se cambió nada.', // 05a5f461
        'err.DATABASE_NAME_TOO_LONG': 'El nombre de base de datos {name} supera la longitud permitida en {over}. Elija un nombre más corto o con menos guiones bajos (cada guion bajo cuenta como dos caracteres). No se cambió nada.', // 28586961
        'err.DATABASE_USER_NAME_INVALID': 'El nombre debe tener de 1 a 16 letras minúsculas, dígitos o guiones bajos, no puede ser "user" y, junto con el nombre de la base de datos, puede tener como máximo 63 caracteres. No se cambió nada.', // ca43c08f
        'err.DATABASE_USER_ENGINE_FAILED': 'El servidor de bases de datos no lo hizo; no cambió nada en la lista. Inténtelo de nuevo; si vuelve a fallar, el administrador encuentra el motivo en el registro del panel.', // b68b7193
        'err.DATABASE_USER_MADE_WITH_DATABASE': 'Este usuario se creó con la base de datos y solo se va con ella: se quita al eliminar la base de datos. No se cambió nada.', // 3651e302
        'err.DATABASE_USER_USED_ELSEWHERE': 'Este usuario también tiene acceso a otra base de datos, así que no se quita desde aquí. No se cambió nada; quítele antes su acceso en la sección Bases de datos del dominio.', // f01b2f1f
        'err.DATABASE_ACCOUNT_REFUSED': 'CelikPanel no cambió esta cuenta de base de datos. No se cambió nada. Sobre ella decide el administrador del servidor.', // 92786038
        'err.DATABASE_ACCOUNT_REFUSED.privileged': 'El usuario de base de datos {user} tiene permisos de administrador en el servidor de bases de datos, así que CelikPanel no lo cambió. No se cambió nada. Sobre esta cuenta decide el administrador del servidor.', // 9b777f23
        'err.DATABASE_ACCOUNT_REFUSED.member': 'El usuario de base de datos {user} es miembro de otro rol de PostgreSQL, algo que no ocurre con ninguno de los usuarios que crea CelikPanel, así que CelikPanel no lo cambió. No se cambió nada. Sobre esta cuenta decide el administrador del servidor.', // e1da4aeb
        'err.DATABASE_ACCOUNT_REFUSED.absent': 'El usuario de base de datos {user} no está en el servidor de bases de datos. No se cambió nada.', // 1ea2161a
        'err.DATABASE_ACCOUNT_REFUSED.unreadable': 'No se pudo leer lo que tiene el usuario de base de datos {user} en el servidor de bases de datos, así que CelikPanel no lo cambió. No se cambió nada. El administrador del servidor comprueba que el servidor de bases de datos responda; después se puede repetir el paso.', // 9a3206f3
        'err.DATABASE_ACCOUNT_REFUSED.system_database': 'CelikPanel nunca cambia la base de datos de sistema del propio servidor de bases de datos. No se cambió nada.', // 92094fc7
        'err.DATABASE_ACCOUNT_REFUSED.unsupported_engine': 'Este servidor ejecuta MySQL en lugar de MariaDB; CelikPanel gestiona cuentas de bases de datos solo en MariaDB, así que no cambió el usuario de base de datos {user}. No se cambió nada. El administrador del servidor hace el cambio en el propio servidor.', // 2e81d15f
        'err.DATABASE_ACCOUNT_REFUSED.owns_objects': 'El usuario de base de datos {user} es propietario de tablas u otros objetos de esta base de datos, así que no se quitó. No se cambió nada. El administrador del servidor los pasa antes, en el servidor, al usuario propio de la base de datos (el comando está en el capítulo Bases de datos de la guía de uso) y después quita de nuevo el usuario aquí.', // c991ff23
        'dbt.fromSite': 'Para el sitio de este servidor', // 75612451
        'dbt.fromComputer': 'Desde su equipo', // ffce0d7d
        'dbt.tunnelIntro': 'La base de datos solo acepta conexiones desde este servidor, así que un programa de escritorio (pgAdmin, DBeaver, HeidiSQL) se conecta a través de un túnel SSH. Rellene la parte SSH de la conexión y después la de la base de datos:', // 51b6c136
        'dbt.sshHost': 'Servidor SSH', // 7e873f33
        'dbt.sshPort': 'Puerto SSH', // 9ffa7382
        'dbt.sshUser': 'Usuario SSH', // cc0d7b28
        'dbt.sshUserValue': 'root o su propia cuenta de administrador (con su clave SSH o su contraseña)', // 42595409
        'dbt.tunnelToolsMaria': 'DBeaver: la pestaña SSH de la conexión. HeidiSQL: el tipo de red "MariaDB or MySQL (SSH tunnel)". El usuario y la contraseña de la base de datos son los de arriba.', // 8948fdb1
        'dbt.tunnelToolsPg': 'pgAdmin: la pestaña SSH Tunnel del servidor. DBeaver: la pestaña SSH de la conexión. El usuario y la contraseña de la base de datos son los de arriba.', // 0f96efd6
        'dbt.noRemoteUseTool': 'Aún no es posible conectarse desde su equipo: la base de datos solo acepta conexiones desde este servidor. Abra {tool} en el panel (Herramientas de bases de datos, más abajo) e inicie sesión con el usuario y la contraseña de arriba.', // 9cebf6e0
        'dbt.noRemoteAskTool': 'Aún no es posible conectarse desde su equipo: la base de datos solo acepta conexiones desde este servidor. En el navegador se gestiona con CelikDBManager, cuando su proveedor lo haya activado.', // b3ca8c34
        'dbt.noRemoteOpenTool': 'Aún no es posible conectarse desde su equipo: la base de datos solo acepta conexiones desde este servidor. En el navegador se gestiona con CelikDBManager: pulse Abrir en esta base de datos.', // 12ddb3bd
        'dbt.noRemote': 'Aún no es posible conectarse desde su equipo: la base de datos solo acepta conexiones desde este servidor.', // 8978d866
        'dbt.importChooseFirst': 'Elija antes un archivo.', // a4886486
        'dbu.fullName': 'Nombre completo:', // 9264a6ad
    },
    dbLimitsWords: {
        'pnow.database_limits_unapplied.title': 'Los límites de bases de datos no llegaron a {value} usuarios de bases de datos: {domain}', // b6c712d3
        'pnow.database_limits_unapplied.title_record': 'No se pudo leer la lista de usuarios de bases de datos a los que no llegaron los límites', // 15eee6ed
        'pnow.database_limits_unapplied.agent': 'El agente de CelikPanel no respondió, así que no se envió nada y estos usuarios conservan los límites que tenían. El administrador revisa el agente (sudo systemctl status celikpanel-agent) y después pulsa Aplicar de nuevo; la ronda de cada hora también lo intenta de nuevo.', // e6f82764
        'pnow.database_limits_unapplied.prerequisite': 'Su servidor de bases de datos no está en ejecución, así que no se cambió nada y conservan los límites que tenían. El propietario del servidor lo inicia en el servidor (por ejemplo, sudo systemctl start postgresql o mariadb) y después pulsa Aplicar de nuevo; la ronda de cada hora también lo intenta de nuevo.', // d29fe763
        'pnow.database_limits_unapplied.connection': 'Su servidor de bases de datos está en ejecución, pero rechazó la conexión, así que no se cambió nada. El administrador revisa el servidor de bases de datos y después pulsa Aplicar de nuevo; la ronda de cada hora también lo intenta de nuevo.', // 1fa11725
        'pnow.database_limits_unapplied.refused': 'El agente de CelikPanel no cambió estos usuarios, porque no son usuarios normales de bases de datos de sitios; no se cambió nada. Sobre estas cuentas decide el administrador del servidor; Aplicar de nuevo lo intenta otra vez.', // 47315203
        'pnow.database_limits_unapplied.failed': 'El servidor de bases de datos rechazó un límite para estos usuarios; un límite rechazado no se escribió. Elimine la causa y después pulse Aplicar de nuevo; la ronda de cada hora también lo intenta de nuevo.', // 22dabc3c
        'pnow.database_limits_unapplied.unknown': 'No se sabe si estos usuarios tienen los límites del plan. Pulse Aplicar de nuevo: lee antes cada usuario y escribe de nuevo solo el límite que no esté como indica el plan; este aviso se queda hasta que se vuelvan a leer los valores.', // 6b791af9
        'pnow.database_limits_unapplied.why': 'Por qué: {reason}. El detalle está en el diario del panel.', // b1c8f35b
        'pnow.database_limits_unapplied.reason.agent_unreachable': 'el agente no respondió', // f0762d4a
        'pnow.database_limits_unapplied.reason.server_not_running': 'el servidor de bases de datos no está en ejecución', // ca06ef96
        'pnow.database_limits_unapplied.reason.connection_refused': 'el servidor de bases de datos rechazó la conexión (inicio de sesión rechazado, demasiadas conexiones o aún está arrancando)', // 810165f4
        'pnow.database_limits_unapplied.reason.refused_privileged': 'el usuario tiene permisos de administrador en el servidor de bases de datos', // d08360ab
        'pnow.database_limits_unapplied.reason.refused_member': 'el usuario es miembro de otro rol de PostgreSQL', // 0e05007f
        'pnow.database_limits_unapplied.reason.refused_not_recorded': 'el usuario no es uno de los usuarios de bases de datos de sitios de CelikPanel en ese servidor', // 70f3c73f
        'pnow.database_limits_unapplied.reason.refused_absent': 'el usuario no está en el servidor de bases de datos', // 14eee73f
        'pnow.database_limits_unapplied.reason.engine_refused': 'el servidor de bases de datos rechazó una instrucción', // 2e81ec4c
        'pnow.database_limits_unapplied.reason.result_unknown': 'la respuesta se perdió', // 9c5046c6
        'pnow.database_limits_unapplied.reason.not_known_yet': 'el panel se reinició antes de llegar a estos usuarios', // ca837b7a
        'pnow.database_limits_unapplied.reason.server_record_unreadable': 'no se pudieron leer los datos guardados del servidor de bases de datos', // 9b704f4b
        'pnow.database_limits_unapplied.reason.record_unreadable': 'no se pudo leer la lista de estos usuarios que guarda el panel; Aplicar de nuevo la crea otra vez a partir de todos los usuarios de bases de datos', // 7bd77b73
        'pnow.database_limits_unapplied.action': 'Aplicar de nuevo', // 7cb21272
        'pnow.database_limits_unapplied.step': 'Dando sus límites a los usuarios de bases de datos', // a63dfcc3
        'pnow.database_limits_unapplied.done': 'Los usuarios de bases de datos de la lista ya tienen sus límites.', // 7a66bc13
        'pnow.database_limits_unapplied.still': '{n} {n|one=usuario de base de datos aún no tiene|other=usuarios de bases de datos aún no tienen} sus límites; el aviso indica por qué.', // ec9affd6
        'pnow.database_limits_unapplied.notKnownYet': 'El panel ya no ejecuta el Aplicar de nuevo que seguía esta ventana (se reinició), así que aún no se sabe si los usuarios tienen sus límites. Pulse Aplicar de nuevo.', // 5e139f8b
        'plans.dbLimits.title': 'Guardando el plan', // 3a08b04e
        'plans.dbLimits.step': 'Aplicando los límites a los usuarios de bases de datos…', // 2a1beddd
        'plans.dbLimits.confirmFirst': 'Aún no se guardó nada: confirme antes lo que hace el cambio.', // e519b9bb
        'plans.dbLimits.lost': 'La respuesta se perdió, así que no se sabe si el plan se guardó; la lista se lee de nuevo antes de volver a enviar nada.', // 39289abf
        'plans.dbLimits.saved': 'El plan está guardado, y todos los usuarios de bases de datos tienen sus límites de bases de datos.', // d92541d8
        'plans.dbLimits.notApplied': 'Guardado. Los límites de bases de datos del plan no llegaron a {n} {n|one=usuario|other=usuarios} de bases de datos ({users}). Problemas actuales los nombra, indica por qué y ofrece Aplicar de nuevo.', // 81cdfeee
        'plans.dbLimits.notAppliedReseller': 'Guardado. Los límites de bases de datos del plan aún no llegaron a {n} {n|one=usuario|other=usuarios} de bases de datos ({users}). De ello se ocupa el administrador del servidor; usted no tiene que hacer nada.', // 6816d7f1
        'plans.dbLimits.running': 'Guardado. Aún se están dando los límites de bases de datos del plan a {n} {n|one=usuario|other=usuarios} de bases de datos; Problemas actuales nombra a los que no les lleguen.', // fd264e26
        'plans.dbLimits.runningReseller': 'Guardado. Aún se están dando los límites de bases de datos del plan a {n} {n|one=usuario|other=usuarios} de bases de datos; si no llegan a alguno, se ocupa el administrador del servidor; usted no tiene que hacer nada.', // 2c626fa4
    },
    dbManager: {
        'dbm.title': 'CelikDBManager', // c0948860
        'dbm.hint': 'Vea y cambie en su navegador las tablas de esta base de datos. La herramienta se abre con el usuario de la base de datos; no tiene que escribir ninguna contraseña.', // 5f8f2617
        'dbm.idle': 'CelikDBManager se cierra después de 4 horas sin uso.', // 68fb388f
        'dbm.open': 'Abrir', // ed077f3d
        'dbm.openLabel': 'Abrir {name} en CelikDBManager', // f15849ef
        'dbm.opening': 'Abriendo CelikDBManager…', // 761794c8
        'dbm.signingIn': 'Iniciando sesión como {user}…', // 9041474b
        'dbm.signingInNoName': 'Iniciando sesión…', // 8b9d3de8
        'dbm.blocked': 'Su navegador no abrió la ventana. Pulse el botón para abrir CelikDBManager.', // 0d1209e4
        'dbm.policy': 'Su navegador impidió que la ventana abriera CelikDBManager. Pulse el botón para abrirlo.', // 10e9e59f
        'dbm.blockedButton': 'Abrir CelikDBManager', // ed675061
        'dbm.reload': 'Su navegador no permitió que esta página abriera CelikDBManager. Recargue la página y después pulse de nuevo Abrir.', // 52cdb7a4
        'dbm.pageFailed': 'La ventana nueva no mostró la página del panel, así que CelikDBManager no se abrió. Pulse de nuevo Abrir.', // accec1fc
        'dbm.noAnswer': 'El panel no respondió, así que CelikDBManager no se abrió. Revise la conexión y después pulse de nuevo Abrir.', // 4f338b1c
        'dbm.badAnswer': 'La respuesta del panel no indicó la dirección propia de CelikDBManager, así que no se abrió nada. Pulse de nuevo Abrir; si vuelve a ocurrir, avise a su administrador.', // a808bfb7
        'dbm.tooMany': 'Se pulsó Abrir demasiadas veces en poco tiempo. Espere un minuto y después pulse de nuevo Abrir.', // 5299a55d
        'dbm.hostInvalid': 'CelikDBManager solo se abre cuando el panel está abierto con su propio nombre. Abra el panel con su nombre y después pulse de nuevo Abrir.', // c77a967a
        'dbm.refused': 'El panel no abrió CelikDBManager. Inicie sesión de nuevo en el panel y después pulse de nuevo Abrir.', // b806c255
        'dbm.reading': 'Leyendo el estado de CelikDBManager…', // d0b092e7
        'dbm.unread': 'No se pudo leer el estado de CelikDBManager. No se cambió nada.', // 0adf5d3b
        'dbm.checkAgain': 'Comprobar de nuevo', // fb7099ad
        'dbm.waitOver': 'Aún no está listo. Pulse Comprobar de nuevo para leer su estado otra vez.', // ae16ab1a
        'dbm.fix.setNewPassword': 'Establecer una contraseña nueva', // 887a560b
        'dbm.fix.components': 'Abrir Componentes', // 6e8e28b3
        'dbm.fix.engine': 'Abrir la página de {engine}', // 9e349a90
        'dbm.offer.button': 'Activar CelikDBManager', // 0c80e0b9
        'dbm.offer.waiting': 'El panel está abriendo el puerto de CelikDBManager. Usted no tiene que hacer nada; Abrir funciona en cuanto esté listo.', // d2ecf662
        'dbm.offer.ready': 'CelikDBManager está activado. Ya puede pulsar Abrir.', // fd120d0d
        'dbm.offer.readyElsewhere': 'CelikDBManager está activado. Puede pulsar Abrir junto a cada base de datos, en esta lista o en la sección Bases de datos de la suscripción.', // cf88713b
        'dbm.entry.version': 'Versión {version}', // a1874512
        'dbm.fw.letIn': 'Permitir el puerto 1925', // a3ed0312
        'dbm.fw.letInFailed': 'El cortafuegos de CelikPanel no permitió el puerto 1925. No se cambió nada más. La página Cortafuegos indica por qué.', // d425378f
        'dbm.fw.noAnswer': 'El panel no respondió, así que no se sabe si se permitió el puerto 1925. Ahora se lee de nuevo el estado.', // 9f941e9d
        'dbm.fw.firewallPage': 'Ir a la página Cortafuegos', // 906efe31
        'dbm.op.title': 'Activando CelikDBManager', // 33cd1e14
        'dbm.op.failedTitle': 'No se pudo activar CelikDBManager', // bc2ec47d
        'dbm.op.status': 'El panel está activando CelikDBManager en este servidor…', // f4872e89
        'dbm.op.recovering': 'Comprobando si la solicitud de activar CelikDBManager llegó al servidor…', // 9b2c5f2a
        'dbm.op.failedChecking': 'CelikDBManager no se activó. Comprobando su estado en el servidor.', // 55d64bf4
        'dbm.op.failed': 'No se pudo activar CelikDBManager en el servidor.', // 5dc69ae5
        'dbm.op.hint': 'La activación continúa en el servidor aunque cierre o recargue esta página. Cuando vuelva, esta página la encuentra y muestra cómo va; nunca la inicia por segunda vez. Los demás cambios del panel esperan hasta que se sepa el resultado.', // bdaa611c
        'dbm.op.failedHint': 'El error quedó registrado. El panel comprueba qué cambió antes de permitir otro cambio. No intenta activar de nuevo la herramienta por sí solo.', // 25cfc305
        'dbm.op.failedConnectionHint': 'CelikDBManager no se activó, y ahora no se puede comprobar su estado. Revise la conexión con el panel; el panel reintenta la comprobación, no la activación.', // 1daa2953
        'dbm.op.uncertainHint': 'El estado más reciente aún no está confirmado. El panel está comprobando la misma solicitud; no pulse Activar otra vez.', // 02677c4a
        'dbm.op.verifyingHint': 'El trabajo del servidor terminó. El panel está leyendo el estado de la herramienta antes de permitir otro cambio.', // a0a5b1d8
        'dbm.op.reloadHelp': 'Al recargar se encuentra de nuevo la misma operación; la herramienta no se activa por segunda vez.', // f44aa6d8
        'dbm.op.done': 'CelikDBManager está activado.', // 35288f44
        'dbm.op.dismiss': 'Cerrar este mensaje', // 7a8bead4
    },
    dbManagerPassword: {
        'dbmpw.offer': 'Introducir la contraseña actual', // 3e2b5dfb
        'dbmpw.second': '¿No la sabe? Establezca una contraseña nueva. Los sitios y programas que usan la anterior dejan de conectarse hasta que les dé la nueva.', // 9f6a2876
        'dbmpw.title': 'Introducir la contraseña actual', // 3e2b5dfb
        'dbmpw.intro': 'Escriba la contraseña actual del usuario de base de datos {user}. El panel la prueba con la base de datos y solo la guarda si la base de datos la acepta. No cambia nada en el servidor de bases de datos.', // 55d90c25
        'dbmpw.field': 'Contraseña actual', // 72ed2bd7
        'dbmpw.check': 'Probar y guardar', // f52a1296
        'dbmpw.cancel': 'Cancelar', // 19766ed6
        'dbmpw.close': 'Cerrar', // 7d9eb7ac
        'dbmpw.typeFirst': 'Escriba la contraseña para probarla.', // fe7b41d4
        'dbmpw.stepCheck': 'Probando la contraseña con la base de datos', // 04aa9431
        'dbmpw.stepKeep': 'Guardando la contraseña en el panel', // 6b68ee61
        'dbmpw.kept': 'La base de datos aceptó la contraseña y el panel la guarda. Abrir ya funciona.', // 78a29f3a
        'dbmpw.unknown': 'El panel no respondió, así que no se sabe si se guardó la contraseña. Cierre esta ventana; la fila de la base de datos muestra si Abrir funciona ahora.', // 7f17c537
        'dbmpw.refused': 'El panel no aceptó esta solicitud, así que no se guardó nada. Cierre esta ventana; la fila de la base de datos indica qué hacer.', // 87f8fce0
    },
    dbRemote: {
        'dbr.title': 'Conexiones desde el exterior', // a8f063eb
        'dbr.summary.off': 'desactivadas', // b4dc66dd
        'dbr.summary.count': '{n} {n|one=dirección|other=direcciones}', // 1dad35f3
        'dbr.summary.one': '1 dirección', // 7ea8eefb
        'dbr.intro': 'Conéctese con pgAdmin, DBeaver o HeidiSQL desde su propio equipo. Solo pueden conectarse las direcciones que usted añada aquí, y solo con una conexión cifrada.', // c03cc59b
        'dbr.reading': 'Leyendo las conexiones desde el exterior…', // 96837e44
        'dbr.unread': 'Ahora mismo no se pudieron leer las conexiones desde el exterior. No se cambió nada.', // afa8e902
        'dbr.unread.noAnswer': 'El servidor no respondió.', // e2f27d5c
        'dbr.unread.noAnswer.next': 'Nadie tiene que hacer nada: CelikPanel lo intenta de nuevo por sí solo cada 30 segundos. También puede pulsar Reintentar.', // 3ef4ad65
        'dbr.unread.notFound': 'No se encontró esta base de datos en su cuenta.', // a96c4026
        'dbr.unread.notFound.next': 'Usted: recargue la página. Si la base de datos sigue en la lista y esto continúa, actúa su proveedor: pídale que compruebe a qué suscripción pertenece la base de datos.', // 9c210f43
        'dbr.unread.notFound.next.admin': 'Usted: recargue la página. Si esto continúa, los datos guardados de la base de datos están incompletos; el registro del panel la identifica por su número (sudo journalctl -u celikpanel-panel | grep "database-remote").', // 7a495bc0
        'dbr.unread.error': 'El servidor respondió con un error: {reason}', // 8d06f640
        'dbr.unread.error.next': 'CelikPanel lo intenta de nuevo por sí solo cada 30 segundos. Si esto continúa, actúa su proveedor: pídale que lo revise.', // bc2ea58c
        'dbr.unread.error.next.admin': 'CelikPanel lo intenta de nuevo por sí solo cada 30 segundos. Si esto continúa, actúa usted: el registro del panel indica el número de esta base de datos y el paso que falló (sudo journalctl -u celikpanel-panel | grep "database remote view").', // 9a68edb1
        'dbr.unread.earlier': 'La lista de abajo es la última que se leyó; puede no estar al día.', // 242255f3
        'dbr.retry': 'Reintentar', // d8b8392e
        'dbr.off.admin': 'Las conexiones desde el exterior están desactivadas en este servidor. Usted las activa en Seguridad › Abierto al exterior; después, cada cliente cuyo plan incluya “Acceso remoto a bases de datos” puede añadir sus propias direcciones.', // 40759827
        'dbr.openSwitch': 'Abrir el ajuste en Seguridad', // 54dae854
        'dbr.off.other': 'Las conexiones desde el exterior están desactivadas en este servidor. Consulte a su proveedor si las necesita.', // b523e66b
        'dbr.notInPlan': 'Su plan no incluye conexiones desde el exterior. Pida {grantor} que añada “Acceso remoto a bases de datos” a su plan.', // b1d85a21
        'dbr.remoteServer': 'Esta base de datos está en otro servidor; CelikPanel solo abre las bases de datos de este servidor.', // 9c5e6338
        'dbr.subscriptionInactive': 'Esta suscripción no está activa, así que ahora no se puede añadir ninguna dirección.', // 6970475c
        'dbr.problem.RESTART_NEEDED.admin': '{engine} debe reiniciarse una vez antes de aceptar conexiones desde el exterior. Reinícielo en Componentes; los sitios pierden su base de datos unos segundos.', // 009025a8
        'dbr.problem.RESTART_NEEDED.other': 'A la espera de que su proveedor reinicie {engine}. Usted no tiene que hacer nada; después, la dirección funciona.', // 3d0ce0c7
        'dbr.problem.OWNER_LISTEN.admin': 'La dirección de red de {engine} se estableció a mano en el servidor ({detail}), así que CelikPanel no la toca y no añade ninguna dirección. Quite ese ajuste para que CelikPanel gestione las conexiones desde el exterior.', // a8aede9d
        'dbr.problem.OWNER_LISTEN.other': 'Ahora mismo no hay conexiones desde el exterior disponibles para esta base de datos. Su proveedor puede configurarlas por usted.', // d2b4e10c
        'dbr.problem.OWNER_HBA.admin': 'PostgreSQL ya deja entrar conexiones de red por una línea propia: {detail}. Hasta que esa línea se quite o se restrinja, CelikPanel no abre nada, para que ningún cliente pueda conectarse por ella sin cifrado.', // a10a5dc2
        'dbr.problem.OWNER_HBA.other': 'Ahora mismo no hay conexiones desde el exterior disponibles para esta base de datos. Su proveedor puede configurarlas por usted.', // d2b4e10c
        'dbr.problem.OWNER_FILE.admin': 'Un archivo de CelikPanel se modificó a mano ({detail}); CelikPanel lo deja como está. Repóngalo o quítelo y después pulse “Aplicar de nuevo”.', // 980ba904
        'dbr.problem.NFT_MISSING.admin': 'El cortafuegos (nftables) no está instalado, así que no se puede limitar el puerto de bases de datos a las direcciones de la lista. Instale antes el cortafuegos en Componentes.', // 8a1f028d
        'dbr.problem.FIREWALL_UNCHANGED.admin': 'No se pudo escribir el filtro de direcciones del puerto de bases de datos: {detail}.', // 5a6452a5
        'dbr.problem.TLS_MISSING.admin': 'No se pudieron activar las conexiones cifradas: {detail}. Sin ellas nadie puede conectarse desde el exterior.', // 070aa43c
        'dbr.problem.ALTER_SYSTEM_OFF.admin': 'En este servidor, PostgreSQL rechaza ALTER SYSTEM (allow_alter_system = off), así que CelikPanel no puede establecer su dirección de red.', // 8d5e7c3e
        'dbr.problem.NO_SLOWDOWN.admin': 'Las conexiones esperan hasta que se frenen las contraseñas incorrectas: {detail}.', // 0a267067
        'dbr.problem.NO_SLOWDOWN.other': 'A la espera de que su proveedor active la protección contra los intentos de adivinar contraseñas. Usted no tiene que hacer nada; sus direcciones se conservan y funcionan después.', // fe076903
        'dbr.problem.ENGINE_DOWN.admin': '{engine} no responde: {detail}. Inícielo en Componentes; las direcciones se aplican cuando esté en ejecución.', // 9e675f94
        'dbr.problem.ENGINE_DOWN.other': '{engine} no responde ahora mismo. A su proveedor se le mostró el problema.', // c654d054
        'dbr.problem.FAILED.admin': 'Un paso no terminó: {detail}.', // b0627e6b
        'dbr.problem.other': 'Algo en el servidor requiere la atención de su proveedor. Sus direcciones se conservan.', // 01844671
        'dbr.components': 'Abrir Componentes', // 6e8e28b3
        'dbr.applyAgain': 'Aplicar de nuevo', // 7cb21272
        'dbr.applyAgainTitle': 'Aplicando de nuevo las conexiones desde el exterior', // 491c8dc3
        'dbr.address': 'Dirección', // 56ef8f20
        'dbr.user': 'Usuario', // b512d97e
        'dbr.status.active': 'Permitida', // 1bb201d1
        'dbr.status.waiting': 'Aplicándose', // beda38e4
        'dbr.status.refused': 'Sin aplicar', // 3de0546b
        'dbr.status.not_offered': 'Desactivado en este servidor', // fe918dc3
        'dbr.status.not_in_plan': 'No está en su plan', // ef356d5a
        'dbr.status.no_access': 'El usuario no tiene acceso a esta base de datos', // 43eb11b7
        'dbr.status.other': 'Sin aplicar', // 3de0546b
        'dbr.remove': 'Quitar {address}', // bc3c530e
        'dbr.removeConfirm': '¿Detener las conexiones a {database} desde {address}? Los programas conectados desde allí pierden la conexión.', // 979ff356
        'dbr.removeTitle': 'Quitando {address}', // 6b96050a
        'dbr.removed': '{address} ya no puede conectarse a {database}.', // 701e1375
        'dbr.empty': 'No hay ninguna dirección en la lista: nadie puede conectarse desde el exterior.', // 7f6f4f30
        'dbr.addHeading': 'Permitir una dirección', // 76deba0c
        'dbr.addressPlaceholder': '203.0.113.7', // fec52565
        'dbr.addressHint': 'La dirección IP pública de su equipo o de su oficina, o un intervalo pequeño como 203.0.113.0/24. {n} direcciones por usuario como máximo.', // f0437d9f
        'dbr.useMine': 'Usar mi dirección actual ({address})', // 59ae1951
        'dbr.add': 'Permitir', // e213c161
        'dbr.addTitle': 'Permitiendo {address}', // a4059b46
        'dbr.added': '{address} ya puede conectarse a {database}.', // 263c8375
        'dbr.addedWaiting': '{address} está en la lista. Funciona en cuanto el servidor esté listo; la nota de arriba indica lo que aún falta.', // cc197392
        'dbr.noUsers': 'Esta base de datos aún no tiene ningún usuario; cree antes uno.', // 651f0daa
        'dbr.addFailed': 'La dirección no se añadió.', // 042eadae
        'dbr.removeFailed': 'La dirección no se quitó.', // cc7d57b7
        'dbr.turnOnFailed': 'Las conexiones desde el exterior no se activaron.', // f64a09f0
        'dbr.settings': 'Ajustes para su programa', // f9bb5828
        'dbr.host': 'Servidor', // 4a823118
        'dbr.port': 'Puerto', // 72e9a59f
        'dbr.database': 'Base de datos', // fa7fe671
        'dbr.userName': 'Usuario', // b512d97e
        'dbr.password': 'Contraseña', // e7cf3ef4
        'dbr.passwordValue': 'la contraseña de este usuario de base de datos', // 9eddabb0
        'dbr.sslMode': 'Modo SSL', // ae0ab8a5
        'dbr.sslRequire': 'require', // c4d0cf24
        'dbr.tool.pgadmin': 'pgAdmin: Register → Server; Connection: servidor, puerto, base de datos, usuario; Parameters: SSL mode = require.', // 9808f8df
        'dbr.tool.dbeaver': 'DBeaver: conexión nueva; Main: servidor, puerto, base de datos, usuario; SSL: Use SSL, modo require (no hacen falta archivos de certificado).', // 4d4b051b
        'dbr.tool.heidisql': 'HeidiSQL: tipo de red MariaDB or MySQL (TCP/IP); servidor, usuario, puerto; Advanced: Use SSL marcado, campos de certificado vacíos.', // aee37c3b
        'dbr.until': 'hasta el {until}', // e34e9ffc
        'dbr.noEnd': 'sin fecha de fin', // 4cde242d
        'dbr.duration.1d': 'Durante 1 día', // 1a0558fa
        'dbr.duration.7d': 'Durante 7 días', // 8098d29f
        'dbr.duration.permanent': 'Sin fecha de fin', // 6c43e839
        'dbr.durationLabel': 'Cuánto tiempo', // 8ddab050
        'dbr.durationHint': 'Cuando termina el plazo elegido, la dirección se quita por sí sola; antes de eso puede ampliarlo.', // 5d00396c
        'dbr.extend': 'Cambiar el fin…', // 1830d2c2
        'dbr.extendLabel': 'Nuevo fin para {address}', // 58f9643d
        'dbr.extendTitle': 'Cambiando durante cuánto tiempo se permite {address}', // a8a79704
        'dbr.extended': '{address} está permitida hasta el {until}.', // 1cca161d
        'dbr.extendedPermanent': '{address} está permitida sin fecha de fin.', // 86b99c13
        'dbr.extendFailed': 'El fin no se cambió.', // 74d4fae1
        'dbr.extendApply': 'Aplicar', // 31e392d1
        'dbr.extendDiscard': 'Descartar', // eb1a70e3
        'dbr.status.expired': 'Venció; se está quitando', // 7ba613c3
        'dbr.closePending.admin': 'Este servidor no ha terminado de arrancar, así que {engine} aún no ha recibido el último cambio. Las direcciones quitadas ya están bloqueadas en el cortafuegos; su acceso a las bases de datos se quita en cuanto el servidor esté listo. Si esto se prolonga, ejecute `systemctl is-system-running` y `systemctl list-jobs` en el servidor para ver qué le impide terminar.', // 78aec61e
        'dbr.closePending.other': 'Las direcciones quitadas ya están bloqueadas. El resto termina por sí solo cuando el servidor esté listo; usted no tiene que hacer nada.', // 04ae2943
        'dbr.problem.NAME_RESOLVE.admin': 'Las conexiones esperan: MariaDB consulta el nombre de cada cliente, así que una contraseña incorrecta se registra con un nombre y Fail2ban no puede bloquear esa dirección. Deje que CelikPanel desactive la consulta de nombres; tiene efecto cuando MariaDB se reinicia.', // 255fd0ab
        'dbr.problem.NAME_RESOLVE.other': 'A la espera de que su proveedor complete la protección contra los intentos de adivinar contraseñas. Usted no tiene que hacer nada; sus direcciones se conservan y funcionan después.', // 15b3e4f7
        'dbr.problem.OWNER_NAME_RESOLVE.admin': 'Las conexiones esperan: {detail}. Quite ese ajuste (o active usted mismo skip-name-resolve) y reinicie MariaDB.', // 4ad3d8d8
        'dbr.problem.OWNER_NAME_RESOLVE.other': 'A la espera de que su proveedor complete la protección contra los intentos de adivinar contraseñas. Usted no tiene que hacer nada; sus direcciones se conservan.', // d473b635
        'dbr.problem.NAME_ACCOUNTS.admin': 'Las conexiones esperan: aún no se puede desactivar la consulta de nombres, porque estas cuentas de MariaDB indican un nombre de servidor en lugar de una dirección y dejarían de funcionar: {detail}. Cámbielas a una dirección o quítelas y después pulse “Aplicar de nuevo”.', // 140c9cbb
        'dbr.problem.NAME_ACCOUNTS.other': 'A la espera de que su proveedor complete la protección contra los intentos de adivinar contraseñas. Usted no tiene que hacer nada; sus direcciones se conservan.', // d473b635
        'dbr.nameLookupOff': 'Desactivar la consulta de nombres', // 336bc837
        'dbr.nameLookupTitle': 'Desactivando la consulta de nombres de MariaDB', // 5b043997
        'dbr.nameLookupConfirm': '¿Desactivar la consulta de nombres en MariaDB? MariaDB reconoce entonces cada conexión por su dirección. Los programas de este servidor que se conectan mediante “localhost” siguen funcionando; un programa que se conecta mediante 127.0.0.1 o un nombre de servidor necesita una cuenta para esa dirección. Tiene efecto cuando reinicie MariaDB en Componentes, y se deshace cuando se desactiven las conexiones desde el exterior en este servidor.', // 6ba6045c
        'opstep.dbRemote.check': 'Comprobando la dirección y su plan', // c95a4df4
        'opstep.dbRemote.save': 'Guardando la dirección', // 2f9abc8c
        'opstep.dbRemote.apply': 'Configurando el servidor de bases de datos', // 88f97f10
        'opstep.dbRemote.firewall': 'Actualizando el cortafuegos', // e1490134
    },
    dbServer: {
        'dbsv.title': 'Abierto al exterior', // 9b0691ad
        'dbsv.intro': 'Lo que puede conectarse a este servidor desde internet, aparte de los sitios web y el correo.', // e03d34a8
        'dbsv.switch': 'Los clientes pueden conectarse a sus bases de datos desde el exterior', // 3e95f530
        'dbsv.switchHelp': 'El cliente cuyo plan lo permite añade la dirección de su propio equipo; entonces solo se llega a su base de datos desde esa dirección y con una conexión cifrada. Nadie puede conectarse antes de que se añada una dirección.', // bfbe749d
        'dbsv.listed': 'Ahora hay {n} {n|one=dirección|other=direcciones} en la lista.', // 1104e097
        'dbsv.listedOne': 'Ahora hay 1 dirección en la lista.', // c6a37752
        'dbsv.reading': 'Leyendo los servicios de bases de datos…', // ec8770f3
        'dbsv.unread': 'Ahora mismo no se pudieron leer los servicios de bases de datos de este servidor. No se cambió nada.', // 7e20da09
        'dbsv.retry': 'Reintentar', // d8b8392e
        'dbsv.engines': 'Estado por servicio', // 1ed7dc98
        'dbsv.noEngines': 'Aún no hay ningún servicio de bases de datos instalado en este servidor.', // 9086d570
        'dbsv.ready': 'Listo', // 5fa7aac5
        'dbsv.notReady': 'No está listo', // 330010f4
        'dbsv.unknown': 'No se sabe en este momento', // 2f19e7ba
        'dbsv.port': 'puerto {port}', // 36b1e9c2
        'dbsv.encrypted': 'solo conexiones cifradas', // c4212084
        'dbsv.inForce': '{n} {n|one=dirección de la lista funciona|other=direcciones de la lista funcionan} aquí', // 68abe81d
        'dbsv.notReadyTitle': '{engine} no está listo para aceptar conexiones desde el exterior', // 68d4e133
        'dbsv.unknownTitle': 'Ahora mismo no se pudo leer el estado de {engine}', // e9ee1fcd
        'dbsv.unknownWhy': 'El servidor no respondió a la consulta sobre este servicio.', // ec3ec4c0
        'dbsv.unknownNext': 'Ahora no hay que hacer nada: esta página vuelve a consultar por sí sola en menos de medio minuto.', // 20c1e6ef
        'dbsv.note.f2bOn': 'Fail2ban bloquea las direcciones que insisten en adivinar contraseñas.', // 5d1d4724
        'dbsv.note.pgF2bLater': 'Fail2ban se configura para PostgreSQL con la primera dirección, como protección adicional.', // 2e3352c5
        'dbsv.note.pgFail2ban': 'La protección adicional con Fail2ban no se usa para PostgreSQL; aun así, las contraseñas incorrectas se frenan.', // fe4203f9
        'dbsv.note.pgFail2banMissing': 'Si Fail2ban está instalado, también se bloquean las direcciones que insisten en adivinar contraseñas.', // 685ac38a
        'dbsv.note.nameLookupOff': 'MariaDB registra direcciones (la consulta de nombres está desactivada).', // 4c7353f1
        'dbsv.note.nameLookupPending': 'La consulta de nombres se desactiva cuando MariaDB se reinicia.', // a6b4bc7a
        'dbsv.nameLookupAgreed': 'Usted aceptó que CelikPanel desactive la consulta de nombres de MariaDB mientras las conexiones desde el exterior estén activadas.', // 18baab0c
        'dbsv.nameLookupWithdraw': 'Retirar', // 164546a9
        'dbsv.nameLookupWithdrawTitle': 'Retirando el consentimiento sobre la consulta de nombres', // a6d4b4ff
        'dbsv.firewall.title': 'Las reglas del cortafuegos del panel no están en el servidor', // 738c0eac
        'dbsv.firewall.why': 'Su tabla se quitó en el servidor y CelikPanel no la repuso.', // 2008a848
        'dbsv.firewall.next': 'Active de nuevo el cortafuegos en la parte superior de esta página. Detalles indica por qué no se repuso.', // a1cdb76c
        'dbsv.firewall.go': 'Ir al cortafuegos', // a147c5b6
        'dbsv.timer.title': 'Este servidor puede quedar iniciado a medias después de un reinicio', // 2a4be35d
        'dbsv.timer.why': 'El temporizador del filtro de direcciones de los puertos de bases de datos ({file}) se modificó en el servidor fuera de CelikPanel y conserva el orden predeterminado de systemd: se inicia después del arranque inicial del sistema, mientras que su servicio se inicia antes de la red. En los servidores en la nube, eso es un ciclo de orden: en el próximo reinicio, systemd descarta una tarea de inicio, y el servidor puede quedarse “arrancando” (entonces no se puede ejecutar la actualización del panel), o los puertos de bases de datos quedan sin su filtro de direcciones durante los primeros 30 segundos.', // f78befef
        'dbsv.timer.next': 'En el servidor, añada estas tres líneas en [Unit], en ese archivo: DefaultDependencies=no, Conflicts=shutdown.target y Before=shutdown.target, para que desactive las dependencias predeterminadas y no tenga ninguna línea After= (incluidos sus archivos complementarios); después ejecute sudo systemctl daemon-reload.', // 864a668b
        'dbsv.timer.then': 'CelikPanel deja su archivo como está. Esta nota desaparece por sí sola en el minuto siguiente al cambio; el próximo reinicio termina entonces con normalidad.', // 6775f57f
        'dbsv.timer.uncorrected.title': 'Este servidor puede quedar iniciado a medias después de un reinicio', // 2a4be35d
        'dbsv.timer.uncorrected.why': 'CelikPanel no pudo corregir por sí solo su propio archivo del temporizador del filtro de direcciones de los puertos de bases de datos ({file}): no se pudo escribir el texto corregido, o el texto anterior sigue ahí una hora después de que el agente lo encontrara. Ese temporizador se inicia después del arranque inicial del sistema, mientras que su servicio se inicia antes de la red; en los servidores en la nube, eso es un ciclo de orden que puede dejar el servidor “arrancando” después del próximo reinicio (entonces no se puede ejecutar la actualización del panel).', // 9f07a2fb
        'dbsv.timer.uncorrected.next': 'En el servidor, lea el motivo en el diario del agente (sudo journalctl -u celikpanel-agent | grep \'database remote access\'), por ejemplo un disco lleno, y elimine esa causa. O añada estas tres líneas en [Unit], en ese archivo: DefaultDependencies=no, Conflicts=shutdown.target y Before=shutdown.target; después ejecute sudo systemctl daemon-reload.', // 15d65f4d
        'dbsv.timer.uncorrected.then': 'CelikPanel lo intenta de nuevo por sí solo cada diez minutos. Esta nota desaparece en el minuto siguiente a que el archivo esté bien.', // 993fc447
        'dbsv.timer.unreadable.title': 'No se puede leer el temporizador del filtro', // 173eb16d
        'dbsv.timer.unreadable.why': 'El agente no pudo leer el archivo del temporizador del filtro de direcciones de los puertos de bases de datos o uno de sus archivos complementarios ({file}), así que no se sabe si cierra un ciclo de orden en el arranque: en los servidores en la nube, el servidor podría quedarse “arrancando” después del próximo reinicio (entonces no se puede ejecutar la actualización del panel).', // 7554c031
        'dbsv.timer.unreadable.next': 'En el servidor, lea en el diario del agente qué archivo es y por qué (sudo journalctl -u celikpanel-agent | grep \'database remote access\') y haga que ese archivo se pueda leer de nuevo.', // 4a8c12c3
        'dbsv.timer.unreadable.then': 'El agente lo lee de nuevo por sí solo cada minuto. Esta nota desaparece en el minuto siguiente a que el archivo se pueda leer.', // 7a311080
        'dbsv.onTitle': '¿Activar las conexiones desde el exterior?', // 09801085
        'dbsv.onMessage': 'Aún no se abre nada: solo se llega a una base de datos después de añadir una dirección para ella, y solo desde esa dirección.', // 4a7bf708
        'dbsv.onKept': 'Todas las bases de datos siguen cerradas hasta que su cliente añada una dirección.', // 256b2544
        'dbsv.offTitle': '¿Desactivar las conexiones desde el exterior?', // a123338e
        'dbsv.offMessage': 'Los servicios de bases de datos dejan de escuchar hacia el exterior en su próximo reinicio; hasta entonces, sus puertos siguen cerrados.', // 3a47da2f
        'dbsv.offLost': 'Todas las direcciones que añadieron los clientes dejan de funcionar ahora ({n} {n|one=dirección|other=direcciones}).', // 21e0fb53
        'dbsv.offLostOne': 'La única dirección que añadió un cliente deja de funcionar ahora.', // 0ebb93b6
        'dbsv.offLostNone': 'Los clientes ya no pueden añadir direcciones.', // fa51e18a
        'dbsv.offLostPrograms': 'Los programas conectados desde esas direcciones pierden la conexión.', // 42e7bc4d
        'dbsv.offKept': 'Las direcciones se conservan; funcionan de nuevo cuando vuelva a activar esto.', // baef2c2e
        'dbsv.offKeptSites': 'Los sitios web y los programas de este servidor siguen llegando a sus bases de datos.', // 784ecb32
        'dbsv.save': 'Guardar', // 1509f561
        'dbsv.progressOn': 'Activando las conexiones desde el exterior', // b4d472a1
        'dbsv.progressOff': 'Desactivando las conexiones desde el exterior', // 6f6de4e1
        'dbsv.saved': 'Guardado.', // fca046cc
        'dbsv.unchanged': 'No cambió nada: ya estaba así.', // eaf8d2de
        'dbsv.unconfirmed': 'El ajuste se guardó, pero el servidor aún no ha confirmado el cambio. CelikPanel lo intenta de nuevo en unos minutos; esta página muestra el resultado por sí sola.', // 552df438
        'dbsv.starting': 'El panel aún se está iniciando, así que no se cambió nada. Pulse de nuevo Guardar en unos segundos.', // 8c8b9bc5
        'dbsv.act.components': 'Abrir Componentes', // 6e8e28b3
        'dbsv.act.apply': 'Aplicar de nuevo', // 7cb21272
        'dbsv.act.applyTitle': 'Aplicando de nuevo las conexiones desde el exterior', // 491c8dc3
        'dbsv.nameLookup.off': 'Desactivar la consulta de nombres', // 336bc837
        'dbsv.nameLookup.title': 'Desactivando la consulta de nombres de MariaDB', // 5b043997
        'dbsv.nameLookup.confirm': '¿Desactivar la consulta de nombres en MariaDB? MariaDB reconoce entonces cada conexión por su dirección. Los programas de este servidor que se conectan mediante “localhost” siguen funcionando; un programa que se conecta mediante 127.0.0.1 o un nombre de servidor necesita una cuenta para esa dirección. Tiene efecto cuando reinicie MariaDB en Componentes, y se deshace cuando se desactiven las conexiones desde el exterior en este servidor.', // 6ba6045c
        'opstep.dbRemoteServer.save': 'Guardando el ajuste', // 0f8b6ab8
        'opstep.dbRemoteServer.apply': 'Configurando los servicios de bases de datos', // 5e931a79
        'opstep.dbRemoteServer.firewall': 'Actualizando el cortafuegos', // e1490134
        'dbsv.problem.NFT_MISSING.why': 'El cortafuegos (nftables) no está instalado, así que no se puede limitar el puerto de bases de datos a las direcciones de la lista.', // 2e16c3b0
        'dbsv.problem.NFT_MISSING.next': 'Instale el cortafuegos en Componentes. Este aviso se actualiza por sí solo cuando esté instalado.', // 33a71853
        'dbsv.problem.ENGINE_DOWN.why': '{engine} no responde.', // c4ab5c0c
        'dbsv.problem.ENGINE_DOWN.next': 'Inicie {engine} en Componentes. Las direcciones se aplican en cuanto esté en ejecución.', // 120565b2
        'dbsv.problem.OWNER_LISTEN.why': 'La dirección de red de {engine} se estableció a mano en el servidor, así que CelikPanel no la toca y no añade ninguna dirección.', // f5b85050
        'dbsv.problem.OWNER_LISTEN.next': 'Quite ese ajuste de la configuración de {engine}, reinicie {engine} y después pulse “Aplicar de nuevo”. Detalles nombra el ajuste.', // bd4ce51d
        'dbsv.problem.OWNER_HBA.why': 'PostgreSQL ya deja entrar conexiones de red por una línea propia, así que CelikPanel no abre nada hasta que esa línea desaparezca.', // 205b93cb
        'dbsv.problem.OWNER_HBA.next': 'Quite esa línea de pg_hba.conf o restrínjala a 127.0.0.1/32 y después pulse “Aplicar de nuevo”. Detalles muestra la línea.', // c24e94fa
        'dbsv.problem.OWNER_FILE.why': 'Un archivo de CelikPanel se modificó a mano, así que CelikPanel lo deja como está.', // 5ffa2fcb
        'dbsv.problem.OWNER_FILE.next': 'Reponga el archivo o quítelo y después pulse “Aplicar de nuevo”. Detalles nombra el archivo.', // 70f600eb
        'dbsv.problem.RESTART_NEEDED.why': '{engine} solo recibe el cambio cuando se reinicia.', // 316a0c6f
        'dbsv.problem.RESTART_NEEDED.next': 'Reinicie {engine} en Componentes. Los sitios web pierden su base de datos unos segundos.', // 49829a9b
        'dbsv.problem.TLS_MISSING.why': 'No se pudieron activar las conexiones cifradas, y sin ellas nadie puede conectarse desde el exterior.', // 428095bc
        'dbsv.problem.TLS_MISSING.next': 'Corrija la causa que aparece en Detalles y después pulse “Aplicar de nuevo”.', // fe9da281
        'dbsv.problem.ALTER_SYSTEM_OFF.why': 'En este servidor, PostgreSQL rechaza los cambios de ajustes de CelikPanel (allow_alter_system está desactivado), así que no se puede establecer su dirección de red.', // d09189e9
        'dbsv.problem.ALTER_SYSTEM_OFF.next': 'Ponga allow_alter_system = on en postgresql.conf y reinicie PostgreSQL en Componentes.', // 46f2750d
        'dbsv.problem.PASSWORD_MD5.why': 'La contraseña de un usuario de base de datos está guardada en un formato antiguo que no se puede usar por la red.', // f94ba0b8
        'dbsv.problem.PASSWORD_MD5.next': 'Dé a ese usuario una contraseña nueva en la página Bases de datos y después pulse “Aplicar de nuevo”.', // f2c4ac61
        'dbsv.problem.PRIVILEGED_USER.why': 'Un usuario de base de datos tiene permisos sobre todo el servicio, y un usuario así nunca se abre al exterior.', // dad59c3b
        'dbsv.problem.PRIVILEGED_USER.next': 'Use un usuario normal de esa base de datos para las conexiones desde el exterior.', // a2173a00
        'dbsv.problem.NO_ACCESS.why': 'Un usuario de base de datos no tiene acceso a la base de datos para la que se añadió su dirección.', // 482fbb14
        'dbsv.problem.NO_ACCESS.next': 'Dé al usuario acceso a esa base de datos en la sección Bases de datos de su dominio y después pulse “Aplicar de nuevo”.', // 9a5cc2c3
        'dbsv.problem.USER_MISSING.why': 'Un usuario de base de datos ya no existe en {engine}.', // 63259caa
        'dbsv.problem.USER_MISSING.next': 'Quite esa dirección o cree de nuevo el usuario y después pulse “Aplicar de nuevo”.', // fa7cce17
        'dbsv.problem.ACCOUNT_CONFLICT.why': 'En {engine} ya existe una cuenta con el mismo nombre y la misma dirección que no creó CelikPanel.', // 12e49641
        'dbsv.problem.ACCOUNT_CONFLICT.next': 'Quite esa cuenta de {engine} o cámbiele el nombre y después pulse “Aplicar de nuevo”. Detalles indica cuál es.', // cd20c140
        'dbsv.problem.NO_SLOWDOWN.why': 'Las contraseñas incorrectas aún no se frenan ni se bloquean en {engine}; sin eso, una base de datos abierta al exterior queda expuesta a los intentos de adivinar contraseñas.', // 6d471640
        'dbsv.problem.NO_SLOWDOWN.next': 'Complete el ajuste que se indica en Detalles. Este aviso se actualiza por sí solo cuando esté hecho.', // 22ec1949
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.why': 'La protección que bloquea las direcciones que insisten con contraseñas incorrectas (Fail2ban) no está instalada en este servidor.', // 5a16cbba
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.next': 'Instale Fail2ban en Componentes. Cuando esté instalado, este aviso pasa por sí solo a “Listo”.', // fefb20c0
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.why': 'Fail2ban está instalado, pero no está en ejecución, así que no se bloquean las direcciones que insisten en adivinar contraseñas.', // 965d8bec
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.next': 'Inicie Fail2ban en Componentes. Este aviso se actualiza por sí solo cuando esté en ejecución.', // 65d472b4
        'dbsv.problem.FAILED.why': 'Un paso no terminó.', // cdfb68d7
        'dbsv.problem.FAILED.next': 'Corrija la causa que aparece en Detalles y después pulse “Aplicar de nuevo”.', // fe9da281
        'dbsv.problem.RECORD_UNREADABLE.why': 'No se pudieron leer los datos que CelikPanel guarda en el servidor sobre estas conexiones.', // 1e7cfd09
        'dbsv.problem.RECORD_UNREADABLE.next': 'Pulse “Aplicar de nuevo”; CelikPanel escribe de nuevo esos datos.', // 315e0893
        'dbsv.problem.FIREWALL_UNCHANGED.why': 'No se pudo escribir el filtro de direcciones del puerto de bases de datos.', // 19b80c7f
        'dbsv.problem.FIREWALL_UNCHANGED.next': 'Corrija la causa que aparece en Detalles y después pulse “Aplicar de nuevo”.', // fe9da281
        'dbsv.problem.NAME_RESOLVE.why': 'MariaDB consulta el nombre de cada cliente, así que una contraseña incorrecta se registra con un nombre y Fail2ban no puede bloquear esa dirección.', // f9e946d7
        'dbsv.problem.NAME_RESOLVE.next': 'Deje que CelikPanel desactive la consulta de nombres. Tiene efecto cuando MariaDB se reinicia.', // febfb6ca
        'dbsv.problem.OWNER_NAME_RESOLVE.why': 'Uno de sus ajustes de MariaDB activa la consulta de nombres, y CelikPanel no cambia los ajustes de usted.', // 413c57a1
        'dbsv.problem.OWNER_NAME_RESOLVE.next': 'Quite ese ajuste (o active usted mismo skip-name-resolve) y reinicie MariaDB en Componentes. Detalles nombra el archivo.', // e27a1137
        'dbsv.problem.NAME_ACCOUNTS.why': 'Algunas cuentas de MariaDB indican un nombre de servidor en lugar de una dirección y dejarían de funcionar al desactivar la consulta de nombres.', // bffc3f7a
        'dbsv.problem.NAME_ACCOUNTS.next': 'Cambie esas cuentas a una dirección o quítelas y después pulse “Aplicar de nuevo”. Detalles las enumera.', // d699147f
        'dbsv.problem.PG_FAIL2BAN.why': 'La protección adicional con Fail2ban no puede funcionar aquí para PostgreSQL; aun así, las contraseñas incorrectas se frenan.', // f318f9b3
        'dbsv.problem.PG_FAIL2BAN.next': 'No hace falta nada. Para usarla, corrija la causa que aparece en Detalles.', // 488b61ce
        'dbsv.problem.other.why': '{engine} comunica algo que CelikPanel aún no conoce.', // 8faf8747
        'dbsv.problem.other.next': 'Lea Detalles. Este aviso se actualiza por sí solo cuando esté corregido.', // be0524bd
        'dbacc.title': 'La cuenta con la que CelikPanel se conecta a este servicio', // 40afb4c1
        'dbacc.intro': 'CelikPanel usa esta cuenta para añadir y eliminar bases de datos. Si se quita, no se puede añadir ninguna base de datos desde el panel; las bases de datos y los sitios web que ya existen siguen funcionando.', // 50793a60
        'dbacc.recorded': 'mostrar su contraseña se anota en el registro de auditoría', // 4d0a9bfb
        'dbacc.port': 'puerto {port}', // 36b1e9c2
        'dbacc.unread': 'Ahora mismo no se pudo leer la cuenta de CelikPanel en este servicio. No se cambió nada.', // 1e356948
        'dbacc.retry': 'Reintentar', // d8b8392e
        'dbacc.show': 'Mostrar contraseña', // 6aeaa6a5
        'dbacc.rotate': 'Nueva contraseña…', // 9eed568f
        'dbacc.remove': 'Quitar cuenta…', // f6c7b21a
        'dbacc.busy': 'Espere a que la cuenta se lea de nuevo.', // d24ec8a1
        'dbacc.rotateTitle': '¿Dar una contraseña nueva a la cuenta de CelikPanel?', // cb609850
        'dbacc.rotateMessage': 'CelikPanel guarda la contraseña nueva y la usa él mismo; la anterior deja de funcionar de inmediato. Si la usaba en otro programa, cámbiela también allí.', // b17743c2
        'dbacc.rotateMessageOther': 'Este servidor registrado usa entonces la cuenta propia de CelikPanel, cuya contraseña nueva guarda CelikPanel; la contraseña de {account} en el servidor de bases de datos no se cambia.', // 73b643c0
        'dbacc.rotateConfirm': 'Dar una contraseña nueva', // 9230aef6
        'dbacc.rotateProgress': 'Dando una contraseña nueva a la cuenta de CelikPanel', // 5524b18f
        'dbacc.rotated': 'La cuenta tiene una contraseña nueva.', // 124f4969
        'dbacc.removeTitle': '¿Quitar de {engine} la cuenta de CelikPanel?', // 81e58f83
        'dbacc.removeLostAdd': 'Añadir y eliminar bases de datos desde el panel', // 044da76b
        'dbacc.removeLostUsers': 'Añadir y eliminar usuarios de bases de datos y cambiar sus contraseñas desde el panel', // 0a6636dd
        'dbacc.removeKeptData': 'Las bases de datos existentes y sus datos', // 237ebfed
        'dbacc.removeKeptSites': 'Los sitios web siguen usando sus bases de datos', // 3471371e
        'dbacc.removeKeptOwn': 'El acceso de usted al servidor', // 7393bb99
        'dbacc.removeConfirm': 'Quitar la cuenta', // c14af7dc
        'dbacc.removeProgress': 'Quitando la cuenta de CelikPanel', // 92124a25
        'dbacc.removed': 'La cuenta de CelikPanel se quitó de {engine}.', // 8c41a4f9
        'dbacc.missingTitle': 'CelikPanel no tiene cuenta en {engine}', // 5c403c38
        'dbacc.missingWhy': 'Añadir bases de datos y usuarios desde el panel falla hasta que tenga una.', // f041ad6c
        'dbacc.missingNext': 'Pulse “Abrir la cuenta de CelikPanel”. CelikPanel abre una cuenta para sí mismo y no toca la contraseña de root de usted.', // 6ba5cfb3
        'dbacc.open': 'Abrir la cuenta de CelikPanel', // 5610c3cb
        'dbacc.opening': 'Abriendo la cuenta…', // ae1d0557
        'dbacc.opened': 'CelikPanel ya tiene su propia cuenta en {engine}.', // 443f0eb1
        'dbacc.passwordTitle': 'Contraseña de CelikPanel para {engine}', // 86ac5e8e
        'dbacc.passwordRecorded': 'Mostrar esta contraseña se anota en el registro de auditoría, igual que cambiarla. No se conserva en esta página después de cerrar esta ventana.', // b1e03254
        'dbacc.copy': 'Copiar', // e21f935f
        'dbacc.copied': 'Copiado', // 8d525e5f
        'dbgf.title': 'Permisos de bases de datos por nombre exacto', // 4517e26c
        'dbgf.intro': 'MariaDB interpreta como un patrón el permiso sobre una base de datos cuyo nombre contiene “_”, así que una cuenta también podía usar otras bases de datos de nombre parecido. CelikPanel escribe ahora cada permiso con el nombre exacto de la base de datos y reescribe los que dio antes.', // 81d66348
        'dbgf.counts': '{narrowed} restringidos a su propia base de datos · {left} se dejan como están · {waiting} en espera', // 9cb04da7
        'dbgf.engine.local': 'MariaDB de este servidor', // c4a734b5
        'dbgf.engine.registered': '{name} (servidor de bases de datos registrado)', // 6d24d81e
        'dbgf.unverifiable': 'CelikPanel no puede verificar los permisos que se dan en este servidor (desde {time}): la cuenta con la que se conecta no puede leer la tabla mysql.db, así que un permiso no se vuelve a leer después de darlo. Los permisos se siguen dando con el nombre exacto de la base de datos. Una base de datos nueva cuyo nombre no quepa de esa forma se rechaza antes de escribir nada; un usuario al que se da acceso a una base de datos existente con un nombre así recibe el permiso en forma de patrón, como siempre lo tuvo, y ese permiso aparece abajo. Para que se compruebe cada permiso, dé a esa cuenta el permiso de leer mysql.db (GRANT SELECT ON mysql.db TO la cuenta); no hace falta nada más.', // 7f567e6a
        'dbgf.checked': 'Última comprobación: {time}.', // 4e22d78f
        'dbgf.unread': 'No se pudo leer lo que se hizo.', // 2f64bb4a
        'dbgf.retry': 'Reintentar', // d8b8392e
        'dbgf.state.done': 'Todos los permisos que CelikPanel dio aquí nombran su propia base de datos.', // 30afd659
        'dbgf.state.running': 'Los permisos se están reescribiendo con el nombre exacto de su base de datos.', // 1dc1c05d
        'dbgf.state.running.then': 'Cada permiso recibe primero su forma exacta y después pierde la anterior, así que ningún sitio pierde el acceso.', // 36c12355
        'dbgf.state.starting': 'Esperando unos minutos después de iniciarse el panel.', // 5dac4482
        'dbgf.state.starting.why': 'CelikPanel espera después de iniciarse, para que una actualización pueda terminar antes sus comprobaciones.', // f02ea8c5
        'dbgf.state.update_verifying': 'A la espera de que se verifique la actualización del panel.', // f37f059d
        'dbgf.state.update_verifying.why': 'La actualización de CelikPanel aún está terminando sus comprobaciones o se está revirtiendo.', // 29c2f25e
        'dbgf.state.update_unknown': 'En espera: no se pudieron leer los datos de la última actualización del panel.', // 58de4413
        'dbgf.state.update_unknown.why': 'CelikPanel lee esos datos antes de cambiar permisos de bases de datos, y ahora no pudo leerlos.', // 560740ea
        'dbgf.state.update_unknown.next': 'Si esto continúa, abra Ajustes › Actualizaciones y mire la última actualización.', // 4d8c3b35
        'dbgf.state.server_busy': 'A la espera de que el servidor quede libre.', // 3e292873
        'dbgf.state.server_busy.why': 'Hay otro cambio en curso en este servidor: una operación del panel, una actualización de paquetes o el agente.', // ac66991e
        'dbgf.state.agent_version': 'A la espera de que termine la actualización del panel.', // 6e2b36f7
        'dbgf.state.agent_version.why': 'El panel y su agente aún no tienen la misma versión.', // e3245cd1
        'dbgf.state.records_unread': 'No se sabe en esta ronda: CelikPanel no pudo leer sus propios datos.', // 5c7ebe97
        'dbgf.state.records_unread.why': 'Antes de cambiar un permiso se lee en los datos de CelikPanel qué usuario tiene qué base de datos; ahora no se pudieron leer, así que no se cambió nada.', // 818e679a
        'dbgf.state.records_unread.next': 'Si esto continúa, busque en el registro de CelikPanel por qué no se pudo leer su base de datos.', // d5c758da
        'dbgf.state.agent_unreachable': 'A la espera del agente de CelikPanel.', // cc7e4329
        'dbgf.state.agent_unreachable.why': 'El agente no respondió.', // 7cc1f273
        'dbgf.state.agent_unreachable.next': 'Si esto continúa, reinicie el agente en el servidor: sudo systemctl restart celikpanel-agent (si inició sesión como root, omita sudo).', // df61abb7
        'dbgf.state.convert_retry': 'Algunos permisos aún no se pudieron reescribir.', // 0be5a6f7
        'dbgf.state.convert_retry.why': 'El servidor de bases de datos rechazó un paso o no respondió. Cada intento lee antes de nuevo el servidor, y el permiso exacto siempre se escribe antes de quitar el anterior.', // 8b747f45
        'dbgf.state.convert_failed': 'Algunos permisos no se pudieron reescribir después de tres intentos.', // 8032c320
        'dbgf.state.convert_failed.next': 'El motivo está en el registro de CelikPanel (busque “database rights”). También puede restringirlos a mano con la instrucción de Detalles.', // 42dd44db
        'dbgf.state.credential_refused': 'El servidor de bases de datos rechazó la cuenta que CelikPanel usa en él.', // 94a94b1e
        'dbgf.state.credential_refused.next': 'Dé una contraseña nueva a la cuenta de CelikPanel en esta página: “La cuenta con la que CelikPanel se conecta a este servicio” › Más › Nueva contraseña….', // ee4b65b0
        'dbgf.state.credential_refused.nextRegistered': 'Introduzca la contraseña actual de la cuenta en los datos de este servidor de bases de datos.', // f5750716
        'dbgf.state.credential_unreadable': 'No se pudo abrir la cuenta que CelikPanel usa en este servidor de bases de datos.', // 1bac14b5
        'dbgf.state.engine_unreachable': 'El servidor de bases de datos no respondió.', // 2648b377
        'dbgf.state.engine_unreachable.next': 'Compruebe que MariaDB esté en ejecución en ese servidor y que se pueda llegar a él desde este.', // 7e961e6a
        'dbgf.state.no_grant_rights': 'La cuenta que CelikPanel usa allí no puede leer ni cambiar permisos.', // f8bfdc31
        'dbgf.state.no_grant_rights.next': 'Esa cuenta debe poder leer y cambiar los permisos de todas las cuentas: en MariaDB eso es ALL PRIVILEGES ON *.* WITH GRANT OPTION, como tiene la cuenta propia de CelikPanel. O restrinja los permisos a mano con las instrucciones de abajo.', // b358763d
        'dbgf.state.not_mariadb': 'Este servidor de bases de datos no es MariaDB ({version}), así que sus permisos solo se muestran.', // 5cf18c59
        'dbgf.state.not_mariadb.next': 'Restrinja un permiso a mano con la instrucción de Detalles cuando una cuenta deba llegar solo a su propia base de datos.', // 7e87f735
        'dbgf.then.auto': 'Empieza por sí solo; usted no tiene que hacer nada.', // 4c593f2d
        'dbgf.then.hourly': 'Se comprueba de nuevo cada hora; continúa por sí solo cuando desaparece la causa.', // 8458bbef
        'dbgf.then.retry': 'Se intenta de nuevo en menos de una hora; un permiso que falla tres veces espera un día.', // d031e1b4
        'dbgf.then.day': 'Se intenta de nuevo un día después del tercer fallo.', // caa37018
        'dbgf.narrowed.title': 'Permisos restringidos que también llegaban a otras bases de datos', // a1dee46f
        'dbgf.narrowed.row': '{account} también podía llegar a {reached}, además de {database}; ya no puede.', // cf40679c
        'dbgf.narrowed.hint': 'Si una aplicación necesita ese acceso, dé el permiso expresamente.', // 6a17f9c3
        'dbgf.left.title': 'Permisos que se dejan como están', // 1c4b9187
        'dbgf.left.why': 'Cada uno de estos permisos está escrito como un patrón, así que la cuenta también puede usar bases de datos cuyo nombre solo coincide con él.', // 2cb3675b
        'dbgf.left.reachesNow': 'Llega ahora a: {list}.', // e09efee6
        'dbgf.left.reachesNone': 'Ahora no llega a ninguna otra base de datos.', // 5171c31b
        'dbgf.left.reason.not_provable': 'Estos no los dio CelikPanel (cuentas creadas a mano o bases de datos que CelikPanel ya no tiene registradas), así que los deja como están:', // 685360fb
        'dbgf.left.reason.owner_row': 'Estos incluyen el permiso de conceder permisos a otros, o un permiso que CelikPanel nunca da, así que son cosa del propietario del servidor:', // 4c5eb3d4
        'dbgf.left.reason.not_mariadb': 'Estos están en un servidor de bases de datos que no es MariaDB, donde los permisos no se reescriben automáticamente:', // ce638c8c
        'dbgf.left.todo': 'Cuando una cuenta deba llegar solo a su propia base de datos, use la instrucción de Detalles. Deje como está un permiso que llega a varias bases de datos a propósito.', // 30681b6a
        'dbgf.details': 'Detalles', // 45989de4
        'dbgf.state.record_failed': 'No se pudo registrar lo que se encontró en este servidor de bases de datos.', // 63098230
        'dbgf.state.record_failed.next': 'El motivo está en el registro de CelikPanel (busque “database rights”).', // c6e8ab41
        'dbgf.left.reason.database_missing': 'Estos nombran una base de datos que CelikPanel aún tiene registrada, pero que ya no existe en este servidor (se quitó fuera de CelikPanel), así que no se da nada por ellos. Actúa usted: elimine esa base de datos en Bases de datos (esto también quita estos permisos) o cree de nuevo la base de datos con el mismo nombre:', // ab5b60b6
        'dbgf.left.reason.name_too_long': 'Estos nombran una base de datos cuyo nombre es demasiado largo para un permiso con su nombre exacto (cada guion bajo cuenta dos veces; el límite es 64), así que se quedan como están:', // b242edc8
        'dbgf.left.reachesMore': '{list} y {more} más', // 437eab12
        'dbgf.account.role': 'rol {name}', // 569c0d7c
        'dbgf.account.anonymous': 'cuenta anónima {name}', // 6d1a854c
        'dbgf.statement.narrow': 'Esta instrucción da los mismos permisos sobre esa única base de datos con su nombre exacto y después quita el patrón.', // aa5589e5
        'dbgf.statement.remove': 'Esta instrucción quita el permiso por completo: la cuenta pierde este acceso. Ejecútela solo si la cuenta no debe tenerlo.', // 8ff190b8
        'dbgf.blocked.title': 'Permisos que CelikPanel aún no pudo reescribir', // aad75935
        'dbgf.blocked.hint': 'Se intentan de nuevo un día después del tercer fallo; también puede restringirlos a mano.', // 69188045
    },
    dbToolsDoor: {
        'dbtd.opening': 'Abriendo {name}…', // 596315e0
        'dbtd.oneAtATime': 'Una herramienta cada vez en un mismo navegador: al abrir phpMyAdmin se cierra la ventana abierta de phpPgAdmin, y al revés.', // 79ddb5d2
        'dbtd.where': 'Las herramientas se abren en su propia ventana, en {address}.', // 221e8420
        'dbtd.import': 'Archivos grandes: use Importar, del propio panel, en la base de datos de esta página. Las herramientas solo admiten archivos más pequeños: la página Importar de phpMyAdmin indica su límite, y un archivo mayor se rechaza con un mensaje que lo dice.', // e7ab6bd0
        'dbtd.blocked': 'El navegador no permitió que el panel abriera una ventana nueva. Abra {name} con este enlace antes de un minuto:', // 48569c96
        'dbtd.blockedLink': 'Abrir {name}', // f687d181
        'dbtd.linkOld': 'Ese enlace tiene más de un minuto. Pulse de nuevo Abrir {name}.', // 5187a9bd
        'dbtd.noAnswer': 'El panel no respondió, así que {name} no se abrió. Revise la conexión y después pulse de nuevo Abrir {name}.', // 4417b7a2
        'dbtd.refused': '{name} no se abrió: {reason}', // f4f2de3d
        'dbtd.notInstalled': '{name} no está instalado en este servidor. El administrador del servidor lo instala en Componentes; después pulse de nuevo Abrir {name}.', // dfdfca5e
        'dbtd.removing': '{name} se está quitando de este servidor, así que no se abre. El administrador del servidor puede instalarlo de nuevo en Componentes.', // ac35cdfc
        'dbtd.stateUnknown': 'El panel no pudo comprobar si {name} está instalado, así que no se abrió. Pulse de nuevo Abrir {name} en un momento.', // 7e359be4
        'dbtd.tooMany': 'Se pulsó Abrir demasiadas veces en poco tiempo. Espere un minuto y después pulse de nuevo Abrir {name}.', // 6e13e7c2
        'dbtd.starting': 'El panel aún se está iniciando, así que las herramientas todavía no se pueden abrir. Pulse de nuevo Abrir en un momento.', // 8ea8aeae
        'dbtd.port.panel': 'Las herramientas no se pueden abrir: necesitan el puerto 1924, que usa el propio panel. Cambie el puerto del panel; entonces se abren.', // 913c2851
        'dbtd.port.panelAction': 'Abrir el ajuste del puerto del panel', // 925fe80d
        'dbtd.port.site': 'Las herramientas no se pueden abrir: el sitio de Node.js {site} usa el puerto 1924, que ellas necesitan. Guarde de nuevo los ajustes de Node.js de ese sitio (recibe un puerto libre, y su programa debe escuchar en él) y después pulse Reintentar.', // bd34c691
        'dbtd.port.siteAction': 'Abrir {site}', // 5d02fd63
        'dbtd.port.other': 'Las herramientas no se pueden abrir: otro programa de este servidor escucha en el puerto 1924. El propietario del servidor lo detiene o lo cambia de puerto (el comando de abajo muestra cuál es) y después pulsa Reintentar.', // 1970c322
        'dbtd.port.unchecked': 'Las herramientas no se pueden abrir: el panel no pudo comprobar qué sitio usa el puerto 1924, así que no tomó el puerto. Pulse Reintentar: el panel lo comprueba de nuevo.', // ebef9691
        'dbtd.port.uncheckedNotAdmin': 'Ahora mismo no se pueden abrir las herramientas de bases de datos: el panel no pudo comprobar el puerto 1924. Pulse de nuevo Abrir en un momento; si sigue así, el administrador del servidor pulsa Reintentar.', // 2ad870af
        'dbtd.port.notAdmin': 'Ahora mismo no se pueden abrir las herramientas de bases de datos en este servidor: su puerto 1924 no está libre. El administrador del servidor lo corrige; después pulse de nuevo Abrir.', // 21f5fc7c
        'dbtd.port.retry': 'Reintentar', // d8b8392e
        'dbtd.port.retrying': 'Abriendo el puerto 1924 en el panel…', // 93ccbfba
        'dbtd.port.stillClosed': 'El puerto 1924 sigue ocupado, así que las herramientas todavía no se pueden abrir. El aviso de arriba indica qué hacer.', // b4d44676
        'dbtd.fw.off': 'El cortafuegos de CelikPanel está desactivado. Si un cortafuegos de este servidor o de su proveedor bloquea el puerto 1924, permita allí TCP 1924.', // 526fef61
        'dbtd.fw.notApplied': 'El cortafuegos de CelikPanel no deja entrar por el puerto 1924. Abrir el puerto lo permite (la misma actualización del cortafuegos que hace una instalación: deja el cortafuegos con las reglas propias de CelikPanel). El panel lo hace por sí solo una única vez, unos minutos después de iniciarse, y solo cuando el cortafuegos no contiene ninguna otra diferencia con sus propias reglas.', // 8a89241a
        'dbtd.fw.failed': 'El cortafuegos de CelikPanel no pudo permitir el puerto 1924. Revise la página Cortafuegos y después pulse Abrir el puerto.', // 6e8b14e9
        'dbtd.fw.unknown': 'Ahora mismo no se pudo leer si el cortafuegos de CelikPanel deja entrar por el puerto 1924; la tarjeta lo lee de nuevo cuando se vuelve a abrir.', // 435a39e7
        'dbtd.fw.open': 'Abrir el puerto', // a4dac639
        'dbtd.fw.opening': 'Permitiendo el puerto 1924 en el cortafuegos…', // 9e11b1ee
        'dbtd.fw.openFailed': 'El cortafuegos no permitió el puerto 1924: {reason}', // 3389ce83
        'dbtd.check': 'Comprobar el puerto 1924 desde este navegador', // 281ff516
        'dbtd.checking': 'Comprobando el puerto 1924 desde este navegador…', // 301e2be0
        'dbtd.check.answers': 'El puerto 1924 responde desde este navegador.', // 95636be5
        'dbtd.check.noAnswer': 'Este navegador no puede llegar al puerto 1924, así que ahora no se abriría ninguna herramienta. La comprobación no puede distinguir entre dos causas: un cortafuegos delante del servidor (en el proveedor o en su propia red) cierra el puerto, y entonces el propietario del servidor permite allí TCP 1924; o este navegador aún no ha aceptado el certificado del panel para este puerto, y entonces abra una vez la dirección de las herramientas de abajo, acepte el certificado como hizo con el panel y compruébelo de nuevo.', // b22d670b
        'dbtd.check.opening': 'Se puede acceder a las herramientas de bases de datos unos minutos después de iniciarse el panel: el cortafuegos de CelikPanel permite entonces su puerto por sí solo. Nadie tiene que hacer nada; pulse de nuevo Abrir en unos minutos.', // e8735fff
        'dbtd.check.notLetIn': 'Aún no se puede acceder a las herramientas de bases de datos: el cortafuegos del servidor no deja entrar por su puerto. El administrador del servidor lo permite desde Problemas actuales.', // 4b2b0252
        'dbtd.check.certLink': 'Abrir {address} para aceptar su certificado', // e8884118
        'dbtd.off': 'Las herramientas de bases de datos solo se abren cuando el propio panel se sirve por HTTPS, y este panel funciona sin él. El propietario del servidor pone CELIKPANEL_TLS=1 en /etc/celikpanel/panel.env y reinicia el panel (sudo systemctl restart celikpanel-panel); entonces las herramientas se abren.', // 5d6c9076
        'dbtd.check.notHttps': 'Este navegador no pudo comprobar el puerto 1924 porque el panel no está abierto por HTTPS, así que no se sabe si responde.', // c4e58b7c
        'dbtd.check.blocked': 'Este navegador no permitió que la página comprobara el puerto 1924, así que no se sabe si responde. Abra una herramienta: si no se abre, permita TCP 1924 en el proveedor.', // 7d3b981a
    },
    domainOps: {
        'dhealth.title': 'Estado de este dominio', // 73f88be4
        'dhealth.checking': 'Leyendo las últimas comprobaciones…', // 892dc501
        'dhealth.unknown': 'No se pudieron leer las últimas comprobaciones, así que no se muestra el estado de este dominio. Esto no significa que esté bien. No se cambió nada.', // dae2b303
        'dhealth.allGood': 'Todo lo comprobado está bien.', // dd8b1c79
        'dhealth.note': 'Según las últimas comprobaciones del panel; al abrir esta página no se consulta nada.', // d5659ab7
        'dhealth.earlier': '(respuesta anterior, se está comprobando de nuevo)', // 081bda08
        'dhealth.unknownCode': 'Esta comprobación dio una respuesta que esta página no puede leer, así que no se muestra como correcta.', // 66eb5344
        'dhealth.site.up': 'El sitio web responde', // 1771f0d1
        'dhealth.site.down': 'El sitio web no respondió en la última comprobación: {reason}.', // d2d72d28
        'dhealth.site.checks_off': 'Las comprobaciones del sitio web están desactivadas, así que no se sabe si el sitio responde.', // be51eed4
        'dhealth.site.not_checked': 'El sitio web aún no se ha comprobado. La primera comprobación se hace en menos de cinco minutos.', // 2be484cb
        'dhealth.site.stale': 'El sitio web no se ha comprobado hace poco; puede que las comprobaciones del panel se hayan detenido. No se sabe si responde ahora.', // 56ea012c
        'dhealth.site.unreadable': 'No se pudo leer la última comprobación del sitio web.', // bba60174
        'dhealth.reason.timeout': 'sin respuesta en 10 segundos', // 35c8fd40
        'dhealth.reason.refused': 'el servidor web rechazó la conexión', // ea230495
        'dhealth.reason.tls': 'falló la conexión segura', // e73bb3df
        'dhealth.reason.closed': 'la conexión se cerró sin respuesta', // b2fabd19
        'dhealth.reason.http_5xx': 'el sitio respondió con un error del servidor', // 4e78314e
        'dhealth.reason.error': 'falló la solicitud', // 8b006e29
        'dhealth.certificate.valid': 'Certificado válido durante {days} {days|one=día|other=días} más', // ce959240
        'dhealth.certificate.none': 'Sin certificado: los visitantes ven una advertencia de seguridad.', // e1471738
        'dhealth.certificate.expired': 'El certificado ha caducado: los visitantes ven una advertencia de seguridad.', // 0e9b98c4
        'dhealth.certificate.expiring': 'El certificado caduca en {days} {days|one=día|other=días} y aún no se ha renovado.', // a2b71397
        'dhealth.certificate.served_invalid': 'El sitio usa un certificado que no es válido para su nombre.', // fc33f7e1
        'dhealth.certificate.unreadable': 'No se pudo leer la fecha de caducidad del certificado.', // 87edf2c1
        'dhealth.dns.here': 'El dominio apunta aquí', // ed215894
        'dhealth.dns.notHere': 'El dominio aún no apunta a este servidor. La tarjeta de arriba indica qué cambiar en su registrador.', // 05edf29f
        'dhealth.dns.unknown': 'Aún no se sabe adónde apunta el dominio. La tarjeta de arriba lo comprueba.', // bfcb7f37
        'dhealth.mail.complete': 'Envío y autenticación del correo completos', // 5e195bfe
        'dhealth.mail.auth_missing': 'Falta la autenticación del correo ({items}): el correo de este dominio puede acabar en spam.', // 50cb6518
        'dhealth.mail.auth_spreading': 'La autenticación del correo ({items}) está publicada y aún se está propagando en DNS. No hay que hacer nada.', // 35ce23aa
        'dhealth.mail.port25_blocked': 'Este servidor no puede enviar correo al exterior: el puerto 25 de salida está bloqueado.', // 59646aa6
        'dhealth.mail.listed': 'La dirección de este servidor está en una lista de bloqueo de spam ({items}): otros servidores de correo pueden rechazar su correo.', // 11225d60
        'dhealth.mail.listed_policy': 'La dirección de este servidor está en una lista de políticas ({items}) para direcciones que no deberían enviar correo directamente. No es una denuncia de spam, pero algunos servidores de correo pueden rechazar su correo.', // 6469526b
        'dhealth.mail.ptr_missing': 'La dirección de este servidor no tiene nombre inverso, así que otros servidores de correo pueden rechazar su correo.', // 5df126e6
        'dhealth.mail.ptr_refused': 'El nombre inverso de la dirección {items} de este servidor no es correcto, así que Gmail rechaza el correo enviado desde ella.', // 5c80b568
        'dhealth.mail.host_address_missing': 'El nombre del servidor de correo no lleva en DNS a su dirección {items}, así que Gmail rechaza el correo enviado desde ella.', // fc4635df
        'dhealth.mail.host_address_spreading': 'El registro DNS de la dirección {items} del servidor de correo está publicado y aún se está propagando. No hay que hacer nada.', // ba71644a
        'dhealth.mail.spf_ipv6': 'El registro SPF no permite todas las direcciones de este servidor: el correo de este dominio puede acabar en spam.', // 85b96a40
        'dhealth.mail.not_checked': 'El correo no se ha comprobado hace poco.', // 7f1abd56
        'dhealth.mail.unreadable': 'No se pudo leer la última comprobación del correo.', // c7e61447
        'dhealth.disk.within': 'Disco: {used} de {limit}', // 2da524bb
        'dhealth.disk.no_limit': 'Disco: {used}, sin límite', // 0bb24782
        'dhealth.disk.near': 'Disco al {percent} % ({used} de {limit}).', // 67be2b59
        'dhealth.disk.over': 'Disco lleno ({used} de {limit}): se detienen las subidas nuevas y las copias de seguridad manuales.', // 22e1e766
        'dhealth.disk.not_measured': 'El uso de disco aún no se ha medido.', // d1cbd14e
        'dhealth.disk.unreadable': 'No se pudo leer la medición del disco.', // e827ed96
        'dhealth.disk.makeRoom': 'Elimine lo que ya no necesite o consulte con {who} para obtener más espacio.', // dc1ca5b5
        'dhealth.disk.folder_missing_admin': 'No se puede medir por completo el uso de disco: falta en el servidor la carpeta de {items}, así que no se levanta la restricción por límite de disco. Reponga la carpeta desde una copia de seguridad o elimine ese sitio en el panel si ya no se usa; después decide la siguiente medición.', // c56d1cf3
        'dhealth.disk.access_too_large_admin': 'La carpeta temporal del acceso por línea de comandos de {items} contiene demasiados archivos para contarlos, así que las subidas están restringidas hasta que el propietario del sitio elimine lo que no haga falta allí; después decide la siguiente medición.', // d1b53807
        'dhealth.disk.access_too_large': 'La carpeta temporal del acceso por línea de comandos de {items} contiene demasiados archivos para contarlos, así que las subidas están restringidas hasta que usted elimine lo que no necesite allí; después decide la siguiente medición.', // 9d316511
        'dhealth.disk.access_too_large_nolimit_admin': 'El uso de disco, {used}, se cuenta solo en parte: la carpeta temporal del acceso por línea de comandos de {items} contiene demasiados archivos para contarlos. No hay límite de disco, así que no se restringe nada.', // 83b55d1e
        'dhealth.disk.folder_missing': 'No se puede medir por completo el uso de disco: falta en el servidor la carpeta de {items}, así que no se levanta la restricción por límite de disco; lo corrige su proveedor.', // 7613d68d
        'dhealth.backup.recent': 'Última copia de seguridad: hace {days} {days|one=día|other=días}', // daf7fc20
        'dhealth.backup.recentToday': 'Última copia de seguridad: hoy', // d8b6ebe4
        'dhealth.backup.recent_manual': 'Última copia de seguridad: hace {days} {days|one=día|other=días} (sin copias automáticas)', // e204a806
        'dhealth.backup.recent_manualToday': 'Última copia de seguridad: hoy (sin copias automáticas)', // 1feee163
        'dhealth.backup.schedule_failed': 'La última copia de seguridad automática falló.', // c6868de7
        'dhealth.backup.none': 'No se ha creado ninguna copia de seguridad.', // d32afb96
        'dhealth.backup.old': 'La última copia de seguridad tiene {days} {days|one=día|other=días}.', // c0b0a13f
        'dhealth.backup.old_no_schedule': 'La última copia de seguridad tiene {days} {days|one=día|other=días} y no hay ninguna automática configurada.', // 80d47934
        'dhealth.backup.first_pending': 'La primera copia de seguridad automática aún no se ha ejecutado.', // 1a0bf9b0
        'dhealth.backup.unreadable': 'No se pudieron leer los datos de las copias de seguridad.', // bef190b6
        'dhealth.fix.hosting.ssl': 'Abrir SSL/TLS', // c2ec553f
        'dhealth.fix.advanced.logs': 'Abrir los registros', // f0ff8968
        'dhealth.fix.advanced.backups': 'Abrir Copias de seguridad', // b0444890
        'dhealth.fix.mail': 'Abrir Correo', // 1f2cf15b
        'dhealth.fix.files': 'Abrir Archivos', // 6e60f9c4
        'dhealth.fix.page./monitoring': 'Abrir Supervisión', // 19ef7c4d
        'dhealth.fix.page./users': 'Cambiar el límite', // 84b8fc66
        'dhealth.contact.administrator': 'Póngase en contacto con el administrador para corregirlo.', // 457973f1
        'dhealth.contact.provider': 'Póngase en contacto con su proveedor para corregirlo.', // 2cc88307
        'dhealth.contact.owner': 'Pida al propietario de la cuenta que lo corrija.', // 84a16e12
        'dhealth.who.administrator': 'al administrador', // 3633d78a
        'dhealth.who.provider': 'su proveedor', // 11aefcc5
        'dhealth.who.owner': 'el propietario de la cuenta', // 844e326e
        'activity.title': 'Actividad', // 38da1505
        'activity.subtitle': 'Lo que se hizo en su cuenta, lo más reciente primero.', // b162cd6f
        'activity.subtitleReseller': 'Lo que se hizo en su cuenta y en las de sus clientes, lo más reciente primero.', // 79d2ccd2
        'activity.subtitleTeam': 'Lo que usted hizo, lo más reciente primero.', // 82ed6536
        'activity.checking': 'Leyendo la actividad…', // 307d84a6
        'activity.unknown': 'No se pudo leer la actividad, así que no se muestra. Esto no significa que no se hiciera nada. No se cambió nada.', // c4e4be87
        'activity.empty': 'Aún no se ha registrado nada.', // b59069c7
        'activity.incomplete': 'Algunas acciones recientes aún se están guardando y pueden faltar aquí durante un momento.', // 3c28e84a
        'activity.older': 'Mostrar anteriores', // ade7cb14
        'activity.olderFailed': 'No se pudo leer la actividad anterior. Inténtelo de nuevo.', // d1af8725
        'activity.end': 'Aquí empieza el registro.', // 6df37e89
        'activity.col.time': 'Cuándo', // cf9c7aa2
        'activity.col.who': 'Quién', // c17b94b8
        'activity.col.what': 'Qué', // f8cf83a7
        'activity.col.ip': 'Desde', // 21819769
        'activity.actor.you': 'Usted', // 08b04193
        'activity.actor.administrator': 'El administrador', // 4dddc394
        'activity.actor.provider': 'Su proveedor', // 0250475d
        'activity.actor.team_member': '{name} (miembro del equipo)', // 4c6b88b7
        'activity.actor.system': 'El panel', // 5326ad99
        'activity.actor.someone': 'Otra persona', // 3233cb04
        'activity.as': '{who}, como {name}', // b1377ae2
        'activity.generic': 'Una acción en el panel', // 63841eb9
        'activity.cardTitle': 'Actividad', // 38da1505
        'activity.cardText': 'Vea lo que se hizo en su cuenta, tanto usted como quien actuó en su nombre.', // e4000d48
        'activity.cardTextTeam': 'Vea lo que hizo en el panel.', // 8fa9dd67
        'activity.cardOpen': 'Abrir la actividad', // c3925bf4
        'activity.recentTitle': 'Actividad reciente', // 6cb44b56
        'activity.recentAll': 'Toda la actividad', // 29ebb2ef
    },
    mailBack: {
        'mback.open': 'Recuperar correo…', // fbd37336
        'mback.openHint': 'Muestra lo que está en una copia pero ya no en el buzón, y recupera lo que usted elija.', // a4a61422
        'mback.title': 'Recuperar correo', // 9501ab01
        'mback.back': 'Volver a las copias del correo', // c781c35b
        'mback.intro': 'Solo se recupera lo que falta, a la carpeta en la que estaba. No se cambia, sustituye ni elimina nada del buzón.', // 1e0d1c85
        'mback.mailbox': 'Buzón', // 0a461c04
        'mback.all': 'Todos los buzones de este dominio', // a3c338b2
        'mback.day': 'Copia del', // 38220e7d
        'mback.dayMessages': '{date} ({n} {n|one=mensaje|other=mensajes})', // cbb8acdc
        'mback.dayHint': 'Elija un día en el que el mensaje aún estuviera. Las copias se crean por la noche.', // 20f78abb
        'mback.dayAllHint': 'De cada buzón se usa su última copia hecha hasta ese momento.', // f07c8a47
        'mback.logged': 'Usted ve el remitente, el asunto y la fecha, no el texto. Cada consulta se anota en el registro de actividad.', // 3fe33e5d
        'mback.look': 'Mostrar lo que falta', // 441c2b21
        'mback.reading': 'Leyendo las copias…', // ab9fff63
        'mback.unread': 'No se pudieron leer las copias. No se cambió nada.', // 9da46a69
        'mback.none': 'Aún no hay ninguna copia', // ff4f591d
        'mback.noneHint': 'Los buzones se copian por sí solos cada noche. “Crear copia ahora”, en la página anterior, crea una copia de inmediato.', // 46b6a29c
        'mback.runningNow': 'Ahora mismo se está recuperando correo en este dominio', // 21df747c
        'mback.showProgress': 'Mostrar cómo avanza', // c2904af5
        'mback.following': 'Leyendo cómo avanza…', // 68d6db97
        'mback.followUnread': 'No se pudo leer cómo avanza. El trabajo continúa en el servidor.', // cf23cae6
        'mback.fetching': 'Obteniendo la copia', // 8f2a6df7
        'mback.comparing': 'Comparando la copia con el buzón', // f28ad5cd
        'mback.comparingOf': 'Mensajes revisados: {done} de {total}', // e89b2351
        'mback.now': 'ahora {address}', // e40780be
        'mback.stop': 'Detener', // cae7d57b
        'mback.stopFailed': 'No se detuvo.', // 9b5d2f75
        'mback.nothing': 'No falta ningún mensaje', // 147782ba
        'mback.nothingHint': 'Todos los mensajes de esta copia están ahora en el buzón. Si no ve alguno, busque en sus otras carpetas, como Papelera o Spam, o elija otro día.', // f7b12c42
        'mback.missing': 'Mensajes que faltan: {n}', // 1c18c53e
        'mback.copyOf': 'copia del {date}', // c3ca403c
        'mback.partNothing': 'No falta ningún mensaje', // 147782ba
        'mback.more': 'Falta más de lo que cabe en una lista: {n} {n|one=mensaje no está|other=mensajes no están} en ella. Recupere lo que aparece y después consulte de nuevo para ver el resto.', // 153a8b50
        'mback.partUnlisted': 'Faltan, pero no están en esta lista: {n}.', // 74327395
        'mback.everything': 'Elegir todo lo que falta', // f9e41e86
        'mback.inbox': 'Bandeja de entrada', // 94835ea2
        'mback.showFolder': 'Mostrar los mensajes de {folder}', // 35be4953
        'mback.chooseFolder': 'Elegir todos los mensajes de {folder}', // a43296f1
        'mback.chooseMessage': 'Elegir el mensaje “{subject}”', // 1bcdd39a
        'mback.noSubject': '(sin asunto)', // 14fee099
        'mback.noSender': '(sin remitente)', // 553ad1e7
        'mback.same': 'El mismo mensaje también está en “{folder}” de la copia. Si se elige en ambas, se recupera una sola vez.', // e12d666a
        'mback.messagesReading': 'Leyendo los mensajes…', // 8fa2fe26
        'mback.messagesUnread': 'No se pudieron leer los mensajes. No se cambió nada.', // 6149a4b9
        'mback.page': '{from} a {to} de {total}', // fc04cb93
        'mback.newer': 'Más recientes', // 718c4569
        'mback.older': 'Anteriores', // 03281c88
        'mback.chosen': 'Elegidos: {n}', // cf756e95
        'mback.chooseFirst': 'Marque lo que quiera recuperar.', // de9ae8bf
        'mback.put': 'Reponer', // 4a0ee41d
        'mback.putFailed': 'No se recuperó nada.', // 4b512f7f
        'mback.again': 'Elegir otra copia', // cd4f03b5
        'mback.putting': 'Reponiendo {done} de {total}', // b61ac248
        'mback.puttingWait': 'Puede salir de esta página; el trabajo continúa en el servidor, y esta página lo ofrece de nuevo cuando vuelva.', // 787f5d2f
        'mback.done': 'Listo: {n} {n|one=mensaje recuperado|other=mensajes recuperados}', // b545e750
        'mback.doneNone': 'Listo: no había nada que recuperar', // fb2ef3ff
        'mback.doneWhere': 'Están en las carpetas en las que estaban, con sus fechas. Un programa de correo los muestra la próxima vez que lea el buzón.', // 34f7aea8
        'mback.skipped': 'No se recuperaron por segunda vez, porque ya estaban en el buzón o se eligieron en dos carpetas: {n}.', // 3f3d986d
        'mback.ended': 'Recuperados: {n} de {total}', // 20db258c
        'mback.endedThen': 'Lo recuperado se queda. Consulte de nuevo: solo se muestra lo que aún falta, y nada se recupera dos veces.', // db65339e
        'mback.notReady': 'No se pueden mostrar los mensajes', // 9ac12cee
        'mback.detail': 'Detalle técnico', // d635f31f
        'mback.place': 'Dónde están las copias', // 27a54993
        'mback.place.here': 'Este servidor', // 524e9b69
        'mback.placeHint': 'Lo que le falta al buzón se obtiene primero de la ubicación remota; puede tardar un rato.', // 154226b2
        'mback.bringing': 'Se está obteniendo la copia de la ubicación remota', // f1c3d62e
        'mback.bringingOf': 'Obtenido: {done} de {total}', // 9ec7e0ce
        'mback.bringingBox': 'buzón {n} de {all}', // ef9d5ef2
        'mback.why.mailbox_full_all': 'Lo que falta es más de lo que admite el buzón.', // a30f651f
        'mback.next.mailbox_full_all': 'Aumente el tamaño del buzón en la pestaña Cuentas o elimine correo que ya no haga falta.', // dbda917d
        'mback.why.look_gone': 'La lista ya no se conserva: se descarta cuando nadie la mira durante 20 minutos, cuando usted consulta de nuevo el mismo dominio o cuando se reinicia el servicio propio del servidor.', // f672c6b1
        'mback.next.look_gone': 'Pulse “Elegir otra copia” y consulte de nuevo.', // 2fe34655
        'mback.why.no_copy': 'No hay ninguna copia de este buzón de ese día ni de antes.', // 2fbd4a88
        'mback.next.no_copy': 'Elija un día posterior.', // ef81a549
        'mback.why.copy_gone': 'Mientras tanto la copia se eliminó, porque las copias antiguas dejan sitio a las más recientes.', // 9023690e
        'mback.next.copy_gone': 'Elija otro día.', // 4bf8910f
        'mback.why.mailbox_full': 'Los mensajes elegidos necesitan {needed}, y al buzón le quedan {room} hasta su límite de tamaño. Se deja libre una pequeña parte para que siga llegando correo nuevo.', // 3b85855c
        'mback.next.mailbox_full': 'Elija menos mensajes, libere espacio en el buzón o aumente su tamaño en Cuentas.', // 66a972ca
        'mback.why.running': 'Ya se está recuperando correo en este buzón.', // 5bebe3e3
        'mback.next.running': 'Espere a que termine y después consulte de nuevo.', // fd289e37
        'mback.why.server_busy': 'El servidor ya trabaja con todos los buzones que puede atender a la vez.', // a6545c89
        'mback.next.server_busy': 'Inténtelo de nuevo en unos minutos. Si el dominio es muy grande, elija un buzón cada vez.', // c9135dab
        'mback.why.too_often': 'En el último cuarto de hora los buzones se compararon con sus copias muchas veces. Cada consulta lee buzones enteros.', // f7c8f91c
        'mback.next.too_often': 'Espere un cuarto de hora y después consulte de nuevo.', // b966e475
        'mback.why.mailbox_changed': 'El buzón se eliminó, o se eliminó y se creó de nuevo, después de compararlo. Su correo anterior no se pone en otro buzón.', // 50ea98e8
        'mback.next.mailbox_changed': 'Consulte de nuevo: se muestran las copias del buzón tal como es ahora.', // 83849997
        'mback.why.stopped': 'Lo detuvo una persona, o una consulta más reciente de usted sobre el mismo dominio.', // 4941c525
        'mback.next.stopped': 'No hay que hacer nada. Para seguir, consulte de nuevo.', // e99c29b8
        'mback.why.interrupted': 'Mientras tanto se reinició el servicio propio del servidor. Aquí no se sabe cuántos mensajes se habían recuperado hasta entonces.', // 173aaf49
        'mback.next.interrupted': 'Consulte de nuevo: solo se muestra lo que aún falta.', // b6285191
        'mback.why.put_failed': 'El servidor de correo no aceptó los mensajes.', // 31d2e5a6
        'mback.next.put_failed': 'Consulte de nuevo e inténtelo otra vez. Si vuelve a ocurrir, el administrador mira el detalle técnico.', // f22b7d5f
        'mback.why.back_unsupported': 'Para recuperar correo hace falta Dovecot 2.4, que este servidor no tiene. Aun así, las copias nocturnas se crean.', // 42200743
        'mback.next.back_unsupported': 'El administrador puede sacar un mensaje de las copias a mano; la guía explica cómo.', // 3b94353c
        'mback.why.store_unsupported': 'El programa que guarda el correo en este servidor no es uno en el que CelikPanel pueda recuperar correo.', // cd01a8d1
        'mback.next.store_unsupported': 'El administrador puede sacar un mensaje de las copias a mano; la guía explica cómo.', // 3b94353c
        'mback.why.disk_low': 'Quedarían menos de 2 GB libres en el disco que guarda el correo. Un disco lleno detendría el correo.', // ad9a0f6d
        'mback.next.disk_low': 'El administrador libera espacio en el disco; después se puede intentar de nuevo.', // 9719690d
        'mback.why.files_low': 'Al disco que guarda el correo casi no le quedan números de archivo (inodos), así que apenas cabe algún archivo nuevo.', // ef5092c5
        'mback.next.files_low': 'El administrador elimina carpetas con muchísimos archivos pequeños que ya no hagan falta; después se puede intentar de nuevo.', // ffc97426
        'mback.why.mailbox_busy': 'El buzón no dejó de cambiar en todo el tiempo, por ejemplo porque se está copiando correo en él.', // d2199680
        'mback.next.mailbox_busy': 'Inténtelo de nuevo cuando deje de cambiar.', // ba18cfd3
        'mback.why.time_limit': 'Tardó más de lo permitido y se terminó.', // cb4c914c
        'mback.next.time_limit': 'Consulte de nuevo; en lugar de un dominio entero, elija un buzón cada vez.', // 5631b319
        'mback.why.other_mailbox': 'Las copias guardadas con el número de este buzón pertenecen a otro buzón, así que no se muestran.', // d782af6f
        'mback.next.other_mailbox': 'El administrador traslada a otro lugar la carpeta que se indica en el detalle técnico.', // 209294e6
        'mback.why.folder_missing': 'La carpeta del buzón no está en el disco.', // a7666929
        'mback.next.folder_missing': 'El administrador comprueba qué ocurrió con la carpeta.', // 7cd36050
        'mback.why.copy_failed': 'No se pudo leer la copia o el buzón.', // 2bda7f23
        'mback.next.copy_failed': 'Inténtelo de nuevo. Si vuelve a ocurrir, el administrador mira el detalle técnico.', // 2f8997c8
        'err.MAIL_BACK_NO_MAILBOX': 'Este dominio ya no tiene ese buzón. Abra de nuevo la página.', // 96962da8
        'err.MAIL_BACK_TOO_MANY_MAILBOXES': 'Este dominio tiene más de {most} buzones, el máximo que se compara a la vez. Elija un solo buzón.', // 74256dee
        'err.MAIL_BACK_MAILBOX_CHANGED': 'El buzón {address} se eliminó o se creó de nuevo después de la comparación, así que no se recuperó nada. Consulte de nuevo.', // 0cc3035a
    },
    mailConfig: {
        'mcfg.auto.title': 'Los programas de correo se configuran solos', // 3a2f285b
        'mcfg.auto.on': 'Thunderbird, Outlook y la mayoría de las aplicaciones de correo para teléfonos se configuran por sí solos: la persona escribe solo la dirección y la contraseña. Los ajustes de abajo son la alternativa.', // 42817c2d
        'mcfg.auto.off': 'Los programas de correo aún no se configuran por sí solos en este dominio; hay que introducir a mano los ajustes de abajo.', // fea8a82c
        'mcfg.auto.partial': 'Los programas de correo se configuran por sí solos solo en parte. Lo que falta:', // 37780f1e
        'mcfg.auto.unknown': 'Ahora mismo no se pudo comprobar si los programas de correo se configuran por sí solos.', // 72f3ecb6
        'mcfg.auto.notServed': 'El servidor web de este servidor aún no responde por {names} para este dominio.', // 23890a04
        'mcfg.auto.notSecure': '{names} responden solo por HTTP sin cifrar: el certificado del sitio web no los incluye, así que Outlook no los usa. Cuando los nombres apunten a este servidor, solicite de nuevo el certificado en la página SSL/TLS y se añadirán.', // 0a8d5418
        'mcfg.auto.secureUnknown': 'Ahora mismo no se pudo comprobar si {names} responden por HTTPS.', // 8da09283
        'mcfg.auto.recordsMissing': 'Faltan en la zona de este dominio los registros DNS {names}.', // eb13cbe3
        'mcfg.auto.recordDifferent': '{name} ya tiene otro registro DNS. CelikPanel no lo sustituye; para que los programas de correo lo usen, cámbielo en DNS a un registro {type} para {content}.', // 622773b9
        'mcfg.auto.recordsElsewhere': 'El DNS de este dominio se lleva en otro lugar. Añada allí estos registros:', // 014a4ad9
        'mcfg.auto.fix': 'Configurar ahora', // 1bce9df9
        'mcfg.auto.fixReadOnly': 'Su proveedor puede configurarlo.', // f0e63814
        'mcfg.auto.confirm': 'CelikPanel escribe de nuevo el archivo del servidor web de este dominio con las respuestas para los programas de correo y añade los registros DNS que faltan ({names}). Los registros existentes nunca se sustituyen.', // d1c19681
        'mcfg.auto.progress': 'Configurando los programas de correo', // a6f90719
        'mcfg.auto.done': 'Los programas de correo ya pueden configurarse por sí solos en este dominio.', // 4627aa94
        'mcfg.auto.doneDnsElsewhere': 'El servidor web ya responde. Añada los registros DNS en la empresa que lleva el DNS de este dominio.', // 217f6d0e
        'mcfg.auto.doneDifferent': 'El servidor web ya responde. {names} tienen otros registros, que se conservaron; cámbielos en DNS para terminar.', // cbc4e82b
        'mcfg.auto.siteKept': 'El propietario del servidor modificó el archivo del servidor web del sitio, así que CelikPanel lo conservó y no añadió las respuestas. No se cambió nada. El propietario decide en la página Archivo de configuración del sitio.', // f755f774
        'mcfg.auto.failed': 'La configuración de los programas de correo no terminó: {reason}', // 3fb29f82
        'mcfg.auto.reason.subdomain': 'Los programas de correo solo se configuran por sí solos en un dominio principal; en este subdominio se usan los ajustes de abajo.', // b1a77156
        'mcfg.auto.reason.mail_not_here': 'El correo de este dominio no está en este servidor, así que este servidor no responde a los programas de correo por él.', // f96477be
        'mcfg.auto.reason.name_taken': 'Un sitio web o una dirección de este servidor usa {names}, así que CelikPanel no responde ahí a los programas de correo.', // f59e493a
        'mcfg.auto.reason.no_site': 'Este dominio no tiene sitio web en este servidor; las respuestas para los programas de correo están en el archivo del servidor web del sitio. Añada alojamiento al dominio para activarlas.', // 3e8fdc28
        'mcfg.auto.reason.mail_host_unknown': 'El nombre de correo del servidor aún no está establecido. El administrador lo establece al instalar el correo en Componentes.', // b28de76a
        'mcfg.auto.reason.mail_host_unknownCustomer': 'El nombre de correo del servidor aún no está establecido. Consulte a su proveedor.', // 5844600f
        'mcfg.auto.reason.suspended': 'La cuenta de alojamiento está suspendida, así que su servidor web no responde a nada más.', // 2596f864
        'mcfg.auto.reason.unknown': 'Ahora mismo no se pudo leer si los programas de correo pueden configurarse por sí solos.', // 9b7f84ea
        'opstep.mailAutoconfig.check': 'Comprobando que el correo del dominio esté en este servidor', // 492dab5e
        'opstep.mailAutoconfig.site': 'Escribiendo el archivo del servidor web con las respuestas', // 0d2a0fa9
        'opstep.mailAutoconfig.dns': 'Añadiendo los registros DNS que faltan', // e88e0164
        'mcfg.relay.title': 'Enviar a través de otro servidor (smarthost)', // 970c1f00
        'mcfg.relay.desc': 'Todos los mensajes que este servidor envía a otros servidores salen por un único servidor de retransmisión que usted elige, con su nombre de usuario y su contraseña, a través de una conexión cifrada. Postfix sigue enviando así aunque el panel esté detenido. Esto vale para todo el servidor; no se ofrece un servidor de retransmisión para un solo dominio.', // d3c44822
        'mcfg.relay.reading': 'Leyendo los ajustes de retransmisión…', // a91f7088
        'mcfg.relay.readFailed': 'No se pudieron leer los ajustes de retransmisión.', // 8936ebc9
        'mcfg.relay.state.off': 'El correo va directamente a los demás servidores.', // 96268638
        'mcfg.relay.state.on': 'El correo para otros servidores sale a través de {relay}.', // a07ddffd
        'mcfg.relay.state.unknown': 'Ahora mismo no se pudieron leer los ajustes de correo del servidor; abajo se muestra lo que está guardado.', // aa89d273
        'mcfg.relay.state.noPostfix': 'Postfix no está instalado en este servidor, así que no hay nada que enviar por un servidor de retransmisión.', // 200c56d7
        'mcfg.relay.state.owner': 'El propio propietario del servidor estableció en Postfix un servidor de retransmisión. CelikPanel lo conserva y no cambia nada. {detail}', // 376915d3
        'mcfg.relay.state.edited': 'Los ajustes de retransmisión de CelikPanel se modificaron en el servidor. CelikPanel los conserva y no cambia nada. {detail}', // 474d5546
        'mcfg.relay.state.partial': 'Un cambio anterior de la retransmisión se quedó a medias. Para terminarlo, guarde de nuevo o desactive la retransmisión.', // 49438062
        'mcfg.relay.state.pending': 'El servidor de retransmisión está guardado, pero el servidor aún no lo ha aplicado. {detail}', // 9df48908
        'mcfg.relay.state.sasl': 'Postfix aún no puede iniciar sesión en otro servidor: faltan sus módulos de inicio de sesión. El administrador ejecuta `sudo apt install libsasl2-modules` (Debian, Ubuntu) o `sudo pacman -S libsasl` (Arch) en el servidor y después guarda de nuevo.', // 87675e55
        'mcfg.relay.state.lost': 'El servidor no respondió a la última vez que se guardó; no se sabe si aplicó el cambio. Lea de nuevo el estado antes de volver a guardar.', // e42a9e4e
        'mcfg.relay.enabled': 'Enviar el correo saliente por este servidor de retransmisión', // 22b290ff
        'mcfg.relay.host': 'Servidor de retransmisión', // a9a99973
        'mcfg.relay.port': 'Puerto', // 72e9a59f
        'mcfg.relay.port587': '587 (STARTTLS)', // 0cb7fa1d
        'mcfg.relay.port465': '465 (TLS)', // bfb4eb31
        'mcfg.relay.port2525': '2525 (STARTTLS)', // 85848a4c
        'mcfg.relay.port25': '25 (STARTTLS)', // 9197f0c9
        'mcfg.relay.username': 'Nombre de usuario', // b82e11da
        'mcfg.relay.password': 'Contraseña', // e7cf3ef4
        'mcfg.relay.passwordKept': 'Guardada. Déjela vacía para conservarla.', // 6849f318
        'mcfg.relay.passwordNew': 'Hace falta para un servidor de retransmisión o un nombre de usuario nuevos. Se guarda cifrada y no se vuelve a mostrar.', // 323d2832
        'mcfg.relay.limitsNote': 'Los límites de correo saliente siguen contando: se comprueban cuando un buzón envía, antes de que el mensaje salga por el servidor de retransmisión.', // d3a521dd
        'mcfg.relay.test': 'Probar la conexión', // a7d3d357
        'mcfg.relay.testing': 'Probando…', // 407b7a04
        'mcfg.relay.testHint': 'Prueba los valores escritos arriba: contacta con el servidor de retransmisión, establece el cifrado e inicia y cierra sesión. No se guarda nada ni se envía ningún mensaje.', // 91b68f04
        'mcfg.relay.testOk': 'Se inició sesión en {relay} y se cerró de nuevo. No se envió ningún mensaje.', // 5ca50927
        'mcfg.relay.testVerified': 'El certificado del servidor de retransmisión es válido para su nombre.', // d10bad55
        'mcfg.relay.testUnverified': 'No se pudo demostrar que el certificado del servidor de retransmisión corresponda a su nombre. Aun así, la conexión está cifrada, y así la usará Postfix.', // 9e00cd2e
        'mcfg.relay.testUnsaved': 'Estos valores aún no están guardados: pulse Guardar para usarlos.', // 32386a70
        'mcfg.relay.fail.connect': 'No se pudo llegar a {relay}. Compruebe el nombre del servidor y el puerto, y que este servidor pueda conectarse al exterior por ese puerto.', // cc19e433
        'mcfg.relay.fail.greeting': 'Se llegó a {relay}, pero no respondió como un servidor de correo. Compruebe el puerto.', // dfa9f772
        'mcfg.relay.fail.tls': 'No se pudo establecer una conexión cifrada con {relay}. Compruebe el puerto: 587 y 2525 usan STARTTLS, 465 usa TLS. Postfix solo envía cifrado a un servidor de retransmisión.', // 58c40a52
        'mcfg.relay.fail.auth': 'Se llegó a {relay} por una conexión cifrada, pero falló el inicio de sesión: no se aceptó el nombre de usuario o la contraseña.', // fa8b35e9
        'mcfg.relay.testDetail': 'Detalle técnico: {detail}', // 7b0efc11
        'mcfg.relay.testUnknown': 'La prueba no respondió, así que no se sabe si se puede llegar al servidor de retransmisión. No se guardó nada.', // e6ae9bb8
        'mcfg.relay.missing': 'Introduzca el servidor de retransmisión y el nombre de usuario.', // 209f80ee
        'mcfg.relay.save': 'Guardar', // 1509f561
        'mcfg.relay.confirmOn': 'Todos los mensajes para otros servidores saldrán a través de {relay}. CelikPanel escribe las líneas de retransmisión de Postfix y un archivo de inicio de sesión legible solo para root; Postfix los conserva aunque el panel esté detenido.', // 4180f697
        'mcfg.relay.confirmOff': 'El correo va de nuevo directamente a los demás servidores. CelikPanel quita del servidor sus líneas de retransmisión y el archivo de inicio de sesión, y olvida la contraseña guardada.', // d2793f4d
        'mcfg.relay.progress': 'Guardando la retransmisión', // ddb32926
        'mcfg.relay.done': 'El correo sale ahora a través de {relay}.', // a1316c16
        'mcfg.relay.doneOff': 'La retransmisión está desactivada; el correo va directamente a los demás servidores.', // 6dee0825
        'mcfg.relay.invalid': 'Compruebe la dirección del servidor de retransmisión, el puerto, el nombre de usuario y la contraseña: {detail}', // 545a5532
        'mcfg.relay.passwordRequired': 'Introduzca la contraseña del servidor de retransmisión: no hay ninguna guardada para este servidor y este nombre de usuario.', // 93de3a3e
        'mcfg.relay.busy': 'Hay otro cambio de correo en curso en el servidor. No se cambió nada; inténtelo de nuevo en un momento.', // 7ae2836e
        'mcfg.relay.failed': 'La retransmisión no se aplicó: {detail}', // ba10a5f3
        'opstep.mailRelay.check': 'Comprobando los ajustes de retransmisión', // f20994d0
        'opstep.mailRelay.save': 'Guardando los ajustes', // b8ed56d2
        'opstep.mailRelay.apply': 'Escribiendo los ajustes de retransmisión de Postfix y recargándolo', // 63d7c73f
        'mcfg.opts.title': 'Otros ajustes del servidor de correo', // ddb32f65
        'mcfg.opts.reading': 'Leyendo los ajustes del servidor de correo…', // 164df431
        'mcfg.opts.readFailed': 'No se pudieron leer los ajustes del servidor de correo.', // 5b2cefc3
        'mcfg.opts.unknown': 'Ahora mismo no se pudieron leer los ajustes de correo del servidor; abajo se muestra lo que está guardado.', // aa89d273
        'mcfg.sub.title': 'Subdirecciones de correo (usuario+etiqueta@)', // 258f0e8e
        'mcfg.sub.desc': 'El correo para info+shop@example.com se entrega en la bandeja de entrada de info@example.com, así que una persona puede dar a una tienda una dirección con etiqueta y después ver o filtrar quién la usó. No cambia nada más.', // 5c8fe394
        'mcfg.sub.enabled': 'Entregar las direcciones usuario+etiqueta@ en el buzón del usuario', // f2ef2f1d
        'mcfg.sub.on': 'Las subdirecciones de correo están activadas: usuario+etiqueta@ llega a usuario@.', // de8ad6ab
        'mcfg.sub.off': 'Las subdirecciones de correo están desactivadas: el correo para usuario+etiqueta@ se rechaza como dirección desconocida.', // 496544ba
        'mcfg.sub.owner': 'El propio propietario del servidor estableció recipient_delimiter en Postfix. CelikPanel lo conserva y no cambia nada. {detail}', // 4151bc47
        'mcfg.sub.ownerOn': 'Las subdirecciones de correo están activadas, establecidas fuera de CelikPanel (Debian y Ubuntu lo hacen de forma predeterminada): usuario+etiqueta@ llega a usuario@. CelikPanel conserva esa línea. {detail}', // 71d6c33d
        'mcfg.sub.edited': 'La línea recipient_delimiter de CelikPanel se modificó en el servidor. CelikPanel la conserva y no cambia nada. {detail}', // b296e0da
        'mcfg.sub.dovecot': 'Dovecot no separa el + de las direcciones, así que el correo que Dovecot entrega a usuario+etiqueta@ se devolvería. CelikPanel nunca cambia el ajuste propio de Dovecot; el administrador pone recipient_delimiter = + en Dovecot y después activa esto de nuevo. {detail}', // 0ebe25e8
        'mcfg.sub.partial': 'Un cambio anterior se quedó a medias. Guarde de nuevo para terminarlo.', // 50f0de27
        'mcfg.sub.save': 'Guardar', // 1509f561
        'mcfg.sub.confirmOn': 'Postfix entrega usuario+etiqueta@ en usuario@ en todos los dominios de este servidor (recipient_delimiter = +).', // 036d4397
        'mcfg.sub.confirmOff': 'El correo para usuario+etiqueta@ se rechaza de nuevo como dirección desconocida. CelikPanel quita su línea recipient_delimiter.', // ec4f7749
        'mcfg.sub.progress': 'Guardando las subdirecciones de correo', // a74bddf7
        'mcfg.sub.doneOn': 'Las subdirecciones de correo están activadas.', // 42bceafe
        'mcfg.sub.doneOff': 'Las subdirecciones de correo están desactivadas.', // b5e8ba54
        'mcfg.sender.title': 'Remitentes permitidos y bloqueados', // f9febf3d
        'mcfg.sender.desc': 'Este servidor rechaza, en todos los dominios, el correo de una dirección o un dominio bloqueados (y de sus subdominios). Una entrada permitida es una excepción a un bloqueo, por ejemplo una dirección de un dominio bloqueado. Las comprobaciones de spam se siguen haciendo con los remitentes permitidos. Esta lista vale para todo el servidor; no se ofrece una lista para un solo dominio.', // 3fefcec6
        'mcfg.sender.value': 'Dirección o dominio', // 73e51415
        'mcfg.sender.action': 'Qué ocurre', // 70fbb54b
        'mcfg.sender.block': 'Bloquear', // 211d0bb8
        'mcfg.sender.allow': 'Permitir (excepción)', // adb36997
        'mcfg.sender.add': 'Añadir', // 9fd728c6
        'mcfg.sender.remove': 'Quitar {value}', // 4bd5a2cd
        'mcfg.sender.empty': 'No hay remitentes permitidos ni bloqueados.', // 247d6a38
        'mcfg.sender.blocked': 'Bloqueado', // 18f2a094
        'mcfg.sender.allowed': 'Permitida', // 1bb201d1
        'mcfg.sender.on': 'La lista está en vigor en el servidor.', // 13f14edd
        'mcfg.sender.notApplied': 'La lista está guardada, pero el servidor no la aplicó: {detail}', // 39a7bd5d
        'mcfg.sender.edited': 'El mapa de remitentes de CelikPanel se modificó en el servidor. CelikPanel lo conserva y no cambia nada. {detail}', // 73c78eb0
        'mcfg.sender.owner': 'Las comprobaciones de remitentes de Postfix están escritas de una forma que CelikPanel no puede cambiar con seguridad. CelikPanel las conserva y no cambia nada. {detail}', // 6a07d069
        'mcfg.sender.confirmAdd': '{value} se añade a la lista ({action}). La lista entera se escribe en Postfix.', // a02d024e
        'mcfg.sender.confirmRemove': '{value} se quita de la lista. Cuando la lista queda vacía, CelikPanel quita su mapa y su línea de Postfix.', // 82d4e7c1
        'mcfg.sender.progress': 'Guardando la lista de remitentes', // 6bc39672
        'mcfg.sender.done': 'La lista de remitentes está en vigor.', // 081e1f2c
        'mcfg.sender.invalid': 'Revise la entrada: {detail}', // f883fbe6
        'mcfg.sender.exists': 'Ese remitente ya está en la lista. No se cambió nada.', // 51ed8f04
        'mcfg.sender.full': 'La lista está llena. Quite antes alguna entrada.', // da27397d
        'mcfg.settings.lost': 'El servidor no respondió; no se sabe si aplicó el cambio. Lea de nuevo el estado antes de volver a guardar.', // 8259213c
        'mcfg.settings.busy': 'Hay otro cambio de correo en curso en el servidor. No se cambió nada; inténtelo de nuevo en un momento.', // 7ae2836e
        'mcfg.settings.failed': 'El servidor no aplicó el cambio: {detail}', // dfb0e30f
        'opstep.mailSubaddressing.check': 'Comprobando el ajuste', // 4038f37f
        'opstep.mailSubaddressing.save': 'Guardando el ajuste', // 0f8b6ab8
        'opstep.mailSubaddressing.apply': 'Escribiendo el ajuste de Postfix y recargándolo', // 9eb1f279
        'opstep.mailSender.check': 'Comprobando la entrada', // 804042a1
        'opstep.mailSender.save': 'Guardando la lista', // 615a8ade
        'opstep.mailSender.apply': 'Escribiendo el mapa de remitentes de Postfix y recargándolo', // 9099a430
        'msearch.title': 'Buscar dentro de los mensajes', // 2ca229ff
        'msearch.desc': 'El servidor de correo mantiene un índice del texto de todos los mensajes, así que una búsqueda en un buzón grande responde de inmediato en cualquier programa de correo y en el correo web. El índice suele ocupar en el disco alrededor de una quinta parte del tamaño del texto del correo; un correo formado por palabras al azar puede ocupar varias veces su propio tamaño. No cuenta para el límite de tamaño del buzón, y los archivos adjuntos no se leen. Si el disco que guarda el correo está a punto de llenarse (quedan 2 GB), CelikPanel desactiva la búsqueda y conserva los archivos del índice.', // 6c6b4842
        'msearch.reading': 'Leyendo los ajustes de búsqueda…', // 091b0082
        'msearch.readFailed': 'No se pudieron leer los ajustes de búsqueda.', // 6232c40f
        'msearch.turnOn': 'Activar', // 5a1f096a
        'msearch.turnOff': 'Desactivar', // 06f0e210
        'msearch.stop': 'Detener', // cae7d57b
        'msearch.continue': 'Continuar', // 31fbef16
        'msearch.confirmOn': 'CelikPanel escribe primero los ajustes de búsqueda del servidor de correo en su forma desactivada y después instala el paquete del índice si falta. Al instalarlo puede reiniciarse el servidor de correo: los programas de correo se desconectan un momento y se conectan de nuevo por sí solos. Después se indexa en segundo plano el correo de los buzones, un buzón cada vez y con la prioridad más baja; mientras tanto, las búsquedas funcionan como antes, y la búsqueda se activa por sí sola cuando todos los buzones están listos. Lo que cambia en las búsquedas: se encuentran palabras enteras y sus comienzos, y también otras formas de una palabra (pago también encuentra pagos); ya no se encuentra un fragmento del centro de una palabra, como una parte de un número de pedido.', // 9d7741ba
        'msearch.confirmOff': 'Las búsquedas volverán a leer los propios mensajes, lo que es lento en buzones grandes, y se encuentra de nuevo un fragmento del centro de una palabra. Se eliminan los archivos del índice de todos los buzones; no se toca ningún mensaje. El paquete sigue instalado.', // c8aaee73
        'msearch.progressOn': 'Activando la búsqueda dentro de los mensajes', // 9841c1f8
        'msearch.progressOff': 'Desactivando la búsqueda dentro de los mensajes', // 3e5381fe
        'msearch.doneOn': 'Los buzones se están preparando en segundo plano. Las búsquedas funcionan como antes hasta que esté lista, y se activa por sí sola; esta página muestra cómo avanza.', // 1c43acb1
        'msearch.doneOff': 'La búsqueda dentro de los mensajes está desactivada. Los archivos del índice se están eliminando en segundo plano.', // e6c0e1e4
        'msearch.state.unknown': 'Ahora mismo no se pudieron leer los ajustes de búsqueda del servidor. Se muestra lo que guardó CelikPanel; la página los lee de nuevo por sí sola. No hay que hacer nada.', // 1a24faa7
        'msearch.state.off': 'La búsqueda dentro de los mensajes está desactivada: las búsquedas leen los propios mensajes, lo que es lento en buzones grandes. Usted, el administrador, puede pulsar Activar: primero se preparan los buzones y después se activa por sí sola.', // 017c0baf
        'msearch.state.on': 'La búsqueda dentro de los mensajes está activada. El correo que entrega el servidor de correo se indexa en su primera búsqueda; todos los buzones se revisan de nuevo una vez al día y después de cada copia de correo. Si una búsqueda tiene que esperar más de dos minutos al índice de un buzón (por ejemplo, justo después de una copia grande), falla en el programa de correo mientras continúa la indexación: no hay que hacer nada, inténtelo de nuevo un poco más tarde.', // 9da322bc
        'msearch.state.preparing': 'En preparación: {done} / {total} buzones. Las búsquedas funcionan como antes (leen los mensajes) hasta que esté lista; se activa por sí sola cuando todos los buzones estén hechos. No hay que hacer nada.', // 7911a385
        'msearch.state.preparingNow': 'En preparación: {done} / {total} buzones; ahora: {current}. Las búsquedas funcionan como antes (leen los mensajes) hasta que esté lista; se activa por sí sola cuando todos los buzones estén hechos. No hay que hacer nada.', // 8fdd264f
        'msearch.state.looking': 'La búsqueda dentro de los mensajes está activada. Se está indexando el correo nuevo: {done} / {total} buzones revisados. No hay que hacer nada.', // 07859503
        'msearch.state.stopped': 'La preparación espera porque se pulsó Detener: {done} / {total} buzones están hechos y así se quedan. Las búsquedas funcionan como antes. Usted, el administrador, pulsa Continuar para seguir desde ahí.', // e02eb18f
        'msearch.state.stoppedOn': 'La búsqueda dentro de los mensajes está activada; la indexación del correo nuevo espera porque se pulsó Detener ({done} / {total} buzones revisados). El correo nuevo se sigue indexando en su primera búsqueda. Usted, el administrador, pulsa Continuar para seguir.', // 248d3094
        'msearch.state.disk': 'El disco que guarda el correo está casi lleno ({free} GB libres; el índice necesita al menos 2 GB libres), así que la búsqueda dentro de los mensajes se desactivó y la indexación se detuvo; los archivos del índice se conservan. El correo en sí no se ve afectado: los mensajes llegan y se leen como antes, y las búsquedas leen los mensajes. Usted, el administrador, libera espacio en ese disco y después pulsa Continuar; no se activa por sí sola.', // a977277e
        'msearch.state.notManaged': 'La indexación espera porque los ajustes de búsqueda del servidor de correo ya no son los de CelikPanel (se cambiaron o se quitaron en el servidor). El correo funciona como antes. Usted, el administrador, pulsa Desactivar y después Activar, para que CelikPanel los escriba de nuevo.', // a287307e
        'msearch.state.notSwitched': 'Todos los buzones se prepararon, pero no se pudo activar la búsqueda: {detail} Los ajustes siguen desactivados y el correo funciona como antes. El administrador del servidor lee el registro del servidor de correo; después usted pulsa Continuar para intentarlo de nuevo.', // c06f3036
        'msearch.state.held': 'La indexación espera: {done} / {total} buzones están hechos. {detail} El correo funciona como antes. Usted, el administrador, pulsa Continuar para seguir.', // c84420de
        'msearch.state.wishOn': 'En CelikPanel está activada, pero los ajustes del servidor de correo no indican lo mismo. {detail} El correo funciona como antes. Usted, el administrador, pulsa Desactivar y después Activar, para que CelikPanel los escriba de nuevo.', // 5d4b6a5c
        'msearch.state.outside': 'El servidor de correo ya busca en un índice con ajustes que no escribió CelikPanel. {detail} El correo funciona. Si quiere los límites de CelikPanel, pulse Activar: CelikPanel escribe sus ajustes después de esos y prepara antes los buzones.', // 0b41eed6
        'msearch.state.removing': 'La búsqueda dentro de los mensajes está desactivada. Se están eliminando los archivos del índice: {done} / {total} buzones. No se toca ningún mensaje. No hay que hacer nada.', // 48aedc8f
        'msearch.state.removeHeld': 'La eliminación de los archivos del índice espera: {done} / {total} buzones están hechos. Usted, el administrador, pulsa Continuar para seguir.', // 182e3c0a
        'msearch.state.failed': 'En esta pasada no se pudieron indexar {failed} buzones: {detail} Los demás buzones no se ven afectados. Hasta que se active la búsqueda, las búsquedas en estos buzones leen los mensajes como antes; una vez activada, una búsqueda en uno de ellos puede fallarle a su propio usuario mientras el servidor de correo indexa ese buzón; intentarlo de nuevo un poco más tarde funciona. La próxima revisión diaria los intenta de nuevo; si el número no baja, el administrador del servidor lee el registro del servidor de correo.', // 429bb074
        'msearch.state.askedAgain': 'El servidor no respondió sobre el buzón que se está indexando; se le consulta de nuevo en un minuto. No hay que hacer nada.', // 013463f0
        'msearch.hold.unchanged': 'No cambió nada: el estado ya había cambiado mientras tanto. La página muestra el estado actual.', // 6efefe7b
        'msearch.hold.stopUnknown': 'La pasada está en espera, pero el servidor no respondió a la orden de detener; CelikPanel la envía de nuevo en menos de un minuto. No hay que hacer nada.', // ff2a3deb
        'msearch.code.noMailStore': 'Este servidor no tiene buzones que gestione CelikPanel, así que no hay nada que indexar. Usted, el administrador, instala antes el servidor de correo en Componentes.', // c0c4337b
        'msearch.code.oldMailStore': 'El servidor de correo de este servidor ({store}) no puede mantener este índice; Dovecot 2.4 sí. Las búsquedas leen los mensajes, lo que es lento en buzones grandes; el correo funciona. No hay que hacer nada; el índice es posible en un sistema con Dovecot 2.4.', // 937aef10
        'msearch.code.noPackage': 'Las fuentes de paquetes de este sistema no ofrecen ningún paquete para el índice de búsqueda, así que no se cambió nada y el correo funciona como antes. En Ubuntu, el paquete está en la parte "universe" de las fuentes: el administrador del servidor activa esa parte (sudo add-apt-repository universe); después usted pulsa de nuevo Activar.', // 3b3dbae3
        'msearch.code.updateFirst': 'El paquete del índice de búsqueda se ofrece en una versión distinta de la del servidor de correo, e instalarlo cambiaría también el servidor de correo, así que no se cambió nada. Usted, el administrador, instala antes las actualizaciones pendientes del servidor (Actualizaciones del sistema) y después pulsa de nuevo Activar.', // d2eb2548
        'msearch.code.edited': 'El archivo de ajustes de búsqueda se modificó en el servidor, así que CelikPanel lo conserva y no cambia nada. {detail}', // 57ca3bd9
        'msearch.code.busy': 'Hay otro cambio de correo en curso en el servidor, así que no se cambió nada. Usted, el administrador, pulsa de nuevo el botón en un momento.', // 56feda07
        'msearch.code.installFailed': 'No se pudo instalar el paquete del índice de búsqueda, así que no se cambió nada más y el correo funciona como antes. Usted, el administrador, pulsa Activar para intentarlo de nuevo; si vuelve a fallar, revise el gestor de paquetes en la página Actualizaciones del sistema. Detalle: {detail}', // 88e974c5
        'msearch.code.refused': 'El servidor de correo rechazó los ajustes de búsqueda, así que se repuso el archivo anterior y el correo funciona como antes. El administrador del servidor revisa la versión del servidor de correo (puede que una más reciente no conozca un ajuste) y su registro; después usted pulsa de nuevo el botón. Detalle: {detail}', // 7fdc83d4
        'msearch.code.reload': 'Los ajustes de búsqueda se escribieron y se comprobaron, pero el servidor de correo aún no los ha aplicado. El administrador del servidor lo recarga y lee su registro; después la página muestra el resultado por sí sola. Detalle: {detail}', // 9c72ca25
        'msearch.code.storeStopped': 'El paquete del índice de búsqueda se instaló, pero ahora el servidor de correo no está en ejecución; el correo no se entrega en los buzones hasta que lo esté. El administrador del servidor lo inicia y lee su registro; después usted pulsa de nuevo Activar. Detalle: {detail}', // f863b3a2
        'msearch.code.storeCheckFailed': 'El paquete del índice de búsqueda se instaló, pero ahora falla la comprobación que el propio servidor de correo hace de sus ajustes, así que puede que no esté en ejecución; el correo no se entrega en los buzones hasta que lo esté. El administrador del servidor ejecuta la comprobación de configuración del servidor de correo (sudo doveconf -n), corrige lo que indique e inicia el servidor de correo (sudo systemctl start dovecot); después usted pulsa de nuevo Activar. Detalle: {detail}', // 9dbc1bef
        'msearch.code.diskLow': 'El disco que guarda el correo está casi lleno ({free} GB libres; el índice necesita al menos 2 GB libres), así que no se cambió nada. El correo en sí no se ve afectado. Usted, el administrador, libera espacio en ese disco y después pulsa de nuevo el botón.', // bfac52df
        'msearch.code.notManaged': 'Los ajustes de búsqueda del servidor de correo ya no son los de CelikPanel, así que no se indexa ningún buzón. El correo funciona como antes. Usted, el administrador, pulsa Desactivar y después Activar, para que CelikPanel los escriba de nuevo.', // b72b5978
        'msearch.code.lost': 'El servidor no respondió; no se sabe si aplicó el cambio. La página lee de nuevo el estado por sí sola; usted, el administrador, lo mira antes de pulsar otra vez.', // c1fa40d8
        'msearch.code.unreadable': 'No se pudieron leer los ajustes de búsqueda del servidor, así que no se cambió nada. Usted, el administrador, lo intenta de nuevo en un momento.', // 2ea04d4e
        'msearch.code.failed': 'El servidor no aplicó el cambio, así que el correo funciona como antes. Usted, el administrador, pulsa de nuevo el botón; si vuelve a fallar, el administrador del servidor lee el registro del servidor de correo. Detalle: {detail}', // 44aa8729
        'opstep.mailSearchOn.check': 'Comprobando el servidor de correo y el espacio libre en el disco', // 9430e3cd
        'opstep.mailSearchOn.settings': 'Escribiendo los ajustes de búsqueda del servidor de correo en su forma desactivada', // 53830f49
        'opstep.mailSearchOn.package': 'Instalando el paquete del índice de búsqueda si falta (el servidor de correo puede reiniciarse un momento)', // ff98f7ef
        'opstep.mailSearchOn.mailboxes': 'Empezando a preparar los buzones en segundo plano', // a77c4b0f
        'opstep.mailSearchOff.check': 'Comprobando el servidor de correo', // ca0921c8
        'opstep.mailSearchOff.stop': 'Deteniendo el buzón que se está indexando', // 7334699a
        'opstep.mailSearchOff.settings': 'Escribiendo los ajustes de búsqueda del servidor de correo y recargándolo', // a3d0c0bf
        'opstep.mailSearchOff.mailboxes': 'Empezando a eliminar los archivos del índice en segundo plano', // 9df4e7fd
    },
    mailCopy: {
        'mcopy.open': 'Copiar correo de otro servidor…', // 083540df
        'mcopy.openHint': 'No hace falta crear antes los buzones: la herramienta de copia crea los que no existan aquí.', // 37b58bee
        'mcopy.title': 'Copiar correo de otro servidor', // fac8cbdd
        'mcopy.intro': 'Los mensajes de los buzones de su proveedor anterior se copian en los buzones con las mismas direcciones de este servidor. Haga una copia antes de cambiar el DNS del dominio a este servidor y otra unos días después.', // e4f60baf
        'mcopy.step.server': 'El servidor anterior', // 3d01d03f
        'mcopy.step.mailboxes': 'Los buzones', // 138bb23b
        'mcopy.host': 'Nombre del servidor de correo del proveedor anterior', // 8126fd18
        'mcopy.hostHint': 'Tal como lo indica el proveedor anterior en sus ajustes de correo y en su certificado, por ejemplo imap.example.com. Se usa el puerto 993 (IMAP sobre TLS).', // 9cae1bd5
        'mcopy.next': 'Siguiente', // 1ff57a29
        'mcopy.back': 'Atrás', // 76900f1b
        'mcopy.close': 'Cerrar', // 7d9eb7ac
        'mcopy.address': 'Dirección', // 56ef8f20
        'mcopy.oldPassword': 'Contraseña en el servidor anterior', // 7720022d
        'mcopy.otherUser': 'Otro nombre de usuario', // 9c613cdb
        'mcopy.oldUser': 'Nombre de usuario en el servidor anterior', // 40e7cbc9
        'mcopy.addMailbox': 'Añadir un buzón', // a63ff67d
        'mcopy.newLocal': 'Dirección nueva', // b71b5df4
        'mcopy.remove': 'Quitar esta línea', // 2f671c84
        'mcopy.paste': 'Pegar líneas', // 25313c8c
        'mcopy.pasteHint': 'Un buzón por línea: la dirección, un espacio y la contraseña en el servidor anterior. El texto pegado no se guarda.', // 77f770db
        'mcopy.pasteApply': 'Rellenar', // cd8a65c3
        'mcopy.pasteDone': '{n} {n|one=línea rellenada|other=líneas rellenadas}.', // 0062b439
        'mcopy.pasteSkipped': '{n} {n|one=línea se dejó fuera: no contiene|other=líneas se dejaron fuera: no contienen} una dirección de {domain} con su contraseña.', // 373e70b4
        'mcopy.newPassword': 'Nueva contraseña para el buzón de este servidor', // 173a2c35
        'mcopy.newPasswordWhy': 'La contraseña anterior no cumple la regla de contraseñas de este servidor, así que el buzón nuevo recibe esta. La anterior solo se usa para leer el servidor anterior.', // aa1da364
        'mcopy.check': 'Comprobar', // 9d60841e
        'mcopy.checking': 'Comprobando…', // ec963ffc
        'mcopy.checkFirst': 'Compruebe antes los buzones: solo se copian los que superan la comprobación y caben.', // ca8dacb1
        'mcopy.result.ok': 'Sesión iniciada. En el servidor anterior: {folders} {folders|one=carpeta|other=carpetas}, {messages} {messages|one=mensaje|other=mensajes}, {size}.', // 95858d5b
        'mcopy.result.fits': 'Cabe en este buzón ({free} de espacio).', // 6fdb62a5
        'mcopy.result.fitsNew': 'Cabe en el buzón nuevo ({limit}).', // 8d2308b5
        'mcopy.result.fitsNewNoLimit': 'Cabe en el buzón nuevo (sin límite; en el disco del servidor hay sitio para {free}).', // c6274279
        'mcopy.result.diskSmall': 'No cabe en el disco del servidor: hay que copiar {need} y el disco admite {room} (un disco lleno detiene el correo de todos los dominios, por eso siempre quedan libres 2 GB). El administrador del servidor libera espacio en el disco, o se copia el correo de menos buzones; después compruebe de nuevo.', // bccc89b9
        'mcopy.diskSum': 'Los buzones, en conjunto, no caben en el disco del servidor: hay que copiar {need} en total y el disco admite {room}. El administrador del servidor libera espacio en el disco, o usted copia menos buzones (borre la contraseña anterior de algunas líneas).', // 7aa6b24a
        'mcopy.result.twice': 'Este buzón ya contiene correo. El correo que haya llegado a él por otra vía (no copiado con esta herramienta) no se reconoce y puede aparecer dos veces.', // 464eb746
        'mcopy.result.again': 'Copiado anteriormente: al copiarlo de nuevo también se eliminan aquí los mensajes eliminados en el servidor anterior desde la última copia. Usted lo confirma antes de empezar.', // 5a7fdda8
        'mcopy.result.tooSmall': 'No cabe: hay que copiar {need} y hay {free} de espacio (se deja algo libre para que se siga aceptando correo nuevo). Aumente el tamaño de este buzón y compruebe de nuevo.', // 1e81b280
        'mcopy.result.tooSmallNew': 'No cabe: hay que copiar {need} en un buzón de {limit}. Elija un tamaño mayor y compruebe de nuevo.', // 14e7c00c
        'mcopy.size': 'Tamaño máximo aquí', // 498a4b67
        'mcopy.willCreate': 'Estos buzones se crean antes aquí, con el tamaño indicado: {list}.', // 3ebb15ec
        'mcopy.promise.title': 'Antes de empezar', // 74e492d5
        'mcopy.promise.old': 'En el servidor anterior no se elimina ni se cambia nada: solo se lee. Los mensajes de allí ni siquiera se marcan como leídos.', // 72de0c53
        'mcopy.promise.here': 'La primera copia de un buzón no elimina nada aquí. El correo que ya contiene se queda.', // ef7f44fa
        'mcopy.promise.again': 'Una segunda copia solo copia lo que haya de nuevo en el servidor anterior. El correo que esta herramienta ya copió no se copia otra vez.', // dd2479f4
        'mcopy.promise.update': 'Copiar de nuevo un buzón también lo actualiza para que coincida con el anterior: los mensajes eliminados en el servidor anterior desde la última copia se eliminan también aquí. El correo que llegó aquí directamente y lo que usted hizo aquí (leer, clasificar, eliminar) queda como está.', // bc06a548
        'mcopy.promise.deleted': 'Un mensaje que usted elimine aquí entre dos copias normalmente sigue eliminado. Puede volver si aquí se vació una carpeta entera.', // f40cf483
        'mcopy.promise.password': 'Las contraseñas solo se usan para esta copia y no se guardan.', // 243e65c4
        'mcopy.confirm.title': '¿Copiar de nuevo?', // c1f9c52d
        'mcopy.confirm.list': 'Estos buzones ya se copiaron antes: {list}.', // 96537d20
        'mcopy.confirm.lost': 'Los mensajes eliminados en el servidor anterior desde la última copia se eliminan también aquí.', // 6ebf7d97
        'mcopy.confirm.kept': 'El correo que llegó aquí directamente y lo que usted hizo aquí (leer, clasificar, eliminar) queda como está. En el servidor anterior no se cambia nada.', // 7750fac8
        'mcopy.confirm.warn': 'Hasta que termine la última copia, no vacíe el buzón anterior porque ya esté copiado: al copiar de nuevo, esos mensajes se eliminarían también aquí.', // 324ecd2d
        'mcopy.confirm.yes': 'Entendido, copiar de nuevo', // b8d52376
        'mcopy.confirm.no': 'Cancelar', // 19766ed6
        'mcopy.start': 'Empezar a copiar', // bf4be7a1
        'mcopy.starting': 'Iniciando…', // bbe5fc3b
        'mcopy.creating': 'Creando {address}…', // 3969adfa
        'mcopy.createFailed': 'No se pudo crear {address} aquí, así que su correo no se copia. {reason}', // 8472c8fe
        'mcopy.startFailed': 'No se pudo iniciar la copia. No se cambió nada.', // db9016db
        'mcopy.started': 'La copia ha empezado. Puede cerrar esta ventana o el navegador: la copia continúa y esta página muestra cuánto lleva.', // 4218361c
        'mcopy.line.title': 'Correo copiado de {host}', // b4510b97
        'mcopy.line.running': 'Copiando correo de {host}', // dba6db2d
        'mcopy.stop': 'Detener', // cae7d57b
        'mcopy.stopping': 'Deteniendo…', // bbe85741
        'mcopy.stopNothing': 'No había nada en espera ni copiándose, así que no se detuvo nada.', // 9a85cbe8
        'mcopy.again': 'Copiar de nuevo', // cff9eb84
        'mcopy.state.waiting': 'Esperando su turno (se copian dos buzones a la vez).', // 76afd4ea
        'mcopy.state.copying': 'Copiando: carpeta {folder} de {folders}, {messages} de {total} mensajes hasta ahora.', // 3eac8e16
        'mcopy.state.copyingStart': 'Copiando: leyendo el servidor anterior…', // a709adfe
        'mcopy.state.copyingRead': 'Copiando: carpeta {folder} de {folders}, {messages} de {total} mensajes hasta ahora, {read} leídos del servidor anterior.', // 8456cd67
        'mcopy.state.headers': 'Primero se leen los encabezados de los mensajes: en un buzón grande esto tarda mucho, y el contador de mensajes empieza después. Usted no tiene que hacer nada.', // 32c7efc2
        'mcopy.state.done': 'Copiado de {host} el {day}: los {n} mensajes que el buzón anterior contenía al empezar la copia están aquí, salvo los que se hayan eliminado aquí después de una copia anterior. Copie de nuevo más adelante para traer el correo que haya llegado allí desde entonces.', // 4713a520
        'mcopy.state.doneNothing': 'Copiado de {host} el {day}: el buzón anterior no contiene mensajes.', // b197b879
        'mcopy.kind.verified_failure': 'Falló', // 031a8f0f
        'mcopy.kind.prerequisite': 'Antes hace falta algo', // c5e73208
        'mcopy.kind.unknown': 'Resultado desconocido', // bbedb0a3
        'mcopy.kind.stopped': 'Detenido', // 1a4f630a
        'mcopy.who.you': 'Quién actúa: usted.', // 5a6b6bc5
        'mcopy.who.oldProvider': 'Quién actúa: usted, con su proveedor anterior.', // 40014f97
        'mcopy.who.admin': 'Quién actúa: el administrador del servidor.', // 95996320
        'mcopy.code.HOST_INVALID': 'Esto no es un nombre de servidor. Escriba el nombre del servidor de correo del proveedor anterior, por ejemplo imap.example.com.', // ba09d45b
        'mcopy.code.NAME_NOT_FOUND': 'El nombre {host} no existe en el DNS. Revise cómo está escrito en los ajustes de correo de su proveedor anterior y compruebe de nuevo.', // c9c52066
        'mcopy.code.ADDRESS_NOT_ALLOWED': '{host} apunta a una dirección privada o a este servidor, así que no se establece la conexión. Use el nombre público del servidor de correo del proveedor anterior.', // 0d77e9ab
        'mcopy.code.PORT_CLOSED': 'Nada responde en el puerto 993 de {host}. Revise el nombre; si es correcto, pregunte al proveedor anterior si IMAP sobre TLS (993) está abierto.', // cbb933ed
        'mcopy.code.CERTIFICATE_MISMATCH': 'El certificado de {host} es para otros nombres: {names}. Escriba uno de esos nombres y compruebe de nuevo.', // 8b7891ec
        'mcopy.code.CERTIFICATE_EXPIRED': 'El certificado de {host} ha caducado. Lo renueva el proveedor anterior; hasta entonces el correo no se puede leer de forma segura.', // e135043e
        'mcopy.code.CERTIFICATE_NOT_TRUSTED': 'El certificado de {host} es autofirmado o no procede de un emisor de confianza, así que no se pudo verificar la conexión. Pida al proveedor anterior un nombre de servidor con un certificado válido.', // de9689de
        'mcopy.code.TLS_FAILED': 'El puerto 993 de {host} no usa TLS. Pida al proveedor anterior el nombre de su servidor de IMAP sobre TLS.', // c5e3b2d9
        'mcopy.code.NOT_IMAP': 'El servidor de {host} no respondió como un servidor de correo (IMAP). Revise el nombre.', // 4715488c
        'mcopy.code.SIGN_IN_REFUSED': 'El servidor anterior rechazó este nombre de usuario o esta contraseña. Escriba de nuevo la contraseña (o el nombre de usuario que usa el proveedor anterior, en “Otro nombre de usuario”) y compruebe de nuevo.', // 35b5402c
        'mcopy.code.SIGN_IN_UNAVAILABLE': 'El servidor anterior no pudo verificar el inicio de sesión en este momento. Compruebe de nuevo dentro de unos minutos.', // b11906b1
        'mcopy.code.MAILBOX_TOO_SMALL': 'Este buzón está casi lleno, así que la copia se detuvo antes de llegar a su límite de tamaño: una vez lleno, se rechazaría el correo nuevo dirigido a él. El correo copiado hasta ahora se queda. Aumente su tamaño y copie de nuevo.', // 16ad134e
        'mcopy.code.MAIL_STORE_UNSUPPORTED': 'El almacén de correo de este servidor no puede recibir una copia de otro servidor. El administrador del servidor puede leer el motivo en el registro del agente.', // 409cbb95
        'mcopy.code.MAILBOX_UNKNOWN': 'El buzón no está en el almacén de correo de este servidor. El administrador del servidor revisa la lista de buzones.', // 7f7a0125
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED': 'Una carpeta del servidor anterior tiene un nombre que esta copia no puede conservar. Pulse “Copiar de nuevo” y después Comprobar: la comprobación indica de qué carpeta se trata.', // f8301d87
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED.folder': 'La carpeta “{folder}” del servidor anterior tiene un nombre que esta copia no puede conservar (un carácter de control, o un “.” cuando ese servidor separa las carpetas con “/”). Cámbiele el nombre en el servidor anterior y compruebe de nuevo.', // fa3eb0f7
        'mcopy.code.ALREADY_COPYING': 'Este buzón ya se está copiando. Espere a que termine esa copia.', // 88d15549
        'mcopy.code.INTERRUPTED': 'La copia se interrumpió: este servidor o su agente se reinició, o no se pudo contactar con él durante un rato. El correo copiado hasta ahora se queda. Copie de nuevo; el correo que esta herramienta ya copió no se copia otra vez.', // 68dcb449
        'mcopy.code.TIME_LIMIT': 'La copia duró seis horas y se dio por terminada. El correo copiado hasta ahora se queda. Copie de nuevo; el correo que esta herramienta ya copió no se copia otra vez.', // f19f4e94
        'mcopy.code.OLD_SERVER_LOST': 'El servidor anterior cerró la conexión. El correo copiado hasta ahora se queda. Copie de nuevo; el correo que esta herramienta ya copió no se copia otra vez.', // cfe7f309
        'mcopy.code.COMMAND_REFUSED': 'La copia se detuvo porque una orden habría cambiado el servidor anterior; la orden no se envió. Allí no se cambió nada. Inicie de nuevo; si se repite, el administrador del servidor informa del problema.', // 3c5539dc
        'mcopy.code.COPY_FAILED': 'La copia terminó con un error. El correo copiado hasta ahora se queda. Copie de nuevo; el correo que esta herramienta ya copió no se copia otra vez. Si se repite, el administrador del servidor puede leer el motivo en el registro del agente.', // 5c35d526
        'mcopy.code.STOPPED_BY_PERSON': 'Usted la detuvo. El correo copiado hasta ahora se queda. Copie de nuevo para copiar el resto.', // e864994d
        'mcopy.code.AGENT_UNREACHABLE': 'No se pudo consultar al agente del servidor. Compruebe de nuevo dentro de un minuto.', // a8932619
        'mcopy.code.MAILBOX_SIZE_UNREADABLE': 'No se pudo leer aquí el tamaño o el límite de tamaño de este buzón, así que la copia no empezó o se detuvo (sin ese dato, el buzón podría llenarse). El correo copiado hasta ahora se queda. El administrador del servidor revisa el servidor de correo; después, copie de nuevo.', // 14a4d9d9
        'mcopy.code.DISK_NEARLY_FULL': 'El disco de este servidor no admite esta copia o está casi lleno: la copia siempre deja libres 2 GB para que el correo siga funcionando en todos los dominios. El correo copiado hasta ahora se queda. El administrador del servidor libera espacio en el disco, o usted copia menos buzones; después, copie de nuevo.', // a9d39491
        'mcopy.code.SERVER_BUSY': 'Este servidor está comprobando muchos buzones en este momento. Compruebe de nuevo dentro de un minuto.', // 1c2521ca
        'mcopy.code.OLD_CHANGED_DURING_COPY': 'Durante la copia llegó correo al servidor anterior y es posible que aún no esté aquí: copie de nuevo más adelante para traerlo también.', // b0b922e6
        'mcopy.code.COPY_AGAIN_NOT_CONFIRMED': 'Este buzón ya se copió antes, y no se confirmó copiarlo de nuevo (lo que también elimina aquí lo eliminado desde entonces en el servidor anterior), así que no empezó. Pulse “Copiar de nuevo”, compruebe, inicie y confirme.', // 6a4f9990
        'mcopy.code.MAIL_COPY_SIGN_IN_LIMIT': 'El servidor anterior rechazó demasiados inicios de sesión en los últimos minutos, así que por ahora no se le envía nada más. Revise las contraseñas e inténtelo de nuevo dentro de {minutes} {minutes|one=minuto|other=minutos}.', // d32bdf07
        'mcopy.code.MAIL_COPY_CHECK_FIRST': 'En los últimos minutos se enviaron al servidor anterior demasiados inicios de sesión sin comprobar, así que este buzón no empezó. Pulse “Copiar de nuevo”, compruébelo y después inicie.', // f01be8e3
        'mcopy.code.MAIL_COPY_ADDRESS_INVALID': 'Esta no es una dirección válida de este dominio. Revise el nombre que va antes de la @.', // 784bf8fb
        'mcopy.code.MAIL_COPY_SIZE_INVALID': 'Este tamaño no se puede usar. Escriba un tamaño en GB que su plan permita o elija “Sin límite”.', // b26b3607
        'mcopy.code.MAIL_COPY_SIGN_IN_INVALID': 'El nombre de usuario o la contraseña del servidor anterior está vacío, es demasiado largo o contiene un carácter que no se puede enviar. Escríbalo otra vez y compruebe de nuevo.', // ce3e01ca
        'mcopy.code.MAIL_COPY_LINES_INVALID': 'No se aceptó la lista de buzones: hasta 200 buzones de este dominio, cada uno una sola vez. Cierre esta ventana, ábrala otra vez y compruebe de nuevo.', // b8498b3d
        'mcopy.code.MAIL_COPY_REQUEST_INVALID': 'No se aceptó la solicitud. Recargue la página e inténtelo de nuevo.', // 7728be89
        'mcopy.code.other': 'La comprobación falló por un motivo que esta página no sabe describir. Compruebe de nuevo; si se repite, el administrador del servidor puede leer el motivo en el registro del panel.', // 92f9ec53
        'mcopy.problem.other': 'El servidor rechazó la solicitud. Recargue la página e inténtelo de nuevo.', // c92f7576
        'mcopy.readFailed': 'No se pudo leer la última copia. Esto no significa que no haya ninguna.', // 284a6eb3
    },
    mailNights: {
        'mnight.sameDisk': 'Este correo se guarda solo en este servidor. Un mensaje eliminado se puede recuperar, pero si se pierde el disco del servidor, el correo y estas copias se pierden a la vez.', // 89fa1166
        'mnight.sameDiskServer': 'No hay ninguna copia remota configurada para todo el servidor. Salvo que un dominio envíe su propio correo a una ubicación remota, su correo y estas copias están solo en este servidor: si se pierde el disco del servidor, se pierden a la vez.', // 2a2b0dd9
        'mnight.intro': 'Cada buzón se copia una vez por noche por sí solo. Se conservan las últimas {n} noches; las copias más antiguas se eliminan por sí solas. Las copias no cuentan para el espacio del plan.', // 27808530
        'mnight.next': 'Próxima noche: {date}.', // 054196ae
        'mnight.runningNow': 'Las copias de esta noche se están haciendo ahora.', // d8862a9d
        'mnight.reading': 'Leyendo las copias del correo…', // abe7c918
        'mnight.unread': 'No se pudieron leer las copias del correo. No se cambió nada; las copias nocturnas continúan por sí solas.', // 98c8d43c
        'mnight.empty': 'Este dominio todavía no tiene ningún buzón', // 411418ed
        'mnight.emptyHint': 'Un buzón creado en Cuentas se copia a partir de la noche siguiente.', // 2efbfdf6
        'mnight.now': 'Crear copia ahora', // 02a2840b
        'mnight.nowHint': 'Copia una vez más todos los buzones de este dominio, uno tras otro. Mientras tanto sigue llegando correo.', // 6b5856bb
        'mnight.queued': 'Los buzones esperan su turno; esta página se actualiza por sí sola.', // c513063e
        'mnight.queuedSome': 'En cola: {n}. Omitidos porque este botón se pulsó para ellos en la última hora: {just}.', // 43bf5330
        'mnight.again': 'Este botón se pulsó para todos los buzones en la última hora. Se puede volver a pulsar después de esta fecha: {date}.', // 323d01dc
        'mnight.nowFailed': 'No se iniciaron las copias.', // 7af82e60
        'mnight.working': 'Copiando: {n} {n|one=buzón|other=buzones} en espera o en curso. Esta página se actualiza por sí sola; puede salir de ella.', // b4d2cdac
        'mnight.copies': 'Copias conservadas: {n}; la más reciente, {newest}; la más antigua, {oldest}', // 6fd6c92e
        'mnight.copiesOne': 'Copias conservadas: 1, del {newest}', // 24b8a4f6
        'mnight.noCopies': 'Aún sin copia', // e32f2e07
        'mnight.holds': 'Mensajes en la más reciente: {messages}. Espacio propio que ocupan las copias: {size}.', // a765c757
        'mnight.holdsUnknown': 'Mensajes en la más reciente: {messages}. Todavía no se sabe cuánto ocupan las copias.', // cc110c78
        'mnight.sizeWhy': 'Un mensaje que sigue en el buzón no ocupa espacio dos veces. El espacio de un mensaje eliminado solo se libera cuando desaparece la última copia que lo contiene.', // 313f01c5
        'mnight.leftOut': '{n} {n|one=elemento que no es un mensaje de este buzón (un enlace o un archivo de otro propietario) no está|other=elementos que no son mensajes de este buzón (enlaces o archivos de otro propietario) no están} en la copia.', // 3c65cd43
        'mnight.webmailFailed': 'No se pudieron leer los contactos y ajustes del correo web para la copia más reciente; los mensajes sí están en ella.', // 311f1276
        'mnight.state.copying': 'Copiándose', // d7dc6a2f
        'mnight.state.queued': 'Esperando su turno', // b18f18b6
        'mnight.state.done': 'Copiado', // 8d525e5f
        'mnight.state.none': 'Aún sin copiar', // 930155d9
        'mnight.state.failed': 'Falló la última copia', // 7ddf3cd1
        'mnight.state.prerequisite': 'Ahora no se puede copiar', // 268ddffa
        'mnight.state.unknown': 'Resultado desconocido', // bbedb0a3
        'mnight.detail': 'Detalle técnico', // d635f31f
        'mnight.retry.at': 'Se reintenta por sí solo el {date}; las copias anteriores se conservan.', // 386b9985
        'mnight.retry.night': 'Se reintenta por sí solo la próxima noche; las copias anteriores se conservan.', // 615e6e1d
        'mnight.paused.title': 'En este momento no se puede copiar ningún buzón', // 91324924
        'mnight.paused.then': 'Se reintenta por sí solo el {date}. Las copias ya guardadas se conservan; el correo no se ve afectado.', // 373b7650
        'mnight.paused.thenNow': 'Se está reintentando ahora. Las copias ya guardadas se conservan; el correo no se ve afectado.', // 2aa72ed2
        'mnight.why.disk_low': 'Quedan menos de 2 GB libres en el disco que guarda el correo. Un disco lleno detendría el correo, así que no se hace ninguna copia; las copias más antiguas ya se eliminaron hasta dejar las tres más recientes de cada buzón.', // 02fb9f73
        'mnight.next.disk_low': 'Libere espacio en el disco. Los “Restos de eliminaciones” de Mantenimiento se pueden eliminar enseguida, igual que todas las copias salvo la más reciente en la página “Copias del correo”. Eliminar correo por sí solo no libera espacio mientras una copia lo siga conteniendo.', // 1dc91333
        'mnight.why.files_low': 'Al disco que guarda el correo casi no le quedan números de archivo (inodos), así que apenas cabe ningún archivo nuevo. El correo se detendría, así que no se hace ninguna copia; las copias más antiguas ya se eliminaron hasta dejar las tres más recientes de cada buzón.', // 6cc0bb21
        'mnight.next.files_low': 'Elimine las carpetas con muchísimos archivos pequeños que ya no necesite, o todas las copias salvo la más reciente en la página “Copias del correo”.', // 5da2f403
        'mnight.why.other_mailbox': 'Las copias guardadas con el número de este buzón pertenecen a otro buzón, porque los datos del panel se devolvieron a un estado anterior. No se copia nada, para que nunca se mezcle el correo de dos buzones.', // 2db9395b
        'mnight.next.other_mailbox': 'El administrador lleva a otro lugar la carpeta indicada en el detalle técnico; después, las copias empiezan por sí solas.', // e0d14c64
        'mnight.why.no_hard_links': 'El sistema de archivos que guarda el correo no puede dar un segundo nombre a un archivo (enlace físico), algo que las copias necesitan para no ocupar el doble de espacio.', // 362c5ef9
        'mnight.next.no_hard_links': 'Guarde la carpeta del correo en un sistema de archivos con enlaces físicos, como ext4 o XFS.', // 94a9493e
        'mnight.why.store_unsupported': 'El programa que guarda el correo en este servidor no permite hacer estas copias, o no hay ningún servidor de correo instalado.', // a4afa5d4
        'mnight.next.store_unsupported': 'Instale el servidor de correo en Componentes o haga las copias con una herramienta propia.', // 06279c73
        'mnight.why.other_file_system': 'La carpeta de este buzón está en un disco distinto del resto del correo, así que sus mensajes no se pueden copiar sin ocupar el doble de espacio.', // 60b3d235
        'mnight.next.other_file_system': 'El administrador devuelve la carpeta del buzón al disco de la carpeta del correo.', // 44c85220
        'mnight.why.folder_missing': 'La carpeta del buzón no está en el disco, aunque ya se había copiado antes. Las copias anteriores se conservan tal como están.', // d32dcdab
        'mnight.next.folder_missing': 'El administrador comprueba qué ocurrió con la carpeta.', // 7cd36050
        'mnight.why.unsafe_folder': 'La carpeta del buzón es un enlace o no es una carpeta. Los enlaces nunca se siguen.', // b2eb91b4
        'mnight.next.unsafe_folder': 'El administrador pone una carpeta real en su lugar.', // a9901b6f
        'mnight.why.mailbox_busy': 'El buzón no dejó de cambiar en todo el tiempo, por ejemplo porque se está copiando correo en él.', // d2199680
        'mnight.next.mailbox_busy': 'No hay que hacer nada; se copia en cuanto deje de cambiar.', // 4e3046b5
        'mnight.why.too_many_messages': 'El buzón contiene más de 2 millones de mensajes, el máximo que admite una copia.', // 8cdd191b
        'mnight.next.too_many_messages': 'Lleve a otro lugar o elimine los mensajes antiguos del buzón.', // 66f6bd4d
        'mnight.why.too_many_folders': 'El buzón tiene más de 2.000 carpetas, el máximo que admite una copia.', // 9fe1e564
        'mnight.next.too_many_folders': 'Elimine las carpetas del buzón que ya no se necesiten.', // c53d226d
        'mnight.why.time_limit': 'La copia tardó más de 20 minutos y se dio por terminada.', // 020b3253
        'mnight.next.time_limit': 'Si ocurre todas las noches, el administrador comprueba la carga del disco.', // cc0db49d
        'mnight.why.busy': 'En ese momento se estaba copiando otro buzón.', // cd53a1f3
        'mnight.next.busy': 'No hay que hacer nada.', // 9a25ed07
        'mnight.why.unanswered': 'El servicio propio del servidor no respondió, así que no se sabe si se hizo la copia.', // 6a5c62b7
        'mnight.next.unanswered': 'No hay que hacer nada; el próximo intento comprueba lo que hay.', // 1c83adec
        'mnight.why.copy_failed': 'No se pudo hacer la copia.', // 65f79259
        'mnight.next.copy_failed': 'Si falla todas las noches, el administrador consulta el detalle técnico.', // 251c94bb
        'mnight.why.invalid': 'La dirección del buzón no es una de las que el servidor de correo gestiona.', // db7eacf4
        'mnight.next.invalid': 'El administrador consulta el detalle técnico.', // 79dad04a
        'mnight.thin.button': 'Eliminar todas las copias salvo la más reciente…', // 6a155a3e
        'mnight.thin.title': '¿Eliminar todas las copias salvo la más reciente?', // 37d0f877
        'mnight.thin.message': 'De cada buzón queda solo la copia más reciente. Esto no se puede deshacer. El correo de los buzones no se toca, y se siguen haciendo copias en cuanto haya espacio en el disco.', // cfec0fe6
        'mnight.thin.lost': 'Copias más antiguas: {n}, con todos los mensajes que ya solo están en ellas', // c99804c3
        'mnight.thin.size': 'Espacio propio que ocupan en el disco todas las copias juntas: {size}', // 38fab7c8
        'mnight.thin.sizeAtLeast': 'Espacio propio que ocupan en el disco todas las copias juntas: al menos {size}', // 063a59eb
        'mnight.thin.confirm': 'Eliminar copias antiguas', // 2a207692
        'mnight.thin.progress': 'Eliminando las copias antiguas', // 5c05e8da
        'mnight.thin.step': 'Copias eliminadas: {n}', // c7ad8b7b
        'mnight.thin.done': 'Copias antiguas eliminadas: {n}', // e78f700c
        'mnight.thin.unfinished': 'Copias eliminadas: {n}. En {failed} {failed|one=buzón|other=buzones} no se pudieron eliminar todas; pulse de nuevo el botón. Si vuelve a ocurrir, el motivo está en el registro del propio servidor.', // 7aae8c90
        'mnight.thin.running': 'Las copias antiguas se están eliminando ahora; {n} hasta el momento. Esta página se actualiza por sí sola.', // 7f212f93
        'mnight.thin.failed': 'No se eliminó ninguna copia.', // 8940ab02
        'mnight.keep.title': 'Noches que se conservan', // 5f87be1f
        'mnight.keep.label': 'Noches que se conservan de cada buzón', // 619158da
        'mnight.keep.hint': 'De {min} a {max}. Con un número menor, las copias más antiguas de un buzón se eliminan la próxima vez que se copie.', // 2d4d5971
        'mnight.keep.invalid': 'Introduzca un número de {min} a {max}.', // 73194fd4
        'mnight.keep.failed': 'No se guardó el número.', // 648c4788
        'mnight.server.title': 'Este servidor', // 524e9b69
        'mnight.server.none': 'Todavía no hay ningún buzón en este servidor. Un buzón nuevo se copia a partir de la noche siguiente.', // a45b9ee4
        'mnight.server.copied': 'Buzones con copia: {copied} de {mailboxes}', // 4fb86f85
        'mnight.server.size': 'Copias: {copies}; espacio propio que ocupan en el disco: {size}', // 7b464baf
        'mnight.server.sizeAtLeast': 'Copias: {copies}; espacio propio que ocupan en el disco: al menos {size}', // 2164ad0a
        'mnight.server.last': 'La última noche terminó el {date}.', // 72beefff
        'mnight.server.never': 'Todavía no se ha completado ninguna noche.', // bbe294ae
        'mnight.server.progress': 'Esta noche: {done} de {mailboxes} listos', // 0adef70d
        'mnight.server.current': 'ahora {address}', // e40780be
        'mnight.server.deleted': 'Las copias de buzones y dominios eliminados aparecen en Mantenimiento, “Restos de eliminaciones”, y se eliminan junto con ellos.', // 885b8aa3
        'mnight.problems.title': 'Sin copia nueva', // 5ef99e6d
        'mnight.problems.none': 'En el último intento se hizo una copia de todos los buzones a los que les tocaba.', // b1d97928
        'mnight.problems.more': 'Solo se muestran los primeros {n}.', // 07fa2df9
        'mnight.problems.newest': 'Copia más reciente: {date}', // 53dafb11
        'mnight.problems.open': 'Abrir el dominio', // 840b4fd9
        'err.MAIL_NIGHT_NO_MAILBOX': 'Este dominio no tiene ningún buzón que copiar. Cree antes uno en Cuentas.', // e4426f7f
        'err.MAIL_NIGHT_JUST_COPIED': 'Este botón se pulsó para todos los buzones de este dominio en la última hora. La tabla indica cómo terminó cada uno, y la página, cuándo se puede volver a pulsar.', // 30d7f1da
        'err.MAIL_NIGHT_DISK_HAS_ROOM': 'Vuelve a haber espacio en el disco, así que no se eliminó ninguna copia.', // 200b69c1
        'err.MAIL_NIGHT_NIGHTS_INVALID': 'No se guardó el número: introduzca uno de {min} a {max}.', // 402701b9
    },
    mailOutgoing: {
        'mout.title': 'Límites del correo saliente', // 7952ec1c
        'mout.desc': 'A cuántos destinatarios por hora puede enviar cada buzón, dominio y cuenta de alojamiento. Así, una sola contraseña de buzón robada no puede llevar este servidor a las listas de bloqueo de spam y perjudicar a todos los clientes. Si el limitador se detiene, el correo sigue circulando.', // 5d4b8c7a
        'mout.enabled': 'Limitar el correo saliente', // d9eaaadc
        'mout.mailbox': 'Por buzón', // e3bcf7a3
        'mout.domain': 'Por dominio', // 9f5ae34c
        'mout.subscription': 'Por cuenta de alojamiento', // f2a2f73d
        'mout.perHour': 'destinatarios por hora', // 8cde1763
        'mout.zeroHint': 'Un mensaje a 40 personas cuenta como 40. 0 significa sin límite en ese nivel.', // 8adb58a6
        'mout.newMailbox': 'Un buzón nuevo, en sus primeras horas', // c0b36ccf
        'mout.newHours': 'Primeras horas', // a94d6b7f
        'mout.spike': 'Detener un buzón que de repente envía mucho más de lo habitual', // 8b65df12
        'mout.spikeFactor': 'Veces su hora normal', // d2873350
        'mout.spikeMinimum': 'Y al menos (destinatarios en una hora)', // ac90a500
        'mout.refusalPause': 'O este número de rechazos por límite en una hora (0 = nunca)', // c57d2e59
        'mout.spikeHint': 'Un buzón detenido sigue recibiendo correo. Solo vuelve a enviar cuando se cambia su contraseña. Se avisa de inmediato a su propietario, al proveedor y a usted.', // 4fb0414a
        'mout.save': 'Guardar', // 1509f561
        'mout.confirmOn': 'Los límites se escriben en el limitador (postfwd) y se prueban en el servidor; después Postfix lo consulta por cada mensaje enviado desde un buzón (puertos 587 y 465). Si el limitador se detiene, el correo sigue circulando.', // 3c52c2fe
        'mout.confirmOff': 'Postfix deja de consultar al limitador, así que el correo saliente ya no se limita. postfwd sigue instalado con sus reglas; quítelo desde Componentes si ya no lo quiere.', // b0b0161e
        'mout.progressTitle': 'Guardando los límites del correo saliente', // 5dd91493
        'mout.done': 'Guardado y vigente.', // 4148d5e6
        'mout.savedOff': 'Guardado. El correo saliente no está limitado.', // 2cfe0c0c
        'mout.counters': 'Los contadores se conservan cuando cambian las reglas; si se reinicia postfwd, la hora empieza de cero.', // 59ecb092
        'mout.ubuntu': 'En Ubuntu, postfwd procede del repositorio universe, que sin Ubuntu Pro no tiene ningún compromiso de seguridad de Canonical.', // c38ac117
        'mout.state.on': 'En vigor. El servidor contó un mensaje de prueba y rechazó el siguiente, así que los límites funcionan.', // 930db24d
        'mout.state.off': 'Recomendado: active los límites del correo saliente, para que una sola contraseña de buzón robada no pueda llevar este servidor a las listas de bloqueo de spam. Hasta que lo haga, el correo se envía exactamente igual que antes.', // 4d01719f
        'mout.state.notInstalled': 'El limitador (postfwd) no está instalado, así que todavía no se limita nada. El correo circula como antes.', // 14b419a3
        'mout.state.install': 'Instalar el limitador', // c5ad12f4
        'mout.state.applying': 'El limitador está instalado y el servidor está aplicando los límites ahora. Esta línea cambia sola cuando termine.', // d5d66cf2
        'mout.state.owner': '{path} se modificó en el servidor, así que CelikPanel lo conserva y no escribe los límites. Para usar los límites de CelikPanel, lleve sus propias reglas a otro lugar, elimine el archivo y guarde de nuevo.', // 258605bd
        'mout.state.ownerWiring': 'Postfix ya tiene sus propias comprobaciones de final de mensaje para el envío, establecidas en el servidor. CelikPanel las conserva y no añade ahí el límite.', // d2e14d30
        'mout.state.failed': 'El servidor no aceptó los límites: {detail} El correo sigue circulando sin límite. Corrija la causa y guarde de nuevo; además, se vuelve a intentar en un plazo de 30 minutos.', // 8f3351e7
        'mout.state.busy': 'Había otro cambio de correo en curso. Se reintenta en un plazo de cinco minutos; usted no tiene que hacer nada.', // 8ee3bd1d
        'mout.state.noSending': 'El envío de correo (puertos 587 y 465) todavía no está configurado en este servidor. Configure antes el servidor de correo; los límites vienen después.', // 83127991
        'mout.state.noPostfix': 'No hay ningún servidor de correo (Postfix) instalado, así que no hay correo saliente que limitar.', // 4eb7e297
        'mout.state.unknown': 'Ahora mismo no se pudo consultar al servidor. Los ajustes se conservan y se comprueban de nuevo en un plazo de cinco minutos.', // 7759e57c
        'mout.state.pending': 'Guardado. El servidor aplica los límites en unos minutos.', // c6e07daf
        'opstep.mailOutgoing.save': 'Guardando los ajustes', // b8ed56d2
        'opstep.mailOutgoing.apply': 'Escribiendo las reglas del limitador y probándolas en el servidor', // 92bc5a5a
        'mout.paused.title': 'Detenidos por seguridad', // 1a23ee45
        'mout.paused.reason.spike': 'envió mucho más que en su hora normal', // 35d62a77
        'mout.paused.reason.refusals': 'su límite por hora rechazó muchos mensajes', // fba045e7
        'mout.paused.reason.manual': 'se detuvo a mano', // 8bb5a8eb
        'mout.paused.next': 'Siguiente paso: cambie la contraseña del buzón. El envío se reanuda en menos de un minuto.', // 756776ae
        'mout.paused.nextManual': 'Se detuvo a mano: cambiar la contraseña no lo reanuda; lo reanuda quien lo detuvo.', // 77f965e9
        'mout.paused.open': 'Abrir el buzón', // 95f1aba8
        'mout.report.title': 'Quién envió correo', // 15a853de
        'mout.report.days1': 'Últimas 24 horas', // 5c37cf8f
        'mout.report.days7': 'Últimos 7 días', // 0603deca
        'mout.report.days30': 'Últimos 30 días', // f8f03fb4
        'mout.report.mailbox': 'Buzón', // 0a461c04
        'mout.report.recipients': 'Destinatarios', // 1e8568a8
        'mout.report.messages': 'Mensajes', // 04d7b483
        'mout.report.limit': 'Rechazados por el límite', // b0196973
        'mout.report.paused': 'Rechazados mientras estaba detenido', // 11678847
        'mout.report.mismatch': 'Remitente incorrecto', // a5f1e62b
        'mout.report.empty': 'En este periodo no se envió correo desde los buzones.', // fd92ddb6
        'mout.report.mismatchHint': 'Remitente incorrecto: la dirección del remitente del mensaje no era la del buzón con el que se inició sesión, así que Postfix lo rechazó. Esta comprobación está activa desde que se configuró el envío de correo.', // 8c704532
        'mout.report.reading': 'Leyendo quién envió correo…', // 4d7c85ab
        'mout.report.failed': 'No se pudo leer quién envió correo.', // 13792d6a
        'mout.plans.title': 'Límites de correo de los planes de alojamiento', // 9da759d8
        'mout.plans.desc': 'Vacío significa el valor del servidor. El valor del buzón es el máximo que un cliente puede elegir para un buzón (0 = cualquiera, también sin límite). El tamaño máximo de buzón es el límite de tamaño que un cliente puede dar a un buzón.', // c8bf1297
        'mout.plans.plan': 'Plan', // fa8ed0bd
        'mout.plans.size': 'Tamaño máximo de buzón (GB)', // 177f33db
        'mout.plans.none': 'Todavía no hay planes de alojamiento.', // f06d8b63
        'mout.plans.saved': 'Plan {name} guardado.', // 915abe6d
        'mout.reading': 'Leyendo los límites del correo saliente…', // 12b15d76
        'mout.failed': 'No se pudieron leer los límites del correo saliente.', // 96055a14
        'mout.dom.offAdmin': 'Los límites de envío están desactivados en este servidor.', // e757acc3
        'mout.dom.notEnforcedAdmin': 'Los límites de envío no están en vigor en este servidor en este momento. En Ajustes del servidor de correo se indica por qué y qué hacer.', // 96302a1f
        'mout.dom.pending': 'Se están configurando los límites de envío en este servidor; se aplican en unos minutos.', // 72fd05f4
        'mout.dom.openSettings': 'Abrir Ajustes del servidor de correo', // bb8e7424
        'mout.dom.mode.default': 'Predeterminado ({n} por hora)', // 6e4cebcb
        'mout.dom.mode.defaultNone': 'Predeterminado (sin límite)', // ead9afce
        'mout.dom.mode.custom': 'Personalizado', // 494ca78f
        'mout.dom.mode.unlimited': 'Sin límite', // f7fcff0d
        'mout.dom.ceiling': 'Este plan de alojamiento permite como máximo {n} por hora en un buzón.', // b681663b
        'mout.dom.paused': 'El envío se detuvo por seguridad ({reason}). La recepción sigue funcionando. Cambie la contraseña para volver a enviar.', // 4e178490
        'mout.dom.pausedManual.manager': 'Un administrador o revendedor detuvo el envío a mano. La recepción sigue funcionando. Cambiar la contraseña no lo reanuda; lo reanuda quien lo detuvo.', // fc4a250b
        'mout.dom.pausedManual.customer': 'Su proveedor detuvo el envío a mano. La recepción sigue funcionando. Cambiar la contraseña no lo reanuda; pida a su proveedor que lo reanude.', // a5fc17c0
        'mout.dom.changePassword': 'Cambiar contraseña', // 3f9c991f
        'mout.dom.saved': 'Guardado y vigente.', // 4148d5e6
        'mout.dom.savedPending': 'Guardado. El servidor lo aplica en unos minutos.', // 9d00675c
        'mout.dom.invalid': 'El límite por hora debe ser un número entero de 1 a {max}.', // cc05fbc9
        'mout.row.limit': 'Como máximo {n} {n|one=destinatario|other=destinatarios} por hora', // 2e845ba4
        'mout.row.none': 'Sin límite de envío', // d7628ec7
        'mout.row.new': 'Buzón nuevo: como máximo {n} {n|one=destinatario|other=destinatarios} por hora hasta las {time}', // e00ad774
        'mout.row.hour': '{n} esta hora', // 09b359c3
        'mout.row.refused': '{n} {n|one=rechazado|other=rechazados} en los últimos 7 días', // e987b149
        'mout.near.domain': 'Este dominio ha enviado a {used} de sus {limit} destinatarios de esta hora.', // 72b81c21
        'mout.near.domainFull': 'Este dominio ha alcanzado su límite de {limit} destinatarios de esta hora; su correo se rechaza hasta que termine la hora.', // f0735cdc
        'mout.near.account': 'La cuenta de alojamiento ha enviado a {used} de sus {limit} destinatarios de esta hora.', // 17c4e1c9
        'mout.near.accountFull': 'La cuenta de alojamiento ha alcanzado su límite de {limit} destinatarios de esta hora; su correo se rechaza hasta que termine la hora.', // 376843c5
        'mout.near.domainRefused': 'Rechazados por el límite por hora del dominio en los últimos 7 días: {n}.', // 67d5db68
        'mout.near.accountRefused': 'Rechazados por el límite por hora de la cuenta de alojamiento en los últimos 7 días: {n}.', // 19b830ca
        'mout.near.next': 'Espere a que termine la hora; si necesita un límite más alto, pídaselo a su proveedor.', // 073e74c2
        'mout.near.nextAdmin': 'Espere a que termine la hora o aumente el límite por hora del plan.', // 8730fe68
        'mout.near.openPlans': 'Abrir los límites de correo de los planes', // 56ee8552
        'mout.dlg.title': 'Límite de envío', // 68d8bcc1
        'mout.dlg.label': 'Límite por hora', // 03150596
        'mout.dlg.now': 'Ahora: {line}.', // 434004c0
        'mout.dlg.gone': 'Este buzón ya no está en la lista, así que su límite no se puede cambiar aquí.', // 1b3eb90a
        'mdl.title': '¿Llegó un mensaje?', // e2ec42a0
        'mdl.desc': 'Qué ocurrió con el correo de este dominio en los últimos 7 días, leído del registro del propio servidor de correo. Introduzca una dirección (la suya o la de la otra parte) o deje el campo vacío para ver los últimos mensajes.', // 57665b9d
        'mdl.placeholder': 'name@example.com', // 7b17fb0b
        'mdl.search': 'Consultar', // 504101bc
        'mdl.reading': 'Leyendo el registro de correo…', // 9ffc67e5
        'mdl.failed': 'No se pudo leer el registro de correo.', // 30ddf7b9
        'mdl.none': 'Ningún mensaje enviado o recibido por este dominio coincide en los últimos {days} {days|one=día|other=días}.', // 87285cbd
        'mdl.toMailbox': 'al buzón', // 804384dd
        'mdl.status.sent': 'Entregado', // 90611565
        'mdl.status.deferred': 'En espera: el servidor destinatario aún no lo ha aceptado; el servidor de correo lo reintenta por sí solo', // d09733f9
        'mdl.status.bounced': 'No entregado: el servidor destinatario lo rechazó; se avisó al remitente', // b8810fc9
        'mdl.status.expired': 'No entregado: durante días no se pudo contactar con el servidor destinatario; se avisó al remitente', // 5dd12d93
        'mdl.status.refused': 'Rechazado antes de aceptarse (el servidor del remitente recibió el motivo)', // 95deb13c
        'mdl.status.dropped': 'Descartado: un filtro de correo lo detuvo (es lo que ocurre con un mensaje con virus creado en este servidor); no se entregó a nadie ni se envió ningún aviso', // 45d773de
        'mdl.status.queued': 'Aceptado, aún sin resultado', // c32660d4
    },
    mailRemote: {
        'mrem.note.reading': 'Leyendo si el correo se guarda también fuera de este servidor…', // 0d440ed0
        'mrem.note.unread': 'No se pudo leer si el correo se guarda también fuera de este servidor. No se cambió nada.', // 5aec16a0
        'mrem.note.add': 'Añadir una ubicación remota…', // 70bb1e33
        'mrem.note.open': 'Copia remota…', // 40257e0d
        'mrem.note.current': 'También se guarda una copia del correo fuera de este servidor, en {place}: allí están al día {current} de {covered} buzones.', // 3cc0d0d8
        'mrem.note.none': 'Los buzones nuevos también se copian fuera de este servidor, en {place}.', // c2a316b5
        'mrem.note.waiting': 'El correo se está copiando en {place}. Al día allí: {current} de {covered} buzones. La primera copia lo envía todo y puede tardar mucho.', // d710932c
        'mrem.note.late': 'De {late} de {covered} buzones no ha llegado ninguna copia a {place} desde hace dos días o más. Las copias nocturnas de este servidor se hacen como siempre.', // fb8c327a
        'mrem.note.problem': 'Ahora no se pueden copiar algunos buzones en {place}. Al día allí: {current} de {covered}.', // 31c98544
        'mrem.note.kept': 'También se guarda una copia del correo fuera de este servidor, en {place}: allí están al día {current} de {covered} buzones. En algunos no se están limpiando las copias antiguas; en “Copia remota” se indica por qué.', // 549258d0
        'mrem.note.earlier': 'El correo no se está copiando fuera de este servidor: iba a una ubicación del propietario anterior, que este dominio ya no puede usar. Elija otra ubicación en “Copia remota”.', // 1ec0d258
        'mrem.earlier': 'una ubicación del propietario anterior', // 3d575e04
        'mrem.ask.title': '¿Enviar también el correo a “{place}”?', // 7ccb88b4
        'mrem.ask.why': 'Las copias de seguridad de los sitios ya se envían allí; el correo, no. El correo ocupa {size} en {n} {n|one=buzón|other=buzones}.', // 787e18bf
        'mrem.ask.whyUnknown': 'Las copias de seguridad de los sitios ya se envían allí; el correo, no. El correo está en {n} {n|one=buzón|other=buzones}; ahora no se sabe su tamaño.', // 10e2da27
        'mrem.ask.then': 'No se envía nada hasta que usted lo active.', // 3f4e5ed3
        'mrem.ask.yes': 'Ver y activar…', // 3d0cddbe
        'mrem.ask.no': 'No, solo en este servidor', // 2129d42a
        'mrem.ask.noDone': 'El correo se queda solo en este servidor. Puede activar la copia remota en cualquier momento.', // c2b18fbf
        'mrem.title': 'Copia remota del correo', // 0dde115f
        'mrem.back': 'Volver a las copias del correo', // c781c35b
        'mrem.intro': 'Una vez al día, después de la noche, la copia más reciente de cada buzón se cifra y se envía a una ubicación fuera de este servidor. Solo se envía lo nuevo.', // 6907da42
        'mrem.engine': 'De esto se encarga el programa {program}. Se instala desde los paquetes propios de este sistema cuando usted activa la copia remota.', // 25ea758e
        'mrem.engineReady': 'De esto se encarga el programa {program} {version}, instalado desde los paquetes propios de este sistema.', // f8c97a87
        'mrem.reading': 'Leyendo las copias remotas…', // 68c47875
        'mrem.unread': 'No se pudieron leer las copias remotas. No se cambió nada; el envío continúa por sí solo.', // 3442d35f
        'mrem.engine.installing': 'Se está instalando el programa que envía las copias', // c4b33182
        'mrem.engine.installingThen': 'Las primeras copias se envían justo después. Esta página se actualiza por sí sola; puede salir de ella.', // a91058d7
        'mrem.engine.unsupported': 'Este sistema no puede enviar copias del correo a una ubicación remota', // 60b0cba2
        'mrem.engine.missing': 'No se está enviando correo a la ubicación remota', // debdf826
        'mrem.engine.then': 'Las copias nocturnas de este servidor y el propio correo no se ven afectados.', // 092d2e63
        'mrem.engine.again': 'Instalar de nuevo', // 64b00681
        'mrem.engine.againFailed': 'No se inició la instalación.', // f2f08e7d
        'mrem.detail': 'Detalle técnico', // d635f31f
        'mrem.where': 'Adónde va el correo', // 51c9b096
        'mrem.every': 'El administrador envía el correo de todos los dominios a “{place}”, incluido este. Se conservan allí: {daily} copias diarias y {weekly} semanales.', // 6de76239
        'mrem.held': 'El administrador eligió “{place}” para el correo de este dominio. Solo el administrador puede cambiarlo.', // 898f83a3
        'mrem.on': 'Enviar una copia del correo de este dominio a una ubicación remota', // ba43c7e3
        'mrem.onToo': 'Enviar también una copia a una ubicación elegida aquí', // 1ce22968
        'mrem.onServer': 'Enviar una copia del correo de todos los dominios a una ubicación remota', // 65a6308e
        'mrem.place': 'Ubicación remota', // 25ecfa63
        'mrem.keepHint': 'Allí, una copia antigua solo se elimina después de que haya llegado una más reciente y se haya comprobado que las copias están en buen estado.', // dd25e3cb
        'mrem.keepLarger': 'El administrador también envía este correo a la misma ubicación: de cada tipo se conserva el número mayor.', // 52a13bad
        'mrem.placeChanged': 'Lo que se envió a “{place}” se queda allí y aparece más abajo.', // be75010b
        'mrem.saveFailed': 'No se cambió la copia remota.', // 512f047a
        'mrem.noPlace': 'Todavía no se puede elegir ninguna ubicación remota', // b587a37a
        'mrem.noPlace.admin': 'Añada un almacenamiento fuera de este servidor en Ajustes, Copias remotas: almacenamiento S3 o un servidor SFTP. Después vuelva aquí.', // e464f8a0
        'mrem.noPlace.own': 'Añada su propia ubicación en Mi cuenta o pida a su proveedor que le ofrezca una. Después vuelva aquí.', // f341598d
        'mrem.pass.title': 'La frase de contraseña de “{place}”', // a2431b6f
        'mrem.pass.why': 'Las copias se cifran con esta frase de contraseña antes de enviarse. Sin ella nadie puede abrirlas, y nosotros tampoco.', // 584f9a96
        'mrem.pass.keep': 'Anótela fuera de este servidor. Si este servidor se pierde, la necesitará para abrir las copias.', // f483b905
        'mrem.pass.other': 'La tiene quien añadió esta ubicación: el administrador del servidor o su proveedor. Pídale que la guarde fuera de este servidor.', // 57bf31a5
        'mrem.pass.show': 'Mostrar la frase de contraseña…', // 83089305
        'mrem.pass.ask': 'Introduzca la contraseña de su cuenta. En el registro de actividad se anota que se mostró la frase de contraseña.', // 1bed23b3
        'mrem.pass.password': 'Su contraseña', // bbda702b
        'mrem.pass.code': 'Código de su aplicación de autenticación', // a7aa567d
        'mrem.pass.confirm': 'Mostrar', // 0df6f1ca
        'mrem.pass.failed': 'No se mostró la frase de contraseña.', // 408f9279
        'mrem.pass.copied': 'Copiado', // 8d525e5f
        'mrem.pass.copyFailed': 'No se pudo copiar: seleccione la frase de contraseña y cópiela a mano.', // f243b27c
        'mrem.pass.close': 'Cerrar', // 7d9eb7ac
        'mrem.boxes': 'Buzones', // b23105d5
        'mrem.boxesServer': 'Buzones que requieren atención', // 4994985c
        'mrem.boxesNone': 'Ningún buzón requiere atención.', // b54019a7
        'mrem.count': 'Al día allí: {current} de {covered} buzones', // a0df3452
        'mrem.countLate': '{late} sin copia nueva desde hace dos días o más', // 67e58da0
        'mrem.more': 'Solo se muestran los primeros {n}.', // 07fa2df9
        'mrem.now': 'Ahora: {address}, {work}', // 792b5b6c
        'mrem.copies': 'Copias allí: {n}; la más reciente, {newest}; la más antigua, {oldest}', // d07a6264
        'mrem.copiesOne': 'Copias allí: 1, del {newest}', // 7487b67c
        'mrem.noCopies': 'Todavía no hay ninguna copia allí', // 1b6f0379
        'mrem.since': 'Sin copia nueva desde el {date}.', // ba3831d5
        'mrem.retry': 'Se reintenta por sí solo el {date}.', // b16af102
        'mrem.who.place': 'Quien gestione la ubicación “{place}”', // 85ddc288
        'mrem.who.mail': 'Quien gestione el correo de este dominio', // d164a4d8
        'mrem.state.current': 'Al día allí', // 37835f2a
        'mrem.state.waiting': 'Esperando su turno', // b18f18b6
        'mrem.state.kept': 'Se envió la copia más reciente', // 1fdd8bc6
        'mrem.kept': 'No se están limpiando las copias antiguas de allí.', // 3360e051
        'mrem.silent': 'La ubicación no responde desde el {date}.', // 7078c3ba
        'mrem.silentNext': 'Usted no tiene que hacer nada aquí: el trabajo continúa por sí solo cuando vuelva a responder. Si sigue así, quien gestione la ubicación comprueba si está en funcionamiento y si se puede acceder a ella.', // 7c0fa78d
        'mrem.state.failed': 'No enviado', // cd5f943d
        'mrem.state.prerequisite': 'Ahora no se puede enviar', // dc731b23
        'mrem.state.unknown': 'Resultado desconocido', // bbedb0a3
        'mrem.work.create': 'se está preparando su sitio', // 5709e94e
        'mrem.work.send': 'enviándose', // 382abe60
        'mrem.work.keep': 'se están limpiando las copias antiguas', // f2c8cfa7
        'mrem.work.check': 'se están comprobando las copias', // 20facf8c
        'mrem.work.other': 'se está trabajando en él', // 18920a33
        'mrem.workOf': '{done} de {total}', // e7a467ec
        'mrem.send': 'Enviar ahora', // 58803287
        'mrem.sendHint': 'Envía la copia nocturna más reciente de cada buzón que aún no la tenga allí. Para incluir el correo de hoy, pulse antes “Crear copia ahora” en la página anterior.', // 4bbf51d9
        'mrem.sendDone': 'Los buzones esperan su turno; esta página se actualiza por sí sola.', // c513063e
        'mrem.sendFailed': 'No se envió nada.', // 1805798d
        'mrem.renew': 'Iniciar un almacén nuevo…', // 572f3b85
        'mrem.renew.title': '¿Iniciar un almacén nuevo para {address}?', // 5a7aff8b
        'mrem.renew.message': 'Se crea un almacén nuevo en “{place}” y se envía una vez más el buzón completo.', // 6f52d8cb
        'mrem.renew.kept': 'El almacén antiguo y sus copias se quedan allí. Puede eliminarlos más abajo.', // 07a6b60c
        'mrem.renew.confirm': 'Iniciar un almacén nuevo', // 19e77d65
        'mrem.renew.done': 'El almacén nuevo se crea cuando le toque el turno al buzón', // e1cfa7da
        'mrem.renew.failed': 'No se inició ningún almacén nuevo.', // 5ce0a713
        'mrem.over': 'Eliminar allí y empezar de nuevo…', // 4c728fac
        'mrem.over.title': '¿Eliminar el almacén de {address} en “{place}” y empezar de nuevo?', // b04ae630
        'mrem.over.message': 'El archivo de ajustes de allí está vacío, así que las copias no se pueden abrir. Cuando le toque el turno, se elimina la carpeta del buzón en la ubicación; después se envía una vez más el buzón completo a un almacén nuevo.', // d2bcc830
        'mrem.over.lost': 'Copias allí: {n}. Después ya no se podrán recuperar, aunque aparezca el archivo de ajustes', // 648d80b5
        'mrem.over.kept': 'Las copias de todos los demás buzones de la ubicación', // 909bc1a6
        'mrem.over.confirm': 'Eliminar y empezar de nuevo', // 78b2102c
        'mrem.over.done': 'El almacén se elimina y se empieza de nuevo cuando le toque el turno al buzón; esta página se actualiza por sí sola', // 1f4dcd51
        'mrem.own': 'Este servidor continúa allí…', // 58b97e8b
        'mrem.own.hint': 'Algunas de las copias de allí no las envió este servidor. Si ningún otro servidor las usa, pueden contar como propias de este; entonces se vuelven a limpiar las antiguas y se pueden eliminar desde aquí.', // b4b391a5
        'mrem.own.title': '¿Debe continuar este servidor con las copias de allí?', // c4e851b9
        'mrem.own.message': 'A partir de entonces todas las copias de allí cuentan como propias de este servidor, para todos los buzones de esta página. Para no perder ninguna, inicie en su lugar un almacén nuevo.', // 0e21d047
        'mrem.own.first': 'Asegúrese de que ningún otro servidor siga enviando allí: desactive la copia remota en el otro o inicie en él un almacén nuevo.', // 47bdef5f
        'mrem.own.lostDay': 'De varias copias del mismo día, todas menos la última, sea cual sea el servidor que la envió', // cf7ef6ba
        'mrem.own.lostOld': 'Las copias que superen los días y las semanas fijados arriba, después del próximo envío', // 73f17ce1
        'mrem.own.confirm': 'Continuar con este servidor', // 053b94f7
        'mrem.own.done': 'Las copias de allí ahora cuentan como propias de este servidor', // 23c16b1b
        'mrem.own.failed': 'No se cambió nada.', // 54ca5460
        'mrem.left': 'Copias que se quedan allí', // eb65f78a
        'mrem.leftHint': 'A estas ya no se les envía nada. Se quedan hasta que usted las elimine.', // d2144c85
        'mrem.left.deleted': 'Se eliminó el buzón', // 476e77a3
        'mrem.left.retired': 'Un almacén más reciente ocupó su lugar', // e8f3d174
        'mrem.left.off': 'El envío allí está desactivado', // 3456f5ad
        'mrem.left.removing': 'Eliminándose allí', // 616674bb
        'mrem.left.remove': 'Eliminar allí…', // 29a94897
        'mrem.left.title': '¿Eliminar las copias de {address} en “{place}”?', // 519d78c6
        'mrem.left.message': 'Esto no se puede deshacer.', // b545dd16
        'mrem.left.lost': 'Copias allí: {n}, con todos los mensajes que solo están en ellas', // faf20db8
        'mrem.left.kept': 'El buzón y las copias nocturnas de este servidor', // f34a38de
        'mrem.left.keptDeleted': 'Lo que todavía está en este servidor', // ef7dce71
        'mrem.left.confirm': 'Eliminar las copias', // cee6b6ca
        'mrem.left.done': 'Las copias se eliminan cuando les toque el turno; esta página se actualiza por sí sola', // a720a843
        'mrem.left.failed': 'No se eliminó nada.', // eda0cd63
        'mrem.left.foreign': 'Algunas de estas copias no las envió este servidor. No se eliminan desde aquí.', // cc020cfc
        'mrem.unlist': 'Quitar de la lista…', // 0b4784ac
        'mrem.unlist.title': '¿Quitar de esta lista las copias de {address} en “{place}”?', // 10c4f894
        'mrem.unlist.foreign': 'Algunas de las copias de allí no las envió este servidor. Solo desaparece esta línea; en la ubicación no se elimina nada.', // 7c052798
        'mrem.unlist.shared': 'Otra ubicación remota añadida aquí lleva al mismo almacenamiento y usa las mismas copias. Solo desaparece esta línea; allí no se elimina nada.', // ecbec868
        'mrem.unlist.kept': 'Las {n} copias de allí', // 2bf5244f
        'mrem.unlist.confirm': 'Quitar de la lista', // 7b4c6a5c
        'mrem.unlist.done': 'La línea desaparece cuando le toque el turno; esta página se actualiza por sí sola', // 997bb1a8
        'mrem.unlist.failed': 'No se cambió nada.', // 54ca5460
        'mrem.along': 'Enviar allí también el correo', // d08ff597
        'mrem.alongHint': 'Los buzones se copian una vez al día y se conservan tantos días y semanas como se indica arriba. Puede cambiarlo después en Copias del correo.', // d8a8654a
        'mrem.why.engine_missing': 'El programa que envía las copias ya no está en este servidor.', // 9fbe8c72
        'mrem.next.engine_missing': 'Pulse “Instalar de nuevo” en Servidor, Copias del correo, Copia remota.', // bbf52eff
        'mrem.why.engine_unsupported': 'El programa necesario es demasiado antiguo en los paquetes de este sistema o no figura en ellos.', // 62c21323
        'mrem.next.engine_unsupported': 'Funciona en Debian 13, Ubuntu 26.04 y posteriores: cuando el servidor tenga uno de ellos, actívelo aquí.', // be28d5c8
        'mrem.why.engine_no_package': 'Las fuentes de paquetes propias de este sistema no ofrecen el programa. CelikPanel no lo obtiene de ningún otro sitio.', // 87f57bf6
        'mrem.next.engine_no_package': 'Active las fuentes de paquetes oficiales del sistema (en Ubuntu, la sección “universe”) y después pulse “Instalar de nuevo”.', // d4ca60c5
        'mrem.why.engine_install_failed': 'No se pudo instalar el programa.', // cbcbe1d5
        'mrem.next.engine_install_failed': 'El detalle técnico indica por qué. Corríjalo y después pulse “Instalar de nuevo”.', // 73c3e2c3
        'mrem.why.engine_box': 'No se pudo iniciar el programa en el espacio cerrado en el que trabaja.', // 9532f16f
        'mrem.next.engine_box': 'El detalle técnico de la página del administrador indica por qué.', // f6b99d4a
        'mrem.why.engine_memory': 'El programa necesitó más memoria de la que puede usar, que es como máximo la mitad de la del servidor.', // ab0cc354
        'mrem.next.engine_memory': 'Amplíe la memoria del servidor o elimine del buzón el correo que ya no se necesite.', // b71c4cf5
        'mrem.why.engine_failed': 'El programa terminó con un error.', // f37db234
        'mrem.next.engine_failed': 'Si ocurre todos los días, el detalle técnico de la página del administrador indica por qué.', // ac39ba62
        'mrem.why.engine_busy': 'En ese momento se estaba trabajando en otra copia.', // 8b918faf
        'mrem.next.engine_busy': 'Continúa por sí solo.', // 34f24268
        'mrem.why.remote_no_local_copy': 'Este buzón todavía no tiene ninguna copia nocturna en este servidor.', // dea1beb9
        'mrem.next.remote_no_local_copy': 'Se envía después de la próxima noche.', // 896c1339
        'mrem.why.remote_copy_changed': 'La copia nocturna dejó paso a otra más reciente mientras se enviaba.', // d6ab69bc
        'mrem.next.remote_copy_changed': 'La más reciente se envía por sí sola.', // 0be95c27
        'mrem.why.remote_store_missing': 'La carpeta con las copias de este buzón ya no está en la ubicación, aunque se enviaron copias allí.', // 80cabad7
        'mrem.next.remote_store_missing': 'Si se cambió de sitio, devuélvala al suyo. Si ya no existe, inicie un almacén nuevo.', // d3a413a1
        'mrem.why.remote_store_other': 'En la carpeta de este buzón hay un almacén distinto del que creó este servidor.', // c2466da8
        'mrem.next.remote_store_other': 'Si se sustituyó, reponga el anterior. Si no, inicie un almacén nuevo.', // 3b7fdd28
        'mrem.why.remote_passphrase': 'La frase de contraseña de la ubicación no abre las copias que hay allí: se cambió allí, fuera de CelikPanel.', // d12588a7
        'mrem.next.remote_passphrase': 'Vuelva a poner a las copias la frase de contraseña de la ubicación; la guía muestra el comando. Si no se conoce la otra, inicie un almacén nuevo; en ese caso, las copias antiguas ya no se podrán abrir.', // 94186fc5
        'mrem.why.remote_store_locked': 'Otro programa ha bloqueado las copias; por ejemplo, alguien que las abrió a mano.', // 63701b82
        'mrem.next.remote_store_locked': 'Si nadie está trabajando con ellas, quite el bloqueo; la guía muestra el comando. CelikPanel nunca quita un bloqueo que no puso.', // a5f9d3f2
        'mrem.why.remote_store_damaged': 'Una parte de las copias de la ubicación ya no se puede leer. Hasta que esto se resuelva, no se añade nada allí.', // 41925e05
        'mrem.next.remote_store_damaged': 'Inicie un almacén nuevo para volver a tener una copia en buen estado. Pregunte al proveedor de almacenamiento qué ocurrió.', // 6e8989fa
        'mrem.why.remote_other_mailbox': 'El almacén de esta carpeta pertenece a otro buzón.', // a165cef9
        'mrem.next.remote_other_mailbox': 'Inicie un almacén nuevo; el otro no se toca.', // be0fa7db
        'mrem.why.remote_not_newest': 'Una copia de allí tiene una fecha posterior a la de la última enviada; probablemente el reloj de este servidor estuvo adelantado en algún momento. Hasta que pase esa fecha no se elimina ninguna copia antigua. El envío continúa.', // 7eefa308
        'mrem.next.remote_not_newest': 'Compruebe el reloj del servidor. Si la fecha queda muy lejos, inicie un almacén nuevo; el antiguo se queda.', // 823c347e
        'mrem.why.remote_foreign_copies': 'Algunas de las copias de allí no las envió este servidor: un clon suyo también envía allí, o este servidor se devolvió a un estado anterior. Por eso no se elimina ninguna copia antigua. El envío continúa.', // 8bd6c48c
        'mrem.next.remote_foreign_copies': 'Si ningún otro servidor las usa, pulse “Este servidor continúa allí…”. Si otro sigue enviando allí, inicie aquí un almacén nuevo.', // b75884eb
        'mrem.why.remote_store_too_large': 'La lista que el almacén de la ubicación lleva de sus copias ha superado los 2 GB que este servidor le concede.', // dbda3302
        'mrem.next.remote_store_too_large': 'Inicie un almacén nuevo; el antiguo y sus copias se quedan allí.', // ed9ec68d
        'mrem.why.engine_disk_low': 'Hay muy poco espacio libre en el disco de este servidor. Los últimos gigabytes se reservan para el correo y las copias nocturnas.', // c3432b83
        'mrem.next.engine_disk_low': 'Libere espacio en el disco. Después, el envío continúa por sí solo; la recuperación de correo la inicia usted de nuevo.', // 651044d7
        'mrem.why.remote_copy_gone': 'La copia elegida ya no está en la ubicación.', // 99261655
        'mrem.next.remote_copy_gone': 'Elija otro día.', // 4bf8910f
        'mrem.why.remote_time_limit': 'Tardó más de lo que se permite en un turno. Lo que ya llegó allí se queda.', // b76eb065
        'mrem.next.remote_time_limit': 'Continúa en el próximo turno.', // 5976212b
        'mrem.why.remote_stopped': 'Se detuvo.', // 10c1ef24
        'mrem.next.remote_stopped': 'Continúa en el próximo turno.', // 5976212b
        'mrem.why.remote_interrupted': 'Entretanto se reinició el panel o el servicio propio del servidor.', // 40e85a3a
        'mrem.next.remote_interrupted': 'Se vuelve a hacer por sí solo.', // c8d8516a
        'mrem.why.remote_no_new_night': 'Este servidor no ha hecho ninguna copia nocturna nueva del buzón en dos días, así que no hay nada nuevo que enviar.', // 02cee7d0
        'mrem.next.remote_no_new_night': 'La página Copias del correo indica por qué no se hizo la copia de la noche.', // 3801aeaf
        'mrem.why.remote_waiting': 'El buzón lleva dos días esperando su turno; los buzones se envían uno tras otro.', // 4cb4721b
        'mrem.next.remote_waiting': 'Continúa por sí solo. Si sigue así, la línea hacia la ubicación es demasiado lenta para tanto correo.', // 284a9ea1
        'mrem.why.remote_unchecked': 'La conexión con la ubicación se cortó mientras se enviaba o se limpiaba algo allí, así que no es seguro que haya llegado todo.', // 5c50c7b3
        'mrem.next.remote_unchecked': 'Las copias de allí se comprueban por sí solas y lo que falte se envía de nuevo.', // c8d7aa7a
        'mrem.why.remote_store_empty': 'El archivo de ajustes del almacén de este buzón en la ubicación está vacío; esto ocurre cuando la ubicación se queda sin corriente mientras escribe. Sin ese archivo, las copias de allí no se pueden abrir, ni siquiera con la frase de contraseña correcta.', // 53120603
        'mrem.next.remote_store_empty': 'Pregunte a quien gestione la ubicación si se puede reponer el archivo “config” de la carpeta del buzón desde una copia de seguridad de allí; en ese caso, el envío continúa por sí solo. Si no, pulse el botón de abajo: el buzón se envía entonces una vez más a un almacén nuevo.', // 8c0ab973
        'mrem.why.DESTINATION_NOT_AVAILABLE': 'Este dominio ya no puede usar la ubicación.', // 7634b35e
        'mrem.next.DESTINATION_NOT_AVAILABLE': 'Elija otra ubicación más arriba o pida a quien la gestione que vuelva a ofrecerla.', // a16088df
        'mrem.why.other': 'No se pudo enviar la copia.', // 152c50a1
        'mrem.next.other': 'Se reintenta por sí solo. Si sigue así, el detalle técnico de la página del administrador indica por qué.', // 67d400df
    },
    mailboxConnection: {
        'mconn.lead': 'Lo que necesita un programa de correo (Outlook, Thunderbird, Apple Mail, un teléfono) para añadir este buzón.', // a9a6c5ba
        'mconn.incoming': 'Correo entrante', // e30976b4
        'mconn.incomingAlt': 'Correo entrante, alternativa', // 15802ede
        'mconn.outgoing': 'Correo saliente', // 14228dd8
        'mconn.password': 'La contraseña es la establecida para este buzón; aquí nunca se muestra. Para establecer una nueva, use “Contraseña…” en la fila del buzón.', // ac48cb5a
        'mconn.passwordReadOnly': 'La contraseña es la establecida para este buzón; aquí nunca se muestra. Solo puede establecer una nueva quien tenga permiso para cambiar el correo de este dominio.', // d595115d
        'mconn.copyAll': 'Copiar todo', // 96e3f09a
        'mconn.copied': 'Copiado.', // d249818e
        'mconn.copiedAll': 'Se copió todo lo anterior, sin la contraseña: péguelo en un mensaje.', // 5a84f15a
        'mconn.copyFailed': 'El navegador no permitió copiar. Seleccione el texto y cópielo a mano.', // 0e26edb0
        'mconn.smtpAuth': 'El correo saliente requiere iniciar sesión con el mismo nombre de usuario y la misma contraseña.', // c7881819
        'mconn.reach.notHere.title': 'Estos ajustes aún no llegan a este buzón', // 484ce589
        'mconn.reach.notHere.why': 'El correo (Postfix y Dovecot) no está instalado en este servidor, así que aquí nada responde a los programas de correo.', // 064a13f9
        'mconn.reach.notHere.next.admin': 'Instale el correo en Componentes.', // 62922d1b
        'mconn.reach.notHere.next.other': 'Pida al administrador del servidor que instale el correo.', // 622c4bfc
        'mconn.reach.notHere.then': 'Esta ventana muestra ajustes que funcionan y se pueden copiar.', // 14df7b79
        'mconn.reach.maybe.title': 'Es posible que estos ajustes no lleguen a este buzón', // 2f053214
        'mconn.reach.nameUnset.why': 'El nombre de correo de este servidor aún no está establecido, así que {name} es solo el nombre habitual, no uno que este servidor haya confirmado.', // cba1f0c5
        'mconn.reach.nameUnset.next.admin': 'Establezca el nombre de correo en la página de ajustes del correo.', // 7c50a11a
        'mconn.reach.nameUnset.next.other': 'Pregunte al administrador del servidor qué nombre de servidor debe usar.', // 46ac84a7
        'mconn.reach.nameUnset.then': 'Esta ventana muestra el nombre de correo del servidor.', // 87c7be8c
        'mconn.reach.unconfirmed.why': '{name} es solo el nombre habitual para este dominio; este servidor no lo eligió ni lo comprobó para el correo.', // 8896efd5
        'mconn.reach.unconfirmed.next.admin': 'Indique como servidor entrante y saliente el nombre de correo propio de este servidor, que se muestra en la página de ajustes del correo.', // 005f3418
        'mconn.reach.unconfirmed.next.other': 'Pregunte al administrador del servidor qué nombre de servidor debe usar.', // 46ac84a7
        'mconn.text.unconfirmed': 'Nota: el nombre de servidor que figura abajo aún no está confirmado. Consulte con quien le dio estos ajustes antes de usarlos.', // 6cc1adb3
        'mconn.text.title': 'Ajustes de correo de {address}', // 4a0df2ac
        'mconn.text.password': 'Contraseña: la que recibió por separado (no está en este mensaje)', // e7edd1f8
        'mconn.text.smtpAuth': '  Inicio de sesión: obligatorio, con el mismo nombre de usuario y la misma contraseña', // c39d307a
    },
    mailboxRecovery: {
        'mrec.title': 'Dirección de recuperación', // 522bf727
        'mrec.mailbox': 'Buzón', // 0a461c04
        'mrec.what': 'Si la persona que usa este buzón olvida la contraseña, se puede enviar un enlace de restablecimiento a esta dirección. Quien lea el correo de esta dirección puede cambiar la contraseña del buzón, así que use una dirección que solo lea esa persona, en otro proveedor o en otro buzón.', // 9b918b74
        'mrec.checking': 'Leyendo la dirección de recuperación…', // af7744f8
        'mrec.readFailed': 'No se pudo leer la dirección de recuperación, así que no se muestra nada. Esto no significa que no haya ninguna. No se cambió nada.', // c93cd7e3
        'mrec.state.none': 'Este buzón no tiene dirección de recuperación. Si se olvida la contraseña, solo usted puede cambiarla, desde aquí.', // 3b712953
        'mrec.state.pending': 'A la espera de confirmación: se envió un enlace a {address} ({time}). La dirección solo funciona después de abrir el enlace (en un plazo de 24 horas). Quién actúa: la persona que lee {address}.', // 8d75f01c
        'mrec.state.confirmed': 'Activa: {address}, confirmada ({time}). La persona puede pedir un enlace de restablecimiento en la página indicada abajo.', // 5bc5fcfd
        'mrec.state.void.transferred': 'Ya no está activa: {address} se estableció antes de que el dominio pasara a otra suscripción o a otro propietario. Establézcala de nuevo (u otra dirección) para usar la recuperación.', // ac9025c2
        'mrec.state.void.local_domain_changed': 'Ya no está activa: el dominio de {address} se quitó de este servidor y se añadió otra vez, así que la dirección puede pertenecer ahora a otra persona. Establézcala de nuevo solo si sigue siendo la persona correcta.', // c32e20e2
        'mrec.address': 'Dirección de recuperación', // 522bf727
        'mrec.addressHint': 'Una dirección que la persona lea, no este mismo buzón.', // efce6a6b
        'mrec.send': 'Guardar y enviar confirmación', // c9076481
        'mrec.resend': 'Enviar de nuevo la confirmación', // a01bb64a
        'mrec.sending': 'Enviando…', // b8ed5279
        'mrec.remove': 'Quitar dirección de recuperación', // 4debbba3
        'mrec.removing': 'Quitando la dirección de recuperación', // 2525e676
        'mrec.removeConfirmTitle': '¿Quitar la dirección de recuperación de {address}?', // c9b99d50
        'mrec.removeConfirmBody': 'Ya no se enviarán enlaces de restablecimiento para este buzón, y los que ya se hayan enviado dejan de funcionar. El buzón y su contraseña no cambian.', // f42ddc4f
        'mrec.removed': 'Se quitó la dirección de recuperación. Los enlaces ya enviados no funcionan.', // a0f8c9e9
        'mrec.nothingToRemove': 'Este buzón ya no tenía dirección de recuperación, así que no se cambió nada.', // 42af4eb5
        'mrec.sent': 'Guardado. Se entregó al sistema de correo un enlace de confirmación para {address}; la dirección funciona después de abrirlo.', // 6f59c902
        'mrec.unchanged': 'Esta dirección ya es la dirección de recuperación confirmada, así que no se cambió nada ni se envió ningún mensaje.', // 281061bf
        'mrec.requestPage': 'Página para una contraseña de buzón olvidada:', // d29e141e
        'mrec.copyPage': 'Copiar la dirección de la página', // bec65b04
        'mrec.noMail.admin': 'Este servidor no puede enviar correo para el panel, así que no se puede confirmar una dirección de recuperación. Haga que el servicio de correo de este servidor responda y después vuelva.', // a1c5d17d
        'mrec.noMail.other': 'Este servidor no puede enviar correo para el panel, así que no se puede confirmar una dirección de recuperación. Pida a su proveedor que corrija el servicio de correo del servidor.', // ffa2b53c
        'mrec.close': 'Cerrar', // 7d9eb7ac
        'mrec.failed': 'No se pudo guardar la dirección de recuperación.', // f42a3cbd
        'mrec.removeFailed': 'No se pudo quitar la dirección de recuperación.', // 3e771ecf
        'mrec.page.requestTitle': '¿Olvidó la contraseña de su buzón?', // b07930d9
        'mrec.page.requestBody': 'Escriba la dirección del buzón. Si tiene una dirección de recuperación confirmada, se envía allí un enlace de restablecimiento. Funciona durante 30 minutos.', // 67ae26e4
        'mrec.page.mailbox': 'Dirección del buzón', // 64e9a020
        'mrec.page.requestSend': 'Enviar enlace', // 708c5d67
        'mrec.page.requestSending': 'Enviando…', // b8ed5279
        'mrec.page.requestDone': 'Si este buzón tiene una dirección de recuperación confirmada, se está enviando allí un enlace de restablecimiento. Mire esa bandeja de entrada (y su carpeta de spam). Si no llega nada, es posible que el buzón no tenga dirección de recuperación: pida a quien gestione su correo que cambie la contraseña.', // 8de8318d
        'mrec.page.confirmTitle': 'Confirmar la dirección de recuperación', // cfe56410
        'mrec.page.confirming': 'Confirmando la dirección…', // 329c424d
        'mrec.page.confirmDone': 'Confirmada. Si se olvida la contraseña de {mailbox}, ahora se puede enviar un enlace de restablecimiento a esta dirección. Se avisó al buzón.', // b303171e
        'mrec.page.resetTitle': 'Elija una contraseña nueva para el buzón', // 726c0161
        'mrec.page.resetFor': 'Buzón: {mailbox}', // e9552ef6
        'mrec.page.password': 'Nueva contraseña', // 3dd9df44
        'mrec.page.repeat': 'Repita la contraseña nueva', // f97c5983
        'mrec.page.mismatch': 'Las dos contraseñas no son iguales.', // bb612d83
        'mrec.page.resetHint': 'Después de guardar, los programas de correo que tengan la sesión iniciada en este buzón se desconectan y piden la contraseña nueva. Se avisa del cambio al buzón.', // 7ddc7e3c
        'mrec.page.save': 'Guardar contraseña', // e86cf7b8
        'mrec.page.saving': 'Guardando…', // 23e39291
        'mrec.page.resetDone': 'La contraseña del buzón se cambió. Inicie sesión en su correo con la contraseña nueva.', // 29457929
        'mrec.page.sessionsNotEnded': 'No se pudo desconectar a los programas de correo que ya tenían la sesión iniciada; dejan de funcionar cuando vuelvan a conectarse.', // b2a05f52
        'mrec.page.sendingPaused': 'Su proveedor mantiene en pausa el envío desde este buzón. Pídale que lo reactive.', // 10818a10
        'mrec.page.sendingResumed': 'El envío desde este buzón, que estaba en pausa por seguridad, vuelve a estar activo.', // 0bca767f
        'mrec.page.sendingResumePending': 'El envío desde este buzón, en pausa por seguridad, se reactiva en unos minutos.', // 13d410cd
        'mrec.page.missing': 'Esta página necesita el enlace de su correo. Abra el enlace exactamente como llegó; si estaba cortado, pida uno nuevo.', // 46c6efd2
        'mrec.page.unknown': 'La respuesta no llegó, así que no se sabe si se guardó el cambio. Pruebe a iniciar sesión en su correo con la contraseña nueva; si no funciona, pida un enlace nuevo.', // 0f333f77
        'mrec.page.newLink': 'Pedir un enlace nuevo', // 7b60613c
        'err.mailbox_recovery_address_invalid': 'La dirección de recuperación no es una dirección de correo válida, así que no se cambió nada. Escriba una dirección completa, como name@example.com.', // 5949d6c7
        'err.mailbox_recovery_address_self': 'Un buzón no puede ser su propia dirección de recuperación, así que no se cambió nada. Use la dirección de otro buzón que la persona lea.', // 5c0ddc42
        'err.mailbox_recovery_too_many': 'Demasiados mensajes de confirmación para este buzón o desde su cuenta, así que no se envió nada. Espere una hora e inténtelo de nuevo.', // 84e47495
        'err.mailbox_recovery_link_invalid': 'Este enlace ya no es válido: se usó, se sustituyó por otro más reciente, caducó o el buzón cambió. No se cambió nada. Pida un enlace nuevo.', // b01eb8db
        'err.mailbox_recovery_login_disabled': 'En este momento no se puede iniciar sesión en este buzón (está suspendido o desactivado), así que no se cambió su contraseña. Consulte con su proveedor.', // 6399e8f0
        'err.mailbox_recovery_result_unknown': 'No se sabe si se estableció la contraseña nueva: el servidor no respondió a tiempo. Pruebe a iniciar sesión con la contraseña nueva; si no funciona, pida un enlace nuevo.', // 4d2accbb
        'err.mailbox_recovery_busy': 'Hay otro cambio de correo en curso en el servidor, así que no se cambió la contraseña y el enlace sigue funcionando. Inténtelo de nuevo dentro de un minuto.', // fc068d05
        'err.mailbox_recovery_mail_not_sent': 'La dirección de recuperación se guardó, pero el sistema de correo del servidor no aceptó el mensaje de confirmación, así que no se envió. Pulse “Enviar de nuevo la confirmación” dentro de unos minutos; si sigue fallando, el administrador comprueba el servicio de correo.', // f0a0191f
    },
    monitoringAlerts: {
        'malert.title': 'Alertas', // f62e9267
        'malert.newCount': '{n} {n|one=nueva|other=nuevas}', // 7dc9378f
        'malert.none': 'Sin alertas en los últimos 30 días. Aquí aparecen los problemas que duran más de {n} {n|one=minuto|other=minutos}.', // 7a6e731e
        'malert.checking': 'Leyendo las alertas…', // 3eeee24a
        'malert.readFailed': 'No se pudieron leer las alertas, así que no se muestra ninguna. Esto no significa que no haya ninguna. No se cambió nada.', // bf98ef54
        'malert.ongoing': 'continúa desde {time}', // 1a55863f
        'malert.ended': '{start} – {end}', // e8a71ac1
        'malert.markSeen': 'Marcar todo como visto', // 02096395
        'malert.seenUnknown': 'No se sabe si se marcaron como vistas. La lista se lee de nuevo y muestra lo que hay en el servidor.', // e821fd37
        'malert.mail.sent': 'Enviada por correo a los administradores con dirección confirmada.', // 45af711b
        'malert.mail.none': 'Mostrada solo aquí: el correo de alertas está desactivado.', // 65c05bf0
        'malert.mail.pending': 'Enviándose por correo…', // 1a90e872
        'malert.mail.suppressed': 'No se envió por correo: el mismo problema ya se envió en las últimas seis horas, en esta hora se enviaron cuatro correos de alerta o todos los administradores eligieron no recibir correo (Mi cuenta → Notificaciones).', // 4d96045b
        'malert.mail.not_confirmed': 'No se envió por correo: ningún administrador ha confirmado todavía una dirección de correo (Ajustes de alertas, más abajo).', // b14e1ae6
        'malert.mail.not_available': 'No se envió por correo: este servidor no tiene ningún sistema de correo al que el panel pueda entregar mensajes.', // 6865924d
        'malert.mail.failed': 'No se envió por correo: el sistema de correo lo rechazó ({detail}). No se vuelve a intentar; la cola de correo muestra por qué.', // b1793ac2
        'malert.panelDown': 'Las alertas proceden de este panel. Mientras el panel o el servidor están detenidos no se muestra ni se envía ninguna, así que use también un comprobador de disponibilidad externo para sus sitios importantes.', // 5e7a2041
        'malert.settings': 'Ajustes de alertas', // 95d9bc24
        'malert.delay': 'Alertar cuando un problema dure más de', // aea076ab
        'malert.minutes': '{n} {n|one=minuto|other=minutos}', // 9a36ae74
        'malert.email': 'Enviar las alertas por correo a los administradores con dirección confirmada', // c84c0652
        'malert.emailTo': 'Las alertas se envían por correo a {n} {n|one=dirección confirmada|other=direcciones confirmadas} de administrador, como máximo cuatro correos por hora.', // 12ee3374
        'malert.emailNone': 'Ningún administrador tiene una dirección de correo confirmada, así que las alertas solo se muestran aquí. Confirme la suya; la próxima alerta se envía por correo.', // 63bf09da
        'malert.emailNoAddress': 'Su cuenta no tiene dirección de correo. Añada una en Mi cuenta y después confírmela aquí.', // 3c217d81
        'malert.emailUnconfirmed': 'Su dirección aún no está confirmada. Confírmela en Mi cuenta con una sola pulsación; a partir de entonces, la próxima alerta se envía a ella.', // 45fc0fcf
        'malert.openAccount': 'Abrir Mi cuenta', // f5c5fb2f
        'malert.mailUnavailable': 'Este servidor no tiene ningún sistema de correo al que el panel pueda entregar mensajes, así que las alertas no se pueden enviar por correo; se muestran aquí. Instalar los componentes de correo (Postfix) hace posible el envío.', // 531b3a3c
        'malert.siteChecks': 'Comprobar cada 5 minutos desde este servidor todos los sitios web alojados', // 285461e6
        'malert.save': 'Guardar ajustes', // 7f3a3b14
        'malert.saved': 'Guardado. La próxima comprobación, en menos de un minuto, usa estos ajustes.', // 6db1a841
        'malert.saveUnknown': 'No se sabe si se guardaron los ajustes. Se leen de nuevo; revíselos antes de volver a guardar.', // a803eb61
        'msvc.title': 'Servicios', // 604dce44
        'msvc.runningSince': 'en ejecución desde {time}', // 1ae02636
        'msvc.running': 'en ejecución', // c071cf5f
        'msvc.notRunning': 'no está en ejecución ({state})', // 0d026873
        'msvc.restarts': '{n} {n|one=reinicio|other=reinicios} en la última hora', // 768d5d66
        'msvc.cpu': 'CPU {value}', // 760659eb
        'msvc.memory': 'memoria {value}', // 9ab43e83
        'msvc.checking': 'La primera lectura llega en el primer minuto tras iniciarse el panel; esta lista se actualiza por sí sola.', // 9091782e
        'msvc.unreadable': 'Ahora mismo no se pudieron leer los servicios del servidor, así que no se muestra su estado. Esto no significa que se hayan detenido. El panel los lee de nuevo cada minuto.', // b737b7fc
        'msvc.notScanned': 'Los componentes todavía no se han comprobado. Abra Componentes una vez; después esta lista se rellena por sí sola.', // 47d408b6
        'msvc.openComponents': 'Abrir Componentes', // 6e8e28b3
        'msite.title': 'Sitios web', // bec8768f
        'msite.hint': 'Cada 5 minutos se solicita la página de inicio de cada sitio desde este mismo servidor. Así no se detectan los problemas que están fuera del servidor (DNS, red); un comprobador de disponibilidad externo sí los detecta.', // 353f0c6b
        'msite.up': 'responde ({status}, {ms} ms)', // 883ed5db
        'msite.down': 'no responde desde {time}: {reason}', // b316b970
        'msite.reason.timeout': 'sin respuesta en 10 segundos', // 35c8fd40
        'msite.reason.refused': 'el servidor web rechazó la conexión', // ea230495
        'msite.reason.tls': 'falló la conexión segura', // e73bb3df
        'msite.reason.closed': 'se cerró la conexión', // 19cd24be
        'msite.reason.http_5xx': 'respondió con un error del servidor', // 9905bef9
        'msite.reason.error': 'falló la solicitud', // 8b006e29
        'msite.certDays': 'certificado: {days|one=queda|other=quedan} {days} {days|one=día|other=días}', // aab85f96
        'msite.certExpired': 'certificado caducado', // 736101c0
        'msite.certInvalid': 'el certificado no es válido para este nombre', // 961554ee
        'msite.noCert': 'sin certificado (HTTP)', // 44442c6f
        'msite.off': 'Las comprobaciones de sitios web están desactivadas (Ajustes de alertas).', // 781f264e
        'msite.waiting': 'La primera comprobación se hace en los cinco minutos siguientes al inicio del panel; esta lista se actualiza por sí sola.', // 63e86233
        'msite.stale': 'última comprobación: {time}', // 4392d980
        'msite.readFailed': 'No se pudieron leer las comprobaciones de sitios web. No se cambió nada.', // 7ddfd31a
        'mmach.net': 'red: entrada {rx}/s · salida {tx}/s', // cb70e574
        'mmach.diskIO': 'lectura {r}/s · escritura {w}/s', // 713dce00
        'mmach.busiest': 'Procesos con más carga ({time}; {value}):', // 303dcaac
        'mmach.snapshotHint': 'Se captura por sí solo cuando la media de 30 segundos llega al 90 %; las marcas del gráfico indican cuándo.', // 871043f9
    },
    notifications: {
        'notif.title': 'Notificaciones', // 78801183
        'notif.needsAction': 'Requieren su intervención', // 9e59007e
        'notif.forInfo': 'Para su información', // ef1c63df
        'notif.readFailed': 'No se pudieron leer sus notificaciones, así que no se muestra ninguna. Esto no significa que no haya ninguna. No se cambió nada.', // 71b69c46
        'notif.open': 'Abrir la página para corregirlo', // 81bec96c
        'notif.openInfo': 'Abrir', // ed077f3d
        'notif.seen': 'Marcar como visto', // 20383a22
        'notif.seenAll': 'Marcar todo como visto', // 02096395
        'notif.alerts': 'Hay {n} alertas de supervisión abiertas en este servidor.', // e5c1c3cb
        'notif.alertsOne': 'Hay 1 alerta de supervisión abierta en este servidor.', // cd537090
        'notif.alertsOpen': 'Abrir Supervisión', // 19ef7c4d
        'notif.emailedNote': 'También se envían por correo según lo que eligió en Mi cuenta → Notificaciones.', // 9a0cf733
        'notif.prefs.title': 'Notificaciones por correo', // 02e56890
        'notif.prefs.desc': 'Todos los avisos se muestran siempre en el panel. Elija cuáles se le envían también por correo.', // 13c273da
        'notif.prefs.all': 'Todo', // 75304cf7
        'notif.prefs.allHint': 'Todos los avisos sobre su cuenta y lo que usted gestiona.', // 6d67a60c
        'notif.prefs.action': 'Solo lo que requiere mi intervención', // 8aec57ff
        'notif.prefs.actionHint': 'Solo los avisos en los que es usted quien actúa (por ejemplo, un límite que aumentar o una fecha de fin que ampliar).', // 7a8b1472
        'notif.prefs.none': 'Nada', // 67e1bca0
        'notif.prefs.noneHint': 'Sin correo. Los avisos se ven solo aquí, en el panel.', // 00afe3eb
        'notif.prefs.extra': 'Enviar también a (opcional)', // 78d40c20
        'notif.prefs.extraHint': 'Otra dirección que recibe el mismo correo, por ejemplo la de un servicio de soporte compartido. Deje el campo vacío si no quiere ninguna.', // bd76ef08
        'notif.badEmail': 'Escriba una dirección de correo completa o deje el campo vacío.', // d260c14b
        'notif.prefs.saved': 'Se guardó su elección sobre el correo.', // c571da3a
        'notif.prefs.failed': 'No se pudo guardar su elección sobre el correo, así que no cambió nada.', // 38958a35
        'notif.prefs.checking': 'Leyendo su elección sobre el correo…', // 0101957b
        'notif.prefs.readFailed': 'No se pudo leer su elección sobre el correo. No se cambió nada; inténtelo de nuevo.', // 0f1206d2
        'notif.prefs.noOwnEmail': 'Su cuenta no tiene dirección de correo, así que solo recibe correo la dirección adicional (si la hay). Añada su dirección en la sección Correo electrónico de esta página.', // a075b11c
        'notif.prefs.noMail': 'Este servidor todavía no puede enviar correo, así que los avisos solo se muestran en el panel. Quién actúa: el administrador configura el correo; después, el envío empieza por sí solo.', // 280aa1b1
        'notif.prefs.impersonating': 'Está navegando como esta persona: su elección sobre el correo solo puede cambiarla ella, así que se muestra, pero no se puede guardar aquí.', // 52b08a65
        'notif.admin.title': 'Ajustes de notificaciones de todo el servidor', // 9ebf6ea8
        'notif.admin.desc': 'Para todo el servidor. Cada persona sigue eligiendo arriba qué correo recibe.', // b31e3d5c
        'notif.admin.expiry': 'Avisar antes de que termine una suscripción', // 362a6c35
        'notif.admin.expiryHint': 'Se avisa al cliente, a su revendedor y a usted con estos días de antelación a la fecha de fin, y otra vez en el último día. En la fecha de fin se suspenden todos los servicios de la suscripción; no se elimina nada.', // 14456d89
        'notif.admin.days': '{n} {n|one=día|other=días} antes', // 8cd0d7bf
        'notif.admin.extraTitle': 'Dirección adicional por tipo de evento (opcional)', // 7f92c21a
        'notif.admin.extraHint': 'Una copia de cada evento va a esta dirección, sea cual sea la elección de cada persona. Deje el campo vacío si no quiere ninguna.', // aa9966d9
        'notif.admin.group.monitoring': 'Alertas de supervisión', // 1efd635f
        'notif.admin.group.account': 'Avisos de cuentas y uso', // 39596b3e
        'notif.admin.group.security': 'Eventos de seguridad', // 774b6e0e
        'notif.admin.saved': 'Se guardaron los ajustes de notificaciones.', // 23f6c464
        'notif.admin.failed': 'No se pudieron guardar los ajustes de notificaciones, así que no cambió nada.', // 3e5aa49c
        'notif.admin.checking': 'Leyendo los ajustes de notificaciones…', // c1badce8
        'notif.admin.readFailed': 'No se pudieron leer los ajustes de notificaciones. No se cambió nada; inténtelo de nuevo.', // 9350e867
    },
    panelSessions: {
        'psess.own.title': 'Sesiones iniciadas', // 4754732d
        'psess.own.desc': 'Todos los navegadores en los que esta cuenta tiene la sesión iniciada. Si no reconoce alguno, ciérrele la sesión y cambie su contraseña: al cambiarla se cierran todas las sesiones.', // 936e82a8
        'psess.checking': 'Leyendo las sesiones…', // 0cbeb96a
        'psess.readFailed': 'No se pudieron leer las sesiones, así que no se muestra ninguna. Esto no significa que no haya ninguna. No se cambió nada.', // 13147fac
        'psess.current': 'Este navegador', // 101f4d95
        'psess.unknownBrowser': 'Navegador desconocido', // 7bcdf756
        'psess.lastUsed': 'Último uso: {time}', // 31250977
        'psess.notUsedYet': 'Sin uso desde esta actualización del panel', // 196e4bb5
        'psess.signedIn': 'Inicio de sesión: {time}', // dbb5ff91
        'psess.from': 'desde {address}', // 60a3a9ca
        'psess.openedBy': 'Abierta por {name} con “Entrar como”', // 5846ff37
        'psess.end': 'Cerrar', // f4db1e48
        'psess.endOthers': 'Cerrar todas las demás sesiones', // 8500e562
        'psess.endConfirm.title': '¿Cerrar esta sesión?', // 2a445dc0
        'psess.endConfirm.text': 'El navegador que la usa queda sin sesión en su próximo paso y debe iniciarla de nuevo. No cambia nada más.', // b55c1bd7
        'psess.endOthersConfirm.title': '¿Cerrar todas las demás sesiones?', // 7fa817ea
        'psess.endOthersConfirm.text': 'Se cierra la sesión de todos los demás navegadores que usan esta cuenta. Este navegador conserva la suya.', // c3abed1a
        'psess.ending': 'Cerrando la sesión', // 4175405a
        'psess.ended': 'Se cerró la sesión.', // 266dcb76
        'psess.endedMany': '{n} {n|one=sesión cerrada|other=sesiones cerradas}.', // e6fb1c9b
        'psess.failed': 'No se pudo cerrar la sesión.', // 42e9a0a4
        'psess.idleNote': 'Una sesión que no se usa durante {n} {n|one=minuto|other=minutos} se cierra por sí sola.', // fcc51ef5
        'psess.impersonating': 'Ha entrado como otra cuenta: se muestran sus sesiones, pero solo la propia cuenta puede cerrarlas.', // 964dbb79
        'psess.onlyThis': 'Solo este navegador tiene la sesión iniciada.', // e8603b02
        'psess.all.title': 'Sesiones activas del panel (todas las cuentas)', // e7e5cc33
        'psess.all.desc': 'Quién tiene ahora la sesión iniciada en este panel. Al cerrar una sesión, ese navegador queda fuera; para impedir que alguien vuelva a entrar, cambie también su contraseña o suspenda la cuenta.', // 329f7314
        'psess.all.none': 'No hay ninguna otra sesión activa.', // 215d3aee
        'psess.customers.title': 'Sesiones de sus clientes', // 7e4a55ab
        'psess.customers.desc': 'Dónde tienen ahora la sesión iniciada sus clientes y los miembros de sus equipos. Al cerrar una sesión, ese navegador queda fuera; para impedir que alguien vuelva a entrar, cambie también su contraseña o suspenda la cuenta.', // a3af5404
        'psess.customers.none': 'Ninguno de sus clientes tiene ahora la sesión iniciada.', // 103eb121
        'psess.role.admin': 'administrador', // 4194d170
        'psess.role.reseller': 'revendedor', // f5a46d56
        'psess.role.customer': 'cliente', // b6c45863
        'pacc.title': 'Acceso al panel', // 161b1b54
        'pacc.desc': 'Cuánto tiempo permanece iniciada una sesión sin uso y desde qué direcciones pueden iniciar sesión los administradores. La lista de direcciones no afecta a clientes ni revendedores.', // 763e0f1b
        'pacc.checking': 'Leyendo los ajustes de acceso al panel…', // d27faaf7
        'pacc.readFailed': 'No se pudieron leer los ajustes de acceso al panel. No se cambió nada.', // c2c4e117
        'pacc.idle': 'Cerrar la sesión tras este tiempo sin uso', // 511e25c9
        'pacc.idleHint': 'Escribir, hacer clic y realizar cambios cuentan como uso; que las páginas se actualicen por sí solas, no.', // 95543c31
        'pacc.minutes': '{n} {n|one=minuto|other=minutos}', // 9a36ae74
        'pacc.hours': '{n} {n|one=hora|other=horas}', // e2f49aad
        'pacc.list': 'Direcciones de administrador', // ebd0d844
        'pacc.listHint': 'Una dirección IP o red por línea (por ejemplo, 203.0.113.7 o 203.0.113.0/24). Vacío: los administradores pueden iniciar sesión desde cualquier lugar.', // c27c8eed
        'pacc.yourAddress': 'Su dirección actual: {address}', // 21dd5837
        'pacc.addMine': 'Añadir mi dirección', // 7d096d1d
        'pacc.mineMissing': 'Su dirección no está en la lista. Guardar lo dejaría sin acceso, así que el panel no lo permite: añada antes su dirección.', // 0a3037f5
        'pacc.loopback': 'El propio servidor (127.0.0.1, ::1) siempre está permitido, así que un túnel SSH siempre funciona.', // c4a68c57
        'pacc.recovery.title': 'Si se queda sin acceso', // 64638c22
        'pacc.recovery.text': 'En el servidor, como root, ejecute el primer comando: los administradores pueden entonces iniciar sesión desde cualquier dirección hasta que usted ejecute el segundo. O abra un túnel SSH al servidor e inicie sesión en https://localhost con el puerto del panel.', // bd8f26dd
        'pacc.recovery.open': 'El archivo de recuperación existe en el servidor, así que la lista de direcciones no se aplica ahora: los administradores pueden iniciar sesión desde cualquier lugar. Quítelo cuando termine:', // e927f143
        'pacc.save': 'Guardar', // 1509f561
        'pacc.saved': 'Acceso al panel guardado.', // b63e2849
        'pacc.failed': 'No se guardó el acceso al panel.', // b1576456
        'pacc.impersonating': 'Ha entrado como otra cuenta; vuelva a la suya para cambiar el acceso al panel.', // 64510842
    },
    programVirusScan: {
        'progscan.title': 'Análisis de virus de los archivos subidos', // e0c56d36
        'progscan.switch': 'Este programa puede hacer analizar los archivos subidos en busca de virus', // e6ef52f2
        'progscan.off': 'Desactivado: CelikPanel no deja pasar este programa al antivirus de este servidor. Si consulta en la dirección que da el panel, el servidor rechaza la conexión al momento. Nada más cambia para él.', // 466df02b
        'progscan.on': 'Activado: el propio programa envía un archivo al antivirus y decide qué hacer con la respuesta. Esta opción por sí sola no analiza los archivos del sitio.', // 1d6699c4
        'progscan.account': 'El permiso vale para todo lo que se ejecuta con la cuenta de este sitio web: su programa, su PHP y sus tareas programadas.', // e4ece23c
        'progscan.restart': 'Al guardar, el programa se reinicia si está en marcha; deja de responder un momento.', // 61a012c2
        'progscan.address': 'La dirección del antivirus', // 03077c88
        'progscan.socket': 'Socket', // a06def07
        'progscan.variable': 'El programa encuentra esta dirección en la variable {name}.', // 77e4fd22
        'progscan.ownVariable': 'La variable {name} se puso a mano para este programa. Ese valor se mantiene y es el que usa el programa; guardar aquí no lo reinicia. Para usar la dirección de arriba, quite su valor.', // 541edbc8
        'progscan.protocol': 'La dirección habla el protocolo de clamd: PING, VERSION e INSTREAM. Un archivo puede tener hasta {mb} MB; a uno mayor se le responde «size limit exceeded».', // 66c47699
        'progscan.answers': 'El antivirus responde ({program}).', // dde73b39
        'progscan.checking': 'Leyendo el análisis de virus…', // 4b14cc32
        'progscan.unread': 'No se pudo leer si este programa puede consultar el antivirus. El programa funciona como antes.', // ac693ac9
        'progscan.serverUnread': 'No se pudo leer lo que vale en el servidor; la elección de arriba es la guardada.', // 45063820
        'progscan.again': 'Leer de nuevo', // d8cb92fa
        'progscan.notApplied': 'La elección guardada todavía no vale en el servidor.', // 25b00698
        'progscan.byOwner': 'El administrador del servidor permitió a mano la cuenta de este sitio web; por eso su programa puede consultar al antivirus aunque la opción esté desactivada. Solo el administrador puede retirar ese permiso.', // de6ff99d
        'progscan.byOwnerLine': 'Quite la línea de la cuenta de la lista en el servidor:', // 607ee6b9
        'progscan.apply': 'Reintentar', // d8b8392e
        'progscan.none': 'Este servidor no tiene antivirus, así que al programa se le responde «no disponible» al momento. El programa en sí funciona con normalidad. Cuando el administrador del servidor instale {program} en Componentes, valdrá por sí sola; aquí no hay que volver a guardar nada.', // 9ad95f4c
        'progscan.install': 'Instalar {program}', // 3c07122f
        'progscan.getsReady': 'El antivirus se está preparando ({program}). Responderá por sí solo dentro de un rato; usted no tiene que hacer nada. Hasta entonces, al programa se le responde «no disponible».', // 008b6505
        'progscan.stopped': 'El antivirus no está en marcha ({program}), así que al programa se le responde «no disponible» al momento. El administrador del servidor lo inicia en su página de Componentes; aquí no hay que volver a guardar nada.', // 6c1cfbc9
        'progscan.openScanner': 'Abrir la página de {program}', // 029ed118
        'progscan.scannerUnknown': 'No se pudo leer ahora mismo si el antivirus responde.', // 63ecc65c
        'progscan.doorOff': 'El acceso de CelikPanel al antivirus se desactivó a mano en este servidor; por eso no se deja pasar al programa. El administrador del servidor lo vuelve a activar.', // b61d01e5
        'progscan.doorClosed': 'El antivirus está en marcha, pero el acceso a él no responde. Se vuelve a iniciar por sí solo cada pocos segundos; si esta línea sigue aquí, el administrador del servidor mira la causa.', // ac0916bd
        'progscan.asRoot': 'Ejecute en el servidor:', // 2138f375
        'progscan.progress': 'Análisis de virus de los archivos subidos · {name}', // e0cc38e3
        'progscan.step.save': 'Guardando la elección', // 34706d9f
        'progscan.step.server': 'Aplicándola en el servidor', // ecd754f3
        'progscan.step.restart': 'Reiniciando el programa si está en marcha', // d894aef2
        'progscan.done.on': 'El programa ya puede consultar el antivirus.', // d56a48a8
        'progscan.done.off': 'El programa ya no pasa al antivirus.', // 11a5c8b1
        'progscan.done.restarted': 'Se reinició.', // 1392b31f
        'progscan.lost': 'El servidor no respondió. La página se vuelve a leer y muestra la elección guardada.', // 997f2c44
        'err.PROGRAM_VIRUS_SCAN': 'La elección no se guardó. La página muestra lo que está guardado ahora.', // e32daf4d
        'err.PROGRAM_VIRUS_SCAN.invalid_request': 'La elección no se guardó: la solicitud estaba incompleta. Recargue la página y guarde de nuevo.', // 6063c8fb
        'err.PROGRAM_VIRUS_SCAN.not_allowed': 'La elección no se guardó: solo el administrador del servidor puede cambiarla.', // d1ad14f7
        'err.PROGRAM_VIRUS_SCAN.no_program': 'La elección no se guardó: este sitio web ya no tiene programa.', // cf0b2ae3
        'err.PROGRAM_VIRUS_SCAN.busy': 'La elección no se guardó: otra operación de este programa sigue en curso. Termina por sí sola; guarde de nuevo después.', // 8ce6f439
        'err.PROGRAM_VIRUS_SCAN.server_unknown': 'La elección está guardada, pero el servidor no respondió, así que no se sabe si ya vale allí. La página lo muestra en cuanto el servidor responda. Si el programa estaba en marcha, reinícielo con su propio botón para que conozca el cambio.', // 6b3ad065
        'err.PROGRAM_VIRUS_SCAN.server_refused': 'La elección está guardada, pero el servidor no pudo aplicarla. La página muestra «Reintentar»; si vuelve a fallar, avise al administrador del servidor.', // 4bec7625
        'err.PROGRAM_VIRUS_SCAN.restart': 'La elección está guardada y vale en el servidor, pero el programa no se pudo reiniciar, así que todavía no conoce el cambio. Reinícielo con su propio botón.', // e9e6b5f2
    },
    saveWords: {
        'pendingOne': '1 cambio sin guardar. Nada cambia hasta que pulse Guardar.', // 8580bb2b
        'pending': '{n} cambios sin guardar. Nada cambia hasta que pulse Guardar.', // 87b5907e
        'pendingSome': 'Cambios sin guardar. Nada cambia hasta que pulse Guardar.', // 108687e4
        'save': 'Guardar', // 1509f561
        'saving': 'Guardando…', // 23e39291
        'savingNow': 'Se están guardando sus cambios.', // 37ad52ca
        'discard': 'Descartar', // eb1a70e3
        'changed': 'Cambiado', // 2a6141e4
        'changedFrom': 'Cambiado: {from} → {to}', // a1f10ea6
        'on': 'activado', // b8d31e85
        'off': 'desactivadas', // b4dc66dd
        'moved': 'Esto se cambió en el servidor mientras usted lo editaba; ahora es {value}. Al guardar, su elección lo sustituye.', // 6d33cc0f
        'takeServer': 'Usar el valor del servidor', // c4bf04dd
        'stale': 'Guardar está desactivado hasta que los ajustes se hayan leído de nuevo.', // b1e07744
        'unknown': 'La conexión se cortó antes de que llegara la respuesta, así que no se sabe si se guardó. No se envió nada por segunda vez y sus cambios siguen aquí. Revise los ajustes actuales antes de volver a guardar.', // 97debf4c
        'leaveTitle': '¿Salir sin guardar?', // 2190d03a
        'leaveLostOne': '1 cambio de esta página que no se guardó', // be11e09b
        'leaveLost': '{n} cambios de esta página que no se guardaron', // 776e6cad
        'leaveLostSome': 'Los cambios de esta página que no se guardaron', // 61cc39cb
        'leaveKept': 'Todo lo que hay en el servidor queda como estaba; no se guarda nada.', // f1079493
        'leave': 'Salir sin guardar', // b732dc57
        'stay': 'Seguir en esta página', // 3fcb2a5c
        'partTitle': '¿Cerrar sin guardar?', // e30d18d0
        'partLostOne': 'Esta parte tiene 1 cambio sin guardar', // 22e2db6d
        'partLost': 'Esta parte tiene {n} cambios sin guardar', // 83d4b6b1
        'partLostSome': 'Esta parte tiene cambios sin guardar', // ea18b752
        'partClose': 'Cerrar sin guardar', // bb5e6ee5
        'partStay': 'Mantenerla abierta', // 0575b4ad
        'lostMark': 'Se pierde:', // 6ae8c5bd
        'keptMark': 'Se conserva:', // 53098cd0
    },
    serverMaintenance: {
        'mclock.title': 'Hora del servidor', // c481efea
        'mclock.desc': 'La hora que lleva este servidor, su zona horaria y si un servicio de hora la mantiene correcta. De ella dependen los certificados, el correo y las tareas programadas.', // bb4ff2b9
        'mclock.checking': 'Leyendo el reloj del servidor…', // 5e3a34f0
        'mclock.failed': 'No se pudo leer el reloj del servidor, así que no se muestra nada. No se cambió nada.', // 9f6014d5
        'mclock.again': 'Leer de nuevo', // d8cb92fa
        'mclock.now': 'Hora del servidor: {time}', // ed117d57
        'mclock.zone': 'Zona horaria: {zone} (UTC{offset})', // 065dc8b8
        'mclock.zoneUnknown': 'Zona horaria: el sistema no indica su nombre (UTC{offset})', // d5e19bec
        'mclock.booted': 'En marcha desde: {time}', // 867f6785
        'mclock.synced': 'Un servicio de hora sincroniza el reloj.', // 212c2325
        'mclock.notSynced': 'Ningún servicio de hora mantiene correcto este reloj, así que puede desajustarse. En ese caso los certificados pueden fallar (“aún no es válido”) y el correo puede ser rechazado. Usted, el administrador: active la sincronización de la hora desde un terminal con `sudo timedatectl set-ntp true`; en unos minutos, `timedatectl` muestra “System clock synchronized: yes”.', // 17941319
        'mclock.syncUnknown': 'No se pudo leer si un servicio de hora mantiene correcto este reloj. Compruébelo desde un terminal con `timedatectl`.', // 666e5d36
        'mclock.zoneHint': 'La zona horaria se cambia desde un terminal con `sudo timedatectl set-timezone <Region/City>`; nada de lo que se ejecuta en el servidor depende del panel para eso.', // 4eb9e05c
        'mproc.title': 'Procesos con más carga', // b926f1d2
        'mproc.desc': 'Los {n} procesos que más tiempo de procesador usaron durante un segundo y los {n} que más memoria usan, leídos ahora. Solo se muestran el nombre del programa y su usuario, nunca su línea de comandos.', // b4b84f51
        'mproc.checking': 'Midiendo los procesos durante un segundo…', // f6d30a5f
        'mproc.failed': 'No se pudieron leer los procesos, así que no se muestra ninguno. No se cambió nada.', // 48d918d9
        'mproc.again': 'Medir de nuevo', // 31794226
        'mproc.byCPU': 'Por procesador', // 10690385
        'mproc.byMemory': 'Por memoria', // abd3427b
        'mproc.cpu': '{value} % de CPU', // b6939d7f
        'mproc.total': 'En este servidor se ejecutan {n} {n|one=proceso|other=procesos} ({cpus} {cpus|one=procesador|other=procesadores}).', // d1db1969
        'mproc.hidden': 'Este servidor oculta al panel los procesos de otros usuarios (la opción hidepid de /proc), así que una lista aquí solo mostraría los del propio panel. Usted, el administrador: véalos desde un terminal con `sudo top` o `ps aux --sort=-%cpu | head -20`.', // 87a89c01
        'mproc.empty': 'Ningún proceso usó el procesador en ese segundo.', // e58d84e7
        'mproc.colName': 'Programa', // 90920d93
        'mproc.colUser': 'Usuario', // b512d97e
        'mproc.colValue': 'Uso', // c36d819e
        'mproc.noKill': 'Para detener un proceso, reinicie su servicio en la página Componentes o use `sudo kill <PID>` desde un terminal.', // fc9c58ce
        'mreboot.title': 'Reiniciar el servidor', // 976274f6
        'mreboot.desc': 'Reinicia el sistema operativo, por ejemplo después de actualizar el kernel. Todos los sitios, buzones y bases de datos, y este panel, se detienen uno o dos minutos y vuelven a iniciarse por sí solos.', // f10aa479
        'mreboot.button': 'Reiniciar el servidor…', // eea4f05e
        'mreboot.confirmTitle': '¿Reiniciar este servidor ahora?', // 10b2b806
        'mreboot.confirmMessage': 'Todos los sitios web, servicios de correo y bases de datos, y este panel, se detienen uno o dos minutos y después vuelven a iniciarse por sí solos.\nSe pierde el trabajo sin guardar de otras sesiones o de otras pestañas del navegador.\nEl reinicio se rechaza mientras haya en curso una actualización, una copia de seguridad u otro cambio.', // acb3c3f2
        'mreboot.confirm': 'Reiniciar ahora', // 09af1002
        'mreboot.progress': 'Reiniciando el servidor', // f3ebc66e
        'mreboot.step.check': 'Comprobando que no haya en curso ninguna actualización, copia de seguridad ni otro cambio', // c658e338
        'mreboot.step.record': 'Anotando el reinicio en el registro de acciones', // 912107fd
        'mreboot.step.schedule': 'Pidiendo al servidor que se reinicie', // 5e516676
        'mreboot.step.down': 'Esperando a que el servidor se detenga', // 848388b3
        'mreboot.step.up': 'Esperando a que el servidor vuelva a iniciarse', // 94416c06
        'mreboot.step.verify': 'Comprobando que el servidor volvió a iniciarse', // f93f16fe
        'mreboot.downNote': 'El servidor está deteniendo sus servicios. Nadie tiene que hacer nada.', // 549a21e1
        'mreboot.upNote': 'Vuelve en unos {seconds} s. Nadie tiene que hacer nada; esta ventana espera.', // 69467838
        'mreboot.upLate': 'Tarda más de lo habitual (puede deberse a una comprobación del disco o a un arranque lento). Todavía nadie tiene que hacer nada; esta ventana sigue esperando.', // 3ac6e957
        'mreboot.done': 'El servidor se reinició y el panel responde de nuevo (en ejecución desde {time}).', // d736b747
        'mreboot.doneUnverified': 'El panel responde de nuevo después de detenerse, así que el servidor se reinició. No se pudo leer la hora de arranque; inicie sesión de nuevo si se le pide.', // 0dc6a903
        'mreboot.refused': 'El servidor no se reinició.', // eeae7615
        'mreboot.notRestarted': 'El servidor no se reinició: el panel siguió respondiendo y la hora de arranque no cambió. No se cambió nada más. Inténtelo de nuevo; si vuelve a ocurrir, reinicie desde un terminal con `sudo systemctl reboot` y consulte después `sudo journalctl -b -1 -n 50`.', // e07ee54d
        'mreboot.noReturn': 'El servidor lleva {minutes} {minutes|one=minuto|other=minutos} sin responder, así que no se sabe si volvió a iniciarse. Usted, el propietario: abra la consola de este servidor en su proveedor y mire qué aparece en la pantalla (puede retenerlo una comprobación del disco, una pregunta de arranque o un problema de red). Esta página vuelve a funcionar cuando el servidor responda.', // fa8cc418
        'mreboot.lost': 'Se perdió la respuesta a la solicitud de reinicio, así que no se sabe si el servidor se está reiniciando. Todavía nadie tiene que hacer nada: espere dos minutos y recargue esta página; la tarjeta de reinicios y la hora del servidor indican cuándo arrancó por última vez.', // 9432febc
        'mcert.title': 'Certificados de este servidor', // f13d1acc
        'mcert.desc': 'Todos los certificados que usa este servidor, qué los usa, cuándo caducan y si se renuevan por sí solos. Los certificados de Let\'s Encrypt se renuevan automáticamente.', // 50f9d967
        'mcert.checking': 'Leyendo los certificados…', // aed723bf
        'mcert.failed': 'No se pudieron leer los certificados, así que no se muestra ninguno. Esto no significa que no haya ninguno. No se cambió nada.', // 7e183773
        'mcert.again': 'Leer de nuevo', // d8cb92fa
        'mcert.kind.panel': 'Este panel', // 07b0bb2d
        'mcert.kind.default_https': 'Servidor HTTPS predeterminado', // ad80209b
        'mcert.kind.mail_host': 'Servidor de correo', // 2199aa61
        'mcert.source.letsencrypt': 'Let\'s Encrypt', // 3fc77638
        'mcert.source.uploaded': 'Certificado subido', // 63aea46e
        'mcert.source.self_signed': 'Autofirmado: los navegadores muestran una advertencia', // ef1442ce
        'mcert.source.external': 'Configurado fuera de CelikPanel', // 6083fdae
        'mcert.source.none': 'Sin certificado', // 66759cc0
        'mcert.source.unknown': 'No se sabe', // 117adf01
        'mcert.default.reject': 'No se presenta ningún certificado: se rechaza la conexión a una dirección que ningún sitio reclama.', // 1c8247d7
        'mcert.default.placeholder': 'En las direcciones que ningún sitio reclama se presenta un certificado provisional que no nombra ningún sitio.', // bb62b35e
        'mcert.state.not_needed': 'Todavía no hace falta: ningún sitio sirve HTTPS.', // 11d47358
        'mcert.state.pending': 'Todavía sin configurar.', // a833973d
        'mcert.state.failed': 'El último intento de configurarlo falló. La página Servidor web muestra por qué y puede intentarlo de nuevo.', // e45563ac
        'mcert.state.owner': 'Configuración del propio propietario; CelikPanel la deja como está.', // 3a25b680
        'mcert.state.unknown': 'No se pudo leer ahora. Vuelva a leerlo dentro de un minuto.', // 4cededd7
        'mcert.mail.pending': 'Todavía no hay certificado para {name}. Los programas de correo pueden mostrar advertencias hasta que se emita.', // cfd1710b
        'mcert.expires': 'Caduca el {date} ({days|one=queda|other=quedan} {days} {days|one=día|other=días})', // cc8216e9
        'mcert.expired': 'Caducó el {date}', // 5bdf3f58
        'mcert.renew.automatic': 'Se renueva automáticamente.', // fe4a3225
        'mcert.renew.manual': 'Se renueva a mano: ponga el certificado nuevo en su lugar antes de que caduque.', // caf1f87f
        'mcert.renew.off': 'La renovación automática está desactivada en este sitio; se activa en su página SSL.', // 226b1b14
        'mcert.renew.late': 'Ya debería haberse renovado. La página SSL del sitio muestra por qué no lo hizo y puede intentarlo de nuevo.', // 7524efc4
        'mcert.renew.soon': 'Caduca pronto y no se renueva por sí solo.', // 015d06bc
        'mcert.usedBy': 'Lo usan: {list}', // 41e8eacf
        'mcert.use.panel': 'este panel', // 525922da
        'mcert.use.default_https': 'direcciones que ningún sitio reclama', // 25673a06
        'mcert.use.mail_host': 'correo (IMAP, POP3, SMTP)', // 65806202
        'mcert.use.website': 'el sitio web', // e4c56ea9
        'mcert.use.mail': 'correo de mail.{name}', // 05c2e32b
        'mcert.noSites': 'Todavía ningún sitio web tiene certificado.', // 79b3078c
        'mcert.openSite': 'Abrir su página SSL', // 0fc50a5e
        'mcert.req.title': 'Solicitudes de certificado (CSR)', // f6ae1e36
        'mcert.req.desc': 'Para un certificado comprado a una autoridad de pago. CelikPanel crea la clave privada en este servidor y la guarda aquí; usted envía la solicitud a la autoridad. Los certificados de Let\'s Encrypt no necesitan esto.', // 5eadfdff
        'mcert.req.new': 'Crear una solicitud de certificado…', // 75eac9bf
        'mcert.req.dialogTitle': 'Crear una solicitud de certificado', // 505b402e
        'mcert.req.names': 'Nombres de host, uno por línea', // 5bbd80fa
        'mcert.req.namesHint': 'El primer nombre es el nombre común. Un comodín se escribe *.example.com. Como máximo, 50.', // 1f416614
        'mcert.req.keyType': 'Tipo de clave', // 90bb1f8c
        'mcert.req.key.ecdsa-p256': 'ECDSA P-256 (recomendada)', // 86236990
        'mcert.req.key.rsa-2048': 'RSA 2048', // da2ad3c5
        'mcert.req.key.rsa-3072': 'RSA 3072', // b8808169
        'mcert.req.key.rsa-4096': 'RSA 4096 (tarda unos segundos)', // df6916f3
        'mcert.req.make': 'Crear la solicitud', // 12fb35a1
        'mcert.req.close': 'Cerrar', // 7d9eb7ac
        'mcert.req.made': 'La solicitud está lista. Cópiela o descárguela y envíela a la autoridad de certificación.', // ac7cb472
        'mcert.req.copy': 'Copiar', // e21f935f
        'mcert.req.copied': 'Copiado.', // d249818e
        'mcert.req.copyFailed': 'El navegador no permitió copiar; seleccione el texto y cópielo.', // d3dd0db9
        'mcert.req.download': 'Descargar .csr', // 019a3098
        'mcert.req.keyKept': 'La clave privada se queda en este servidor, en un archivo que solo root puede leer ({path}). Nunca se muestra en el panel.', // de0efe95
        'mcert.req.installLater': 'Cuando la autoridad envíe el certificado, use “Instalar el certificado emitido”: el panel comprueba que corresponde a la clave de esta solicitud y lo instala en el sitio, con la clave que nunca sale de este servidor.', // 58b75276
        'mcert.req.install': 'Instalar el certificado emitido…', // f4822e66
        'mcert.inst.title': 'Instalar el certificado emitido para {name}', // af3cd368
        'mcert.inst.intro': 'Pegue el certificado que envió la autoridad (PEM, que empieza por -----BEGIN CERTIFICATE-----). Si venía con certificados intermedios, péguelos debajo. No pegue nunca una clave privada: la de esta solicitud ya está en este servidor.', // 12b65743
        'mcert.inst.cert': 'Certificado (y cadena)', // 163fd64e
        'mcert.inst.file': 'O léalo desde un archivo', // 1a3c64c5
        'mcert.inst.site': 'Sitio al que corresponde', // 0e91140c
        'mcert.inst.sitesChecking': 'Leyendo los sitios…', // 623c7e86
        'mcert.inst.sitesFailed': 'No se pudieron leer los sitios, así que no se puede elegir ninguno. Cierre la ventana e inténtelo de nuevo.', // 1b144b43
        'mcert.inst.noSites': 'Todavía no hay ningún sitio. Añada antes el sitio y después instale el certificado.', // 1190ed8d
        'mcert.inst.panelMail': 'El certificado del propio panel y el del servidor de correo se renuevan automáticamente con Let’s Encrypt, así que un certificado comprado se instala en su sitio; el correo de ese dominio también lo usa después.', // 1d23a05e
        'mcert.inst.next': 'Continuar', // 31fbef16
        'mcert.inst.confirmTitle': '¿Instalarlo en {site}?', // 728fa697
        'mcert.inst.confirmMessage': 'El panel comprueba primero que el certificado se emitió para la clave de esta solicitud, es válido ahora e incluye todos los nombres de la solicitud; si no, no cambia nada. Después sustituye el certificado de {site}, recarga el servidor web y actualiza el correo del dominio. La clave privada nunca sale de este servidor.', // 626081ad
        'mcert.inst.confirm': 'Instalar', // 569ca49f
        'mcert.inst.progress': 'Instalando el certificado en {site}', // 6ba6fcd2
        'mcert.inst.done': 'El certificado está instalado y en uso en {site}.', // b117f454
        'mcert.inst.failed': 'No se instaló el certificado.', // 53500ca4
        'mcert.req.failed': 'No se pudo crear la solicitud.', // b09de666
        'mcert.req.none': 'Ninguna solicitud espera su certificado.', // ad30e7bc
        'mcert.req.created': 'Creada el {date} · {key}', // a45b1437
        'mcert.req.fingerprint': 'SHA-256 de la clave pública: {value}', // fd21c0bf
        'mcert.req.show': 'Mostrar la solicitud', // 04bebfe3
        'mcert.req.hide': 'Ocultar la solicitud', // ca9b64f1
        'mcert.req.discard': 'Eliminar…', // b163bbda
        'mcert.req.discardTitle': '¿Eliminar la solicitud para {name}?', // 11d7839a
        'mcert.req.discardMessage': 'Su clave privada se elimina de este servidor, así que un certificado emitido para esta solicitud ya no se podrá usar. Esto no se puede deshacer.', // baf3d910
        'mcert.req.discardConfirm': 'Eliminar', // eb1a70e3
        'mcert.req.discarding': 'Eliminando la solicitud', // 657743b6
        'mcert.req.discarded': 'Se quitaron la solicitud y su clave.', // c1ebd366
        'mcert.req.lost': 'No llegó ninguna respuesta, así que no se sabe si se hizo. No se volvió a enviar nada; la lista se lee de nuevo y muestra lo que hay en el servidor.', // 6a40437d
        'mcert.req.discardFailed': 'No se pudo eliminar la solicitud.', // 6c7fa83c
    },
    setupDNS: {
        'setup.blocker.mailEnrollmentBusy': 'La renovación del correo está en curso. Espere a que termine y revise de nuevo este plan de configuración.', // 00e8eee0
        'setup.blocker.mailEnrollment': 'No se pudo verificar la renovación independiente del correo. El administrador debe comprobar el servicio de renovación, los ajustes del temporizador y que las compilaciones del panel y del agente coincidan; después, revise de nuevo el plan.', // 5d50c394
        'setup.infrastructure.peerMailOwnName': 'El nombre del servidor de correo del servidor emparejado debe ser propio. No puede ser el nombre del panel, del correo ni del servidor de nombres de este servidor, ni la propia zona. Corrija el nombre y revise de nuevo el plan.', // 78e9b678
        'setup.infrastructure.peerMailOutsideZone': 'El nombre del servidor de correo del servidor emparejado debe terminar en la zona DNS que se está preparando. Corrija el nombre, o déjelo vacío y añada el registro donde se gestione ese nombre; después, revise de nuevo el plan.', // c68d814f
        'setup.infrastructure.reviewTitle': 'Registros DNS de las direcciones de los servidores', // c4facfec
        'setup.infrastructure.reviewHelp': 'Son registros de infraestructura para esta configuración. Los registros que coinciden se conservan; los que se añaden se muestran abajo. Se conservan los sitios web, los buzones y los registros DNS ajenos ya existentes. Los cambios del propietario que entren en conflicto requieren una nueva revisión.', // 4d21edec
        'setup.infrastructure.recordName': 'Nombre', // dcd1d522
        'setup.infrastructure.recordType': 'Tipo', // baaddf70
        'setup.infrastructure.recordValue': 'Valor', // 8e37953d
        'setup.infrastructure.recordAction': 'Acción', // 64cff131
        'setup.infrastructure.keep': 'Conservar', // 183f00f4
        'setup.infrastructure.add': 'Añadir', // 9fd728c6
        'setup.infrastructure.delegation': 'En su registrador, delegue esta zona en los servidores de nombres revisados y establezca sus direcciones de host (glue) cuando haga falta. La configuración no cambia los ajustes del registrador. El servidor DNS secundario debe publicar la copia transferida antes de que esta pareja DNS se pueda marcar como lista.', // 63de9473
        'setup.infrastructure.accessRequired': 'El registro DNS público necesario no se ha verificado. Siga las instrucciones de arriba sobre el registro y la gestión del DNS; las solicitudes de certificado esperan a esta comprobación.', // 07ec686f
        'setup.infrastructure.accessMismatch': 'El DNS público devolvió una dirección que no corresponde a este servidor. Corrija los registros A/AAAA afectados donde se gestionen y deje que la configuración los verifique de nuevo.', // 26d09e05
        'setup.infrastructure.primaryRequired': 'El servidor DNS principal no está listo para este servidor DNS secundario. Prepare el servidor DNS principal y sus permisos de transferencia; la configuración volverá a comprobar el mismo requisito.', // e38062e7
        'setup.infrastructure.unknown': 'Todavía no se conoce el resultado de la publicación DNS. CelikPanel está comprobando la operación exacta guardada. No añada la zona en otro lugar ni inicie una segunda publicación mientras se comprueba el resultado.', // 61f04da8
        'setup.infrastructure.invalid': 'Revise la zona DNS y los nombres de los servidores. La zona debe ser de usted, contener las direcciones de servidor solicitadas y publicarse desde este servidor DNS principal local.', // 27a708a1
        'setup.infrastructure.conflict': 'Los registros DNS existentes o la propiedad de la zona entran en conflicto con este plan. Revise el conflicto indicado y conserve los ajustes del propietario antes de preparar un plan corregido.', // d69ce5a9
        'setup.kind.infrastructure_dns': 'Preparar los registros DNS de las direcciones del servidor: {target}', // 2da8569c
        'setup.kind.access_dns': 'Verificar el DNS público antes de emitir el certificado: {target}', // c4f8a8f6
        'setup.guide.accessDNSPeerPanel': 'Si usa el asistente de configuración del servidor DNS principal, indique allí el nombre de host del panel de este servidor como nombre de host del panel del servidor DNS secundario.', // 7e21205d
        'setup.guide.accessDNSExternalChecks': 'Compruebe las respuestas A/AAAA públicas y la delegación en el proveedor o en el servidor DNS principal que gestione esta dirección. Conserve los registros existentes. El registro AAAA es opcional; si existe, debe apuntar a este servidor.', // 75315e83
        'setup.guide.accessDNSRecord': 'La emisión del certificado requiere este registro A público: {domain} → {ip}.', // 068fe595
        'setup.guide.accessDNSMismatch': 'La dirección pública observada no corresponde a este servidor. Corrija los registros A/AAAA afectados; el registro AAAA es opcional y, si existe, debe apuntar a este servidor.', // 61cb16e3
        'setup.guide.accessDNSUnknown': 'El registro público todavía no se ha verificado. Este resultado por sí solo no demuestra que falte el registro ni que no se pueda acceder a un servidor DNS.', // 5a873d36
        'setup.guide.accessDNSSecondary': 'En el servidor DNS principal {primary} ({primaryIP}), prepare el registro necesario y permita que este servidor DNS secundario transfiera la zona.', // a8b7cc39
        'setup.guide.peerRecordAsking': 'Este servidor solicita este registro al servidor DNS principal {primary} por la conexión DNS autorizada. El servidor DNS principal lo añade a su zona y el registro llega al DNS público mediante la transferencia de zona; esta página se actualiza por sí sola.', // 2ae25c2d
        'setup.guide.peerRecordApplied': 'El servidor DNS principal {primary} creó este registro en {zone} a petición de este servidor. Usted no tiene que hacer nada más: ahora se propaga al DNS público mediante la transferencia de zona y las cachés de los resolutores, lo que puede tardar unos minutos, y esta comprobación se supera por sí sola cuando el registro sea visible.', // ec3f663f
        'setup.guide.peerRecordPresent': 'El servidor DNS principal {primary} ya tiene este registro en {zone}. Usted no tiene que hacer nada más: esta comprobación se supera por sí sola cuando el DNS público lo devuelva, lo que puede tardar unos minutos mientras caducan las cachés de los resolutores.', // 1c6f33e7
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_CONFLICT': 'El servidor DNS principal {primary} no creó este registro: allí otro registro ya usa este nombre, y el servidor DNS principal conserva los registros del propietario. Revise ese registro en el servidor DNS principal (Dominios, “Nombre propio del servidor”) y corríjalo, o añada este registro a mano.', // a5860d81
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_OUTSIDE_ZONE': 'El servidor DNS principal {primary} no creó este registro: el nombre no está dentro de una zona que la configuración del servidor haya preparado allí. Añada el registro donde se gestione este nombre, en el servidor DNS principal o en su proveedor de DNS.', // d2022734
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ADDRESS': 'El servidor DNS principal {primary} no creó este registro: la dirección no es la que los ajustes DNS del servidor DNS principal conocen para este servidor. Compruebe las direcciones de la pareja DNS en ambos servidores o añada el registro a mano.', // 5f86babe
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ZONE_REVIEW': 'El servidor DNS principal {primary} no creó este registro ni cambió nada: su zona para este nombre no puede recibir ahora registros de este servidor (por ejemplo, porque está firmada con DNSSEC o porque ese servidor no puede confirmar que la zona es suya). En el servidor DNS principal, revise esa zona en Dominios o añada este registro a mano.', // 1463556c
        'setup.guide.peerRecordRefused.other': 'El servidor DNS principal {primary} no creó este registro. Añádalo a mano en el servidor DNS principal o en su proveedor de DNS.', // ddf567fb
        'setup.guide.peerRecordUnsupported': 'El servidor DNS principal {primary} no acepta solicitudes de registros de este servidor: tiene una versión anterior o la conexión DNS se revocó allí. Añada el registro a mano en el servidor DNS principal o en su proveedor de DNS.', // 6e92180f
        'setup.guide.peerRecordUnknown': 'La solicitud de este registro al servidor DNS principal {primary} todavía no ha recibido respuesta; esto no es un fallo. Este servidor vuelve a preguntar por sí solo, como máximo cada dos minutos. Si sigue sin poder accederse al servidor DNS principal, añada el registro a mano.', // 9115f030
        'setup.guide.peerRecordNoChannel': 'Este servidor no tiene una conexión DNS autorizada con el servidor DNS principal {primary}, así que el registro no se solicita automáticamente. Añádalo a mano.', // 98b50cb8
        'setup.guide.accessDNSPrepared': 'La configuración tiene un plan de registros revisado para {zone}. Compruebe que el registrador la delega en {primary} y {secondary}, con las direcciones de host (glue) correspondientes, y que ambos servidores DNS responden por la zona.', // 56f9edd0
        'setup.guide.accessDNSProvider': 'Cree o corrija este registro en el proveedor de DNS o en el servidor DNS principal que lo gestione. No necesita crear un sitio web en Dominios.', // 3171fc72
        'setup.guide.accessDNSChecks': 'En ambos servidores autoritativos, compruebe el acceso DNS por TCP/UDP 53, la delegación, que los registros A/AAAA coincidan y el contenido de la zona transferida. Los registros existentes deben conservarse; que falte un registro AAAA no obliga a añadir IPv6.', // 4e209450
        'setup.guide.accessDNSResume': 'Este requisito se comprueba automáticamente. Cuando se cumple, continúa la misma configuración. Para cambiar los nombres o las direcciones revisados, use “Editar plan” más abajo.', // 456a1769
        'setup.guide.infrastructureDNS': 'Preparando en {zone} los registros de infraestructura revisados. Los registros existentes que coinciden se conservan; esto no crea ningún sitio web ni buzón de cliente.', // 056a4ca2
        'setup.guide.infrastructureDNSWaiting': 'La publicación DNS está a la espera del servicio DNS que necesita o de la verificación del servidor emparejado. Compruebe el requisito indicado antes de cambiar registros existentes.', // fdf94828
        'setup.guide.infrastructureDNSPeer': 'Si el servidor DNS secundario {peer} ({peerIP}) no está configurado, inicie ahora su configuración de DNS. Si ya lo está, compruebe su relación de transferencia y su conectividad DNS.', // ab019d65
        'setup.guide.primaryDNSWaiting': 'Este servidor DNS secundario está a la espera del servidor DNS principal {primary} ({primaryIP}). Inicie o termine la configuración DNS del servidor DNS principal y permita que este servidor DNS secundario transfiera sus zonas. No hace falta que termine antes toda la configuración de alojamiento del servidor DNS principal.', // 05bb3cfc
        'setup.mailChoice.loading': 'Cargando la pregunta sobre el servidor de correo…', // d3c57810
        'setup.mailChoice.loadFailed': 'No se pudo cargar esta parte de la página, la pregunta sobre el servidor de correo. No se cambió nada. Pulse “Reintentar”; también puede quitar Exim usted mismo en un terminal con el comando de abajo, y el resto de la configuración funciona como siempre.', // ccd287c8
    },
    setupMailChoice: {
        'setup.mailChoice.title': 'Este servidor venía con Exim, un servidor de correo. ¿Qué servidor de correo debe usar?', // 32ed4d0f
        'setup.mailChoice.postfix': 'Postfix (recomendado)', // 8b95bf18
        'setup.mailChoice.postfixHelp': 'Se quita Exim y esta configuración prepara el correo con Postfix.', // 080d1739
        'setup.mailChoice.remove': 'Quitar Exim…', // 25011b39
        'setup.mailChoice.keep': 'Conservar Exim', // 21cf21a4
        'setup.mailChoice.keepHelp': 'Exim queda exactamente como está y lo sigue gestionando usted. CelikPanel no configura el correo en este servidor. Puede cambiarlo más adelante en Componentes.', // 18f96d47
        'setup.mailChoice.terminal': 'Quitarlo usted mismo en un terminal', // 4a7ac8c6
        'setup.mailChoice.pending': 'Todavía no se sabe cómo terminó la última retirada de Exim. Esta página sigue comprobándolo por sí sola; no hace falta recargarla.', // 66fbb940
        'setup.mailChoice.confirmTitle': '¿Quitar Exim?', // 6b6f69b3
        'setup.mailChoice.confirmIntro': 'CelikPanel solo quita Exim si usted lo confirma aquí. Esto es lo que la retirada elimina:', // f204c12d
        'setup.mailChoice.stays': 'La cuenta de sistema Debian-exim, que crearon los paquetes de Exim, se queda en el servidor.', // 5c77715f
        'setup.mailChoice.after': 'Después se puede elegir Correo, y esta configuración lo prepara con Postfix.', // 06915d0f
        'setup.mailChoice.refused': 'CelikPanel no puede quitar Exim desde aquí: algo en este servidor todavía lo necesita, o el gestor de paquetes quitaría más que Exim. No se cambió nada. Quítelo usted mismo en un terminal (el comando está debajo de la pregunta); esta página detecta por sí sola cuándo ya no está.', // f3c58677
        'setup.mailChoice.refusedInstalls': 'Al quitar Exim, el gestor de paquetes instalaría {packages}, porque {needers}, instalado en este servidor, necesita un servidor de correo. Una retirada nunca instala nada, así que CelikPanel no la permite. No se cambió nada.', // ed9c62f0
        'setup.mailChoice.refusedInstallsNext': 'Quién actúa: usted, el propietario del servidor. Siguiente paso: si no necesita {needers}, quítelo usted mismo en un terminal con este comando (el gestor de paquetes muestra lo que quita y pregunta antes) y pulse de nuevo “Quitar Exim…”. O conserve Exim: no cambia nada.', // 68f440b8
        'setup.mailChoice.refusedInstallsUnknown': 'Al quitar Exim, el gestor de paquetes instalaría {packages} para sustituirlo. Una retirada nunca instala nada, así que CelikPanel no la permite. No se cambió nada. Quién actúa: usted, el propietario del servidor. Siguiente paso: averigüe qué paquete instalado necesita un servidor de correo, quítelo usted mismo en un terminal y pulse de nuevo “Quitar Exim…”. O conserve Exim: no cambia nada.', // 3cefa530
        'setup.mailChoice.refusedInstallsNow': 'El gestor de paquetes instalaría ahora {packages}, y una retirada nunca instala nada, así que no se cambió nada. La ventana se abre de nuevo e indica por qué y qué puede hacer usted.', // 0939409d
        'setup.mailChoice.refusedOthers': 'No se cambió nada. Quién actúa: usted, el propietario del servidor. Siguiente paso: decida antes qué hacer con esos paquetes. Quítelos usted mismo en un terminal y pulse de nuevo “Quitar Exim…”, o quite Exim usted mismo con el comando que está debajo de la pregunta (el gestor de paquetes muestra entonces también esos paquetes y pregunta antes de quitarlos). Esta página detecta por sí sola cuándo Exim ya no está.', // b1c79de3
        'setup.mailChoice.confirm': 'Quitar Exim', // e1a17cda
        'setup.mailChoice.progress': 'Quitando Exim', // 6f978520
        'setup.mailChoice.step.check': 'Comprobando que se pueda quitar Exim', // e32c91f6
        'setup.mailChoice.step.remove': 'Quitando los paquetes de Exim y su carpeta de ajustes', // 465453ec
        'setup.mailChoice.step.removeNote': 'Suele tardar menos de un minuto. Usted no tiene que hacer nada.', // 1f1c5112
        'setup.mailChoice.step.firewall': 'Actualizando el cortafuegos', // e1490134
        'setup.mailChoice.step.refresh': 'Leyendo de nuevo los programas de este servidor', // 94550a57
        'setup.mailChoice.done': 'Se quitó Exim. Esta página lee ahora de nuevo los programas del servidor; en cuanto se vea que nada más ocupa el lugar del servidor de correo, se elige Correo y esta configuración lo prepara con Postfix.', // 30c98855
        'setup.mailChoice.doneAlso': 'También se quitó {packages}, como usted confirmó.', // 520ae824
        'setup.mailChoice.doneRemoved': 'Paquetes quitados: {packages}.', // 369bf255
        'setup.mailChoice.doneKept': '{n|one=Se guardó una copia de|other=Se guardaron copias de} {n} {n|one=archivo suyo|other=archivos suyos} de los ajustes de los paquetes quitados en {dir}, que solo root puede leer.', // 0d590994
        'setup.mailChoice.keptTitle': 'Se conserva', // c159e746
        'setup.mailChoice.refusedNow': 'No se quitó Exim.', // d6d356f9
        'setup.mailChoice.blockedNext': 'No se cambió nada. Quién actúa: usted, el propietario del servidor. Siguiente paso: haga lo que indica el motivo y pulse de nuevo “Quitar Exim…”, o quite Exim usted mismo en un terminal. La configuración continúa por sí sola cuando Exim ya no está.', // d560705e
        'setup.mailChoice.unknown': 'Se perdió la conexión con el panel mientras se quitaba Exim, y todavía no se pudo leer cómo terminó. No se volvió a enviar nada. Quién actúa: nadie por ahora. Esta página sigue comprobándolo y no vuelve a ofrecer la retirada hasta que se sepa cómo terminó esa.', // c649f414
        'setup.mailChoice.busy': 'Otro programa está usando el gestor de paquetes en este momento (por ejemplo, la búsqueda de actualizaciones del panel o una instalación), así que todavía no se pudo comprobar qué se lleva la retirada de Exim. No se cambió nada y usted no tiene que hacer nada: esta ventana lo comprueba de nuevo por sí sola cada pocos segundos.', // 819648ff
        'setup.mailChoice.held': 'Hay otro cambio en curso en este servidor (por ejemplo, un cambio en Componentes), así que ahora mismo no se pudieron leer de nuevo sus programas. No se cambió nada. Quién actúa: nadie; cuando termine ese cambio, pulse “Reintentar”.', // ce8d18e1
        'setup.mailChoice.alsoBsdMailx': 'Con esta misma confirmación, la retirada se lleva también bsd-mailx. Da al terminal su comando mail y necesita un servidor de correo en este servidor, así que se va con Exim (de lo contrario, el gestor de paquetes lo conservaría instalando otro servidor de correo). Si usted modificó su archivo de ajustes /etc/mail.rc, antes se guarda una copia en el mismo lugar. Cuando Postfix esté configurado, puede instalarlo de nuevo con este comando:', // 81ea3974
        'setup.mailChoice.alsoUnused': 'La lista incluye también {packages}. Se instalaron automáticamente solo para los paquetes que se quitan aquí y nada más los usa en este servidor, así que el gestor de paquetes también los quita.', // b4888b3b
        'setup.mailChoice.after.firewall': 'Se quitó Exim. Después no se pudo actualizar el cortafuegos, así que es posible que siga permitiendo los puertos que usaba Exim. Quién actúa: usted, el propietario del servidor. Siguiente paso: abra Componentes y revise allí el cortafuegos antes de continuar. Esta página lee de nuevo por sí sola los programas del servidor.', // 7652748c
        'setup.mailChoice.after.mailFilter': 'Se quitó Exim. Después no se pudieron volver a conectar los filtros de correo. Quién actúa: usted, el propietario del servidor. Siguiente paso: abra Componentes y revise allí el flujo del correo antes de continuar. Esta página lee de nuevo por sí sola los programas del servidor.', // 9b0f788b
        'setup.mailChoice.after.refresh': 'La retirada de Exim cambió el servidor, pero el panel no pudo leer de nuevo los programas del servidor, así que todavía no se sabe si Exim desapareció por completo. Quién actúa: nadie por ahora. Esta página los lee de nuevo por sí sola; la pregunta desaparece cuando se vea que Exim ya no está.', // 29411b9a
        'setup.mailChoice.after.partial': 'Se detuvo Exim, pero no se pudieron quitar todos sus paquetes. Quién actúa: usted, el propietario del servidor. Siguiente paso: quite Exim usted mismo en un terminal con el comando que está debajo de la pregunta. Esta página detecta por sí sola cuándo Exim ya no está.', // b0c3d6d9
        'setup.mailChoice.after.other': 'La retirada de Exim cambió el servidor, pero un paso posterior no terminó. Quién actúa: usted, el propietario del servidor. Siguiente paso: abra Componentes y revise allí Exim. Esta página lee de nuevo por sí sola los programas del servidor.', // 05fb3f64
        'setup.mailChoice.changed': 'No se cambió nada: lo que se lleva la retirada de Exim cambió después de que la ventana lo mostrara (se ejecutó otra operación de paquetes, o se instaló o quitó un paquete). Quién actúa: usted. Siguiente paso: lea lo que indica ahora la ventana, que se abre de nuevo por sí sola. Confirme solo si le sigue pareciendo bien.', // 0169d43e
        'setup.mailChoice.simFailed': 'No se cambió nada: el gestor de paquetes no pudo mostrar qué se lleva la retirada de Exim. Quién actúa: usted, el propietario del servidor. Siguiente paso: pulse de nuevo “Quitar Exim…” dentro de un minuto. Si sigue fallando, ejecute en el servidor la comprobación propia del gestor de paquetes (apt-get check) y corrija lo que indique.', // 088764db
        'setup.mailChoice.notConfirmable': 'No se cambió nada: se pidió que la retirada se llevara un paquete que CelikPanel nunca quita junto con Exim. Quién actúa: usted. Siguiente paso: pulse de nuevo “Quitar Exim…”; la ventana lee otra vez lo que se lleva la retirada.', // 09a9d49a
        'setup.mailChoice.unknownAnswer': 'No llegó la respuesta del panel sobre la retirada, así que todavía no se sabe si se quitó Exim. No se volvió a enviar nada. Quién actúa: nadie por ahora. Esta página sigue comprobando esa retirada y lee de nuevo los programas del servidor; “Quitar Exim…” permanece cerrado hasta que se sepa cómo terminó.', // 49ec8e79
        'setup.mailChoice.failedBeforeChange': 'No se cambió nada. Quién actúa: usted, el propietario del servidor. Siguiente paso: pulse de nuevo “Quitar Exim…” dentro de un minuto; si vuelve a fallar, quite Exim usted mismo en un terminal con el comando que está debajo de la pregunta.', // 1795fa27
    },
    siteLimitsLane: {
        'slim.event.memory': 'Los programas usaron toda su memoria ({time}); el kernel detuvo un programa {count} {count|one=vez|other=veces} en total.', // 51839f86
        'slim.event.tasks': 'Los programas alcanzaron su límite de procesos ({time}); no se pudieron iniciar procesos nuevos {count} {count|one=vez|other=veces} en total.', // 24f135b3
        'slim.event.cpu': 'Los programas se ralentizaron al llegar a su límite de procesador ({time}); no se detuvo nada.', // eb9dae36
        'slim.event.tasks_peak': 'Los programas alcanzaron su límite de procesos (visto en la lectura de {time}); el kernel de este servidor no cuenta cuántas veces ocurrió ni si se rechazó algún proceso nuevo.', // bf1dd033
        'slim.event.limitThen': 'El límite en ese momento: {limit}.', // 3ac99b23
        'slim.place.restarting': 'no está en ejecución: se detiene y systemd lo inicia una y otra vez; su registro indica por qué (sudo journalctl -u {name})', // 2968cecd
        'slim.who.bound': 'el valor predeterminado del servidor, que también limita al revendedor (se aumenta asignando un límite al revendedor)', // e27d16e0
        'slim.who.boundReseller': 'el valor predeterminado del servidor; el administrador del servidor puede aumentarlo para usted', // 56c6e702
        'slim.kept.unverified': 'se inició de nuevo; todavía no se sabe si se ejecuta donde se ejecutaba antes', // e374d0f9
        'slim.kept.not_answering': 'se ejecuta donde se ejecutaba, pero ya no responde donde escuchaba antes', // 06584e2e
        'slim.kept.look': '{unit}: {state}. Mire antes: sudo systemctl status {name} y su registro, sudo journalctl -u {name}. Después pulse Reintentar: comprueba de nuevo y reinicia solo un programa que no se ejecute donde se ejecutaba.', // b8e87dde
        'slim.kept.runsNoPort': 'Devueltos a donde se ejecutaban y en ejecución allí, pero sin escuchar en ningún puerto, como ya indicó la devolución anterior: {list}. Si un programa debe responder en un puerto, lea su propio registro (sudo journalctl -u con su nombre).', // 791a510a
        'slim.dbOnUser': 'Usuarios de bases de datos cuyo valor predeterminado se cambió en el propio usuario (lo hizo el propietario del servidor o la propia sesión del usuario; CelikPanel no lo vuelve a imponer): {list}.', // 93460247
        'slim.kept.notRunning': '{unit} no está en ejecución ahora: se devolvió a donde se ejecutaba, con su archivo anterior, pero no volvió a iniciarse allí. Lea su propio registro (sudo journalctl -u {name}) y después pulse Reintentar o inícielo en su página. No se cambió nada más.', // 7482a9e0
        'slim.move.failedUnit': '{unit} no se ejecutó dentro de los límites: {reason}. Su registro indica por qué: sudo journalctl -u {name}.', // ad538bf6
        'slim.move.back': 'Devueltos a donde se ejecutaban y de nuevo en ejecución: {list}.', // 0a90c2bf
        'slim.move.backStopped': 'Devueltos a como estaban, sin ejecutarse (tampoco se ejecutaban antes del paso): {list}.', // 12b58511
        'slim.move.backNot': '{unit}: devuelto con su archivo anterior, pero {reason}. La tarjeta indica qué hacer.', // 6f9f5063
        'slim.reason.not_running': 'no estaba en ejecución {seconds} segundos después de reiniciarse', // 3dac061d
        'slim.reason.restarting': 'se detuvo una y otra vez, y systemd siguió iniciándolo, durante los {seconds} segundos posteriores a su reinicio', // 319fd89c
        'slim.reason.still_starting': 'todavía se estaba iniciando {seconds} segundos después de reiniciarse', // 7844fd62
        'slim.reason.not_in_slice': 'no se ejecutaba en su lugar {seconds} segundos después de reiniciarse', // 563dc96c
        'slim.reason.not_listening': 'no volvió a responder en el puerto {ports} en {seconds} segundos', // 07e01aea
        'slim.reason.not_listening_many': 'no volvió a responder en todos sus puertos ({ports}) en {seconds} segundos', // 405fecde
        'slim.reason.no_port_many': 'no respondió en ninguno de sus puertos ({ports}) en {seconds} segundos', // 7e4c1508
        'slim.reason.restart_failed': 'el sistema no permitió reiniciarlo', // 8547a5de
        'slim.reason.write_failed': 'no se pudo escribir su archivo', // 0add3895
        'slim.reason.record_failed': 'no se pudo escribir el registro del paso', // 45cfa205
        'slim.reason.unread': 'no se pudo leer dónde se ejecuta', // f0588ae4
        'slim.reason.ports_unread': 'no se pudo leer en {seconds} segundos si responde en algún puerto', // 6b780d9d
        'slim.reason.other': 'por un motivo que esta página no sabe describir; el diario del agente lo indica (sudo journalctl -u celikpanel-agent)', // e99a336a
        'slim.why.another_move': 'Hay otro paso a los límites de un sitio en curso; no se cambió nada. Inténtelo de nuevo cuando termine.', // e3019446
        'slim.why.site_busy': 'El sitio se está modificando en este momento (por ejemplo, eliminándose); no se pasó nada. Vuelva a leer su página dentro de un minuto.', // 7c188c45
        'slim.why.kept_earlier': 'Un paso anterior no se pudo deshacer por completo, así que no se pasó nada nuevo. La tarjeta de ese sitio indica cada programa pendiente y el siguiente paso.', // 94bcb55e
        'slim.why.unsupported': 'Este servidor no puede aplicar los límites de un sitio; no se pasó nada.', // 16d31713
        'slim.why.update_running': 'La actualización del panel está en curso; no se pasó nada. Pulse Reintentar cuando termine la actualización.', // 0a975f7d
        'slim.why.update_unreadable': 'No se sabe si la actualización del panel está en curso: no se pudo leer uno de sus registros. No se pasó nada. El diario del agente indica cuál es (sudo journalctl -u celikpanel-agent). El registro ilegible de una solicitud de actualización termina por sí solo, como máximo, 31 minutos después de su último cambio; la carpeta de la propia actualización, cuando se pueda leer.', // f7b746e3
        'err.SERVICE_APP.site_limits_update_running': 'La actualización del panel está en curso; no se pasó nada. Pulse Reintentar cuando termine la actualización.', // 0a975f7d
        'slim.why.other': 'El paso no se ejecutó; no se pasó nada. El diario del agente indica por qué (sudo journalctl -u celikpanel-agent).', // 7218718e
        'limits.preview.sitesStopped.one': 'Los programas de 1 sitio usan ahora más que un límite reducido. Al guardar, un programa que supere el límite de memoria se detiene de inmediato; en el límite de procesos no se inicia ninguno nuevo y los que están en ejecución continúan:', // 29ea55e8
        'limits.preview.part.memory': '{used} de memoria en uso, límite nuevo {limit}', // 2e49bf83
        'limits.preview.part.tasks': '{used} {used|one=proceso|other=procesos}, límite nuevo {limit}', // ded3d6ed
        'limits.preview.more': '+{n} más', // 405502ba
        'rights.plan.narrowing.one': '1 cuenta sigue este plan. Lo que se retira continúa funcionando donde se usa, pero no se puede volver a elegir. ¿Guardar?', // 1dd0ef3d
        'rights.plan.narrowingReseller.one': '1 revendedor sigue este plan, con sus planes y clientes. Lo que se retira continúa funcionando donde se usa, pero no se puede volver a elegir. ¿Guardar?', // 8cfdea9c
        'pnow.site_move_kept.body_tasks_none': 'Las tareas programadas del sitio no se están ejecutando: su crontab se vació y sus temporizadores están desactivados. Vuelven a ejecutarse cuando el administrador pulsa Reintentar en la tarjeta del sitio. No se perdió nada: el registro de CelikPanel conserva el crontab. No se pasa ningún sitio hasta que esto se resuelva.', // 386bd3ea
        'pnow.site_move_kept.body_tasks_timers': 'Las tareas programadas del sitio se ejecutan como temporizadores dentro de sus límites; no terminó su devolución a cron. El administrador pulsa Reintentar en la tarjeta del sitio. No se perdió nada: el registro de CelikPanel conserva el crontab. No se pasa ningún sitio hasta que esto se resuelva.', // 1f56c282
        'pnow.site_move_kept.body_tasks_cron': 'Las tareas programadas del sitio se ejecutan desde cron, como antes; quedan archivos de temporizadores del sitio, desactivados. El administrador pulsa Reintentar en la tarjeta del sitio: los quita si el crontab contiene las tareas registradas del sitio (la tarjeta indica qué más hacer). No se pasa ningún sitio hasta que esto se resuelva.', // 4cbfc7f6
        'pnow.site_move_kept.body_stopped': 'No está en ejecución ahora: {other}. Se devolvió a donde se ejecutaba, con su archivo anterior, pero no volvió a iniciarse. El administrador del servidor lee el registro propio del programa (sudo journalctl -u con su nombre) y después pulsa Reintentar en la tarjeta del sitio o lo inicia en su página. No se cambió nada más; no se pasa ningún sitio hasta que esto se resuelva.', // bf190a02
        'pnow.site_limits_unapplied.title_one': 'Los nuevos límites de sitios aún no han llegado a 1 sitio', // 8d3adf27
        'pnow.site_limits_unapplied.body_one': 'Después de un cambio de límites ({domain}), 1 sitio conserva todavía sus límites anteriores ({other}). CelikPanel lo reintenta cada hora; este aviso desaparece cuando todos los sitios tengan los nuevos.', // fd719524
        'pnow.site_limits_unapplied.title_unchecked': 'No se sabe si los nuevos límites de sitios llegaron a todos los sitios', // b3d0b82f
        'pnow.site_limits_unapplied.body_unknown': 'Después de un cambio de límites ({domain}), no se sabe si los nuevos límites llegaron a {unknown} ({why}). CelikPanel lo reintenta cada hora; el diario del agente indica por qué (sudo journalctl -u celikpanel-agent).', // 78e35128
        'pnow.site_limits_unapplied.title_mixed': 'Los nuevos límites de sitios no han llegado a todos los sitios', // 9c850fb2
        'pnow.site_limits_unapplied.body_mixed': 'Después de un cambio de límites ({domain}), los límites anteriores siguen vigentes en {lacking} ({other}); en {unknown} no se sabe si llegaron los nuevos ({why}). CelikPanel lo reintenta cada hora; este aviso desaparece cuando todos los sitios tengan los nuevos.', // 9406d1f4
        'slim.sites.one': '1 sitio', // ab62b342
        'slim.sites.many': '{n} sitios', // 54a7deb8
        'slim.applyReason.unchecked': 'no se pudo leer qué límites tienen sus programas en ejecución', // 8505e4f7
        'slim.applyReason.kernel_differs': 'el kernel conserva todavía los valores anteriores', // 2a5ab6dd
        'slim.applyReason.write_failed': 'no se pudo escribir su archivo de límites', // 1d4ff685
        'slim.applyReason.refused': 'se rechazó su archivo de límites', // 0e211ead
        'slim.applyReason.out_of_range': 'los límites están fuera del intervalo permitido', // cfe48935
        'slim.applyReason.agent_unreachable': 'el agente del panel no respondió', // 20837d3a
        'slim.applyReason.agent_refused': 'el agente del panel no aceptó el cambio', // 51a26dff
        'slim.applyReason.other': 'el diario del agente indica por qué: sudo journalctl -u celikpanel-agent', // 8e117a40
        'slim.auto.running': 'Los sitios están pasando a sus límites ({done} / {total}); usted no tiene que hacer nada.', // 525506ec
        'slim.auto.notMoved': 'El panel no pudo pasar este sitio a sus límites por sí solo, así que sigue ejecutándose fuera de ellos, y no se reintenta por sí solo.', // d54d2d17
        'slim.auto.why.unknown': 'El panel no sabe cómo terminó el paso (es posible que el panel o su agente se detuvieran mientras tanto, o que el servidor no respondiera). No se pasó nada por segunda vez; pulse Reintentar.', // b7a6b9b9
        'slim.auto.why.kept': 'Su último paso no terminó; después se resolvió y el sitio quedó como está ahora. Pulse Reintentar.', // ae2b29b2
        'slim.auto.why.stayed': 'Sus programas están dentro de sus límites, pero sus tareas programadas siguen en cron: una línea mantiene allí todo el crontab, y la pantalla Tareas programadas del sitio indica cuál es. Cuando se cambie esa línea, pulse Reintentar.', // f4b4d26f
        'slim.auto.why.failed': 'El paso se detuvo y el sitio se devolvió a como estaba; no se cambió nada más. El diario del agente indica por qué (sudo journalctl -u celikpanel-agent); después pulse Reintentar.', // a17cd200
        'slim.auto.why.waited': 'El servidor estuvo ocupado durante horas (otro cambio, la actualización del panel u otro paso), así que no se pasó el sitio; no se cambió nada. Pulse Reintentar.', // 67963523
        'slim.auto.why.limits_unread': 'No se pudieron leer en el panel los límites de este sitio, así que no se cambió nada. Pulse Reintentar.', // fc6479c3
        'slim.auto.putBack': 'Sus tareas programadas se devolvieron a cron a propósito, así que el panel deja este sitio como está hasta que usted lo pase de nuevo aquí.', // f48cffe6
        'pnow.site_auto_move_failed.title': '{domain} no está dentro de sus límites', // 847a9096
        'pnow.site_auto_move_failed.body': 'El panel no pudo pasar este sitio a sus límites por sí solo; no se reintenta por sí solo. El administrador pulsa Reintentar cuando se haya resuelto el motivo indicado abajo.', // ec07d1dd
        'pnow.site_auto_move_failed.action': 'Reintentar', // d8b8392e
        'slim.auto.outside': 'Este sitio se ejecuta fuera de sus límites y el panel no vuelve a pasarlo a ellos por sí solo.', // 44d3cf77
        'slim.auto.why.outside_again': 'Estaba dentro de sus límites y vuelve a ejecutarse fuera de ellos; no se cambió nada. Pulse Reintentar.', // 9ee75eed
        'slim.auto.why.outside': 'El panel no tiene ningún paso en curso para él; no se cambió nada. Pulse Reintentar.', // 0ce40582
        'slim.auto.why.notFinished': 'El paso se detuvo antes de que el sitio estuviera dentro de sus límites y no informó de haberlo devuelto a como estaba; la tarjeta muestra dónde se ejecuta ahora cada programa. El diario del agente indica por qué (sudo journalctl -u celikpanel-agent); después pulse Reintentar.', // 8f9a8c23
        'slim.auto.why.programsBack': 'Sus tareas programadas pasaron a sus límites, pero sus programas no arrancaron allí y se devolvieron a donde se ejecutaban. El diario del agente indica por qué (sudo journalctl -u celikpanel-agent); después pulse Reintentar.', // dbb07218
        'slim.auto.why.tasksRefused': 'Sus tareas programadas no se pasaron y siguen ejecutándose desde cron, sin cambios. El diario del agente indica por qué (sudo journalctl -u celikpanel-agent); después pulse Reintentar.', // e37b5fa5
        'slim.auto.why.record': 'El registro propio del panel sobre el paso no se pudo leer o escribir durante horas, así que no se pasó el sitio; no se cambió nada. El diario del panel indica por qué (sudo journalctl -u celikpanel-panel); después pulse Reintentar.', // a39c2d18
        'slim.auto.wait.update': 'Hay sitios a la espera de pasar a sus límites ({done} / {total}): se está instalando la actualización del panel. Continúa por sí solo; usted no tiene que hacer nada.', // e4a442a5
        'slim.auto.wait.wanted': 'Hay sitios a la espera de pasar a sus límites ({done} / {total}): el panel los retiene por la actualización que usted pidió, hasta 30 minutos desde su solicitud. Inicie ahora de nuevo la actualización.', // 00ae3324
        'slim.auto.wait.host': 'Hay sitios a la espera de pasar a sus límites ({done} / {total}): hay otro cambio en curso en el servidor. Continúa por sí solo; usted no tiene que hacer nada.', // 81eedd54
        'slim.auto.wait.move': 'Hay sitios a la espera de pasar a sus límites ({done} / {total}): está en curso el paso de otro sitio a sus límites. Continúa por sí solo; usted no tiene que hacer nada.', // f05855fc
        'slim.auto.wait.site': 'Hay sitios a la espera de pasar a sus límites ({done} / {total}): se está modificando un sitio en este momento. Continúa por sí solo; usted no tiene que hacer nada.', // b6e72262
        'slim.auto.wait.record': 'Hay sitios a la espera de pasar a sus límites ({done} / {total}): no se pudo leer o escribir el registro propio del panel sobre el paso. El panel lo reintenta por sí solo; si sigue así, su diario indica por qué (sudo journalctl -u celikpanel-panel).', // 4ce68ef3
        'pnow.site_auto_move_failed.body_outside': 'Este sitio se ejecuta fuera de sus límites y el panel no vuelve a pasarlo a ellos por sí solo. El administrador pulsa Reintentar.', // 42da66cf
        'pnow.site_auto_move_unread.title': 'Hay sitios que aún no están dentro de sus límites: el panel no puede leerlos', // c2dd78ef
        'pnow.site_auto_move_unread.body': 'Desde hace una hora el panel no puede leer los sitios porque el Agent de CelikPanel no respondió; los sitios que están fuera de sus límites todavía no se pasan a ellos. El administrador comprueba el Agent: sudo systemctl status celikpanel-agent, y su diario: sudo journalctl -u celikpanel-agent. El panel vuelve a leer cada 10 minutos y continúa por sí solo en cuanto pueda; entonces desaparece este aviso.', // b535066f
        'pnow.site_auto_move_unread.body_sites': 'Desde hace una hora el panel no puede leer su propia lista de sitios, así que los sitios que están fuera de sus límites todavía no se pasan a ellos. El administrador lee el diario del panel: sudo journalctl -u celikpanel-panel. El panel vuelve a leer cada 10 minutos y continúa por sí solo en cuanto pueda; entonces desaparece este aviso.', // 9ebd2966
        'pnow.site_auto_move_unread.action': 'Abrir Supervisión', // 19ef7c4d
        'slim.auto.wait.finishing': 'Hay sitios a la espera de pasar a sus límites ({done} / {total}): la actualización del panel está instalada, pero no ha terminado su último paso, volver a activar la renovación automática de certificados (Certbot). El servidor repite ese paso por sí solo hasta tres veces; los sitios se pasan por sí solos cuando esté hecho. Si no termina, el administrador lee el diario de recuperación, que indica qué lo detuvo y cómo continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 65e315b6
        'slim.auto.wait.build': 'Hay sitios a la espera de pasar a sus límites ({done} / {total}): el agente de CelikPanel ejecuta una compilación distinta de la del panel. Es normal durante un momento en la actualización del panel y acaba por sí solo cuando esta termina; después los sitios se pasan por sí solos. Si sigue así, el administrador lee el diario de recuperación, que indica qué detuvo la actualización y cómo continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 0e060c6a
        'slim.auto.why.finishing': 'El sitio esperó horas para pasar, y la actualización del panel, que está instalada, sigue sin terminar su último paso: volver a activar la renovación automática de certificados (Certbot). No se pasó nada. El administrador lee el diario de recuperación, que indica qué lo detuvo y cómo continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Cuando ese paso esté hecho, pulse Reintentar.', // f8cb2ea4
        'slim.auto.why.build': 'El sitio esperó horas para pasar porque el agente de CelikPanel ejecuta una compilación distinta de la del panel. No se pasó nada. Normalmente acaba por sí solo cuando termina la actualización del panel; como ha durado tanto, el administrador lee el diario de recuperación, que indica qué detuvo la actualización y cómo continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Después pulse Reintentar.', // 57a97c36
        'slim.why.update_finishing': 'La actualización del panel está instalada, pero no ha terminado su último paso, volver a activar la renovación automática de certificados (Certbot), así que no se pasó nada. El servidor repite ese paso por sí solo hasta tres veces; si no termina, el administrador lee el diario de recuperación, que indica qué lo detuvo y cómo continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Pulse Reintentar cuando esté hecho.', // c620de57
        'slim.why.build': 'El agente de CelikPanel ejecuta una compilación distinta de la del panel, así que no se pasó nada. Es normal durante un momento en la actualización del panel y acaba por sí solo cuando esta termina; después pulse Reintentar. Si sigue así, el administrador lee el diario de recuperación: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 04ff06cb
        'pnow.site_auto_move_unread.title_record': 'Hay sitios que aún no están dentro de sus límites: el panel no puede leer su propio registro de los pasos', // 79e204e2
        'pnow.site_auto_move_unread.body_record': 'No se puede leer el registro propio del panel sobre el paso de los sitios a sus límites (o sobre los sitios cuyas tareas se devolvieron a propósito), así que ningún sitio pasa a sus límites por sí solo y los sitios que están fuera de sus límites no se indican aquí uno por uno. No se cambió nada. El administrador lee el diario del panel: sudo journalctl -u celikpanel-panel. Cuando se pueda leer el registro, este aviso desaparece y los sitios que están fuera de sus límites se muestran aquí con Reintentar.', // d0b6a784
        'slim.tasksOnly': 'Las tareas programadas del sitio pasaron a sus límites; sus programas, no: {why}', // 7780b50f
        'slim.tasksOnly.another_move': 'hay otro paso a los límites de un sitio en curso. Pulse Reintentar cuando termine.', // e451e3d7
        'slim.tasksOnly.site_busy': 'el sitio se está modificando en este momento (por ejemplo, eliminándose). Vuelva a leer su página dentro de un minuto.', // 66d47474
        'slim.tasksOnly.kept_earlier': 'un paso anterior no se pudo deshacer por completo. La tarjeta de ese sitio indica cada programa pendiente y el siguiente paso.', // c3f5406b
        'slim.tasksOnly.unsupported': 'este servidor no puede aplicar los límites de un sitio.', // d8958d9f
        'slim.tasksOnly.update_running': 'la actualización del panel está en curso. Pulse Reintentar cuando termine la actualización.', // b1e7af41
        'slim.tasksOnly.update_unreadable': 'no se sabe si la actualización del panel está en curso, porque no se pudo leer uno de sus registros. El diario del agente indica cuál es (sudo journalctl -u celikpanel-agent). El registro ilegible de una solicitud de actualización termina por sí solo, como máximo, 31 minutos después de su último cambio; la carpeta de la propia actualización, cuando se pueda leer. Después pulse Reintentar.', // e0eaddf8
        'slim.tasksOnly.update_finishing': 'la actualización del panel está instalada, pero no ha terminado su último paso, volver a activar la renovación automática de certificados (Certbot). El servidor repite ese paso por sí solo hasta tres veces; si no termina, el administrador lee el diario de recuperación: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Pulse Reintentar cuando esté hecho.', // 00aa0172
        'slim.tasksOnly.build': 'el agente de CelikPanel ejecuta una compilación distinta de la del panel. Es normal durante un momento en la actualización del panel y acaba por sí solo cuando esta termina; si sigue así, el administrador lee el diario de recuperación: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Después pulse Reintentar.', // 7628be4d
        'slim.tasksOnly.other': 'el agente no ejecutó esa parte. Su diario indica por qué (sudo journalctl -u celikpanel-agent).', // 50ac3244
        'slim.tasks.recoveryKept': 'Se interrumpió un paso de las tareas programadas del sitio ({time}). Su registro se conserva y las tareas no se ejecutan ahora; pulse Reintentar más arriba para terminarlo.', // 6931c397
        'slim.tasks.recoveryKeptOther': 'Se interrumpió un paso de las tareas programadas del sitio ({time}). Su registro se conserva; más arriba se indica cómo se ejecutan ahora las tareas. Pulse Reintentar más arriba para terminarlo.', // df03cc0b
    },
    sshPassword: {
        'sshpw.title': 'Inicio de sesión SSH con contraseña', // ef590b48
        'sshpw.desc': 'Si se puede iniciar sesión en este servidor por SSH con una contraseña, según lo indica el propio sshd. Las claves son mucho más difíciles de adivinar o robar que las contraseñas.', // 39e69afb
        'sshpw.checking': 'Leyendo los ajustes del propio sshd…', // af193a83
        'sshpw.failed': 'No se pudieron leer los ajustes de sshd, así que no se muestra nada. No se cambió nada.', // 1966c9b0
        'sshpw.again': 'Comprobar de nuevo', // fb7099ad
        'sshpw.on': 'El inicio de sesión con contraseña está activado. Cualquiera que adivine o robe una contraseña puede iniciar sesión por SSH.', // f01b062b
        'sshpw.off': 'El inicio de sesión con contraseña está desactivado. Solo se puede iniciar sesión por SSH con claves.', // b9686a15
        'sshpw.partly': 'El inicio de sesión con contraseña está activado en parte: {method} todavía pide una contraseña.', // 15452748
        'sshpw.method.kbd': 'el inicio de sesión interactivo por teclado', // 178406fa
        'sshpw.unknown': 'No se sabe si se puede iniciar sesión con contraseña: {detail}. No se cambió nada.', // f831996c
        'sshpw.unsupported': 'Este servidor no tiene ningún servidor OpenSSH que CelikPanel pueda leer, así que no hay nada que mostrar aquí.', // 9cce3ef2
        'sshpw.decidedBy': 'Lo decide {file}, línea {line}.', // fc4ecbcb
        'sshpw.decidedDefault': 'Ningún archivo lo establece, así que se aplica el valor predeterminado de sshd.', // e8aa586d
        'sshpw.root.yes': 'root también puede iniciar sesión con contraseña.', // 3ac4b70a
        'sshpw.root.key': 'root solo puede iniciar sesión con una clave.', // 726f6551
        'sshpw.root.no': 'root no puede iniciar sesión por SSH.', // 35acf0b4
        'sshpw.root.forced': 'root solo puede ejecutar comandos fijos por SSH.', // 0546073a
        'sshpw.keys': 'Cuentas que pueden seguir iniciando sesión con una clave: {list}.', // 036413c4
        'sshpw.keysNone': 'Todavía ninguna cuenta de administrador puede iniciar sesión con una clave.', // e3aa5a75
        'sshpw.keyCount': '{name} ({n} clave)', // 49fc0b06
        'sshpw.keyCountMany': '{name} ({n} claves)', // d33a405d
        'sshpw.dropIn.panel': 'El ajuste de CelikPanel está en {path}.', // 5445b10d
        'sshpw.turnOff': 'Desactivar el inicio de sesión con contraseña', // ed7d5108
        'sshpw.turnOn': 'Volver a activar el inicio de sesión con contraseña', // d5e40d9a
        'sshpw.blocked.include_order': 'sshd no usaría el ajuste de CelikPanel, porque antes se lee {detail}. Cambie usted mismo esa línea, o ponga la línea “Include /etc/ssh/sshd_config.d/*.conf” de sshd_config por encima de los ajustes propios de ese archivo, y compruebe de nuevo.', // 5082c7aa
        'sshpw.blocked.include_orderNone': 'sshd no leería el ajuste de CelikPanel: sshd_config no tiene la línea “Include /etc/ssh/sshd_config.d/*.conf” antes de sus propios ajustes. Añádala usted mismo al principio y compruebe de nuevo.', // b1ecf220
        'sshpw.blocked.match_block': 'Un bloque Match en {detail} establece el inicio de sesión con contraseña para algunas conexiones. CelikPanel no cambia los bloques Match; edítelo usted mismo y compruebe de nuevo.', // fd37a943
        'sshpw.blocked.no_key_account': 'Desactivar ahora las contraseñas podría dejar a todos sin acceso. Ponga su clave pública en ~/.ssh/authorized_keys de root o de un usuario con sudo, inicie sesión con ella una vez y compruebe de nuevo.', // ef077945
        'sshpw.blocked.pubkey_off': 'El inicio de sesión con clave está desactivado en este servidor (PubkeyAuthentication no). Desactivar también las contraseñas dejaría a todos sin acceso.', // 5f1f3c59
        'sshpw.blocked.drop_in_edited': 'Alguien ajeno a CelikPanel modificó {detail}. CelikPanel lo deja como está; edítelo o elimínelo usted mismo.', // 103b2b3d
        'sshpw.blocked.drop_in_dir_missing': 'La carpeta {detail} no existe, así que CelikPanel no tiene dónde poner su ajuste.', // c65d4dfa
        'sshpw.blocked.config_unreadable': 'No se pudo leer de forma segura la configuración de SSH: {detail}. No se cambió nada.', // 96014843
        'sshpw.blocked.other': 'Ahora no se puede desactivar desde aquí el inicio de sesión con contraseña. No se cambió nada.', // e20a3ae9
        'sshpw.confirmTitle': '¿Desactivar el inicio de sesión SSH con contraseña?', // cdfbcc30
        'sshpw.confirmMessage': 'Antes de confirmar:\n1. Mantenga abierta la sesión SSH que tiene ahora. No la cierre.\n2. Abra un terminal NUEVO e inicie sesión con su clave como {accounts}.\n3. Solo si eso funciona, confirme aquí.\n\nCelikPanel añade un archivo, {path}, lo comprueba con sshd y recarga SSH. Las sesiones abiertas siguen abiertas. Si falla algún paso, CelikPanel deshace su cambio.', // dbee0e63
        'sshpw.confirm': 'Desactivar el inicio de sesión con contraseña', // ed7d5108
        'sshpw.progress': 'Desactivando el inicio de sesión SSH con contraseña', // 8b81a94b
        'sshpw.onConfirmTitle': '¿Volver a activar el inicio de sesión SSH con contraseña?', // b11aca68
        'sshpw.onConfirmMessage': 'CelikPanel quita su propio archivo {path}, comprueba la configuración con sshd y recarga SSH. Los archivos de usted no cambian.', // b34369ab
        'sshpw.onConfirm': 'Volver a activar el inicio de sesión con contraseña', // d5e40d9a
        'sshpw.onProgress': 'Volviendo a activar el inicio de sesión SSH con contraseña', // 491da9b2
        'sshpw.step.check': 'Comprobando que no haya ningún otro cambio en curso en el servidor', // 903e1a69
        'sshpw.step.apply': 'Cambiando el ajuste, comprobándolo con sshd y recargando SSH', // 7c235358
        'sshpw.step.verify': 'Leyendo de nuevo los ajustes de sshd', // c9a60584
        'sshpw.done.off': 'El inicio de sesión con contraseña está desactivado. Ahora sshd solo acepta claves; sus sesiones abiertas siguieron abiertas.', // 978a096d
        'sshpw.done.offNextStart': 'El inicio de sesión con contraseña está desactivado. SSH no estaba en ejecución, así que usa el ajuste nuevo cuando la próxima conexión lo inicie.', // 509e11b2
        'sshpw.done.on': 'El inicio de sesión con contraseña vuelve a estar activado. Se quitó el archivo de CelikPanel.', // 54022083
        'sshpw.done.onStillOff': 'Se quitó el archivo de CelikPanel, pero las contraseñas siguen desactivadas porque las desactiva {file}. Ese archivo es de usted; cámbielo si quiere usar contraseñas.', // 002effa0
        'sshpw.done.unchanged': 'No hacía falta cambiar nada: {state}.', // f7b0f508
        'sshpw.rolledBack': 'No quedó ningún cambio: {reason}{detail}. sshd funciona con los ajustes que tenía.', // ac79f6e5
        'sshpw.rollbackFailed': 'Falló un paso y tampoco se pudo deshacer el cambio: {reason}{detail}. Mantenga abierta su sesión SSH y revise el archivo {path} en el servidor.', // 92f00988
        'sshpw.refused': 'No se cambió nada: {reason}{detail}', // 96fac4fa
        'sshpw.lost': 'Se perdió la respuesta, así que no se sabe si cambió el inicio de sesión SSH con contraseña. Mantenga abierta su sesión SSH actual y pulse “Comprobar de nuevo”.', // 7756cd45
        'sshpw.reason.validate_failed': 'sshd no aceptó la configuración', // 8789ae3f
        'sshpw.reason.not_effective': 'con el ajuste puesto, sshd siguió permitiendo contraseñas, porque lo decide otro archivo', // 5d70dabb
        'sshpw.reason.reload_failed': 'no se pudo recargar SSH', // 57f6c9d9
        'sshpw.reason.confirm_failed': 'no se pudieron leer los ajustes de sshd después del cambio', // 7a0d378b
        'sshpw.reason.write_failed': 'no se pudo escribir el archivo del ajuste', // 88a8eb9c
        'sshpw.reason.remove_failed': 'no se pudo quitar el archivo del ajuste', // e4e32c4d
        'sshpw.reason.changed': 'el archivo cambió después de que esta página lo mostrara; pulse “Comprobar de nuevo”', // e0706c36
        'sshpw.reason.config_invalid': 'sshd no acepta su configuración actual, así que CelikPanel no le añadió nada', // dbafc3d7
        'sshpw.reason.busy': 'hay otro cambio en curso en el servidor; inténtelo de nuevo cuando termine', // 9ff94c42
        'sshpw.reason.other': 'el servidor rechazó el cambio', // 28deca90
        'sshpw.withoutPanel': 'Sin CelikPanel, el inicio de sesión con contraseña vuelve al eliminar su archivo y recargar SSH:', // b7f27b43
    },
    webSettings: {
        'web.title': 'Servidor web', // 1643cf19
        'web.desc': 'Cómo sirve nginx este sitio. nginx comprueba cada cambio antes de usarlo; si lo rechaza, se quedan los ajustes anteriores y el sitio sigue funcionando.', // d0db5393
        'web.checking': 'Leyendo del servidor los ajustes del servidor web…', // 3dc67b18
        'web.unknown': 'Ahora mismo no se pudieron leer los ajustes del servidor web. No se cambió nada. Inténtelo de nuevo.', // 3a54ff9f
        'web.unavailable': 'Un sitio de redirección envía a todos los visitantes a su destino, así que no tiene ajustes del servidor web.', // d4b3c6c2
        'web.default': 'Predeterminado', // 21b111cb
        'web.custom': 'Personalizado', // 494ca78f
        'web.saved': 'Guardado. nginx comprobó los ajustes nuevos y ya los usa.', // b187e12f
        'web.saveFailed': 'No se guardaron los ajustes del servidor web.', // 4bc8e932
        'web.progress': 'Guardando los ajustes del servidor web de {name}', // c12e6878
        'web.step.check': 'Comprobando los valores', // f5d7eec3
        'web.step.save': 'Guardando los ajustes', // 2a3af213
        'web.step.web_server': 'Escribiendo los archivos de nginx, comprobándolos con nginx y recargando', // b343f649
        'web.step.web_server.note': 'Si nginx rechaza el cambio, se reponen los archivos anteriores.', // 22001cfe
        'web.index.title': 'Archivos de índice', // ffa24e4a
        'web.index.desc': 'El archivo que nginx abre cuando un visitante pide una carpeta.', // fb5d9b72
        'web.index.default': 'Predeterminado: {files}', // 61f8219c
        'web.index.placeholder': 'index.html index.php', // b57d9a5a
        'web.index.hint': 'Nombres de archivo separados por espacios, en el orden en que se prueban. Sin carpetas.', // 8afde5f6
        'web.cache.title': 'Caché del navegador para archivos estáticos', // b52f3d22
        'web.cache.desc': 'Los navegadores de los visitantes conservan las imágenes, fuentes, estilos y scripts durante este tiempo. Las páginas nunca se guardan en caché, así que los cambios del sitio se ven enseguida.', // d513e154
        'web.cache.off': 'Desactivado', // ca7981b4
        'web.cache.days': '{n} {n|one=día|other=días}', // 901bac8a
        'web.cache.day': '1 día', // fa665d95
        'web.mime.title': 'Tipos de archivo adicionales (MIME)', // e143d5e2
        'web.mime.desc': 'Se añaden a la lista propia de nginx; los tipos que ya conoce se quedan.', // 030e9bba
        'web.mime.type': 'Tipo, por ejemplo application/x-example', // dc5c3c1a
        'web.mime.ext': 'Extensiones, por ejemplo exa exb', // 37358d91
        'web.mime.add': 'Añadir un tipo de archivo', // a5d8b68f
        'web.headers.title': 'Cabeceras de respuesta', // 4857ffa1
        'web.headers.desc': 'Se envían con cada respuesta del sitio. La cabecera HSTS se establece en Seguridad › Certificado (HTTPS).', // 5460060d
        'web.headers.name': 'Cabecera, por ejemplo X-Frame-Options', // 28e2090e
        'web.headers.value': 'Valor, por ejemplo SAMEORIGIN', // 11a038fa
        'web.headers.add': 'Añadir una cabecera', // ca1b08e4
        'web.remove': 'Quitar', // c3812fc4
        'web.access.title': 'Acceso por dirección', // e37b0ea5
        'web.access.desc': 'Los certificados se siguen renovando elija lo que elija aquí.', // ca4f47e3
        'web.access.everybody': 'Cualquiera puede abrir el sitio', // c05a93a0
        'web.access.allow': 'Solo las direcciones de abajo', // 0807cce5
        'web.access.deny': 'Todos excepto las direcciones de abajo', // cea230c6
        'web.access.list': 'Una dirección IP o red por línea, por ejemplo 203.0.113.7 o 198.51.100.0/24', // a60b443c
        'web.access.selfNote': 'Asegúrese de que su propia dirección esté en la lista; de lo contrario, usted tampoco podrá abrir el sitio.', // 5c6ddeb5
        'web.node.title': 'Archivos estáticos de la aplicación', // 43a66a25
        'web.node.public': 'Servir directamente la carpeta public/', // d50f891b
        'web.node.publicHint': 'nginx sirve él mismo los archivos de la carpeta public/ de la aplicación, lo que es más rápido; todas las demás direcciones van a la aplicación. El resto de la carpeta de la aplicación nunca se sirve. No tiene efecto mientras la carpeta no exista.', // 726916ff
        'web.problem.index': 'Los archivos de índice son nombres de archivo con letras, cifras, puntos, guiones y guiones bajos, separados por espacios.', // d46b3bd3
        'web.problem.mime': 'Cada tipo de archivo necesita un tipo como application/x-example y al menos una extensión.', // 7f652527
        'web.problem.header': 'Cada cabecera necesita un nombre (letras, cifras y guiones) y un valor de una sola línea sin $.', // 0578ea44
        'web.problem.access': 'Escriba al menos una dirección IP o red, una por línea.', // 96e65179
        'web.directives.title': 'Directivas de nginx adicionales', // beb3e3da
        'web.directives.desc': 'Directivas de nginx para este sitio, leídas donde se sirve su contenido. Se comprueban con nginx antes de usarse; si nginx las rechaza, se queda el texto anterior.', // 36a8782d
        'web.directives.adminDesc': 'Como usted es el administrador, se comprueban la sintaxis de su texto y que nginx lo acepte; la lista de prohibiciones se aplica a revendedores y clientes.', // 4f68f330
        'web.directives.customerDesc': 'No se permite: include, root y alias, ningún *_pass, ssl_*, las rutas de registros y de archivos temporales, disable_symlinks, autoindex, xslt_stylesheet, PHP_VALUE y PHP_ADMIN_VALUE, ni nada que establezca un campo de esta pantalla. Las rutas deben estar dentro de la carpeta de este sitio, y el archivo que indiquen debe ser un archivo real de esa carpeta, no un enlace.', // 6757816a
        'web.directives.notApplied': 'El servidor no usa ahora estas directivas: la línea {line} ({directive}) ya no está permitida en este sitio. Cambie el texto y guárdelo; hasta entonces el sitio funciona sin ellas.', // 28ce2c3b
        'web.directives.placeholder': 'location = /old-page {\n    return 301 /new-page;\n}', // 2c8b98ea
        'web.directives.saved': 'Guardado. nginx comprobó las directivas y ya las usa.', // ab56ffc8
        'web.directives.progress': 'Guardando las directivas de nginx de {name}', // 02d88d99
        'web.directives.size': '{used} de {max} KB', // 2c577e48
        'web.directives.tooLarge': 'El texto es más largo de lo permitido; acórtelo para guardar.', // f5a84eaf
        'web.directives.byAdmin': 'Este sitio tiene directivas de nginx adicionales establecidas por el administrador del servidor.', // 18fdc52c
        'web.directives.offerOn': 'Los revendedores y clientes cuyo plan lo incluya pueden tener este cuadro.', // 6db5d7c4
        'web.directives.offerOff': 'Por ahora solo usted puede usar este cuadro. Puede ofrecerlo a revendedores y clientes; aun así, cada plan debe incluirlo.', // ccbf3b60
        'web.directives.offer': 'Ofrecer a revendedores y clientes', // 2ea95dc4
        'web.directives.unoffer': 'Dejar de ofrecer', // 23de2b31
        'web.directives.offerSaved': 'Guardado.', // fca046cc
        'web.errors.title': 'Páginas de error', // bf5ff890
        'web.errors.desc': 'Su propia página en lugar de la sencilla de nginx, para los errores que responde el propio nginx (un archivo que falta, una carpeta prohibida, una aplicación que no responde). El archivo ya debe estar en la carpeta del sitio. Una aplicación PHP que responde sus propios 404 lo sigue haciendo.', // 1221dd10
        'web.errors.code': 'Error', // 54a0e8c1
        'web.errors.path': 'Página, por ejemplo /errors/404.html', // 047b4886
        'web.errors.add': 'Añadir una página de error', // becc9b6c
        'web.problem.errorPage': 'Cada página de error es un archivo .html de este sitio, como /errors/404.html, y cada error figura una sola vez.', // ad69f5f9
        'err.WEB_ERROR_PAGE_MISSING': 'Una página de error todavía no está en la carpeta del sitio. Súbala antes; no se cambió nada.', // 96ef6be1
        'web.pageCache.title': 'Caché de páginas', // 23b71e17
        'web.pageCache.desc': 'nginx guarda páginas ya preparadas y responde a quienes vuelven sin ejecutar la aplicación, lo que es mucho más rápido. Nunca se guardan en caché: los visitantes con la sesión iniciada, cualquier cookie de sesión o de inicio de sesión, los formularios (todo lo que no sea GET) ni las páginas que la aplicación marca como privadas.', // 6b0fc561
        'web.pageCache.on': 'Guardar en caché las páginas de este sitio', // c5e240a8
        'web.pageCache.minutes': 'Cuánto tiempo se conserva una página', // 6572d970
        'web.pageCache.keep': 'Conservar {n} {n|one=minuto|other=minutos}', // 8ac90f56
        'web.pageCache.byAdmin': 'El administrador del servidor activó la caché de páginas de este sitio (las páginas se conservan {n} {n|one=minuto|other=minutos}).', // 07d16c5d
        'web.pageCache.clear': 'Vaciar caché', // d33461e6
        'web.pageCache.clearProgress': 'Vaciando la caché de páginas de {name}', // c739f3b7
        'web.pageCache.clearStep': 'Vaciando la carpeta de la caché en el servidor', // d999a777
        'web.pageCache.cleared': 'Vaciada. Los visitantes reciben ahora páginas recientes de la aplicación.', // 6364ebec
        'err.WEB_PAGE_CACHE_OFF': 'Este sitio no tiene caché de páginas, así que no hay nada que vaciar.', // a04559ac
        'err.WEB_PAGE_CACHE_CLEAR': 'La caché no se vació por completo. Puede vaciarla de nuevo sin riesgo.', // 694023ae
        'logs.keep.title': 'Cuánto tiempo se conservan los registros', // 66175d61
        'logs.keep.by.subscription': 'Los registros rotados de este sitio se conservan {n} {n|one=día|other=días} (establecido para esta suscripción).', // 40bcdc83
        'logs.keep.by.plan': 'Los registros rotados de este sitio se conservan {n} {n|one=día|other=días} (plan {plan}).', // ffbe04df
        'logs.keep.by.server': 'Los registros rotados de este sitio se conservan {n} {n|one=día|other=días} (valor predeterminado del servidor).', // 711167bf
        'logs.keep.by.system': 'El sistema conserva estos registros según su propia regla.', // 15f13b2c
        'logs.keep.bySystem': 'El sistema conserva estos registros según su propia regla.', // 15f13b2c
        'logs.keep.systemRule': 'El sistema rota los registros de nginx con esta frecuencia: {frequency}, y conserva {rotate}; un límite más corto aquí quita los más antiguos de este sitio.', // 41bacf52
        'logs.keep.systemUnknown': 'No se pudo leer la regla de rotación del sistema para nginx.', // 63fafee4
        'logs.keep.system': 'Como los conserva el sistema', // 42f519c9
        'logs.keep.days': '{n} {n|one=día|other=días}', // 901bac8a
        'logs.keep.scope': 'Se aplica a', // 6687458b
        'logs.keep.scope.subscription': 'Esta suscripción', // 11b5c0a2
        'logs.keep.scope.plan': 'Plan {plan}', // 01e2dfc7
        'logs.keep.scope.server': 'Todos los sitios de este servidor', // 1a6e4dda
        'logs.keep.save': 'Guardar', // 1509f561
        'logs.keep.saved': 'Guardado. Se quitaron los registros rotados más antiguos.', // 50df7838
        'logs.keep.progress': 'Cambiando cuánto tiempo se conservan los registros', // fa617f6d
        'logs.keep.sweep': 'Quitando los registros rotados más antiguos que el límite', // 25b56ba0
        'logs.keep.lost': 'Se perdió la respuesta; la página lee de nuevo el límite. Vuelva a guardar solo si no aparece.', // 8ff184dc
        'err.LOG_RETENTION_INVALID': 'Este límite no se puede usar.', // 2fed52e8
        'err.LOG_RETENTION_SWEEP': 'Guardado, pero no terminó la retirada de los registros más antiguos; se vuelve a intentar en un plazo de seis horas.', // cda31677
        'copy.title': 'Copiar este sitio web', // 7d1a9994
        'copy.desc': 'Copie los archivos de este sitio y, si quiere, una de sus bases de datos en otro sitio que usted gestione. Este sitio solo se lee; nada cambia en él.', // c23b4e83
        'copy.notCopyable': 'Este sitio no sirve archivos propios (redirección o solo DNS), así que no hay nada que copiar.', // 6c7c87c1
        'copy.noTargets': 'Usted no gestiona ningún otro sitio en el que copiar. Añada antes un dominio.', // 7305b480
        'copy.target': 'Copiar en', // c41837eb
        'copy.database': 'Base de datos', // fa7fe671
        'copy.filesOnly': 'Solo los archivos', // 4bae1c38
        'copy.withDatabase': 'Los archivos y la base de datos {name}', // c5065549
        'copy.databaseHint': 'La base de datos se copia en una base de datos nueva del destino. Su contraseña se muestra una sola vez al final.', // 82cf8fad
        'copy.start': 'Copiar', // e21f935f
        'copy.confirmTitle': '¿Copiar {from} en {to}?', // 98c088db
        'copy.confirmBody': 'Los archivos de este sitio se copian en {to}. Si {to} ya tiene contenido propio, se le pregunta de nuevo antes de sustituir nada.', // ca388b12
        'copy.overwriteTitle': '¿Sustituir el contenido de {to}?', // 6f52ac1f
        'copy.overwriteBody': '{to} ya tiene contenido. Primero se hace una copia de seguridad completa (puede restaurarla desde Copias de seguridad) y después la copia sustituye su carpeta web.', // 63726312
        'copy.overwrite': 'Crear copia de seguridad y sustituir', // d1bee63c
        'copy.progress': 'Copiando {from} en {to}', // 68d87c2b
        'copy.step.check': 'Comprobando ambos sitios y los límites', // 4005b1a3
        'copy.step.backup': 'Creando antes la copia de seguridad del destino', // f183f3aa
        'copy.step.database': 'Creando la base de datos de la copia', // 3b7d8855
        'copy.step.files': 'Copiando los archivos (y la base de datos)', // eaeca7df
        'copy.done': 'Listo. {to} tiene ahora una copia de este sitio.', // 088f6636
        'copy.doneBackup': 'Listo. {to} tiene ahora una copia de este sitio. Su contenido anterior está en la copia de seguridad {backup}.', // 63b86d23
        'copy.notEmpty': '{to} ya tiene contenido, así que todavía no se copió nada.', // 1ad8921e
        'copy.lost': 'Se perdió la respuesta, así que no se sabe si {to} recibió la copia. Abra {to} para comprobarlo; copie de nuevo solo si falta.', // ba8319bd
        'copy.dbTitle': 'La base de datos de la copia (solo se muestra ahora)', // 2f278be5
        'copy.dbNote': 'La configuración propia del sitio copiado todavía indica la base de datos de este sitio. Cámbiela por estos valores para que la copia use su propia base de datos.', // f976f9cf
        'copy.dbName': 'Base de datos', // fa7fe671
        'copy.dbUser': 'Usuario', // b512d97e
        'copy.dbPassword': 'Contraseña', // e7cf3ef4
        'err.SITE_COPY_TARGET': 'Ese sitio no puede ser el destino de una copia.', // 7f730951
        'err.SITE_COPY_TARGET_NOT_EMPTY': 'El destino ya tiene contenido.', // 6e9653a9
        'err.SITE_COPY_FAILED': 'La copia falló.', // 1bb7ab6d
        'err.SITE_COPY_UNKNOWN': 'No se sabe si la copia terminó.', // 5fd29674
        'err.SITE_COPY_DATABASE': 'No se pudo copiar la base de datos.', // 41fd525b
        'git.title': 'Desplegar desde Git', // c2a3cae3
        'git.desc': 'La carpeta web del sitio sigue una rama de un repositorio. El despliegue se ejecuta con la cuenta propia del sitio dentro de su aislamiento; los archivos que el repositorio no controla (los subidos) se quedan.', // 54a17a79
        'git.repo': 'Repositorio', // 13d6ff07
        'git.repoHint': 'https://… para un repositorio público, o una dirección SSH (git@host:owner/repo.git) con la clave de despliegue de este sitio para uno privado. No ponga nunca una contraseña en la dirección.', // 60969b9b
        'git.branch': 'Rama', // 52656e81
        'git.build': 'Instalar los paquetes y ejecutar el script de compilación después de cada despliegue (Node.js)', // 1f35730b
        'git.save': 'Guardar', // 1509f561
        'git.deploy': 'Desplegar ahora', // 67d8af17
        'git.deployTitle': '¿Desplegar {branch} en {site}?', // b42ef72b
        'git.deployBody': 'Los archivos controlados de la carpeta web se sustituyen por la última versión de la rama.', // cf9f1112
        'git.deployBodyBuild': 'Los archivos controlados de la carpeta web se sustituyen por la última versión de la rama; después se instalan los paquetes y se ejecuta el script de compilación. Reinicie la aplicación al terminar.', // ec42ca86
        'git.progress': 'Desplegando {site}', // 7dee7d6e
        'git.step': 'Obteniendo {branch} y poniéndola en su lugar', // a9beb251
        'git.done': 'Desplegado.', // 045d2288
        'git.failed': 'El despliegue terminó con un error; se muestran sus últimas líneas.', // 622289d6
        'git.missingAdmin': 'Git no está instalado en este servidor, así que no se desplegó nada. Instale Git en Componentes y despliegue de nuevo.', // 06d436df
        'git.missingOther': 'Git no está instalado en este servidor, así que no se desplegó nada. Pida al administrador del servidor que instale Git y después despliegue de nuevo.', // 2601f6a4
        'git.installGit': 'Instalar Git', // c5caf945
        'git.lastOk': 'El último despliegue se completó correctamente.', // a3154b1a
        'git.lost': 'Se perdió la respuesta; al pulsar Desplegar de nuevo se muestra el mismo despliegue, no se inicia otro.', // 9cd2d0ad
        'git.key.title': 'Clave de despliegue', // 5d5d4dda
        'git.key.desc': 'Para un repositorio SSH: añada la clave pública al repositorio como clave de despliegue de solo lectura. La clave privada nunca sale del servidor.', // 4ecf3486
        'git.key.none': 'Este sitio todavía no tiene clave de despliegue.', // 4a2db743
        'git.key.make': 'Crear una clave de despliegue', // 1d62cb67
        'git.key.replace': 'Crear una clave nueva', // fbba45d6
        'git.key.makeTitle': '¿Crear una clave de despliegue?', // d5c7a97a
        'git.key.makeBody': 'El servidor crea una clave nueva para este sitio. Su parte pública se muestra una sola vez; cópiela en las claves de despliegue del repositorio.', // 077ca4f5
        'git.key.replaceTitle': '¿Sustituir la clave de despliegue?', // 799ecf77
        'git.key.replaceBody': 'La clave actual deja de funcionar en todos los lugares donde se añadió. Añada la clave pública nueva al repositorio antes del próximo despliegue.', // 469ccce9
        'git.key.progress': 'Creando la clave de despliegue de {site}', // eca5e23a
        'git.key.made': 'Creada. Copie ahora la clave pública de abajo; no se vuelve a mostrar.', // e774f241
        'git.key.once': 'La clave pública, que solo se muestra ahora:', // 09cc46f2
        'err.GIT_DEPLOY_REFUSED': 'El despliegue desde Git rechazó esto.', // 17a2948e
        'node.env.title': 'Variables de entorno', // aac7246f
        'node.env.desc': 'Valores que la aplicación lee de su entorno. Al guardar se reinicia la aplicación, si está en ejecución, para que los lea. Un valor secreto no se vuelve a mostrar después de guardarlo.', // 977485a8
        'node.env.key': 'Nombre, por ejemplo DATABASE_URL', // fd7e1d3b
        'node.env.value': 'Valor', // 8e37953d
        'node.env.secret': 'Secreto', // 7e32a729
        'node.env.secretKept': 'Guardado (oculto). Déjelo vacío para conservarlo.', // be4d1c93
        'node.env.add': 'Añadir una variable', // dcb25ec5
        'node.env.saved': 'Guardado. La aplicación lee los valores nuevos.', // 3383e89f
        'node.env.savedStopped': 'Guardado. La aplicación los lee cuando se inicie.', // 41d24dbc
        'node.env.progress': 'Guardando el entorno de {name}', // 2d76ea87
        'node.env.step.check': 'Comprobando los nombres y los valores', // 49561fbc
        'node.env.step.save': 'Escribiendo el archivo de entorno en el servidor', // faa2538d
        'node.env.step.unit': 'Indicando el archivo a la aplicación', // df377f15
        'node.env.step.restart': 'Reiniciando la aplicación si está en ejecución', // e92dc256
        'node.env.problem': 'Cada variable necesita un nombre de letras mayúsculas, cifras y guiones bajos, y un valor de una sola línea; un valor secreto nuevo necesita al menos {min} caracteres.', // 0e1b4232
        'node.env.failed': 'No se guardó el entorno.', // b3baa7f6
        'node.scripts.title': 'Scripts del paquete', // 0b5347c8
        'node.scripts.desc': 'Ejecute uno de los scripts de package.json con la cuenta propia del sitio dentro de su aislamiento. Su salida se muestra mientras se ejecuta.', // 85ebe3c7
        'node.scripts.none': 'package.json no tiene scripts.', // f3723955
        'node.scripts.run': 'Ejecutar script', // ce2fe1d4
        'node.scripts.confirm': '¿Ejecutar “{script}” de {site}?', // 6e3e8c2a
        'node.scripts.confirmBody': 'npm ejecuta el script con la cuenta del sitio dentro de su aislamiento. La aplicación no se reinicia.', // 8ec77036
        'node.scripts.progress': 'Ejecutando “{script}” en {site}', // 48d67591
        'node.scripts.step': 'npm run {script}', // 3b7f5b9a
        'node.scripts.done': 'El script terminó.', // c3bbb1b8
        'node.scripts.failed': 'El script terminó con un error. Sus últimas líneas se muestran arriba.', // d80dd2f4
        'err.NODE_ENV_REFUSED': 'No se guardó el entorno.', // b3baa7f6
        'err.NODE_ENV_REFUSED.unit': 'Los valores están guardados en el servidor, pero no se pudo escribir el archivo de servicio de la aplicación, así que esta no se reinició y todavía no los lee; si está en ejecución, usa los valores con los que se inició. El administrador del servidor revisa ese archivo; después, guarde de nuevo los valores.', // c4f003cd
        'err.NODE_ENV_REFUSED.restart': 'Los valores están guardados, pero no se pudo reiniciar la aplicación, así que no se sabe si se ejecuta con ellos, sigue con los anteriores o se detuvo. Compruébelo con los controles de la aplicación e iníciela o reiníciela allí; si eso también falla, consulte con el administrador del servidor.', // 7ab683b1
        'err.NODE_ENV_REFUSED.reach_entry': 'Los valores están guardados, pero CelikPanel no pudo dar a la aplicación su puerto en este servidor, así que no se reinició y sigue ejecutándose con los valores anteriores. El administrador del servidor ve el motivo en Problemas actuales; cuando se haya corregido allí, guarde de nuevo los valores.', // 588ae34b
        'node.env.serverSaid': 'El servidor indicó: {message}', // 7bf9a094
        'err.WEB_SETTING_INVALID': 'Este valor no se puede usar.', // 4bde711e
        'err.WEB_DIRECTIVES_INVALID': 'Estas directivas no se pueden usar.', // fc851b44
        'err.WEB_DIRECTIVES_CLOSED': 'Las directivas de nginx adicionales no están disponibles para este sitio.', // 55d03205
        'err.WEB_SETTINGS_FILE_KEPT': 'El propietario del servidor modificó a mano el archivo de ajustes de este sitio, así que CelikPanel lo conservó y no cambió nada.', // 531e54f0
        'err.WEB_SETTINGS_NOT_READ': 'El propietario del servidor modificó el archivo de nginx del sitio, así que estos ajustes no se leerían. No se cambió nada.', // 7836df92
        'err.WEB_SETTINGS_NGINX_REFUSED': 'nginx rechazó este cambio. Se quedan los ajustes anteriores y el sitio funciona como antes.', // aba2c056
        'err.WEB_SETTINGS_NGINX_FAILING': 'La configuración de nginx del servidor ya no supera su propia comprobación, así que no se escribió nada. El administrador debe corregirla antes.', // abfdcd97
        'err.WEB_SETTINGS_UNAVAILABLE': 'Este sitio no tiene ajustes del servidor web.', // 8cdfe0ec
    },
    dnsEngine: {
        'dnsEngine.title': 'Servidor DNS autoritativo', // 8c8365f1
        'dnsEngine.subtitle': 'Elija PowerDNS o BIND. Solo uno usa el puerto 53; el otro permanece detenido para una posible reversión.', // 872b2811
        'dnsEngine.refresh': 'Actualizar estado', // 3ad232d5
        'dnsEngine.refreshing': 'Actualizando el estado del DNS…', // d0d214ca
        'dnsEngine.guard.title': 'Cambio de DNS de {engine} en curso', // ded0deb5
        'dnsEngine.guard.submitting': 'Aplicando y verificando el cambio de DNS.', // bcfd828c
        'dnsEngine.guard.verifying': 'Verificando el resultado con el servidor; los reintentos son automáticos.', // ae2b05f0
        'dnsEngine.guard.navigationLocked': 'Mantenga abierta esta página. La navegación se desbloquea cuando haya un resultado final verificado.', // 6c4dedeb
        'dnsEngine.guard.awaitingPhase': 'Esperando a que el servidor lo acepte', // 58a6b76e
        'dnsEngine.guard.awaitingUpdate': 'Aún sin informar', // 53173133
        'dnsEngine.guard.stalledStatus': 'Esperando nuevos avances del servidor', // 160a8301
        'dnsEngine.guard.deadlineStatus': 'No se pudo verificar el resultado del DNS', // 6f8ff879
        'dnsEngine.guard.recoveryStatus': 'La recuperación del DNS requiere atención', // 27b68f20
        'dnsEngine.guard.reconcileDue': 'CelikPanel lleva {minutes} {minutes|one=minuto|other=minutos} sin poder confirmar este cambio: en ese tiempo el servidor no ha registrado ningún paso nuevo.', // 2a02f037
        'dnsEngine.guard.reconcileOffer': 'CelikPanel sigue leyendo el estado cada 15 segundos y no cambia nada por sí solo. Como administrador de este servidor, usted puede elegir Comprobar ahora: CelikPanel compara entonces los datos guardados de este cambio con lo que hizo el servicio DNS y los da por cerrados si el cambio ha terminado. Eso queda registrado a nombre de su cuenta y no vuelve a iniciar el cambio.', // 9654d108
        'dnsEngine.guard.checkNow': 'Comprobar ahora', // 2937cffb
        'dnsEngine.guard.reconcileChecked': 'Comprobado a las {time}: el cambio todavía no ha terminado.', // d3667e48
        'dnsEngine.guard.reconcileUnread': 'Comprobado a las {time}, pero después no se pudo leer el estado del DNS.', // 2e368b3b
        'dnsEngine.guard.deadlineDue': 'CelikPanel ha dejado de comprobar este cambio por sí solo: llegó a su límite de seguridad sin un resultado final.', // 78095235
        'dnsEngine.guard.deadlineOffer': 'No se cambia nada por sí solo. Como administrador de este servidor, usted puede elegir Comprobar ahora: CelikPanel compara entonces los datos guardados de este cambio con lo que hizo el servicio DNS y los da por cerrados si el cambio ha terminado. Eso queda registrado a nombre de su cuenta y no vuelve a iniciar el cambio.', // c387be9f
        'dnsEngine.guard.awaitingStalled': 'El servidor no ha publicado esta operación exacta en dos minutos. Las comprobaciones de solo lectura continúan cada 15 segundos; no inicie de nuevo el cambio.', // 6442b81f
        'dnsEngine.guard.deadline': 'La verificación automática llegó a su límite de seguridad sin un resultado final exacto. La navegación sigue bloqueada. Recargue esta página para reiniciar la verificación de solo lectura; no inicie de nuevo el cambio.', // 34ab7c92
        'dnsEngine.stateUnavailable': 'No se pudo verificar el estado del DNS. Las acciones de instalar y cambiar están desactivadas.', // 547b2ad7
        'dnsEngine.stateInvalid': 'El servidor devolvió un estado del DNS no admitido. Las acciones siguen desactivadas.', // 276ebd2c
        'dnsEngine.state.unconfigured': 'Sin configurar', // dd1841d2
        'dnsEngine.state.ready': 'Listo', // 5fa7aac5
        'dnsEngine.state.unmanaged': 'Se detectó un DNS no gestionado', // a6a0107f
        'dnsEngine.stateHeld': 'Cambios retenidos', // 6f9a3b9c
        'dnsEngine.state.conflict': 'Conflicto de DNS', // 03621deb
        'dnsEngine.state.switching': 'Cambio en curso', // 5c04a7b6
        'dnsEngine.state.degraded': 'Requiere atención', // c1ebc781
        'dnsEngine.zoneSummary': '{zones} {zones|one=zona|other=zonas} · {pending} {pending|one=pendiente|other=pendientes} · {dnssec} con DNSSEC', // 5df3b668
        'dnsEngine.pendingPublication.catchingUp': '{zone}: el cambio está en vigor en este servidor; falta que el servidor DNS secundario se ponga al día. Nadie tiene que hacer nada: CelikPanel lo comprueba de nuevo por sí solo a las {time} y lo completa. Si esto se prolonga, compruebe que el servidor DNS secundario esté en funcionamiento y que se pueda acceder a él desde este servidor por el puerto TCP 53.', // 47447b32
        'dnsEngine.pendingPublication.automatic': '{zone}: el cambio está en vigor en este servidor y aún se está verificando en el servidor DNS secundario. Por ahora nadie tiene que hacer nada: CelikPanel lo comprueba de nuevo por sí solo a las {time}.', // 1f79e437
        'dnsEngine.pendingPublication.automaticSoon': '{zone}: el cambio está en vigor en este servidor y aún se está verificando en el servidor DNS secundario. Por ahora nadie tiene que hacer nada: CelikPanel lo comprueba de nuevo por sí solo en breve.', // 00e56d2f
        'dnsEngine.pendingPublication.owner': '{zone}: el cambio está en vigor en este servidor, pero espera a un administrador del servidor. La página de ese dominio indica qué hacer; CelikPanel no lo reintenta por sí solo.', // 2eb72d2b
        'dnsEngine.followUp.waits': 'El cambio de servidor DNS está hecho, pero su último paso (abrir el DNS, puerto 53, en el cortafuegos, o poner en orden las zonas de un PowerDNS que ya existía, y después la comprobación de componentes) está en espera porque hay otro cambio en curso en este servidor o el gestor de paquetes sigue ocupado. Hasta entonces es posible que el DNS no responda desde el exterior como se espera. Nadie tiene que hacer nada: CelikPanel termina este paso por sí solo cuando el servidor quede libre; Actualizar estado, en esta tarjeta, lo intenta de inmediato.', // d76d7e79
        'dnsEngine.followUp.pending': 'El cambio de servidor DNS está hecho, pero su último paso (abrir el DNS, puerto 53, en el cortafuegos, o poner en orden las zonas de un PowerDNS que ya existía, y después la comprobación de componentes) no terminó, así que es posible que el DNS no responda desde el exterior como se espera. Quién actúa: el administrador del servidor. Siguiente paso: pulse Actualizar estado en esta tarjeta; ejecuta ese paso de nuevo y la tarjeta indica cuándo ha terminado. Si sigue así, Componentes muestra qué ocurre.', // 70195559
        'dnsEngine.followUp.refused': 'El nuevo cambio de servidor DNS no se inició y no se cambió nada; inícielo de nuevo cuando termine este.', // 47f4e63e
        'dnsEngine.pendingPublication.held': 'Los demás cambios de DNS están guardados y se publican cuando se complete este.', // 9cf44d88
        'dnsEngine.pair.primaryWaiting': 'Principal activo · a la espera de que el secundario demuestre tener el catálogo exacto', // be02994c
        'dnsEngine.pair.primaryReady': 'Principal y secundario verificados', // b8fc03f6
        'dnsEngine.pair.secondaryReadOnly': 'Secundario unidireccional · publicación local desactivada', // 8ed4cf05
        'dnsEngine.pair.secondaryReady': 'Secundario verificado · las zonas proceden del principal', // db462a15
        'dnsEngine.pair.secondaryWaiting': 'Secundario · a la espera del catálogo del principal', // 30588ae2
        'dnsEngine.pair.roleUnresolved': 'No se pudo verificar la función en la pareja', // a5f93713
        'dnsEngine.engine.pdns.description': 'PowerDNS gestionado por el panel, con publicación de zonas en SQLite y compatible con servidores emparejados.', // 1828e249
        'dnsEngine.engine.bind.description': 'DNS autoritativo BIND gestionado por el panel. El servidor verifica su disponibilidad antes de cualquier cambio.', // 894b7915
        'dnsEngine.status.active': 'Activo', // 92340695
        'dnsEngine.status.installed_standby': 'Instalado, en reserva', // 28e48c01
        'dnsEngine.status.available': 'Disponible', // e6744473
        'dnsEngine.status.unmanaged': 'No gestionado', // 4b8d64fa
        'dnsEngine.status.conflict': 'Conflicto', // 014659ab
        'dnsEngine.reviewInstall': 'Revisar la instalación', // f7d90f63
        'dnsEngine.reviewSwitch': 'Revisar el cambio', // fd67d8fb
        'dnsEngine.reviewAdopt': 'Revisar antes de hacerse cargo', // b719bffc
        'dnsEngine.reviewReconfigure': 'Revisar la configuración del secundario', // 07095456
        'dnsEngine.reviewReinstall': 'Reinstalar el servidor DNS activo', // 5289fe78
        'dnsEngine.activeNow': 'Sirve el DNS ahora', // 2a774cb0
        'dnsEngine.resolveConflict': 'Resuelva antes el conflicto', // 1744c947
        'dnsEngine.reviewSafety': 'La revisión nunca cambia el servidor. Pide al servidor una vista previa exacta; para instalar, hacerse cargo de lo existente, reconfigurar o cambiar hace falta otra acción confirmada aparte.', // f0cdbb94
        'dnsEngine.topologyEditorTitle': 'Identidad DNS y topología', // bccf3d82
        'dnsEngine.topologyEditorBind': 'BIND debe volver a un estado de listo verificado antes de que se pueda editar su identidad DNS individual.', // b6468808
        'dnsEngine.topologyEditorSwitching': 'Los cambios de identidad DNS están bloqueados mientras el servidor cambia de motor DNS.', // c6dcd494
        'dnsEngine.topologyEditorUnsafe': 'Los cambios de identidad DNS están bloqueados hasta que se resuelva el estado del DNS: no gestionado, en conflicto o degradado.', // 42fc4d35
        'dnsEngine.topologyEditorUnconfigured': 'Hace falta una identidad DNS guardada antes de poder revisar la primera instalación de BIND o PowerDNS.', // d3a5cb39
        'dnsEngine.manualRecoveryTitle': 'No se pudo verificar a quién pertenece el DNS', // 1334b4d1
        'dnsEngine.manualRecoveryDescription': 'CelikPanel detectó un DNS en este servidor, pero no pudo demostrar que su configuración activa esté gestionada por el panel. Revise y corrija fuera de CelikPanel el servicio DNS existente y después use Actualizar estado. La identidad DNS y todas las acciones de instalar, hacerse cargo de lo existente, reconfigurar o cambiar siguen bloqueadas hasta que se verifique a quién pertenece.', // 38cf072d
        'dnsEngine.heldTitle': 'Un cambio interrumpido retiene este servidor', // ea735374
        'dnsEngine.identity.stageTitle': 'Prepare la identidad DNS antes de la instalación', // 117df6d9
        'dnsEngine.identity.stageDescription': 'Guarde primero la pareja de servidores de nombres, la función de este servidor y la asignación del servidor asociado. Este paso no instala, inicia ni publica ningún servidor DNS. La instalación de BIND o PowerDNS de más abajo aplica y verifica exactamente el plan guardado.', // ef6c5d09
        'dnsEngine.identity.takeoverStageTitle': 'Prepare la identidad DNS antes de hacerse cargo de este servidor DNS', // 59282b98
        'dnsEngine.identity.takeoverStageDescription': 'Guarde primero la pareja de servidores de nombres, la función de este servidor y la asignación del servidor asociado. Este paso no se hace cargo del servidor DNS que ya hay en este servidor, ni lo inicia ni lo cambia. La acción de más abajo aplica y verifica exactamente el plan guardado.', // b899d7e9
        'dnsEngine.identity.legacyReconfigureTitle': 'Prepare el PowerDNS existente como secundario unidireccional', // 7905a9c8
        'dnsEngine.identity.legacyReconfigureDescription': 'Guarde primero la identidad exacta de la pareja. La siguiente operación revisada toma una instantánea de la base de datos vacía y la configuración del PowerDNS existente, lo reconfigura directamente como secundario, lo reinicia y demuestra el catálogo del principal. No se usa ningún motor DNS temporal.', // 2a68e698
        'dnsEngine.identity.legacyPairedDirect': 'Configure este PowerDNS existente directamente como secundario de solo lectura. Una instantánea exacta de reversión protege su base de datos y su configuración.', // 55f8185e
        'dnsEngine.identity.stageAction': 'Guardar plan de identidad DNS', // 2a965bdc
        'dnsEngine.identity.stageSavedAction': 'Plan de identidad DNS guardado', // 88982ddf
        'dnsEngine.identity.stageSuccess': 'Plan de identidad DNS guardado. Ya puede revisar más abajo la operación del servidor DNS.', // 889f972a
        'dnsEngine.identity.stageInvalid': 'El servidor no confirmó que la identidad DNS quedara preparada. No se dio nada por hecho; actualice la vista antes de volver a intentarlo.', // e8a2b0ff
        'dnsEngine.identity.stageDraft': 'Este borrador no publica DNS. Guárdelo primero y después revise e inicie expresamente la instalación del servidor DNS más abajo.', // ef2d5f65
        'dnsEngine.identity.reviewLocked': 'Guarde más arriba el plan exacto de identidad DNS antes de revisar la instalación o la reconfiguración de un servidor DNS.', // 77ca421a
        'dnsEngine.identity.bindReady': 'El BIND gestionado está listo', // 2d55ed12
        'dnsEngine.identity.bindPairedUnsupported': 'Establezca antes la identidad de la pareja. Una vez emparejados, cada servidor puede usar BIND o PowerDNS por separado.', // f7661a54
        'dnsEngine.identity.pairedTitle': 'Identidad de la pareja verificada', // d81cdbc1
        'dnsEngine.identity.pairedLocked': 'Esta identidad la comparten ambos servidores y permanece fija mientras la pareja esté activa. PowerDNS y BIND se pueden elegir por separado en cada servidor.', // b990dfa6
        'dnsEngine.reviewTitle': 'Revisar el cambio de {engine}', // 1c321baf
        'dnsEngine.reviewDescription': 'Esta es una vista previa de solo lectura. Compruebe todos los efectos e impedimentos antes de iniciar expresamente la operación.', // 0533f6e9
        'dnsEngine.reviewLoading': 'Verificando los paquetes, las zonas, la topología, DNSSEC y el puerto 53…', // bb1e5aee
        'dnsEngine.previewFailed': 'No se pudo cargar la vista previa del cambio de DNS. No se cambió nada.', // 363e0c20
        'dnsEngine.previewInvalid': 'No se pudo verificar la vista previa del cambio de DNS. No se cambió nada.', // 0d9ab738
        'dnsEngine.preview.action': 'Operación', // 0f044feb
        'dnsEngine.preview.zones': 'Zonas', // a53aa373
        'dnsEngine.preview.pending': 'Zonas pendientes', // 640d4aa6
        'dnsEngine.preview.dnssec': 'Zonas con DNSSEC', // f819213c
        'dnsEngine.preview.topology': 'Topología', // ce0355be
        'dnsEngine.preview.downtime': 'Interrupción prevista', // b2b85536
        'dnsEngine.action.install': 'Instalar y activar', // 6479e23d
        'dnsEngine.action.switch': 'Cambiar el servidor activo', // 58bcbee6
        'dnsEngine.action.adopt': 'Hacerse cargo de la instalación existente', // 8c506415
        'dnsEngine.action.reconfigure': 'Reconfigurar el PowerDNS existente como secundario', // f14aaa97
        'dnsEngine.action.reinstall_active': 'Reinstalar el servidor DNS activo', // 5289fe78
        'dnsEngine.action.adopt_unmanaged': 'Hacerse cargo del servidor DNS existente', // 09138df3
        'dnsEngine.topology.unconfigured': 'Sin configurar', // dd1841d2
        'dnsEngine.topology.standalone': 'Individual', // c697bed3
        'dnsEngine.topology.paired': 'Servidores emparejados', // 11e6ff9e
        'dnsEngine.noDowntimeExpected': 'Ninguna prevista', // b386cd7f
        'dnsEngine.downtimeSeconds': 'Hasta {seconds} segundos', // bd9fb5aa
        'dnsEngine.impactsTitle': 'Lo que hará el servidor', // eeea40b2
        'dnsEngine.impact.installTarget': 'Instalar el paquete DNS de destino y su configuración gestionada por el panel.', // 34b09898
        'dnsEngine.impact.validateTarget': 'Validar toda la configuración de destino antes de que pueda atender tráfico.', // d3e5868a
        'dnsEngine.impact.publishZones': 'Publicar las zonas actuales del panel en el servidor DNS de destino.', // fb362e0b
        'dnsEngine.impact.stopSource': 'Detener el servidor DNS activo solo cuando el de destino esté listo.', // c1f1919a
        'dnsEngine.impact.startTarget': 'Iniciar el servidor de destino en el puerto 53 TCP y UDP y verificarlo.', // cdba0082
        'dnsEngine.impact.briefInterruption': 'Es posible que el DNS no responda durante un momento en el cambio final.', // 29ed0754
        'dnsEngine.impact.keepStandby': 'Conservar instalado pero detenido el paquete anterior, en reserva para una reversión.', // f13473cd
        'dnsEngine.impact.adoptExisting': 'Verificar la instalación existente gestionada por el panel y registrarla como la autoridad DNS activa.', // 8138d5b6
        'dnsEngine.impact.replaceExisting': 'Sustituir la base de datos de ejecución de PowerDNS, que se ha verificado que está vacía, y la configuración gestionada, con una instantánea exacta para la reversión.', // 9f7e94e9
        'dnsEngine.impact.restartTarget': 'Reiniciar PowerDNS una vez para que se active la nueva configuración de secundario.', // 49129623
        'dnsEngine.impact.configureSecondary': 'Registrar solo la recepción del catálogo del principal; este secundario no puede crear ni publicar zonas locales del panel.', // 5f072521
        'dnsEngine.impact.replaceForeignConfig': 'Sustituir la configuración existente de este servidor DNS por la de CelikPanel, con una instantánea que la reversión restaura con exactitud.', // e9e851a9
        'dnsEngine.impact.reloadTarget': 'Recargar el servidor sin detenerlo para que tome la nueva configuración; sigue respondiendo en todo momento.', // d1f964fe
        'dnsEngine.impact.keepUnknownZones': 'Las zonas que este servidor responde hoy y que CelikPanel no conoce se siguen respondiendo, pero CelikPanel no las gestiona.', // 03b2470c
        'dnsEngine.impact.unknown': 'El servidor informó de otro cambio gestionado; actualice o recargue el panel para ver su descripción exacta.', // d49e3035
        'dnsEngine.blockersTitle': 'La operación no puede empezar', // 1863e4d0
        'dnsEngine.blocker.identityRequired': 'Guarde más arriba la identidad DNS y la topología antes de instalar o reconfigurar la autoridad DNS, o de hacerse cargo de ella.', // 17826ffc
        'dnsEngine.blocker.pairedTopology': 'El motor de destino no admite la topología DNS emparejada de este servidor.', // 123e07cd
        'dnsEngine.blocker.dnssec': 'Una o más zonas usan un DNSSEC que el motor de destino no puede gestionar de forma segura.', // 873181f8
        'dnsEngine.blocker.pendingZones': 'La publicación de zonas sigue pendiente. Espere a que todas las zonas estén al día.', // d2d149ba
        'dnsEngine.blocker.operationRunning': 'Hay otra operación en curso en el servidor.', // a2d15da4
        'dnsEngine.blocker.unmanaged': 'Hay que revisar antes un servidor DNS o una configuración no gestionados.', // 133281f7
        'dnsEngine.blocker.mutationsHeld': 'Este servidor retiene todos los cambios hasta que se resuelva una operación interrumpida. Es posible que el propio motor DNS esté bien; el panel no puede afirmarlo mientras dure la retención.', // 0c1360ff
        'dnsEngine.blocker.portConflict': 'Otro proceso usa el puerto 53 TCP o UDP.', // b894b3d4
        'dnsEngine.blocker.sourceDegraded': 'El servidor DNS activo está degradado; restablézcalo antes de cambiar.', // d2207176
        'dnsEngine.blocker.targetUnavailable': 'El servidor DNS de destino no está disponible en este sistema operativo.', // 39b5d511
        'dnsEngine.blocker.pdnsPrimarySwitchPaused': 'El uso de PowerDNS como principal en una pareja DNS está en pausa hasta que se complete la compatibilidad con el catálogo nativo y la reversión. Deje en funcionamiento el servidor DNS actual, si lo hay; revise otro motor u otro plan de topología.', // eaede0a0
        'dnsEngine.blocker.bindSourcePdnsSwitchUnsupported': 'Cambiar a PowerDNS un servidor BIND en funcionamiento no se admite en esta versión: un cambio interrumpido no tendría ninguna vía de recuperación independiente del agente. BIND sigue sirviendo; no se cambió nada. Para usar PowerDNS, instálelo en un servidor que todavía no tenga motor DNS o espere a una versión que indique que admite este cambio.', // 9b63c127
        'dnsEngine.blocker.pdnsUntestedSystem': 'PowerDNS no se ha probado en el sistema de este servidor, así que no se instala aquí. El servidor DNS actual sigue respondiendo; no se cambió nada. En este sistema, use BIND para el DNS.', // fa37e913
        'dnsEngine.blocker.pdnsArchSetupOnly': 'En Arch Linux, PowerDNS solo se instala en un servidor que todavía no tenga ningún programa DNS, como servidor DNS principal o secundario (tal como lo hace la configuración del servidor). En esta versión no se ofrece en Arch Linux cambiar a PowerDNS un servidor DNS existente ni reinstalar o reconfigurar PowerDNS. El servidor DNS actual sigue respondiendo; no se cambió nada. Para este cambio, use BIND o un servidor con Debian 13.', // 612b91b6
        'dnsEngine.blocker.agentIncompatible': 'El panel y el agente no ofrecen la misma capacidad de motor DNS. Termine de actualizar ambos y después actualice la vista.', // d5feb878
        'dnsEngine.blocker.alreadyActive': 'El servidor DNS seleccionado ya está activo.', // 1e233a56
        'dnsEngine.blocker.staleRevision': 'El estado del DNS cambió después de cargarse esta página. Actualice la vista y revise de nuevo.', // 4332edae
        'dnsEngine.blocker.optionsUnadoptable': 'Este servidor escribe un ajuste que gestiona CelikPanel de una forma de la que CelikPanel no puede hacerse cargo. Se indica abajo, con su archivo y su línea.', // dd1a9cd5
        'dnsEngine.blocker.viewsUnadoptable': 'La configuración DNS de este servidor está dividida en vistas (view). CelikPanel todavía no puede gestionar un servidor configurado así. Se indica abajo, con su archivo y su línea.', // d5f432e7
        'dnsEngine.blocker.configUnreadable': 'CelikPanel no pudo leer toda la configuración DNS de este servidor, así que no puede demostrar que sea un servidor que pueda gestionar. Se indica abajo, con su archivo y su línea.', // 40c789c7
        'dnsEngine.blocker.unknown': 'El servidor informó de un impedimento desconocido. Recargue o actualice el panel.', // 66298467
        'dnsEngine.downtimeAcknowledgement': 'Entiendo que el DNS autoritativo puede no estar disponible durante un momento en este cambio.', // 1693a3df
        'dnsEngine.adoption.title': 'Este servidor ya tiene un servidor DNS que CelikPanel no instaló.', // 12608d3e
        'dnsEngine.adoption.body': 'Al hacerse cargo de él, CelikPanel sustituye su configuración por la propia y lo inicia. Las zonas que responde hoy y que CelikPanel no conoce se siguen respondiendo, pero CelikPanel no las gestiona.', // 3119d600
        'dnsEngine.adoption.acknowledgement': 'Entiendo que CelikPanel sustituirá la configuración de este servidor DNS y lo iniciará, y que las zonas que responde hoy y que CelikPanel no conoce se seguirán respondiendo sin que CelikPanel las gestione.', // 8023c76c
        'dnsEngine.adoption.titleRunning': 'En este servidor está en ejecución un servidor DNS que CelikPanel no instaló.', // 51e77503
        'dnsEngine.adoption.bodyRunning': 'Al hacerse cargo de él, CelikPanel sustituye su configuración por la propia y lo recarga sin detenerlo, así que sigue respondiendo en todo momento. Las zonas que responde hoy y que CelikPanel no conoce se siguen respondiendo, pero se quedan en los archivos propios de este servidor y CelikPanel no las gestiona. Además, los ajustes de CelikPanel, sin recursión ni transferencias de zona, se aplican ahora a todo el servidor.', // db95ad03
        'dnsEngine.adoption.acknowledgementRunning': 'Entiendo que CelikPanel sustituirá la configuración de este servidor DNS y lo recargará, y que las zonas que responde hoy y que CelikPanel no conoce se seguirán respondiendo, pero CelikPanel no las gestionará.', // d0dc521d
        'dnsEngine.adoption.settingsTitle': 'Ajustes de los que se hace cargo CelikPanel', // bc80e6cd
        'dnsEngine.adoption.settingsIntro': 'Este servidor los establece en {file}. A partir de ahora los gestiona CelikPanel, y una reversión deja el archivo exactamente como está hoy.', // 6f3190ed
        'dnsEngine.adoption.settingsNow': 'Ahora', // fe18013d
        'dnsEngine.adoption.settingsAfter': 'Después', // 7b68fe55
        'dnsEngine.adoption.settingsUnchanged': 'Mismo valor: no cambia nada', // 330c723d
        'dnsEngine.adoption.settingsLine': 'línea {line}', // 29e158ea
        'dnsEngine.adoption.refusalTitle': 'CelikPanel no puede hacerse cargo de este servidor tal como está', // 66bdefb5
        'dnsEngine.adoption.refusal.nested_scope': '{directive} está dentro de otro bloque en {file}, línea {line}. CelikPanel solo se hace cargo de un ajuste escrito directamente en el bloque options. Llévelo allí o quítelo y revise de nuevo este cambio.', // 3384cec6
        'dnsEngine.adoption.refusal.not_a_statement': '{directive} aparece en {file}, línea {line}, donde CelikPanel no puede leerlo como un ajuste independiente. Escríbalo en su propia línea del bloque options o quítelo y revise de nuevo este cambio.', // 1170f659
        'dnsEngine.adoption.refusal.unterminated': 'A {directive}, en {file}, línea {line}, le falta el punto y coma de cierre dentro del bloque options, así que CelikPanel no puede saber dónde termina. Corríjalo o quítelo y revise de nuevo este cambio.', // a41e5922
        'dnsEngine.adoption.refusal.unknown': '{directive}, en {file}, línea {line}, está escrito de una forma de la que CelikPanel no puede hacerse cargo. Simplifíquelo o quítelo y revise de nuevo este cambio.', // e3f81a12
        'dnsEngine.adoption.viewsTitle': 'CelikPanel todavía no puede gestionar este servidor', // a9a87bb1
        'dnsEngine.adoption.views.declared': 'Este servidor responde desde vistas (view): {file} declara una en la línea {line}. BIND permite que una vista prevalezca sobre los ajustes que gestiona CelikPanel y, en cuanto existe una, todas las zonas deben estar dentro de alguna, así que CelikPanel daría por suyos unos ajustes que no controla. Está previsto admitir las vistas. Hasta entonces, CelikPanel puede hacerse cargo de un servidor cuyas zonas y ajustes no estén divididos en vistas; si no, quite las vistas de {file} y revise de nuevo este cambio.', // e0f7d332
        'dnsEngine.adoption.views.unreadable': 'CelikPanel no pudo seguir la configuración que este servidor incluye en {file}, línea {line}, así que no puede saber si el servidor responde desde vistas (view), y una vista prevalecería sobre los ajustes que gestiona CelikPanel. Haga que ese archivo se pueda leer o quite la línea que lo incluye y revise de nuevo este cambio.', // e9c933fc
        'dnsEngine.requestIDFailed': 'No se pudo crear un ID de operación seguro. No se cambió nada.', // 8d5dd3bf
        'dnsEngine.recoveryUnavailable': 'Esta pestaña no pudo guardar los datos de recuperación. No se cambió nada.', // d5fcf204
        'dnsEngine.switchFailed': 'El cambio de DNS no se inició. Actualice el estado antes de volver a intentarlo.', // bf3aad87
        'dnsEngine.switchAppliedNeedsRefresh': 'El cambio de DNS se aplicó, pero los pasos posteriores están incompletos. Verifique o actualice el estado del DNS antes de continuar.', // 0a28ed1b
        'dnsEngine.switchPartialUnverified': 'La operación fue parcial y no se demostró ningún cambio de DNS. Verifique el estado del DNS antes de continuar.', // fb8c25bd
        'dnsEngine.switchAmbiguous': 'La conexión se cortó antes de conocerse el resultado. Verifique el estado actual del DNS antes de continuar.', // 325f0e26
        'dnsEngine.switchCompleted': 'El cambio de DNS se completó y se verificó.', // e1aec19a
        'dnsEngine.operation.title': 'Operación de DNS', // b4c7272d
        'dnsEngine.operation.status.running': 'El servidor está aplicando este cambio.', // 4071b9b7
        'dnsEngine.operation.status.rolling_back': 'El servidor está restaurando el estado anterior verificado.', // 8b38998a
        'dnsEngine.operation.status.recovery_required': 'La operación en el servidor terminó, pero el panel todavía tiene que verificar o restaurar el estado del DNS.', // 7b2ce3ec
        'dnsEngine.operation.status.succeeded': 'El cambio se completó y se verificó.', // 9bb6b6be
        'dnsEngine.operation.status.rolled_back': 'El cambio no se confirmó; se restauró el estado anterior verificado.', // 3aeea67f
        'dnsEngine.operation.status.failed': 'El cambio falló y requiere atención.', // c281f8b5
        'dnsEngine.operation.autoTracking': 'Se actualiza automáticamente', // 64f4adcb
        'dnsEngine.operation.target': 'Servidor de destino', // 41d270d7
        'dnsEngine.operation.phase': 'Fase actual', // 44c03cec
        'dnsEngine.operation.elapsed': 'Tiempo transcurrido', // 4bbe7283
        'dnsEngine.operation.updated': 'Última actualización', // b36e466c
        'dnsEngine.operation.id': 'ID de operación', // 05a6857f
        'dnsEngine.operation.lastError': 'Último error:', // af73af02
        'dnsEngine.operation.phase.planned': 'Previsto', // fb6f7c93
        'dnsEngine.operation.phase.staging': 'Preparando', // cf1aa6cc
        'dnsEngine.operation.phase.staged': 'Preparado', // 37932e60
        'dnsEngine.operation.phase.activating': 'Instalando y activando', // c16102c4
        'dnsEngine.operation.phase.verifying': 'Verificando el servicio DNS', // ef42f9fb
        'dnsEngine.operation.phase.rolling_back': 'Restaurando el estado anterior', // d977b444
        'dnsEngine.operation.phase.committed': 'Confirmado', // dd906185
        'dnsEngine.operation.phase.rolled_back': 'Revertido', // 71592236
        'dnsEngine.operation.phase.failed': 'Falló', // 031a8f0f
        'dnsEngine.operation.elapsedSeconds': '{seconds} s', // ae1a4a1e
        'dnsEngine.operation.elapsedMinutes': '{minutes} min', // e1bded87
        'dnsEngine.operation.elapsedHours': '{hours} h {minutes} min', // f0fefa11
        'dnsEngine.operation.trackingReadFailed': 'El seguimiento automático no pudo verificar el último estado del DNS. La última operación verificada sigue bloqueada y el seguimiento se reintenta automáticamente.', // ee1efa72
        'dnsEngine.operation.trackingDelayed': 'Esta operación tarda más de lo previsto. El seguimiento automático continúa cada 15 segundos; no inicie de nuevo el cambio.', // b62983ba
        'dnsEngine.trackingReconcileFailed': 'El panel no pudo cotejar esta operación con el servidor. La última fase guardada sigue visible; no inicie de nuevo el cambio.', // 6680b3e2
        'dnsEngine.starting': 'Iniciando…', // bbe5fc3b
        'dnsEngine.confirm': 'Iniciar este cambio de DNS', // 8127cf8a
    },
};
