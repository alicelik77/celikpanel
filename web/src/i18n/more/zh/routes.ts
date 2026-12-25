// Written by scripts/translations.mjs; do not edit by hand.
export const routes: Record<string, Record<string, string>> = {
    apiTokens: {
        'apitok.title': 'API 令牌', // fa884c0e
        'apitok.desc': '让您自己的程序和脚本使用此账户：列出和更改域名、DNS 记录、邮箱、数据库和备份。令牌绝不能访问密码、两步验证、其他令牌或服务器设置。', // 4ec9de4c
        'apitok.checking': '正在读取您的 API 令牌…', // 43c7f883
        'apitok.readFailed': '无法读取您的 API 令牌，因此没有显示。这并不表示没有令牌。未更改任何内容。', // 49570aa8
        'apitok.off.admin': '此服务器上的远程 API 已停用，因此目前所有令牌都无法使用。请在“设置”的“面板”中启用。', // cfc25162
        'apitok.off.other': '此服务器上的远程 API 已停用，因此目前所有令牌都无法使用。管理员可以启用它。', // 8ef627bc
        'apitok.off.open': '打开设置', // 3f940108
        'apitok.refused.plan': '您的套餐不包含远程 API，因此您无法创建令牌，现有令牌也无法使用。请联系{grantor}，在您的套餐中加入“远程 API”。', // 89560f67
        'apitok.refused.noSubscription': '此账户还没有订阅，因此无法使用远程 API。请联系{grantor}分配套餐。', // a7151af7
        'apitok.refused.impersonation': '令牌须由账户所有者自己登录后创建，不能通过“以该用户身份登录”创建。您仍可在此移除令牌。', // 9bd920e0
        'apitok.grantor.admin': '管理员', // 3633d78a
        'apitok.grantor.provider': '您的服务商（{name}）', // be4fbbc5
        'apitok.name': '名称', // dcd1d522
        'apitok.namePlaceholder': '例如：备份脚本', // 730987f4
        'apitok.scope': '可执行的操作', // e4d4e49f
        'apitok.scope.read': '只读', // 8ac76735
        'apitok.scope.manage': '读取和更改', // 216c1101
        'apitok.expiry': '有效期', // 9826e25b
        'apitok.days': '{n}天', // 901bac8a
        'apitok.password': '您当前的密码', // 4e2baa8d
        'apitok.code': '两步验证代码', // 1f5531e2
        'apitok.reauthHint': '令牌是通往您账户的长期密钥，因此需要重新输入密码（启用两步验证时，还需输入代码）。', // 12c0b5a6
        'apitok.reauthNeeded': '输入当前密码以创建令牌。', // 7ded400f
        'apitok.reauthNeededCode': '输入当前密码和身份验证器应用中的6位代码以创建令牌。', // f1ae647a
        'apitok.reauthFailed': '密码或两步验证代码不正确，因此没有创建令牌。请重新输入。', // af494ea5
        'apitok.reauthLimited': '密码尝试次数过多，因此没有创建令牌。请等待几分钟后重试。', // 7e5cc1f5
        'apitok.create': '创建令牌', // 854dc3db
        'apitok.creating': '正在创建令牌…', // 5efb70f1
        'apitok.nameRequired': '为令牌命名（最多64个字符），以便日后知道它用在哪里。', // 80c7048c
        'apitok.limit': '您有{n}个可用的令牌，已达到每个账户的上限。请先移除一个不再使用的令牌。', // 0d26cca5
        'apitok.made.title': '立即复制您的新令牌', // 013cadca
        'apitok.made.desc': '它只显示这一次，CelikPanel 不会保存它。请像保管密码一样保管它。请通过标头 Authorization: Bearer <令牌> 发送。', // 614b240c
        'apitok.made.copy': '复制', // e21f935f
        'apitok.made.copied': '已复制', // 8d525e5f
        'apitok.made.done': '我已保存', // d8163198
        'apitok.unknown': '没有收到响应，因此尚不清楚是否已创建令牌。列表已重新读取：如果其中有您从未见过的令牌，请将其移除并创建新令牌。', // 136e28bd
        'apitok.notRetained': '令牌已创建，但响应在途中丢失，无法再次显示。请移除列表中最新的令牌，然后创建新令牌。', // fcb0eb55
        'apitok.empty': '还没有 API 令牌。', // 6fb7242c
        'apitok.state.active': '可用', // a92f0449
        'apitok.state.expired': '已过期', // 424a2551
        'apitok.state.ended': '已失效：创建之后，您的密码、邮箱地址或两步验证发生了更改，或管理员更改了账户', // 8f48ecfa
        'apitok.created': '创建于 {date}', // 76ea75f3
        'apitok.expires': '{date} 到期', // c41d2792
        'apitok.lastUsed': '上次使用：{date}，来自 {ip}', // 08f0ad52
        'apitok.neverUsed': '从未使用', // dd57c281
        'apitok.remove': '移除', // c3812fc4
        'apitok.remove.title': '移除令牌“{name}”？', // e7d7f6d8
        'apitok.remove.message': '使用它的程序会立即停止工作。已移除的令牌无法找回；您可以创建新令牌。', // f5020c77
        'apitok.remove.progress': '正在移除令牌', // 10e5831a
        'apitok.remove.done': '令牌已移除，不再有效。', // 590d5db6
        'apitok.remove.failed': '令牌未移除。{reason}', // 47ec0926
        'apitok.remove.unknown': '没有收到响应，因此尚不清楚令牌是否已移除。列表已重新读取；如果它仍在列表中，请再次移除。', // 327f963c
        'apitok.error.generic': '服务器没有接受请求，因此未更改任何内容。请重试；如果再次出现，管理员可以查看面板日志。', // 1d436298
        'apitok.error.disabled': '在此期间，此服务器上的远程 API 已停用，因此没有创建令牌。', // f8b3dfa8
        'apitok.error.permission': '您的套餐不包含远程 API，因此没有创建令牌。', // 30f52307
        'apitok.switch.title': '远程 API', // b624938a
        'apitok.switch.desc': '允许账户在“我的账户”中为自己的程序创建 API 令牌。启用之前保持停用。', // f4ffbbc6
        'apitok.switch.checking': '正在读取远程 API 是否已启用…', // 8e5c2f47
        'apitok.switch.readFailed': '无法读取远程 API 是否已启用。未更改任何内容。', // 814d9cc5
        'apitok.switch.on': '已启用：此服务器上有{n}个可用的令牌。', // c6f5dd72
        'apitok.switch.off': '已停用：此服务器上没有可用的 API 令牌。', // 80bc6921
        'apitok.switch.turnOn': '启用', // 5a1f096a
        'apitok.switch.turnOff': '停用', // 06f0e210
        'apitok.switch.onTitle': '启用远程 API？', // f34c5b6a
        'apitok.switch.onMessage': '之后，套餐中包含“远程 API”的账户（包含全部权限的套餐都有）可以在“我的账户”中创建令牌。令牌只能访问自己账户的域名、DNS 记录、邮箱、数据库和备份，绝不能访问密码、其他账户或服务器设置。您可以随时停用。', // d6a164c5
        'apitok.switch.offTitle': '停用远程 API？', // 2eb49cd3
        'apitok.switch.offMessage': '此服务器上的所有 API 令牌会立即失效。令牌会保留，重新启用后可继续使用。', // 3c2e0b8c
        'apitok.switch.progressOn': '正在启用远程 API', // 26069a03
        'apitok.switch.progressOff': '正在停用远程 API', // bb897e5d
        'apitok.switch.doneOn': '远程 API 已启用。', // 11222076
        'apitok.switch.doneOff': '远程 API 已停用。目前所有令牌都无法使用。', // e01ccac7
        'apitok.switch.failed': '设置未更改。{reason}', // f077a231
        'apitok.switch.unknown': '没有收到响应，因此尚不清楚设置是否已更改。设置已重新读取；请查看上面一行。', // c2777f93
    },
    appsWords: {
        'appsw.db.notOffered': '此订阅不包含数据库，而此应用需要一个。请联系{grantor}加入数据库。', // 8f82e717
        'appsw.db.notOffered.you': '此订阅不包含数据库，而此应用需要一个。您可以在“用户”页面上为此客户加入数据库。', // 65100fef
        'appsw.db.limit': '此订阅已达到数据库数量限制，而此应用需要自己的数据库。请删除不再使用的数据库，或向您的服务商申请更大的套餐。', // 0e5518a0
        'appsw.db.limit.administrator': '此订阅已达到数据库数量限制，而此应用需要自己的数据库。请删除不再使用的数据库，或为该订阅换用更大的套餐。', // f63d87a8
        'appsw.disk.subscription': '此订阅剩余的磁盘空间不足以安装此应用。请释放一些空间，或向您的服务商申请更大的套餐。', // b60f8b38
        'appsw.disk.subscription.administrator': '此订阅剩余的磁盘空间不足以安装此应用。请释放一些空间，或为该订阅换用更大的套餐。', // 40115c45
        'appsw.disk.server': '服务器上没有足够的空间安装此应用。服务器管理员可以释放空间。', // b188804e
        'appsw.disk.server.administrator': '服务器上存放网站的位置剩余 {free} MB，而此应用大约需要 {needed} MB。请在服务器上释放空间，然后安装。', // cf35a0fd
        'appsw.unmet': '此网站不满足此应用的某项要求。请向您的服务商询问是哪一项。', // 1d68a621
        'appsw.unmet.administrator': '此网站不满足此应用的某项要求，而服务器没有说明是哪一项。', // 8cd51508
        'appsw.removedDatabaseKept': '{name} 已移除，但无法移除其数据库 {database}。请在“数据库”中将其移除。', // 345ee41a
        'appsw.removedDatabaseKept.unnamed': '{name} 已移除，但无法移除其数据库。请在“数据库”中将其移除。', // 92016d92
    },
    dataTools: {
        'dbt.size': '大小', // 1af85190
        'dbt.tables': '数据表', // e3fe2a3f
        'dbt.connections': '打开的连接', // 93a2bb5e
        'dbt.reading': '正在读取大小和数据表…', // a94809ae
        'dbt.unread': '刚才无法读取大小和数据表；数据库本身不受影响。', // 16082189
        'dbt.connection': '连接信息', // 51bfffbc
        'dbt.host': '服务器', // aef7de28
        'dbt.port': '端口', // 72e9a59f
        'dbt.database': '数据库', // fa7fe671
        'dbt.user': '用户名', // b82e11da
        'dbt.password': '密码', // e7cf3ef4
        'dbt.passwordMade': '创建数据库时已设置；可在下方“用户”中用“新密码”设置新的密码。', // 49668b57
        'dbt.userMade': '随数据库创建。', // f56e0d9a
        'dbt.otherUsers': '随数据库创建；其他用户列在下方“用户”中。', // 5fae5f56
        'dbt.export': '导出', // 36648955
        'dbt.import': '导入', // 2cff9baa
        'dbt.copy': '复制', // e21f935f
        'dbt.check': '检查', // 9d60841e
        'dbt.repair': '修复数据表', // 1769133d
        'dbt.exportTitle': '正在导出 {name}', // ae0a23d4
        'dbt.exportReady': '正在下载 {name} 的导出文件（{size}）。', // 115193b5
        'dbt.importHeading': '将转储导入 {name}', // 1a71f52a
        'dbt.importHint': '选择 .sql 或 .sql.gz 文件（最大 4 GiB）。系统会先创建数据库的保险副本，并列在“备份”中；如果载入因错误而停止，数据库会恢复原状。', // 695d26c8
        'dbt.importEmpty': '先清空数据库（导入完整转储时推荐）', // 671d4079
        'dbt.importEmptyHint': '停用时：文件会载入到现有内容之上；同名数据表会被文件中的数据表替换。', // 157974a6
        'dbt.importFile': '转储文件', // b33f0a95
        'dbt.importStart': '导入', // 2cff9baa
        'dbt.importConfirm': '将 {file} 载入 {name}？系统会先创建保险副本。', // 9fddfb6d
        'dbt.importConfirmEmpty': '清空 {name} 并将 {file} 载入其中？系统会先创建保险副本，因此可以从“备份”部分撤销。', // b357dfd0
        'dbt.importTitle': '正在导入到 {name}', // b1b50c37
        'dbt.imported': '{file} 已载入 {name}。保险副本 {safety} 保留在“备份”中。', // 237c1717
        'dbt.importBlockedClient': '此服务器的 MariaDB 客户端过旧，无法安全载入文件，因此此处已停用导入。请由管理员更新服务器的 MariaDB 软件包；之后即可使用“导入”。', // 4429642a
        'dbt.importBlockedUser': '此数据库没有已保存密码的用户可用于载入文件。请在其域名的“数据库”部分为它添加用户；之后即可使用“导入”。', // 5cad9de0
        'dbt.tooBig': '文件大于 4 GiB；请将其拆分，或联系您的管理员。', // d1f6e081
        'dbt.uploadNote': '已发送 {done}，共 {total}', // 8992b2fb
        'dbt.copyHeading': '将 {name} 复制为新数据库', // 355d4ed2
        'dbt.copyHint': '用于安全地测试更改。副本是拥有自己用户的新数据库，计入套餐的数据库数量限制。', // eab8fb91
        'dbt.copyName': '副本名称', // da50c072
        'dbt.copyStart': '创建副本', // a631e0b7
        'dbt.copyTitle': '正在复制 {name}', // a26e7f39
        'dbt.copied': '副本 {copy} 已就绪（用户 {user}）。', // b287d48a
        'dbt.checkTitle': '正在检查 {name}', // 290d4263
        'dbt.repairTitle': '正在修复 {name}', // abd230b9
        'dbt.checkedOK': '已检查{n}个数据表；未发现问题。', // 78c9832a
        'dbt.checkedProblems': '已检查{n}个数据表；其中{p}个需要处理：', // a2b1e269
        'dbt.selfRepairing': '{n}个数据表使用可自行修复的引擎（InnoDB）；它们没有修复步骤。', // aafc8829
        'dbt.pgCheckOK': '已为{n}个数据表刷新统计信息并回收空间（VACUUM ANALYZE）。PostgreSQL 会自行保持数据表一致，因此没有修复步骤。', // 4a97f1f6
        'dbt.close': '关闭', // 7d9eb7ac
        'opstep.dbExport.check': '正在检查数据库', // be13860b
        'opstep.dbExport.dump': '正在写入 {name} 的转储', // 66f42b17
        'opstep.dbExport.ready': '正在准备下载', // 8c2ba9ce
        'opstep.dbImport.upload': '正在将文件发送到服务器', // f745a176
        'opstep.dbImport.check': '正在检查数据库和套餐', // ad308a1a
        'opstep.dbImport.safety': '正在创建保险副本', // 1b15184c
        'opstep.dbImport.load': '正在将文件载入 {name}', // 9054df08
        'opstep.dbImport.finish': '正在收尾', // 0052205c
        'opstep.dbCopy.check': '正在检查名称和套餐', // 8dedaf47
        'opstep.dbCopy.create': '正在创建 {copy}', // 73370a88
        'opstep.dbCopy.copy': '正在复制数据', // c82a6251
        'opstep.dbCheck.check': '正在检查数据库', // be13860b
        'opstep.dbCheck.check_tables': '正在检查每个数据表', // 273ceb13
        'opstep.dbCheck.repair_tables': '正在修复数据表', // b4d50e47
        'vst.title': '访客', // 68f7d7fb
        'vst.hint': '根据此网站自己的访问日志统计：浏览器的页面浏览量，机器人单独计算。访客数是每天不同地址的数量（按周或按月累加）；不保存任何地址。页面不显示查询参数，来源只显示网站名称。', // c878f8b1
        'vst.reading': '正在读取访客统计…', // 2d896dc2
        'vst.unread': '刚才无法读取访客统计。网站本身不受影响。', // 8bdce1a9
        'vst.readFailed': '刚才无法读取访问日志，因此可能缺少今天和最近几天的数据；显示的是之前保存的数据。', // fd7c4ba5
        'vst.partial': '访问日志非常大，因此只读取了最新的部分；较早日期的数据可能不完整。', // 4ed671e7
        'vst.today': '今天', // 2b065c7c
        'vst.week': '最近7天', // 0603deca
        'vst.month': '最近30天', // f8f03fb4
        'vst.visitorsViews': '访客 · {views}次页面浏览', // 2ea874da
        'vst.day': '日期', // 8f2364e1
        'vst.visitors': '访客', // 68f7d7fb
        'vst.views': '页面浏览量', // fbd70afd
        'vst.hits': '请求', // ada27592
        'vst.sent': '已发送', // c16bc82b
        'vst.none': '最近7天没有访问记录。', // 068d5653
        'vst.topPages': '浏览最多的页面（7天）', // 28bcab54
        'vst.topReferrers': '主要来源网站（7天）', // 48284c51
        'vst.noneYet': '暂无。', // bd3ce633
        'ipl.title': 'IP 地址', // 5cd222d9
        'ipl.hint': '此服务器的地址。每个网站都会在每个地址上响应，因此每个地址由所有网站共享。目前还不提供单个网站专用的地址。', // 1df24849
        'ipl.reading': '正在读取地址…', // f1f16a0f
        'ipl.unread': '刚才无法读取服务器的地址。未更改任何内容。', // 16803269
        'ipl.public': '公网', // efa1f375
        'ipl.private': '专用网络', // b9501d0b
        'ipl.shared': '由{n}个网站共享', // ba962444
        'dbu.newPassword': '新密码', // 3dd9df44
        'dbu.newPasswordFor': '{user} 的新密码', // db343aaa
        'dbu.newPasswordHint': '新密码会立即生效，此用户打开的连接会被关闭。所有使用旧密码连接的程序在换用新密码之前都无法工作。', // 330c5f90
        'dbu.change': '更改密码', // 3f9c991f
        'dbu.title': '正在更改 {user} 的密码', // b11c45c4
        'dbu.done': '{user} 的密码已更改。以 {user} 身份连接的网站和程序需要在自己的配置中填入新密码（WordPress 为 wp-config.php 中的 DB_PASSWORD）；在此之前它们无法访问数据库。', // d400b0de
        'dbu.doneApp': '{user} 的密码已更改，并已写入 {domain} 上 {app} 网站的配置文件，因此网站继续运行。其他以 {user} 身份连接的程序也需要新密码。', // d6018e72
        'dbu.doneAppKept': '{user} 的密码已更改，但 {domain} 上 {app} 网站的配置文件未更新（{detail}）。请立即将新密码写入其中；在此之前，该网站无法访问其数据库。', // b7729fc1
        'dbu.failed': '密码未更改。', // 4bbd7368
        'dbu.unknown': '没有收到响应，因此尚不清楚 {user} 的密码是否已更改。列表已重新读取；如果网站停止工作，请再设置一次新密码。', // cc922552
        'opstep.dbUserPassword.check': '正在检查 {user} 和新密码', // ad17ac9e
        'opstep.dbUserPassword.password': '正在数据库服务器上设置新密码', // baedcd0f
        'dbu.users': '用户', // 6b0cc904
        'dbu.noUsers': '没有用户可以访问此数据库。', // 368a1fe3
        'dbu.accessOwner': '随数据库创建', // e3412b7d
        'dbu.accessRead': '只读', // 1e5e3ce2
        'dbu.accessWrite': '读取和写入', // f685a358
        'dbu.add': '添加用户', // eec5c73a
        'dbu.addHeading': '{database} 的新用户', // af6f2a00
        'dbu.name': '名称', // dcd1d522
        'dbu.nameHint': '最多16个小写字母、数字或下划线。前面会加上数据库名称，因此完整名称在此服务器上是唯一的。', // afa2f9c0
        'dbu.access': '访问权限', // ec5ba0ab
        'dbu.accessReadHint': '可以读取所有数据表，包括以后添加的；不能更改任何内容。适用于报表、其他程序进行的备份，或只显示数据的第二个网站。', // 1474d235
        'dbu.accessWriteHint': '可以读取和更改数据并添加数据表，与随数据库创建的用户相同。不能创建数据库或用户。', // 820496cb
        'dbu.addStart': '添加用户', // 9130990e
        'dbu.addTitle': '正在添加 {user}', // be3f289c
        'dbu.addedRead': '{user} 已添加，可以读取 {database}。它使用您设置的密码连接；不能更改任何内容。', // 461c2284
        'dbu.addedWrite': '{user} 已添加，可以读取和更改 {database}。它使用您设置的密码连接。', // d6181091
        'dbu.addFailed': '用户未添加。', // b44f9f15
        'dbu.addUnknown': '没有收到响应，因此尚不清楚 {user} 是否已添加。列表已重新读取：如果 {user} 在其中，则已添加；如果不在，请重新添加。', // bd52efee
        'dbu.remove': '移除用户', // 84a18f0e
        'dbu.removeUser': '移除 {user}', // fa93a819
        'dbu.removeConfirm': '移除 {user}？它将无法再连接 {database}。数据库、数据表和数据保持不变；所有以 {user} 身份连接的程序将停止工作。', // d6bc2212
        'dbu.removeTitle': '正在移除 {user}', // a83467de
        'dbu.removed': '{user} 已移除。{database} 及其数据未更改。', // fdf730de
        'dbu.removeFailed': '用户未移除。', // 33d89126
        'dbu.removeUnknown': '没有收到响应，因此尚不清楚 {user} 是否已移除。列表已重新读取：如果 {user} 仍在其中，请再次移除。', // 853aab9d
        'opstep.dbUserAdd.check': '正在检查名称、密码和套餐', // 80746991
        'opstep.dbUserAdd.create': '正在数据库服务器上创建 {user} 并授予访问权限', // aa5010a0
        'opstep.dbUserRemove.check': '正在检查 {user}', // a7bea27c
        'opstep.dbUserRemove.delete': '正在从数据库服务器移除 {user} 及其访问权限', // fc23bd79
        'err.DATABASE_USER_EXISTS': '此数据库服务器上已存在同名的数据库用户。请选择其他名称；未更改任何内容。', // 05a5f461
        'err.DATABASE_NAME_TOO_LONG': '数据库名称 {name} 过长，超出{over}。请选择更短的名称，或下划线更少的名称（每个下划线按两个字符计算）。未更改任何内容。', // 28586961
        'err.DATABASE_USER_NAME_INVALID': '名称必须为1至16个小写字母、数字或下划线，不能是“user”，且与数据库名称合计最多63个字符。未更改任何内容。', // ca43c08f
        'err.DATABASE_USER_ENGINE_FAILED': '数据库服务器没有执行此操作；列表中没有任何变化。请重试；如果再次失败，管理员可在面板日志中查找原因。', // b68b7193
        'err.DATABASE_USER_MADE_WITH_DATABASE': '此用户随数据库创建，也只能随数据库一起移除：删除数据库时会将其移除。未更改任何内容。', // 3651e302
        'err.DATABASE_USER_USED_ELSEWHERE': '此用户还可以访问另一个数据库，因此不会从此处移除。未更改任何内容。请先在该域名的“数据库”部分取消其访问权限。', // f01b2f1f
        'err.DATABASE_ACCOUNT_REFUSED': 'CelikPanel 没有更改此数据库账户。未更改任何内容。由服务器管理员决定如何处理。', // 92786038
        'err.DATABASE_ACCOUNT_REFUSED.privileged': '数据库用户 {user} 在数据库服务器上拥有管理员权限，因此 CelikPanel 没有更改它。未更改任何内容。由服务器管理员决定如何处理此账户。', // 9b777f23
        'err.DATABASE_ACCOUNT_REFUSED.member': '数据库用户 {user} 是另一个 PostgreSQL 角色的成员，而 CelikPanel 创建的数据库用户都不会如此，因此 CelikPanel 没有更改它。未更改任何内容。由服务器管理员决定如何处理此账户。', // e1da4aeb
        'err.DATABASE_ACCOUNT_REFUSED.absent': '数据库用户 {user} 不在数据库服务器上。未更改任何内容。', // 1ea2161a
        'err.DATABASE_ACCOUNT_REFUSED.unreadable': '无法读取数据库用户 {user} 在数据库服务器上拥有的内容，因此 CelikPanel 没有更改它。未更改任何内容。请由服务器管理员检查数据库服务器是否有响应；之后可以重复此步骤。', // 9a3206f3
        'err.DATABASE_ACCOUNT_REFUSED.system_database': 'CelikPanel 绝不会更改数据库服务器自己的系统数据库。未更改任何内容。', // 92094fc7
        'err.DATABASE_ACCOUNT_REFUSED.unsupported_engine': '此服务器运行的是 MySQL，而不是 MariaDB；CelikPanel 只管理 MariaDB 上的数据库账户，因此没有更改数据库用户 {user}。未更改任何内容。请由服务器管理员在服务器上自行更改。', // 2e81d15f
        'err.DATABASE_ACCOUNT_REFUSED.owns_objects': '数据库用户 {user} 在此数据库中拥有数据表或其他对象，因此未移除。未更改任何内容。请由服务器管理员先在服务器上将它们转交给数据库自己的用户（命令见使用指南的“数据库”一章），然后在此处重新移除该用户。', // c991ff23
        'dbt.fromSite': '供此服务器上的网站使用', // 75612451
        'dbt.fromComputer': '从您的电脑连接', // ffce0d7d
        'dbt.tunnelIntro': '数据库只接受来自此服务器的连接，因此桌面工具（pgAdmin、DBeaver、HeidiSQL）需通过 SSH 隧道连接。请先填写连接的 SSH 部分，再填写数据库部分：', // 51b6c136
        'dbt.sshHost': 'SSH 主机', // 7e873f33
        'dbt.sshPort': 'SSH 端口', // 9ffa7382
        'dbt.sshUser': 'SSH 用户', // cc0d7b28
        'dbt.sshUserValue': 'root，或您自己的管理员账户（使用您的 SSH 密钥或密码）', // 42595409
        'dbt.tunnelToolsMaria': 'DBeaver：连接的 SSH 选项卡。HeidiSQL：网络类型“MariaDB or MySQL (SSH tunnel)”。数据库用户和密码见上方。', // 8948fdb1
        'dbt.tunnelToolsPg': 'pgAdmin：服务器的 SSH Tunnel 选项卡。DBeaver：连接的 SSH 选项卡。数据库用户和密码见上方。', // 0f96efd6
        'dbt.noRemoteUseTool': '暂时还不能从您的电脑连接：数据库只接受来自此服务器的连接。请在面板中打开 {tool}（下方的“数据库工具”），并用上方的用户和密码登录。', // 9cebf6e0
        'dbt.noRemoteAskTool': '暂时还不能从您的电脑连接：数据库只接受来自此服务器的连接。在您的服务商启用 CelikDBManager 之后，可以在浏览器中用它管理数据库。', // b3ca8c34
        'dbt.noRemoteOpenTool': '暂时还不能从您的电脑连接：数据库只接受来自此服务器的连接。可以在浏览器中用 CelikDBManager 管理：请点击此数据库上的“打开”。', // 12ddb3bd
        'dbt.noRemote': '暂时还不能从您的电脑连接：数据库只接受来自此服务器的连接。', // 8978d866
        'dbt.importChooseFirst': '请先选择文件。', // a4886486
        'dbu.fullName': '完整名称：', // 9264a6ad
    },
    dbLimitsWords: {
        'pnow.database_limits_unapplied.title': '数据库限制未应用到{value}个数据库用户：{domain}', // b6c712d3
        'pnow.database_limits_unapplied.title_record': '无法读取数据库限制未应用到的数据库用户列表', // 15eee6ed
        'pnow.database_limits_unapplied.agent': 'CelikPanel 的 Agent 没有响应，因此没有发送任何内容，这些用户保持原有限制。请由管理员检查 Agent（sudo systemctl status celikpanel-agent），然后点击“重新应用”；每小时一次的检查也会重试。', // e6f82764
        'pnow.database_limits_unapplied.prerequisite': '它们的数据库服务器没有运行，因此未更改任何内容，它们保持原有限制。请由服务器所有者在服务器上启动它（例如 sudo systemctl start postgresql 或 mariadb），然后点击“重新应用”；每小时一次的检查也会重试。', // d29fe763
        'pnow.database_limits_unapplied.connection': '它们的数据库服务器正在运行，但拒绝了连接，因此未更改任何内容。请由管理员检查数据库服务器，然后点击“重新应用”；每小时一次的检查也会重试。', // 1fa11725
        'pnow.database_limits_unapplied.refused': 'CelikPanel 的 Agent 没有更改这些用户，因为它们不是普通的网站数据库用户；未更改任何内容。由服务器管理员决定如何处理这些账户；“重新应用”会再试一次。', // 47315203
        'pnow.database_limits_unapplied.failed': '数据库服务器拒绝了这些用户的某项限制；被拒绝的限制没有写入。请消除原因，然后点击“重新应用”；每小时一次的检查也会重试。', // 22dabc3c
        'pnow.database_limits_unapplied.unknown': '尚不清楚这些用户是否具有套餐的限制。请点击“重新应用”：它会先读取每个用户，只重新写入与套餐不符的限制；在重新读取到这些值之前，此行会一直保留。', // 6b791af9
        'pnow.database_limits_unapplied.why': '原因：{reason}。详情见面板日志。', // b1c8f35b
        'pnow.database_limits_unapplied.reason.agent_unreachable': 'Agent 没有响应', // f0762d4a
        'pnow.database_limits_unapplied.reason.server_not_running': '数据库服务器没有运行', // ca06ef96
        'pnow.database_limits_unapplied.reason.connection_refused': '数据库服务器拒绝了连接（登录被拒绝、连接过多，或仍在启动）', // 810165f4
        'pnow.database_limits_unapplied.reason.refused_privileged': '该用户在数据库服务器上拥有管理员权限', // d08360ab
        'pnow.database_limits_unapplied.reason.refused_member': '该用户是另一个 PostgreSQL 角色的成员', // 0e05007f
        'pnow.database_limits_unapplied.reason.refused_not_recorded': '该用户不是 CelikPanel 在该服务器上的网站数据库用户', // 70f3c73f
        'pnow.database_limits_unapplied.reason.refused_absent': '该用户不在数据库服务器上', // 14eee73f
        'pnow.database_limits_unapplied.reason.engine_refused': '数据库服务器拒绝了一条语句', // 2e81ec4c
        'pnow.database_limits_unapplied.reason.result_unknown': '响应已丢失', // 9c5046c6
        'pnow.database_limits_unapplied.reason.not_known_yet': '面板在处理到这些用户之前已重启', // ca837b7a
        'pnow.database_limits_unapplied.reason.server_record_unreadable': '无法读取数据库服务器的记录', // 9b704f4b
        'pnow.database_limits_unapplied.reason.record_unreadable': '无法读取面板中这些用户的列表；“重新应用”会根据所有数据库用户重新生成列表', // 7bd77b73
        'pnow.database_limits_unapplied.action': '重新应用', // 7cb21272
        'pnow.database_limits_unapplied.step': '正在为数据库用户应用限制', // a63dfcc3
        'pnow.database_limits_unapplied.done': '列出的数据库用户现在已具有各自的限制。', // 7a66bc13
        'pnow.database_limits_unapplied.still': '仍有{n}个数据库用户没有应用限制；原因见该行。', // ec9affd6
        'pnow.database_limits_unapplied.notKnownYet': '面板已不再运行此窗口所跟踪的“重新应用”（面板已重启），因此尚不清楚这些用户是否已应用限制。请再次点击“重新应用”。', // 5e139f8b
        'plans.dbLimits.title': '正在保存套餐', // 3a08b04e
        'plans.dbLimits.step': '正在将限制应用到数据库用户…', // 2a1beddd
        'plans.dbLimits.confirmFirst': '尚未保存任何内容：请先确认此更改的影响。', // e519b9bb
        'plans.dbLimits.lost': '响应已丢失，因此尚不清楚套餐是否已保存；再次发送之前会先重新读取列表。', // 39289abf
        'plans.dbLimits.saved': '套餐已保存，所有数据库用户都具有各自的数据库限制。', // d92541d8
        'plans.dbLimits.notApplied': '已保存。套餐的数据库限制未应用到{n}个数据库用户（{users}）。“当前问题”会列出它们、说明原因，并提供“重新应用”。', // 81cdfeee
        'plans.dbLimits.notAppliedReseller': '已保存。套餐的数据库限制尚未应用到{n}个数据库用户（{users}）。由服务器管理员处理；您无需任何操作。', // 6816d7f1
        'plans.dbLimits.running': '已保存。仍在为{n}个数据库用户应用套餐的数据库限制；如有未能应用的用户，“当前问题”会列出。', // fd264e26
        'plans.dbLimits.runningReseller': '已保存。仍在为{n}个数据库用户应用套餐的数据库限制；如有未能应用的用户，由服务器管理员处理；您无需任何操作。', // 2c626fa4
    },
    dbManager: {
        'dbm.title': 'CelikDBManager', // c0948860
        'dbm.hint': '在浏览器中查看和更改此数据库的数据表。工具会以该数据库用户的身份打开；您无需输入密码。', // 5f8f2617
        'dbm.idle': 'CelikDBManager 在4小时未使用后关闭。', // 68fb388f
        'dbm.open': '打开', // ed077f3d
        'dbm.openLabel': '在 CelikDBManager 中打开 {name}', // f15849ef
        'dbm.opening': '正在打开 CelikDBManager…', // 761794c8
        'dbm.signingIn': '正在以 {user} 身份登录…', // 9041474b
        'dbm.signingInNoName': '正在登录…', // 8b9d3de8
        'dbm.blocked': '您的浏览器没有打开窗口。请点击按钮打开 CelikDBManager。', // 0d1209e4
        'dbm.policy': '您的浏览器阻止窗口打开 CelikDBManager。请点击按钮打开它。', // 10e9e59f
        'dbm.blockedButton': '打开 CelikDBManager', // ed675061
        'dbm.reload': '您的浏览器不允许此页面打开 CelikDBManager。请重新加载页面，然后再次点击“打开”。', // 52cdb7a4
        'dbm.pageFailed': '新窗口没有显示面板的页面，因此 CelikDBManager 没有打开。请再次点击“打开”。', // accec1fc
        'dbm.noAnswer': '面板没有响应，因此 CelikDBManager 没有打开。请检查连接，然后再次点击“打开”。', // 4f338b1c
        'dbm.badAnswer': '面板的响应中没有 CelikDBManager 自己的地址，因此没有打开任何内容。请再次点击“打开”；如果再次出现，请告知您的管理员。', // a808bfb7
        'dbm.tooMany': '短时间内点击“打开”的次数过多。请等待一分钟，然后再次点击“打开”。', // 5299a55d
        'dbm.hostInvalid': '只有在通过面板自己的名称打开面板时，才能打开 CelikDBManager。请通过面板的名称打开面板，然后再次点击“打开”。', // c77a967a
        'dbm.refused': '面板没有打开 CelikDBManager。请重新登录面板，然后再次点击“打开”。', // b806c255
        'dbm.reading': '正在读取 CelikDBManager 的状态…', // d0b092e7
        'dbm.unread': '无法读取 CelikDBManager 的状态。未更改任何内容。', // 0adf5d3b
        'dbm.checkAgain': '重新检查', // fb7099ad
        'dbm.waitOver': '尚未就绪。点击“重新检查”可再次读取其状态。', // ae16ab1a
        'dbm.fix.setNewPassword': '设置新密码', // 887a560b
        'dbm.fix.components': '打开组件', // 6e8e28b3
        'dbm.fix.engine': '打开 {engine} 页面', // 9e349a90
        'dbm.offer.button': '启用 CelikDBManager', // 0c80e0b9
        'dbm.offer.waiting': '面板正在打开 CelikDBManager 的端口。您无需任何操作；就绪后即可使用“打开”。', // d2ecf662
        'dbm.offer.ready': 'CelikDBManager 已启用。您现在可以点击“打开”。', // fd120d0d
        'dbm.offer.readyElsewhere': 'CelikDBManager 已启用。您可以在此列表或订阅的“数据库”部分中，点击每个数据库旁的“打开”。', // cf88713b
        'dbm.entry.version': '版本 {version}', // a1874512
        'dbm.fw.letIn': '放行端口 1925', // a3ed0312
        'dbm.fw.letInFailed': 'CelikPanel 的防火墙没有放行端口 1925。没有更改其他内容。原因见“防火墙”页面。', // d425378f
        'dbm.fw.noAnswer': '面板没有响应，因此尚不清楚端口 1925 是否已放行。现在正在重新读取状态。', // 9f941e9d
        'dbm.fw.firewallPage': '前往“防火墙”页面', // 906efe31
        'dbm.op.title': '正在启用 CelikDBManager', // 33cd1e14
        'dbm.op.failedTitle': '无法启用 CelikDBManager', // bc2ec47d
        'dbm.op.status': '面板正在此服务器上启用 CelikDBManager…', // f4872e89
        'dbm.op.recovering': '正在检查启用 CelikDBManager 的请求是否已到达服务器…', // 9b2c5f2a
        'dbm.op.failedChecking': 'CelikDBManager 未启用。正在检查其在服务器上的状态。', // 55d64bf4
        'dbm.op.failed': '无法在服务器上启用 CelikDBManager。', // 5dc69ae5
        'dbm.op.hint': '即使关闭或重新加载此页面，启用操作仍会在服务器上继续。返回时，此页面会找到该操作并显示进展；绝不会第二次启动它。在结果确定之前，面板中的其他更改会等待。', // bdaa611c
        'dbm.op.failedHint': '错误已记录。面板会先检查更改了哪些内容，然后才允许其他更改。它不会自动再次尝试启用该工具。', // 25cfc305
        'dbm.op.failedConnectionHint': 'CelikDBManager 未启用，且目前无法检查其状态。请检查与面板的连接；面板会重试检查，而不是重试启用。', // 1daa2953
        'dbm.op.uncertainHint': '最新状态尚未确认。面板正在检查同一请求；请勿再次点击“启用”。', // 02677c4a
        'dbm.op.verifyingHint': '服务器上的操作已结束。面板正在读取该工具的状态，然后才允许其他更改。', // a0a5b1d8
        'dbm.op.reloadHelp': '重新加载会找到同一操作；不会第二次启用该工具。', // f44aa6d8
        'dbm.op.done': 'CelikDBManager 已启用。', // 35288f44
        'dbm.op.dismiss': '关闭此消息', // 7a8bead4
    },
    dbManagerPassword: {
        'dbmpw.offer': '输入当前密码', // 3e2b5dfb
        'dbmpw.second': '不知道密码？请设置新密码。使用旧密码的网站和程序在您为其提供新密码之前将无法连接。', // 9f6a2876
        'dbmpw.title': '输入当前密码', // 3e2b5dfb
        'dbmpw.intro': '输入数据库用户 {user} 的当前密码。面板会用数据库验证它，只有数据库接受时才会保存。数据库服务器上不会更改任何内容。', // 55d90c25
        'dbmpw.field': '当前密码', // 72ed2bd7
        'dbmpw.check': '检查并保存', // f52a1296
        'dbmpw.cancel': '取消', // 19766ed6
        'dbmpw.close': '关闭', // 7d9eb7ac
        'dbmpw.typeFirst': '输入密码以进行检查。', // fe7b41d4
        'dbmpw.stepCheck': '正在用数据库检查密码', // 04aa9431
        'dbmpw.stepKeep': '正在面板中保存密码', // 6b68ee61
        'dbmpw.kept': '数据库接受了该密码，面板已保存。现在可以使用“打开”。', // 78a29f3a
        'dbmpw.unknown': '面板没有响应，因此尚不清楚密码是否已保存。请关闭此窗口；数据库所在的行会显示现在能否使用“打开”。', // 7f17c537
        'dbmpw.refused': '面板没有接受此请求，因此没有保存任何内容。请关闭此窗口；数据库所在的行会说明该怎么做。', // 87f8fce0
    },
    dbRemote: {
        'dbr.title': '外部连接', // a8f063eb
        'dbr.summary.off': '已停用', // b4dc66dd
        'dbr.summary.count': '{n}个地址', // 1dad35f3
        'dbr.summary.one': '1个地址', // 7ea8eefb
        'dbr.intro': '从您自己的电脑使用 pgAdmin、DBeaver 或 HeidiSQL 连接。只有您在此列出的地址才能连接，且只能使用加密连接。', // c03cc59b
        'dbr.reading': '正在读取外部连接…', // 96837e44
        'dbr.unread': '刚才无法读取外部连接。未更改任何内容。', // afa8e902
        'dbr.unread.noAnswer': '服务器没有响应。', // e2f27d5c
        'dbr.unread.noAnswer.next': '无需任何人处理：CelikPanel 每30秒自动重试一次。您也可以点击“重试”。', // 3ef4ad65
        'dbr.unread.notFound': '在您的账户中未找到此数据库。', // a96c4026
        'dbr.unread.notFound.next': '您：请重新加载页面。如果数据库仍在列表中且问题依旧，请由您的服务商处理：请其检查该数据库属于哪个订阅。', // 9c210f43
        'dbr.unread.notFound.next.admin': '您：请重新加载页面。如果问题依旧，说明该数据库的记录不完整；面板日志会按编号列出它（sudo journalctl -u celikpanel-panel | grep "database-remote"）。', // 7a495bc0
        'dbr.unread.error': '服务器返回了错误：{reason}', // 8d06f640
        'dbr.unread.error.next': 'CelikPanel 每30秒自动重试一次。如果问题依旧，请由您的服务商处理：请其查看。', // bc2ea58c
        'dbr.unread.error.next.admin': 'CelikPanel 每30秒自动重试一次。如果问题依旧，请由您处理：面板日志会列出此数据库的编号和失败的步骤（sudo journalctl -u celikpanel-panel | grep "database remote view"）。', // 9a68edb1
        'dbr.unread.earlier': '下方列表是最后一次读取的结果；可能已过时。', // 242255f3
        'dbr.retry': '重试', // d8b8392e
        'dbr.off.admin': '此服务器上的外部连接已停用。您可以在“安全 › 对外开放”中启用；之后，套餐包含“数据库远程访问”的每位客户都可以列出自己的地址。', // 40759827
        'dbr.openSwitch': '在“安全”中打开此设置', // 54dae854
        'dbr.off.other': '此服务器上的外部连接已停用。如有需要，请联系您的服务商。', // b523e66b
        'dbr.notInPlan': '您的套餐不包含外部连接。请联系{grantor}，将“数据库远程访问”添加到您的套餐。', // b1d85a21
        'dbr.remoteServer': '此数据库位于其他服务器上；CelikPanel 只开放此服务器的数据库。', // 9c5e6338
        'dbr.subscriptionInactive': '此订阅不是有效状态，因此目前无法列出地址。', // 6970475c
        'dbr.problem.RESTART_NEEDED.admin': '{engine} 必须重启一次才能接受外部连接。请在“组件”中重启它；网站会有几秒钟无法使用数据库。', // 009025a8
        'dbr.problem.RESTART_NEEDED.other': '正在等待您的服务商重启 {engine}。您无需任何操作；之后该地址即可使用。', // 3d0ce0c7
        'dbr.problem.OWNER_LISTEN.admin': '{engine} 的网络地址是在服务器上手动设置的（{detail}），因此 CelikPanel 不会改动它，也不会列出任何地址。移除该设置后，CelikPanel 才能管理外部连接。', // a8aede9d
        'dbr.problem.OWNER_LISTEN.other': '此数据库目前无法使用外部连接。您的服务商可以为您设置。', // d2b4e10c
        'dbr.problem.OWNER_HBA.admin': 'PostgreSQL 已通过自己的一行规则放行网络连接：{detail}。在移除或收窄该行之前，CelikPanel 不会开放任何内容，以免有客户通过它进行未加密连接。', // a10a5dc2
        'dbr.problem.OWNER_HBA.other': '此数据库目前无法使用外部连接。您的服务商可以为您设置。', // d2b4e10c
        'dbr.problem.OWNER_FILE.admin': 'CelikPanel 的一个文件已被手动更改（{detail}）；CelikPanel 保持其原样。请恢复原状或将其移除，然后点击“重新应用”。', // 980ba904
        'dbr.problem.NFT_MISSING.admin': '未安装防火墙（nftables），因此无法将数据库端口限制为只允许列出的地址。请先在“组件”中安装防火墙。', // 8a1f028d
        'dbr.problem.FIREWALL_UNCHANGED.admin': '无法写入数据库端口的地址过滤：{detail}。', // 5a6452a5
        'dbr.problem.TLS_MISSING.admin': '无法启用加密连接：{detail}。没有加密连接，任何人都无法从外部连接。', // 070aa43c
        'dbr.problem.ALTER_SYSTEM_OFF.admin': '此服务器上的 PostgreSQL 拒绝 ALTER SYSTEM（allow_alter_system = off），因此 CelikPanel 无法设置其网络地址。', // 8d5e7c3e
        'dbr.problem.NO_SLOWDOWN.admin': '在对错误密码进行延迟之前，连接需要等待：{detail}。', // 0a267067
        'dbr.problem.NO_SLOWDOWN.other': '正在等待您的服务商启用防猜测密码保护。您无需任何操作；您的地址会保留，之后即可使用。', // fe076903
        'dbr.problem.ENGINE_DOWN.admin': '{engine} 没有响应：{detail}。请在“组件”中启动它；它运行后地址即会应用。', // 9e675f94
        'dbr.problem.ENGINE_DOWN.other': '{engine} 目前没有响应。已向您的服务商显示此问题。', // c654d054
        'dbr.problem.FAILED.admin': '有一个步骤未完成：{detail}。', // b0627e6b
        'dbr.problem.other': '服务器上有问题需要您的服务商处理。您的地址会保留。', // 01844671
        'dbr.components': '打开组件', // 6e8e28b3
        'dbr.applyAgain': '重新应用', // 7cb21272
        'dbr.applyAgainTitle': '正在重新应用外部连接', // 491c8dc3
        'dbr.address': '地址', // 56ef8f20
        'dbr.user': '用户', // b512d97e
        'dbr.status.active': '已允许', // 1bb201d1
        'dbr.status.waiting': '正在应用', // beda38e4
        'dbr.status.refused': '未应用', // 3de0546b
        'dbr.status.not_offered': '此服务器上已停用', // fe918dc3
        'dbr.status.not_in_plan': '不在您的套餐中', // ef356d5a
        'dbr.status.no_access': '用户无权访问此数据库', // 43eb11b7
        'dbr.status.other': '未应用', // 3de0546b
        'dbr.remove': '移除 {address}', // bc3c530e
        'dbr.removeConfirm': '停止从 {address} 到 {database} 的连接？从该地址连接的程序将断开。', // 979ff356
        'dbr.removeTitle': '正在移除 {address}', // 6b96050a
        'dbr.removed': '{address} 已无法再连接 {database}。', // 701e1375
        'dbr.empty': '没有列出地址：任何人都无法从外部连接。', // 7f6f4f30
        'dbr.addHeading': '允许地址', // 76deba0c
        'dbr.addressPlaceholder': '203.0.113.7', // fec52565
        'dbr.addressHint': '您的电脑或办公室的公网 IP 地址，或较小的地址段，例如 203.0.113.0/24。每个用户最多{n}个地址。', // f0437d9f
        'dbr.useMine': '使用我当前的地址（{address}）', // 59ae1951
        'dbr.add': '允许', // e213c161
        'dbr.addTitle': '正在允许 {address}', // a4059b46
        'dbr.added': '{address} 现在可以连接 {database}。', // 263c8375
        'dbr.addedWaiting': '{address} 已列出。服务器就绪后即可使用；上方的说明列出了仍缺少的内容。', // cc197392
        'dbr.noUsers': '此数据库还没有用户；请先创建一个。', // 651f0daa
        'dbr.addFailed': '地址未添加。', // 042eadae
        'dbr.removeFailed': '地址未移除。', // cc7d57b7
        'dbr.turnOnFailed': '外部连接未启用。', // f64a09f0
        'dbr.settings': '您的程序所需的设置', // f9bb5828
        'dbr.host': '主机', // 4a823118
        'dbr.port': '端口', // 72e9a59f
        'dbr.database': '数据库', // fa7fe671
        'dbr.userName': '用户', // b512d97e
        'dbr.password': '密码', // e7cf3ef4
        'dbr.passwordValue': '此数据库用户的密码', // 9eddabb0
        'dbr.sslMode': 'SSL 模式', // ae0ab8a5
        'dbr.sslRequire': 'require', // c4d0cf24
        'dbr.tool.pgadmin': 'pgAdmin：Register → Server；Connection：主机、端口、数据库、用户；Parameters：SSL mode = require。', // 9808f8df
        'dbr.tool.dbeaver': 'DBeaver：新建连接；Main：主机、端口、数据库、用户；SSL：Use SSL，模式 require（无需证书文件）。', // 4d4b051b
        'dbr.tool.heidisql': 'HeidiSQL：网络类型 MariaDB or MySQL (TCP/IP)；主机、用户、端口；Advanced：勾选 Use SSL，证书字段留空。', // aee37c3b
        'dbr.until': '至 {until}', // e34e9ffc
        'dbr.noEnd': '无结束日期', // 4cde242d
        'dbr.duration.1d': '1天', // 1a0558fa
        'dbr.duration.7d': '7天', // 8098d29f
        'dbr.duration.permanent': '无结束日期', // 6c43e839
        'dbr.durationLabel': '时长', // 8ddab050
        'dbr.durationHint': '所选时间结束后，地址会自动移除；您可以在此之前延长。', // 5d00396c
        'dbr.extend': '更改结束时间…', // 1830d2c2
        'dbr.extendLabel': '{address} 的新结束时间', // 58f9643d
        'dbr.extendTitle': '正在更改 {address} 的允许时长', // a8a79704
        'dbr.extended': '{address} 获准使用至 {until}。', // 1cca161d
        'dbr.extendedPermanent': '{address} 获准使用，无结束日期。', // 86b99c13
        'dbr.extendFailed': '结束时间未更改。', // 74d4fae1
        'dbr.extendApply': '应用', // 31e392d1
        'dbr.extendDiscard': '放弃更改', // eb1a70e3
        'dbr.status.expired': '已结束；正在移除', // 7ba613c3
        'dbr.closePending.admin': '此服务器尚未完成启动，因此 {engine} 还没有接受上次更改。已移除的地址已在防火墙处被阻止；服务器就绪后，会立即取消它们的数据库访问权限。如果持续较久，请在服务器上运行 `systemctl is-system-running` 和 `systemctl list-jobs`，查看是什么阻碍了启动完成。', // 78aec61e
        'dbr.closePending.other': '已移除的地址已被阻止。其余部分会在服务器就绪后自动完成；您无需任何操作。', // 04ae2943
        'dbr.problem.NAME_RESOLVE.admin': '连接正在等待：MariaDB 会解析每个客户端的主机名，因此错误密码会以名称记录，Fail2ban 无法封禁该地址。请让 CelikPanel 停用主机名解析；MariaDB 重启后生效。', // 255fd0ab
        'dbr.problem.NAME_RESOLVE.other': '正在等待您的服务商完成防猜测密码保护。您无需任何操作；您的地址会保留，之后即可使用。', // 15b3e4f7
        'dbr.problem.OWNER_NAME_RESOLVE.admin': '连接正在等待：{detail}。请移除该设置（或自行启用 skip-name-resolve），然后重启 MariaDB。', // 4ad3d8d8
        'dbr.problem.OWNER_NAME_RESOLVE.other': '正在等待您的服务商完成防猜测密码保护。您无需任何操作；您的地址会保留。', // d473b635
        'dbr.problem.NAME_ACCOUNTS.admin': '连接正在等待：暂时无法停用主机名解析，因为以下 MariaDB 账户使用主机名而不是地址，停用后将无法工作：{detail}。请将它们改为地址或将其移除，然后点击“重新应用”。', // 140c9cbb
        'dbr.problem.NAME_ACCOUNTS.other': '正在等待您的服务商完成防猜测密码保护。您无需任何操作；您的地址会保留。', // d473b635
        'dbr.nameLookupOff': '停用主机名解析', // 336bc837
        'dbr.nameLookupTitle': '正在停用 MariaDB 主机名解析', // 5b043997
        'dbr.nameLookupConfirm': '停用 MariaDB 中的主机名解析？之后 MariaDB 会按地址识别每个连接。此服务器上通过“localhost”连接的程序会继续工作；通过 127.0.0.1 或主机名连接的程序需要针对该地址的账户。您在“组件”中重启 MariaDB 后生效；停用此服务器的外部连接时会撤销此项。', // 6ba6045c
        'opstep.dbRemote.check': '正在检查地址和您的套餐', // c95a4df4
        'opstep.dbRemote.save': '正在保存地址', // 2f9abc8c
        'opstep.dbRemote.apply': '正在设置数据库服务器', // 88f97f10
        'opstep.dbRemote.firewall': '正在更新防火墙', // e1490134
    },
    dbServer: {
        'dbsv.title': '对外开放', // 9b0691ad
        'dbsv.intro': '除网站和邮件之外，哪些内容可以从互联网连接到此服务器。', // e03d34a8
        'dbsv.switch': '客户可以从外部连接自己的数据库', // 3e95f530
        'dbsv.switchHelp': '套餐允许此功能的客户可以列出自己电脑的地址；之后，其数据库只能从该地址、且只能通过加密连接访问。在列出地址之前，任何人都无法连接。', // bfbe749d
        'dbsv.listed': '目前列出了{n}个地址。', // 1104e097
        'dbsv.listedOne': '目前列出了1个地址。', // c6a37752
        'dbsv.reading': '正在读取数据库服务…', // ec8770f3
        'dbsv.unread': '刚才无法读取此服务器的数据库服务。未更改任何内容。', // 7e20da09
        'dbsv.retry': '重试', // d8b8392e
        'dbsv.engines': '各服务的状态', // 1ed7dc98
        'dbsv.noEngines': '此服务器上还没有安装数据库服务。', // 9086d570
        'dbsv.ready': '就绪', // 5fa7aac5
        'dbsv.notReady': '未就绪', // 330010f4
        'dbsv.unknown': '目前尚不清楚', // 2f19e7ba
        'dbsv.port': '端口 {port}', // 36b1e9c2
        'dbsv.encrypted': '仅限加密连接', // c4212084
        'dbsv.inForce': '{n}个列出的地址在此有效', // 68abe81d
        'dbsv.notReadyTitle': '{engine} 尚未准备好接受外部连接', // 68d4e133
        'dbsv.unknownTitle': '刚才无法读取 {engine} 的状态', // e9ee1fcd
        'dbsv.unknownWhy': '服务器没有回应关于此服务的查询。', // ec3ec4c0
        'dbsv.unknownNext': '目前无需任何操作：此页面会在半分钟内自动重新查询。', // 20c1e6ef
        'dbsv.note.f2bOn': 'Fail2ban 会封禁不断猜测密码的地址。', // 5d1d4724
        'dbsv.note.pgF2bLater': '列出第一个地址时，会为 PostgreSQL 设置 Fail2ban，作为额外保护。', // 2e3352c5
        'dbsv.note.pgFail2ban': 'PostgreSQL 没有使用 Fail2ban 的额外保护；仍会对错误密码进行延迟。', // fe4203f9
        'dbsv.note.pgFail2banMissing': '如果安装了 Fail2ban，不断猜测密码的地址也会被封禁。', // 685ac38a
        'dbsv.note.nameLookupOff': 'MariaDB 记录地址（主机名解析已停用）。', // 4c7353f1
        'dbsv.note.nameLookupPending': 'MariaDB 重启后会停用主机名解析。', // a6b4bc7a
        'dbsv.nameLookupAgreed': '您已同意在外部连接启用期间，由 CelikPanel 停用 MariaDB 的主机名解析。', // 18baab0c
        'dbsv.nameLookupWithdraw': '撤回', // 164546a9
        'dbsv.nameLookupWithdrawTitle': '正在撤回对主机名解析的同意', // a6d4b4ff
        'dbsv.firewall.title': '服务器上没有面板防火墙的规则', // 738c0eac
        'dbsv.firewall.why': '其规则表已在服务器上被移除，CelikPanel 没有将其放回。', // 2008a848
        'dbsv.firewall.next': '请在此页面顶部重新启用防火墙。“详情”会说明为何没有放回。', // a1cdb76c
        'dbsv.firewall.go': '前往防火墙', // a147c5b6
        'dbsv.timer.title': '此服务器在重启后可能停留在未完全启动的状态', // 2a4be35d
        'dbsv.timer.why': '数据库端口地址过滤的定时器（{file}）已在服务器上被 CelikPanel 之外的操作更改，并保持 systemd 的默认顺序：它在系统早期启动之后才启动，而其服务在网络之前启动。在云服务器上，这会形成启动顺序循环：下次重启时，systemd 会放弃一个启动任务，服务器可能一直停留在“正在启动”状态（此时无法运行面板更新），或者数据库端口在最初30秒内没有地址过滤。', // f78befef
        'dbsv.timer.next': '在服务器上，将以下三行添加到该文件的 [Unit] 下：DefaultDependencies=no、Conflicts=shutdown.target 和 Before=shutdown.target，使其关闭默认依赖，并且不含 After= 行（包括其附加配置文件）；然后运行 sudo systemctl daemon-reload。', // 864a668b
        'dbsv.timer.then': 'CelikPanel 保持您的文件原样。更改后一分钟内，此提示会自动消失；之后的下一次重启会正常完成。', // 6775f57f
        'dbsv.timer.uncorrected.title': '此服务器在重启后可能停留在未完全启动的状态', // 2a4be35d
        'dbsv.timer.uncorrected.why': 'CelikPanel 无法自动更正自己的数据库端口地址过滤定时器文件（{file}）：无法写入更正后的文本，或者在 Agent 发现一小时后旧文本仍在。该定时器在系统早期启动之后才启动，而其服务在网络之前启动；在云服务器上，这会形成启动顺序循环，可能使服务器在下次重启后一直停留在“正在启动”状态（此时无法运行面板更新）。', // 9f07a2fb
        'dbsv.timer.uncorrected.next': '在服务器上，从 Agent 日志中查看原因（sudo journalctl -u celikpanel-agent | grep \'database remote access\'），例如磁盘空间已满，然后消除该原因。或者将以下三行添加到该文件的 [Unit] 下：DefaultDependencies=no、Conflicts=shutdown.target 和 Before=shutdown.target；然后运行 sudo systemctl daemon-reload。', // 15d65f4d
        'dbsv.timer.uncorrected.then': 'CelikPanel 每十分钟自动重试一次。文件正确后一分钟内，此提示会消失。', // 993fc447
        'dbsv.timer.unreadable.title': '无法读取地址过滤的定时器', // 173eb16d
        'dbsv.timer.unreadable.why': 'Agent 无法读取数据库端口地址过滤的定时器文件或其某个附加配置文件（{file}），因此尚不清楚它是否会在系统启动时形成启动顺序循环：在云服务器上，下次重启后服务器可能一直停留在“正在启动”状态（此时无法运行面板更新）。', // 7554c031
        'dbsv.timer.unreadable.next': '在服务器上，从 Agent 日志中查看是哪个文件以及原因（sudo journalctl -u celikpanel-agent | grep \'database remote access\'），并使该文件重新可读。', // 4a8c12c3
        'dbsv.timer.unreadable.then': 'Agent 每分钟自动重新读取一次。文件可读后一分钟内，此提示会消失。', // 7a311080
        'dbsv.onTitle': '启用外部连接？', // 09801085
        'dbsv.onMessage': '目前还不会开放任何内容：只有为数据库列出地址之后，才能访问该数据库，且只能从该地址访问。', // 4a7bf708
        'dbsv.onKept': '在客户列出地址之前，其数据库都保持关闭。', // 256b2544
        'dbsv.offTitle': '停用外部连接？', // a123338e
        'dbsv.offMessage': '数据库服务会在下次重启时停止对外监听；在此之前，其端口保持关闭。', // 3a47da2f
        'dbsv.offLost': '客户列出的所有地址会立即失效（{n}个地址）。', // 21e0fb53
        'dbsv.offLostOne': '客户列出的1个地址会立即失效。', // 0ebb93b6
        'dbsv.offLostNone': '客户将无法再列出地址。', // fa51e18a
        'dbsv.offLostPrograms': '从这些地址连接的程序将断开。', // 42e7bc4d
        'dbsv.offKept': '地址会保留；重新启用后可继续使用。', // baef2c2e
        'dbsv.offKeptSites': '此服务器上的网站和程序仍可访问各自的数据库。', // 784ecb32
        'dbsv.save': '保存', // 1509f561
        'dbsv.progressOn': '正在启用外部连接', // b4d472a1
        'dbsv.progressOff': '正在停用外部连接', // 6f6de4e1
        'dbsv.saved': '已保存。', // fca046cc
        'dbsv.unchanged': '没有任何变化：设置原本就是如此。', // eaf8d2de
        'dbsv.unconfirmed': '设置已保存，但服务器尚未确认更改。CelikPanel 会在几分钟内重试；此页面会自动显示结果。', // 552df438
        'dbsv.starting': '面板仍在启动，因此未更改任何内容。请几秒后再次点击“保存”。', // 8c8b9bc5
        'dbsv.act.components': '打开组件', // 6e8e28b3
        'dbsv.act.apply': '重新应用', // 7cb21272
        'dbsv.act.applyTitle': '正在重新应用外部连接', // 491c8dc3
        'dbsv.nameLookup.off': '停用主机名解析', // 336bc837
        'dbsv.nameLookup.title': '正在停用 MariaDB 主机名解析', // 5b043997
        'dbsv.nameLookup.confirm': '停用 MariaDB 中的主机名解析？之后 MariaDB 会按地址识别每个连接。此服务器上通过“localhost”连接的程序会继续工作；通过 127.0.0.1 或主机名连接的程序需要针对该地址的账户。您在“组件”中重启 MariaDB 后生效；停用此服务器的外部连接时会撤销此项。', // 6ba6045c
        'opstep.dbRemoteServer.save': '正在保存设置', // 0f8b6ab8
        'opstep.dbRemoteServer.apply': '正在设置数据库服务', // 5e931a79
        'opstep.dbRemoteServer.firewall': '正在更新防火墙', // e1490134
        'dbsv.problem.NFT_MISSING.why': '未安装防火墙（nftables），因此无法将数据库端口限制为只允许列出的地址。', // 2e16c3b0
        'dbsv.problem.NFT_MISSING.next': '请在“组件”中安装防火墙。安装后，此行会自动更新。', // 33a71853
        'dbsv.problem.ENGINE_DOWN.why': '{engine} 没有响应。', // c4ab5c0c
        'dbsv.problem.ENGINE_DOWN.next': '请在“组件”中启动 {engine}。它运行后，地址会立即应用。', // 120565b2
        'dbsv.problem.OWNER_LISTEN.why': '{engine} 的网络地址是在服务器上手动设置的，因此 CelikPanel 不会改动它，也不会列出任何地址。', // f5b85050
        'dbsv.problem.OWNER_LISTEN.next': '请从 {engine} 的配置中移除该设置，重启 {engine}，然后点击“重新应用”。“详情”会指出该设置。', // bd4ce51d
        'dbsv.problem.OWNER_HBA.why': 'PostgreSQL 已通过自己的一行规则放行网络连接，因此在移除该行之前，CelikPanel 不会开放任何内容。', // 205b93cb
        'dbsv.problem.OWNER_HBA.next': '请从 pg_hba.conf 中移除该行，或将其收窄为 127.0.0.1/32，然后点击“重新应用”。“详情”会显示该行。', // c24e94fa
        'dbsv.problem.OWNER_FILE.why': 'CelikPanel 的一个文件已被手动更改，因此 CelikPanel 保持其原样。', // 5ffa2fcb
        'dbsv.problem.OWNER_FILE.next': '请将该文件恢复原状或移除，然后点击“重新应用”。“详情”会指出该文件。', // 70f600eb
        'dbsv.problem.RESTART_NEEDED.why': '{engine} 只有在重启后才会采用更改。', // 316a0c6f
        'dbsv.problem.RESTART_NEEDED.next': '请在“组件”中重启 {engine}。网站会有几秒钟无法使用数据库。', // 49829a9b
        'dbsv.problem.TLS_MISSING.why': '无法启用加密连接；没有加密连接，任何人都无法从外部连接。', // 428095bc
        'dbsv.problem.TLS_MISSING.next': '请解决“详情”中显示的原因，然后点击“重新应用”。', // fe9da281
        'dbsv.problem.ALTER_SYSTEM_OFF.why': '此服务器上的 PostgreSQL 拒绝来自 CelikPanel 的设置更改（allow_alter_system 已停用），因此无法设置其网络地址。', // d09189e9
        'dbsv.problem.ALTER_SYSTEM_OFF.next': '请在 postgresql.conf 中设置 allow_alter_system = on，然后在“组件”中重启 PostgreSQL。', // 46f2750d
        'dbsv.problem.PASSWORD_MD5.why': '有一个数据库用户的密码以旧格式保存，无法通过网络使用。', // f94ba0b8
        'dbsv.problem.PASSWORD_MD5.next': '请在“数据库”页面上为该用户设置新密码，然后点击“重新应用”。', // f2c4ac61
        'dbsv.problem.PRIVILEGED_USER.why': '有一个数据库用户拥有整个服务的权限；这类用户绝不会对外开放。', // dad59c3b
        'dbsv.problem.PRIVILEGED_USER.next': '请使用该数据库的普通用户进行外部连接。', // a2173a00
        'dbsv.problem.NO_ACCESS.why': '有一个数据库用户无权访问为其列出地址的数据库。', // 482fbb14
        'dbsv.problem.NO_ACCESS.next': '请在其域名的“数据库”部分授予该用户访问该数据库的权限，然后点击“重新应用”。', // 9a5cc2c3
        'dbsv.problem.USER_MISSING.why': '{engine} 上已不存在某个数据库用户。', // 63259caa
        'dbsv.problem.USER_MISSING.next': '请移除该地址，或重新创建该用户，然后点击“重新应用”。', // fa7cce17
        'dbsv.problem.ACCOUNT_CONFLICT.why': '{engine} 上已存在名称和地址相同的账户，且不是由 CelikPanel 创建的。', // 12e49641
        'dbsv.problem.ACCOUNT_CONFLICT.next': '请在 {engine} 上移除或重命名该账户，然后点击“重新应用”。“详情”会指出该账户。', // cd20c140
        'dbsv.problem.NO_SLOWDOWN.why': '{engine} 尚未对错误密码进行延迟或封禁；没有这项保护，对外开放的数据库就可能被人猜测密码。', // 6d471640
        'dbsv.problem.NO_SLOWDOWN.next': '请完成“详情”中指出的设置。完成后，此行会自动更新。', // 22ec1949
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.why': '此服务器上未安装用于封禁不断尝试错误密码的地址的保护程序（Fail2ban）。', // 5a16cbba
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.next': '请在“组件”中安装 Fail2ban。安装后，此行会自动变为“就绪”。', // fefb20c0
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.why': 'Fail2ban 已安装但没有运行，因此不断猜测密码的地址不会被封禁。', // 965d8bec
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.next': '请在“组件”中启动 Fail2ban。它运行后，此行会自动更新。', // 65d472b4
        'dbsv.problem.FAILED.why': '有一个步骤未完成。', // cdfb68d7
        'dbsv.problem.FAILED.next': '请解决“详情”中显示的原因，然后点击“重新应用”。', // fe9da281
        'dbsv.problem.RECORD_UNREADABLE.why': '无法读取 CelikPanel 在服务器上关于这些连接的记录。', // 1e7cfd09
        'dbsv.problem.RECORD_UNREADABLE.next': '请点击“重新应用”；CelikPanel 会重新写入该记录。', // 315e0893
        'dbsv.problem.FIREWALL_UNCHANGED.why': '无法写入数据库端口的地址过滤。', // 19b80c7f
        'dbsv.problem.FIREWALL_UNCHANGED.next': '请解决“详情”中显示的原因，然后点击“重新应用”。', // fe9da281
        'dbsv.problem.NAME_RESOLVE.why': 'MariaDB 会解析每个客户端的主机名，因此错误密码会以名称记录，Fail2ban 无法封禁该地址。', // f9e946d7
        'dbsv.problem.NAME_RESOLVE.next': '请让 CelikPanel 停用主机名解析。MariaDB 重启后生效。', // febfb6ca
        'dbsv.problem.OWNER_NAME_RESOLVE.why': '您的某项 MariaDB 设置启用了主机名解析，而 CelikPanel 不会更改您的设置。', // 413c57a1
        'dbsv.problem.OWNER_NAME_RESOLVE.next': '请移除该设置（或自行启用 skip-name-resolve），然后在“组件”中重启 MariaDB。“详情”会指出该文件。', // e27a1137
        'dbsv.problem.NAME_ACCOUNTS.why': '有些 MariaDB 账户使用主机名而不是地址，停用主机名解析后将无法工作。', // bffc3f7a
        'dbsv.problem.NAME_ACCOUNTS.next': '请将这些账户改为地址或将其移除，然后点击“重新应用”。“详情”会列出它们。', // d699147f
        'dbsv.problem.PG_FAIL2BAN.why': 'Fail2ban 的额外保护在此无法用于 PostgreSQL；仍会对错误密码进行延迟。', // f318f9b3
        'dbsv.problem.PG_FAIL2BAN.next': '无需任何操作。如需使用，请解决“详情”中显示的原因。', // 488b61ce
        'dbsv.problem.other.why': '{engine} 报告了 CelikPanel 尚不认识的情况。', // 8faf8747
        'dbsv.problem.other.next': '请阅读“详情”。解决后，此行会自动更新。', // be0524bd
        'dbacc.title': 'CelikPanel 连接此服务所用的账户', // 40afb4c1
        'dbacc.intro': 'CelikPanel 使用此账户添加和删除数据库。如果将其移除，就无法从面板添加数据库；现有的数据库和网站会继续工作。', // 50793a60
        'dbacc.recorded': '显示其密码会写入审计日志', // 4d0a9bfb
        'dbacc.port': '端口 {port}', // 36b1e9c2
        'dbacc.unread': '刚才无法读取 CelikPanel 在此服务上的账户。未更改任何内容。', // 1e356948
        'dbacc.retry': '重试', // d8b8392e
        'dbacc.show': '显示密码', // 6aeaa6a5
        'dbacc.rotate': '新密码…', // 9eed568f
        'dbacc.remove': '移除账户…', // f6c7b21a
        'dbacc.busy': '请等待账户重新读取完成。', // d24ec8a1
        'dbacc.rotateTitle': '为 CelikPanel 的账户设置新密码？', // cb609850
        'dbacc.rotateMessage': 'CelikPanel 会保存并自行使用新密码；旧密码会立即失效。如果您在其他程序中使用了它，请在那里一并更改。', // b17743c2
        'dbacc.rotateMessageOther': '之后此记录会使用 CelikPanel 自己的账户，其新密码由 CelikPanel 保存；{account} 在数据库服务器上的密码不会更改。', // 73b643c0
        'dbacc.rotateConfirm': '设置新密码', // 9230aef6
        'dbacc.rotateProgress': '正在为 CelikPanel 的账户设置新密码', // 5524b18f
        'dbacc.rotated': '账户已有新密码。', // 124f4969
        'dbacc.removeTitle': '从 {engine} 移除 CelikPanel 的账户？', // 81e58f83
        'dbacc.removeLostAdd': '从面板添加和删除数据库', // 044da76b
        'dbacc.removeLostUsers': '从面板添加和删除数据库用户以及更改其密码', // 0a6636dd
        'dbacc.removeKeptData': '现有数据库及其数据', // 237ebfed
        'dbacc.removeKeptSites': '网站继续使用各自的数据库', // 3471371e
        'dbacc.removeKeptOwn': '您自己对服务器的访问', // 7393bb99
        'dbacc.removeConfirm': '移除账户', // c14af7dc
        'dbacc.removeProgress': '正在移除 CelikPanel 的账户', // 92124a25
        'dbacc.removed': '已从 {engine} 移除 CelikPanel 的账户。', // 8c41a4f9
        'dbacc.missingTitle': 'CelikPanel 在 {engine} 上没有账户', // 5c403c38
        'dbacc.missingWhy': '在 CelikPanel 拥有账户之前，从面板添加数据库和用户会失败。', // f041ad6c
        'dbacc.missingNext': '请点击“开通 CelikPanel 账户”。CelikPanel 会为自己开通账户，不会改动您的 root 密码。', // 6ba5cfb3
        'dbacc.open': '开通 CelikPanel 账户', // 5610c3cb
        'dbacc.opening': '正在开通账户…', // ae1d0557
        'dbacc.opened': 'CelikPanel 现在在 {engine} 上有自己的账户。', // 443f0eb1
        'dbacc.passwordTitle': 'CelikPanel 用于 {engine} 的密码', // 86ac5e8e
        'dbacc.passwordRecorded': '显示此密码与更改密码一样，都会写入审计日志。关闭此窗口后，密码不会保留在此页面上。', // b1e03254
        'dbacc.copy': '复制', // e21f935f
        'dbacc.copied': '已复制', // 8d525e5f
        'dbgf.title': '按准确名称授予的数据库权限', // 4517e26c
        'dbgf.intro': '如果数据库名称包含“_”，MariaDB 会将其权限当作模式读取，因此账户也可能使用名称相似的其他数据库。CelikPanel 现在按数据库的准确名称写入每项权限，并重写之前授予的权限。', // 81d66348
        'dbgf.counts': '{narrowed}项已收窄到各自的数据库 · {left}项保持原样 · {waiting}项等待中', // 9cb04da7
        'dbgf.engine.local': '此服务器的 MariaDB', // c4a734b5
        'dbgf.engine.registered': '{name}（已登记的数据库服务器）', // 6d24d81e
        'dbgf.unverifiable': 'CelikPanel 无法验证在此服务器上授予的权限（自 {time} 起）：它用于连接的账户不能读取数据表 mysql.db，因此权限授予后不会重新读取核对。权限仍按数据库的准确名称授予。如果新数据库的名称无法以这种方式写入，会在写入任何内容之前被拒绝；如果用户被授予这类名称的现有数据库，则采用其权限一直使用的模式形式，并在下方列出该权限。要检查每项权限，请授予该账户读取 mysql.db 的权限（GRANT SELECT ON mysql.db TO 该账户）；无需其他操作。', // 7f567e6a
        'dbgf.checked': '上次检查：{time}。', // 4e22d78f
        'dbgf.unread': '无法读取已执行的操作。', // 2f64bb4a
        'dbgf.retry': '重试', // d8b8392e
        'dbgf.state.done': 'CelikPanel 在此授予的每项权限都指明了各自的数据库。', // 30afd659
        'dbgf.state.running': '正在按准确的数据库名称重写权限。', // 1dc1c05d
        'dbgf.state.running.then': '每项权限都会先获得准确形式，然后才去掉旧形式，因此没有网站会失去访问权限。', // 36c12355
        'dbgf.state.starting': '面板启动后需等待几分钟。', // 5dac4482
        'dbgf.state.starting.why': 'CelikPanel 启动后会先等待，以便更新先完成检查。', // f02ea8c5
        'dbgf.state.update_verifying': '正在等待面板更新的验证。', // f37f059d
        'dbgf.state.update_verifying.why': 'CelikPanel 的更新仍在完成检查，或正在回滚。', // 29c2f25e
        'dbgf.state.update_unknown': '正在等待：无法读取上次面板更新的记录。', // 58de4413
        'dbgf.state.update_unknown.why': 'CelikPanel 在更改数据库权限之前会读取该记录，但目前无法读取。', // 560740ea
        'dbgf.state.update_unknown.next': '如果仍是如此，请打开“设置 › 更新”，查看上次更新。', // 4d8c3b35
        'dbgf.state.server_busy': '正在等待服务器空闲。', // 3e292873
        'dbgf.state.server_busy.why': '此服务器上正在进行另一项更改：面板操作、软件包更新或 Agent 的操作。', // ac66991e
        'dbgf.state.agent_version': '正在等待面板更新完成。', // 6e2b36f7
        'dbgf.state.agent_version.why': '面板及其 Agent 的版本尚不一致。', // e3245cd1
        'dbgf.state.records_unread': '本轮尚不清楚：CelikPanel 无法读取自己的记录。', // 5c7ebe97
        'dbgf.state.records_unread.why': '更改任何权限之前，会从 CelikPanel 的记录中读取哪个用户拥有哪个数据库；目前无法读取，因此未更改任何内容。', // 818e679a
        'dbgf.state.records_unread.next': '如果仍是如此，请查看 CelikPanel 的日志，了解为何无法读取其数据库。', // d5c758da
        'dbgf.state.agent_unreachable': '正在等待 CelikPanel 的 Agent。', // cc7e4329
        'dbgf.state.agent_unreachable.why': 'Agent 没有响应。', // 7cc1f273
        'dbgf.state.agent_unreachable.next': '如果仍是如此，请在服务器上重启 Agent：sudo systemctl restart celikpanel-agent（如果您以 root 登录，请省略 sudo）。', // df61abb7
        'dbgf.state.convert_retry': '有些权限尚未能重写。', // 0be5a6f7
        'dbgf.state.convert_retry.why': '数据库服务器拒绝了某个步骤，或没有响应。每次尝试都会先重新读取服务器，并且总是先写入准确的权限，再去掉旧权限。', // 8b747f45
        'dbgf.state.convert_failed': '有些权限在三次尝试后仍无法重写。', // 8032c320
        'dbgf.state.convert_failed.next': '原因见 CelikPanel 的日志（搜索“database rights”）。您也可以用“详情”中的语句手动收窄。', // 42dd44db
        'dbgf.state.credential_refused': '数据库服务器拒绝了 CelikPanel 使用的账户。', // 94a94b1e
        'dbgf.state.credential_refused.next': '请在此页面上为 CelikPanel 的账户设置新密码：“CelikPanel 连接此服务所用的账户”›“更多”›“新密码…”。', // ee4b65b0
        'dbgf.state.credential_refused.nextRegistered': '请在此数据库服务器的记录中输入该账户的当前密码。', // f5750716
        'dbgf.state.credential_unreadable': '无法打开 CelikPanel 用于此数据库服务器的账户。', // 1bac14b5
        'dbgf.state.engine_unreachable': '数据库服务器没有响应。', // 2648b377
        'dbgf.state.engine_unreachable.next': '请检查该服务器上的 MariaDB 是否运行，以及能否从此服务器访问它。', // 7e961e6a
        'dbgf.state.no_grant_rights': 'CelikPanel 在那里使用的账户不能读取或更改权限。', // f8bfdc31
        'dbgf.state.no_grant_rights.next': '该账户必须能够读取和更改每个账户的权限：在 MariaDB 上即 ALL PRIVILEGES ON *.* WITH GRANT OPTION，与 CelikPanel 自己的账户相同。或者用下方的语句手动收窄权限。', // b358763d
        'dbgf.state.not_mariadb': '此数据库服务器不是 MariaDB（{version}），因此只列出其权限。', // 5cf18c59
        'dbgf.state.not_mariadb.next': '如果账户只应访问自己的数据库，请用“详情”中的语句手动收窄权限。', // 7e87f735
        'dbgf.then.auto': '它会自动开始；您无需任何操作。', // 4c593f2d
        'dbgf.then.hourly': '每小时重新检查一次；原因消除后会自动继续。', // 8458bbef
        'dbgf.then.retry': '会在一小时内重试；失败三次的权限会等待一天。', // d031e1b4
        'dbgf.then.day': '第三次失败后一天会重试。', // caa37018
        'dbgf.narrowed.title': '已收窄的权限（之前也能访问其他数据库）', // a1dee46f
        'dbgf.narrowed.row': '除 {database} 外，{account} 之前还能访问 {reached}；现在已不能。', // cf40679c
        'dbgf.narrowed.hint': '如果应用需要这种访问，请明确授予该权限。', // 6a17f9c3
        'dbgf.left.title': '保持原样的权限', // 1c4b9187
        'dbgf.left.why': '这些权限都以模式形式写入，因此账户也可以使用名称仅与模式相符的数据库。', // 2cb3675b
        'dbgf.left.reachesNow': '目前可访问：{list}。', // e09efee6
        'dbgf.left.reachesNone': '目前它不能访问其他数据库。', // 5171c31b
        'dbgf.left.reason.not_provable': '这些权限不是由 CelikPanel 授予的（手动创建的账户，或 CelikPanel 已不再记录的数据库），因此保持原样：', // 685360fb
        'dbgf.left.reason.owner_row': '这些权限带有转授权限的权利，或 CelikPanel 从不授予的权限，因此属于服务器所有者：', // 4c5eb3d4
        'dbgf.left.reason.not_mariadb': '这些权限位于非 MariaDB 的数据库服务器上，在那里不会自动重写权限：', // ce638c8c
        'dbgf.left.todo': '如果账户只应访问自己的数据库，请使用“详情”中的语句。有意访问多个数据库的权限请保持原样。', // 30681b6a
        'dbgf.details': '详情', // 45989de4
        'dbgf.state.record_failed': '无法记录在此数据库服务器上发现的内容。', // 63098230
        'dbgf.state.record_failed.next': '原因见 CelikPanel 的日志（搜索“database rights”）。', // c6e8ab41
        'dbgf.left.reason.database_missing': '这些权限指向 CelikPanel 仍有记录、但在此服务器上已不存在的数据库（在 CelikPanel 之外被移除），因此不会为它们授予任何权限。由您处理：在“数据库”中删除该数据库（同时会去掉这些权限），或以相同名称重新创建该数据库：', // ab5b60b6
        'dbgf.left.reason.name_too_long': '这些权限所指的数据库名称过长，无法按准确名称授予权限（每个下划线按两个字符计算；上限为 64），因此保持原样：', // b242edc8
        'dbgf.left.reachesMore': '{list}，另有{more}个', // 437eab12
        'dbgf.account.role': '角色 {name}', // 569c0d7c
        'dbgf.account.anonymous': '匿名账户 {name}', // 6d1a854c
        'dbgf.statement.narrow': '此语句按准确名称对该数据库授予相同的权限，然后去掉模式形式。', // aa5589e5
        'dbgf.statement.remove': '此语句会完全移除该权限：账户将失去此访问权限。只有在账户不应拥有它时才运行。', // 8ff190b8
        'dbgf.blocked.title': 'CelikPanel 尚未能重写的权限', // aad75935
        'dbgf.blocked.hint': '第三次失败后一天会重试；您也可以手动收窄。', // 69188045
    },
    dbToolsDoor: {
        'dbtd.opening': '正在打开 {name}…', // 596315e0
        'dbtd.oneAtATime': '一个浏览器中一次只能打开一个工具：打开 phpMyAdmin 会关闭已打开的 phpPgAdmin 窗口，反之亦然。', // 79ddb5d2
        'dbtd.where': '工具会在自己的窗口中打开，地址为 {address}。', // 221e8420
        'dbtd.import': '大文件：请使用此页面上面板自带的数据库“导入”。这些工具只接受较小的文件：phpMyAdmin 的导入页面会标明其限制，更大的文件会被拒绝，并显示相应消息。', // e7ab6bd0
        'dbtd.blocked': '浏览器不允许面板打开新窗口。请在一分钟内通过此链接打开 {name}：', // 48569c96
        'dbtd.blockedLink': '打开 {name}', // f687d181
        'dbtd.linkOld': '该链接已超过一分钟。请再次点击“打开 {name}”。', // 5187a9bd
        'dbtd.noAnswer': '面板没有响应，因此 {name} 没有打开。请检查连接，然后再次点击“打开 {name}”。', // 4417b7a2
        'dbtd.refused': '{name} 没有打开：{reason}', // f4f2de3d
        'dbtd.notInstalled': '此服务器上未安装 {name}。请由服务器管理员在“组件”中安装，然后再次点击“打开 {name}”。', // dfdfca5e
        'dbtd.removing': '正在从此服务器移除 {name}，因此它不会打开。服务器管理员可以在“组件”中重新安装它。', // ac35cdfc
        'dbtd.stateUnknown': '面板无法检查 {name} 是否已安装，因此没有打开它。请稍后再次点击“打开 {name}”。', // 7e359be4
        'dbtd.tooMany': '短时间内点击“打开”的次数过多。请等待一分钟，然后再次点击“打开 {name}”。', // 6e13e7c2
        'dbtd.starting': '面板仍在启动，因此暂时无法打开工具。请稍后再次点击“打开”。', // 8ea8aeae
        'dbtd.port.panel': '无法打开工具：它们需要端口 1924，而面板本身正在使用该端口。请更改面板端口；之后工具即可打开。', // 913c2851
        'dbtd.port.panelAction': '打开面板端口设置', // 925fe80d
        'dbtd.port.site': '无法打开工具：Node.js 网站 {site} 正在使用工具所需的端口 1924。请重新保存该网站的 Node.js 设置（它会获得一个空闲端口，其程序必须监听该端口），然后点击“重试”。', // bd34c691
        'dbtd.port.siteAction': '打开 {site}', // 5d02fd63
        'dbtd.port.other': '无法打开工具：此服务器上的另一个程序正在监听端口 1924。请由服务器所有者停止该程序或为其改用其他端口（以下命令会显示是哪个程序），然后点击“重试”。', // 1970c322
        'dbtd.port.unchecked': '无法打开工具：面板无法检查哪个网站在使用端口 1924，因此没有占用该端口。请点击“重试”：面板会重新检查。', // ebef9691
        'dbtd.port.uncheckedNotAdmin': '目前无法打开数据库工具：面板无法检查端口 1924。请稍后再次点击“打开”；如果仍是如此，请由服务器管理员点击“重试”。', // 2ad870af
        'dbtd.port.notAdmin': '目前无法在此服务器上打开数据库工具：其端口 1924 被占用。请由服务器管理员解决，然后再次点击“打开”。', // 21f5fc7c
        'dbtd.port.retry': '重试', // d8b8392e
        'dbtd.port.retrying': '正在面板中打开端口 1924…', // 93ccbfba
        'dbtd.port.stillClosed': '端口 1924 仍被占用，因此暂时无法打开工具。上面一行说明了该怎么做。', // b4d44676
        'dbtd.fw.off': 'CelikPanel 的防火墙已停用。如果此服务器上或服务商处的防火墙阻止了端口 1924，请在那里放行 TCP 1924。', // 526fef61
        'dbtd.fw.notApplied': 'CelikPanel 的防火墙没有放行端口 1924。“打开端口”会将其放行（与安装时进行的防火墙更新相同：将防火墙设置为 CelikPanel 自己的规则）。面板只会自动执行一次，时间是启动后几分钟，且仅当防火墙中没有其他内容与其自身规则不同时才会执行。', // 8a89241a
        'dbtd.fw.failed': 'CelikPanel 的防火墙无法放行端口 1924。请查看“防火墙”页面，然后点击“打开端口”。', // 6e8b14e9
        'dbtd.fw.unknown': '刚才无法读取 CelikPanel 的防火墙是否放行端口 1924；重新打开此卡片时会再次读取。', // 435a39e7
        'dbtd.fw.open': '打开端口', // a4dac639
        'dbtd.fw.opening': '正在通过防火墙放行端口 1924…', // 9e11b1ee
        'dbtd.fw.openFailed': '防火墙没有放行端口 1924：{reason}', // 3389ce83
        'dbtd.check': '从此浏览器检查端口 1924', // 281ff516
        'dbtd.checking': '正在从此浏览器检查端口 1924…', // 301e2be0
        'dbtd.check.answers': '端口 1924 对此浏览器有响应。', // 95636be5
        'dbtd.check.noAnswer': '此浏览器无法访问端口 1924，因此目前无法打开工具。检查无法区分两种原因：服务器前方的防火墙（在服务商处或您自己的网络中）关闭了该端口——请由服务器所有者在那里放行 TCP 1924；或者此浏览器尚未接受面板在此端口上的证书——请打开一次下方的工具地址，像接受面板证书那样接受该证书，然后重新检查。', // b22d670b
        'dbtd.check.opening': '面板启动几分钟后即可访问数据库工具：届时 CelikPanel 的防火墙会自动放行其端口。无需任何人处理；请几分钟后再次点击“打开”。', // e8735fff
        'dbtd.check.notLetIn': '暂时无法访问数据库工具：服务器的防火墙没有放行其端口。请由服务器管理员在“当前问题”中放行。', // 4b2b0252
        'dbtd.check.certLink': '打开 {address} 以接受其证书', // e8884118
        'dbtd.off': '只有面板本身通过 HTTPS 提供时，数据库工具才能打开，而此面板没有使用 HTTPS。请由服务器所有者在 /etc/celikpanel/panel.env 中设置 CELIKPANEL_TLS=1 并重启面板（sudo systemctl restart celikpanel-panel）；之后工具即可打开。', // 5d6c9076
        'dbtd.check.notHttps': '由于面板不是通过 HTTPS 打开的，此浏览器无法检查端口 1924，因此尚不清楚它是否有响应。', // c4e58b7c
        'dbtd.check.blocked': '此浏览器不允许页面检查端口 1924，因此尚不清楚它是否有响应。请打开一个工具：如果无法打开，请在服务商处放行 TCP 1924。', // 7d3b981a
    },
    domainOps: {
        'dhealth.title': '此域名的健康状况', // 73f88be4
        'dhealth.checking': '正在读取上次检查结果…', // 892dc501
        'dhealth.unknown': '无法读取上次检查结果，因此没有显示此域名的健康状况。这并不表示一切正常。未更改任何内容。', // dae2b303
        'dhealth.allGood': '已检查的项目均正常。', // dd8b1c79
        'dhealth.note': '来自面板的上次检查；打开此页面时不会发出任何查询。', // d5659ab7
        'dhealth.earlier': '（之前的结果，正在重新检查）', // 081bda08
        'dhealth.unknownCode': '此页面无法读取此项检查返回的结果，因此没有显示为正常。', // 66eb5344
        'dhealth.site.up': '网站有响应', // 1771f0d1
        'dhealth.site.down': '上次检查时网站没有响应：{reason}。', // d2d72d28
        'dhealth.site.checks_off': '网站检查已停用，因此尚不清楚网站是否有响应。', // be51eed4
        'dhealth.site.not_checked': '尚未检查网站。首次检查会在五分钟内运行。', // 2be484cb
        'dhealth.site.stale': '最近没有检查网站；面板的检查可能已停止。尚不清楚它现在是否有响应。', // 56ea012c
        'dhealth.site.unreadable': '无法读取上次的网站检查结果。', // bba60174
        'dhealth.reason.timeout': '10秒内没有响应', // 35c8fd40
        'dhealth.reason.refused': 'Web 服务器拒绝了连接', // ea230495
        'dhealth.reason.tls': '安全连接失败', // e73bb3df
        'dhealth.reason.closed': '连接在没有响应的情况下关闭', // b2fabd19
        'dhealth.reason.http_5xx': '网站返回了服务器错误', // 4e78314e
        'dhealth.reason.error': '请求失败', // 8b006e29
        'dhealth.certificate.valid': '证书还有{days}天有效', // ce959240
        'dhealth.certificate.none': '没有证书：访客会看到安全警告。', // e1471738
        'dhealth.certificate.expired': '证书已过期：访客会看到安全警告。', // 0e9b98c4
        'dhealth.certificate.expiring': '证书将在{days}天后到期，且尚未续期。', // a2b71397
        'dhealth.certificate.served_invalid': '网站提供的证书对其名称无效。', // fc33f7e1
        'dhealth.certificate.unreadable': '无法读取证书的到期日期。', // 87edf2c1
        'dhealth.dns.here': '域名指向此服务器', // ed215894
        'dhealth.dns.notHere': '域名尚未指向此服务器。上方的卡片说明了需要在注册商处更改什么。', // 05edf29f
        'dhealth.dns.unknown': '尚不清楚域名指向哪里。上方的卡片会进行检查。', // bfcb7f37
        'dhealth.mail.complete': '邮件发送和认证完备', // 5e195bfe
        'dhealth.mail.auth_missing': '缺少邮件认证（{items}）：来自此域名的邮件可能会进入垃圾邮件。', // 50cb6518
        'dhealth.mail.auth_spreading': '邮件认证（{items}）已发布，仍在 DNS 中生效。无需任何操作。', // 35ce23aa
        'dhealth.mail.port25_blocked': '此服务器无法对外发送邮件：出站端口 25 被封锁。', // 59646aa6
        'dhealth.mail.listed': '此服务器的地址在垃圾邮件黑名单中（{items}）：其他邮件服务器可能会拒收其邮件。', // 11225d60
        'dhealth.mail.listed_policy': '此服务器的地址在策略列表中（{items}），该列表收录不应直接发送邮件的地址。这不是垃圾邮件举报，但有些邮件服务器可能会拒收其邮件。', // 6469526b
        'dhealth.mail.ptr_missing': '此服务器的地址没有反向名称，因此其他邮件服务器可能会拒收其邮件。', // 5df126e6
        'dhealth.mail.ptr_refused': '此服务器地址 {items} 的反向名称不正确，因此 Gmail 会拒收从该地址发送的邮件。', // 5c80b568
        'dhealth.mail.host_address_missing': '邮件服务器的名称在 DNS 中没有指向其地址 {items}，因此 Gmail 会拒收从该地址发送的邮件。', // fc4635df
        'dhealth.mail.host_address_spreading': '邮件服务器地址 {items} 的 DNS 记录已发布，仍在生效。无需任何操作。', // ba71644a
        'dhealth.mail.spf_ipv6': 'SPF 记录没有允许此服务器的所有地址：来自此域名的邮件可能会进入垃圾邮件。', // 85b96a40
        'dhealth.mail.not_checked': '最近没有检查邮件。', // 7f1abd56
        'dhealth.mail.unreadable': '无法读取上次的邮件检查结果。', // c7e61447
        'dhealth.disk.within': '磁盘空间 {used}，共 {limit}', // 2da524bb
        'dhealth.disk.no_limit': '磁盘空间 {used}，无限制', // 0bb24782
        'dhealth.disk.near': '磁盘空间已使用{percent}%（{used}，共 {limit}）。', // 67be2b59
        'dhealth.disk.over': '磁盘空间已满（{used}，共 {limit}）：新的上传和手动备份会停止。', // 22e1e766
        'dhealth.disk.not_measured': '尚未测量磁盘用量。', // d1cbd14e
        'dhealth.disk.unreadable': '无法读取磁盘用量的测量结果。', // e827ed96
        'dhealth.disk.makeRoom': '删除不再需要的内容，或请联系{who}增加空间。', // dc1ca5b5
        'dhealth.disk.folder_missing_admin': '无法完整测量磁盘用量：服务器上缺少 {items} 的文件夹，因此磁盘空间限制带来的约束不会解除。请从备份中还原该文件夹，或者如果不再使用该网站，请在面板中将其删除；之后由下一次测量决定。', // c56d1cf3
        'dhealth.disk.access_too_large_admin': '{items} 的命令行访问临时文件夹中文件过多，无法计数，因此在网站所有者删除其中不需要的内容之前，上传会受到限制；之后由下一次测量决定。', // d1b53807
        'dhealth.disk.access_too_large': '{items} 的命令行访问临时文件夹中文件过多，无法计数，因此在您删除其中不需要的内容之前，上传会受到限制；之后由下一次测量决定。', // 9d316511
        'dhealth.disk.access_too_large_nolimit_admin': '磁盘用量 {used} 只统计了一部分：{items} 的命令行访问临时文件夹中文件过多，无法计数。由于没有磁盘空间限制，因此没有任何约束。', // 83b55d1e
        'dhealth.disk.folder_missing': '无法完整测量磁盘用量：服务器上缺少 {items} 的文件夹，因此磁盘空间限制带来的约束不会解除；您的服务商会解决此问题。', // 7613d68d
        'dhealth.backup.recent': '上次备份：{days}天前', // daf7fc20
        'dhealth.backup.recentToday': '上次备份：今天', // d8b6ebe4
        'dhealth.backup.recent_manual': '上次备份：{days}天前（没有自动备份）', // e204a806
        'dhealth.backup.recent_manualToday': '上次备份：今天（没有自动备份）', // 1feee163
        'dhealth.backup.schedule_failed': '上次自动备份失败。', // c6868de7
        'dhealth.backup.none': '尚未创建过备份。', // d32afb96
        'dhealth.backup.old': '上次备份是{days}天前创建的。', // c0b0a13f
        'dhealth.backup.old_no_schedule': '上次备份是{days}天前创建的，且没有设置自动备份。', // 80d47934
        'dhealth.backup.first_pending': '首次自动备份尚未运行。', // 1a0bf9b0
        'dhealth.backup.unreadable': '无法读取备份记录。', // bef190b6
        'dhealth.fix.hosting.ssl': '打开 SSL/TLS', // c2ec553f
        'dhealth.fix.advanced.logs': '打开日志', // f0ff8968
        'dhealth.fix.advanced.backups': '打开备份', // b0444890
        'dhealth.fix.mail': '打开邮件', // 1f2cf15b
        'dhealth.fix.files': '打开文件', // 6e60f9c4
        'dhealth.fix.page./monitoring': '打开监控', // 19ef7c4d
        'dhealth.fix.page./users': '更改限制', // 84b8fc66
        'dhealth.contact.administrator': '请联系管理员解决。', // 457973f1
        'dhealth.contact.provider': '请联系您的服务商解决。', // 2cc88307
        'dhealth.contact.owner': '请联系账户所有者解决。', // 84a16e12
        'dhealth.who.administrator': '管理员', // 3633d78a
        'dhealth.who.provider': '您的服务商', // 11aefcc5
        'dhealth.who.owner': '账户所有者', // 844e326e
        'activity.title': '活动', // 38da1505
        'activity.subtitle': '您账户中执行过的操作，最新的在前。', // b162cd6f
        'activity.subtitleReseller': '您的账户和您客户的账户中执行过的操作，最新的在前。', // 79d2ccd2
        'activity.subtitleTeam': '您执行过的操作，最新的在前。', // 82ed6536
        'activity.checking': '正在读取活动…', // 307d84a6
        'activity.unknown': '无法读取活动，因此没有显示。这并不表示没有执行过任何操作。未更改任何内容。', // c4e4be87
        'activity.empty': '还没有任何记录。', // b59069c7
        'activity.incomplete': '最近的一些操作仍在保存，可能暂时不会显示在这里。', // 3c28e84a
        'activity.older': '显示更早的', // ade7cb14
        'activity.olderFailed': '无法读取更早的活动。请重试。', // d1af8725
        'activity.end': '这是记录的开头。', // 6df37e89
        'activity.col.time': '时间', // cf9c7aa2
        'activity.col.who': '执行者', // c17b94b8
        'activity.col.what': '内容', // f8cf83a7
        'activity.col.ip': '来源', // 21819769
        'activity.actor.you': '您', // 08b04193
        'activity.actor.administrator': '管理员', // 4dddc394
        'activity.actor.provider': '您的服务商', // 0250475d
        'activity.actor.team_member': '{name}（团队成员）', // 4c6b88b7
        'activity.actor.system': '面板', // 5326ad99
        'activity.actor.someone': '其他人', // 3233cb04
        'activity.as': '{who}，以 {name} 身份', // b1377ae2
        'activity.generic': '在面板中的操作', // 63841eb9
        'activity.cardTitle': '活动', // 38da1505
        'activity.cardText': '查看您以及代您操作的人在您的账户中执行过的操作。', // e4000d48
        'activity.cardTextTeam': '查看您在面板中执行过的操作。', // 8fa9dd67
        'activity.cardOpen': '打开活动', // c3925bf4
        'activity.recentTitle': '近期活动', // 6cb44b56
        'activity.recentAll': '全部活动', // 29ebb2ef
    },
    mailBack: {
        'mback.open': '找回邮件…', // fbd37336
        'mback.openHint': '显示副本中有、但邮箱中已没有的邮件，并找回您选择的邮件。', // a4a61422
        'mback.title': '找回邮件', // 9501ab01
        'mback.back': '返回邮件备份', // c781c35b
        'mback.intro': '只有缺少的邮件会回到原来的文件夹。不会更改、替换或删除邮箱中的任何内容。', // 1e0d1c85
        'mback.mailbox': '邮箱', // 0a461c04
        'mback.all': '此域名的所有邮箱', // a3c338b2
        'mback.day': '副本日期', // 38220e7d
        'mback.dayMessages': '{date}（{n}封邮件）', // cbb8acdc
        'mback.dayHint': '选择邮件仍在的某一天。副本在夜间创建。', // 20f78abb
        'mback.dayAllHint': '每个邮箱使用截至该时间的最后一份副本。', // f07c8a47
        'mback.logged': '您可以看到发件人、主题和日期，但看不到正文。每次查看都会写入活动日志。', // 3fe33e5d
        'mback.look': '显示缺少的内容', // 441c2b21
        'mback.reading': '正在读取副本…', // ab9fff63
        'mback.unread': '无法读取副本。未更改任何内容。', // 9da46a69
        'mback.none': '还没有副本', // ff4f591d
        'mback.noneHint': '邮箱每晚会自动复制。上一页面的“立即备份”会立即创建副本。', // 46b6a29c
        'mback.runningNow': '正在为此域名找回邮件', // 21df747c
        'mback.showProgress': '显示进度', // c2904af5
        'mback.following': '正在读取进度…', // 68d6db97
        'mback.followUnread': '无法读取进度。服务器上的操作仍在继续。', // cf23cae6
        'mback.fetching': '正在获取副本', // 8f2a6df7
        'mback.comparing': '正在将副本与邮箱进行比较', // f28ad5cd
        'mback.comparingOf': '已检查的邮件：{done}，共 {total}', // e89b2351
        'mback.now': '当前：{address}', // e40780be
        'mback.stop': '停止', // cae7d57b
        'mback.stopFailed': '未停止。', // 9b5d2f75
        'mback.nothing': '没有缺少邮件', // 147782ba
        'mback.nothingHint': '此副本中的所有邮件目前都在邮箱中。如果没有看到某封邮件，请查看其他文件夹，例如“已删除邮件”或“垃圾邮件”，或选择其他日期。', // f7b12c42
        'mback.missing': '缺少的邮件：{n}', // 1c18c53e
        'mback.copyOf': '{date} 的副本', // c3ca403c
        'mback.partNothing': '没有缺少邮件', // 147782ba
        'mback.more': '缺少的邮件过多，一个列表容纳不下：有{n}封不在其中。请先找回列出的邮件，然后重新检查其余的。', // 153a8b50
        'mback.partUnlisted': '缺少但不在此列表中：{n}。', // 74327395
        'mback.everything': '选择所有缺少的内容', // f9e41e86
        'mback.inbox': '收件箱', // 94835ea2
        'mback.showFolder': '显示 {folder} 的邮件', // 35be4953
        'mback.chooseFolder': '选择 {folder} 的所有邮件', // a43296f1
        'mback.chooseMessage': '选择邮件“{subject}”', // 1bcdd39a
        'mback.noSubject': '（无主题）', // 14fee099
        'mback.noSender': '（无发件人）', // 553ad1e7
        'mback.same': '同一封邮件也在副本的“{folder}”中。即使两处都选择，也只会找回一次。', // e12d666a
        'mback.messagesReading': '正在读取邮件…', // 8fa2fe26
        'mback.messagesUnread': '无法读取邮件。未更改任何内容。', // 6149a4b9
        'mback.page': '第 {from} 至 {to} 封，共 {total}', // fc04cb93
        'mback.newer': '较新', // 718c4569
        'mback.older': '较早', // 03281c88
        'mback.chosen': '已选择：{n}', // cf756e95
        'mback.chooseFirst': '勾选要找回的内容。', // de9ae8bf
        'mback.put': '放回原处', // 4a0ee41d
        'mback.putFailed': '没有找回任何内容。', // 4b512f7f
        'mback.again': '选择其他副本', // cd4f03b5
        'mback.putting': '正在放回 {done}，共 {total}', // b61ac248
        'mback.puttingWait': '您可以离开此页面；操作会在服务器上继续，返回时此页面会再次显示它。', // 787f5d2f
        'mback.done': '完成：已找回{n}封邮件', // b545e750
        'mback.doneNone': '完成：没有需要找回的内容', // fb2ef3ff
        'mback.doneWhere': '邮件已在原来的文件夹中，并保留原有日期。邮件客户端下次读取邮箱时会显示它们。', // 34f7aea8
        'mback.skipped': '以下邮件因已在邮箱中或在两个文件夹中都被选择，没有再次找回：{n}。', // 3f3d986d
        'mback.ended': '已找回：{n}，共 {total}', // 20db258c
        'mback.endedThen': '已找回的内容会保留。请重新检查；只显示仍缺少的内容，不会重复找回。', // db65339e
        'mback.notReady': '无法显示邮件', // 9ac12cee
        'mback.detail': '技术细节', // d635f31f
        'mback.place': '副本所在位置', // 27a54993
        'mback.place.here': '此服务器', // 524e9b69
        'mback.placeHint': '邮箱中缺少的内容会先从远程位置获取；这可能需要一些时间。', // 154226b2
        'mback.bringing': '正在从远程位置获取副本', // f1c3d62e
        'mback.bringingOf': '已获取：{done}，共 {total}', // 9ec7e0ce
        'mback.bringingBox': '第{n}个邮箱，共{all}个', // ef9d5ef2
        'mback.why.mailbox_full_all': '缺少的内容超过了邮箱可容纳的大小。', // a30f651f
        'mback.next.mailbox_full_all': '请在“账户”选项卡中提高邮箱容量，或清理不再需要的邮件。', // dbda917d
        'mback.why.look_gone': '此列表已不再保留：如果20分钟内无人查看、您再次检查同一域名，或服务器自身的服务重启，列表就会被丢弃。', // f672c6b1
        'mback.next.look_gone': '请点击“选择其他副本”并重新检查。', // 2fe34655
        'mback.why.no_copy': '此邮箱没有该日或更早的副本。', // 2fbd4a88
        'mback.next.no_copy': '请选择更晚的日期。', // ef81a549
        'mback.why.copy_gone': '在此期间副本已被删除，因为较旧的副本会为较新的副本让出空间。', // 9023690e
        'mback.next.copy_gone': '请选择其他日期。', // 4bf8910f
        'mback.why.mailbox_full': '所选邮件需要 {needed}，而邮箱距其容量限制还剩 {room}。系统会保留一小部分空间，以便继续接收新邮件。', // 3b85855c
        'mback.next.mailbox_full': '请选择较少的邮件，在邮箱中腾出空间，或在“账户”中提高其容量。', // 66a972ca
        'mback.why.running': '已经在为此邮箱找回邮件。', // 5bebe3e3
        'mback.next.running': '请等待其完成，然后重新检查。', // fd289e37
        'mback.why.server_busy': '服务器同时处理的邮箱数量已达上限。', // a6545c89
        'mback.next.server_busy': '请几分钟后重试。如果域名很大，请一次选择一个邮箱。', // c9135dab
        'mback.why.too_often': '在过去一刻钟内，邮箱与副本的比较过于频繁。每次检查都会读取整个邮箱。', // f7c8f91c
        'mback.next.too_often': '请等待一刻钟，然后重新检查。', // b966e475
        'mback.why.mailbox_changed': '自比较之后，该邮箱已被删除，或被删除后重新创建。其早期邮件不会放入另一个邮箱。', // 50ea98e8
        'mback.next.mailbox_changed': '请重新检查：会显示邮箱当前状态对应的副本。', // 83849997
        'mback.why.stopped': '操作被人停止，或因您对同一域名进行了新的检查而停止。', // 4941c525
        'mback.next.stopped': '无需任何操作。如需继续，请重新检查。', // e99c29b8
        'mback.why.interrupted': '在此期间服务器自身的服务已重启。此处尚不清楚在那之前已找回多少邮件。', // 173aaf49
        'mback.next.interrupted': '请重新检查；只显示仍缺少的内容。', // b6285191
        'mback.why.put_failed': '邮件服务器没有接受这些邮件。', // 31d2e5a6
        'mback.next.put_failed': '请重新检查并再试一次。如果再次出现，请由管理员查看技术细节。', // f22b7d5f
        'mback.why.back_unsupported': '找回邮件需要 Dovecot 2.4，而此服务器没有该版本。每夜副本仍会照常创建。', // 42200743
        'mback.next.back_unsupported': '管理员可以手动从副本中取出邮件；方法见使用指南。', // 3b94353c
        'mback.why.store_unsupported': 'CelikPanel 不支持将邮件找回到此服务器上保存邮件的程序中。', // cd01a8d1
        'mback.next.store_unsupported': '管理员可以手动从副本中取出邮件；方法见使用指南。', // 3b94353c
        'mback.why.disk_low': '保存邮件的磁盘剩余空间将不足 2 GB。磁盘空间占满会使邮件停止工作。', // ad9a0f6d
        'mback.next.disk_low': '请由管理员释放磁盘空间；之后可以重试。', // 9719690d
        'mback.why.files_low': '保存邮件的磁盘几乎没有剩余的文件编号（inode），因此几乎无法再容纳新文件。', // ef5092c5
        'mback.next.files_low': '请由管理员删除不再需要且包含大量小文件的文件夹；之后可以重试。', // ffc97426
        'mback.why.mailbox_busy': '邮箱一直在变化，例如因为正在向其中复制邮件。', // d2199680
        'mback.next.mailbox_busy': '请在邮箱稳定后重试。', // ba18cfd3
        'mback.why.time_limit': '操作超过了允许的时间，已被结束。', // cb4c914c
        'mback.next.time_limit': '请重新检查；对于整个域名，请一次选择一个邮箱。', // 5631b319
        'mback.why.other_mailbox': '此邮箱编号下的副本属于另一个邮箱，因此没有显示。', // d782af6f
        'mback.next.other_mailbox': '请由管理员将技术细节中指出的文件夹移到其他位置。', // 209294e6
        'mback.why.folder_missing': '邮箱的文件夹不在磁盘上。', // a7666929
        'mback.next.folder_missing': '请由管理员检查该文件夹的情况。', // 7cd36050
        'mback.why.copy_failed': '无法读取副本或邮箱。', // 2bda7f23
        'mback.next.copy_failed': '请重试。如果再次出现，请由管理员查看技术细节。', // 2f8997c8
        'err.MAIL_BACK_NO_MAILBOX': '此域名已没有该邮箱。请重新打开页面。', // 96962da8
        'err.MAIL_BACK_TOO_MANY_MAILBOXES': '此域名的邮箱超过{most}个，而一次最多比较这么多。请选择一个邮箱。', // 74256dee
        'err.MAIL_BACK_MAILBOX_CHANGED': '自比较之后，邮箱 {address} 已被删除或重新创建，因此没有找回任何内容。请重新检查。', // 0cc3035a
    },
    mailConfig: {
        'mcfg.auto.title': '邮件客户端自动设置', // 3a2f285b
        'mcfg.auto.on': 'Thunderbird、Outlook 和大多数手机邮件应用可以自动设置：用户只需输入地址和密码。无法自动设置时，请使用下方的设置。', // 42817c2d
        'mcfg.auto.off': '邮件客户端暂时还不能为此域名自动设置；用户需手动输入下方的设置。', // fea8a82c
        'mcfg.auto.partial': '邮件客户端只能部分自动设置。缺少的内容：', // 37780f1e
        'mcfg.auto.unknown': '刚才无法检查邮件客户端能否自动设置。', // 72f3ecb6
        'mcfg.auto.notServed': '此服务器的 Web 服务器尚未为此域名响应 {names}。', // 23890a04
        'mcfg.auto.notSecure': '{names} 只能通过普通 HTTP 响应：网站的证书不涵盖它们，因此 Outlook 不会使用。这些名称指向此服务器后，请在 SSL/TLS 页面上重新申请证书，它们就会加入证书。', // 0a8d5418
        'mcfg.auto.secureUnknown': '刚才无法检查 {names} 是否通过 HTTPS 响应。', // 8da09283
        'mcfg.auto.recordsMissing': '此域名的区域中缺少 DNS 记录 {names}。', // eb13cbe3
        'mcfg.auto.recordDifferent': '{name} 已有另一条 DNS 记录。CelikPanel 不会替换它；要供邮件客户端使用，请在 DNS 中将其改为指向 {content} 的 {type} 记录。', // 622773b9
        'mcfg.auto.recordsElsewhere': '此域名的 DNS 在别处管理。请在那里添加以下记录：', // 014a4ad9
        'mcfg.auto.fix': '立即设置', // 1bce9df9
        'mcfg.auto.fixReadOnly': '您的服务商可以进行此设置。', // f0e63814
        'mcfg.auto.confirm': 'CelikPanel 会重新写入此域名的 Web 服务器文件，加入对邮件客户端的响应，并添加缺少的 DNS 记录（{names}）。绝不会替换现有记录。', // d1c19681
        'mcfg.auto.progress': '正在设置邮件客户端', // a6f90719
        'mcfg.auto.done': '邮件客户端现在可以为此域名自动设置。', // 4627aa94
        'mcfg.auto.doneDnsElsewhere': 'Web 服务器现已响应。请在管理此域名 DNS 的公司处添加 DNS 记录。', // 217f6d0e
        'mcfg.auto.doneDifferent': 'Web 服务器现已响应。{names} 上有其他记录，已予以保留；请在 DNS 中更改它们以完成设置。', // cbc4e82b
        'mcfg.auto.siteKept': '服务器所有者更改了该网站的 Web 服务器文件，因此 CelikPanel 保留了它，没有加入响应。未更改任何内容。请由所有者在该网站的“配置文件”页面上决定。', // f755f774
        'mcfg.auto.failed': '邮件客户端设置未完成：{reason}', // 3fb29f82
        'mcfg.auto.reason.subdomain': '邮件客户端只能为主域名自动设置；对于此子域名，请使用下方的设置。', // b1a77156
        'mcfg.auto.reason.mail_not_here': '此域名的邮件不在此服务器上，因此此服务器不会为它响应邮件客户端。', // f96477be
        'mcfg.auto.reason.name_taken': '{names} 已被此服务器上的网站或地址使用，因此 CelikPanel 不会在那里响应邮件客户端。', // f59e493a
        'mcfg.auto.reason.no_site': '此域名在此服务器上没有网站；对邮件客户端的响应位于网站的 Web 服务器文件中。请为该域名添加托管以启用它们。', // 3e8fdc28
        'mcfg.auto.reason.mail_host_unknown': '尚未设置服务器的邮件名称。管理员在“组件”中安装邮件时进行设置。', // b28de76a
        'mcfg.auto.reason.mail_host_unknownCustomer': '尚未设置服务器的邮件名称。请联系您的服务商。', // 5844600f
        'mcfg.auto.reason.suspended': '托管账户已暂停，因此其 Web 服务器不会响应其他内容。', // 2596f864
        'mcfg.auto.reason.unknown': '刚才无法读取邮件客户端能否自动设置。', // 9b7f84ea
        'opstep.mailAutoconfig.check': '正在检查该域名的邮件是否在此服务器上', // 492dab5e
        'opstep.mailAutoconfig.site': '正在写入包含响应的 Web 服务器文件', // 0d2a0fa9
        'opstep.mailAutoconfig.dns': '正在添加缺少的 DNS 记录', // e88e0164
        'mcfg.relay.title': '通过其他服务器发送（smarthost）', // 970c1f00
        'mcfg.relay.desc': '此服务器发往其他服务器的每封邮件，都会通过您选择的一个中继发出，并以其用户名和密码通过加密连接登录。面板停止时，Postfix 仍会以此方式发送。此设置适用于整个服务器；不提供仅用于单个域名的中继。', // d3c44822
        'mcfg.relay.reading': '正在读取中继设置…', // a91f7088
        'mcfg.relay.readFailed': '无法读取中继设置。', // 8936ebc9
        'mcfg.relay.state.off': '邮件直接发往其他服务器。', // 96268638
        'mcfg.relay.state.on': '发往其他服务器的邮件通过 {relay} 发出。', // a07ddffd
        'mcfg.relay.state.unknown': '刚才无法读取服务器的邮件设置；下方显示已保存的内容。', // aa89d273
        'mcfg.relay.state.noPostfix': '此服务器上未安装 Postfix，因此没有可通过中继发送的内容。', // 200c56d7
        'mcfg.relay.state.owner': '服务器所有者自行在 Postfix 中设置了中继。CelikPanel 予以保留，不做任何更改。{detail}', // 376915d3
        'mcfg.relay.state.edited': 'CelikPanel 的中继设置已在服务器上被更改。CelikPanel 予以保留，不做任何更改。{detail}', // 474d5546
        'mcfg.relay.state.partial': '之前对中继的更改中途停止。请重新保存，或停用中继，以完成更改。', // 49438062
        'mcfg.relay.state.pending': '中继已保存，但服务器尚未采用。{detail}', // 9df48908
        'mcfg.relay.state.sasl': 'Postfix 暂时无法登录其他服务器：缺少登录模块。请由管理员在服务器上运行 `sudo apt install libsasl2-modules`（Debian、Ubuntu）或 `sudo pacman -S libsasl`（Arch），然后重新保存。', // 87675e55
        'mcfg.relay.state.lost': '服务器没有响应上次保存；尚不清楚它是否已采用更改。请先重新读取状态，再重新保存。', // e42a9e4e
        'mcfg.relay.enabled': '通过此中继发送外发邮件', // 22b290ff
        'mcfg.relay.host': '中继服务器', // a9a99973
        'mcfg.relay.port': '端口', // 72e9a59f
        'mcfg.relay.port587': '587 (STARTTLS)', // 0cb7fa1d
        'mcfg.relay.port465': '465 (TLS)', // bfb4eb31
        'mcfg.relay.port2525': '2525 (STARTTLS)', // 85848a4c
        'mcfg.relay.port25': '25 (STARTTLS)', // 9197f0c9
        'mcfg.relay.username': '用户名', // b82e11da
        'mcfg.relay.password': '密码', // e7cf3ef4
        'mcfg.relay.passwordKept': '已保存。留空则保持不变。', // 6849f318
        'mcfg.relay.passwordNew': '使用新的中继或用户名时必填。密码会加密保存，之后不再显示。', // 323d2832
        'mcfg.relay.limitsNote': '外发邮件限制仍会计数：在邮箱发送时、邮件通过中继发出之前进行检查。', // d3a521dd
        'mcfg.relay.test': '测试连接', // a7d3d357
        'mcfg.relay.testing': '正在测试…', // 407b7a04
        'mcfg.relay.testHint': '尝试上方输入的值：连接中继、建立加密、登录并退出。不会保存任何内容，也不会发送邮件。', // 91b68f04
        'mcfg.relay.testOk': '已登录 {relay} 并已退出。没有发送邮件。', // 5ca50927
        'mcfg.relay.testVerified': '中继的证书对其名称有效。', // d10bad55
        'mcfg.relay.testUnverified': '无法证实中继的证书与其名称相符。连接仍是加密的，Postfix 也会以此方式使用它。', // 9e00cd2e
        'mcfg.relay.testUnsaved': '这些值尚未保存：点击“保存”以使用它们。', // 32386a70
        'mcfg.relay.fail.connect': '无法连接到 {relay}。请检查服务器名称和端口，以及此服务器能否通过该端口向外连接。', // cc19e433
        'mcfg.relay.fail.greeting': '已连接到 {relay}，但它没有以邮件服务器的方式响应。请检查端口。', // dfa9f772
        'mcfg.relay.fail.tls': '无法与 {relay} 建立加密连接。请检查端口：587 和 2525 使用 STARTTLS，465 使用 TLS。Postfix 只以加密方式向中继发送。', // 58c40a52
        'mcfg.relay.fail.auth': '已通过加密连接到达 {relay}，但登录失败：用户名或密码未被接受。', // fa8b35e9
        'mcfg.relay.testDetail': '技术细节：{detail}', // 7b0efc11
        'mcfg.relay.testUnknown': '测试没有响应，因此尚不清楚能否连接到中继。没有保存任何内容。', // e6ae9bb8
        'mcfg.relay.missing': '输入中继服务器和用户名。', // 209f80ee
        'mcfg.relay.save': '保存', // 1509f561
        'mcfg.relay.confirmOn': '发往其他服务器的每封邮件都将通过 {relay} 发出。CelikPanel 会写入 Postfix 的中继设置行和仅 root 可读的登录文件；面板停止时，Postfix 仍会使用它们。', // 4180f697
        'mcfg.relay.confirmOff': '邮件恢复为直接发往其他服务器。CelikPanel 会从服务器移除其中继设置行和登录文件，并清除已保存的密码。', // d2793f4d
        'mcfg.relay.progress': '正在保存中继', // ddb32926
        'mcfg.relay.done': '邮件现在通过 {relay} 发出。', // a1316c16
        'mcfg.relay.doneOff': '中继已停用；邮件直接发往其他服务器。', // 6dee0825
        'mcfg.relay.invalid': '请检查中继地址、端口、用户名和密码：{detail}', // 545a5532
        'mcfg.relay.passwordRequired': '请输入中继密码：没有为此中继和用户名保存密码。', // 93de3a3e
        'mcfg.relay.busy': '服务器上正在进行另一项邮件更改。未更改任何内容。请稍后重试。', // 7ae2836e
        'mcfg.relay.failed': '中继未应用：{detail}', // ba10a5f3
        'opstep.mailRelay.check': '正在检查中继设置', // f20994d0
        'opstep.mailRelay.save': '正在保存设置', // b8ed56d2
        'opstep.mailRelay.apply': '正在写入 Postfix 的中继设置并重新加载', // 63d7c73f
        'mcfg.opts.title': '其他邮件服务器设置', // ddb32f65
        'mcfg.opts.reading': '正在读取邮件服务器设置…', // 164df431
        'mcfg.opts.readFailed': '无法读取邮件服务器设置。', // 5b2cefc3
        'mcfg.opts.unknown': '刚才无法读取服务器的邮件设置；下方显示已保存的内容。', // aa89d273
        'mcfg.sub.title': '子地址（user+tag@）', // 258f0e8e
        'mcfg.sub.desc': '发往 info+shop@example.com 的邮件会投递到 info@example.com 的收件箱，因此用户可以向商家提供带标记的地址，之后查看或筛选是谁使用了它。其他内容不会更改。', // 5c8fe394
        'mcfg.sub.enabled': '将 user+tag@ 地址的邮件投递到该用户的邮箱', // f2ef2f1d
        'mcfg.sub.on': '子地址已启用：user+tag@ 会到达 user@。', // de8ad6ab
        'mcfg.sub.off': '子地址已停用：发往 user+tag@ 的邮件会作为未知地址被拒收。', // 496544ba
        'mcfg.sub.owner': '服务器所有者自行设置了 Postfix 的 recipient_delimiter。CelikPanel 予以保留，不做任何更改。{detail}', // 4151bc47
        'mcfg.sub.ownerOn': '子地址已启用，由 CelikPanel 之外设置（Debian 和 Ubuntu 默认设置）：user+tag@ 会到达 user@。CelikPanel 保留该行。{detail}', // 71d6c33d
        'mcfg.sub.edited': 'CelikPanel 的 recipient_delimiter 行已在服务器上被更改。CelikPanel 予以保留，不做任何更改。{detail}', // b296e0da
        'mcfg.sub.dovecot': 'Dovecot 不会从地址中去掉 + 部分，因此由 Dovecot 投递到 user+tag@ 的邮件会被退回。CelikPanel 绝不会更改 Dovecot 自己的设置；请由管理员在 Dovecot 中设置 recipient_delimiter = +，然后重新启用此项。{detail}', // 0ebe25e8
        'mcfg.sub.partial': '之前的更改中途停止。请重新保存以完成更改。', // 50f0de27
        'mcfg.sub.save': '保存', // 1509f561
        'mcfg.sub.confirmOn': '对于此服务器的所有域名，Postfix 会将 user+tag@ 的邮件投递到 user@（recipient_delimiter = +）。', // 036d4397
        'mcfg.sub.confirmOff': '发往 user+tag@ 的邮件将再次作为未知地址被拒收。CelikPanel 会移除其 recipient_delimiter 行。', // ec4f7749
        'mcfg.sub.progress': '正在保存子地址设置', // a74bddf7
        'mcfg.sub.doneOn': '子地址已启用。', // 42bceafe
        'mcfg.sub.doneOff': '子地址已停用。', // b5e8ba54
        'mcfg.sender.title': '允许和阻止的发件人', // f9febf3d
        'mcfg.sender.desc': '对于所有域名，此服务器都会拒收来自被阻止的地址或域名（及其子域名）的邮件。允许条目是阻止的例外，例如被阻止域名中的某个地址。对允许的发件人仍会进行垃圾邮件检查。此列表适用于整个服务器；不提供仅用于单个域名的列表。', // 3fefcec6
        'mcfg.sender.value': '地址或域名', // 73e51415
        'mcfg.sender.action': '处理方式', // 70fbb54b
        'mcfg.sender.block': '阻止', // 211d0bb8
        'mcfg.sender.allow': '允许（例外）', // adb36997
        'mcfg.sender.add': '添加', // 9fd728c6
        'mcfg.sender.remove': '移除 {value}', // 4bd5a2cd
        'mcfg.sender.empty': '没有允许或阻止的发件人。', // 247d6a38
        'mcfg.sender.blocked': '已阻止', // 18f2a094
        'mcfg.sender.allowed': '已允许', // 1bb201d1
        'mcfg.sender.on': '该列表已在服务器上生效。', // 13f14edd
        'mcfg.sender.notApplied': '列表已保存，但服务器没有采用：{detail}', // 39a7bd5d
        'mcfg.sender.edited': 'CelikPanel 的发件人映射表已在服务器上被更改。CelikPanel 予以保留，不做任何更改。{detail}', // 73c78eb0
        'mcfg.sender.owner': 'Postfix 的发件人检查采用了 CelikPanel 无法安全更改的写法。CelikPanel 予以保留，不做任何更改。{detail}', // 6a07d069
        'mcfg.sender.confirmAdd': '{value} 将添加到列表（{action}）。整个列表会写入 Postfix。', // a02d024e
        'mcfg.sender.confirmRemove': '{value} 将从列表中移除。列表为空时，CelikPanel 会移除其映射表和 Postfix 设置行。', // 82d4e7c1
        'mcfg.sender.progress': '正在保存发件人列表', // 6bc39672
        'mcfg.sender.done': '发件人列表已生效。', // 081e1f2c
        'mcfg.sender.invalid': '请检查该条目：{detail}', // f883fbe6
        'mcfg.sender.exists': '该发件人已在列表中。未更改任何内容。', // 51ed8f04
        'mcfg.sender.full': '列表已满。请先移除一些条目。', // da27397d
        'mcfg.settings.lost': '服务器没有响应；尚不清楚它是否已采用更改。请先重新读取状态，再重新保存。', // 8259213c
        'mcfg.settings.busy': '服务器上正在进行另一项邮件更改。未更改任何内容。请稍后重试。', // 7ae2836e
        'mcfg.settings.failed': '服务器没有采用更改：{detail}', // dfb0e30f
        'opstep.mailSubaddressing.check': '正在检查设置', // 4038f37f
        'opstep.mailSubaddressing.save': '正在保存设置', // 0f8b6ab8
        'opstep.mailSubaddressing.apply': '正在写入 Postfix 的设置并重新加载', // 9eb1f279
        'opstep.mailSender.check': '正在检查条目', // 804042a1
        'opstep.mailSender.save': '正在保存列表', // 615a8ade
        'opstep.mailSender.apply': '正在写入 Postfix 的发件人映射表并重新加载', // 9099a430
        'msearch.title': '搜索邮件内容', // 2ca229ff
        'msearch.desc': '邮件服务器为每封邮件的文本建立索引，因此在大型邮箱中搜索时，所有邮件客户端和网页邮箱都能立即得到结果。索引通常占用邮件文本大小约五分之一的磁盘空间；由随机词语组成的邮件可能占用其自身大小的数倍。索引不计入邮箱的容量限制，也不读取附件。如果保存邮件的磁盘接近占满（剩余 2 GB），CelikPanel 会停用搜索并保留索引文件。', // 6c6b4842
        'msearch.reading': '正在读取搜索设置…', // 091b0082
        'msearch.readFailed': '无法读取搜索设置。', // 6232c40f
        'msearch.turnOn': '启用', // 5a1f096a
        'msearch.turnOff': '停用', // 06f0e210
        'msearch.stop': '停止', // cae7d57b
        'msearch.continue': '继续', // 31fbef16
        'msearch.confirmOn': 'CelikPanel 会先以停用形式写入邮件服务器的搜索设置，如果缺少索引软件包则进行安装。安装时可能会重启邮件服务器：邮件客户端会短暂断开，然后自动重新连接。之后系统会在后台以最低优先级为邮箱中的邮件建立索引，一次一个邮箱；在此期间搜索照常工作，所有邮箱完成后，此搜索会自动启用。搜索的变化：可以找到完整的词及其开头，也能找到词的其他形式（payment 也能找到 payments）；但不能再找到词中间的片段，例如订单号的一部分。', // 9d7741ba
        'msearch.confirmOff': '搜索将重新读取邮件本身，这在大型邮箱中较慢，并且可以重新找到词中间的片段。所有邮箱的索引文件都会删除；不会改动任何邮件。软件包保持安装状态。', // c8aaee73
        'msearch.progressOn': '正在启用“搜索邮件内容”', // 9841c1f8
        'msearch.progressOff': '正在停用“搜索邮件内容”', // 3e5381fe
        'msearch.doneOn': '正在后台准备邮箱。就绪之前搜索照常工作，之后会自动启用；此页面会显示进度。', // 1c43acb1
        'msearch.doneOff': '“搜索邮件内容”已停用。正在后台删除索引文件。', // e6c0e1e4
        'msearch.state.unknown': '刚才无法读取服务器的搜索设置。显示的是 CelikPanel 保存的内容；页面会自动重新读取。无需任何操作。', // 1a24faa7
        'msearch.state.off': '“搜索邮件内容”已停用：搜索会读取邮件本身，这在大型邮箱中较慢。作为管理员，您可以点击“启用”：系统会先准备邮箱，然后自动启用。', // 017c0baf
        'msearch.state.on': '“搜索邮件内容”已启用。邮件服务器投递的邮件会在首次搜索时建立索引；每个邮箱每天以及每次复制邮件之后都会重新检查。如果搜索需要等待邮箱索引超过两分钟（例如刚完成大量复制之后），该搜索会在邮件客户端中失败，但建立索引仍会继续：无需任何操作，请稍后重试。', // 9da322bc
        'msearch.state.preparing': '正在准备：{done} / {total}个邮箱。就绪之前搜索照常工作（读取邮件本身）；所有邮箱完成后会自动启用。无需任何操作。', // 7911a385
        'msearch.state.preparingNow': '正在准备：{done} / {total}个邮箱；当前：{current}。就绪之前搜索照常工作（读取邮件本身）；所有邮箱完成后会自动启用。无需任何操作。', // 8fdd264f
        'msearch.state.looking': '“搜索邮件内容”已启用。正在为新邮件建立索引：已检查 {done} / {total}个邮箱。无需任何操作。', // 07859503
        'msearch.state.stopped': '由于点击了“停止”，准备工作正在等待：已完成 {done} / {total}个邮箱，且会保留。搜索照常工作。作为管理员，请点击“继续”从该处继续。', // e02eb18f
        'msearch.state.stoppedOn': '“搜索邮件内容”已启用；由于点击了“停止”，为新邮件建立索引正在等待（已检查 {done} / {total}个邮箱）。新邮件仍会在首次搜索时建立索引。作为管理员，请点击“继续”。', // 248d3094
        'msearch.state.disk': '保存邮件的磁盘空间即将占满（剩余 {free} GB；索引至少需要剩余 2 GB），因此“搜索邮件内容”已停用，建立索引也已停止；索引文件会保留。邮件本身不受影响：邮件照常接收和阅读，搜索会读取邮件本身。作为管理员，请释放该磁盘的空间，然后点击“继续”；它不会自动启用。', // a977277e
        'msearch.state.notManaged': '建立索引正在等待，因为邮件服务器的搜索设置已不是 CelikPanel 自己的设置（它们已在服务器上被更改或移除）。邮件照常工作。作为管理员，请先点击“停用”，再点击“启用”，使 CelikPanel 重新写入这些设置。', // a287307e
        'msearch.state.notSwitched': '所有邮箱均已准备好，但无法启用搜索：{detail} 设置保持停用，邮件照常工作。请由服务器管理员查看邮件服务器的日志；之后您可以点击“继续”重试。', // c06f3036
        'msearch.state.held': '建立索引正在等待：已完成 {done} / {total}个邮箱。{detail} 邮件照常工作。作为管理员，请点击“继续”。', // c84420de
        'msearch.state.wishOn': 'CelikPanel 中显示为已启用，但邮件服务器的设置并非如此。{detail} 邮件照常工作。作为管理员，请先点击“停用”，再点击“启用”，使 CelikPanel 重新写入这些设置。', // 5d4b6a5c
        'msearch.state.outside': '邮件服务器已按并非由 CelikPanel 写入的设置使用索引进行搜索。{detail} 邮件正常工作。如果需要 CelikPanel 的限制，请点击“启用”：CelikPanel 会在这些设置之后写入自己的设置，并先准备邮箱。', // 0b41eed6
        'msearch.state.removing': '“搜索邮件内容”已停用。正在删除索引文件：{done} / {total}个邮箱。不会改动任何邮件。无需任何操作。', // 48aedc8f
        'msearch.state.removeHeld': '删除索引文件的操作正在等待：已完成 {done} / {total}个邮箱。作为管理员，请点击“继续”。', // 182e3c0a
        'msearch.state.failed': '本轮有{failed}个邮箱无法建立索引：{detail} 其他邮箱不受影响。在启用搜索之前，这些邮箱中的搜索照常读取邮件本身；启用之后，在邮件服务器为其中某个邮箱建立索引期间，该邮箱用户的搜索可能会失败；稍后重试即可。下一次每日检查会再次尝试；如果数量没有减少，请由服务器管理员查看邮件服务器的日志。', // 429bb074
        'msearch.state.askedAgain': '服务器没有回应关于正在建立索引的邮箱的查询；一分钟后会重新查询。无需任何操作。', // 013463f0
        'msearch.hold.unchanged': '没有任何变化：在此期间状态已经改变。页面显示当前状态。', // 6efefe7b
        'msearch.hold.stopUnknown': '本轮正在等待，但服务器没有响应停止请求；CelikPanel 会在一分钟内重新发送。无需任何操作。', // ff2a3deb
        'msearch.code.noMailStore': '此服务器没有由 CelikPanel 管理的邮箱，因此没有可建立索引的内容。作为管理员，请先在“组件”中安装邮件服务器。', // c0c4337b
        'msearch.code.oldMailStore': '此服务器的邮件服务器（{store}）无法保存此索引；Dovecot 2.4 可以。搜索会读取邮件本身，这在大型邮箱中较慢；邮件正常工作。无需任何操作；在装有 Dovecot 2.4 的系统上可以使用索引。', // 937aef10
        'msearch.code.noPackage': '此系统的软件源没有提供搜索索引的软件包，因此未更改任何内容，邮件照常工作。在 Ubuntu 上，该软件包位于软件源的“universe”部分：请由服务器管理员启用该部分（sudo add-apt-repository universe）；之后您再次点击“启用”。', // 3b3dbae3
        'msearch.code.updateFirst': '搜索索引软件包的可用版本与邮件服务器的版本不同，安装它也会更改邮件服务器，因此未更改任何内容。作为管理员，请先安装服务器的待处理更新（“系统更新”），然后再次点击“启用”。', // d2eb2548
        'msearch.code.edited': '搜索设置文件已在服务器上被更改，因此 CelikPanel 予以保留，不做任何更改。{detail}', // 57ca3bd9
        'msearch.code.busy': '服务器上正在进行另一项邮件更改，因此未更改任何内容。作为管理员，请稍后再次点击该按钮。', // 56feda07
        'msearch.code.installFailed': '无法安装搜索索引的软件包，因此没有更改其他内容，邮件照常工作。作为管理员，请点击“启用”重试；如果再次失败，请在“系统更新”页面上检查软件包管理器。详情：{detail}', // 88e974c5
        'msearch.code.refused': '邮件服务器拒绝了搜索设置，因此之前的文件已恢复，邮件照常工作。请由服务器管理员检查邮件服务器的版本（较新的版本可能不认识某项设置）及其日志；之后您再次点击该按钮。详情：{detail}', // 7fdc83d4
        'msearch.code.reload': '搜索设置已写入并检查，但邮件服务器尚未采用。请由服务器管理员重新加载它并查看其日志；之后页面会自动显示结果。详情：{detail}', // 9c72ca25
        'msearch.code.storeStopped': '搜索索引的软件包已安装，但邮件服务器目前没有运行；在它运行之前，邮件不会投递到邮箱。请由服务器管理员启动它并查看其日志；之后您再次点击“启用”。详情：{detail}', // f863b3a2
        'msearch.code.storeCheckFailed': '搜索索引的软件包已安装，但邮件服务器对自身设置的检查现在失败，因此邮件服务器可能没有运行；在它运行之前，邮件不会投递到邮箱。请由服务器管理员运行邮件服务器的配置检查（sudo doveconf -n），更正它指出的内容，然后启动邮件服务器（sudo systemctl start dovecot）；之后您再次点击“启用”。详情：{detail}', // 9dbc1bef
        'msearch.code.diskLow': '保存邮件的磁盘空间即将占满（剩余 {free} GB；索引至少需要剩余 2 GB），因此未更改任何内容。邮件本身不受影响。作为管理员，请释放该磁盘的空间，然后再次点击该按钮。', // bfac52df
        'msearch.code.notManaged': '邮件服务器的搜索设置已不是 CelikPanel 自己的设置，因此没有为任何邮箱建立索引。邮件照常工作。作为管理员，请先点击“停用”，再点击“启用”，使 CelikPanel 重新写入这些设置。', // b72b5978
        'msearch.code.lost': '服务器没有响应；尚不清楚它是否已采用更改。页面会自动重新读取状态；作为管理员，请先查看状态，再重新点击。', // c1fa40d8
        'msearch.code.unreadable': '无法读取服务器的搜索设置，因此未更改任何内容。作为管理员，请稍后重试。', // 2ea04d4e
        'msearch.code.failed': '服务器没有采用更改，因此邮件照常工作。作为管理员，请再次点击该按钮；如果再次失败，请由服务器管理员查看邮件服务器的日志。详情：{detail}', // 44aa8729
        'opstep.mailSearchOn.check': '正在检查邮件服务器和可用磁盘空间', // 9430e3cd
        'opstep.mailSearchOn.settings': '正在以停用形式写入邮件服务器的搜索设置', // 53830f49
        'opstep.mailSearchOn.package': '如果缺少搜索索引的软件包，正在进行安装（邮件服务器可能会短暂重启）', // ff98f7ef
        'opstep.mailSearchOn.mailboxes': '正在开始在后台准备邮箱', // a77c4b0f
        'opstep.mailSearchOff.check': '正在检查邮件服务器', // ca0921c8
        'opstep.mailSearchOff.stop': '正在停止当前为邮箱建立索引的操作', // 7334699a
        'opstep.mailSearchOff.settings': '正在写入邮件服务器的搜索设置并重新加载', // a3d0c0bf
        'opstep.mailSearchOff.mailboxes': '正在开始在后台删除索引文件', // 9df4e7fd
    },
    mailCopy: {
        'mcopy.open': '从其他服务器复制邮件…', // 083540df
        'mcopy.openHint': '无需先创建邮箱：复制工具会创建此处没有的邮箱。', // 37b58bee
        'mcopy.title': '从其他服务器复制邮件', // fac8cbdd
        'mcopy.intro': '将您旧服务商处邮箱中的邮件复制到此处相同地址的邮箱。请在将域名的 DNS 切换到此服务器之前复制一次，并在几天之后再复制一次。', // e4f60baf
        'mcopy.step.server': '旧服务器', // 3d01d03f
        'mcopy.step.mailboxes': '邮箱', // 138bb23b
        'mcopy.host': '旧服务商的邮件服务器名称', // 8126fd18
        'mcopy.hostHint': '与旧服务商的邮件设置及其证书中的名称一致，例如 imap.example.com。使用端口 993（IMAP over TLS）。', // 9cae1bd5
        'mcopy.next': '下一步', // 1ff57a29
        'mcopy.back': '返回', // 76900f1b
        'mcopy.close': '关闭', // 7d9eb7ac
        'mcopy.address': '地址', // 56ef8f20
        'mcopy.oldPassword': '旧服务器上的密码', // 7720022d
        'mcopy.otherUser': '其他用户名', // 9c613cdb
        'mcopy.oldUser': '旧服务器上的用户名', // 40e7cbc9
        'mcopy.addMailbox': '添加邮箱', // a63ff67d
        'mcopy.newLocal': '新地址', // b71b5df4
        'mcopy.remove': '移除此行', // 2f671c84
        'mcopy.paste': '粘贴多行', // 25313c8c
        'mcopy.pasteHint': '每行一个邮箱：地址、一个空格、旧服务器上的密码。不会保留粘贴的文本。', // 77f770db
        'mcopy.pasteApply': '填入', // cd8a65c3
        'mcopy.pasteDone': '已填入{n}行。', // 0062b439
        'mcopy.pasteSkipped': '略过了{n}行：它们不是带密码的 {domain} 地址。', // 373e70b4
        'mcopy.newPassword': '此处邮箱的新密码', // 173a2c35
        'mcopy.newPasswordWhy': '旧密码不符合此服务器的密码规则，因此新邮箱使用此密码。旧密码只用于读取旧服务器。', // aa1da364
        'mcopy.check': '检查', // 9d60841e
        'mcopy.checking': '正在检查…', // ec963ffc
        'mcopy.checkFirst': '请先检查邮箱：只复制通过检查且能够容纳的邮箱。', // ca8dacb1
        'mcopy.result.ok': '已登录。旧服务器上有{folders}个文件夹、{messages}封邮件，共 {size}。', // 95858d5b
        'mcopy.result.fits': '此邮箱可以容纳（剩余 {free}）。', // 6fdb62a5
        'mcopy.result.fitsNew': '新邮箱可以容纳（{limit}）。', // 8d2308b5
        'mcopy.result.fitsNewNoLimit': '新邮箱可以容纳（无限制；服务器磁盘剩余 {free}）。', // c6274279
        'mcopy.result.diskSmall': '服务器磁盘容纳不下：需要复制 {need}，而磁盘可接收 {room}（磁盘空间占满会使所有域名的邮件停止工作，因此始终保留 2 GB 空闲）。请由服务器管理员释放磁盘空间，或减少要复制的邮箱；然后重新检查。', // bccc89b9
        'mcopy.diskSum': '这些邮箱合计超出了服务器磁盘可容纳的大小：共需复制 {need}，而磁盘可接收 {room}。请由服务器管理员释放磁盘空间，或减少要复制的邮箱（清除某些行的旧密码）。', // 7aa6b24a
        'mcopy.result.twice': '此邮箱中已有邮件。通过其他方式到达的邮件（不是由此工具复制的）无法识别，可能会重复出现。', // 464eb746
        'mcopy.result.again': '之前复制过：重新复制时，自上次复制以来在旧服务器上删除的邮件，也会在此处删除。开始之前需要您确认。', // 5a7fdda8
        'mcopy.result.tooSmall': '容纳不下：需要复制 {need}，剩余 {free}（会保留一些空间，以便继续接收新邮件）。请提高此邮箱的容量，然后重新检查。', // 1e81b280
        'mcopy.result.tooSmallNew': '容纳不下：需要将 {need} 复制到 {limit} 的邮箱。请选择更大的容量，然后重新检查。', // 14e7c00c
        'mcopy.size': '此处的最大容量', // 498a4b67
        'mcopy.willCreate': '将先在此处按所示容量创建以下邮箱：{list}。', // 3ebb15ec
        'mcopy.promise.title': '开始之前', // 74e492d5
        'mcopy.promise.old': '旧服务器上不会删除或更改任何内容：只会读取。那里的邮件甚至不会被标记为已读。', // 72de0c53
        'mcopy.promise.here': '邮箱的首次复制不会删除此处的任何内容。其中已有的邮件会保留。', // ef7f44fa
        'mcopy.promise.again': '第二次复制只复制旧服务器上的新邮件。此工具之前复制过的邮件不会再次复制。', // dd2479f4
        'mcopy.promise.update': '重新复制邮箱也会使其与旧邮箱保持一致：自上次复制以来在旧服务器上删除的邮件，也会在此处删除。直接到达此处的邮件以及您在此处的操作（阅读、归类、删除）保持不变。', // bc06a548
        'mcopy.promise.deleted': '在两次复制之间，您在此处删除的邮件通常保持已删除状态。如果此处的整个文件夹被清空，它可能会再次出现。', // f40cf483
        'mcopy.promise.password': '密码仅用于此次复制，不会保存。', // 243e65c4
        'mcopy.confirm.title': '重新复制？', // c1f9c52d
        'mcopy.confirm.list': '以下邮箱之前复制过：{list}。', // 96537d20
        'mcopy.confirm.lost': '自上次复制以来在旧服务器上删除的邮件，也会在此处删除。', // 6ebf7d97
        'mcopy.confirm.kept': '直接到达此处的邮件以及您在此处的操作（阅读、归类、删除）保持不变。旧服务器上不会更改任何内容。', // 7750fac8
        'mcopy.confirm.warn': '在最后一次复制完成之前，请勿因为已复制就清空旧邮箱：重新复制时，那些邮件也会在此处删除。', // 324ecd2d
        'mcopy.confirm.yes': '我已了解，重新复制', // b8d52376
        'mcopy.confirm.no': '取消', // 19766ed6
        'mcopy.start': '开始复制', // bf4be7a1
        'mcopy.starting': '正在启动…', // bbe5fc3b
        'mcopy.creating': '正在创建 {address}…', // 3969adfa
        'mcopy.createFailed': '无法在此处创建 {address}，因此不会复制其邮件。{reason}', // 8472c8fe
        'mcopy.startFailed': '无法开始复制。未更改任何内容。', // db9016db
        'mcopy.started': '已开始复制。您可以关闭此窗口或浏览器：复制会继续进行，此页面会显示进度。', // 4218361c
        'mcopy.line.title': '从 {host} 复制的邮件', // b4510b97
        'mcopy.line.running': '正在从 {host} 复制邮件', // dba6db2d
        'mcopy.stop': '停止', // cae7d57b
        'mcopy.stopping': '正在停止…', // bbe85741
        'mcopy.stopNothing': '没有等待或正在复制的内容，因此没有停止任何操作。', // 9a85cbe8
        'mcopy.again': '重新复制', // cff9eb84
        'mcopy.state.waiting': '正在排队（一次复制两个邮箱）。', // 76afd4ea
        'mcopy.state.copying': '正在复制：文件夹 {folder} / {folders}，目前已复制 {messages} / {total} 封邮件。', // 3eac8e16
        'mcopy.state.copyingStart': '正在复制：正在读取旧服务器…', // a709adfe
        'mcopy.state.copyingRead': '正在复制：文件夹 {folder} / {folders}，目前已复制 {messages} / {total} 封邮件，已从旧服务器读取 {read}。', // 8456cd67
        'mcopy.state.headers': '首先读取邮件的标头：大型邮箱需要较长时间，之后邮件计数才会开始。您无需任何操作。', // 32c7efc2
        'mcopy.state.done': '已于 {day} 从 {host} 复制：开始复制时旧邮箱中的全部{n}封邮件都已在此处，但在之前的复制之后于此处删除的邮件除外。如需复制此后到达那里的邮件，请稍后重新复制。', // 4713a520
        'mcopy.state.doneNothing': '已于 {day} 从 {host} 复制：旧邮箱中没有邮件。', // b197b879
        'mcopy.kind.verified_failure': '失败', // 031a8f0f
        'mcopy.kind.prerequisite': '需要先满足条件', // c5e73208
        'mcopy.kind.unknown': '结果尚不清楚', // bbedb0a3
        'mcopy.kind.stopped': '已停止', // 1a4f630a
        'mcopy.who.you': '由谁处理：您。', // 5a6b6bc5
        'mcopy.who.oldProvider': '由谁处理：您与旧服务商。', // 40014f97
        'mcopy.who.admin': '由谁处理：服务器管理员。', // 95996320
        'mcopy.code.HOST_INVALID': '这不是服务器名称。请输入旧服务商的邮件服务器名称，例如 imap.example.com。', // ba09d45b
        'mcopy.code.NAME_NOT_FOUND': 'DNS 中不存在名称 {host}。请对照旧服务商的邮件设置检查拼写，然后重新检查。', // c9c52066
        'mcopy.code.ADDRESS_NOT_ALLOWED': '{host} 指向专用地址或此服务器，因此不会连接。请使用旧服务商的公共邮件服务器名称。', // 0d77e9ab
        'mcopy.code.PORT_CLOSED': '{host} 的端口 993 没有响应。请检查名称；如果名称正确，请向旧服务商询问是否开放了 IMAP over TLS（993）。', // cbb933ed
        'mcopy.code.CERTIFICATE_MISMATCH': '{host} 上的证书属于其他名称：{names}。请改为输入其中一个名称，然后重新检查。', // 8b7891ec
        'mcopy.code.CERTIFICATE_EXPIRED': '{host} 的证书已过期。需要由旧服务商续期；在此之前无法安全地读取邮件。', // e135043e
        'mcopy.code.CERTIFICATE_NOT_TRUSTED': '{host} 的证书是自签名的，或并非由受信任的机构签发，因此无法验证连接。请向旧服务商索取具有有效证书的服务器名称。', // de9689de
        'mcopy.code.TLS_FAILED': '{host} 的端口 993 不使用 TLS。请向旧服务商索取其 IMAP over TLS 服务器名称。', // c5e3b2d9
        'mcopy.code.NOT_IMAP': '{host} 上的服务器没有以邮件（IMAP）服务器的方式响应。请检查名称。', // 4715488c
        'mcopy.code.SIGN_IN_REFUSED': '旧服务器拒绝了此用户名或密码。请重新输入密码（或在“其他用户名”中输入旧服务商使用的用户名），然后重新检查。', // 35b5402c
        'mcopy.code.SIGN_IN_UNAVAILABLE': '旧服务器刚才无法验证登录。请几分钟后重新检查。', // b11906b1
        'mcopy.code.MAILBOX_TOO_SMALL': '此邮箱即将占满，因此复制在低于容量限制时停止：邮箱占满后，发往它的新邮件会被拒收。已复制的邮件会保留。请提高其容量，然后重新复制。', // 16ad134e
        'mcopy.code.MAIL_STORE_UNSUPPORTED': '此服务器的邮件存储无法接收来自其他服务器的副本。请由服务器管理员在 Agent 日志中查看原因。', // 409cbb95
        'mcopy.code.MAILBOX_UNKNOWN': '该邮箱不在此服务器的邮件存储中。请由服务器管理员检查邮箱列表。', // 7f7a0125
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED': '旧服务器上有一个文件夹的名称无法在此次复制中保留。请点击“重新复制”，然后点击“检查”：检查会指出该文件夹。', // f8301d87
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED.folder': '旧服务器上文件夹“{folder}”的名称无法在此次复制中保留（包含控制字符，或在该服务器以“/”分隔文件夹时包含“.”）。请在旧服务器上重命名，然后重新检查。', // fa3eb0f7
        'mcopy.code.ALREADY_COPYING': '已经在复制此邮箱。请等待该次复制结束。', // 88d15549
        'mcopy.code.INTERRUPTED': '复制已中断：此服务器或其 Agent 已重启，或有一段时间无法连接。已复制的邮件会保留。请重新复制；此工具之前复制过的邮件不会再次复制。', // 68dcb449
        'mcopy.code.TIME_LIMIT': '复制已运行六小时，因此被结束。已复制的邮件会保留。请重新复制；此工具之前复制过的邮件不会再次复制。', // f19f4e94
        'mcopy.code.OLD_SERVER_LOST': '旧服务器关闭了连接。已复制的邮件会保留。请重新复制；此工具之前复制过的邮件不会再次复制。', // cfe7f309
        'mcopy.code.COMMAND_REFUSED': '复制已停止，因为有一条命令会更改旧服务器；该命令没有发送。那里没有任何更改。请重新开始；如果再次出现，请由服务器管理员报告。', // 3c5539dc
        'mcopy.code.COPY_FAILED': '复制因错误而结束。已复制的邮件会保留。请重新复制；此工具之前复制过的邮件不会再次复制。如果再次出现，请由服务器管理员在 Agent 日志中查看原因。', // 5c35d526
        'mcopy.code.STOPPED_BY_PERSON': '您已将其停止。已复制的邮件会保留。请重新复制以复制其余邮件。', // e864994d
        'mcopy.code.AGENT_UNREACHABLE': '无法查询服务器的 Agent。请一分钟后重新检查。', // a8932619
        'mcopy.code.MAILBOX_SIZE_UNREADABLE': '无法在此处读取此邮箱的大小或容量限制，因此复制没有开始或已停止（否则邮箱可能会占满）。已复制的邮件会保留。请由服务器管理员检查邮件服务器，然后重新复制。', // 14a4d9d9
        'mcopy.code.DISK_NEARLY_FULL': '此服务器的磁盘无法容纳此次复制，或即将占满：复制时始终保留 2 GB 空闲空间，使所有域名的邮件继续工作。已复制的邮件会保留。请由服务器管理员释放磁盘空间，或减少要复制的邮箱；然后重新复制。', // a9d39491
        'mcopy.code.SERVER_BUSY': '此服务器目前正在检查许多邮箱。请一分钟后重新检查。', // 1c2521ca
        'mcopy.code.OLD_CHANGED_DURING_COPY': '复制期间有邮件到达旧服务器，可能尚未在此处：请稍后重新复制，以便一并复制。', // b0b922e6
        'mcopy.code.COPY_AGAIN_NOT_CONFIRMED': '此邮箱之前复制过，而重新复制（也会在此处删除此后在旧服务器上删除的邮件）未得到确认，因此没有开始。请点击“重新复制”，检查、开始并确认。', // 6a4f9990
        'mcopy.code.MAIL_COPY_SIGN_IN_LIMIT': '过去几分钟内，旧服务器拒绝了过多的登录，因此暂时不再向它发送任何内容。请检查密码，然后在{minutes}分钟后重试。', // d32bdf07
        'mcopy.code.MAIL_COPY_CHECK_FIRST': '过去几分钟内，未经检查就向旧服务器发送了过多登录，因此此邮箱没有开始复制。请点击“重新复制”，检查后再开始。', // f01be8e3
        'mcopy.code.MAIL_COPY_ADDRESS_INVALID': '这不是此域名的有效地址。请检查 @ 之前的名称。', // 784bf8fb
        'mcopy.code.MAIL_COPY_SIZE_INVALID': '不能使用此容量。请以 GB 为单位输入套餐允许的容量，或选择“无限制”。', // b26b3607
        'mcopy.code.MAIL_COPY_SIGN_IN_INVALID': '旧服务器上的用户名或密码为空、过长，或包含无法发送的字符。请重新输入，然后重新检查。', // ce3e01ca
        'mcopy.code.MAIL_COPY_LINES_INVALID': '邮箱列表未被接受：最多200个此域名的邮箱，每个只能出现一次。请关闭此窗口，重新打开后再次检查。', // b8498b3d
        'mcopy.code.MAIL_COPY_REQUEST_INVALID': '请求未被接受。请重新加载页面，然后重试。', // 7728be89
        'mcopy.code.other': '检查因此页面无法说明的原因而失败。请重新检查；如果再次出现，请由服务器管理员在面板日志中查看原因。', // 92f9ec53
        'mcopy.problem.other': '服务器拒绝了请求。请重新加载页面，然后重试。', // c92f7576
        'mcopy.readFailed': '无法读取上次复制的信息。这并不表示没有复制过。', // 284a6eb3
    },
    mailNights: {
        'mnight.sameDisk': '这些邮件只保存在此服务器上。删除的邮件可以找回，但如果服务器的磁盘损毁，邮件和这些副本会一并丢失。', // 89fa1166
        'mnight.sameDiskServer': '尚未为整个服务器设置远程副本。除非某个域名自行将邮件发送到远程位置，否则其邮件和这些副本只在此服务器上：如果服务器的磁盘损毁，它们会一并丢失。', // 2a2b0dd9
        'mnight.intro': '每个邮箱每晚自动复制一次。保留最近{n}晚的副本；更早的会自动删除。副本不计入套餐用量。', // 27808530
        'mnight.next': '下一晚：{date}。', // 054196ae
        'mnight.runningNow': '正在创建今晚的副本。', // d8862a9d
        'mnight.reading': '正在读取邮件备份…', // abe7c918
        'mnight.unread': '无法读取邮件备份。未更改任何内容。每夜副本会自动继续。', // 98c8d43c
        'mnight.empty': '此域名还没有邮箱', // 411418ed
        'mnight.emptyHint': '在“账户”中创建的邮箱，从下一晚开始复制。', // 2efbfdf6
        'mnight.now': '立即备份', // 02a2840b
        'mnight.nowHint': '依次将此域名的每个邮箱再复制一次。在此期间邮件照常接收。', // 6b5856bb
        'mnight.queued': '邮箱正在排队；此页面会自动显示进展。', // c513063e
        'mnight.queuedSome': '已排队：{n}。以下邮箱在过去一小时内已点击过此按钮，因此略过：{just}。', // 43bf5330
        'mnight.again': '过去一小时内已对所有邮箱点击过此按钮。{date} 之后可以再次点击。', // 323d01dc
        'mnight.nowFailed': '未开始创建副本。', // 7af82e60
        'mnight.working': '正在复制：{n}个等待中或进行中。此页面会自动显示进展；您可以离开。', // b4d2cdac
        'mnight.copies': '保留的副本：{n}；最新 {newest}，最早 {oldest}', // 6fd6c92e
        'mnight.copiesOne': '保留的副本：1，创建于 {newest}', // 24b8a4f6
        'mnight.noCopies': '还没有副本', // e32f2e07
        'mnight.holds': '最新副本中的邮件：{messages}。副本自身占用 {size}。', // a765c757
        'mnight.holdsUnknown': '最新副本中的邮件：{messages}。副本占用多少空间尚不清楚。', // cc110c78
        'mnight.sizeWhy': '仍在邮箱中的邮件不会重复占用空间。已删除邮件的空间，要到含有它的最后一份副本消失后才会释放。', // 313f01c5
        'mnight.leftOut': '有{n}个条目不是此邮箱的邮件（链接或属于其他所有者的文件），不在副本中。', // 3c65cd43
        'mnight.webmailFailed': '无法为最新副本读取网页邮箱的联系人和设置；邮件已包含在内。', // 311f1276
        'mnight.state.copying': '正在复制', // d7dc6a2f
        'mnight.state.queued': '正在排队', // b18f18b6
        'mnight.state.done': '已复制', // 8d525e5f
        'mnight.state.none': '尚未复制', // 930155d9
        'mnight.state.failed': '上次复制失败', // 7ddf3cd1
        'mnight.state.prerequisite': '目前无法复制', // 268ddffa
        'mnight.state.unknown': '结果尚不清楚', // bbedb0a3
        'mnight.detail': '技术细节', // d635f31f
        'mnight.retry.at': '会在 {date} 自动重试；之前的副本会保留。', // 386b9985
        'mnight.retry.night': '会在下一晚自动重试；之前的副本会保留。', // 615e6e1d
        'mnight.paused.title': '目前无法复制任何邮箱', // 91324924
        'mnight.paused.then': '会在 {date} 自动重试。已保留的副本不变；邮件不受影响。', // 373b7650
        'mnight.paused.thenNow': '现在正在重试。已保留的副本不变；邮件不受影响。', // 2aa72ed2
        'mnight.why.disk_low': '保存邮件的磁盘剩余空间不足 2 GB。磁盘空间占满会使邮件停止工作，因此没有创建副本；较旧的副本已经删除，每个邮箱只留最新的三份。', // 02fb9f73
        'mnight.next.disk_low': '请释放磁盘空间。“维护”中的“删除后的残留”可以立即删除，“邮件备份”页面上除最新副本外的所有副本也可以。只要还有副本含有某封邮件，仅删除邮件不会释放空间。', // 1dc91333
        'mnight.why.files_low': '保存邮件的磁盘几乎没有剩余的文件编号（inode），因此几乎无法再容纳新文件。为避免邮件停止工作，没有创建副本；较旧的副本已经删除，每个邮箱只留最新的三份。', // 6cc0bb21
        'mnight.next.files_low': '请删除不再需要且包含大量小文件的文件夹，或在“邮件备份”页面上删除除最新副本外的所有副本。', // 5da2f403
        'mnight.why.other_mailbox': '此邮箱编号下的副本属于另一个邮箱，因为面板的数据已恢复到较早的状态。为避免两个邮箱的邮件混在一起，不会复制任何内容。', // 2db9395b
        'mnight.next.other_mailbox': '请由管理员将技术细节中指出的文件夹移到其他位置；之后会自动开始创建副本。', // e0d14c64
        'mnight.why.no_hard_links': '保存邮件的文件系统无法为文件提供第二个名称（硬链接），而副本需要它来避免重复占用空间。', // 362c5ef9
        'mnight.next.no_hard_links': '请将邮件文件夹放在支持硬链接的文件系统上，例如 ext4 或 XFS。', // 94a9493e
        'mnight.why.store_unsupported': '无法从此服务器上保存邮件的程序创建这些副本，或未安装邮件服务器。', // a4afa5d4
        'mnight.next.store_unsupported': '请在“组件”中安装邮件服务器，或使用您自己的工具创建副本。', // 06279c73
        'mnight.why.other_file_system': '此邮箱的文件夹与其他邮件不在同一磁盘上，因此复制其邮件必然会重复占用空间。', // 60b3d235
        'mnight.next.other_file_system': '请由管理员将该邮箱的文件夹放回邮件文件夹所在的磁盘。', // 44c85220
        'mnight.why.folder_missing': '该邮箱的文件夹不在磁盘上，尽管之前复制过。之前的副本保持原样。', // d32dcdab
        'mnight.next.folder_missing': '请由管理员检查该文件夹的情况。', // 7cd36050
        'mnight.why.unsafe_folder': '该邮箱的文件夹是链接，或不是文件夹。系统绝不会跟随链接。', // b2eb91b4
        'mnight.next.unsafe_folder': '请由管理员在其位置放置真正的文件夹。', // a9901b6f
        'mnight.why.mailbox_busy': '邮箱一直在变化，例如因为正在向其中复制邮件。', // d2199680
        'mnight.next.mailbox_busy': '无需任何操作；邮箱稳定后会进行复制。', // 4e3046b5
        'mnight.why.too_many_messages': '该邮箱中的邮件超过200万封，这是一份副本所能容纳的上限。', // 8cdd191b
        'mnight.next.too_many_messages': '请转移或删除邮箱中的旧邮件。', // 66f6bd4d
        'mnight.why.too_many_folders': '该邮箱的文件夹超过2,000个，这是一份副本所能容纳的上限。', // 9fe1e564
        'mnight.next.too_many_folders': '请删除邮箱中不再需要的文件夹。', // c53d226d
        'mnight.why.time_limit': '复制超过20分钟，已被结束。', // 020b3253
        'mnight.next.time_limit': '如果每晚都出现，请由管理员检查磁盘的繁忙程度。', // cc0db49d
        'mnight.why.busy': '当时正在复制另一个邮箱。', // cd53a1f3
        'mnight.next.busy': '无需任何操作。', // 9a25ed07
        'mnight.why.unanswered': '没有收到服务器自身服务的响应，因此尚不清楚是否已创建副本。', // 6a5c62b7
        'mnight.next.unanswered': '无需任何操作；下次尝试会检查现有内容。', // 1c83adec
        'mnight.why.copy_failed': '无法创建副本。', // 65f79259
        'mnight.next.copy_failed': '如果每晚都失败，请由管理员查看技术细节。', // 251c94bb
        'mnight.why.invalid': '邮件服务器不为该邮箱的地址保存邮件。', // db7eacf4
        'mnight.next.invalid': '请由管理员查看技术细节。', // 79dad04a
        'mnight.thin.button': '删除除最新副本外的所有副本…', // 6a155a3e
        'mnight.thin.title': '删除除最新副本外的所有副本？', // 37d0f877
        'mnight.thin.message': '每个邮箱只保留最新的副本。此操作无法撤销。不会改动邮箱中的邮件；磁盘有空间后会继续创建副本。', // cfec0fe6
        'mnight.thin.lost': '较旧的副本：{n}，以及只存在于其中的所有邮件', // c99804c3
        'mnight.thin.size': '所有副本自身共占用磁盘空间 {size}', // 38fab7c8
        'mnight.thin.sizeAtLeast': '所有副本自身共占用磁盘空间至少 {size}', // 063a59eb
        'mnight.thin.confirm': '删除较旧的副本', // 2a207692
        'mnight.thin.progress': '正在删除较旧的副本', // 5c05e8da
        'mnight.thin.step': '已删除的副本：{n}', // c7ad8b7b
        'mnight.thin.done': '已删除的较旧副本：{n}', // e78f700c
        'mnight.thin.unfinished': '已删除的副本：{n}。有{failed}个邮箱未能全部删除；请再次点击该按钮。如果再次出现，原因见服务器自身的日志。', // 7aae8c90
        'mnight.thin.running': '正在删除较旧的副本；目前已删除{n}份。此页面会自动显示进展。', // 7f212f93
        'mnight.thin.failed': '没有删除任何副本。', // 8940ab02
        'mnight.keep.title': '保留的夜数', // 5f87be1f
        'mnight.keep.label': '每个邮箱保留的夜数', // 619158da
        'mnight.keep.hint': '{min} 至 {max}。如果改为较小的数字，会在下次复制邮箱时删除其较旧的副本。', // 2d4d5971
        'mnight.keep.invalid': '输入 {min} 至 {max} 之间的数字。', // 73194fd4
        'mnight.keep.failed': '数字未保存。', // 648c4788
        'mnight.server.title': '此服务器', // 524e9b69
        'mnight.server.none': '此服务器上还没有邮箱。新邮箱从下一晚开始复制。', // a45b9ee4
        'mnight.server.copied': '有副本的邮箱：{copied} / {mailboxes}', // 4fb86f85
        'mnight.server.size': '副本：{copies}；自身占用磁盘空间 {size}', // 7b464baf
        'mnight.server.sizeAtLeast': '副本：{copies}；自身占用磁盘空间至少 {size}', // 2164ad0a
        'mnight.server.last': '上一晚的复制结束于 {date}。', // 72beefff
        'mnight.server.never': '还没有完成过任何一晚的复制。', // bbe294ae
        'mnight.server.progress': '今晚：已完成 {done} / {mailboxes}', // 0adef70d
        'mnight.server.current': '当前：{address}', // e40780be
        'mnight.server.deleted': '已删除的邮箱和域名的副本列在“维护”的“删除后的残留”中，并随之一起删除。', // 885b8aa3
        'mnight.problems.title': '没有新副本的邮箱', // 5ef99e6d
        'mnight.problems.none': '上次尝试已为所有到期的邮箱创建副本。', // b1d97928
        'mnight.problems.more': '只显示前{n}个。', // 07fa2df9
        'mnight.problems.newest': '最新副本：{date}', // 53dafb11
        'mnight.problems.open': '打开域名', // 840b4fd9
        'err.MAIL_NIGHT_NO_MAILBOX': '此域名没有可复制的邮箱。请先在“账户”中创建一个。', // e4426f7f
        'err.MAIL_NIGHT_JUST_COPIED': '过去一小时内已对此域名的所有邮箱点击过此按钮。表格显示每个邮箱的结果，页面显示何时可以再次点击。', // 30d7f1da
        'err.MAIL_NIGHT_DISK_HAS_ROOM': '磁盘又有了空间，因此没有删除任何副本。', // 200b69c1
        'err.MAIL_NIGHT_NIGHTS_INVALID': '数字未保存：请输入 {min} 至 {max} 之间的数字。', // 402701b9
    },
    mailOutgoing: {
        'mout.title': '外发邮件限制', // 7952ec1c
        'mout.desc': '每个邮箱、域名和托管账户每小时可以发送给多少收件人。这样，一个邮箱的密码被盗，也不会使此服务器因此被列入垃圾邮件黑名单而影响所有客户。如果限流程序停止，邮件会继续收发。', // 5d4b8c7a
        'mout.enabled': '限制外发邮件', // d9eaaadc
        'mout.mailbox': '每个邮箱', // e3bcf7a3
        'mout.domain': '每个域名', // 9f5ae34c
        'mout.subscription': '每个托管账户', // f2a2f73d
        'mout.perHour': '每小时收件人数', // 8cde1763
        'mout.zeroHint': '发给40人的邮件按40计算。0 表示该级别没有限制。', // 8adb58a6
        'mout.newMailbox': '新邮箱的最初几小时', // c0b36ccf
        'mout.newHours': '最初小时数', // a94d6b7f
        'mout.spike': '停止突然发送远多于平常的邮箱', // 8b65df12
        'mout.spikeFactor': '达到其平常每小时数量的倍数', // d2873350
        'mout.spikeMinimum': '且至少（一小时内的收件人数）', // ac90a500
        'mout.refusalPause': '或一小时内因超限被拒绝达到此次数（0 = 从不）', // c57d2e59
        'mout.spikeHint': '被停止的邮箱仍可接收邮件。只有更改密码后才能重新发送。系统会立即通知其所有者、服务商和您。', // 4fb0414a
        'mout.save': '保存', // 1509f561
        'mout.confirmOn': '限制会写入限流程序（postfwd）并在服务器上测试；之后，对于从邮箱发送的每封邮件（端口 587 和 465），Postfix 都会向它查询。如果限流程序停止，邮件会继续收发。', // 3c52c2fe
        'mout.confirmOff': 'Postfix 不再查询限流程序，因此外发邮件不再受限制。postfwd 及其规则保持安装状态；如果不再需要，请从“组件”中移除。', // b0b0161e
        'mout.progressTitle': '正在保存外发邮件限制', // 5dd91493
        'mout.done': '已保存并生效。', // 4148d5e6
        'mout.savedOff': '已保存。外发邮件不受限制。', // 2cfe0c0c
        'mout.counters': '规则更改时计数会保留；postfwd 重启后，该小时从零开始计算。', // 59ecb092
        'mout.ubuntu': '在 Ubuntu 上，postfwd 来自 universe 软件源；没有 Ubuntu Pro 时，Canonical 对该软件源不提供安全承诺。', // c38ac117
        'mout.state.on': '已生效。服务器计入了一封测试邮件并拒绝了下一封，说明限制有效。', // 930db24d
        'mout.state.off': '推荐：启用外发邮件限制，这样，一个邮箱的密码被盗也不会使此服务器被列入垃圾邮件黑名单。在您启用之前，邮件照原样发送。', // 4d01719f
        'mout.state.notInstalled': '未安装限流程序（postfwd），因此目前没有任何限制。邮件照常收发。', // 14b419a3
        'mout.state.install': '安装限流程序', // c5ad12f4
        'mout.state.applying': '限流程序已安装；服务器正在采用这些限制。完成后，此行会自动变化。', // d5d66cf2
        'mout.state.owner': '{path} 已在服务器上被更改，因此 CelikPanel 予以保留，不写入限制。要使用 CelikPanel 的限制，请将您自己的规则移到别处，删除该文件，然后重新保存。', // 258605bd
        'mout.state.ownerWiring': 'Postfix 已有在服务器上设置的、用于发信的邮件结束检查。CelikPanel 予以保留，不在那里添加限制。', // d2e14d30
        'mout.state.failed': '服务器没有采用限制：{detail} 邮件在没有限制的情况下继续收发。请解决原因后重新保存；系统也会在30分钟内重试。', // 8f3351e7
        'mout.state.busy': '当时正在进行另一项邮件更改。系统会在五分钟内重试；您无需任何操作。', // 8ee3bd1d
        'mout.state.noSending': '此服务器尚未设置邮件发送（端口 587 和 465）。请先设置邮件服务器；之后即可应用限制。', // 83127991
        'mout.state.noPostfix': '未安装邮件服务器（Postfix），因此没有可限制的外发邮件。', // 4eb7e297
        'mout.state.unknown': '刚才无法查询服务器。设置已保留，会在五分钟内重新检查。', // 7759e57c
        'mout.state.pending': '已保存。服务器会在几分钟内采用这些限制。', // c6e07daf
        'opstep.mailOutgoing.save': '正在保存设置', // b8ed56d2
        'opstep.mailOutgoing.apply': '正在写入限流程序的规则并在服务器上测试', // 92bc5a5a
        'mout.paused.title': '因安全原因已停止', // 1a23ee45
        'mout.paused.reason.spike': '发送量远超其平常每小时的数量', // 35d62a77
        'mout.paused.reason.refusals': '因每小时限制而被拒绝的邮件过多', // fba045e7
        'mout.paused.reason.manual': '手动停止', // 8bb5a8eb
        'mout.paused.next': '下一步：更改邮箱密码。发信会在一分钟内重新开放。', // 756776ae
        'mout.paused.nextManual': '手动停止：更改密码不会使其重新开放；由停止它的人重新开放。', // 77f965e9
        'mout.paused.open': '打开邮箱', // 95f1aba8
        'mout.report.title': '谁发送了邮件', // 15a853de
        'mout.report.days1': '最近24小时', // 5c37cf8f
        'mout.report.days7': '最近7天', // 0603deca
        'mout.report.days30': '最近30天', // f8f03fb4
        'mout.report.mailbox': '邮箱', // 0a461c04
        'mout.report.recipients': '收件人', // 1e8568a8
        'mout.report.messages': '邮件', // 04d7b483
        'mout.report.limit': '因限制被拒绝', // b0196973
        'mout.report.paused': '停止期间被拒绝', // 11678847
        'mout.report.mismatch': '发件人不符', // a5f1e62b
        'mout.report.empty': '在此期间没有从邮箱发送邮件。', // fd92ddb6
        'mout.report.mismatchHint': '发件人不符：邮件的发件人地址不是已登录的邮箱，因此被 Postfix 拒绝。自设置邮件发送以来，此检查一直启用。', // 8c704532
        'mout.report.reading': '正在读取谁发送了邮件…', // 4d7c85ab
        'mout.report.failed': '无法读取谁发送了邮件。', // 13792d6a
        'mout.plans.title': '托管套餐的邮件限制', // 9da759d8
        'mout.plans.desc': '留空表示使用服务器的值。邮箱的值是客户可为单个邮箱选择的最大值（0 = 任意值，包括无限制）。最大邮箱是客户可为单个邮箱设置的容量限制。', // c8bf1297
        'mout.plans.plan': '套餐', // fa8ed0bd
        'mout.plans.size': '最大邮箱（GB）', // 177f33db
        'mout.plans.none': '还没有托管套餐。', // f06d8b63
        'mout.plans.saved': '套餐 {name} 已保存。', // 915abe6d
        'mout.reading': '正在读取外发邮件限制…', // 12b15d76
        'mout.failed': '无法读取外发邮件限制。', // 96055a14
        'mout.dom.offAdmin': '此服务器上的发信限制已停用。', // e757acc3
        'mout.dom.notEnforcedAdmin': '发信限制目前没有在此服务器上生效。“邮件服务器设置”会说明原因以及该怎么做。', // 96302a1f
        'mout.dom.pending': '正在此服务器上设置发信限制；会在几分钟内应用。', // 72fd05f4
        'mout.dom.openSettings': '打开邮件服务器设置', // bb8e7424
        'mout.dom.mode.default': '默认（每小时{n}）', // 6e4cebcb
        'mout.dom.mode.defaultNone': '默认（无限制）', // ead9afce
        'mout.dom.mode.custom': '自定义', // 494ca78f
        'mout.dom.mode.unlimited': '无限制', // f7fcff0d
        'mout.dom.ceiling': '此托管套餐允许每个邮箱每小时最多{n}。', // b681663b
        'mout.dom.paused': '因安全原因已停止发信（{reason}）。仍可接收邮件。更改密码后可重新发送。', // 4e178490
        'mout.dom.pausedManual.manager': '管理员或代理商已手动停止发信。仍可接收邮件。更改密码不会使其重新开放；由停止它的人重新开放。', // fc4a250b
        'mout.dom.pausedManual.customer': '您的服务商已手动停止发信。仍可接收邮件。更改密码不会使其重新开放；请联系您的服务商重新开放。', // a5fc17c0
        'mout.dom.changePassword': '更改密码', // 3f9c991f
        'mout.dom.saved': '已保存并生效。', // 4148d5e6
        'mout.dom.savedPending': '已保存。服务器会在几分钟内采用。', // 9d00675c
        'mout.dom.invalid': '每小时限制必须是 1 至 {max} 之间的整数。', // cc05fbc9
        'mout.row.limit': '每小时最多{n}位收件人', // 2e845ba4
        'mout.row.none': '无发信限制', // d7628ec7
        'mout.row.new': '新邮箱：{time} 之前每小时最多{n}位收件人', // e00ad774
        'mout.row.hour': '本小时{n}', // 09b359c3
        'mout.row.refused': '最近7天被拒绝{n}', // e987b149
        'mout.near.domain': '此域名本小时已发送给 {used} / {limit} 位收件人。', // 72b81c21
        'mout.near.domainFull': '此域名已达到本小时{limit}位收件人的限制；在本小时结束之前，其邮件会被拒绝。', // f0735cdc
        'mout.near.account': '该托管账户本小时已发送给 {used} / {limit} 位收件人。', // 17c4e1c9
        'mout.near.accountFull': '该托管账户已达到本小时{limit}位收件人的限制；在本小时结束之前，其邮件会被拒绝。', // 376843c5
        'mout.near.domainRefused': '最近7天因域名的每小时限制被拒绝：{n}。', // 67d5db68
        'mout.near.accountRefused': '最近7天因托管账户的每小时限制被拒绝：{n}。', // 19b830ca
        'mout.near.next': '请等待本小时结束；如果需要更高的限制，请联系您的服务商。', // 073e74c2
        'mout.near.nextAdmin': '请等待本小时结束，或提高套餐的每小时限制。', // 8730fe68
        'mout.near.openPlans': '打开套餐的邮件限制', // 56ee8552
        'mout.dlg.title': '发信限制', // 68d8bcc1
        'mout.dlg.label': '每小时限制', // 03150596
        'mout.dlg.now': '当前：{line}。', // 434004c0
        'mout.dlg.gone': '此邮箱已不在列表中，因此无法在此更改其限制。', // 1b3eb90a
        'mdl.title': '邮件是否送达？', // e2ec42a0
        'mdl.desc': '此域名的邮件在最近7天的情况，读取自邮件服务器自身的日志。输入一个地址（您的或对方的），或留空以查看最新邮件。', // 57665b9d
        'mdl.placeholder': 'name@example.com', // 7b17fb0b
        'mdl.search': '查询', // 504101bc
        'mdl.reading': '正在读取邮件日志…', // 9ffc67e5
        'mdl.failed': '无法读取邮件日志。', // 30ddf7b9
        'mdl.none': '最近{days}天内没有匹配的、由此域名发出或发往此域名的邮件。', // 87285cbd
        'mdl.toMailbox': '到邮箱', // 804384dd
        'mdl.status.sent': '已投递', // 90611565
        'mdl.status.deferred': '等待中：接收服务器尚未接受；邮件服务器会自动重试', // d09733f9
        'mdl.status.bounced': '未投递：接收服务器拒绝了邮件；已通知发件人', // b8810fc9
        'mdl.status.expired': '未投递：多日无法连接到接收服务器；已通知发件人', // 5dd12d93
        'mdl.status.refused': '在接受之前被拒绝（发件人的服务器已收到原因）', // 95deb13c
        'mdl.status.dropped': '已丢弃：邮件过滤器阻止了它（在此服务器上产生的带病毒邮件会如此处理）；没有投递给任何人，也没有发送通知', // 45d773de
        'mdl.status.queued': '已接受，尚无结果', // c32660d4
    },
    mailRemote: {
        'mrem.note.reading': '正在读取邮件是否也保存在此服务器之外…', // 0d440ed0
        'mrem.note.unread': '无法读取邮件是否也保存在此服务器之外。未更改任何内容。', // 5aec16a0
        'mrem.note.add': '添加远程位置…', // 70bb1e33
        'mrem.note.open': '远程副本…', // 40257e0d
        'mrem.note.current': '邮件的副本也保存在此服务器之外，位于 {place}：其中 {current} / {covered}个邮箱的副本是最新的。', // 3cc0d0d8
        'mrem.note.none': '新邮箱也会复制到此服务器之外的 {place}。', // c2a316b5
        'mrem.note.waiting': '正在将邮件复制到 {place}。那里的副本已是最新：{current} / {covered}个邮箱。首次复制会发送全部内容，可能需要较长时间。', // d710932c
        'mrem.note.late': '{covered}个邮箱中有{late}个已有两天或更久没有副本到达 {place}。此服务器上的每夜副本照常创建。', // fb8c327a
        'mrem.note.problem': '有些邮箱目前无法复制到 {place}。那里的副本已是最新：{current} / {covered}。', // 31c98544
        'mrem.note.kept': '邮件的副本也保存在此服务器之外，位于 {place}：其中 {current} / {covered}个邮箱的副本是最新的。其中有些邮箱的旧副本没有得到清理；原因见“远程副本”。', // 549258d0
        'mrem.note.earlier': '邮件没有复制到此服务器之外：之前是发送到原所有者的位置，而此域名可能已不能再使用它。请在“远程副本”中选择其他位置。', // 1ec0d258
        'mrem.earlier': '原所有者的一个位置', // 3d575e04
        'mrem.ask.title': '是否也将邮件发送到“{place}”？', // 7ccb88b4
        'mrem.ask.why': '网站备份已发送到那里，但邮件没有。邮件共 {size}，分布在{n}个邮箱中。', // 787e18bf
        'mrem.ask.whyUnknown': '网站备份已发送到那里，但邮件没有。邮件分布在{n}个邮箱中；其大小目前尚不清楚。', // 10e2da27
        'mrem.ask.then': '在您启用之前，不会发送任何内容。', // 3f4e5ed3
        'mrem.ask.yes': '查看并启用…', // 3d0cddbe
        'mrem.ask.no': '否，仅保留在此服务器', // 2129d42a
        'mrem.ask.noDone': '邮件只保留在此服务器上。您可以随时启用远程副本。', // c2b18fbf
        'mrem.title': '邮件的远程副本', // 0dde115f
        'mrem.back': '返回邮件备份', // c781c35b
        'mrem.intro': '每天一次，在夜间之后，每个邮箱的最新副本会加密并发送到此服务器之外的位置。只发送新增内容。', // 6907da42
        'mrem.engine': '此操作由程序 {program} 完成。启用远程副本时，会从此系统自己的软件包中安装它。', // 25ea758e
        'mrem.engineReady': '此操作由程序 {program} {version} 完成，它从此系统自己的软件包中安装。', // f8c97a87
        'mrem.reading': '正在读取远程副本…', // 68c47875
        'mrem.unread': '无法读取远程副本。未更改任何内容。发送会自动继续。', // 3442d35f
        'mrem.engine.installing': '正在安装用于发送副本的程序', // c4b33182
        'mrem.engine.installingThen': '之后会立即发送首批副本。此页面会自动显示进展；您可以离开。', // a91058d7
        'mrem.engine.unsupported': '此系统无法将邮件副本发送到远程位置', // 60b0cba2
        'mrem.engine.missing': '没有邮件发送到远程位置', // debdf826
        'mrem.engine.then': '此服务器上的每夜副本和邮件本身不受影响。', // 092d2e63
        'mrem.engine.again': '重新安装', // 64b00681
        'mrem.engine.againFailed': '未开始安装。', // f2f08e7d
        'mrem.detail': '技术细节', // d635f31f
        'mrem.where': '邮件发送到哪里', // 51c9b096
        'mrem.every': '管理员将所有域名的邮件发送到“{place}”，包括此域名。那里保留{daily}份每日副本和{weekly}份每周副本。', // 6de76239
        'mrem.held': '管理员为此域名的邮件选择了“{place}”。只有管理员可以更改。', // 898f83a3
        'mrem.on': '将此域名邮件的副本发送到远程位置', // ba43c7e3
        'mrem.onToo': '同时将副本发送到在此选择的位置', // 1ce22968
        'mrem.onServer': '将所有域名邮件的副本发送到远程位置', // 65a6308e
        'mrem.place': '远程位置', // 25ecfa63
        'mrem.keepHint': '只有在较新的副本到达并确认副本完好之后，才会删除那里较旧的副本。', // dd25e3cb
        'mrem.keepLarger': '管理员也将这些邮件发送到同一位置：每种副本按较大的数量保留。', // 52a13bad
        'mrem.placeChanged': '已发送到“{place}”的内容会保留在那里，并列在下方。', // be75010b
        'mrem.saveFailed': '远程副本未更改。', // 512f047a
        'mrem.noPlace': '还没有可选择的远程位置', // b587a37a
        'mrem.noPlace.admin': '请在“设置”的“远程备份”中添加此服务器之外的存储：S3 存储或 SFTP 服务器。然后返回这里。', // e464f8a0
        'mrem.noPlace.own': '请在“我的账户”中添加您自己的位置，或请您的服务商提供一个。然后返回这里。', // f341598d
        'mrem.pass.title': '“{place}”的密码短语', // a2431b6f
        'mrem.pass.why': '副本在发送之前会用此密码短语加密。没有它，任何人都无法打开副本，我们也不能。', // 584f9a96
        'mrem.pass.keep': '请将它记录在此服务器之外。如果此服务器丢失，您需要用它打开副本。', // f483b905
        'mrem.pass.other': '它由添加此位置的人保管：服务器管理员或您的服务商。请其在此服务器之外也保存一份。', // 57bf31a5
        'mrem.pass.show': '显示密码短语…', // 83089305
        'mrem.pass.ask': '输入您账户的密码。显示密码短语的操作会写入活动日志。', // 1bed23b3
        'mrem.pass.password': '您的密码', // bbda702b
        'mrem.pass.code': '身份验证器应用中的代码', // a7aa567d
        'mrem.pass.confirm': '显示', // 0df6f1ca
        'mrem.pass.failed': '未显示密码短语。', // 408f9279
        'mrem.pass.copied': '已复制', // 8d525e5f
        'mrem.pass.copyFailed': '未能复制：请选中密码短语并手动复制。', // f243b27c
        'mrem.pass.close': '关闭', // 7d9eb7ac
        'mrem.boxes': '邮箱', // b23105d5
        'mrem.boxesServer': '需要处理的邮箱', // 4994985c
        'mrem.boxesNone': '没有需要处理的邮箱。', // b54019a7
        'mrem.count': '那里的副本已是最新：{current} / {covered}个邮箱', // a0df3452
        'mrem.countLate': '{late}个邮箱已有两天或更久没有新副本', // 67e58da0
        'mrem.more': '只显示前{n}个。', // 07fa2df9
        'mrem.now': '当前：{address}，{work}', // 792b5b6c
        'mrem.copies': '那里的副本：{n}；最新 {newest}，最早 {oldest}', // d07a6264
        'mrem.copiesOne': '那里的副本：1，创建于 {newest}', // 7487b67c
        'mrem.noCopies': '那里还没有副本', // 1b6f0379
        'mrem.since': '自 {date} 以来没有新副本。', // ba3831d5
        'mrem.retry': '会在 {date} 自动重试。', // b16af102
        'mrem.who.place': '管理位置“{place}”的人', // 85ddc288
        'mrem.who.mail': '管理此域名邮件的人', // d164a4d8
        'mrem.state.current': '那里已是最新', // 37835f2a
        'mrem.state.waiting': '正在排队', // b18f18b6
        'mrem.state.kept': '已发送最新副本', // 1fdd8bc6
        'mrem.kept': '那里较旧的副本没有得到清理。', // 3360e051
        'mrem.silent': '该位置自 {date} 起没有响应。', // 7078c3ba
        'mrem.silentNext': '您无需在此进行任何操作：该位置恢复响应后会自动继续。如果仍是如此，请由管理该位置的人检查它是否在运行以及能否访问。', // 7c0fa78d
        'mrem.state.failed': '未发送', // cd5f943d
        'mrem.state.prerequisite': '目前无法发送', // dc731b23
        'mrem.state.unknown': '结果尚不清楚', // bbedb0a3
        'mrem.work.create': '正在准备其位置', // 5709e94e
        'mrem.work.send': '正在发送', // 382abe60
        'mrem.work.keep': '正在清理旧副本', // f2c8cfa7
        'mrem.work.check': '正在检查副本', // 20facf8c
        'mrem.work.other': '正在处理', // 18920a33
        'mrem.workOf': '{done} / {total}', // e7a467ec
        'mrem.send': '立即发送', // 58803287
        'mrem.sendHint': '发送每个邮箱尚未到达那里的最新每夜副本。要包括今天的邮件，请先在上一页面点击“立即备份”。', // 4bbf51d9
        'mrem.sendDone': '邮箱正在排队；此页面会自动显示进展。', // c513063e
        'mrem.sendFailed': '没有发送任何内容。', // 1805798d
        'mrem.renew': '新建存储库…', // 572f3b85
        'mrem.renew.title': '为 {address} 新建存储库？', // 5a7aff8b
        'mrem.renew.message': '将在“{place}”创建新的存储库，并重新发送整个邮箱。', // 6f52d8cb
        'mrem.renew.kept': '旧存储库及其副本会保留在那里。您可以在下方将其删除。', // 07a6b60c
        'mrem.renew.confirm': '新建存储库', // 19e77d65
        'mrem.renew.done': '轮到该邮箱时会创建新的存储库', // e1cfa7da
        'mrem.renew.failed': '没有新建存储库。', // 5ce0a713
        'mrem.over': '从那里删除并重新开始…', // 4c728fac
        'mrem.over.title': '删除 {address} 在“{place}”的存储库并重新开始？', // b04ae630
        'mrem.over.message': '那里的设置文件为空，因此无法打开副本。轮到该邮箱时，会删除其在该位置的文件夹；然后将整个邮箱重新发送到新的存储库。', // d2bcc830
        'mrem.over.lost': '那里的副本：{n}。之后即使重新找到设置文件，也无法找回它们', // 648d80b5
        'mrem.over.kept': '该位置中其他所有邮箱的副本', // 909bc1a6
        'mrem.over.confirm': '删除并重新开始', // 78b2102c
        'mrem.over.done': '轮到该邮箱时会删除存储库并重新开始；此页面会自动显示进展', // 1f4dcd51
        'mrem.own': '此服务器将在那里继续…', // 58b97e8b
        'mrem.own.hint': '那里有些副本不是由此服务器发送的。如果没有其他服务器使用它们，可以将它们归为此服务器的副本；之后会重新清理较旧的副本，也可以在此处将其删除。', // b4b391a5
        'mrem.own.title': '是否由此服务器继续使用那里的副本？', // c4e851b9
        'mrem.own.message': '此后，对于此页面上的每个邮箱，那里的所有副本都归为此服务器的副本。如果不想失去任何副本，请改为新建存储库。', // 0e21d047
        'mrem.own.first': '请确保没有其他服务器再向那里发送：在另一台服务器上停用远程副本，或在那里新建存储库。', // 47bdef5f
        'mrem.own.lostDay': '同一天有多份副本时，除最后一份之外的所有副本，无论由哪台服务器发送', // cf7ef6ba
        'mrem.own.lostOld': '下次发送之后，超出上方所设天数和周数的副本', // 73f17ce1
        'mrem.own.confirm': '由此服务器继续', // 053b94f7
        'mrem.own.done': '那里的副本现在归为此服务器的副本', // 23c16b1b
        'mrem.own.failed': '未更改任何内容。', // 54ca5460
        'mrem.left': '保留在那里的副本', // eb65f78a
        'mrem.leftHint': '不再向这些副本发送任何内容。在您删除之前，它们会一直保留。', // d2144c85
        'mrem.left.deleted': '该邮箱已删除', // 476e77a3
        'mrem.left.retired': '已由较新的存储库取代', // e8f3d174
        'mrem.left.off': '向那里的发送已停用', // 3456f5ad
        'mrem.left.removing': '正在从那里删除', // 616674bb
        'mrem.left.remove': '从那里删除…', // 29a94897
        'mrem.left.title': '删除 {address} 在“{place}”的副本？', // 519d78c6
        'mrem.left.message': '此操作无法撤销。', // b545dd16
        'mrem.left.lost': '那里的副本：{n}，以及只存在于其中的所有邮件', // faf20db8
        'mrem.left.kept': '该邮箱和此服务器上的每夜副本', // f34a38de
        'mrem.left.keptDeleted': '仍在此服务器上的内容', // ef7dce71
        'mrem.left.confirm': '删除副本', // cee6b6ca
        'mrem.left.done': '轮到时会删除这些副本；此页面会自动显示进展', // a720a843
        'mrem.left.failed': '没有删除任何内容。', // eda0cd63
        'mrem.left.foreign': '其中有些副本不是由此服务器发送的，因此不会从此处删除。', // cc020cfc
        'mrem.unlist': '从列表中移除…', // 0b4784ac
        'mrem.unlist.title': '将 {address} 在“{place}”的副本从此列表中移除？', // 10c4f894
        'mrem.unlist.foreign': '那里有些副本不是由此服务器发送的。只移除此行；不会删除该位置的任何内容。', // 7c052798
        'mrem.unlist.shared': '在此输入的另一个远程位置指向同一存储，并使用相同的副本。只移除此行；不会删除那里的任何内容。', // ecbec868
        'mrem.unlist.kept': '那里的全部{n}份副本', // 2bf5244f
        'mrem.unlist.confirm': '从列表中移除', // 7b4c6a5c
        'mrem.unlist.done': '轮到时会移除此行；此页面会自动显示进展', // 997bb1a8
        'mrem.unlist.failed': '未更改任何内容。', // 54ca5460
        'mrem.along': '也将邮件发送到那里', // d08ff597
        'mrem.alongHint': '邮箱每天复制一次，保留的天数和周数与上方相同。您以后可以在“邮件备份”中更改。', // d8a8654a
        'mrem.why.engine_missing': '用于发送副本的程序已不在此服务器上。', // 9fbe8c72
        'mrem.next.engine_missing': '请在“服务器”›“邮件备份”›“远程副本”中点击“重新安装”。', // bbf52eff
        'mrem.why.engine_unsupported': '此系统的软件包中，所需程序的版本过旧，或没有该程序。', // 62c21323
        'mrem.next.engine_unsupported': '它可在 Debian 13、Ubuntu 26.04 及更高版本上运行：服务器使用其中之一后，请在此处启用。', // be28d5c8
        'mrem.why.engine_no_package': '此系统自己的软件源没有提供该程序。CelikPanel 不会从其他任何地方获取它。', // 87f57bf6
        'mrem.next.engine_no_package': '请启用系统的官方软件源（在 Ubuntu 上为“universe”部分），然后点击“重新安装”。', // d4ca60c5
        'mrem.why.engine_install_failed': '无法安装该程序。', // cbcbe1d5
        'mrem.next.engine_install_failed': '技术细节说明了原因。请更正后点击“重新安装”。', // 73c3e2c3
        'mrem.why.engine_box': '无法在该程序运行所用的封闭环境中启动它。', // 9532f16f
        'mrem.next.engine_box': '管理员页面上的技术细节说明了原因。', // f6b99d4a
        'mrem.why.engine_memory': '该程序需要的内存超过了允许的用量；最多可使用服务器内存的一半。', // ab0cc354
        'mrem.next.engine_memory': '请为服务器增加内存，或清理邮箱中不再需要的邮件。', // b71c4cf5
        'mrem.why.engine_failed': '该程序因错误而结束。', // f37db234
        'mrem.next.engine_failed': '如果每天都出现，管理员页面上的技术细节会说明原因。', // ac39ba62
        'mrem.why.engine_busy': '当时正在处理另一份副本。', // 8b918faf
        'mrem.next.engine_busy': '它会自动继续。', // 34f24268
        'mrem.why.remote_no_local_copy': '此邮箱在此服务器上还没有每夜副本。', // dea1beb9
        'mrem.next.remote_no_local_copy': '会在下一晚之后发送。', // 896c1339
        'mrem.why.remote_copy_changed': '每夜副本在发送过程中被较新的副本取代。', // d6ab69bc
        'mrem.next.remote_copy_changed': '较新的副本会自动发送。', // 0be95c27
        'mrem.why.remote_store_missing': '存放此邮箱副本的文件夹已不在该位置，尽管之前已向那里发送过副本。', // 80cabad7
        'mrem.next.remote_store_missing': '如果它被移走，请将其放回。如果它已不存在，请新建存储库。', // d3a413a1
        'mrem.why.remote_store_other': '此邮箱的文件夹中是另一个存储库，而不是此服务器创建的那个。', // c2466da8
        'mrem.next.remote_store_other': '如果它被替换，请将之前的放回。否则请新建存储库。', // 3b7fdd28
        'mrem.why.remote_passphrase': '该位置的密码短语无法打开那里的副本：密码短语已在那里、CelikPanel 之外被更改。', // d12588a7
        'mrem.next.remote_passphrase': '请将副本的密码短语重新设为该位置的密码短语；命令见使用指南。如果不知道另一个密码短语，请新建存储库；这样旧副本就无法再打开。', // 94186fc5
        'mrem.why.remote_store_locked': '另一个程序锁定了副本，例如有人手动打开了它们。', // 63701b82
        'mrem.next.remote_store_locked': '如果没有人在使用它们，请解除锁定；命令见使用指南。CelikPanel 绝不会移除并非由自己创建的锁。', // a5f9d3f2
        'mrem.why.remote_store_damaged': '该位置的部分副本已无法读取。在解决之前，不会向那里添加任何内容。', // 41925e05
        'mrem.next.remote_store_damaged': '请新建存储库，以便重新拥有完好的副本。请向存储服务商询问发生了什么。', // 6e8989fa
        'mrem.why.remote_other_mailbox': '此文件夹中的存储库属于另一个邮箱。', // a165cef9
        'mrem.next.remote_other_mailbox': '请新建存储库；另一个不会被改动。', // be0fa7db
        'mrem.why.remote_not_newest': '那里有一份副本的日期晚于最后发送的副本；此服务器的时钟可能曾经偏快。在该日期过去之前，不会删除任何较旧的副本。发送会继续。', // 7eefa308
        'mrem.next.remote_not_newest': '请检查服务器的时钟。如果该日期还很遥远，请新建存储库；旧的会保留。', // 823c347e
        'mrem.why.remote_foreign_copies': '那里有些副本不是由此服务器发送的：可能是此服务器的克隆也在向那里发送，或此服务器被恢复到了较早的状态。因此不会删除任何较旧的副本。发送会继续。', // 8bd6c48c
        'mrem.next.remote_foreign_copies': '如果没有其他服务器使用它们，请点击“此服务器将在那里继续…”。如果另一台服务器会继续向那里发送，请在此处新建存储库。', // b75884eb
        'mrem.why.remote_store_too_large': '该位置的存储库用于列出其副本的数据，已超过此服务器为其分配的 2 GB。', // dbda3302
        'mrem.next.remote_store_too_large': '请新建存储库；旧存储库及其副本会保留在那里。', // ed9ec68d
        'mrem.why.engine_disk_low': '此服务器的磁盘剩余空间过少。最后几 GB 会留给邮件和每夜副本。', // c3432b83
        'mrem.next.engine_disk_low': '请释放磁盘空间。之后发送会自动继续；找回邮件则需要您重新开始。', // 651044d7
        'mrem.why.remote_copy_gone': '所选副本已不在该位置。', // 99261655
        'mrem.next.remote_copy_gone': '请选择其他日期。', // 4bf8910f
        'mrem.why.remote_time_limit': '所用时间超过了一次处理允许的时长。已经到达那里的内容会保留。', // b76eb065
        'mrem.next.remote_time_limit': '会在下一次处理时继续。', // 5976212b
        'mrem.why.remote_stopped': '已停止。', // 10c1ef24
        'mrem.next.remote_stopped': '会在下一次处理时继续。', // 5976212b
        'mrem.why.remote_interrupted': '在此期间，面板或服务器自身的服务重启了。', // 40e85a3a
        'mrem.next.remote_interrupted': '会自动重新执行。', // c8d8516a
        'mrem.why.remote_no_new_night': '此服务器已有两天没有创建该邮箱的新每夜副本，因此没有新内容可发送。', // 02cee7d0
        'mrem.next.remote_no_new_night': '“邮件备份”页面会说明为什么没有创建每夜副本。', // 3801aeaf
        'mrem.why.remote_waiting': '该邮箱已等待两天；邮箱是依次发送的。', // 4cb4721b
        'mrem.next.remote_waiting': '会自动继续。如果仍是如此，说明通往该位置的线路对这么多邮件来说太慢。', // 284a9ea1
        'mrem.why.remote_unchecked': '在向那里发送或在那里清理时，与该位置的连接中断，因此无法确定是否全部到达。', // 5c50c7b3
        'mrem.next.remote_unchecked': '那里的副本会自动检查，缺少的部分会重新发送。', // c8d7aa7a
        'mrem.why.remote_store_empty': '此邮箱在该位置的存储库的设置文件为空；该位置在写入时断电就会如此。没有该文件，即使密码短语正确，也无法打开那里的副本。', // 53120603
        'mrem.next.remote_store_empty': '请询问管理该位置的人，能否从那里的备份中放回该邮箱文件夹中的文件“config”；之后发送会自动继续。如果不能，请点击下方的按钮：该邮箱随后会重新完整发送到新的存储库。', // 8c0ab973
        'mrem.why.DESTINATION_NOT_AVAILABLE': '此域名可能已不能再使用该位置。', // 7634b35e
        'mrem.next.DESTINATION_NOT_AVAILABLE': '请在上方选择其他位置，或请管理该位置的人重新提供。', // a16088df
        'mrem.why.other': '无法发送副本。', // 152c50a1
        'mrem.next.other': '会自动重试。如果仍是如此，管理员页面上的技术细节会说明原因。', // 67d400df
    },
    mailboxConnection: {
        'mconn.lead': '在邮件客户端（Outlook、Thunderbird、Apple Mail、手机）中添加此邮箱所需的信息。', // a9a6c5ba
        'mconn.incoming': '接收邮件', // e30976b4
        'mconn.incomingAlt': '接收邮件，备选', // 15802ede
        'mconn.outgoing': '发送邮件', // 14228dd8
        'mconn.password': '密码是为此邮箱设置的密码；此处绝不显示。要设置新密码，请使用该邮箱所在行的“密码…”。', // ac48cb5a
        'mconn.passwordReadOnly': '密码是为此邮箱设置的密码；此处绝不显示。只有可以更改此域名邮件的人才能设置新密码。', // d595115d
        'mconn.copyAll': '全部复制', // 96e3f09a
        'mconn.copied': '已复制。', // d249818e
        'mconn.copiedAll': '以上所有内容均已复制，不含密码：可以粘贴到消息中。', // 5a84f15a
        'mconn.copyFailed': '浏览器不允许复制。请选中文本并手动复制。', // 0e26edb0
        'mconn.smtpAuth': '发送邮件需要使用相同的用户名和密码登录。', // c7881819
        'mconn.reach.notHere.title': '这些设置目前还无法连接到此邮箱', // 484ce589
        'mconn.reach.notHere.why': '此服务器上未安装邮件（Postfix 和 Dovecot），因此没有程序响应邮件客户端。', // 064a13f9
        'mconn.reach.notHere.next.admin': '请在“组件”中安装邮件。', // 62922d1b
        'mconn.reach.notHere.next.other': '请联系服务器管理员安装邮件。', // 622c4bfc
        'mconn.reach.notHere.then': '此窗口显示可用的设置，并可复制。', // 14df7b79
        'mconn.reach.maybe.title': '这些设置可能无法连接到此邮箱', // 2f053214
        'mconn.reach.nameUnset.why': '此服务器的邮件名称尚未设置，因此 {name} 只是惯用名称，并未经此服务器确认。', // cba1f0c5
        'mconn.reach.nameUnset.next.admin': '请在邮件设置页面上设置邮件名称。', // 7c50a11a
        'mconn.reach.nameUnset.next.other': '请向服务器管理员询问应使用哪个服务器名称。', // 46ac84a7
        'mconn.reach.nameUnset.then': '此窗口显示服务器的邮件名称。', // 87c7be8c
        'mconn.reach.unconfirmed.why': '{name} 只是此域名的惯用名称；此服务器没有为邮件选择或检查过它。', // 8896efd5
        'mconn.reach.unconfirmed.next.admin': '请将此服务器自己的邮件名称（显示在邮件设置页面上）作为接收和发送服务器提供。', // 005f3418
        'mconn.reach.unconfirmed.next.other': '请向服务器管理员询问应使用哪个服务器名称。', // 46ac84a7
        'mconn.text.unconfirmed': '注意：下方的服务器名称尚未确认。使用前，请先向为您提供这些设置的人确认。', // 6cc1adb3
        'mconn.text.title': '{address} 的邮件设置', // 4a0df2ac
        'mconn.text.password': '密码：另行告知您的密码（不在此消息中）', // e7edd1f8
        'mconn.text.smtpAuth': '  登录：必需，使用相同的用户名和密码', // c39d307a
    },
    mailboxRecovery: {
        'mrec.title': '找回邮箱', // 522bf727
        'mrec.mailbox': '邮箱', // 0a461c04
        'mrec.what': '如果使用此邮箱的人忘记了密码，可以将重置链接发送到此地址。能够阅读此地址邮件的人都可以更改邮箱密码，因此请使用只有本人阅读的地址，且应在其他服务商处或属于另一个邮箱。', // 9b918b74
        'mrec.checking': '正在读取找回邮箱…', // af7744f8
        'mrec.readFailed': '无法读取找回邮箱，因此不显示任何内容。这并不表示没有找回邮箱。未更改任何内容。', // c93cd7e3
        'mrec.state.none': '此邮箱没有找回邮箱。忘记密码时，只能由您在此处更改。', // 3b712953
        'mrec.state.pending': '等待确认：已于 {time} 将链接发送到 {address}。只有打开链接（24小时内）后，该地址才会生效。由谁处理：阅读 {address} 邮件的人。', // 8d75f01c
        'mrec.state.confirmed': '有效：{address}，于 {time} 确认。使用此邮箱的人可以在下方页面上请求重置链接。', // 5bc5fcfd
        'mrec.state.void.transferred': '已失效：{address} 是在域名转到其他订阅或所有者之前设置的。要使用找回功能，请重新设置该地址（或其他地址）。', // ac9025c2
        'mrec.state.void.local_domain_changed': '已失效：{address} 的域名已从此服务器移除并重新添加，因此该地址现在可能属于其他人。只有在仍是正确的人时，才重新设置。', // c32e20e2
        'mrec.address': '找回邮箱', // 522bf727
        'mrec.addressHint': '使用此邮箱的人本人阅读的地址，不能是此邮箱本身。', // efce6a6b
        'mrec.send': '保存并发送确认', // c9076481
        'mrec.resend': '重新发送确认', // a01bb64a
        'mrec.sending': '正在发送…', // b8ed5279
        'mrec.remove': '移除找回邮箱', // 4debbba3
        'mrec.removing': '正在移除找回邮箱', // 2525e676
        'mrec.removeConfirmTitle': '移除 {address} 的找回邮箱？', // c9b99d50
        'mrec.removeConfirmBody': '不会再为此邮箱发送重置链接，已发送的链接也会失效。邮箱及其密码不变。', // f42ddc4f
        'mrec.removed': '找回邮箱已移除。已发送的链接不再有效。', // a0f8c9e9
        'mrec.nothingToRemove': '此邮箱已经没有找回邮箱，因此未更改任何内容。', // 42af4eb5
        'mrec.sent': '已保存。发往 {address} 的确认链接已交给邮件系统；打开链接后，该地址才会生效。', // 6f59c902
        'mrec.unchanged': '此地址已是经过确认的找回邮箱，因此未更改任何内容，也没有发送邮件。', // 281061bf
        'mrec.requestPage': '忘记邮箱密码时使用的页面：', // d29e141e
        'mrec.copyPage': '复制页面地址', // bec65b04
        'mrec.noMail.admin': '此服务器无法为面板发送邮件，因此无法确认找回邮箱。请使此服务器上的邮件服务恢复响应，然后返回这里。', // a1c5d17d
        'mrec.noMail.other': '此服务器无法为面板发送邮件，因此无法确认找回邮箱。请联系您的服务商修复服务器的邮件服务。', // ffa2b53c
        'mrec.close': '关闭', // 7d9eb7ac
        'mrec.failed': '无法保存找回邮箱。', // f42a3cbd
        'mrec.removeFailed': '无法移除找回邮箱。', // 3e771ecf
        'mrec.page.requestTitle': '忘记了邮箱密码？', // b07930d9
        'mrec.page.requestBody': '请输入邮箱地址。如果它有经过确认的找回邮箱，重置链接会发送到那里，有效期为30分钟。', // 67ae26e4
        'mrec.page.mailbox': '邮箱地址', // 64e9a020
        'mrec.page.requestSend': '发送重置链接', // 708c5d67
        'mrec.page.requestSending': '正在发送…', // b8ed5279
        'mrec.page.requestDone': '如果此邮箱有经过确认的找回邮箱，重置链接已在发送途中。请查看那里的收件箱（及垃圾邮件文件夹）。如果没有收到，该邮箱可能没有找回邮箱：请联系管理您邮件的人更改密码。', // 8de8318d
        'mrec.page.confirmTitle': '确认找回邮箱', // cfe56410
        'mrec.page.confirming': '正在确认地址…', // 329c424d
        'mrec.page.confirmDone': '已确认。如果忘记了 {mailbox} 的密码，现在可以将重置链接发送到此地址。已通知该邮箱。', // b303171e
        'mrec.page.resetTitle': '选择新的邮箱密码', // 726c0161
        'mrec.page.resetFor': '邮箱：{mailbox}', // e9552ef6
        'mrec.page.password': '新密码', // 3dd9df44
        'mrec.page.repeat': '再次输入新密码', // f97c5983
        'mrec.page.mismatch': '两次输入的密码不一致。', // bb612d83
        'mrec.page.resetHint': '保存后，已登录此邮箱的邮件客户端会断开连接并要求输入新密码。该邮箱会收到更改通知。', // 7ddc7e3c
        'mrec.page.save': '保存密码', // e86cf7b8
        'mrec.page.saving': '正在保存…', // 23e39291
        'mrec.page.resetDone': '邮箱密码已更改。请使用新密码登录您的邮箱。', // 29457929
        'mrec.page.sessionsNotEnded': '无法断开已登录的邮件客户端；它们会在重新连接时停止。', // b2a05f52
        'mrec.page.sendingPaused': '您的服务商已暂停从此邮箱发信，目前仍然如此。请联系服务商重新开放。', // 10818a10
        'mrec.page.sendingResumed': '因安全原因暂停的发信已重新开放。', // 0bca767f
        'mrec.page.sendingResumePending': '因安全原因暂停的发信会在几分钟内重新开放。', // 13d410cd
        'mrec.page.missing': '此页面需要通过邮件中的链接打开。请完整打开收到的链接；如果链接被截断，请重新请求一个。', // 46c6efd2
        'mrec.page.unknown': '没有收到响应，因此尚不清楚更改是否已保存。请尝试使用新密码登录您的邮箱；如果失败，请请求新的链接。', // 0f333f77
        'mrec.page.newLink': '请求新的链接', // 7b60613c
        'err.mailbox_recovery_address_invalid': '找回邮箱不是有效的邮箱地址，因此未更改任何内容。请输入完整的地址，例如 name@example.com。', // 5949d6c7
        'err.mailbox_recovery_address_self': '邮箱不能作为自己的找回邮箱，因此未更改任何内容。请使用使用此邮箱的人本人阅读的另一个邮箱的地址。', // 5c0ddc42
        'err.mailbox_recovery_too_many': '此邮箱或您的账户发送的确认邮件过多，因此没有发送任何内容。请等待一小时后重试。', // 84e47495
        'err.mailbox_recovery_link_invalid': '此链接已失效：它已被使用、被较新的链接取代、已过期，或邮箱已更改。未更改任何内容。请请求新的链接。', // b01eb8db
        'err.mailbox_recovery_login_disabled': '此邮箱目前无法登录（已暂停或停用），因此没有更改其密码。请联系您的服务商。', // 6399e8f0
        'err.mailbox_recovery_result_unknown': '尚不清楚是否已设置新密码：服务器没有及时响应。请尝试使用新密码登录；如果不行，请请求新的链接。', // 4d2accbb
        'err.mailbox_recovery_busy': '服务器上正在进行另一项邮件更改，因此没有更改密码，链接仍然有效。请一分钟后重试。', // fc068d05
        'err.mailbox_recovery_mail_not_sent': '找回邮箱已保存，但服务器的邮件系统没有接受确认邮件，因此没有发送。请几分钟后点击“重新发送确认”；如果仍然失败，请由管理员检查邮件服务。', // f0a0191f
    },
    monitoringAlerts: {
        'malert.title': '告警', // f62e9267
        'malert.newCount': '{n}条新告警', // 7dc9378f
        'malert.none': '最近30天没有告警。持续超过{n}分钟的问题会列在这里。', // 7a6e731e
        'malert.checking': '正在读取告警…', // 3eeee24a
        'malert.readFailed': '无法读取告警，因此没有显示。这并不表示没有告警。未更改任何内容。', // bf98ef54
        'malert.ongoing': '自 {time} 起持续', // 1a55863f
        'malert.ended': '{start} – {end}', // e8a71ac1
        'malert.markSeen': '全部标记为已读', // 02096395
        'malert.seenUnknown': '尚不清楚是否已标记为已查看。列表会重新读取，并显示服务器上的状态。', // e821fd37
        'malert.mail.sent': '已通过邮件发送给已确认地址的管理员。', // 45af711b
        'malert.mail.none': '仅在此处显示：告警邮件已停用。', // 65c05bf0
        'malert.mail.pending': '正在通过邮件发送…', // 1a90e872
        'malert.mail.suppressed': '未发送邮件：过去六小时内已为同一问题发送过邮件，本小时已发送四封告警邮件，或所有管理员都选择不接收邮件（我的账户 → 通知）。', // 4d96045b
        'malert.mail.not_confirmed': '未发送邮件：还没有管理员确认邮箱地址（见下方的“告警设置”）。', // b14e1ae6
        'malert.mail.not_available': '未发送邮件：此服务器上没有面板可以交付邮件的邮件系统。', // 6865924d
        'malert.mail.failed': '未发送邮件：邮件系统拒绝了它（{detail}）。不会重试；邮件队列会显示原因。', // b1793ac2
        'malert.panelDown': '告警来自此面板。面板或服务器停止时，不会显示或发送任何告警，因此重要的网站还应使用外部的可用性监测服务。', // 5e7a2041
        'malert.settings': '告警设置', // 95d9bc24
        'malert.delay': '问题持续超过以下时间时告警', // aea076ab
        'malert.minutes': '{n}分钟', // 9a36ae74
        'malert.email': '将告警通过邮件发送给已确认地址的管理员', // c84c0652
        'malert.emailTo': '告警会发送到{n}个已确认的管理员地址，每小时最多四封邮件。', // 12ee3374
        'malert.emailNone': '没有管理员拥有已确认的邮箱地址，因此告警仅在此处显示。请确认您的地址；下一条告警会通过邮件发送。', // 63bf09da
        'malert.emailNoAddress': '您的账户没有邮箱地址。请在“我的账户”中添加一个，然后在此处确认。', // 3c217d81
        'malert.emailUnconfirmed': '您的地址尚未确认。在“我的账户”中点击一次即可确认；下一条告警会发送到该地址。', // 45fc0fcf
        'malert.openAccount': '打开我的账户', // f5c5fb2f
        'malert.mailUnavailable': '此服务器上没有面板可以交付邮件的邮件系统，因此无法通过邮件发送告警；告警会显示在此处。安装邮件组件（Postfix）后即可发送邮件。', // 531b3a3c
        'malert.siteChecks': '每5分钟从此服务器检查一次每个托管的网站', // 285461e6
        'malert.save': '保存设置', // 7f3a3b14
        'malert.saved': '已保存。一分钟内的下一次检查会使用这些设置。', // 6db1a841
        'malert.saveUnknown': '尚不清楚设置是否已保存。正在重新读取；再次保存之前请先查看。', // a803eb61
        'msvc.title': '服务', // 604dce44
        'msvc.runningSince': '自 {time} 起运行', // 1ae02636
        'msvc.running': '运行中', // c071cf5f
        'msvc.notRunning': '未运行（{state}）', // 0d026873
        'msvc.restarts': '最近一小时重启{n}次', // 768d5d66
        'msvc.cpu': 'CPU {value}', // 760659eb
        'msvc.memory': '内存 {value}', // 9ab43e83
        'msvc.checking': '面板启动后一分钟内会得到第一次读数；此列表会自动更新。', // 9091782e
        'msvc.unreadable': '刚才无法从服务器读取服务，因此没有显示其状态。这并不表示它们已停止。面板每分钟重新读取一次。', // b737b7fc
        'msvc.notScanned': '尚未检查组件。请打开一次“组件”；之后此列表会自动填充。', // 47d408b6
        'msvc.openComponents': '打开组件', // 6e8e28b3
        'msite.title': '网站', // bec8768f
        'msite.hint': '每5分钟从此服务器自身请求一次每个网站的首页。这无法发现服务器之外的问题（DNS、网络）；外部的可用性监测服务可以。', // 353f0c6b
        'msite.up': '有响应（{status}，{ms} 毫秒）', // 883ed5db
        'msite.down': '自 {time} 起没有响应：{reason}', // b316b970
        'msite.reason.timeout': '10秒内没有响应', // 35c8fd40
        'msite.reason.refused': 'Web 服务器拒绝了连接', // ea230495
        'msite.reason.tls': '安全连接失败', // e73bb3df
        'msite.reason.closed': '连接被关闭', // 19cd24be
        'msite.reason.http_5xx': '返回了服务器错误', // 9905bef9
        'msite.reason.error': '请求失败', // 8b006e29
        'msite.certDays': '证书：剩余{days}天', // aab85f96
        'msite.certExpired': '证书已过期', // 736101c0
        'msite.certInvalid': '证书对此名称无效', // 961554ee
        'msite.noCert': '没有证书（HTTP）', // 44442c6f
        'msite.off': '网站检查已停用（“告警设置”）。', // 781f264e
        'msite.waiting': '第一次检查会在面板启动后五分钟内进行；此列表会自动更新。', // 63e86233
        'msite.stale': '上次检查：{time}', // 4392d980
        'msite.readFailed': '无法读取网站检查。未更改任何内容。', // 7ddfd31a
        'mmach.net': '网络：入 {rx}/s · 出 {tx}/s', // cb70e574
        'mmach.diskIO': '读取 {r}/s · 写入 {w}/s', // 713dce00
        'mmach.busiest': '{time} 时最繁忙的进程（{value}）：', // 303dcaac
        'mmach.snapshotHint': '30秒平均值达到90%时自动记录；图表上的标记显示发生的时间。', // 871043f9
    },
    notifications: {
        'notif.title': '通知', // 78801183
        'notif.needsAction': '需要您处理', // 9e59007e
        'notif.forInfo': '供您参考', // ef1c63df
        'notif.readFailed': '无法读取您的通知，因此没有显示。这并不表示没有通知。未更改任何内容。', // 71b69c46
        'notif.open': '打开页面进行修复', // 81bec96c
        'notif.openInfo': '打开', // ed077f3d
        'notif.seen': '标记为已查看', // 20383a22
        'notif.seenAll': '全部标记为已读', // 02096395
        'notif.alerts': '此服务器上有{n}条未解决的监控告警。', // e5c1c3cb
        'notif.alertsOne': '此服务器上有1条未解决的监控告警。', // cd537090
        'notif.alertsOpen': '打开监控', // 19ef7c4d
        'notif.emailedNote': '这些通知也会按您在“我的账户 → 通知”中的选择通过邮件发送。', // 9a0cf733
        'notif.prefs.title': '邮件通知', // 02e56890
        'notif.prefs.desc': '每条通知始终会显示在面板中。请选择还要通过邮件发送给您的通知。', // 13c273da
        'notif.prefs.all': '全部', // 75304cf7
        'notif.prefs.allHint': '有关您的账户及您所管理内容的每条通知。', // 6d67a60c
        'notif.prefs.action': '仅需要我处理的', // 8aec57ff
        'notif.prefs.actionHint': '仅限需要您处理的通知（例如需要提高的限制或需要延长的到期日期）。', // 7a8b1472
        'notif.prefs.none': '无', // 67e1bca0
        'notif.prefs.noneHint': '不发送邮件。您只能在面板的此处看到通知。', // 00afe3eb
        'notif.prefs.extra': '同时发送到（可选）', // 78d40c20
        'notif.prefs.extraHint': '再添加一个接收相同邮件的地址，例如共用的支持邮箱。不需要时请留空。', // bd76ef08
        'notif.badEmail': '请输入完整的邮箱地址，或将此字段留空。', // d260c14b
        'notif.prefs.saved': '您的邮件选择已保存。', // c571da3a
        'notif.prefs.failed': '无法保存您的邮件选择，因此未更改任何内容。', // 38958a35
        'notif.prefs.checking': '正在读取您的邮件选择…', // 0101957b
        'notif.prefs.readFailed': '无法读取您的邮件选择。未更改任何内容；请重试。', // 0f1206d2
        'notif.prefs.noOwnEmail': '您的账户没有邮箱地址，因此只有附加地址（如有）会收到邮件。请在此页面的“邮箱”部分添加您的地址。', // a075b11c
        'notif.prefs.noMail': '此服务器还不能发送邮件，因此通知只显示在面板中。由谁处理：由管理员设置邮件；之后会自动开始发送。', // 280aa1b1
        'notif.prefs.impersonating': '您正以此人的身份浏览：邮件选择只能由其本人更改，因此在此处显示但无法保存。', // 52b08a65
        'notif.admin.title': '全服务器通知设置', // 9ebf6ea8
        'notif.admin.desc': '适用于整个服务器。每个人仍在上方自行选择邮件通知。', // b31e3d5c
        'notif.admin.expiry': '订阅结束前提醒', // 362a6c35
        'notif.admin.expiryHint': '会在到期日期之前的这个天数通知客户、其代理商和您，并在最后一天内再次通知。到期当天，该订阅的所有服务都会暂停；不会删除任何内容。', // 14456d89
        'notif.admin.days': '提前{n}天', // 8cd0d7bf
        'notif.admin.extraTitle': '各类事件的附加地址（可选）', // 7f92c21a
        'notif.admin.extraHint': '无论各人如何选择，每个事件都会向此地址发送一份。不需要时请留空。', // aa9966d9
        'notif.admin.group.monitoring': '监控告警', // 1efd635f
        'notif.admin.group.account': '账户与用量通知', // 39596b3e
        'notif.admin.group.security': '安全事件', // 774b6e0e
        'notif.admin.saved': '通知设置已保存。', // 23f6c464
        'notif.admin.failed': '无法保存通知设置，因此未更改任何内容。', // 3e5aa49c
        'notif.admin.checking': '正在读取通知设置…', // c1badce8
        'notif.admin.readFailed': '无法读取通知设置。未更改任何内容；请重试。', // 9350e867
    },
    panelSessions: {
        'psess.own.title': '已登录的会话', // 4754732d
        'psess.own.desc': '此账户已登录的每个浏览器。如果有您不认识的，请将其结束并更改密码：更改密码会使所有会话退出登录。', // 936e82a8
        'psess.checking': '正在读取会话…', // 0cbeb96a
        'psess.readFailed': '无法读取会话，因此没有显示。这并不表示没有会话。未更改任何内容。', // 13147fac
        'psess.current': '此浏览器', // 101f4d95
        'psess.unknownBrowser': '未知浏览器', // 7bcdf756
        'psess.lastUsed': '上次使用：{time}', // 31250977
        'psess.notUsedYet': '自此次面板更新以来未使用过', // 196e4bb5
        'psess.signedIn': '登录时间：{time}', // dbb5ff91
        'psess.from': '来自 {address}', // 60a3a9ca
        'psess.openedBy': '由 {name} 通过“以该用户身份登录”打开', // 5846ff37
        'psess.end': '结束', // f4db1e48
        'psess.endOthers': '结束所有其他会话', // 8500e562
        'psess.endConfirm.title': '结束此会话？', // 2a445dc0
        'psess.endConfirm.text': '使用该会话的浏览器会在下一步操作时退出登录，并需要重新登录。其他内容不变。', // b55c1bd7
        'psess.endOthersConfirm.title': '结束所有其他会话？', // 7fa817ea
        'psess.endOthersConfirm.text': '登录此账户的所有其他浏览器都会退出登录。此浏览器保持登录状态。', // c3abed1a
        'psess.ending': '正在结束会话', // 4175405a
        'psess.ended': '会话已结束。', // 266dcb76
        'psess.endedMany': '已结束{n}个会话。', // e6fb1c9b
        'psess.failed': '无法结束会话。', // 42e9a0a4
        'psess.idleNote': '{n}分钟未使用的会话会自动结束。', // fcc51ef5
        'psess.impersonating': '您正以另一个账户的身份登录：可以看到其会话，但只有该账户本人才能结束它们。', // 964dbb79
        'psess.onlyThis': '只有此浏览器已登录。', // e8603b02
        'psess.all.title': '活动的面板会话（所有账户）', // e7e5cc33
        'psess.all.desc': '目前登录此面板的人。结束会话会使该浏览器退出登录；要阻止某人再次进入，还请更改其密码或暂停其账户。', // 329f7314
        'psess.all.none': '没有其他活动会话。', // 215d3aee
        'psess.customers.title': '您客户的会话', // 7e4a55ab
        'psess.customers.desc': '您的客户及其团队成员目前登录的位置。结束会话会使该浏览器退出登录；要阻止某人再次进入，还请更改其密码或暂停其账户。', // a3af5404
        'psess.customers.none': '目前没有客户登录。', // 103eb121
        'psess.role.admin': '管理员', // 4194d170
        'psess.role.reseller': '代理商', // f5a46d56
        'psess.role.customer': '客户', // b6c45863
        'pacc.title': '面板访问', // 161b1b54
        'pacc.desc': '未使用的会话保持登录多长时间，以及管理员可以从哪些地址登录。地址列表不影响客户和代理商。', // 763e0f1b
        'pacc.checking': '正在读取面板访问设置…', // d27faaf7
        'pacc.readFailed': '无法读取面板访问设置。未更改任何内容。', // c2c4e117
        'pacc.idle': '超过此时间未使用时退出登录', // 511e25c9
        'pacc.idleHint': '输入、点击和更改算作使用；页面自动刷新不算。', // 95543c31
        'pacc.minutes': '{n}分钟', // 9a36ae74
        'pacc.hours': '{n}小时', // e2f49aad
        'pacc.list': '管理员地址', // ebd0d844
        'pacc.listHint': '每行一个 IP 地址或网络（例如 203.0.113.7 或 203.0.113.0/24）。留空：管理员可以从任何位置登录。', // c27c8eed
        'pacc.yourAddress': '您当前的地址：{address}', // 21dd5837
        'pacc.addMine': '添加我的地址', // 7d096d1d
        'pacc.mineMissing': '您的地址不在列表中。保存会使您无法再登录，因此面板拒绝保存：请先添加您的地址。', // 0a3037f5
        'pacc.loopback': '服务器自身（127.0.0.1、::1）始终允许，因此 SSH 隧道始终可用。', // c4a68c57
        'pacc.recovery.title': '如果您把自己锁在外面', // 64638c22
        'pacc.recovery.text': '在服务器上以 root 身份运行第一条命令：此后管理员可以从任何地址登录，直到您运行第二条命令。或者打开到服务器的 SSH 隧道，在 https://localhost 加面板端口处登录。', // bd8f26dd
        'pacc.recovery.open': '服务器上存在恢复文件，因此目前没有应用地址列表：管理员可以从任何位置登录。完成后请将其移除：', // e927f143
        'pacc.save': '保存', // 1509f561
        'pacc.saved': '面板访问设置已保存。', // b63e2849
        'pacc.failed': '面板访问设置未保存。', // b1576456
        'pacc.impersonating': '您正以另一个账户的身份登录；要更改面板访问，请返回您自己的账户。', // 64510842
    },
    programVirusScan: {
        'progscan.title': '检查上传文件中的病毒', // e0c56d36
        'progscan.switch': '此程序可以让上传的文件接受病毒检查', // e6ef52f2
        'progscan.off': '停用：CelikPanel 不允许此程序连接到此服务器的病毒扫描程序。如果它向面板提供的地址发出请求，服务器会立即拒绝连接。对它而言，其他内容不变。', // 466df02b
        'progscan.on': '启用：由程序自行将文件发送给扫描程序，并决定如何处理结果。仅凭此开关不会扫描网站的文件。', // 1d6699c4
        'progscan.account': '此许可适用于以该网站账户运行的所有内容：其程序、PHP 和计划任务。', // e4ece23c
        'progscan.restart': '如果程序正在运行，保存会将其重启；它会短暂没有响应。', // 61a012c2
        'progscan.address': '扫描程序的地址', // 03077c88
        'progscan.socket': '套接字', // a06def07
        'progscan.variable': '程序可在变量 {name} 中找到此地址。', // 77e4fd22
        'progscan.ownVariable': '变量 {name} 已为此程序手动设置。该值会保留，程序使用的就是它；在此处保存不会重启程序。要使用上方的地址，请移除您的值。', // 541edbc8
        'progscan.protocol': '该地址使用 clamd 协议：PING、VERSION 和 INSTREAM。文件最大为 {mb} MB；更大的文件会得到响应“size limit exceeded”。', // 66c47699
        'progscan.answers': '扫描程序有响应（{program}）。', // dde73b39
        'progscan.checking': '正在读取病毒检查…', // 4b14cc32
        'progscan.unread': '无法读取此程序是否可以向病毒扫描程序发出请求。程序照原样运行。', // ac693ac9
        'progscan.serverUnread': '无法读取服务器上的实际状态；上方的选择是已保存的选择。', // 45063820
        'progscan.again': '重新读取', // d8cb92fa
        'progscan.notApplied': '已保存的选择在服务器上尚未生效。', // 25b00698
        'progscan.byOwner': '服务器管理员已手动允许此网站的账户，因此尽管开关已停用，其程序仍可向扫描程序发出请求。只有管理员可以收回该许可。', // de6ff99d
        'progscan.byOwnerLine': '从服务器上的列表中删除该账户所在的行：', // 607ee6b9
        'progscan.apply': '重试', // d8b8392e
        'progscan.none': '此服务器没有病毒扫描程序，因此程序会立即得到“不可用”的响应。程序本身正常运行。服务器管理员在“组件”中安装 {program} 后，会自动生效；无需在此处重新保存。', // 9ad95f4c
        'progscan.install': '安装 {program}', // 3c07122f
        'progscan.getsReady': '扫描程序正在准备（{program}）。过一会儿会自动开始响应；您无需任何操作。在此之前，程序会得到“不可用”的响应。', // 008b6505
        'progscan.stopped': '扫描程序未运行（{program}），因此程序会立即得到“不可用”的响应。请由服务器管理员在“组件”中的相应页面启动它；无需在此处重新保存。', // 6c1cfbc9
        'progscan.openScanner': '打开 {program} 页面', // 029ed118
        'progscan.scannerUnknown': '刚才无法读取扫描程序是否有响应。', // 63ecc65c
        'progscan.doorOff': '此服务器上 CelikPanel 通往扫描程序的通道已被手动停用，因此不允许程序连接。请由服务器管理员重新启用。', // b61d01e5
        'progscan.doorClosed': '扫描程序正在运行，但通往它的通道没有响应。每隔几秒会自动重新启动；如果此行仍在，请由服务器管理员查看原因。', // ac0916bd
        'progscan.asRoot': '在服务器上运行：', // 2138f375
        'progscan.progress': '检查上传文件中的病毒 · {name}', // e0cc38e3
        'progscan.step.save': '正在保存选择', // 34706d9f
        'progscan.step.server': '正在服务器上应用', // ecd754f3
        'progscan.step.restart': '如果程序正在运行，则正在重启', // d894aef2
        'progscan.done.on': '程序现在可以向病毒扫描程序发出请求。', // d56a48a8
        'progscan.done.off': '已不再允许程序连接到病毒扫描程序。', // 11a5c8b1
        'progscan.done.restarted': '已将其重启。', // 1392b31f
        'progscan.lost': '服务器没有响应。页面会重新读取，并显示已保存的选择。', // 997f2c44
        'err.PROGRAM_VIRUS_SCAN': '未保存此选择。页面显示的是目前已保存的内容。', // e32daf4d
        'err.PROGRAM_VIRUS_SCAN.invalid_request': '未保存此选择：请求不完整。请重新加载页面，然后重新保存。', // 6063c8fb
        'err.PROGRAM_VIRUS_SCAN.not_allowed': '未保存此选择：只有服务器管理员可以更改。', // d1ad14f7
        'err.PROGRAM_VIRUS_SCAN.no_program': '未保存此选择：此网站已没有程序。', // cf0b2ae3
        'err.PROGRAM_VIRUS_SCAN.busy': '未保存此选择：此程序的另一项操作仍在进行。它会自动结束；之后请重新保存。', // 8ce6f439
        'err.PROGRAM_VIRUS_SCAN.server_unknown': '选择已保存，但服务器没有响应，因此尚不清楚它在那里是否已生效。服务器一有响应，页面就会显示。如果程序当时正在运行，请使用它自己的按钮将其重启，以便它得知更改。', // 6b3ad065
        'err.PROGRAM_VIRUS_SCAN.server_refused': '选择已保存，但服务器无法执行。页面上有“重试”；如果再次失败，请告知服务器管理员。', // 4bec7625
        'err.PROGRAM_VIRUS_SCAN.restart': '选择已保存并在服务器上生效，但无法重启程序，因此它还不知道更改。请使用它自己的按钮将其重启。', // e9e6b5f2
    },
    saveWords: {
        'pendingOne': '1项更改未保存。点击“保存”之前不会有任何变化。', // 8580bb2b
        'pending': '{n}项更改未保存。点击“保存”之前不会有任何变化。', // 87b5907e
        'pendingSome': '更改未保存。点击“保存”之前不会有任何变化。', // 108687e4
        'save': '保存', // 1509f561
        'saving': '正在保存…', // 23e39291
        'savingNow': '正在保存您的更改。', // 37ad52ca
        'discard': '放弃更改', // eb1a70e3
        'changed': '已更改', // 2a6141e4
        'changedFrom': '已更改：{from} → {to}', // a1f10ea6
        'on': '已启用', // b8d31e85
        'off': '已停用', // b4dc66dd
        'moved': '您编辑期间，此项在服务器上已被更改；现在为 {value}。点击“保存”会用您的选择覆盖它。', // 6d33cc0f
        'takeServer': '使用服务器的值', // c4bf04dd
        'stale': '重新读取设置之前，“保存”不可用。', // b1e07744
        'unknown': '在收到响应之前连接中断，因此尚不清楚是否已保存。没有再次发送任何内容，您的更改仍在这里。再次保存之前，请先检查当前设置。', // 97debf4c
        'leaveTitle': '不保存就离开？', // 2190d03a
        'leaveLostOne': '此页面上1项未保存的更改', // be11e09b
        'leaveLost': '此页面上{n}项未保存的更改', // 776e6cad
        'leaveLostSome': '此页面上未保存的更改', // 61cc39cb
        'leaveKept': '服务器上的一切保持不变；不会保存任何内容。', // f1079493
        'leave': '不保存并离开', // b732dc57
        'stay': '留在此页面', // 3fcb2a5c
        'partTitle': '不保存就关闭？', // e30d18d0
        'partLostOne': '此部分有1项未保存的更改', // 22e2db6d
        'partLost': '此部分有{n}项未保存的更改', // 83d4b6b1
        'partLostSome': '此部分有未保存的更改', // ea18b752
        'partClose': '不保存并关闭', // bb5e6ee5
        'partStay': '保持打开', // 0575b4ad
        'lostMark': '将丢失：', // 6ae8c5bd
        'keptMark': '将保留：', // 53098cd0
    },
    serverMaintenance: {
        'mclock.title': '服务器时间', // c481efea
        'mclock.desc': '此服务器的时间、时区，以及是否有时间服务使其保持准确。证书、邮件和计划任务都依赖于它。', // bb4ff2b9
        'mclock.checking': '正在读取服务器时钟…', // 5e3a34f0
        'mclock.failed': '无法读取服务器时钟，因此不显示任何内容。未更改任何内容。', // 9f6014d5
        'mclock.again': '重新读取', // d8cb92fa
        'mclock.now': '服务器时间：{time}', // ed117d57
        'mclock.zone': '时区：{zone}（UTC{offset}）', // 065dc8b8
        'mclock.zoneUnknown': '时区：系统未提供名称（UTC{offset}）', // d5e19bec
        'mclock.booted': '自 {time} 起运行', // 867f6785
        'mclock.synced': '时钟由时间服务同步。', // 212c2325
        'mclock.notSynced': '没有时间服务使此时钟保持准确，因此可能出现偏差。这时证书可能失败（“尚未生效”），邮件也可能被拒收。请您作为管理员在终端中使用 `sudo timedatectl set-ntp true` 启用时间同步；几分钟内 `timedatectl` 会显示“System clock synchronized: yes”。', // 17941319
        'mclock.syncUnknown': '无法读取是否有时间服务使此时钟保持准确。请在终端中使用 `timedatectl` 检查。', // 666e5d36
        'mclock.zoneHint': '时区需在终端中使用 `sudo timedatectl set-timezone <Region/City>` 更改；服务器上运行的任何内容都不依赖面板来完成此事。', // 4eb9e05c
        'mproc.title': '最繁忙的进程', // b926f1d2
        'mproc.desc': '刚刚读取：一秒内使用处理器时间最多的{n}个进程，以及占用内存最多的{n}个进程。只显示程序名称及其用户，绝不显示其命令行。', // b4b84f51
        'mproc.checking': '正在用一秒时间测量进程…', // f6d30a5f
        'mproc.failed': '无法读取进程，因此没有显示。未更改任何内容。', // 48d918d9
        'mproc.again': '重新测量', // 31794226
        'mproc.byCPU': '按处理器', // 10690385
        'mproc.byMemory': '按内存', // abd3427b
        'mproc.cpu': '{value}% CPU', // b6939d7f
        'mproc.total': '此服务器上有{n}个进程在运行（{cpus}个处理器）。', // d1db1969
        'mproc.hidden': '此服务器对面板隐藏其他用户的进程（/proc 的 hidepid 选项），因此这里的列表只会显示面板自己的进程。请您作为管理员在终端中使用 `sudo top` 或 `ps aux --sort=-%cpu | head -20` 查看。', // 87a89c01
        'mproc.empty': '在那一秒内没有进程使用处理器。', // e58d84e7
        'mproc.colName': '程序', // 90920d93
        'mproc.colUser': '用户', // b512d97e
        'mproc.colValue': '用量', // c36d819e
        'mproc.noKill': '要停止进程，请在“组件”页面上重启其服务，或在终端中使用 `sudo kill <PID>`。', // fc9c58ce
        'mreboot.title': '重启服务器', // 976274f6
        'mreboot.desc': '重启操作系统，例如在内核更新之后。所有网站、邮箱、数据库和此面板会停止一两分钟，然后自动重新启动。', // f10aa479
        'mreboot.button': '重启服务器…', // eea4f05e
        'mreboot.confirmTitle': '立即重启此服务器？', // 10b2b806
        'mreboot.confirmMessage': '所有网站、邮件服务、数据库和此面板会停止一两分钟，然后自动重新启动。\n其他会话或其他浏览器标签页中未保存的内容会丢失。\n正在进行更新、备份或其他更改时，会拒绝重启。', // acb3c3f2
        'mreboot.confirm': '立即重启', // 09af1002
        'mreboot.progress': '正在重启服务器', // f3ebc66e
        'mreboot.step.check': '正在检查是否有更新、备份或其他更改在进行', // c658e338
        'mreboot.step.record': '正在将重启写入活动日志', // 912107fd
        'mreboot.step.schedule': '正在请求服务器重启', // 5e516676
        'mreboot.step.down': '正在等待服务器停止', // 848388b3
        'mreboot.step.up': '正在等待服务器重新启动', // 94416c06
        'mreboot.step.verify': '正在检查服务器是否已重新启动', // f93f16fe
        'mreboot.downNote': '服务器正在停止其服务。无需任何人处理。', // 549a21e1
        'mreboot.upNote': '约{seconds}秒后恢复。无需任何人处理；此窗口会等待。', // 69467838
        'mreboot.upLate': '所用时间比平常长（磁盘检查或启动缓慢都可能如此）。目前无需任何人处理；此窗口会继续等待。', // 3ac6e957
        'mreboot.done': '服务器已重启，面板恢复响应（自 {time} 起运行）。', // d736b747
        'mreboot.doneUnverified': '面板停止后恢复了响应，说明服务器已重启。无法读取其启动时间；如果要求登录，请重新登录。', // 0dc6a903
        'mreboot.refused': '服务器没有重启。', // eeae7615
        'mreboot.notRestarted': '服务器没有重启：面板一直有响应，其启动时间也没有变化。没有更改任何其他内容。请重试；如果再次出现，请在终端中使用 `sudo systemctl reboot` 重启，之后查看 `sudo journalctl -b -1 -n 50`。', // e07ee54d
        'mreboot.noReturn': '服务器已{minutes}分钟没有响应，因此尚不清楚它是否已重新启动。请您作为所有者打开服务商为此服务器提供的控制台，查看屏幕上显示的内容（磁盘检查、启动提示或网络问题都可能使其停住）。服务器恢复响应后，此页面即可重新使用。', // fa8cc418
        'mreboot.lost': '重启请求的响应丢失，因此尚不清楚服务器是否正在重启。目前无需任何人处理：请等待两分钟，然后重新加载此页面；重启卡片和服务器时间会显示它上次启动的时间。', // 9432febc
        'mcert.title': '此服务器上的证书', // f13d1acc
        'mcert.desc': '此服务器使用的每个证书、由谁使用、到期时间以及是否自动续期。Let\'s Encrypt 证书会自动续期。', // 50f9d967
        'mcert.checking': '正在读取证书…', // aed723bf
        'mcert.failed': '无法读取证书，因此没有显示。这并不表示没有证书。未更改任何内容。', // 7e183773
        'mcert.again': '重新读取', // d8cb92fa
        'mcert.kind.panel': '此面板', // 07b0bb2d
        'mcert.kind.default_https': '默认 HTTPS 服务器', // ad80209b
        'mcert.kind.mail_host': '邮件服务器', // 2199aa61
        'mcert.source.letsencrypt': 'Let\'s Encrypt', // 3fc77638
        'mcert.source.uploaded': '已上传的证书', // 63aea46e
        'mcert.source.self_signed': '自签名：浏览器会发出警告', // ef1442ce
        'mcert.source.external': '在 CelikPanel 之外配置', // 6083fdae
        'mcert.source.none': '无证书', // 66759cc0
        'mcert.source.unknown': '尚不清楚', // 117adf01
        'mcert.default.reject': '不出示证书：对于没有网站使用的地址，连接会被拒绝。', // 1c8247d7
        'mcert.default.placeholder': '对于没有网站使用的地址，会出示不含任何网站名称的占位证书。', // bb62b35e
        'mcert.state.not_needed': '目前不需要：没有网站提供 HTTPS。', // 11d47358
        'mcert.state.pending': '尚未设置。', // a833973d
        'mcert.state.failed': '上次设置尝试失败。“Web 服务器”页面会显示原因，并可重试。', // e45563ac
        'mcert.state.owner': '所有者自己的配置；CelikPanel 保持其原样。', // 3a25b680
        'mcert.state.unknown': '目前无法读取。请一分钟后重新读取。', // 4cededd7
        'mcert.mail.pending': '{name} 还没有证书。在签发之前，邮件客户端可能会发出警告。', // cfd1710b
        'mcert.expires': '到期日期：{date}（剩余{days}天）', // cc8216e9
        'mcert.expired': '已于 {date} 过期', // 5bdf3f58
        'mcert.renew.automatic': '自动续期。', // fe4a3225
        'mcert.renew.manual': '手动续期：请在到期之前放入新证书。', // caf1f87f
        'mcert.renew.off': '此网站已停用自动续期；可在其 SSL 页面上启用。', // 226b1b14
        'mcert.renew.late': '现在本应已经续期。该网站的 SSL 页面会显示未续期的原因，并可重试。', // 7524efc4
        'mcert.renew.soon': '即将过期，且不会自动续期。', // 015d06bc
        'mcert.usedBy': '用于：{list}', // 41e8eacf
        'mcert.use.panel': '此面板', // 525922da
        'mcert.use.default_https': '没有网站使用的地址', // 25673a06
        'mcert.use.mail_host': '邮件（IMAP、POP3、SMTP）', // 65806202
        'mcert.use.website': '网站', // e4c56ea9
        'mcert.use.mail': 'mail.{name} 的邮件', // 05c2e32b
        'mcert.noSites': '还没有网站拥有证书。', // 79b3078c
        'mcert.openSite': '打开其 SSL 页面', // 0fc50a5e
        'mcert.req.title': '证书请求（CSR）', // f6ae1e36
        'mcert.req.desc': '用于从付费机构购买的证书。CelikPanel 在此服务器上生成并保存私钥；请求由您发送给证书颁发机构。Let\'s Encrypt 证书不需要此操作。', // 5eadfdff
        'mcert.req.new': '创建证书请求…', // 75eac9bf
        'mcert.req.dialogTitle': '创建证书请求', // 505b402e
        'mcert.req.names': '主机名，每行一个', // 5bbd80fa
        'mcert.req.namesHint': '第一个名称是通用名称。通配符写作 *.example.com。最多50个。', // 1f416614
        'mcert.req.keyType': '密钥类型', // 90bb1f8c
        'mcert.req.key.ecdsa-p256': 'ECDSA P-256（推荐）', // 86236990
        'mcert.req.key.rsa-2048': 'RSA 2048', // da2ad3c5
        'mcert.req.key.rsa-3072': 'RSA 3072', // b8808169
        'mcert.req.key.rsa-4096': 'RSA 4096（需要几秒钟）', // df6916f3
        'mcert.req.make': '创建请求', // 12fb35a1
        'mcert.req.close': '关闭', // 7d9eb7ac
        'mcert.req.made': '请求已就绪。请复制或下载，然后发送给证书颁发机构。', // ac7cb472
        'mcert.req.copy': '复制', // e21f935f
        'mcert.req.copied': '已复制。', // d249818e
        'mcert.req.copyFailed': '浏览器不允许复制；请选中文本并复制。', // d3dd0db9
        'mcert.req.download': '下载 .csr', // 019a3098
        'mcert.req.keyKept': '私钥保存在此服务器上只有 root 可以读取的文件中（{path}）。面板中绝不显示它。', // de0efe95
        'mcert.req.installLater': '证书颁发机构发来证书后，请使用“安装已签发的证书”：面板会检查它是否与此请求的密钥相符，并将其与从不离开此服务器的密钥一起安装到网站上。', // 58b75276
        'mcert.req.install': '安装已签发的证书…', // f4822e66
        'mcert.inst.title': '安装为 {name} 签发的证书', // af3cd368
        'mcert.inst.intro': '请粘贴证书颁发机构发来的证书（PEM，以 -----BEGIN CERTIFICATE----- 开头）。如果附带中间证书，请粘贴在其下方。切勿粘贴私钥：此请求的密钥已在此服务器上。', // 12b65743
        'mcert.inst.cert': '证书（及证书链）', // 163fd64e
        'mcert.inst.file': '或从文件中读取', // 1a3c64c5
        'mcert.inst.site': '用于哪个网站', // 0e91140c
        'mcert.inst.sitesChecking': '正在读取网站…', // 623c7e86
        'mcert.inst.sitesFailed': '无法读取网站，因此无法选择。请关闭窗口，然后重试。', // 1b144b43
        'mcert.inst.noSites': '还没有网站。请先添加网站，然后安装证书。', // 1190ed8d
        'mcert.inst.panelMail': '面板自己的证书和邮件服务器证书通过 Let’s Encrypt 自动续期，因此购买的证书安装到其网站上；该域名的邮件随后也会使用它。', // 1d23a05e
        'mcert.inst.next': '继续', // 31fbef16
        'mcert.inst.confirmTitle': '安装到 {site}？', // 728fa697
        'mcert.inst.confirmMessage': '面板首先检查证书是否为此请求的密钥签发、目前是否有效，以及是否涵盖请求中的每个名称；如果不符合，则不会有任何变化。然后会替换 {site} 的证书，重新加载 Web 服务器，并更新该域名的邮件。私钥从不离开此服务器。', // 626081ad
        'mcert.inst.confirm': '安装', // 569ca49f
        'mcert.inst.progress': '正在将证书安装到 {site}', // 6ba6fcd2
        'mcert.inst.done': '证书已安装，{site} 正在使用。', // b117f454
        'mcert.inst.failed': '证书未安装。', // 53500ca4
        'mcert.req.failed': '无法创建请求。', // b09de666
        'mcert.req.none': '没有等待证书的请求。', // ad30e7bc
        'mcert.req.created': '创建于 {date} · {key}', // a45b1437
        'mcert.req.fingerprint': '公钥 SHA-256：{value}', // fd21c0bf
        'mcert.req.show': '显示请求', // 04bebfe3
        'mcert.req.hide': '隐藏请求', // ca9b64f1
        'mcert.req.discard': '删除…', // b163bbda
        'mcert.req.discardTitle': '删除 {name} 的请求？', // 11d7839a
        'mcert.req.discardMessage': '会从此服务器删除其私钥，因此为此请求签发的证书将无法再使用。此操作无法撤销。', // baf3d910
        'mcert.req.discardConfirm': '删除', // eb1a70e3
        'mcert.req.discarding': '正在删除请求', // 657743b6
        'mcert.req.discarded': '请求及其密钥已移除。', // c1ebd366
        'mcert.req.lost': '没有收到响应，因此尚不清楚是否已完成。没有再次发送任何内容；列表会重新读取，并显示服务器上的状态。', // 6a40437d
        'mcert.req.discardFailed': '无法删除请求。', // 6c7fa83c
    },
    setupDNS: {
        'setup.blocker.mailEnrollmentBusy': '正在续期邮件证书。请等待其完成，然后重新查看此设置方案。', // 00e8eee0
        'setup.blocker.mailEnrollment': '无法确认独立的邮件证书续期。管理员必须检查续期服务、定时器设置以及面板与 Agent 的构建版本是否一致，然后重新查看方案。', // 5d50c394
        'setup.infrastructure.peerMailOwnName': '配对服务器的邮件主机名必须是它自己的名称，不能是此服务器的面板、邮件或域名服务器名称，也不能是区域本身。请更正名称，然后重新查看方案。', // 78e9b678
        'setup.infrastructure.peerMailOutsideZone': '配对服务器的邮件主机名必须以正在准备的 DNS 区域结尾。请更正名称，或将其留空并在管理该名称的地方添加记录，然后重新查看方案。', // c68d814f
        'setup.infrastructure.reviewTitle': '服务器地址的 DNS 记录', // c4facfec
        'setup.infrastructure.reviewHelp': '这些是此次设置的基础设施记录。一致的记录会保留；新增内容如下所示。现有的网站、邮箱和无关的 DNS 记录会保留。如果与所有者的更改冲突，则需要重新查看。', // 4d21edec
        'setup.infrastructure.recordName': '名称', // dcd1d522
        'setup.infrastructure.recordType': '类型', // baaddf70
        'setup.infrastructure.recordValue': '值', // 8e37953d
        'setup.infrastructure.recordAction': '操作', // 64cff131
        'setup.infrastructure.keep': '保留', // 183f00f4
        'setup.infrastructure.add': '添加', // 9fd728c6
        'setup.infrastructure.delegation': '请在您的域名注册商处将此区域委派给已查看的域名服务器，并在需要时设置其主机（glue）地址。设置不会更改注册商处的设置。辅助 DNS 服务器必须先提供其传送来的副本，这对 DNS 服务器才能标记为就绪。', // 63de9473
        'setup.infrastructure.accessRequired': '所需的公共 DNS 记录尚未得到确认。请按照上方的记录和 DNS 管理说明操作；证书申请会等待此项检查。', // 07ec686f
        'setup.infrastructure.accessMismatch': '公共 DNS 返回的地址与此服务器不符。请在管理相关 A/AAAA 记录的地方更正它们，然后由设置重新确认。', // 26d09e05
        'setup.infrastructure.primaryRequired': '主 DNS 服务器尚未为此辅助 DNS 服务器做好准备。请准备主 DNS 服务器及其传送许可；设置会重新检查同一要求。', // e38062e7
        'setup.infrastructure.unknown': 'DNS 发布的结果尚不清楚。CelikPanel 正在检查已保存的那项操作。检查结果期间，请勿在其他地方添加该区域，也不要开始第二次发布。', // 61f04da8
        'setup.infrastructure.invalid': '请检查 DNS 区域和服务器主机名。该区域必须属于您，包含所请求的服务器地址，并由此本地主 DNS 服务器提供。', // 27a708a1
        'setup.infrastructure.conflict': '现有的 DNS 记录或区域所有权与此方案冲突。请查看所报告的冲突，并在准备修订方案之前保留所有者的设置。', // d69ce5a9
        'setup.kind.infrastructure_dns': '准备服务器地址的 DNS 记录：{target}', // 2da8569c
        'setup.kind.access_dns': '在签发证书之前确认公共 DNS：{target}', // c4f8a8f6
        'setup.guide.accessDNSPeerPanel': '如果您使用主 DNS 服务器的设置向导，请在那里将此服务器的面板主机名填写为辅助 DNS 服务器的面板主机名。', // 7e21205d
        'setup.guide.accessDNSExternalChecks': '请在管理此地址的服务商处或主 DNS 服务器上检查公共 A/AAAA 响应和委派。请保留现有记录。AAAA 记录是可选的；如果存在，则必须指向此服务器。', // 75315e83
        'setup.guide.accessDNSRecord': '签发证书需要此公共 A 记录：{domain} → {ip}。', // 068fe595
        'setup.guide.accessDNSMismatch': '查到的公共地址与此服务器不符。请更正相关的 A/AAAA 记录；AAAA 记录是可选的，如果存在则必须指向此服务器。', // 61cb16e3
        'setup.guide.accessDNSUnknown': '公共记录尚未得到确认。仅凭此结果，无法判断是记录不存在，还是无法连接到 DNS 服务器。', // 5a873d36
        'setup.guide.accessDNSSecondary': '请在主 DNS 服务器 {primary}（{primaryIP}）上准备所需的记录，并允许此辅助 DNS 服务器传送该区域。', // a8b7cc39
        'setup.guide.peerRecordAsking': '此服务器正通过已授权的 DNS 连接，向主 DNS 服务器 {primary} 请求此记录。主 DNS 服务器会将其添加到自己的区域，记录再通过区域传送进入公共 DNS；此页面会自动更新。', // 2ae25c2d
        'setup.guide.peerRecordApplied': '主 DNS 服务器 {primary} 已应此服务器的请求在 {zone} 中创建此记录。您无需再做任何操作：记录正通过区域传送和解析器缓存进入公共 DNS，这可能需要几分钟；一旦可以查到该记录，此项检查就会自动通过。', // ec3f663f
        'setup.guide.peerRecordPresent': '主 DNS 服务器 {primary} 的 {zone} 中已有此记录。您无需再做任何操作：公共 DNS 返回该记录后，此项检查就会自动通过；等待解析器缓存过期可能需要几分钟。', // 1c6f33e7
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_CONFLICT': '主 DNS 服务器 {primary} 没有创建此记录：那里已有另一条记录使用此名称，而主 DNS 服务器会保留所有者的记录。请在主 DNS 服务器上检查那条记录（“域名”中的“此服务器自己的名称”）并更正，或手动添加此记录。', // a5860d81
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_OUTSIDE_ZONE': '主 DNS 服务器 {primary} 没有创建此记录：该名称不在服务器设置于那里准备的区域内。请在管理此名称的地方添加记录，即主 DNS 服务器上或您的 DNS 服务商处。', // d2022734
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ADDRESS': '主 DNS 服务器 {primary} 没有创建此记录：该地址不是主 DNS 服务器的 DNS 设置中所记录的此服务器地址。请检查两台服务器上的 DNS 配对地址，或手动添加该记录。', // 5f86babe
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ZONE_REVIEW': '主 DNS 服务器 {primary} 没有创建此记录，也未更改任何内容：该名称在那里的区域目前无法接收来自此服务器的记录（例如已使用 DNSSEC 签名，或那台服务器无法确认该区域属于自己）。请在主 DNS 服务器的“域名”中检查该区域，或手动添加此记录。', // 1463556c
        'setup.guide.peerRecordRefused.other': '主 DNS 服务器 {primary} 没有创建此记录。请在主 DNS 服务器上或您的 DNS 服务商处手动添加该记录。', // ddf567fb
        'setup.guide.peerRecordUnsupported': '主 DNS 服务器 {primary} 不接受来自此服务器的记录请求：它运行的是较旧的版本，或 DNS 连接已在那里被撤销。请在主 DNS 服务器上或您的 DNS 服务商处手动添加该记录。', // 6e92180f
        'setup.guide.peerRecordUnknown': '向主 DNS 服务器 {primary} 发出的此记录请求尚未得到响应；这不是失败。此服务器会自动重新询问，最多每两分钟一次。如果始终无法连接到主 DNS 服务器，请手动添加该记录。', // 9115f030
        'setup.guide.peerRecordNoChannel': '此服务器没有与主 DNS 服务器 {primary} 的已授权 DNS 连接，因此不会自动请求该记录。请手动添加。', // 98b50cb8
        'setup.guide.accessDNSPrepared': '设置中有 {zone} 的已查看记录方案。请检查注册商是否已将其委派给 {primary} 和 {secondary}，主机（glue）地址是否一致，以及两台 DNS 服务器是否都为该区域提供响应。', // 56f9edd0
        'setup.guide.accessDNSProvider': '请在管理此记录的 DNS 服务商处或主 DNS 服务器上创建或更正它。您无需在“域名”中创建网站。', // 3171fc72
        'setup.guide.accessDNSChecks': '请对两台权威服务器检查 TCP/UDP 53 上的 DNS 访问、委派、一致的 A/AAAA 记录以及传送来的区域内容。必须保留现有记录；没有 AAAA 记录并不要求您添加 IPv6。', // 4e209450
        'setup.guide.accessDNSResume': '此前提条件会自动检查。通过后，同一设置会继续。要更改已查看的名称或地址，请使用下方的“编辑方案”。', // 456a1769
        'setup.guide.infrastructureDNS': '正在 {zone} 中准备已查看的基础设施记录。一致的现有记录会保留；此操作不会创建客户网站或邮箱。', // 056a4ca2
        'setup.guide.infrastructureDNSWaiting': 'DNS 发布正在等待所需的 DNS 服务或配对服务器的确认。更改现有记录之前，请先检查所报告的要求。', // fdf94828
        'setup.guide.infrastructureDNSPeer': '如果辅助 DNS 服务器 {peer}（{peerIP}）尚未配置，请立即开始其 DNS 设置。如果已经配置，请检查其传送关系和 DNS 连接。', // ab019d65
        'setup.guide.primaryDNSWaiting': '此辅助 DNS 服务器正在等待主 DNS 服务器 {primary}（{primaryIP}）。请开始或完成主 DNS 服务器的 DNS 配置，并允许此辅助 DNS 服务器传送其区域。无需先完成主 DNS 服务器的全部托管设置。', // 05bb3cfc
        'setup.mailChoice.loading': '正在加载有关邮件服务器的问题…', // d3c57810
        'setup.mailChoice.loadFailed': '无法加载页面的这一部分，即有关邮件服务器的问题。未更改任何内容。请点击“重试”。您也可以使用下方的命令在终端中自行移除 Exim，其余设置照常进行。', // ccd287c8
    },
    setupMailChoice: {
        'setup.mailChoice.title': '此服务器自带邮件服务器 Exim。此服务器应使用哪个邮件服务器？', // 32ed4d0f
        'setup.mailChoice.postfix': 'Postfix（推荐）', // 8b95bf18
        'setup.mailChoice.postfixHelp': '会移除 Exim，并由此次设置使用 Postfix 设置邮件。', // 080d1739
        'setup.mailChoice.remove': '移除 Exim…', // 25011b39
        'setup.mailChoice.keep': '保留 Exim', // 21cf21a4
        'setup.mailChoice.keepHelp': 'Exim 保持原样，仍由您自行管理。CelikPanel 不会在此服务器上设置邮件。您以后可以在“组件”中更改。', // 18f96d47
        'setup.mailChoice.terminal': '在终端中自行移除', // 4a7ac8c6
        'setup.mailChoice.pending': '上次移除 Exim 的结果尚不清楚。此页面会自动继续检查；您无需重新加载。', // 66fbb940
        'setup.mailChoice.confirmTitle': '移除 Exim？', // 6b6f69b3
        'setup.mailChoice.confirmIntro': '只有您在此处确认后，CelikPanel 才会移除 Exim。此次移除会删除以下内容：', // f204c12d
        'setup.mailChoice.stays': '由 Exim 的软件包创建的系统账户 Debian-exim 会保留在服务器上。', // 5c77715f
        'setup.mailChoice.after': '之后即可选择邮件，此次设置会使用 Postfix 进行设置。', // 06915d0f
        'setup.mailChoice.refused': 'CelikPanel 无法从此处移除 Exim：此服务器上仍有内容需要它，或软件包管理器会移除 Exim 之外的内容。未更改任何内容。请在终端中自行移除（命令在问题下方）；移除后，此页面会自动发现。', // f3c58677
        'setup.mailChoice.refusedInstalls': '移除 Exim 会使软件包管理器安装 {packages}，因为此服务器上安装的 {needers} 需要邮件服务器。移除操作绝不会安装任何内容，因此 CelikPanel 拒绝执行。未更改任何内容。', // ed9c62f0
        'setup.mailChoice.refusedInstallsNext': '由谁处理：您，服务器所有者。下一步：如果您不需要 {needers}，请在终端中使用此命令自行移除（软件包管理器会列出要移除的内容并先询问），然后重新点击“移除 Exim…”。或者保留 Exim：不会有任何变化。', // 68f440b8
        'setup.mailChoice.refusedInstallsUnknown': '移除 Exim 会使软件包管理器安装 {packages} 来取代它。移除操作绝不会安装任何内容，因此 CelikPanel 拒绝执行。未更改任何内容。由谁处理：您，服务器所有者。下一步：请找出需要邮件服务器的已安装软件包，在终端中自行移除它，然后重新点击“移除 Exim…”。或者保留 Exim：不会有任何变化。', // 3cefa530
        'setup.mailChoice.refusedInstallsNow': '软件包管理器现在会安装 {packages}，而移除操作绝不会安装任何内容，因此未更改任何内容。窗口会重新打开，说明原因以及您可以怎么做。', // 0939409d
        'setup.mailChoice.refusedOthers': '未更改任何内容。由谁处理：您，服务器所有者。下一步：请先决定如何处理那些软件包。可以在终端中自行移除它们，然后重新点击“移除 Exim…”；也可以使用问题下方的命令自行移除 Exim（软件包管理器同样会列出那些软件包，并在移除之前询问）。Exim 移除后，此页面会自动发现。', // b1c79de3
        'setup.mailChoice.confirm': '移除 Exim', // e1a17cda
        'setup.mailChoice.progress': '正在移除 Exim', // 6f978520
        'setup.mailChoice.step.check': '正在检查能否移除 Exim', // e32c91f6
        'setup.mailChoice.step.remove': '正在移除 Exim 的软件包及其设置文件夹', // 465453ec
        'setup.mailChoice.step.removeNote': '通常不到一分钟。您无需任何操作。', // 1f1c5112
        'setup.mailChoice.step.firewall': '正在更新防火墙', // e1490134
        'setup.mailChoice.step.refresh': '正在重新读取此服务器的程序', // 94550a57
        'setup.mailChoice.done': 'Exim 已移除。此页面正在重新读取服务器的程序；一旦确认没有其他程序占用邮件服务器的位置，就会选中邮件，并由此次设置使用 Postfix 进行设置。', // 30c98855
        'setup.mailChoice.doneAlso': '按照您的确认，{packages} 已一并移除。', // 520ae824
        'setup.mailChoice.doneRemoved': '已移除的软件包：{packages}。', // 369bf255
        'setup.mailChoice.doneKept': '被移除软件包的设置中属于您的{n}个文件已复制到 {dir}，只有 root 可以读取。', // 0d590994
        'setup.mailChoice.keptTitle': '已保留', // c159e746
        'setup.mailChoice.refusedNow': 'Exim 没有移除。', // d6d356f9
        'setup.mailChoice.blockedNext': '未更改任何内容。由谁处理：您，服务器所有者。下一步：请按原因中的说明操作，然后重新点击“移除 Exim…”，或在终端中自行移除 Exim。Exim 移除后，设置会自动继续。', // d560705e
        'setup.mailChoice.unknown': '移除 Exim 期间与面板的连接中断，目前还无法读取其结果。没有再次发送任何内容。由谁处理：目前无需任何人处理。此页面会继续检查，只有在得知该次移除的结果后，才会重新提供移除。', // c649f414
        'setup.mailChoice.busy': '另一个程序正在使用软件包管理器（例如面板的更新检查或某项安装），因此还无法检查移除 Exim 会一并移除哪些内容。未更改任何内容。您无需任何操作：此窗口每隔几秒会自动重新检查。', // 819648ff
        'setup.mailChoice.held': '此服务器上正在进行另一项更改（例如“组件”中的更改），因此刚才无法重新读取其程序。未更改任何内容。由谁处理：无需任何人处理；该更改结束后，请点击“重试”。', // ce8d18e1
        'setup.mailChoice.alsoBsdMailx': '按照同一次确认，还会移除 bsd-mailx。它为终端提供 mail 命令，并需要此服务器上有邮件服务器，因此会与 Exim 一起移除（否则软件包管理器会为了保留它而安装另一个邮件服务器）。如果您更改过其设置文件 /etc/mail.rc，会先在同一位置保留一份副本。设置好 Postfix 后，您可以使用此命令重新安装它：', // 81ea3974
        'setup.mailChoice.alsoUnused': '列表中还有 {packages}。它们是仅为此处移除的软件包自动安装的，此服务器上没有其他内容使用它们，因此软件包管理器也会将其移除。', // b4888b3b
        'setup.mailChoice.after.firewall': 'Exim 已移除。之后无法更新防火墙，因此它可能仍放行 Exim 用过的端口。由谁处理：您，服务器所有者。下一步：请先打开“组件”，在那里检查防火墙，然后再继续。此页面会自动重新读取服务器的程序。', // 7652748c
        'setup.mailChoice.after.mailFilter': 'Exim 已移除。之后无法重新连接邮件过滤器。由谁处理：您，服务器所有者。下一步：请先打开“组件”，在那里检查邮件流转，然后再继续。此页面会自动重新读取服务器的程序。', // 9b0f788b
        'setup.mailChoice.after.refresh': '移除 Exim 已更改服务器，但面板无法重新读取服务器的程序，因此尚不清楚 Exim 是否已完全移除。由谁处理：目前无需任何人处理。此页面会自动重新读取；一旦确认 Exim 已移除，该问题就会消失。', // 29411b9a
        'setup.mailChoice.after.partial': 'Exim 已停止，但无法移除其全部软件包。由谁处理：您，服务器所有者。下一步：请使用问题下方的命令，在终端中自行移除 Exim。Exim 移除后，此页面会自动发现。', // b0c3d6d9
        'setup.mailChoice.after.other': '移除 Exim 已更改服务器，但后面的某个步骤没有完成。由谁处理：您，服务器所有者。下一步：请打开“组件”，在那里检查 Exim。此页面会自动重新读取服务器的程序。', // 05fb3f64
        'setup.mailChoice.changed': '未更改任何内容：窗口显示之后，移除 Exim 会一并移除的内容发生了变化（运行了另一项软件包操作，或安装、移除了软件包）。由谁处理：您。下一步：请阅读窗口现在显示的内容；它会自动重新打开。只有在仍符合您的意愿时才确认。', // 0169d43e
        'setup.mailChoice.simFailed': '未更改任何内容：软件包管理器无法显示移除 Exim 会一并移除哪些内容。由谁处理：您，服务器所有者。下一步：请一分钟后重新点击“移除 Exim…”。如果仍然失败，请在服务器上运行软件包管理器自身的检查（apt-get check），并修复它报告的问题。', // 088764db
        'setup.mailChoice.notConfirmable': '未更改任何内容：此次移除被要求一并移除一个 CelikPanel 绝不会随 Exim 移除的软件包。由谁处理：您。下一步：请重新点击“移除 Exim…”；窗口会重新读取将移除的内容。', // 09a9d49a
        'setup.mailChoice.unknownAnswer': '没有收到面板关于此次移除的响应，因此尚不清楚 Exim 是否已移除。没有再次发送任何内容。由谁处理：目前无需任何人处理。此页面会继续检查该次移除，并重新读取服务器的程序；在得知结果之前，“移除 Exim…”不可用。', // 49ec8e79
        'setup.mailChoice.failedBeforeChange': '未更改任何内容。由谁处理：您，服务器所有者。下一步：请一分钟后重新点击“移除 Exim…”；如果再次失败，请使用问题下方的命令，在终端中自行移除 Exim。', // 1795fa27
    },
    siteLimitsLane: {
        'slim.event.memory': '程序用尽了全部内存（{time}）；内核共停止程序{count}次。', // 51839f86
        'slim.event.tasks': '程序达到了进程限制（{time}）；无法启动新进程，共{count}次。', // 24f135b3
        'slim.event.cpu': '程序达到处理器限制而被减速（{time}）；没有停止任何程序。', // eb9dae36
        'slim.event.tasks_peak': '程序达到了进程限制（在 {time} 的读数中发现）；此服务器的内核不统计发生的次数，也不记录是否有新进程被拒绝。', // bf1dd033
        'slim.event.limitThen': '当时的限制：{limit}。', // 3ac99b23
        'slim.place.restarting': '未运行：它不断停止，而 systemd 不断将其重新启动；原因见其日志（sudo journalctl -u {name}）', // 2968cecd
        'slim.who.bound': '服务器的默认值，它同样限制代理商（为代理商设置限制即可提高）', // e27d16e0
        'slim.who.boundReseller': '服务器的默认值；服务器管理员可以为您提高', // 56c6e702
        'slim.kept.unverified': '已重新启动；是否在原来的位置运行尚不清楚', // e374d0f9
        'slim.kept.not_answering': '在原来的位置运行，但在之前监听的地方不再响应', // 06584e2e
        'slim.kept.look': '{unit}：{state}。请先查看：sudo systemctl status {name}，以及其日志 sudo journalctl -u {name}。然后点击“重试”：会重新检查，并且只重启没有在原来位置运行的程序。', // b8e87dde
        'slim.kept.runsNoPort': '已放回原来的位置并在那里运行，但没有监听任何端口，与之前恢复时所述一致：{list}。如果某个程序应在端口上响应，请查看它自己的日志（sudo journalctl -u 加上其名称）。', // 791a510a
        'slim.dbOnUser': '其自身的默认值在用户上被直接更改的数据库用户（由服务器所有者或该用户自己的会话更改；CelikPanel 不会重新强加该值）：{list}。', // 93460247
        'slim.kept.notRunning': '{unit} 目前未运行：它已连同之前的文件放回原来的位置，但没有在那里重新启动。请查看它自己的日志（sudo journalctl -u {name}），然后点击“重试”，或在其页面上启动。没有更改任何其他内容。', // 7482a9e0
        'slim.move.failedUnit': '{unit} 没有在限制内运行：{reason}。原因见其日志：sudo journalctl -u {name}。', // ad538bf6
        'slim.move.back': '已放回原来的位置并重新运行：{list}。', // 0a90c2bf
        'slim.move.backStopped': '已恢复原状，未运行（操作之前就没有运行）：{list}。', // 12b58511
        'slim.move.backNot': '{unit}：已连同之前的文件放回，但{reason}。卡片会说明该怎么做。', // 6f9f5063
        'slim.reason.not_running': '重启{seconds}秒后没有在运行', // 3dac061d
        'slim.reason.restarting': '重启后的{seconds}秒内，它不断停止，而 systemd 不断将其重新启动', // 319fd89c
        'slim.reason.still_starting': '重启{seconds}秒后仍在启动', // 7844fd62
        'slim.reason.not_in_slice': '重启{seconds}秒后没有在其位置运行', // 563dc96c
        'slim.reason.not_listening': '{seconds}秒内没有在端口 {ports} 上恢复响应', // 07e01aea
        'slim.reason.not_listening_many': '{seconds}秒内没有在其所有端口（{ports}）上恢复响应', // 405fecde
        'slim.reason.no_port_many': '{seconds}秒内没有在其任何端口（{ports}）上响应', // 7e4c1508
        'slim.reason.restart_failed': '系统拒绝将其重启', // 8547a5de
        'slim.reason.write_failed': '无法写入其文件', // 0add3895
        'slim.reason.record_failed': '无法写入“纳入限制”记录', // 45cfa205
        'slim.reason.unread': '无法读取它在哪里运行', // f0588ae4
        'slim.reason.ports_unread': '{seconds}秒内无法读取它是否在端口上响应', // 6b780d9d
        'slim.reason.other': '原因是此页面无法说明的；Agent 日志会指出（sudo journalctl -u celikpanel-agent）', // e99a336a
        'slim.why.another_move': '正在将另一个网站纳入限制；未更改任何内容。请在其完成后重试。', // e3019446
        'slim.why.site_busy': '该网站目前正在更改（例如正在删除）；没有将任何内容纳入限制。请一分钟后重新读取其页面。', // 7c188c45
        'slim.why.kept_earlier': '之前的一次纳入限制的操作无法完全恢复原状，因此没有将任何新内容纳入限制。该网站的卡片会列出每个遗留的程序和下一步。', // 94bcb55e
        'slim.why.unsupported': '此服务器无法实施网站限制；没有将任何内容纳入限制。', // 16d31713
        'slim.why.update_running': '正在更新面板；没有将任何内容纳入限制。更新完成后，请点击“重试”。', // 0a975f7d
        'slim.why.update_unreadable': '尚不清楚是否正在更新面板：无法读取其中一条记录。没有将任何内容纳入限制。Agent 日志会指出是哪一条（sudo journalctl -u celikpanel-agent）。无法读取的更新请求记录，最迟在其上次更改31分钟后自动失效；更新自身的文件夹，则在可以读取之后失效。', // f7b746e3
        'err.SERVICE_APP.site_limits_update_running': '正在更新面板；没有将任何内容纳入限制。更新完成后，请点击“重试”。', // 0a975f7d
        'slim.why.other': '操作没有执行；没有将任何内容纳入限制。原因见 Agent 日志（sudo journalctl -u celikpanel-agent）。', // 7218718e
        'limits.preview.sitesStopped.one': '有1个网站的程序目前用量超过了调低后的限制。保存时，超过内存限制的程序会立即停止；达到进程限制时，不会启动新进程，正在运行的会继续：', // 29ea55e8
        'limits.preview.part.memory': '内存已用 {used}，新限制 {limit}', // 2e49bf83
        'limits.preview.part.tasks': '{used}个进程，新限制 {limit}', // ded3d6ed
        'limits.preview.more': '另有{n}项', // 405502ba
        'rights.plan.narrowing.one': '有1个账户使用此套餐。被取消的内容会在使用它的地方继续运行，但无法再次选择。是否保存？', // 1dd0ef3d
        'rights.plan.narrowingReseller.one': '有1个代理商使用此套餐，连同其套餐和客户。被取消的内容会在使用它的地方继续运行，但无法再次选择。是否保存？', // 8cfdea9c
        'pnow.site_move_kept.body_tasks_none': '该网站的计划任务没有运行：其 crontab 已被清空，定时器也已停用。管理员在该网站的卡片上点击“重试”后，它们会重新运行。没有丢失任何内容：CelikPanel 的记录中保存着 crontab。在此问题解决之前，不会将任何网站纳入限制。', // 386bd3ea
        'pnow.site_move_kept.body_tasks_timers': '该网站的计划任务以定时器的形式在其限制内运行；将它们放回 cron 的操作没有完成。请由管理员在该网站的卡片上点击“重试”。没有丢失任何内容：CelikPanel 的记录中保存着 crontab。在此问题解决之前，不会将任何网站纳入限制。', // 1f56c282
        'pnow.site_move_kept.body_tasks_cron': '该网站的计划任务和以前一样从 cron 运行；该网站的定时器文件仍有遗留，已停用。请由管理员在该网站的卡片上点击“重试”：当 crontab 中包含该网站已记录的任务时，会将这些文件移除（卡片会说明还需做什么）。在此问题解决之前，不会将任何网站纳入限制。', // 4cbfc7f6
        'pnow.site_move_kept.body_stopped': '目前未运行：{other}。它已连同之前的文件放回原来的位置，但没有重新启动。请由服务器管理员查看该程序自己的日志（sudo journalctl -u 加上其名称），然后在该网站的卡片上点击“重试”，或在其页面上启动。没有更改任何其他内容；在此问题解决之前，不会将任何网站纳入限制。', // bf190a02
        'pnow.site_limits_unapplied.title_one': '新的网站限制尚未应用到1个网站', // 8d3adf27
        'pnow.site_limits_unapplied.body_one': '更改限制（{domain}）之后，有1个网站仍使用之前的限制（{other}）。CelikPanel 每小时重试一次；所有网站都采用新限制后，此行会消失。', // fd719524
        'pnow.site_limits_unapplied.title_unchecked': '尚不清楚新的网站限制是否已应用到每个网站', // b3d0b82f
        'pnow.site_limits_unapplied.body_unknown': '更改限制（{domain}）之后，尚不清楚新限制是否已应用到{unknown}（{why}）。CelikPanel 每小时重试一次；原因见 Agent 日志（sudo journalctl -u celikpanel-agent）。', // 78e35128
        'pnow.site_limits_unapplied.title_mixed': '新的网站限制尚未应用到每个网站', // 9c850fb2
        'pnow.site_limits_unapplied.body_mixed': '更改限制（{domain}）之后，{lacking}仍使用之前的限制（{other}）；{unknown}是否已采用新限制尚不清楚（{why}）。CelikPanel 每小时重试一次；所有网站都采用新限制后，此行会消失。', // 9406d1f4
        'slim.sites.one': '1个网站', // ab62b342
        'slim.sites.many': '{n}个网站', // 54a7deb8
        'slim.applyReason.unchecked': '无法读取其运行中的程序所受的限制', // 8505e4f7
        'slim.applyReason.kernel_differs': '内核仍使用之前的值', // 2a5ab6dd
        'slim.applyReason.write_failed': '无法写入其限制文件', // 1d4ff685
        'slim.applyReason.refused': '其限制文件被拒绝', // 0e211ead
        'slim.applyReason.out_of_range': '限制超出范围', // cfe48935
        'slim.applyReason.agent_unreachable': '面板的 Agent 没有响应', // 20837d3a
        'slim.applyReason.agent_refused': '面板的 Agent 没有接受更改', // 51a26dff
        'slim.applyReason.other': '原因见 Agent 日志：sudo journalctl -u celikpanel-agent', // 8e117a40
        'slim.auto.running': '正在将网站纳入限制（{done} / {total}），您无需任何操作。', // 525506ec
        'slim.auto.notMoved': '面板无法自动将此网站纳入限制，因此它仍在限制之外运行，且不会自动重试。', // d54d2d17
        'slim.auto.why.unknown': '面板不清楚纳入限制的结果（面板或其 Agent 可能在操作期间停止，或服务器没有响应）。没有进行第二次纳入限制的操作；请点击“重试”。', // b7a6b9b9
        'slim.auto.why.kept': '上次纳入限制的操作没有完成；此后已处理完毕，网站保持现在的状态。请点击“重试”。', // ae2b29b2
        'slim.auto.why.stayed': '其程序已在限制内，但计划任务仍留在 cron 中：有一行使整个 crontab 留在那里，该网站的“计划任务”页面会指出是哪一行。更改该行后，请点击“重试”。', // f4b4d26f
        'slim.auto.why.failed': '操作已停止，网站已恢复原状；没有更改任何其他内容。原因见 Agent 日志（sudo journalctl -u celikpanel-agent）；然后请点击“重试”。', // a17cd200
        'slim.auto.why.waited': '服务器连续几小时繁忙（另一项更改、面板更新或另一次纳入限制的操作），因此没有将该网站纳入限制；未更改任何内容。请点击“重试”。', // 67963523
        'slim.auto.why.limits_unread': '无法在面板中读取此网站的限制，因此未更改任何内容。请点击“重试”。', // fc6479c3
        'slim.auto.putBack': '其计划任务是有意放回 cron 的，因此面板会保持此网站的原样，直到您在此处重新将其纳入限制。', // f48cffe6
        'pnow.site_auto_move_failed.title': '{domain} 不在其限制内', // 847a9096
        'pnow.site_auto_move_failed.body': '面板无法自动将此网站纳入限制；不会自动重试。请由管理员在解决下方所述原因后点击“重试”。', // ec07d1dd
        'pnow.site_auto_move_failed.action': '重试', // d8b8392e
        'slim.auto.outside': '此网站在其限制之外运行，面板不会再自动将其纳入限制。', // 44d3cf77
        'slim.auto.why.outside_again': '它曾在限制内，现在又在限制之外运行；未更改任何内容。请点击“重试”。', // 9ee75eed
        'slim.auto.why.outside': '面板目前没有对它进行纳入限制的操作；未更改任何内容。请点击“重试”。', // 0ce40582
        'slim.auto.why.notFinished': '操作在网站进入限制之前停止，且没有报告是否已将其恢复原状；卡片显示每个程序目前在哪里运行。原因见 Agent 日志（sudo journalctl -u celikpanel-agent）；然后请点击“重试”。', // 8f9a8c23
        'slim.auto.why.programsBack': '其计划任务已纳入限制，但其程序没有在那里启动，已放回原来的位置。原因见 Agent 日志（sudo journalctl -u celikpanel-agent）；然后请点击“重试”。', // dbb07218
        'slim.auto.why.tasksRefused': '其计划任务没有转移，仍从 cron 运行，没有变化。原因见 Agent 日志（sudo journalctl -u celikpanel-agent）；然后请点击“重试”。', // e37b5fa5
        'slim.auto.why.record': '连续几小时无法读取或写入面板自身的“纳入限制”记录，因此没有将该网站纳入限制；未更改任何内容。原因见面板日志（sudo journalctl -u celikpanel-panel）；然后请点击“重试”。', // a39c2d18
        'slim.auto.wait.update': '网站正在等待纳入限制（{done} / {total}）：正在安装面板的更新。会自动继续；您无需任何操作。', // e4a442a5
        'slim.auto.wait.wanted': '网站正在等待纳入限制（{done} / {total}）：面板为您请求的更新而让它们等待，最长为自您请求起30分钟。请立即重新开始更新。', // 00ae3324
        'slim.auto.wait.host': '网站正在等待纳入限制（{done} / {total}）：服务器上正在进行另一项更改。会自动继续；您无需任何操作。', // 81eedd54
        'slim.auto.wait.move': '网站正在等待纳入限制（{done} / {total}）：正在将另一个网站纳入限制。会自动继续；您无需任何操作。', // f05855fc
        'slim.auto.wait.site': '网站正在等待纳入限制（{done} / {total}）：有一个网站目前正在更改。会自动继续；您无需任何操作。', // b6e72262
        'slim.auto.wait.record': '网站正在等待纳入限制（{done} / {total}）：无法读取或写入面板自身的“纳入限制”记录。面板会自动重试；如果仍是如此，原因见其日志（sudo journalctl -u celikpanel-panel）。', // 4ce68ef3
        'pnow.site_auto_move_failed.body_outside': '此网站在其限制之外运行，面板不会再自动将其纳入限制。请由管理员点击“重试”。', // 42da66cf
        'pnow.site_auto_move_unread.title': '网站尚未纳入限制：面板无法读取它们', // c2dd78ef
        'pnow.site_auto_move_unread.body': '一小时以来，由于 CelikPanel 的 Agent 没有响应，面板一直无法读取网站；限制之外的网站尚未纳入限制。请由管理员检查 Agent：sudo systemctl status celikpanel-agent，及其日志：sudo journalctl -u celikpanel-agent。面板每10分钟重新读取一次，能够读取后会自动继续；届时此行会消失。', // b535066f
        'pnow.site_auto_move_unread.body_sites': '一小时以来，面板一直无法读取自己的网站列表，因此限制之外的网站尚未纳入限制。请由管理员查看面板日志：sudo journalctl -u celikpanel-panel。面板每10分钟重新读取一次，能够读取后会自动继续；届时此行会消失。', // 9ebd2966
        'pnow.site_auto_move_unread.action': '打开监控', // 19ef7c4d
        'slim.auto.wait.finishing': '网站正在等待纳入限制（{done} / {total}）：面板的更新已安装，但其最后一步（重新启用自动证书续期（Certbot））尚未完成。服务器会自动重复该步骤，最多三次；完成后会自动将网站纳入限制。如果没有完成，请由管理员查看恢复日志，其中说明了受阻的原因以及如何继续：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。', // 65e315b6
        'slim.auto.wait.build': '网站正在等待纳入限制（{done} / {total}）：CelikPanel 的 Agent 与面板运行的构建版本不同。在面板更新期间，短时间内如此属于正常，更新完成后会自动结束；之后会自动将网站纳入限制。如果仍是如此，请由管理员查看恢复日志，其中说明了更新受阻的原因以及如何继续：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。', // 0e060c6a
        'slim.auto.why.finishing': '该网站已等待纳入限制数小时，而已安装的面板更新仍未完成最后一步：重新启用自动证书续期（Certbot）。没有将任何内容纳入限制。请由管理员查看恢复日志，其中说明了受阻的原因以及如何继续：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。该步骤完成后，请点击“重试”。', // f8cb2ea4
        'slim.auto.why.build': '该网站已等待纳入限制数小时，因为 CelikPanel 的 Agent 与面板运行的构建版本不同。没有将任何内容纳入限制。通常在面板更新完成后会自动结束；既然已持续这么久，请由管理员查看恢复日志，其中说明了更新受阻的原因以及如何继续：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。然后请点击“重试”。', // 57a97c36
        'slim.why.update_finishing': '面板的更新已安装，但其最后一步（重新启用自动证书续期（Certbot））尚未完成，因此没有将任何内容纳入限制。服务器会自动重复该步骤，最多三次；如果没有完成，请由管理员查看恢复日志，其中说明了受阻的原因以及如何继续：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。完成后，请点击“重试”。', // c620de57
        'slim.why.build': 'CelikPanel 的 Agent 与面板运行的构建版本不同，因此没有将任何内容纳入限制。在面板更新期间，短时间内如此属于正常，更新完成后会自动结束；然后请点击“重试”。如果仍是如此，请由管理员查看恢复日志：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。', // 04ff06cb
        'pnow.site_auto_move_unread.title_record': '网站尚未纳入限制：面板无法读取自身的“纳入限制”记录', // 79e204e2
        'pnow.site_auto_move_unread.body_record': '无法读取面板自身关于将网站纳入限制的记录（或关于有意将任务放回 cron 的网站的记录），因此不会自动将任何网站纳入限制，也不会在此处逐一列出限制之外的网站。未更改任何内容。请由管理员查看面板日志：sudo journalctl -u celikpanel-panel。能够读取该记录后，此行会消失，限制之外的网站会连同“重试”显示在此处。', // d0b6a784
        'slim.tasksOnly': '该网站的计划任务已纳入限制；其程序没有：{why}', // 7780b50f
        'slim.tasksOnly.another_move': '正在将另一个网站纳入限制。请在其完成后点击“重试”。', // e451e3d7
        'slim.tasksOnly.site_busy': '该网站目前正在更改（例如正在删除）。请一分钟后重新读取其页面。', // 66d47474
        'slim.tasksOnly.kept_earlier': '之前的一次纳入限制的操作无法完全恢复原状。该网站的卡片会列出每个遗留的程序和下一步。', // c3f5406b
        'slim.tasksOnly.unsupported': '此服务器无法实施网站限制。', // d8958d9f
        'slim.tasksOnly.update_running': '正在更新面板。更新完成后，请点击“重试”。', // b1e7af41
        'slim.tasksOnly.update_unreadable': '尚不清楚是否正在更新面板，因为无法读取其中一条记录。Agent 日志会指出是哪一条（sudo journalctl -u celikpanel-agent）。无法读取的更新请求记录，最迟在其上次更改31分钟后自动失效；更新自身的文件夹，则在可以读取之后失效。然后请点击“重试”。', // e0eaddf8
        'slim.tasksOnly.update_finishing': '面板的更新已安装，但其最后一步（重新启用自动证书续期（Certbot））尚未完成。服务器会自动重复该步骤，最多三次；如果没有完成，请由管理员查看恢复日志：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。完成后，请点击“重试”。', // 00aa0172
        'slim.tasksOnly.build': 'CelikPanel 的 Agent 与面板运行的构建版本不同。在面板更新期间，短时间内如此属于正常，更新完成后会自动结束；如果仍是如此，请由管理员查看恢复日志：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。然后请点击“重试”。', // 7628be4d
        'slim.tasksOnly.other': 'Agent 没有执行该部分。原因见 Agent 日志（sudo journalctl -u celikpanel-agent）。', // 50ac3244
        'slim.tasks.recoveryKept': '该网站计划任务的一次转移被中断（{time}）。其记录已保留，这些任务目前没有运行；请点击上方的“重试”以完成转移。', // 6931c397
        'slim.tasks.recoveryKeptOther': '该网站计划任务的一次转移被中断（{time}）。其记录已保留；这些任务目前如何运行见上方说明。请点击上方的“重试”以完成转移。', // df03cc0b
    },
    sshPassword: {
        'sshpw.title': 'SSH 密码登录', // ef590b48
        'sshpw.desc': '人们是否可以使用密码通过 SSH 登录此服务器，以 sshd 自身的报告为准。密钥比密码更难被猜到或窃取。', // 39e69afb
        'sshpw.checking': '正在读取 sshd 自身的设置…', // af193a83
        'sshpw.failed': '无法读取 sshd 的设置，因此不显示任何内容。未更改任何内容。', // 1966c9b0
        'sshpw.again': '重新检查', // fb7099ad
        'sshpw.on': '密码登录已启用。任何猜到或窃取密码的人都可以通过 SSH 登录。', // f01b062b
        'sshpw.off': '密码登录已停用。只有使用密钥才能通过 SSH 登录。', // b9686a15
        'sshpw.partly': '密码登录部分启用：{method}仍会要求输入密码。', // 15452748
        'sshpw.method.kbd': '键盘交互式登录', // 178406fa
        'sshpw.unknown': '尚不清楚是否可以使用密码登录：{detail}。未更改任何内容。', // f831996c
        'sshpw.unsupported': '此服务器上没有 CelikPanel 可以读取的 OpenSSH 服务器，因此这里没有可显示的内容。', // 9cce3ef2
        'sshpw.decidedBy': '由 {file} 第{line}行决定。', // fc4ecbcb
        'sshpw.decidedDefault': '没有文件设置它，因此采用 sshd 的内置默认值。', // e8aa586d
        'sshpw.root.yes': 'root 也可以使用密码登录。', // 3ac4b70a
        'sshpw.root.key': 'root 只能使用密钥登录。', // 726f6551
        'sshpw.root.no': 'root 无法通过 SSH 登录。', // 35acf0b4
        'sshpw.root.forced': 'root 只能通过 SSH 运行固定的命令。', // 0546073a
        'sshpw.keys': '仍可使用密钥登录的账户：{list}。', // 036413c4
        'sshpw.keysNone': '还没有管理员账户可以使用密钥登录。', // e3aa5a75
        'sshpw.keyCount': '{name}（{n}个密钥）', // 49fc0b06
        'sshpw.keyCountMany': '{name}（{n}个密钥）', // d33a405d
        'sshpw.dropIn.panel': 'CelikPanel 的设置位于 {path}。', // 5445b10d
        'sshpw.turnOff': '停用密码登录', // ed7d5108
        'sshpw.turnOn': '重新启用密码登录', // d5e40d9a
        'sshpw.blocked.include_order': 'sshd 不会采用 CelikPanel 的设置，因为它会先读取 {detail}。请自行更改该行，或将 sshd_config 中的“Include /etc/ssh/sshd_config.d/*.conf”行移到其自身设置之前，然后重新检查。', // 5082c7aa
        'sshpw.blocked.include_orderNone': 'sshd 不会读取 CelikPanel 的设置：在 sshd_config 自身的设置之前，没有“Include /etc/ssh/sshd_config.d/*.conf”这一行。请自行将其添加到最上方，然后重新检查。', // b1ecf220
        'sshpw.blocked.match_block': '{detail} 中的 Match 块为某些连接设置了密码登录。CelikPanel 不会更改 Match 块；请自行编辑，然后重新检查。', // fd37a943
        'sshpw.blocked.no_key_account': '现在停用密码可能会使所有人都无法登录。请将您的公钥放入 root 或某个 sudo 用户的 ~/.ssh/authorized_keys，用它登录一次，然后重新检查。', // ef077945
        'sshpw.blocked.pubkey_off': '此服务器已停用密钥登录（PubkeyAuthentication no）。再停用密码会使所有人都无法登录。', // 5f1f3c59
        'sshpw.blocked.drop_in_edited': '{detail} 已被 CelikPanel 之外的人更改。CelikPanel 保持其原样；请自行编辑或删除。', // 103b2b3d
        'sshpw.blocked.drop_in_dir_missing': '文件夹 {detail} 不存在，因此 CelikPanel 没有地方存放其设置。', // c65d4dfa
        'sshpw.blocked.config_unreadable': '无法安全地读取 SSH 配置：{detail}。未更改任何内容。', // 96014843
        'sshpw.blocked.other': '目前无法从此处停用密码登录。未更改任何内容。', // e20a3ae9
        'sshpw.confirmTitle': '停用 SSH 密码登录？', // cdfbcc30
        'sshpw.confirmMessage': '确认之前：\n1. 请保持您现在打开的 SSH 会话，不要关闭。\n2. 打开一个新的终端，使用您的密钥以 {accounts} 的身份登录。\n3. 只有登录成功后，才在此处确认。\n\nCelikPanel 会添加一个文件 {path}，使用 sshd 检查它，然后重新加载 SSH。已打开的会话保持打开。如果任何步骤失败，CelikPanel 会撤回其更改。', // dbee0e63
        'sshpw.confirm': '停用密码登录', // ed7d5108
        'sshpw.progress': '正在停用 SSH 密码登录', // 8b81a94b
        'sshpw.onConfirmTitle': '重新启用 SSH 密码登录？', // b11aca68
        'sshpw.onConfirmMessage': 'CelikPanel 会移除自己的文件 {path}，使用 sshd 检查配置，然后重新加载 SSH。不会更改您自己的文件。', // b34369ab
        'sshpw.onConfirm': '重新启用密码登录', // d5e40d9a
        'sshpw.onProgress': '正在重新启用 SSH 密码登录', // 491da9b2
        'sshpw.step.check': '正在检查服务器上是否有其他更改在进行', // 903e1a69
        'sshpw.step.apply': '正在更改设置，使用 sshd 检查并重新加载 SSH', // 7c235358
        'sshpw.step.verify': '正在重新读取 sshd 的设置', // c9a60584
        'sshpw.done.off': '密码登录已停用。sshd 现在只接受密钥；您已打开的会话仍保持打开。', // 978a096d
        'sshpw.done.offNextStart': '密码登录已停用。SSH 当时没有运行，因此会在下一个连接将其启动时采用新设置。', // 509e11b2
        'sshpw.done.on': '密码登录已重新启用。CelikPanel 的文件已移除。', // 54022083
        'sshpw.done.onStillOff': 'CelikPanel 的文件已移除，但密码仍处于停用状态，因为 {file} 将其停用。该文件属于您；如果需要密码，请更改它。', // 002effa0
        'sshpw.done.unchanged': '无需更改：{state}。', // f7b0f508
        'sshpw.rolledBack': '没有保留任何更改：{reason}{detail}。sshd 按原有设置运行。', // ac79f6e5
        'sshpw.rollbackFailed': '有一个步骤失败，撤回更改也失败了：{reason}{detail}。请保持您的 SSH 会话打开，并检查服务器上的文件 {path}。', // 92f00988
        'sshpw.refused': '未更改任何内容：{reason}{detail}', // 96fac4fa
        'sshpw.lost': '响应丢失，因此尚不清楚 SSH 密码登录是否已更改。请保持您当前的 SSH 会话打开，然后点击“重新检查”。', // 7756cd45
        'sshpw.reason.validate_failed': 'sshd 没有接受配置', // 8789ae3f
        'sshpw.reason.not_effective': '设置就位后，sshd 仍允许使用密码，因为由另一个文件决定', // 5d70dabb
        'sshpw.reason.reload_failed': '无法重新加载 SSH', // 57f6c9d9
        'sshpw.reason.confirm_failed': '更改后无法读取 sshd 的设置', // 7a0d378b
        'sshpw.reason.write_failed': '无法写入设置文件', // 88a8eb9c
        'sshpw.reason.remove_failed': '无法移除设置文件', // e4e32c4d
        'sshpw.reason.changed': '此页面显示该文件之后，文件发生了变化；请点击“重新检查”', // e0706c36
        'sshpw.reason.config_invalid': 'sshd 不接受其当前配置，因此 CelikPanel 没有向其中添加内容', // dbafc3d7
        'sshpw.reason.busy': '服务器上正在进行另一项更改；请在其完成后重试', // 9ff94c42
        'sshpw.reason.other': '服务器拒绝了更改', // 28deca90
        'sshpw.withoutPanel': '不使用 CelikPanel 时，删除其文件并重新加载 SSH，密码登录即会恢复：', // b7f27b43
    },
    webSettings: {
        'web.title': 'Web 服务器', // 1643cf19
        'web.desc': 'nginx 如何提供此网站。每项更改在使用之前都由 nginx 检查；如果 nginx 拒绝，则保留之前的设置，网站继续运行。', // d0db5393
        'web.checking': '正在从服务器读取 Web 服务器设置…', // 3dc67b18
        'web.unknown': '刚才无法读取 Web 服务器设置。未更改任何内容。请重试。', // 3a54ff9f
        'web.unavailable': '转发网站会将每位访客转到其目标，因此没有 Web 服务器设置。', // d4b3c6c2
        'web.default': '默认', // 21b111cb
        'web.custom': '自定义', // 494ca78f
        'web.saved': '已保存。nginx 已检查新设置，现在正在使用。', // b187e12f
        'web.saveFailed': 'Web 服务器设置未保存。', // 4bc8e932
        'web.progress': '正在保存 {name} 的 Web 服务器设置', // c12e6878
        'web.step.check': '正在检查各项值', // f5d7eec3
        'web.step.save': '正在记录设置', // 2a3af213
        'web.step.web_server': '正在写入 nginx 文件，使用 nginx 检查并重新加载', // b343f649
        'web.step.web_server.note': '如果 nginx 拒绝更改，会将之前的文件放回原处。', // 22001cfe
        'web.index.title': '索引文件', // ffa24e4a
        'web.index.desc': '访客请求文件夹时 nginx 打开的文件。', // fb5d9b72
        'web.index.default': '默认：{files}', // 61f8219c
        'web.index.placeholder': 'index.html index.php', // b57d9a5a
        'web.index.hint': '文件名以空格分隔，按尝试的顺序排列。不能包含文件夹。', // 8afde5f6
        'web.cache.title': '静态文件的浏览器缓存', // b52f3d22
        'web.cache.desc': '访客会将图片、字体、样式和脚本保留这么长时间。页面绝不缓存，因此网站的更改会立即显示。', // d513e154
        'web.cache.off': '已停用', // ca7981b4
        'web.cache.days': '{n}天', // 901bac8a
        'web.cache.day': '1天', // fa665d95
        'web.mime.title': '附加文件类型（MIME）', // e143d5e2
        'web.mime.desc': '添加到 nginx 自己的列表；它已识别的类型会保留。', // 030e9bba
        'web.mime.type': '类型，例如 application/x-example', // dc5c3c1a
        'web.mime.ext': '扩展名，例如 exa exb', // 37358d91
        'web.mime.add': '添加文件类型', // a5d8b68f
        'web.headers.title': '响应标头', // 4857ffa1
        'web.headers.desc': '随网站的每个响应一起发送。HSTS 标头在“安全”›“证书（HTTPS）”中设置。', // 5460060d
        'web.headers.name': '标头，例如 X-Frame-Options', // 28e2090e
        'web.headers.value': '值，例如 SAMEORIGIN', // 11a038fa
        'web.headers.add': '添加标头', // ca1b08e4
        'web.remove': '移除', // c3812fc4
        'web.access.title': '按地址访问', // e37b0ea5
        'web.access.desc': '无论您在此处如何选择，证书都会继续续期。', // ca4f47e3
        'web.access.everybody': '所有人都可以打开网站', // c05a93a0
        'web.access.allow': '仅限以下地址', // 0807cce5
        'web.access.deny': '除以下地址外的所有人', // cea230c6
        'web.access.list': '每行一个 IP 地址或网络，例如 203.0.113.7 或 198.51.100.0/24', // a60b443c
        'web.access.selfNote': '请确保您自己的地址在列表中，否则您自己也无法打开网站。', // 5c6ddeb5
        'web.node.title': '应用的静态文件', // 43a66a25
        'web.node.public': '直接提供 public/ 文件夹', // d50f891b
        'web.node.publicHint': '由 nginx 直接响应应用 public/ 文件夹中的文件，速度更快；其他所有地址转给应用。绝不会提供应用文件夹的其余部分。该文件夹不存在时没有作用。', // 726916ff
        'web.problem.index': '索引文件是由字母、数字、点、短横线和下划线组成的文件名，以空格分隔。', // d46b3bd3
        'web.problem.mime': '每个文件类型需要一个类型（例如 application/x-example）和至少一个扩展名。', // 7f652527
        'web.problem.header': '每个标头需要一个名称（字母、数字和短横线）和一个不含 $ 的单行值。', // 0578ea44
        'web.problem.access': '请至少输入一个 IP 地址或网络，每行一个。', // 96e65179
        'web.directives.title': '附加 nginx 指令', // beb3e3da
        'web.directives.desc': '此网站的 nginx 指令，在提供其内容的位置读取。使用之前会由 nginx 检查；如果 nginx 拒绝，则保留之前的文本。', // 36a8782d
        'web.directives.adminDesc': '由于您是管理员，您的文本会接受语法检查和 nginx 的检查；禁止列表适用于代理商和客户。', // 4f68f330
        'web.directives.customerDesc': '不允许：include、root 和 alias，所有 *_pass、ssl_*，日志和临时路径，disable_symlinks、autoindex、xslt_stylesheet、PHP_VALUE 和 PHP_ADMIN_VALUE，以及此页面上的字段所设置的任何内容。路径必须位于此网站的文件夹内，路径所指的文件必须是那里的真实文件，而不是链接。', // 6757816a
        'web.directives.notApplied': '服务器目前没有使用这些指令：第{line}行（{directive}）已不再允许用于此网站。请更改文本并保存；在此之前，网站在没有这些指令的情况下运行。', // 28ce2c3b
        'web.directives.placeholder': 'location = /old-page {\n    return 301 /new-page;\n}', // 2c8b98ea
        'web.directives.saved': '已保存。nginx 已检查这些指令，现在正在使用。', // ab56ffc8
        'web.directives.progress': '正在保存 {name} 的 nginx 指令', // 02d88d99
        'web.directives.size': '{used}，共 {max} KB', // 2c577e48
        'web.directives.tooLarge': '文本超出允许的大小；请缩短后保存。', // f5a84eaf
        'web.directives.byAdmin': '此网站有由服务器管理员设置的附加 nginx 指令。', // 18fdc52c
        'web.directives.offerOn': '套餐中包含此项的代理商和客户可以使用此输入框。', // 6db5d7c4
        'web.directives.offerOff': '目前只有您可以使用此输入框。您可以将其提供给代理商和客户；每个套餐仍需包含此项。', // ccbf3b60
        'web.directives.offer': '提供给代理商和客户', // 2ea95dc4
        'web.directives.unoffer': '停止提供', // 23de2b31
        'web.directives.offerSaved': '已保存。', // fca046cc
        'web.errors.title': '错误页面', // bf5ff890
        'web.errors.desc': '对于由 nginx 自己响应的错误（文件不存在、文件夹被禁止、应用没有响应），用您自己的页面代替 nginx 的简单页面。文件必须已在网站的文件夹中。自行响应 404 的 PHP 应用会继续如此。', // 1221dd10
        'web.errors.code': '错误', // 54a0e8c1
        'web.errors.path': '页面，例如 /errors/404.html', // 047b4886
        'web.errors.add': '添加错误页面', // becc9b6c
        'web.problem.errorPage': '每个错误页面是此网站的一个 .html 文件，例如 /errors/404.html，每种错误一个。', // ad69f5f9
        'err.WEB_ERROR_PAGE_MISSING': '有一个错误页面尚不在网站的文件夹中。请先上传；未更改任何内容。', // 96ef6be1
        'web.pageCache.title': '页面缓存', // 23b71e17
        'web.pageCache.desc': 'nginx 保留现成的页面，无需运行应用即可响应再次来访的访客，速度快得多。绝不缓存：已登录的访客、任何会话或登录 Cookie、表单（GET 以外的一切），以及应用标记为私有的页面。', // 6b0fc561
        'web.pageCache.on': '缓存此网站的页面', // c5e240a8
        'web.pageCache.minutes': '页面保留多长时间', // 6572d970
        'web.pageCache.keep': '保留{n}分钟', // 8ac90f56
        'web.pageCache.byAdmin': '服务器管理员已为此网站启用页面缓存（页面保留{n}分钟）。', // 07d16c5d
        'web.pageCache.clear': '清除缓存', // d33461e6
        'web.pageCache.clearProgress': '正在清除 {name} 的页面缓存', // c739f3b7
        'web.pageCache.clearStep': '正在清空服务器上的缓存文件夹', // d999a777
        'web.pageCache.cleared': '已清除。访客现在会从应用获得最新页面。', // 6364ebec
        'err.WEB_PAGE_CACHE_OFF': '此网站没有页面缓存，因此没有可清除的内容。', // a04559ac
        'err.WEB_PAGE_CACHE_CLEAR': '缓存没有完全清除。可以放心地再次清除。', // 694023ae
        'logs.keep.title': '日志保留时间', // 66175d61
        'logs.keep.by.subscription': '此网站的轮换日志保留{n}天（为此订阅设置）。', // 40bcdc83
        'logs.keep.by.plan': '此网站的轮换日志保留{n}天（套餐 {plan}）。', // ffbe04df
        'logs.keep.by.server': '此网站的轮换日志保留{n}天（服务器默认值）。', // 711167bf
        'logs.keep.by.system': '系统按自己的规则保留这些日志。', // 15f13b2c
        'logs.keep.bySystem': '系统按自己的规则保留这些日志。', // 15f13b2c
        'logs.keep.systemRule': '系统轮换 nginx 日志的频率为{frequency}，并保留其中{rotate}份；此处设置较短的期限会移除此网站较旧的日志。', // 41bacf52
        'logs.keep.systemUnknown': '无法读取系统的 nginx 日志轮换规则。', // 63fafee4
        'logs.keep.system': '按系统的保留方式', // 42f519c9
        'logs.keep.days': '{n}天', // 901bac8a
        'logs.keep.scope': '适用于', // 6687458b
        'logs.keep.scope.subscription': '此订阅', // 11b5c0a2
        'logs.keep.scope.plan': '套餐 {plan}', // 01e2dfc7
        'logs.keep.scope.server': '此服务器上的每个网站', // 1a6e4dda
        'logs.keep.save': '保存', // 1509f561
        'logs.keep.saved': '已保存。较旧的轮换日志已移除。', // 50df7838
        'logs.keep.progress': '正在更改日志保留时间', // fa617f6d
        'logs.keep.sweep': '正在移除超过期限的轮换日志', // 25b56ba0
        'logs.keep.lost': '响应丢失；页面会重新读取期限。只有在没有显示时才重新保存。', // 8ff184dc
        'err.LOG_RETENTION_INVALID': '不能使用此期限。', // 2fed52e8
        'err.LOG_RETENTION_SWEEP': '已保存，但移除较旧日志的操作没有完成；六小时内会重试。', // cda31677
        'copy.title': '复制此网站', // 7d1a9994
        'copy.desc': '将此网站的文件（如有需要，还可包括其中一个数据库）复制到您管理的另一个网站。此网站只会被读取，其中的内容不会更改。', // c23b4e83
        'copy.notCopyable': '此网站不提供自己的文件（转发或仅 DNS），因此没有可复制的内容。', // 6c7c87c1
        'copy.noTargets': '您没有管理其他可作为复制目标的网站。请先添加域名。', // 7305b480
        'copy.target': '复制到', // c41837eb
        'copy.database': '数据库', // fa7fe671
        'copy.filesOnly': '仅文件', // 4bae1c38
        'copy.withDatabase': '文件和数据库 {name}', // c5065549
        'copy.databaseHint': '数据库会复制到目标网站的新数据库中。其密码在最后显示一次。', // 82cf8fad
        'copy.start': '复制', // e21f935f
        'copy.confirmTitle': '将 {from} 复制到 {to}？', // 98c088db
        'copy.confirmBody': '此网站的文件会复制到 {to}。如果 {to} 已有自己的内容，在替换任何内容之前会再次询问您。', // ca388b12
        'copy.overwriteTitle': '替换 {to} 的内容？', // 6f52ac1f
        'copy.overwriteBody': '{to} 已有内容。会先为其创建完整备份（您可以从“备份”中还原），然后用副本替换其 Web 文件夹。', // 63726312
        'copy.overwrite': '备份并替换', // d1bee63c
        'copy.progress': '正在将 {from} 复制到 {to}', // 68d87c2b
        'copy.step.check': '正在检查两个网站和限制', // 4005b1a3
        'copy.step.backup': '正在先备份目标', // f183f3aa
        'copy.step.database': '正在创建副本的数据库', // 3b7d8855
        'copy.step.files': '正在复制文件（和数据库）', // eaeca7df
        'copy.done': '完成。{to} 现在有了此网站的副本。', // 088f6636
        'copy.doneBackup': '完成。{to} 现在有了此网站的副本。其之前的内容在备份 {backup} 中。', // 63b86d23
        'copy.notEmpty': '{to} 已有内容，因此还没有复制任何内容。', // 1ad8921e
        'copy.lost': '响应丢失，因此尚不清楚 {to} 是否已获得副本。请打开 {to} 检查；只有在没有时才再次复制。', // ba8319bd
        'copy.dbTitle': '副本的数据库（仅现在显示）', // 2f278be5
        'copy.dbNote': '复制所得网站自身的配置仍指向此网站的数据库。请将其改为以下值，使副本使用自己的数据库。', // f976f9cf
        'copy.dbName': '数据库', // fa7fe671
        'copy.dbUser': '用户', // b512d97e
        'copy.dbPassword': '密码', // e7cf3ef4
        'err.SITE_COPY_TARGET': '该网站不能作为复制的目标。', // 7f730951
        'err.SITE_COPY_TARGET_NOT_EMPTY': '目标已有内容。', // 6e9653a9
        'err.SITE_COPY_FAILED': '复制失败。', // 1bb7ab6d
        'err.SITE_COPY_UNKNOWN': '尚不清楚复制是否已完成。', // 5fd29674
        'err.SITE_COPY_DATABASE': '无法复制数据库。', // 41fd525b
        'git.title': '从 Git 部署', // c2a3cae3
        'git.desc': '网站的 Web 文件夹跟随仓库的一个分支。部署以网站自己的账户在网站沙箱中运行；仓库未跟踪的文件（上传的文件）会保留。', // 54a17a79
        'git.repo': '仓库', // 13d6ff07
        'git.repoHint': '公开仓库使用 https://…，私有仓库使用 SSH 地址（git@host:owner/repo.git）和此网站的部署密钥。切勿在地址中输入密码。', // 60969b9b
        'git.branch': '分支', // 52656e81
        'git.build': '每次部署后安装软件包并运行构建脚本（Node.js）', // 1f35730b
        'git.save': '保存', // 1509f561
        'git.deploy': '立即部署', // 67d8af17
        'git.deployTitle': '将 {branch} 部署到 {site}？', // b42ef72b
        'git.deployBody': 'Web 文件夹中受跟踪的文件会替换为该分支的最新版本。', // cf9f1112
        'git.deployBodyBuild': 'Web 文件夹中受跟踪的文件会替换为该分支的最新版本，然后安装软件包并运行构建脚本。之后请重启应用。', // ec42ca86
        'git.progress': '正在部署 {site}', // 7dee7d6e
        'git.step': '正在获取 {branch} 并将其放置到位', // a9beb251
        'git.done': '已部署。', // 045d2288
        'git.failed': '部署因错误而结束；其最后几行如下所示。', // 622289d6
        'git.missingAdmin': '此服务器上未安装 Git，因此没有部署任何内容。请在“组件”中安装 Git，然后重新部署。', // 06d436df
        'git.missingOther': '此服务器上未安装 Git，因此没有部署任何内容。请联系服务器管理员安装 Git，然后重新部署。', // 2601f6a4
        'git.installGit': '安装 Git', // c5caf945
        'git.lastOk': '上次部署成功。', // a3154b1a
        'git.lost': '响应丢失；再次点击“立即部署”会显示同一次部署，不会开始第二次。', // 9cd2d0ad
        'git.key.title': '部署密钥', // 5d5d4dda
        'git.key.desc': '用于 SSH 仓库：请将公钥作为只读部署密钥添加到仓库。私钥从不离开服务器。', // 4ecf3486
        'git.key.none': '此网站还没有部署密钥。', // 4a2db743
        'git.key.make': '创建部署密钥', // 1d62cb67
        'git.key.replace': '创建新密钥', // fbba45d6
        'git.key.makeTitle': '创建部署密钥？', // d5c7a97a
        'git.key.makeBody': '服务器会为此网站创建新的密钥。其公钥部分只显示一次；请将其复制到仓库的部署密钥中。', // 077ca4f5
        'git.key.replaceTitle': '替换部署密钥？', // 799ecf77
        'git.key.replaceBody': '当前密钥在所有添加过它的地方都会失效。请在下次部署之前将新的公钥添加到仓库。', // 469ccce9
        'git.key.progress': '正在创建 {site} 的部署密钥', // eca5e23a
        'git.key.made': '已创建。请立即复制下方的公钥；它不会再次显示。', // e774f241
        'git.key.once': '公钥，仅现在显示：', // 09cc46f2
        'err.GIT_DEPLOY_REFUSED': 'Git 部署拒绝了此操作。', // 17a2948e
        'node.env.title': '环境变量', // aac7246f
        'node.env.desc': '应用从其环境中读取的值。保存会重启正在运行的应用，使其读取这些值。机密值保存后绝不会再次显示。', // 977485a8
        'node.env.key': '名称，例如 DATABASE_URL', // fd7e1d3b
        'node.env.value': '值', // 8e37953d
        'node.env.secret': '机密', // 7e32a729
        'node.env.secretKept': '已保存（已隐藏）。留空表示保留。', // be4d1c93
        'node.env.add': '添加变量', // dcb25ec5
        'node.env.saved': '已保存。应用会读取新值。', // 3383e89f
        'node.env.savedStopped': '已保存。应用会在启动时读取。', // 41d24dbc
        'node.env.progress': '正在保存 {name} 的环境', // 2d76ea87
        'node.env.step.check': '正在检查名称和值', // 49561fbc
        'node.env.step.save': '正在服务器上写入环境文件', // faa2538d
        'node.env.step.unit': '正在使应用使用该文件', // df377f15
        'node.env.step.restart': '如果应用正在运行，则正在重启', // e92dc256
        'node.env.problem': '每个变量需要一个由大写字母、数字和下划线组成的名称，以及一个单行值；新的机密值至少需要{min}个字符。', // 0e1b4232
        'node.env.failed': '环境未保存。', // b3baa7f6
        'node.scripts.title': '软件包脚本', // 0b5347c8
        'node.scripts.desc': '以网站自己的账户在网站沙箱中运行 package.json 中的一个脚本。运行时会显示其输出。', // 85ebe3c7
        'node.scripts.none': 'package.json 中没有脚本。', // f3723955
        'node.scripts.run': '运行脚本', // ce2fe1d4
        'node.scripts.confirm': '运行 {site} 的“{script}”？', // 6e3e8c2a
        'node.scripts.confirmBody': 'npm 以网站的账户在网站沙箱中运行该脚本。不会重启应用。', // 8ec77036
        'node.scripts.progress': '正在 {site} 上运行“{script}”', // 48d67591
        'node.scripts.step': 'npm run {script}', // 3b7f5b9a
        'node.scripts.done': '脚本已完成。', // c3bbb1b8
        'node.scripts.failed': '脚本因错误而结束。其最后几行显示在上方。', // d80dd2f4
        'err.NODE_ENV_REFUSED': '环境未保存。', // b3baa7f6
        'err.NODE_ENV_REFUSED.unit': '这些值已保存在服务器上，但无法写入应用的服务文件，因此没有重启应用，应用也尚未读取它们；如果它正在运行，使用的是启动时的值。请由服务器管理员检查该文件；然后重新保存这些值。', // c4f003cd
        'err.NODE_ENV_REFUSED.restart': '这些值已保存，但无法重启应用，因此尚不清楚它是在使用新值运行、仍在使用之前的值运行，还是已经停止。请使用应用的控件查看，并在那里启动或重启；如果也失败，请联系服务器管理员。', // 7ab683b1
        'err.NODE_ENV_REFUSED.reach_entry': '这些值已保存，但 CelikPanel 无法在此服务器上为应用分配端口，因此没有重启应用，它仍使用之前的值运行。服务器管理员可在“当前问题”中查看原因；在那里更正后，请重新保存这些值。', // 588ae34b
        'node.env.serverSaid': '服务器返回：{message}', // 7bf9a094
        'err.WEB_SETTING_INVALID': '不能使用此值。', // 4bde711e
        'err.WEB_DIRECTIVES_INVALID': '不能使用这些指令。', // fc851b44
        'err.WEB_DIRECTIVES_CLOSED': '附加 nginx 指令未对此网站开放。', // 55d03205
        'err.WEB_SETTINGS_FILE_KEPT': '服务器所有者已手动更改此网站的设置文件，因此 CelikPanel 予以保留，未更改任何内容。', // 531e54f0
        'err.WEB_SETTINGS_NOT_READ': '网站的 nginx 文件已被服务器所有者更改，因此不会读取这些设置。未更改任何内容。', // 7836df92
        'err.WEB_SETTINGS_NGINX_REFUSED': 'nginx 拒绝了此更改。之前的设置会保留，网站照原样运行。', // aba2c056
        'err.WEB_SETTINGS_NGINX_FAILING': '服务器的 nginx 配置本身已无法通过检查，因此没有写入任何内容。必须先由管理员修复。', // abfdcd97
        'err.WEB_SETTINGS_UNAVAILABLE': '此网站没有 Web 服务器设置。', // 8cdfe0ec
    },
    dnsEngine: {
        'dnsEngine.title': '权威 DNS 服务器', // 8c8365f1
        'dnsEngine.subtitle': '选择 PowerDNS 或 BIND。只有一个使用端口 53；另一个保持停止状态以供回滚。', // 872b2811
        'dnsEngine.refresh': '刷新状态', // 3ad232d5
        'dnsEngine.refreshing': '正在刷新 DNS 状态…', // d0d214ca
        'dnsEngine.guard.title': '正在进行 {engine} DNS 更改', // ded0deb5
        'dnsEngine.guard.submitting': '正在应用并确认 DNS 更改。', // bcfd828c
        'dnsEngine.guard.verifying': '正在向服务器确认结果；会自动重试。', // ae2b05f0
        'dnsEngine.guard.navigationLocked': '请保持此页面打开。得到已确认的最终结果后，才能浏览其他页面。', // 6c4dedeb
        'dnsEngine.guard.awaitingPhase': '正在等待服务器接受', // 58a6b76e
        'dnsEngine.guard.awaitingUpdate': '尚未报告', // 53173133
        'dnsEngine.guard.stalledStatus': '正在等待服务器的最新进展', // 160a8301
        'dnsEngine.guard.deadlineStatus': '无法确认 DNS 结果', // 6f8ff879
        'dnsEngine.guard.recoveryStatus': 'DNS 恢复需要处理', // 27b68f20
        'dnsEngine.guard.reconcileDue': 'CelikPanel 已有{minutes}分钟没有确认此更改：在此期间服务器没有记录新的步骤。', // 2a02f037
        'dnsEngine.guard.reconcileOffer': 'CelikPanel 每15秒读取一次状态，不会自行更改任何内容。作为此服务器的管理员，您可以选择“立即检查”：CelikPanel 随后会将其保存的此次更改记录与 DNS 服务实际执行的内容进行比较，如果更改已结束，则关闭该记录。此操作会以您的账户记入日志，不会重新开始更改。', // 9654d108
        'dnsEngine.guard.checkNow': '立即检查', // 2937cffb
        'dnsEngine.guard.reconcileChecked': '检查时间 {time}：更改尚未完成。', // d3667e48
        'dnsEngine.guard.reconcileUnread': '检查时间 {time}，但之后无法读取 DNS 状态。', // 2e368b3b
        'dnsEngine.guard.deadlineDue': 'CelikPanel 已停止自动检查此更改：在没有最终结果的情况下达到了安全限制。', // 78095235
        'dnsEngine.guard.deadlineOffer': '不会自行更改任何内容。作为此服务器的管理员，您可以选择“立即检查”：CelikPanel 随后会将其保存的此次更改记录与 DNS 服务实际执行的内容进行比较，如果更改已结束，则关闭该记录。此操作会以您的账户记入日志，不会重新开始更改。', // c387be9f
        'dnsEngine.guard.awaitingStalled': '服务器在两分钟内没有公布这项操作。每15秒会继续进行只读检查；不要再次开始此更改。', // 6442b81f
        'dnsEngine.guard.deadline': '自动确认在没有得到明确的最终结果的情况下达到了安全限制。目前仍不能浏览其他页面。请重新加载此页面以重新开始只读确认；不要再次开始此更改。', // 34ab7c92
        'dnsEngine.stateUnavailable': '无法确认 DNS 状态。安装和切换操作已停用。', // 547b2ad7
        'dnsEngine.stateInvalid': '服务器返回了不受支持的 DNS 状态。操作仍处于停用状态。', // 276ebd2c
        'dnsEngine.state.unconfigured': '未配置', // dd1841d2
        'dnsEngine.state.ready': '就绪', // 5fa7aac5
        'dnsEngine.state.unmanaged': '检测到不受管理的 DNS', // a6a0107f
        'dnsEngine.stateHeld': '更改暂缓', // 6f9a3b9c
        'dnsEngine.state.conflict': 'DNS 冲突', // 03621deb
        'dnsEngine.state.switching': '正在更改', // 5c04a7b6
        'dnsEngine.state.degraded': '需要处理', // c1ebc781
        'dnsEngine.zoneSummary': '{zones}个区域 · {pending}个待处理 · {dnssec}个 DNSSEC', // 5df3b668
        'dnsEngine.pendingPublication.catchingUp': '{zone}：更改已在此服务器上生效；正在等待辅助 DNS 服务器跟上。无需任何人处理：CelikPanel 会在 {time} 自动重新检查并完成。如果持续如此，请检查辅助 DNS 服务器是否正在运行，以及能否从此服务器通过 TCP 端口 53 访问。', // 47447b32
        'dnsEngine.pendingPublication.automatic': '{zone}：更改已在此服务器上生效，仍在辅助 DNS 服务器上确认。目前无需任何人处理：CelikPanel 会在 {time} 自动重新检查。', // 1f79e437
        'dnsEngine.pendingPublication.automaticSoon': '{zone}：更改已在此服务器上生效，仍在辅助 DNS 服务器上确认。目前无需任何人处理：CelikPanel 稍后会自动重新检查。', // 00e56d2f
        'dnsEngine.pendingPublication.owner': '{zone}：更改已在此服务器上生效，但需要等待服务器管理员处理。该域名的页面会说明该怎么做；CelikPanel 不会自动重试。', // 2eb72d2b
        'dnsEngine.followUp.waits': 'DNS 服务器更改已完成，但其最后一步（在防火墙中放行 DNS，即端口 53，或使接管的 PowerDNS 的区域保持一致，然后检查组件）正在等待，因为此服务器上仍在进行另一项更改或软件包管理器仍在运行。在此之前，从外部查询 DNS 可能得不到预期的响应。无需任何人处理：服务器空闲后，CelikPanel 会自动完成此步骤；点击此卡片上的“刷新状态”会立即尝试。', // d76d7e79
        'dnsEngine.followUp.pending': 'DNS 服务器更改已完成，但其最后一步（在防火墙中放行 DNS，即端口 53，或使接管的 PowerDNS 的区域保持一致，然后检查组件）没有完成，因此从外部查询 DNS 可能得不到预期的响应。由谁处理：服务器管理员。下一步：点击此卡片上的“刷新状态”；它会重新运行该步骤，完成后卡片会显示。如果仍是如此，“组件”会显示问题所在。', // 70195559
        'dnsEngine.followUp.refused': '新的 DNS 服务器更改没有开始，未更改任何内容；请在此项完成后重新开始。', // 47f4e63e
        'dnsEngine.pendingPublication.held': '其他 DNS 更改已保存，会在此项完成后发布。', // 9cf44d88
        'dnsEngine.pair.primaryWaiting': '主服务器有效 · 正在等待辅助服务器证实目录完全一致', // be02994c
        'dnsEngine.pair.primaryReady': '主服务器和辅助服务器均已确认', // b8fc03f6
        'dnsEngine.pair.secondaryReadOnly': '单向辅助服务器 · 已停用本地发布', // 8ed4cf05
        'dnsEngine.pair.secondaryReady': '辅助服务器已确认 · 区域来自主服务器', // db462a15
        'dnsEngine.pair.secondaryWaiting': '辅助服务器 · 正在等待主服务器的目录', // 30588ae2
        'dnsEngine.pair.roleUnresolved': '无法确认配对角色', // a5f93713
        'dnsEngine.engine.pdns.description': '由面板管理的 PowerDNS，使用 SQLite 发布区域，并支持配对服务器拓扑。', // 1828e249
        'dnsEngine.engine.bind.description': '由面板管理的 BIND 权威 DNS。每次更改之前，由服务器确认是否可用。', // 894b7915
        'dnsEngine.status.active': '有效', // 92340695
        'dnsEngine.status.installed_standby': '已安装，备用', // 28e48c01
        'dnsEngine.status.available': '可用', // e6744473
        'dnsEngine.status.unmanaged': '不受管理', // 4b8d64fa
        'dnsEngine.status.conflict': '冲突', // 014659ab
        'dnsEngine.reviewInstall': '查看安装', // f7d90f63
        'dnsEngine.reviewSwitch': '查看切换', // fd67d8fb
        'dnsEngine.reviewAdopt': '查看接管', // b719bffc
        'dnsEngine.reviewReconfigure': '查看辅助服务器配置', // 07095456
        'dnsEngine.reviewReinstall': '重新安装当前的 DNS 服务器', // 5289fe78
        'dnsEngine.activeNow': '正在提供 DNS', // 2a774cb0
        'dnsEngine.resolveConflict': '请先解决冲突', // 1744c947
        'dnsEngine.reviewSafety': '查看操作绝不会更改服务器。它会向服务器端请求准确的预览；安装、接管、重新配置或切换都需要另行确认。', // f0cdbb94
        'dnsEngine.topologyEditorTitle': 'DNS 身份与拓扑', // bccf3d82
        'dnsEngine.topologyEditorBind': 'BIND 必须先恢复到已确认的就绪状态，才能编辑其独立的 DNS 身份。', // b6468808
        'dnsEngine.topologyEditorSwitching': '服务器正在更换 DNS 程序时，DNS 身份的更改会被锁定。', // c6dcd494
        'dnsEngine.topologyEditorUnsafe': '在解决不受管理、冲突或异常的 DNS 状态之前，DNS 身份的更改会被锁定。', // 42fc4d35
        'dnsEngine.topologyEditorUnconfigured': '必须先保存 DNS 身份，才能查看首次 BIND 或 PowerDNS 安装。', // d3a5cb39
        'dnsEngine.manualRecoveryTitle': '无法确认 DNS 所有权', // 1334b4d1
        'dnsEngine.manualRecoveryDescription': 'CelikPanel 在此服务器上检测到 DNS，但无法证实其有效配置由面板管理。请在 CelikPanel 之外检查并更正现有的 DNS 服务，然后使用“刷新状态”。在确认所有权之前，DNS 身份以及所有安装、接管、重新配置或切换操作都会保持锁定。', // 38cf072d
        'dnsEngine.heldTitle': '一项中断的更改正使此服务器处于暂缓状态', // ea735374
        'dnsEngine.identity.stageTitle': '安装之前准备 DNS 身份', // 117df6d9
        'dnsEngine.identity.stageDescription': '请先保存一对域名服务器、此服务器的角色以及关联服务器的分配。此步骤不会安装、启动或发布 DNS 服务器。下方的 BIND 或 PowerDNS 安装会应用并确认与保存内容完全一致的方案。', // ef6c5d09
        'dnsEngine.identity.takeoverStageTitle': '接管此 DNS 服务器之前准备 DNS 身份', // 59282b98
        'dnsEngine.identity.takeoverStageDescription': '请先保存一对域名服务器、此服务器的角色以及关联服务器的分配。此步骤不会接管、启动或更改此服务器上已有的 DNS 服务器。下方的接管操作会应用并确认与保存内容完全一致的方案。', // b899d7e9
        'dnsEngine.identity.legacyReconfigureTitle': '将现有的 PowerDNS 准备为单向辅助服务器', // 7905a9c8
        'dnsEngine.identity.legacyReconfigureDescription': '请先保存准确的配对身份。之后经过查看的操作会为现有的空 PowerDNS 数据库和配置创建快照，直接将其重新配置为辅助服务器，重启它，并证实主服务器的目录。不会使用临时的 DNS 程序。', // 2a68e698
        'dnsEngine.identity.legacyPairedDirect': '将这个现有的 PowerDNS 直接配置为只读的辅助服务器。其数据库和配置受精确的回滚快照保护。', // 55f8185e
        'dnsEngine.identity.stageAction': '保存 DNS 身份方案', // 2a965bdc
        'dnsEngine.identity.stageSavedAction': 'DNS 身份方案已保存', // 88982ddf
        'dnsEngine.identity.stageSuccess': 'DNS 身份方案已保存。您现在可以查看下方的 DNS 服务器操作。', // 889f972a
        'dnsEngine.identity.stageInvalid': '服务器没有确认 DNS 身份已准备好。未作任何假定；重试之前请先刷新。', // e8a2b0ff
        'dnsEngine.identity.stageDraft': '此草稿尚未提供 DNS。请先保存，然后查看并明确开始下方的 DNS 服务器安装。', // ef2d5f65
        'dnsEngine.identity.reviewLocked': '查看 DNS 服务器的安装或重新配置之前，请先保存上方准确的 DNS 身份方案。', // 77ca421a
        'dnsEngine.identity.bindReady': '受管理的 BIND 已就绪', // 2d55ed12
        'dnsEngine.identity.bindPairedUnsupported': '请先建立配对身份。配对后，每台服务器都可以独立使用 BIND 或 PowerDNS。', // f7661a54
        'dnsEngine.identity.pairedTitle': '已确认的配对身份', // d81cdbc1
        'dnsEngine.identity.pairedLocked': '此身份由两台服务器共用，在配对有效期间保持不变。每台服务器可以独立选择 PowerDNS 或 BIND。', // b990dfa6
        'dnsEngine.reviewTitle': '查看 {engine} 更改', // 1c321baf
        'dnsEngine.reviewDescription': '这是只读预览。明确开始操作之前，请检查每项影响和阻碍。', // 0533f6e9
        'dnsEngine.reviewLoading': '正在确认软件包、区域、拓扑、DNSSEC 和端口 53…', // bb1e5aee
        'dnsEngine.previewFailed': '无法加载 DNS 更改预览。未更改任何内容。', // 363e0c20
        'dnsEngine.previewInvalid': '无法确认 DNS 更改预览。未更改任何内容。', // 0d9ab738
        'dnsEngine.preview.action': '操作', // 0f044feb
        'dnsEngine.preview.zones': '区域', // a53aa373
        'dnsEngine.preview.pending': '待处理区域', // 640d4aa6
        'dnsEngine.preview.dnssec': 'DNSSEC 区域', // f819213c
        'dnsEngine.preview.topology': '拓扑', // ce0355be
        'dnsEngine.preview.downtime': '预计中断', // b2b85536
        'dnsEngine.action.install': '安装并启用', // 6479e23d
        'dnsEngine.action.switch': '切换当前服务器', // 58bcbee6
        'dnsEngine.action.adopt': '接管现有安装', // 8c506415
        'dnsEngine.action.reconfigure': '将现有 PowerDNS 重新配置为辅助服务器', // f14aaa97
        'dnsEngine.action.reinstall_active': '重新安装当前的 DNS 服务器', // 5289fe78
        'dnsEngine.action.adopt_unmanaged': '接管现有的 DNS 服务器', // 09138df3
        'dnsEngine.topology.unconfigured': '未配置', // dd1841d2
        'dnsEngine.topology.standalone': '独立', // c697bed3
        'dnsEngine.topology.paired': '配对服务器', // 11e6ff9e
        'dnsEngine.noDowntimeExpected': '预计无中断', // b386cd7f
        'dnsEngine.downtimeSeconds': '最多{seconds}秒', // bd9fb5aa
        'dnsEngine.impactsTitle': '服务器将执行的操作', // eeea40b2
        'dnsEngine.impact.installTarget': '安装目标 DNS 软件包及其由面板管理的配置。', // 34b09898
        'dnsEngine.impact.validateTarget': '在提供流量之前，验证完整的目标配置。', // d3e5868a
        'dnsEngine.impact.publishZones': '将面板当前的区域发布到目标 DNS 服务器。', // fb362e0b
        'dnsEngine.impact.stopSource': '只有在目标就绪之后，才停止当前的 DNS 服务器。', // c1f1919a
        'dnsEngine.impact.startTarget': '在 TCP 和 UDP 端口 53 上启动目标服务器并进行确认。', // cdba0082
        'dnsEngine.impact.briefInterruption': '最终切换期间，DNS 响应可能会短暂不可用。', // 29ed0754
        'dnsEngine.impact.keepStandby': '之前的软件包保持安装但停止运行，以供回滚。', // f13473cd
        'dnsEngine.impact.adoptExisting': '确认现有的由面板管理的安装，并将其登记为当前的权威 DNS。', // 8138d5b6
        'dnsEngine.impact.replaceExisting': '在精确的回滚快照保护下，替换已确认为空的 PowerDNS 运行数据库和受管理的配置。', // 9f7e94e9
        'dnsEngine.impact.restartTarget': '重启一次 PowerDNS，使新的辅助服务器配置生效。', // 49129623
        'dnsEngine.impact.configureSecondary': '只登记为主服务器目录的接收方；此辅助服务器无法创建或发布面板本地的区域。', // 5f072521
        'dnsEngine.impact.replaceForeignConfig': '用 CelikPanel 的配置替换此 DNS 服务器的现有配置，并保留快照，回滚时可精确还原。', // e9e851a9
        'dnsEngine.impact.reloadTarget': '就地重新加载正在运行的服务器，使其采用新配置；期间它会持续响应。', // d1f964fe
        'dnsEngine.impact.keepUnknownZones': '此服务器目前响应而 CelikPanel 不了解的区域会继续得到响应，但 CelikPanel 不会管理它们。', // 03b2470c
        'dnsEngine.impact.unknown': '服务器报告了一项附加的受管理更改；请更新或重新加载面板以查看准确说明。', // d49e3035
        'dnsEngine.blockersTitle': '无法开始操作', // 1863e4d0
        'dnsEngine.blocker.identityRequired': '安装、接管或重新配置权威 DNS 之前，请先保存上方的 DNS 身份和拓扑。', // 17826ffc
        'dnsEngine.blocker.pairedTopology': '目标 DNS 程序不支持此服务器的配对 DNS 拓扑。', // 123e07cd
        'dnsEngine.blocker.dnssec': '有一个或多个区域使用了目标 DNS 程序无法安全管理的 DNSSEC。', // 873181f8
        'dnsEngine.blocker.pendingZones': '区域发布仍在等待中。请等待每个区域都更新到最新。', // d2d149ba
        'dnsEngine.blocker.operationRunning': '服务器上正在进行另一项操作。', // a2d15da4
        'dnsEngine.blocker.unmanaged': '必须先检查不受管理的 DNS 服务器或配置。', // 133281f7
        'dnsEngine.blocker.mutationsHeld': '在一项中断的操作得到解决之前，此服务器会暂缓所有更改。DNS 程序本身可能正常；暂缓期间，面板无法接管它。', // 0c1360ff
        'dnsEngine.blocker.portConflict': '另一个进程正在使用 TCP 或 UDP 端口 53。', // b894b3d4
        'dnsEngine.blocker.sourceDegraded': '当前的 DNS 服务器状态异常；请在切换之前先使其恢复。', // d2207176
        'dnsEngine.blocker.targetUnavailable': '目标 DNS 服务器在此操作系统上不可用。', // 39b5d511
        'dnsEngine.blocker.pdnsPrimarySwitchPaused': '在完成原生的目录和回滚支持之前，暂不提供将 PowerDNS 用作一对 DNS 服务器中的主服务器。请让当前的 DNS 服务器继续运行，并查看其他 DNS 程序或拓扑方案。', // eaede0a0
        'dnsEngine.blocker.bindSourcePdnsSwitchUnsupported': '此版本不支持将正在运行的 BIND 服务器切换到 PowerDNS：如果切换中断，将没有独立于 Agent 的恢复途径。BIND 会继续提供服务；未更改任何内容。要使用 PowerDNS，请将其安装在还没有 DNS 程序的服务器上，或等待注明支持此切换的版本。', // 9b63c127
        'dnsEngine.blocker.pdnsUntestedSystem': 'PowerDNS 尚未在此服务器的系统上测试过，因此不会在此处安装。当前的 DNS 服务器会继续响应；未更改任何内容。在此系统上，请使用 BIND 提供 DNS。', // fa37e913
        'dnsEngine.blocker.pdnsArchSetupOnly': '在 Arch Linux 上，PowerDNS 只能安装在还没有 DNS 软件的服务器上，作为主 DNS 服务器或辅助 DNS 服务器（与服务器设置的方式相同）。在此版本中，Arch Linux 上不提供将现有 DNS 服务器改为 PowerDNS，也不提供重新安装或重新配置 PowerDNS。当前的 DNS 服务器会继续响应；未更改任何内容。要进行此更改，请使用 BIND 或 Debian 13 服务器。', // 612b91b6
        'dnsEngine.blocker.agentIncompatible': '面板和 Agent 提供的 DNS 程序功能不一致。请完成两者的更新，然后刷新。', // d5feb878
        'dnsEngine.blocker.alreadyActive': '所选的 DNS 服务器已经是当前服务器。', // 1e233a56
        'dnsEngine.blocker.staleRevision': '此页面加载之后，DNS 状态发生了变化。请刷新并重新查看。', // 4332edae
        'dnsEngine.blocker.optionsUnadoptable': '此服务器中，CelikPanel 所管理的一项设置采用了 CelikPanel 无法接管的写法。其名称、文件和行号见下方。', // dd1a9cd5
        'dnsEngine.blocker.viewsUnadoptable': '此服务器的 DNS 配置分为多个视图（view）。CelikPanel 还不能管理以这种方式配置的服务器。其名称、文件和行号见下方。', // d5f432e7
        'dnsEngine.blocker.configUnreadable': 'CelikPanel 无法读取此服务器的全部 DNS 配置，因此无法证实它是可以管理的服务器。其名称、文件和行号见下方。', // 40c789c7
        'dnsEngine.blocker.unknown': '服务器报告了未知的阻碍。请刷新或更新面板。', // 66298467
        'dnsEngine.downtimeAcknowledgement': '我了解在此更改期间，权威 DNS 可能会短暂不可用。', // 1693a3df
        'dnsEngine.adoption.title': '此服务器上已有一个不是由 CelikPanel 安装的 DNS 服务器。', // 12608d3e
        'dnsEngine.adoption.body': '接管会将其配置替换为 CelikPanel 的配置，并将其启动。它目前响应而 CelikPanel 不了解的区域会继续得到响应，但 CelikPanel 不会管理它们。', // 3119d600
        'dnsEngine.adoption.acknowledgement': '我了解 CelikPanel 会替换此 DNS 服务器的配置并将其启动，并且它目前响应而 CelikPanel 不了解的区域会继续得到响应，但不由 CelikPanel 管理。', // 8023c76c
        'dnsEngine.adoption.titleRunning': '此服务器正在运行一个不是由 CelikPanel 安装的 DNS 服务器。', // 51e77503
        'dnsEngine.adoption.bodyRunning': '接管会将其配置替换为 CelikPanel 的配置，并就地重新加载，因此期间它会持续响应。它目前响应而 CelikPanel 不了解的区域会继续得到响应，但它们保留在此服务器自己的文件中，CelikPanel 不会管理它们；此外，CelikPanel 的设置（不提供递归查询，不允许区域传送）此后适用于整台服务器。', // db95ad03
        'dnsEngine.adoption.acknowledgementRunning': '我了解 CelikPanel 会替换此 DNS 服务器的配置并将其重新加载，并且它目前响应而 CelikPanel 不了解的区域会继续得到响应，但不由 CelikPanel 管理。', // d0dc521d
        'dnsEngine.adoption.settingsTitle': 'CelikPanel 接管的设置', // bc80e6cd
        'dnsEngine.adoption.settingsIntro': '此服务器在 {file} 中设置了这些内容。此后由 CelikPanel 管理，回滚会将该文件完全恢复为今天的样子。', // 6f3190ed
        'dnsEngine.adoption.settingsNow': '当前', // fe18013d
        'dnsEngine.adoption.settingsAfter': '之后', // 7b68fe55
        'dnsEngine.adoption.settingsUnchanged': '值相同，没有变化', // 330c723d
        'dnsEngine.adoption.settingsLine': '第{line}行', // 29e158ea
        'dnsEngine.adoption.refusalTitle': 'CelikPanel 无法按现状接管此服务器', // 66bdefb5
        'dnsEngine.adoption.refusal.nested_scope': '{directive} 设置在 {file} 第{line}行的另一个块中。CelikPanel 只接管直接写在 options 块中的设置。请将其移到那里或将其删除，然后重新查看此更改。', // 3384cec6
        'dnsEngine.adoption.refusal.not_a_statement': '{directive} 出现在 {file} 第{line}行，CelikPanel 无法将其作为独立的设置读取。请在 options 块中将其单独写成一行，或将其删除，然后重新查看此更改。', // 1170f659
        'dnsEngine.adoption.refusal.unterminated': '{file} 第{line}行的 {directive} 在 options 块中没有结尾的分号，因此 CelikPanel 无法判断它在哪里结束。请更正或将其删除，然后重新查看此更改。', // a41e5922
        'dnsEngine.adoption.refusal.unknown': '{file} 第{line}行的 {directive} 采用了 CelikPanel 无法接管的写法。请将其简化或删除，然后重新查看此更改。', // e3f81a12
        'dnsEngine.adoption.viewsTitle': 'CelikPanel 还不能管理此服务器', // a9a87bb1
        'dnsEngine.adoption.views.declared': '此服务器通过视图（view）响应：{file} 在第{line}行声明了一个。BIND 允许视图覆盖 CelikPanel 所管理的设置，并且一旦存在视图，每个区域都必须位于某个视图中，这样 CelikPanel 就会声称管理自己并不控制的设置。对视图的支持已在计划中。在此之前，请接管区域和设置未分为视图的服务器，或从 {file} 中删除视图，然后重新查看此更改。', // e0f7d332
        'dnsEngine.adoption.views.unreadable': 'CelikPanel 无法读取此服务器在 {file} 第{line}行所包含的配置，因此无法判断服务器是否通过视图（view）响应；而视图会覆盖 CelikPanel 所管理的设置。请使该文件可以读取，或删除包含它的那一行，然后重新查看此更改。', // e9c933fc
        'dnsEngine.requestIDFailed': '无法创建安全的操作编号。未更改任何内容。', // 8d5dd3bf
        'dnsEngine.recoveryUnavailable': '此标签页无法保存恢复数据。未更改任何内容。', // d5fcf204
        'dnsEngine.switchFailed': 'DNS 更改没有开始。重试之前请先刷新状态。', // bf3aad87
        'dnsEngine.switchAppliedNeedsRefresh': 'DNS 更改已应用，但后续步骤尚未完成。继续之前，请确认或刷新 DNS 状态。', // 0a28ed1b
        'dnsEngine.switchPartialUnverified': '操作只完成了一部分，且未证实有任何 DNS 更改。继续之前，请先确认 DNS 状态。', // fb8c25bd
        'dnsEngine.switchAmbiguous': '在得知结果之前连接已中断。继续之前，请先确认当前的 DNS 状态。', // 325f0e26
        'dnsEngine.switchCompleted': 'DNS 更改已完成并得到确认。', // e1aec19a
        'dnsEngine.operation.title': 'DNS 操作', // b4c7272d
        'dnsEngine.operation.status.running': '服务器正在应用此更改。', // 4071b9b7
        'dnsEngine.operation.status.rolling_back': '服务器正在恢复到之前已确认的状态。', // 8b38998a
        'dnsEngine.operation.status.recovery_required': '服务器上的操作已结束，但面板仍需确认或恢复 DNS 状态。', // 7b2ce3ec
        'dnsEngine.operation.status.succeeded': '更改已完成并得到确认。', // 9bb6b6be
        'dnsEngine.operation.status.rolled_back': '更改没有提交；已恢复到之前已确认的状态。', // 3aeea67f
        'dnsEngine.operation.status.failed': '更改失败，需要处理。', // c281f8b5
        'dnsEngine.operation.autoTracking': '自动更新', // 64f4adcb
        'dnsEngine.operation.target': '目标服务器', // 41d270d7
        'dnsEngine.operation.phase': '当前阶段', // 44c03cec
        'dnsEngine.operation.elapsed': '已用时间', // 4bbe7283
        'dnsEngine.operation.updated': '上次更新', // b36e466c
        'dnsEngine.operation.id': '操作 ID', // 05a6857f
        'dnsEngine.operation.lastError': '上次错误：', // af73af02
        'dnsEngine.operation.phase.planned': '已计划', // fb6f7c93
        'dnsEngine.operation.phase.staging': '正在准备', // cf1aa6cc
        'dnsEngine.operation.phase.staged': '已准备', // 37932e60
        'dnsEngine.operation.phase.activating': '正在安装并启用', // c16102c4
        'dnsEngine.operation.phase.verifying': '正在确认 DNS 服务', // ef42f9fb
        'dnsEngine.operation.phase.rolling_back': '正在恢复到之前的状态', // d977b444
        'dnsEngine.operation.phase.committed': '已提交', // dd906185
        'dnsEngine.operation.phase.rolled_back': '已回滚', // 71592236
        'dnsEngine.operation.phase.failed': '失败', // 031a8f0f
        'dnsEngine.operation.elapsedSeconds': '{seconds}秒', // ae1a4a1e
        'dnsEngine.operation.elapsedMinutes': '{minutes}分钟', // e1bded87
        'dnsEngine.operation.elapsedHours': '{hours}小时{minutes}分钟', // f0fefa11
        'dnsEngine.operation.trackingReadFailed': '自动跟踪无法确认最新的 DNS 状态。上次已确认的操作保持锁定，跟踪会自动重试。', // ee1efa72
        'dnsEngine.operation.trackingDelayed': '此操作所用时间比预期长。每15秒会继续自动跟踪；不要再次开始此更改。', // b62983ba
        'dnsEngine.trackingReconcileFailed': '面板无法将此操作与服务器的状态核对一致。会继续显示最后保存的阶段；不要再次开始此更改。', // 6680b3e2
        'dnsEngine.starting': '正在启动…', // bbe5fc3b
        'dnsEngine.confirm': '开始此 DNS 更改', // 8127cf8a
    },
};
