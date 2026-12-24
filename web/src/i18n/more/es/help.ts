// Written by scripts/translations.mjs; do not edit by hand.
export const help: Record<string, string> = {
    'bind.what': 'BIND es el servidor DNS más antiguo y más usado de internet. En este panel es la alternativa a PowerDNS: responde a las consultas DNS de los dominios alojados y, como ambos hacen el mismo trabajo en el mismo puerto, en un servidor solo funciona uno de los dos. Elija BIND si lo conoce bien o si necesita alguna de sus funciones específicas.', // 5a242918
    'bind.tips.0': 'Siempre que pueda, gestione los registros en la página DNS: la mayoría de los accidentes de DNS ocurren al editar a mano los archivos de zona.', // e4e8a3c0
    'bind.tips.1': 'Si edita un archivo de configuración o de zona de la lista, reinicie después y consulte enseguida el registro de abajo para confirmar que todas las zonas se cargaron sin errores.', // 2efe91ba
    'bind.tips.2': 'Una sola errata en un archivo de zona puede dejar fuera de línea todo ese dominio, así que cambie una cosa cada vez.', // a5033984
    'bind.tips.3': 'BIND y PowerDNS no pueden atender el puerto 53 a la vez. El panel mantiene activo solo uno; el otro puede seguir instalado y detenido, en reserva para una reversión segura.', // 863c3786
    'bind.symptom.0': 'No se inicia (o desapareció un dominio) después de editar la configuración.', // abe2c7b5
    'bind.fix.0': 'El registro de abajo indica el archivo y la línea exactos donde falló. Deshaga su último cambio en el editor y reinicie. Si el mensaje no se entiende, no haga suposiciones: es un buen momento para recurrir a un experto.', // 7e8408e6
    'bind.symptom.1': 'Un dominio alojado no se resuelve.', // 562dade6
    'bind.fix.1': 'Compruebe que el servicio esté en ejecución, confirme los registros en la página DNS y verifique que en el registrador los servidores de nombres del dominio apunten a este servidor. Recuerde que los cambios pueden tardar en propagarse tanto como el TTL del registro.', // 944e7f54
    'bind.symptom.2': 'No se inicia y el registro indica que el puerto 53 está en uso.', // 22cfdbd7
    'bind.fix.2': 'PowerDNS (u otro servidor DNS) sigue en ejecución. En cada servidor solo cabe un servidor DNS: detenga o desinstale el otro.', // 06db2013
    'clamav.what': 'ClamAV es un antivirus. Analiza archivos en busca de virus y otro software malicioso; lo más habitual, los adjuntos de correo y los archivos que los usuarios suben a este servidor. Mantiene al día sus definiciones de virus por sí solo; lo necesita sobre todo si este servidor gestiona correo o admite la subida de archivos.', // 4e2b31ff
    'clamav.tips.0': 'Tenga paciencia al iniciarlo: el primer inicio (y cada reinicio) puede tardar unos minutos mientras carga en memoria las definiciones de virus. Es normal.', // c02114c7
    'clamav.tips.1': 'ClamAV consume mucha memoria: a menudo necesita más de 1 GB de RAM incluso en reposo. En un servidor pequeño, consérvelo solo si de verdad lo usa.', // 9b7a82b7
    'clamav.tips.2': 'Busque en el registro de abajo los mensajes de actualización de la base de datos para confirmar que las definiciones siguen al día; el actualizador funciona junto al analizador.', // 93d85148
    'clamav.tips.3': 'Si este servidor no gestiona correo ni archivos subidos por usuarios, desinstalar ClamAV es una forma segura de liberar mucha memoria.', // dd06a86f
    'clamav.symptom.0': 'Parece quedarse mucho tiempo en “iniciando”.', // 560d5ed0
    'clamav.fix.0': 'Dele varios minutos: cargar la base de datos de virus es realmente lento. Reinícielo solo si el registro de abajo muestra un error de verdad.', // 62009885
    'clamav.symptom.1': 'El servidor se volvió lento o se quedó sin memoria después de instalarlo.', // 12b46110
    'clamav.fix.1': 'ClamAV necesita mucha RAM. En servidores con menos de unos 2 GB libres, desinstálelo o amplíe el servidor.', // 51206231
    'clamav.symptom.2': 'El registro advierte de que la base de datos de virus está desactualizada.', // 6b267bfc
    'clamav.fix.2': 'Reinicie el servicio para que el actualizador se ejecute de nuevo. Si la advertencia sigue apareciendo, es posible que el servidor no llegue a los servidores de actualización; conviene que un experto revise la conexión saliente.', // 57861bb0
    'domain-connection.what': 'Un dominio no funciona hasta que internet sabe quién responde por ese nombre. Esta sección muestra en vivo cuál es ahora esa respuesta y le indica exactamente qué debe introducir en su registrador para que sea correcta. Es un ajuste que se hace una sola vez en la empresa donde compró el dominio.', // 4c4d1bb4
    'domain-connection.tips.0': 'Hay dos vías igualmente válidas: dejar la gestión del DNS en manos de este servidor (Vía A) o dejar el DNS donde está y solo dirigir la dirección aquí (Vía B).', // 97cebb4a
    'domain-connection.tips.1': 'Con el DNS local, el panel puede mantener los registros de correo. Con un proveedor de DNS externo, copie allí los registros de correo y autenticación recomendados y verifíquelos.', // 8ea6b3ef
    'domain-connection.tips.2': 'Si solo necesita publicar un sitio web, la Vía B es suficiente y tiene menos pasos.', // 1235cc92
    'domain-connection.tips.3': 'No espere un resultado inmediato: los cambios de DNS tardan en propagarse entre 15 minutos y 24 horas. El botón “Comprobar de nuevo” muestra la situación real, no una suposición.', // 0a14eda5
    'domain-connection.tips.4': 'Todos los valores de esta pantalla se pueden copiar: nunca tendrá que volver a escribirlos en el formulario de su registrador.', // 168e8e3b
    'domain-connection.symptom.0': 'Indica “Apunta a otro lugar”.', // bf119c81
    'domain-connection.fix.0': 'El dominio apunta ahora a otro servidor. Sustituya en su registrador el registro A antiguo por la dirección de este servidor o cambie a la Vía A. Si no recuerda la dirección antigua, la línea “Se resuelve ahora mismo en” de más arriba se la indica.', // 62db5be4
    'domain-connection.symptom.1': 'Indica “Aún no se resuelve”.', // 2c4c1eb6
    'domain-connection.fix.1': 'Es posible que el dominio se haya registrado hace poco o que se acaben de cambiar sus servidores de nombres; la propagación tarda unas horas. Si un día después sigue indicando lo mismo, compruebe en su registrador que los servidores de nombres se guardaron de verdad.', // 9ba67c30
    'domain-connection.symptom.2': 'Indica que los servidores de nombres apuntan aquí, pero la dirección no coincide.', // 53892e68
    'domain-connection.fix.2': 'El DNS se gestiona aquí, pero el registro A del dominio muestra otra dirección. Cambie el registro A en la pestaña DNS por la dirección de este servidor o, si acaba de cambiarlo, espere a que se propague.', // 8b1deb8d
    'domain-connection.symptom.3': 'No se puede emitir un certificado.', // 1e8345c9
    'domain-connection.fix.3': 'Let\'s Encrypt verifica por su cuenta que el dominio se resuelva a este servidor antes de emitir nada. El paso del certificado tiene que esperar hasta que esta sección indique “Conectado”: es la regla del proveedor de certificados, no una limitación del panel.', // 52479089
    'dns-server-settings.what': 'Esta página establece la pareja de servidores de nombres compartida que usan todos los dominios alojados y si esta máquina trabaja sola o emparejada con otra máquina DNS. En una pareja, ambos paneles usan los mismos dos nombres; cada máquina es dueña de las zonas creadas en su propio panel y mantiene copias al día de las zonas creadas en la otra.', // d494ff19
    'dns-server-settings.tips.0': 'En el modo emparejado, un nombre debe resolverse a esta máquina y el otro a la máquina asociada. Si ambos nombres muestran la misma IP, no hay redundancia.', // cb5b3ade
    'dns-server-settings.tips.1': 'Use la misma pareja de servidores de nombres en ambos paneles. Cuando el DNS público identifica esta máquina y su asociada, el asistente prepara esa asignación y la acción final guarda juntos los nombres y la topología.', // 5e1348bc
    'dns-server-settings.tips.2': 'Configure ambas asignaciones en el dominio principal al que pertenecen los nombres: A/AAAA en su zona autoritativa y servidores de nombres hijos (glue) en su registrador. En el dominio alojado de un cliente solo se elige esta pareja en “cambiar servidores de nombres”; no se crean en él servidores de nombres hijos propios.', // 8817035d
    'dns-server-settings.tips.3': 'Guarde el modo emparejado en ambas máquinas. Así, las zonas creadas en Fráncfort se pueden copiar en Boston y las creadas en Boston se pueden copiar en Fráncfort.', // 9ce7dce0
    'dns-server-settings.tips.4': 'Los paneles no comparten cuentas ni claves de API. PowerDNS usa normalmente UDP 53 para NOTIFY y TCP 53 para la transferencia de zonas (AXFR), así que ambos protocolos deben estar abiertos en los dos sentidos.', // c10298f2
    'dns-server-settings.symptom.0': 'Los nombres aparecen marcados como deducidos del nombre de host del panel.', // 4ae4c228
    'dns-server-settings.fix.0': 'Si son la pareja compartida prevista, no hace falta cambiarlos. Revise la asignación de los servidores y continúe; una sola acción final guarda tanto los nombres como el modo de funcionamiento.', // 9cc250fa
    'dns-server-settings.symptom.1': 'Ambos nombres apuntan a la misma máquina.', // 6b60f9ba
    'dns-server-settings.fix.1': 'Eso no es una pareja DNS. Dirija el registro A/AAAA de un nombre a este servidor y el del otro nombre al servidor asociado, y compruebe de nuevo cuando el DNS público se haya actualizado.', // 93b5ac53
    'dns-server-settings.symptom.2': 'Indica que no se puede acceder a TCP/53.', // 54942ae7
    'dns-server-settings.fix.2': 'Es posible que PowerDNS no esté en ejecución en el servidor asociado o que un cortafuegos del servidor o del proveedor bloquee el puerto TCP 53. Permita TCP 53 en ambos sentidos; UDP 53 también debe estar abierto para las consultas DNS públicas normales.', // 190ddadd
    'dns-server-settings.symptom.3': 'Una zona no aparece en el servidor asociado.', // b42def69
    'dns-server-settings.fix.3': 'Confirme que en ambos paneles se guardaron los mismos nombres, el modo emparejado, la IP correcta del servidor asociado y su nombre correcto. Después haga un cambio en la zona local y compruebe de nuevo el puerto TCP 53.', // 2cd1f028
    'dovecot.what': 'Dovecot es el servicio que permite que los programas de correo (Outlook, Thunderbird, los teléfonos) abran los buzones guardados en este servidor. Se ocupa de los inicios de sesión IMAP y POP3, entrega los mensajes al programa y mantiene sincronizadas las carpetas. Lo necesita siempre que alguien lea correo alojado aquí, también con el correo web.', // ff0c668d
    'dovecot.tips.0': 'Si de repente los usuarios no pueden iniciar sesión, un reinicio con los botones de arriba resuelve la mayoría de los fallos; un reinicio nunca elimina correo.', // 400e3fb7
    'dovecot.tips.1': 'Mire la lista de puertos abiertos: deben aparecer 143/993 (IMAP) y 110/995 (POP3) para que los programas de correo puedan conectarse.', // dabed6c7
    'dovecot.tips.2': 'Los inicios de sesión fallidos aparecen en el diario de abajo; filtre por la dirección de correo para ver si se trata de una contraseña incorrecta o de otra cosa.', // 09db0ac8
    'dovecot.tips.3': 'Cambiar la contraseña de un buzón en el panel no requiere reiniciar; Dovecot usa la contraseña nueva en el siguiente inicio de sesión.', // 9b0baa9d
    'dovecot.tips.4': 'El correo web (Roundcube) también lee el correo a través de Dovecot; si falla el correo web, mire primero aquí.', // ab8e44b2
    'dovecot.symptom.0': 'Un programa de correo dice que falló el inicio de sesión, pero la contraseña es correcta.', // 88a13476
    'dovecot.fix.0': 'Filtre el diario de abajo por la dirección de correo. Si muestra un fallo de autenticación, establezca de nuevo la contraseña del buzón desde el panel y vuelva a intentarlo. Asegúrese también de que el programa use la dirección de correo completa como nombre de usuario.', // 048d09ab
    'dovecot.symptom.1': 'Los programas de correo no pueden conectarse o agotan el tiempo de espera.', // 2e0d305b
    'dovecot.fix.1': 'Confirme que Dovecot esté en ejecución y que los puertos 993 y 995 aparezcan en la lista de puertos abiertos. Si está en ejecución pero faltan los puertos, reinícielo; si eso no ayuda, las primeras líneas de error del diario indican el motivo.', // 98feb0e2
    'dovecot.symptom.2': 'Los programas de correo muestran advertencias de certificado.', // 853d9e0a
    'dovecot.fix.2': 'Probablemente el programa se conecta con un nombre que no coincide con el certificado del servidor. Indíquele el nombre de su servidor de correo (por ejemplo, mail.yourdomain.com) y asegúrese de que en el panel se haya emitido un certificado para ese nombre.', // b144cdb2
    'fail2ban.what': 'Fail2ban vigila los registros de este servidor y bloquea temporalmente las direcciones de internet que fallan una y otra vez al iniciar sesión, por ejemplo los bots que intentan adivinar contraseñas de SSH o de correo. Trabaja en silencio en segundo plano y protege todos los servicios del servidor. Rara vez hay que tocarlo; su única tarea es mantenerse en ejecución.', // ccf17aea
    'fail2ban.tips.0': 'Eche un vistazo de vez en cuando al registro de abajo: cada línea “Ban” es un ataque que se detuvo. Ver muchas es buena señal, no mala.', // cb42ed47
    'fail2ban.tips.1': 'Los bloqueos son temporales por diseño. Si alguien se queda fuera por escribir mal la contraseña, normalmente basta con esperar un rato.', // d4c7c7ea
    'fail2ban.tips.2': 'Si edita uno de sus archivos de configuración de la lista, reinicie después el servicio para que el cambio surta efecto.', // 0c2bc382
    'fail2ban.tips.3': 'Manténgalo siempre en ejecución. Detenerlo no cambia nada a la vista, pero deja el servidor expuesto a intentos incesantes de adivinar contraseñas.', // 75fc861d
    'fail2ban.symptom.0': 'Usted o un cliente quedó bloqueado después de varias contraseñas incorrectas.', // dcf70e9c
    'fail2ban.fix.0': 'Espere: los bloqueos caducan por sí solos, normalmente entre unos minutos y unas horas. También sirve conectarse desde otra red (como los datos móviles). Si es urgente, un experto puede quitar el bloqueo a mano.', // 07480e6d
    'fail2ban.symptom.1': 'El servicio aparece como fallido después de un cambio de configuración.', // 2e1027e6
    'fail2ban.fix.1': 'Abra el registro de abajo: indica exactamente qué ajuste no aceptó. Deshaga su última edición en el editor de configuración y reinicie.', // 3c2188eb
    'fail2ban.symptom.2': 'La misma dirección aparece bloqueada una y otra vez en el registro.', // 828cd380
    'fail2ban.fix.2': 'Es normal: los bots vuelven y fail2ban los bloquea de nuevo cada vez. No hay que hacer nada.', // 45c693ac
    'mariadb.what': 'MariaDB es un servidor de bases de datos compatible con MySQL: guarda los datos de la mayoría de las aplicaciones web más usadas, incluidos WordPress y casi todos los programas de tiendas en línea. Casi todos los sitios basados en PHP lo necesitan. Si aloja ese tipo de sitios, MariaDB debe estar instalado y en ejecución.', // 37dbcdeb
    'mariadb.tips.0': 'Mejor Reiniciar que Detener: mientras MariaDB está detenido, todos los sitios que usan una base de datos muestran errores.', // e3c56823
    'mariadb.tips.1': 'Cree las bases de datos y los usuarios en las páginas de bases de datos del panel; el panel los conecta con sus sitios para que los datos sigan siendo coherentes.', // 5dfa2587
    'mariadb.tips.2': 'MariaDB escucha en el puerto 3306, normalmente solo para este mismo servidor. Manténgalo cerrado a internet salvo que una aplicación remota lo necesite de verdad.', // 9138a887
    'mariadb.tips.3': 'Si un sitio recién instalado no llega a su base de datos, compare el nombre de la base de datos, el usuario y la contraseña con los que creó el panel.', // 6641795c
    'mariadb.tips.4': 'Consulte el registro después de reiniciar: a veces MariaDB tarda un momento en comprobar sus archivos de datos antes de aceptar conexiones.', // b2aa181f
    'mariadb.symptom.0': 'Los sitios muestran “Error al establecer una conexión con la base de datos”.', // 592f680d
    'mariadb.fix.0': 'Compruebe primero en esta página que MariaDB esté en ejecución; si se detuvo, pulse Iniciar y mire el registro. Si está en ejecución, es probable que los datos de la base de datos del sitio sean incorrectos; compárelos con los de la página de bases de datos.', // c541dc79
    'mariadb.symptom.1': 'MariaDB se detiene solo cada pocos días.', // 06e36ca3
    'mariadb.fix.1': 'La causa más común es que el servidor se queda sin memoria; suelen indicarlo las líneas del registro inmediatamente anteriores a la parada. Al reiniciarlo vuelve a funcionar, pero, si se repite, lo más probable es que el servidor necesite más memoria: conviene que lo revise un experto o pasar a un servidor mayor.', // 03656877
    'mariadb.symptom.2': 'No se inicia y el registro menciona tablas dañadas o con fallos (corrupted, crashed).', // 5e7b6632
    'mariadb.fix.2': 'No siga forzando el inicio. Normalmente se puede reparar, pero es un trabajo delicado: restaure una copia de seguridad reciente si la tiene; si no, lo más seguro es que un experto haga la reparación.', // 5b2553eb
    'mariadb.symptom.3': 'Todo lo que usa la base de datos se ha vuelto lento.', // 031eaef5
    'mariadb.fix.3': 'Reinicie primero MariaDB; normalmente ayuda durante un tiempo. Si la lentitud vuelve, es posible que una aplicación ejecute consultas pesadas o que el servidor necesite más memoria; localizar la causa es tarea de un experto.', // 0e4da382
    'memcached.what': 'Memcached es una caché en memoria sencilla y muy rápida: hace el mismo trabajo que Redis, acelerar los sitios manteniendo en la RAM los datos de uso frecuente, solo que con menos funciones y aún menos complicaciones. Algunas aplicaciones piden expresamente Memcached y no Redis. Normalmente solo necesita uno de los dos, salvo que distintas aplicaciones exijan ambos.', // a186629b
    'memcached.tips.0': 'Instale la caché que pida la documentación de su aplicación; tener Redis y Memcached a la vez “por si acaso” solo desperdicia memoria.', // 4ea1fdf5
    'memcached.tips.1': 'Reinícielo sin reparos: todo lo que hay en Memcached es temporal por diseño, y las aplicaciones reconstruyen la caché por sí solas.', // 6b4899af
    'memcached.tips.2': 'Los sitios web de este servidor no pueden acceder a él: no pide contraseña, así que cualquier sitio podría leer y cambiar los datos de todos los demás. El propietario del servidor puede abrirlo a un sitio con una entrada para la cuenta de ese sitio en el archivo del propietario (/etc/celikpanel-reach/allow.nft); cada sitio admitido puede leer y cambiar lo que los demás guardan allí, así que admita solo sitios de un mismo cliente de confianza. Los programas que usted ejecute en este servidor fuera de los sitios web acceden a él como antes, en 127.0.0.1, puerto 11211. Compruebe en la lista de puertos abiertos que ese puerto NO esté abierto a internet.', // 9750ee97
    'memcached.tips.3': 'Reserva una cantidad fija de memoria al iniciarse; puede aumentarla o reducirla en el archivo de configuración y después reiniciar.', // 13d2bf6a
    'memcached.symptom.0': 'Una aplicación dice que no puede acceder a Memcached.', // 068bd898
    'memcached.fix.0': 'Un sitio web de este servidor no puede acceder a él: no pide contraseña, así que cualquier sitio podría leer y cambiar los datos de todos los demás; en su lugar funciona una caché dentro del propio sitio (de archivos o de base de datos). Si el sitio tiene que usarlo, el propietario del servidor puede abrirlo solo a ese sitio en el archivo del propietario (/etc/celikpanel-reach/allow.nft); cada sitio admitido puede leer y cambiar lo que los demás guardan allí. Si se trata de un programa que usted ejecuta fuera de los sitios web, compruebe que Memcached esté en ejecución y reinícielo si hace falta; el programa debe apuntar a 127.0.0.1, puerto 11211. Algunos programas necesitan además su propio complemento de Memcached (como una extensión de PHP).', // 62f724bd
    'memcached.symptom.1': 'Los datos en caché parecen desaparecer demasiado pronto.', // fdb88303
    'memcached.fix.1': 'Probablemente la memoria asignada es muy poca, así que las entradas antiguas se expulsan antes de tiempo. Aumente el ajuste de memoria en el archivo de configuración y reinicie.', // 86720ba4
    'memcached.symptom.2': 'El puerto 11211 aparece abierto a internet.', // 19d84f6a
    'memcached.fix.2': 'Corríjalo cuanto antes: los servidores Memcached accesibles desde internet se aprovechan para ataques. Debe escuchar solo en 127.0.0.1; ajuste la configuración y reinicie, o consulte a un experto si no está seguro.', // 2c7379a5
    'netdata.what': 'Netdata dibuja gráficos en vivo de todo lo que hace este servidor (CPU, memoria, disco, red y más), renovados cada segundo, y conserva el historial reciente. Tiene su propio panel web, que se abre desde aquí. Es la herramienta para responder preguntas como “¿por qué estaba lento el servidor a las tres?”.', // 1d6ac454
    'netdata.tips.0': 'Abra el panel de Netdata desde esta página y obsérvelo un minuto: pronto sabrá qué es lo “normal” en este servidor, y los días raros saltarán a la vista.', // fd1f06b9
    'netdata.tips.1': 'Solo observa; nunca cambia nada. Instalarlo, detenerlo o desinstalarlo siempre es seguro.', // 8bdd9e7d
    'netdata.tips.2': 'La propia supervisión consume algo de CPU y RAM. En un servidor muy pequeño está bien tener Netdata detenido e iniciarlo solo para investigar un problema.', // d0e0c9ff
    'netdata.tips.3': 'Su panel no debería estar abierto a todo internet: mire la lista de puertos abiertos y mantenga limitado el acceso.', // c2a633ec
    'netdata.symptom.0': 'El panel de Netdata no se abre.', // 098bee9e
    'netdata.fix.0': 'Compruebe que el servicio esté en ejecución, reinícielo y pruebe de nuevo el enlace del panel. El registro de abajo indica si algo falló al iniciarse.', // 4fc05567
    'netdata.symptom.1': 'El servidor parece más lento desde que se instaló Netdata.', // ae032763
    'netdata.fix.1': 'La supervisión tiene un coste pequeño, pero real. En servidores ajustados, detenga Netdata cuando no lo esté usando o desinstálelo.', // b8febd36
    'netdata.symptom.2': 'Los gráficos tienen huecos.', // a6f38144
    'netdata.fix.2': 'Los huecos significan que Netdata estaba detenido o que el servidor estaba tan sobrecargado que no podía registrar datos. Consulte en el registro de abajo la hora del hueco: a menudo el propio hueco es una pista de que otra cosa iba forzada.', // 66aafd00
    'nginx.what': 'Nginx es el servidor web que responde a las solicitudes de los navegadores de los visitantes. En este servidor entrega todos los sitios web que usted aloja aquí, y también las páginas del propio panel se sirven a través de él. Debe estar en ejecución siempre que quiera que se pueda acceder a sus sitios.', // e3d0d755
    'nginx.tips.0': 'Un reinicio dura solo un momento y los visitantes rara vez lo notan, así que no dude en usar el botón Reiniciar después de editar un archivo de configuración.', // 6b8436f8
    'nginx.tips.1': 'Si un sitio deja de cargarse justo después de editar un archivo de configuración, esa edición es la primera sospechosa: abra de nuevo el archivo en la lista de configuración y deshaga el cambio.', // 0961c6e7
    'nginx.tips.2': 'Mire la lista de puertos abiertos: nginx debe escuchar en los puertos 80 y 443. Si faltan, el servidor no acepta tráfico web.', // 11e9ae3d
    'nginx.tips.3': 'Escriba un nombre de dominio en el filtro del visor de registros para ver solo el tráfico y los errores de ese sitio.', // 36e85a62
    'nginx.tips.4': 'No desinstale nginx mientras haya sitios en servicio: todos los sitios de este servidor quedan fuera de línea hasta que vuelva.', // 0ad55d69
    'nginx.symptom.0': 'No se carga ningún sitio; los navegadores dicen que se rechazó la conexión.', // f0ec4350
    'nginx.fix.0': 'Compruebe en la parte superior de esta página si nginx está en ejecución. Si se detuvo, pulse Iniciar y mire el registro de abajo: el motivo por el que no se inicia suele aparecer claramente en una línea de error roja.', // b7fb023e
    'nginx.symptom.1': 'Nginx no se inicia después de un cambio de configuración.', // 5679a57a
    'nginx.fix.1': 'El registro suele indicar el archivo y la línea exactos del error. Abra ese archivo en la lista de configuración, corrija o deshaga la edición e inicie nginx de nuevo.', // 8d387c3b
    'nginx.symptom.2': 'Un sitio muestra el contenido de otro sitio o una página predeterminada.', // cd5fb037
    'nginx.fix.2': 'Suele ser una confusión de dominios. Compruebe el dominio en la página del propio sitio y confirme en la página de registros DNS que los registros apuntan a este servidor. Si continúa, es posible que un experto deba revisar la configuración del sitio.', // c0acc32b
    'nginx.symptom.3': 'Los sitios se cargan, pero muestran un error “502 Bad Gateway”.', // 72c41fff
    'nginx.fix.3': 'Nginx está bien; la aplicación que hay detrás (PHP o Node) no responde. Vaya a la página de ese servicio y reinícielo allí.', // d0556d4d
    'node.what': 'Node.js ejecuta aplicaciones JavaScript en el servidor; lo necesitan las aplicaciones web y las API modernas creadas con herramientas como Next.js o Express. Cada sitio puede usar su propia versión de Node, y las aplicaciones se ejecutan detrás de nginx, que les pasa el tráfico de los visitantes. Solo necesita Node si aloja este tipo de aplicaciones; los sitios PHP o estáticos no lo usan.', // 48f6d203
    'node.tips.0': 'Las aplicaciones Node nunca están expuestas directamente a internet: nginx está delante de ellas. Si un sitio Node no funciona, compruebe tanto esta página como nginx.', // a7a2fb99
    'node.tips.1': 'La aplicación de cada sitio se ejecuta como su propio proceso, así que reiniciar una no afecta a las demás.', // 6d29441b
    'node.tips.2': 'Elija la versión de Node de cada sitio en la página del propio sitio; las aplicaciones suelen exigir una versión principal concreta, así que consulte la documentación de la aplicación.', // ec9a2369
    'node.tips.3': 'Después de desplegar código nuevo en un sitio Node, reinicie la aplicación de ese sitio: el código nuevo solo entra en funcionamiento después de un reinicio.', // 4fde0bcd
    'node.tips.4': 'Esté atento al registro con el nombre del sitio en el filtro; las aplicaciones Node escriben allí su error cuando fallan.', // 5c0b6652
    'node.symptom.0': 'El sitio muestra “502 Bad Gateway”.', // 501ebefe
    'node.fix.0': 'Nginx no puede acceder a la aplicación; probablemente se cerró por un fallo. Reinicie la aplicación y lea su registro; las últimas líneas antes del fallo suelen indicar el error exacto.', // 9b7fd21d
    'node.symptom.1': 'La aplicación se reinicia continuamente o se detiene justo después de iniciarse.', // 7ff53cb3
    'node.fix.1': 'Suele haber un error de arranque: un ajuste que falta o una versión de Node incorrecta. El mensaje exacto está en el registro; para corregirlo puede hacer falta el desarrollador de la aplicación.', // f9df5d1c
    'node.symptom.2': 'La aplicación funciona, pero no se ven los cambios que desplegó.', // 5930ee9a
    'node.fix.2': 'Reinicie la aplicación del sitio: Node mantiene en memoria el código antiguo hasta que se reinicia. También es posible que su navegador tenga las páginas en caché, así que pruebe además a forzar la recarga de la página.', // ea227417
    'node.symptom.3': 'El sitio funciona un rato, se vuelve cada vez más lento y al final deja de responder.', // c122b1ae
    'node.fix.3': 'Ese comportamiento suele significar que la aplicación va consumiendo poco a poco la memoria (una fuga de memoria). Reiniciar lo arregla por ahora, pero la solución definitiva debe darla el desarrollador de la aplicación.', // a9a7ac5c
    'pdns.what': 'PowerDNS es el servidor DNS que responde a la pregunta “¿en qué dirección está este dominio?” para los dominios alojados aquí. Cuando usted añade o edita registros en la página DNS, es PowerDNS quien entrega esas respuestas al resto de internet. Si permanece mucho tiempo detenido, sus dominios alojados dejan de resolverse poco a poco.', // 9f082aac
    'pdns.tips.0': 'Gestione siempre los registros en la página DNS y no en los archivos de configuración: el panel mantiene sincronizados PowerDNS y su base de datos por usted.', // ccb5a9e9
    'pdns.tips.1': 'Los cambios de DNS tardan en propagarse por internet (hasta el TTL de cada registro). Un cambio que aún no se ve no suele estar mal: solo es pronto.', // 333c98b8
    'pdns.tips.2': 'Busque el puerto 53 en la lista de puertos abiertos, tanto en TCP como en UDP; el DNS necesita ambos.', // f1112893
    'pdns.tips.3': 'PowerDNS y BIND hacen el mismo trabajo en el mismo puerto, así que solo uno de ellos puede estar instalado y en ejecución a la vez.', // 26d5e140
    'pdns.tips.4': 'Manténgalo en ejecución día y noche. Las cachés de otros servidores disimulan las interrupciones breves, pero las largas dejan sus dominios fuera de línea.', // 70db9fc2
    'pdns.symptom.0': 'Un dominio alojado no se resuelve desde ningún lugar.', // b910486f
    'pdns.fix.0': 'Primero asegúrese de que el servicio esté en ejecución (reinícielo si hace falta). Después confirme que los registros del dominio existan en la página DNS y que en el registrador los servidores de nombres del dominio apunten de verdad a este servidor.', // 2e18bf01
    'pdns.symptom.1': 'Un registro que usted cambió sigue mostrando el valor antiguo desde el exterior.', // 066c74e4
    'pdns.fix.1': 'Suele deberse a las cachés: espere a que pase el TTL del registro. Si nunca se actualiza, busque errores en el registro de abajo y reinicie el servicio.', // f5d9044d
    'pdns.symptom.2': 'No se inicia y el registro indica que la dirección o el puerto ya está en uso.', // 3b57f48b
    'pdns.fix.2': 'Otro servidor DNS (normalmente BIND) ocupa el puerto 53. Aquí solo puede funcionar un servidor DNS: detenga o desinstale el otro.', // b2242b00
    'php-fpm.what': 'PHP-FPM ejecuta el código PHP de sus sitios; de él dependen WordPress, la mayoría de los programas de tiendas y foros y muchas aplicaciones a medida. En este servidor puede haber instaladas varias versiones de PHP a la vez, y cada sitio elige la que necesita. Si ninguno de sus sitios usa PHP, puede dejarlo sin instalar.', // 6514116a
    'php-fpm.tips.0': 'Cada versión de PHP funciona por separado, así que reiniciar una solo afecta a los sitios que la usan.', // d13e7e3b
    'php-fpm.tips.1': 'Cuando una aplicación necesite un PHP más nuevo o más antiguo, instale aquí esa versión y cambie el sitio a ella en su propia página; los demás sitios conservan su versión actual.', // ee42aed7
    'php-fpm.tips.2': 'Después de cambiar un ajuste de PHP (como el tamaño de subida o el límite de memoria) en un archivo de configuración, reinicie esa versión de PHP para que el cambio surta efecto.', // 3a801193
    'php-fpm.tips.3': 'Escriba el nombre de un sitio en el filtro del registro para ver solo los errores de PHP de ese sitio.', // 31c3eef3
    'php-fpm.tips.4': 'Antes de quitar una versión de PHP, asegúrese de que ningún sitio siga usándola; revise antes los ajustes de los sitios.', // 0ccae725
    'php-fpm.symptom.0': 'Un sitio PHP muestra “502 Bad Gateway” o una página completamente en blanco.', // d3d3e7df
    'php-fpm.fix.0': 'Probablemente se detuvo la versión de PHP que usa ese sitio. Busque esa versión en esta página, pulse Iniciar o Reiniciar y lea el motivo en el registro de abajo.', // ed01dc1c
    'php-fpm.symptom.1': 'Falla la subida de archivos o se rechazan los archivos grandes.', // b1c0cb13
    'php-fpm.fix.1': 'Suele ser el límite de tamaño de subida de PHP. Abra en la lista el archivo de configuración de esa versión, aumente upload_max_filesize y post_max_size y después reinicie esa versión.', // 10858a00
    'php-fpm.symptom.2': 'Un sitio dejó de funcionar justo después de cambiar su versión de PHP.', // 6eee19c1
    'php-fpm.fix.2': 'Es probable que la aplicación no sea compatible con la versión nueva. Vuelva a poner el sitio en la versión anterior en su página y consulte en la documentación de la aplicación qué versiones admite.', // f9b28883
    'php-fpm.symptom.3': 'Las páginas van muy lentas aunque el servidor no parece ocupado.', // 78c25851
    'php-fpm.fix.3': 'Reinicie primero esa versión de PHP. Si sigue lento, el registro suele mostrar una advertencia “max_children”; aumentar ese límite en el archivo de configuración ayuda, pero, si no está seguro, consulte a un experto antes de cambiarlo.', // 0a78eb79
    'phpmyadmin.what': 'phpMyAdmin es una página web para trabajar dentro de sus bases de datos MariaDB: ver tablas, editar filas, ejecutar consultas e importar o exportar copias de seguridad, todo desde el navegador. No es un servicio en segundo plano, ya que lo sirven el servidor web y PHP, así que aquí no hay nada que iniciar ni detener. Es la forma cómoda de hacer tareas ocasionales de bases de datos sin línea de comandos.', // 3b934c5d
    'phpmyadmin.tips.0': 'Inicie sesión con un usuario y una contraseña de base de datos (los de las páginas de bases de datos del panel), no con su acceso al panel.', // 2eba57cb
    'phpmyadmin.tips.1': 'La pestaña Exportar es la forma más sencilla de descargar una copia de seguridad de una base de datos antes de hacer cambios arriesgados. Acostúmbrese a usarla.', // 471a53bc
    'phpmyadmin.tips.2': 'Trate Drop y Delete con respeto: una base de datos no tiene papelera. Lo eliminado se pierde, salvo que tenga una copia de seguridad.', // 12a46e1d
    'phpmyadmin.tips.3': 'Si la página no se carga, el problema suele ser el servidor web o PHP, no el propio phpMyAdmin; compruebe esos servicios en el panel.', // 4d2618b9
    'phpmyadmin.symptom.0': 'La página muestra un error o no se carga.', // 2376f19d
    'phpmyadmin.fix.0': 'phpMyAdmin no tiene un servicio propio que reiniciar. Compruebe en el panel que el servidor web y los servicios de PHP estén en ejecución y reinícielos; sus registros muestran la causa real.', // 7656358f
    'phpmyadmin.symptom.1': '“Access denied” (acceso denegado) al iniciar sesión.', // a5c7e9a6
    'phpmyadmin.fix.1': 'Asegúrese de usar los datos de acceso de la base de datos, no los del panel. Puede restablecer la contraseña del usuario de la base de datos en las páginas de bases de datos del panel.', // 9fc24e3f
    'phpmyadmin.symptom.2': 'La importación de un archivo de copia de seguridad grande falla a la mitad.', // f08d5195
    'phpmyadmin.fix.2': 'El archivo supera el límite de subida de PHP. Aumente los límites de tamaño de subida y de POST en la configuración de PHP, desde la lista de archivos de configuración (después reinicie PHP), o divida la importación en archivos más pequeños.', // fb257b1a
    'phppgadmin.what': 'phpPgAdmin es una página web para trabajar dentro de sus bases de datos PostgreSQL: ver tablas, ejecutar SQL e importar y exportar datos, todo desde el navegador. Como phpMyAdmin (su equivalente para MariaDB), no es un servicio en segundo plano: lo sirven el servidor web y PHP, así que aquí no hay nada que iniciar ni detener. Resulta práctico para tareas ocasionales con PostgreSQL sin línea de comandos.', // eb312923
    'phppgadmin.tips.0': 'Inicie sesión con un usuario y una contraseña de PostgreSQL creados en las páginas de bases de datos del panel, no con su acceso al panel.', // 8a6dcf09
    'phppgadmin.tips.1': 'Exporte una copia de la base de datos antes de hacer cambios importantes: un minuto de exportación puede ahorrarle un día muy malo.', // f698872e
    'phppgadmin.tips.2': 'Eliminar tablas o filas es definitivo; en las bases de datos no se puede deshacer. En caso de duda, exporte antes.', // 68febd76
    'phppgadmin.tips.3': 'Si la página no se abre, mire en el panel los servicios del servidor web, PHP y PostgreSQL: casi siempre la causa es uno de los tres.', // d6b1ff82
    'phppgadmin.symptom.0': 'La página muestra un error o no se carga.', // 3aadccca
    'phppgadmin.fix.0': 'No hay ningún servicio de phpPgAdmin que reiniciar. Compruebe en el panel los servicios del servidor web y de PHP, reinícielos y lea en sus registros el error real.', // 5e0f35ed
    'phppgadmin.symptom.1': 'Se rechaza el inicio de sesión.', // 573c7a1b
    'phppgadmin.fix.1': 'Use los datos de acceso de PostgreSQL de las páginas de bases de datos del panel y asegúrese de que el propio servicio PostgreSQL esté en ejecución. Las contraseñas también se restablecen en esas páginas.', // 55675ada
    'phppgadmin.symptom.2': 'Se carga, pero indica que no puede conectarse al servidor de bases de datos.', // fbe84f12
    'phppgadmin.fix.2': 'Es probable que PostgreSQL esté detenido: búsquelo en la lista de servicios del panel, consulte su registro e inícielo.', // 956fe432
    'postfix.what': 'Postfix es el cartero de este servidor: envía el correo saliente y recibe el entrante de los dominios alojados aquí. Cada vez que un sitio web o un buzón de este servidor envía o recibe un mensaje, Postfix se encarga de la entrega. Debe estar en ejecución mientras alguno de sus dominios use correo.', // b81efdda
    'postfix.tips.0': 'Los botones de iniciar, detener y reiniciar de arriba se pueden usar con seguridad: un reinicio tarda segundos y los mensajes que esperan en la cola no se pierden.', // 8985bdd7
    'postfix.tips.1': 'Después de editar cualquier archivo de configuración de la lista de abajo, reinicie Postfix para que el cambio surta efecto.', // 1e4c4e6f
    'postfix.tips.2': 'Eche un vistazo de vez en cuando a la lista de puertos abiertos: debe aparecer el puerto 25; de lo contrario, otros servidores no pueden entregarle correo.', // 2d3c62dc
    'postfix.tips.3': 'El diario de abajo registra cada intento de entrega; filtre por una dirección de destinatario o un dominio para seguir el recorrido de un solo mensaje.', // e03ce021
    'postfix.tips.4': 'Antes de dirigir a este servidor el correo de un dominio nuevo, añada sus registros MX y SPF en la página de registros DNS.', // f2f677ee
    'postfix.symptom.0': 'El correo saliente se rechaza o acaba en la carpeta de spam.', // f8b3c4d6
    'postfix.fix.0': 'Compruebe los registros SPF, DKIM y DMARC del dominio en la página de registros DNS: la falta de registros es la causa más común. El diario de abajo muestra el mensaje de rechazo exacto del servidor destinatario.', // 80fdaf6c
    'postfix.symptom.1': 'No llega correo entrante.', // 10dfdcc0
    'postfix.fix.1': 'Confirme que Postfix esté en ejecución y que el puerto 25 aparezca en la lista de puertos abiertos. Compruebe también en la página de registros DNS que el registro MX del dominio apunte a este servidor. Tenga en cuenta que algunos proveedores de alojamiento bloquean el puerto 25; en ese caso, tendrá que pedir a su proveedor que lo abra.', // 3d44b893
    'postfix.symptom.2': 'Postfix no se inicia después de un cambio de configuración.', // 91a561e0
    'postfix.fix.2': 'Abra el diario de abajo: la primera línea de error suele indicar el archivo y la línea del fallo. Deshaga su última edición en el editor de configuración y reinicie. Si el mensaje no está claro, volver a la versión anterior es más seguro que hacer suposiciones.', // f0b1ecaf
    'postgresql.what': 'PostgreSQL es un servidor de bases de datos: guarda los datos de los que dependen sus aplicaciones, como cuentas de usuario, pedidos y contenidos. Algunas aplicaciones exigen expresamente PostgreSQL en lugar de MariaDB/MySQL. Solo lo necesita si lo pide una aplicación de este servidor, así que consulte los requisitos de la aplicación antes de instalarlo.', // 75ed6021
    'postgresql.tips.0': 'Una base de datos contiene datos en uso: es mejor Reiniciar que Detener, y evite detenerla mientras los sitios que la usan atienden a visitantes.', // 4d660395
    'postgresql.tips.1': 'Cree las bases de datos y los usuarios en las páginas de bases de datos del panel en vez de editar a mano los archivos de configuración; el panel mantiene sincronizados los sitios y los datos de acceso.', // 06ceb1e7
    'postgresql.tips.2': 'En la lista de puertos abiertos, PostgreSQL escucha normalmente en el puerto 5432, y por lo general solo para este mismo servidor. No lo abra a internet salvo que necesite de verdad el acceso remoto.', // 856888e5
    'postgresql.tips.3': 'Si cambia un ajuste en un archivo de configuración, reinicie PostgreSQL para que surta efecto, y anote qué cambió.', // 849d997e
    'postgresql.tips.4': 'Asegúrese de tener una copia de seguridad reciente antes de cambios importantes, como actualizar una aplicación o pasar a otra versión.', // 04106768
    'postgresql.symptom.0': 'Las aplicaciones dicen que no pueden conectarse a la base de datos.', // 819be0e2
    'postgresql.fix.0': 'Compruebe en la parte superior de esta página si PostgreSQL está en ejecución; si se detuvo, pulse Iniciar y mire el registro. Si está en ejecución, es posible que los datos de conexión de la aplicación (nombre de la base de datos, usuario, contraseña) sean incorrectos; compárelos con los de la página de bases de datos.', // 74f66490
    'postgresql.symptom.1': 'PostgreSQL no se inicia después de un cambio de configuración.', // b62a4ae2
    'postgresql.fix.1': 'El registro indica el ajuste que no aceptó. Abra de nuevo el archivo de configuración, deshaga el cambio e inícielo otra vez.', // f5655398
    'postgresql.symptom.2': 'Se detuvo solo y el registro menciona problemas de memoria o de disco.', // eaf9f870
    'postgresql.fix.2': 'Es posible que el servidor se quedara sin memoria o sin espacio en disco. Compruebe primero el espacio libre en disco; si se repite, probablemente el servidor necesita más memoria: conviene pedir la opinión de un experto.', // b514abb2
    'redis.what': 'Redis es un almacén de datos rapidísimo que reside en la memoria. Los sitios web y las aplicaciones lo usan sobre todo como caché: en vez de pedir una y otra vez la misma información a la base de datos, la toman de Redis en una fracción del tiempo. Instálelo cuando una aplicación que aloje lo admita o lo exija; un ejemplo típico es WordPress con un plugin de Redis, una vez que el propietario del servidor admita ese sitio.', // 840df44d
    'redis.tips.0': 'Reiniciar Redis es seguro: la caché se reconstruye sola, y el único coste es que las páginas van algo más lentas durante un rato.', // 70ad0f5f
    'redis.tips.1': 'Los sitios web de este servidor no pueden acceder a él: no pide contraseña, así que cualquier sitio podría leer y cambiar los datos de todos los demás. El propietario del servidor puede abrirlo a un sitio con una entrada para la cuenta de ese sitio en el archivo del propietario (/etc/celikpanel-reach/allow.nft); cada sitio admitido puede leer y cambiar lo que los demás guardan allí, así que admita solo sitios de un mismo cliente de confianza. Los programas que usted ejecute en este servidor fuera de los sitios web acceden a él como antes, en 127.0.0.1, puerto 6379.', // 6e9e3a21
    'redis.tips.2': 'Mire la lista de puertos abiertos: NO se debe poder acceder a Redis desde internet. Si 6379 aparece abierto al público, trátelo como algo urgente.', // 4431147f
    'redis.tips.3': 'Si la memoria del servidor se llena una y otra vez, establezca un tope de memoria (el ajuste “maxmemory”) en el archivo de configuración y reinicie.', // 66d44727
    'redis.symptom.0': 'Un sitio web indica que no puede conectarse a Redis.', // 4874e2d6
    'redis.fix.0': 'Es lo previsto: los sitios web de este servidor no pueden acceder a Redis, porque no pide contraseña y cualquier sitio podría leer y cambiar los datos de todos los demás. En su lugar funciona una caché dentro del propio sitio (de archivos o de base de datos). Si el sitio tiene que usar Redis, el propietario del servidor puede abrirlo solo a ese sitio en el archivo del propietario (/etc/celikpanel-reach/allow.nft); cada sitio admitido puede leer y cambiar lo que los demás guardan allí. Los programas que usted ejecute en este servidor fuera de los sitios web siguen accediendo a él en 127.0.0.1, puerto 6379: en su caso, compruebe que el servicio esté en ejecución y reinícielo si hace falta.', // 656f5e2d
    'redis.symptom.1': 'El uso de memoria del servidor no deja de subir.', // ac604d6a
    'redis.fix.1': 'Redis crece sin límite mientras no se le indique otra cosa. Abra el archivo de configuración en la lista, establezca un límite “maxmemory” razonable y reinicie.', // 1e14219b
    'redis.symptom.2': 'El registro muestra una advertencia sobre “memory overcommit”.', // 6da3ddf1
    'redis.fix.2': 'Esa advertencia es habitual en servidores recién instalados e inofensiva cuando se usa como caché. Se puede silenciar con un ajuste del sistema: una tarea pequeña para un experto, pero no hay nada averiado.', // b6b2b7d5
    'roundcube.what': 'Roundcube es la aplicación de correo web en /webmail/: una bandeja de entrada en el navegador, sin nada que configurar por parte del usuario. Lee los buzones a través de Dovecot y envía a través de Postfix, así que ambos deben estar en ejecución, junto con el servidor web y PHP. Ofrézcalo para que se pueda consultar el correo desde cualquier dispositivo sin configurar un programa de correo.', // ddf575e6
    'roundcube.tips.0': 'Roundcube no es un servicio propio en segundo plano, así que no tiene botones de iniciar ni detener: se ejecuta dentro del servidor web y PHP.', // dbf41db8
    'roundcube.tips.1': 'Si /webmail/ da problemas, reinicie el servidor web y PHP desde sus páginas en lugar de buscar un proceso de Roundcube.', // ec008e75
    'roundcube.tips.2': 'Un inicio de sesión de prueba en /webmail/ es la comprobación más rápida de toda la configuración del correo: pone a prueba Dovecot y el servidor web de una sola vez.', // a74d457b
    'roundcube.tips.3': 'Sus ajustes están en los archivos de configuración que se enumeran abajo; rara vez hay que tocar los datos de conexión a la base de datos que contienen.', // 8d14550a
    'roundcube.tips.4': 'Sirva siempre /webmail/ por HTTPS: los usuarios escriben en esta página las contraseñas de su correo.', // 53b4dda6
    'roundcube.symptom.0': '/webmail/ muestra una página en blanco o un error.', // a03adc74
    'roundcube.fix.0': 'Reinicie el servidor web y PHP desde sus propias páginas y después consulte el registro del servidor web. Una página en blanco es casi siempre un problema de PHP, no del propio Roundcube.', // 8a79d2a2
    'roundcube.symptom.1': 'Falla el inicio de sesión en el correo web, pero la misma contraseña funciona en un programa de correo.', // e52a385a
    'roundcube.fix.1': 'Roundcube inicia sesión a través de Dovecot en este mismo servidor. Compruebe que Dovecot esté en ejecución: su diario muestra el intento fallido y el motivo.', // 2cb149ef
    'roundcube.symptom.2': 'En el correo web se puede leer el correo, pero no enviarlo.', // 1c91d6b9
    'roundcube.fix.2': 'El envío pasa por Postfix. Compruebe que Postfix esté en ejecución y lea su diario justo después de un intento de envío: allí aparece el motivo del rechazo.', // 2ceaec4c
    'roundcube.symptom.3': '/webmail/ devuelve “no encontrado” (404).', // a7e473f3
    'roundcube.fix.3': 'El servidor web no tiene conectada la ruta del correo web. Reinstalar Roundcube desde el panel vuelve a crear esa conexión; si el problema continúa, es cosa de un experto.', // b58fb4c1
    'rspamd.what': 'Rspamd es el filtro antispam que trabaja mano a mano con Postfix. Da una puntuación a cada mensaje entrante: el correo basura evidente se rechaza en la puerta y el dudoso se marca para que acabe en la carpeta de spam. Con él en ejecución, sus buzones siguen siendo útiles; sin ningún filtro antispam se llenan enseguida de correo basura.', // a389c252
    'rspamd.tips.0': 'Rspamd y SpamAssassin hacen el mismo trabajo: instale y ejecute solo uno de los dos.', // 22697483
    'rspamd.tips.1': 'Durante los primeros días, mire el diario de abajo: cada línea muestra la puntuación que recibió un mensaje y sus motivos.', // 2bdd0482
    'rspamd.tips.2': 'Si un remitente legítimo se bloquea una y otra vez, añádalo a la lista de permitidos en los archivos de configuración de abajo y reinicie.', // b0c3fbd5
    'rspamd.tips.3': 'Si Rspamd da problemas, es mejor reiniciarlo o corregir la configuración que desinstalarlo: usar el correo sin filtro antispam se vuelve desagradable enseguida.', // d9c0dd51
    'rspamd.tips.4': 'Rspamd solo examina el correo entrante; no retrasa ni modifica lo que usted envía.', // 8b42503d
    'rspamd.symptom.0': 'Se rechaza correo legítimo o se archiva como spam.', // 3bfecf41
    'rspamd.fix.0': 'Filtre el diario por la dirección del remitente para ver la puntuación y los motivos. Si el motivo es que faltan registros SPF/DKIM, pida al remitente que los corrija por su parte; si no, añada el remitente a su lista de permitidos en el editor de configuración y reinicie.', // 7587cd85
    'rspamd.symptom.1': 'Sigue llegando spam.', // c7a84335
    'rspamd.fix.1': 'Un filtro recién instalado siempre deja pasar algo de spam; mejora a medida que aprende. Asegúrese de que Rspamd esté realmente en ejecución: si llega correo pero el diario no muestra actividad, reinicie Rspamd y Postfix para que se conecten de nuevo.', // 4931e5a6
    'rspamd.symptom.2': 'El correo se ralentizó o se detuvo después de que fallara Rspamd.', // 404dc8f0
    'rspamd.fix.2': 'Postfix espera el veredicto del filtro, así que un filtro atascado lo retrasa todo. Reinicie Rspamd con el botón de arriba; si no se inicia, el primer error del diario explica por qué. Como último recurso, un experto puede desconectar temporalmente el filtro en la configuración de Postfix.', // 45b6b0c8
    'postfwd.what': 'postfwd es un filtro de reglas para Postfix. CelikPanel lo usa para los límites del correo saliente: cuenta a cuántos destinatarios por hora envía cada buzón, dominio y cuenta de alojamiento y retiene los buzones detenidos por seguridad. Postfix solo lo consulta en los puertos de envío (587 y 465); si postfwd se detiene, el correo sigue circulando sin límites.', // d6d54ed4
    'postfwd.tips.0': 'Los límites en sí se establecen en Límites del correo saliente, dentro de los ajustes del servidor de correo.', // 30ffb99b
    'postfwd.tips.1': 'Los contadores se conservan cuando cambian las reglas; si se reinicia postfwd, la hora empieza de cero.', // 59ecb092
    'postfwd.tips.2': 'Si usted modifica a mano el archivo de reglas, CelikPanel lo conserva y deja de escribir los límites; el panel lo indica.', // 6a5962f0
    'postfwd.symptom.0': 'El panel indica que los límites no están en vigor.', // d929c355
    'postfwd.fix.0': 'La frase de estado en los ajustes del servidor de correo indica la causa y el siguiente paso. Si postfwd no está en ejecución, reinícielo aquí; el diario de abajo muestra el primer error.', // a0550698
    'postfwd.symptom.1': 'Un buzón no puede enviar.', // 59cb3697
    'postfwd.fix.1': 'Si se detuvo por seguridad, cambie su contraseña; el envío se reanuda en menos de un minuto. Si llegó a su límite por hora, el programa de correo vuelve a enviar pasada la hora.', // d37881a7
    'git.what': 'Git es un cliente de control de versiones. CelikPanel lo usa para desplegar sitios desde Git: obtiene el código de un repositorio HTTPS o SSH y lo lleva a la carpeta del sitio. No tiene servicio propio; solo se ejecuta durante un despliegue, dentro del aislamiento del sitio.', // 492113a7
    'git.tips.0': 'Los ajustes de despliegue están en la pestaña Git del sitio; allí se crea la clave de despliegue para un repositorio SSH.', // 108083a9
    'git.tips.1': 'Si lo quita, los sitios siguen funcionando; lo único que no se puede hacer son nuevos despliegues desde Git.', // e311146d
    'git.symptom.0': 'Un despliegue indica que git no está instalado.', // 42cb7127
    'git.fix.0': 'Instale Git aquí y después inicie el despliegue de nuevo.', // a27612cd
    'spamassassin.what': 'SpamAssassin es un filtro antispam con larga trayectoria que puede ocupar el mismo lugar que Rspamd: puntúa el correo que llega a través de Postfix y mantiene el correo basura fuera de los buzones. Elíjalo si prefiere su conjunto de reglas o ya lo conoce bien; en los demás casos, lo habitual es Rspamd, más moderno. Solo debe haber un filtro antispam activo a la vez.', // 4dd2b55a
    'spamassassin.tips.0': 'Use SpamAssassin o Rspamd, nunca los dos: elija uno y detenga o desinstale el otro.', // b775f49c
    'spamassassin.tips.1': 'Aprende con la experiencia; dele unos días de correo real antes de juzgar su precisión.', // 7d35ca4a
    'spamassassin.tips.2': 'La puntuación de cada mensaje aparece en el diario de abajo; filtre por remitente para ver por qué se marcó algo.', // 724855ec
    'spamassassin.tips.3': 'Las listas de permitidos y bloqueados están en los archivos de configuración de abajo; reinicie después de editarlas para que se apliquen las reglas nuevas.', // 8740242e
    'spamassassin.tips.4': 'Sus reglas se renuevan todos los días: el panel activa la renovación diaria del paquete cuando conecta SpamAssassin al servidor de correo por primera vez (el paquete de Ubuntu 22.04 no tiene esa renovación).', // c4f628cf
    'spamassassin.tips.5': 'Usa bastante más memoria que Rspamd: conviene tenerlo en cuenta en un servidor pequeño.', // 7e2b29cb
    'spamassassin.symptom.0': 'Se marca correo bueno como spam.', // 16153250
    'spamassassin.fix.0': 'Busque el mensaje en el diario para ver qué reglas se activaron. Añada el remitente a la lista de permitidos en el editor de configuración y reinicie. Si ocurre con muchos remitentes, ayuda relajar un poco el umbral de puntuación.', // f66128c8
    'spamassassin.symptom.1': 'El correo entrante llega con retraso.', // 9e6072d7
    'spamassassin.fix.1': 'La puntuación puede tardar un momento en servidores ocupados o pequeños. Si los retrasos llegan a minutos, busque en el diario tiempos de espera agotados y reinicie el servicio; si se repite, considere pasar a Rspamd, que es más ligero.', // 12f0e6bd
    'spamassassin.symptom.2': 'El servicio no se inicia.', // 833f5ba2
    'spamassassin.fix.2': 'Las primeras líneas de error del diario suelen señalar una regla o un archivo de configuración incorrectos: deshaga su última edición y reinicie. Si no ha editado nada, es posible que al servidor le falte memoria; pasar a Rspamd, más ligero, es la solución más práctica.', // 28d13f60
    'valkey.what': 'Valkey es un servidor de caché: mantiene en la memoria los datos de uso frecuente, lo que es mucho más rápido que leerlos del disco. Aplicaciones como WordPress o Laravel van notablemente más rápidas al guardar aquí las sesiones y los resultados de consultas, una vez que el propietario del servidor admita ese sitio. Es la bifurcación comunitaria de Redis y hace el mismo trabajo; por eso el panel les da un solo lugar: solo uno de los dos puede estar instalado a la vez.', // 77e416b7
    'valkey.tips.0': 'Los sitios web de este servidor no pueden acceder a él: no pide contraseña, así que cualquier sitio podría leer y cambiar los datos de todos los demás. El propietario del servidor puede abrirlo a un sitio con una entrada para la cuenta de ese sitio en el archivo del propietario (/etc/celikpanel-reach/allow.nft); cada sitio admitido puede leer y cambiar lo que los demás guardan allí, así que admita solo sitios de un mismo cliente de confianza. Los programas que usted ejecute en este servidor fuera de los sitios web acceden a él como antes, en 127.0.0.1:6379.', // fd450b0f
    'valkey.tips.1': 'Si Redis ya está instalado, la fila de Valkey indica que es incompatible con él. Para cambiar hay que quitar antes Redis: es una sustitución, no una incorporación.', // 917646d7
    'valkey.tips.2': 'Solo se puede acceder a él desde este servidor, así que es correcto que su puerto no aparezca en la lista de puertos abiertos. Exponer a internet una caché sin autenticación es el camino más corto para que la encuentren y la vacíen.', // e258faa9
    'valkey.tips.3': 'Los datos en caché no son permanentes: un reinicio puede vaciarla. Eso no es una pérdida de datos: la aplicación reconstruye lo que necesita.', // 1a031750
    'valkey.tips.4': 'Cuando algo parezca ir mal, el registro de esta página es el primer lugar donde mirar; las últimas líneas suelen indicar el problema.', // a51208b7
    'valkey.symptom.0': 'Lo instalé, pero el sitio no va más rápido.', // 401301f0
    'valkey.fix.0': 'Es lo previsto: los sitios web de este servidor no pueden acceder a él, así que no puede acelerarlos; una caché dentro del propio sitio (de archivos o de base de datos) sí lo hace.', // 09ed66e7
    'valkey.symptom.1': 'El servicio no funciona o se detiene justo después de iniciarse.', // 68498373
    'valkey.fix.1': 'Normalmente otro programa ya ocupa el puerto 6379, casi siempre Redis. Compruebe en la página Componentes si Redis está instalado; si el registro de abajo indica “address already in use”, ese es el motivo.', // 26df9c02
    'valkey.symptom.2': 'La aplicación indica que no puede conectarse.', // b0d9f8bc
    'valkey.fix.2': 'Un sitio web de este servidor no puede acceder a él: no pide contraseña, así que cualquier sitio podría leer y cambiar los datos de todos los demás. Si un sitio tiene que usarlo, el propietario del servidor puede abrirlo solo a ese sitio en el archivo del propietario (/etc/celikpanel-reach/allow.nft); cada sitio admitido puede leer y cambiar lo que los demás guardan allí. Si se trata de un programa que usted ejecuta fuera de los sitios web, confirme que el servicio esté en ejecución y reinícielo; la dirección debe ser 127.0.0.1:6379 y, si el programa apunta a otra máquina, no tiene ninguna ruta hasta ella.', // aecb572c
    'valkey.symptom.3': 'El uso de memoria no deja de subir.', // 5e6fa186
    'valkey.fix.3': 'Una caché crece hasta que se le pone un límite. Establezca un valor máximo de memoria en el archivo de configuración y reinicie el servicio; si no está seguro, consulte a un experto.', // 29c9e0be
    'vsftpd.what': 'vsftpd es un servidor FTP: permite subir y descargar archivos aquí con un programa de FTP como FileZilla. Es la forma clásica de dar a los propietarios de sitios web acceso a sus archivos. Tenga en cuenta que el FTP simple envía las contraseñas sin cifrar, así que úselo solo si sus usuarios necesitan FTP de verdad; hoy muchas personas prefieren SFTP.', // 8db73f33
    'vsftpd.tips.0': 'Busque el puerto 21 en la lista de puertos abiertos para confirmar que se puede acceder al FTP.', // 4e8217fa
    'vsftpd.tips.1': 'El FTP necesita además un intervalo de puertos “pasivos” para las transferencias de archivos en sí; si no están abiertos en el cortafuegos de su proveedor, se puede iniciar sesión, pero las transferencias se quedan bloqueadas.', // 32300cac
    'vsftpd.tips.2': 'Después de editar un archivo de configuración de la lista, reinicie el servicio para aplicar el cambio.', // be8a5f32
    'vsftpd.tips.3': 'Si en realidad nadie usa FTP, deténgalo o desinstálelo: cada servicio que no necesita es una puerta que no tiene que vigilar.', // 68be3fe6
    'vsftpd.symptom.0': 'Los clientes inician sesión bien, pero la lista de archivos nunca aparece o las transferencias se detienen.', // aa35f52c
    'vsftpd.fix.0': 'Es el problema clásico del modo pasivo: el intervalo de puertos pasivos de la configuración también debe estar abierto en el cortafuegos del servidor o en el panel de su proveedor. Si no está familiarizado con los puertos y los cortafuegos, conviene dejarlo en manos de un experto.', // 2fd91f7c
    'vsftpd.symptom.1': 'Se rechaza el inicio de sesión incluso con la contraseña correcta.', // 42e5aaa0
    'vsftpd.fix.1': 'Consulte el registro de abajo justo después de un intento fallido: suele indicar el motivo, a menudo que la carpeta personal de ese usuario falta o está mal configurada.', // 4a960131
    'vsftpd.symptom.2': 'El programa de FTP advierte de que la conexión no es segura.', // 49eefaff
    'vsftpd.fix.2': 'Tiene razón: el FTP simple no está cifrado. Recomiende a los usuarios pasar a SFTP o pida a un experto que active FTPS (FTP cifrado) en la configuración.', // f1dee874
    'wireguard.what': 'WireGuard es un servidor VPN rápido y moderno. Le permite conectarse con sus dispositivos a este servidor por un túnel cifrado desde cualquier lugar, como si estuviera sentado a su lado. El panel lo configuró durante la instalación, y usted gestiona quién puede conectarse en la página VPN.', // 7d93db4d
    'wireguard.tips.0': 'Cree en la página VPN un dispositivo distinto para cada persona o equipo; así podrá quitar uno más adelante sin afectar a los demás.', // f7d7ccac
    'wireguard.tips.1': 'En los teléfonos, lo más rápido es escanear el código QR con la aplicación oficial de WireGuard; en equipos de escritorio, descargue el archivo de configuración e impórtelo.', // 52945e47
    'wireguard.tips.2': 'Si un dispositivo deja de conectarse, a menudo lo más rápido es eliminarlo en la página VPN y crearlo de nuevo: tarda segundos y genera claves nuevas.', // b41d490b
    'wireguard.tips.3': 'WireGuard usa UDP, así que busque su puerto UDP en la lista de puertos abiertos cuando compruebe si se puede acceder a él.', // 57a61fbc
    'wireguard.tips.4': 'Aquí es normal un registro casi vacío: WireGuard apenas escribe nada, incluso cuando todo funciona perfectamente.', // 6b3d569f
    'wireguard.symptom.0': 'Un cliente dice que está conectado, pero en realidad no pasa tráfico.', // 0d0b2941
    'wireguard.fix.0': 'WireGuard puede mostrar “conectado” aunque el otro lado no responda. Reinicie el servicio con el botón de arriba y compruebe que el cortafuegos de su proveedor de alojamiento no bloquee el puerto UDP que aparece en la lista de puertos abiertos.', // 0ebdd39d
    'wireguard.symptom.1': 'Un dispositivo que antes funcionaba de repente no puede conectarse.', // bb8f5a14
    'wireguard.fix.1': 'Elimine ese dispositivo en la página VPN y cree uno nuevo; después cargue en él el nuevo archivo de configuración o el código QR.', // 6bb240d9
    'wireguard.symptom.2': 'Nadie puede conectarse.', // 7198740e
    'wireguard.fix.2': 'Reinicie el servicio y busque errores en el registro de abajo. Si sigue fallando, es posible que el puerto UDP esté bloqueado antes de llegar al servidor; suele ser un ajuste del cortafuegos del proveedor de alojamiento, y su soporte (o un experto) puede confirmarlo.', // adc6e3bc
    'generic.runtime.what': 'Esto es un entorno de ejecución: el motor que ejecuta aplicaciones escritas en un lenguaje concreto (PHP, Node.js, Python y similares), instalado en una versión determinada. Los sitios web y las aplicaciones de este servidor dependen de él para ejecutar su código. Pueden convivir varias versiones, así que cada aplicación puede quedarse en la versión para la que se creó.', // b09c0b15
    'generic.runtime.tips.0': 'Antes de desinstalar una versión, asegúrese de que ningún sitio ni aplicación la siga usando: una aplicación cuyo motor desaparece simplemente deja de funcionar.', // f12a6333
    'generic.runtime.tips.1': '¿Va a pasar a una versión nueva? Instálela junto a la anterior, pase las aplicaciones una por una y quite la versión antigua solo cuando se haya confirmado que todo funciona.', // 132828ab
    'generic.runtime.tips.2': 'Si el entorno de ejecución tiene un servicio en segundo plano (como el FPM de PHP), reinícielo después de los cambios de configuración para que se apliquen los ajustes nuevos.', // 22cb4fbe
    'generic.runtime.tips.3': 'Si una aplicación da problemas justo después de un cambio de versión, volver a la anterior es una decisión perfectamente válida mientras investiga.', // 0eaff124
    'generic.runtime.symptom.0': 'Los sitios dejaron de funcionar justo después de actualizar o cambiar de versión.', // b3f2759d
    'generic.runtime.fix.0': 'Devuelva esos sitios a la versión anterior: así vuelven a funcionar de inmediato. Después compruebe qué versiones admite oficialmente la aplicación antes de intentarlo de nuevo.', // 22284702
    'generic.runtime.symptom.1': 'Una aplicación se queja de que falta un módulo o una extensión.', // 500a7b6b
    'generic.runtime.fix.1': 'Las extensiones pertenecen a una versión concreta, así que deben instalarse para la versión exacta que usa la aplicación. Si el panel no ofrece esa extensión, es tarea de un experto.', // ba3b5885
    'generic.runtime.symptom.2': 'Algo dejó de funcionar después de quitar una versión.', // cb4585b0
    'generic.runtime.fix.2': 'Reinstale esa versión desde el panel: las aplicaciones que apuntan a ella se recuperan. Después páselas correctamente a otra versión antes de volver a quitarla.', // 8427e13d
    'generic.service.what': 'Esto es un servicio en segundo plano: un programa que se inicia con el servidor y sigue funcionando por sí solo (el sistema lo gestiona como una unidad, mediante systemd). El panel no tiene una página dedicada a él, pero aquí mismo puede hacer lo esencial: iniciarlo, detenerlo, reiniciarlo, leer su registro y abrir sus archivos de configuración.', // 8db5b6ff
    'generic.service.tips.0': 'El registro de abajo es su mejor aliado: casi todos los problemas que tiene un servicio quedan escritos ahí, normalmente en las últimas líneas.', // fb89e8fa
    'generic.service.tips.1': 'Reiniciar es un primer auxilio seguro para la mayoría de los servicios, pero piense un momento qué puede depender de este antes de detenerlo por mucho tiempo.', // b6b490ce
    'generic.service.tips.2': 'No detenga un servicio solo porque no reconozca su nombre. Muchos servicios de nombre poco llamativo mantienen vivo el servidor en silencio: averigüe antes qué es.', // ac634b84
    'generic.service.tips.3': 'Si es un servicio de red, la lista de puertos abiertos muestra si de verdad escucha donde usted espera.', // aaf8cae7
    'generic.service.tips.4': 'Después de editar uno de sus archivos de configuración, reinicie el servicio: la mayoría de los programas solo leen sus ajustes al iniciarse.', // 78be4aeb
    'generic.service.symptom.0': 'El servicio aparece como fallido.', // 664afbc8
    'generic.service.fix.0': 'Lea las últimas líneas del registro de abajo: el motivo casi siempre está escrito ahí con claridad. Corríjalo (a menudo basta con deshacer un cambio reciente de la configuración) y reinicie. Si el mensaje no le dice nada, cópielo y consulte a un experto; es justo lo que querrá ver.', // 0055ad11
    'generic.service.symptom.1': 'Se detiene y se inicia en bucle.', // ac88c9b8
    'generic.service.fix.1': 'Es un bucle de fallos, y el registro muestra el mismo error repetido. Lo habitual es que se deba a una edición reciente de la configuración: deshágala y reinicie.', // a898e538
    'generic.service.symptom.2': 'Aparece en ejecución, pero no hace lo que debería hacer.', // f32e41f7
    'generic.service.fix.2': 'Reinícielo y mire el registro mientras lo intenta de nuevo. En los servicios de red, confirme además que su puerto aparezca en la lista de puertos abiertos.', // c5b87e2e
    'generic.tool.what': 'Esto es una herramienta auxiliar: un programa que solo se ejecuta cuando algo lo llama, sin ningún proceso propio en segundo plano. Por eso no hay nada que iniciar ni detener ni un estado en vivo, y eso es normal, no un problema. El panel puede instalarla, actualizarla o quitarla, y es posible que otros programas de este servidor dependan de ella discretamente.', // dc1c1a2c
    'generic.tool.tips.0': 'No busque aquí una luz verde de “en ejecución”: este tipo de herramientas no tiene ese estado, y es normal.', // 31d993d3
    'generic.tool.tips.1': 'Piénselo dos veces antes de desinstalarla: los componentes de copias de seguridad, correo o web pueden llamar a esta herramienta sin que usted lo vea. Si no está seguro, déjela: una herramienta inactiva apenas cuesta nada.', // 3519f198
    'generic.tool.tips.2': 'No escribe ningún registro propio. Si un servicio que la usa da problemas, lea el registro de ese servicio.', // 507748cb
    'generic.tool.symptom.0': 'No tiene botón de inicio ni estado.', // 9575f3a5
    'generic.tool.fix.0': 'Es lo previsto. No es un servicio en segundo plano: solo se ejecuta cuando se la llama, así que no hay nada que iniciar ni supervisar.', // 0859b54e
    'generic.tool.symptom.1': 'Otro servicio se queja de que falta esta herramienta.', // 09dc6504
    'generic.tool.fix.1': 'Reinstale la herramienta desde el panel y después reinicie el servicio que se quejó.', // 0e315d83
    'generic.tool.symptom.2': 'Sospecha que está desactualizada.', // e1214360
    'generic.tool.fix.2': 'Reinstálela desde el panel: así se obtiene la versión actual empaquetada para este sistema.', // d81980e5
};
