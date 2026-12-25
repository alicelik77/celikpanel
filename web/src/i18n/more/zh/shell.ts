// Written by scripts/translations.mjs; do not edit by hand.
export const shell: Record<string, string> = {
    'app.name': 'CelikPanel', // e5b380d6
    'recovery.checkingTitle': '正在检查面板访问', // 511b6285
    'recovery.checkingHelp': '正在确认您的会话和面板的就绪状态。此检查不会在服务器上启动任何操作。', // f0cea365
    'recovery.authTitle': '无法检查您的会话', // 6231b8af
    'recovery.authHelp': 'CelikPanel 目前无法确认您的会话。此页面会自动重新检查，您也可以立即检查。在会话和面板访问得到确认之前，管理功能保持关闭。', // ad8ca77a
    'recovery.startingTitle': '面板正在启动', // ed84b980
    'recovery.startingHelp': '服务器正在准备面板访问。此页面会自动检查是否就绪。', // 0b4bc029
    'recovery.availabilityTitle': '无法检查面板是否就绪', // 7a05219b
    'recovery.availabilityHelp': '您的会话已确认，但面板是否就绪尚不清楚。此页面会自动重新检查，服务器确认面板就绪并可以访问后即会打开。您也可以立即检查或重新加载页面。', // f63c735e
    'recovery.handoverTitle': '初始设置期间，面板会重启一次', // edf2c156
    'recovery.handoverHelp': '初始设置已为 {host} 的面板访问启用加密保护，面板会重启一次以开始使用新证书。初始设置在服务器上继续进行。此页面会自动检查，并在面板就绪后打开；您无需任何操作。', // be736734
    'recovery.handoverAddress': '您也可以通过面板的安全地址继续：', // 1a46377d
    'recovery.licenseTitle': '无法检查许可证状态', // c1495017
    'recovery.licenseHelp': '无法获取许可证检查结果。这并不说明您的许可证缺失或已过期。此页面会自动重新检查，服务器确认访问后，管理功能即会开放。您也可以立即检查。', // 3dab56cf
    'recovery.licenseOfflineEndedTitle': '许可证检查逾期：管理功能已暂停', // 7750c2e0
    'recovery.licenseOfflineEndedHelp': '此服务器已超过7天未能连接到许可证服务（celikpanel.net）。这并不表示您的许可证已被移除或已过期；网站、邮件、DNS 和计划任务仍在运行。服务器管理员应确保此服务器能够打开 https://celikpanel.net（端口 443 的出站 HTTPS，以及正常工作的 DNS），然后重新检查。检查一旦成功，管理功能立即开放；此页面也会自动重新检查。', // 3582f38e
    'recovery.licenseClockBehindTitle': '此服务器的时钟不正确：管理功能已暂停', // 62edea8a
    'recovery.licenseClockBehindHelp': '此服务器的时钟早于上次许可证检查的时间，或者曾被调回。网站、邮件、DNS 和计划任务仍在运行。服务器管理员应启用时间同步（例如：timedatectl set-ntp true）或校正时钟，然后重新检查。', // e5e79cfb
    'recovery.bundleTitle': '无法加载面板界面', // 00d8b46d
    'recovery.bundleHelp': '重新加载 CelikPanel 以载入当前界面。您的操作 ID 会保留。此恢复视图可以读取同一操作，而不会再次启动它。', // 2518884b
    'recovery.retry': '检查面板访问', // 85f79c01
    'recovery.checking': '正在检查…', // ec963ffc
    'recovery.operationTitle': '更新与恢复状态', // 7a17ae68
    'recovery.noOperation': '此浏览器中没有保存更新的操作 ID。没有准确的 ID，此页面无法对应到某次更新的结果。', // 09841284
    'recovery.operationId': '操作 ID', // 05a6857f
    'recovery.observationUnavailable': '无法读取最新状态，系统会自动重新读取。如果下方显示了状态，那是最后一次确认的状态，并不证明操作仍在进行。请勿启动第二次更新。', // 8a7b0054
    'recovery.observedAt': '最后一次确认的状态', // 12ae3fcf
    'recovery.previousFailure': '之前记录的失败', // 99383f28
    'recovery.checkStatus': '检查此操作', // 6378818d
    'recovery.phase.accepted': '更新请求已记录', // ebe42e99
    'recovery.phase.running': '最后记录的步骤：更新进行中', // 70e8a7c6
    'recovery.phase.recovering': '最后记录的步骤：恢复进行中', // ac2a61c2
    'recovery.phase.recovered': '回滚已确认', // e00ede9e
    'recovery.phase.succeeded': '更新已确认', // 0e286b01
    'recovery.phase.failed': '更新失败', // ee51964d
    'recovery.phase.recovery_required': '恢复需要处理', // cff0ef5f
    'recovery.next.accepted': '服务器已记录此请求。此页面会自动检查同一操作，不会重复提交。', // 18bd061e
    'recovery.next.running': '服务器最近一次报告正在执行此更新。请等待下一个记录的结果；检查此页面不会重新启动更新。', // c9cd6286
    'recovery.wait.initializing': '最后记录的步骤：正在等待操作系统初始化', // 607b6d86
    'recovery.wait.starting': '最后记录的步骤：正在等待服务器完成启动', // 2e1ad8d3
    'recovery.wait.stopping': '最后记录的步骤：正在等待操作系统完成停止', // 545bc200
    'recovery.automatic.pausedTitle': '最后记录的状态：自动恢复已暂停', // c1627ca8
    'recovery.automatic.pausedHelp': '三次自动恢复尝试均已用完，未得到已确认的结果。自动恢复不会再次尝试。需要服务器所有者处理。', // 599e28e1
    'recovery.automatic.cause.panel_start_unverified': '更新已应用，但新版本的面板未能启动，完成更新的重试次数也已达到上限。服务器所有者应在服务器上使用 sudo journalctl -u celikpanel-panel -n 50 查看面板日志。在消除该原因之前，重试只会重复同样的启动过程。到了这一步，不支持返回上一个版本。', // 86148175
    'recovery.automatic.cause.update_finishing_scheduler': '新版本已安装并正在运行，但自动尝试之后，仍未能确认证书自动续期（Certbot）已重新启用，因此在此操作完成之前，续期可能处于停用状态。恢复日志会说明受阻的原因，例如更新期间有人更改了 certbot.timer。', // d9fa91d1
    'recovery.automatic.cause.candidate_panel_startup_check_failed': '在启用任何内容之前，新版本的面板未通过启动检查，自动返回上一个版本的过程也未完成。恢复日志会显示受阻的原因；重试会继续同一次返回上一个版本的过程。', // 443aeeab
    'recovery.automatic.inspect': '在此服务器上打开终端并查看恢复日志（如果您以 root 身份登录，请省略 sudo）：', // 988b7b24
    'recovery.automatic.resume': '先解决日志中报告的原因，然后使用该日志中为此操作显示的一次性重试命令。它会继续现有的恢复。此页面会检查其结果；检查或重新加载页面不会重新启动恢复。', // 2fd5616f
    'recovery.automatic.retryTitle': '最后记录的状态：自动恢复将再次尝试', // 53f75932
    'recovery.automatic.retryHelp': '上一次自动恢复尝试未完成。服务器会自动再次尝试同一操作，通常在上一次尝试结束约30秒后进行，总共最多三次。现在无需任何操作：只有自动恢复暂停时，才需要服务器所有者处理。此页面会检查结果；检查或重新加载页面不会启动任何操作。', // f7427c25
    'recovery.automatic.renewal': '为进行此更新，已停止证书自动续期（Certbot）。恢复日志会说明它是已恢复到更新前的状态，还是在此操作完成之前保持停止。', // 658a432f
    'recovery.automatic.renewalOff': 'Certbot 续期在此更新之前就已停用；并非更新将其停止。', // 9b879df4
    'recovery.automatic.pausingTitle': '最后记录的状态：自动恢复正在完成最后一次尝试', // 3dbeb4ec
    'recovery.automatic.pausingHelp': '已没有剩余的自动尝试。大约一分钟内，服务器会记录暂停状态，并给出下一步和重试命令；在此之前无需任何操作。', // 110a890b
    'recovery.reason.update_preflight_refused': '在进行任何更改之前，已因只读检查而停止', // 331ce60c
    'recovery.automatic.cause.recovery_runtime_preflight_failed': '更新在只读检查阶段停止，已安装的版本尚未更改；这种停止无需恢复。', // 5ba27f4c
    'recovery.reason.recovery_runtime_preflight_failed': '更新在只读检查阶段停止，已安装的版本尚未更改', // 88c38628
    'recovery.failure.recovery_runtime_preflight_failed.stopped': '更新在只读检查阶段停止，尚未更改已安装的版本，也未停止任何服务。服务器继续运行原有版本，此操作不会再有其他动作。原因与此更新一起显示在面板的更新页面上；只有当原因指出此服务器上的某种情况时，才需要服务器所有者处理。再次启动更新是安全的。', // 6ab6de9f
    'recovery.wait.next': '等待期间无需任何操作。操作系统就绪后，服务器的恢复定时器会重新检查同一操作。恢复尚未完成；此页面会自动检查其结果。', // bb0138f1
    'recovery.next.recovering': '服务器最近一次报告正在自动恢复。请等到恢复结果得到确认后，再启动其他操作。', // 6baef990
    'recovery.next.recovered': '服务器已确认恢复到上一个版本。请重新加载 CelikPanel 以检查面板访问。', // bdb911a3
    'recovery.next.succeeded': '服务器已确认此更新。请重新加载 CelikPanel 以载入已安装的界面。', // 2e5c5ad3
    'recovery.next.failed': '服务器所有者需要使用此操作 ID 查看更新日志。请保留该 ID，并在重试更新之前检查恢复结果。', // f1519ed5
    'recovery.next.recovery_required': '服务器所有者需要查看此操作的恢复日志。请保留操作 ID；在恢复得到确认之前，请勿启动其他更新。', // 5513f9ff
    'recovery.reason.update_failed': '更新失败', // e58282fd
    'recovery.reason.recovery_failed': '恢复失败', // f8ec24c5
    'recovery.reason.recovery_incomplete': '恢复尚未确认', // 0f7c4993
    'recovery.reason.candidate_panel_startup_check_failed': '新版本的面板未通过启动检查', // 53ab6616
    'recovery.reason.panel_start_unverified': '更新后，新版本的面板未启动', // 1348e9a7
    'recovery.reason.update_finishing_scheduler': '首次尝试未能确认证书自动续期已重新启用', // a4103e38
    'recovery.failure.candidate_panel_startup_check_failed.returning': '在启用任何内容之前，新版本的面板未通过启动检查。服务器正在自动返回上一个版本；无需在服务器上进行任何操作。此页面会检查同一操作，直到得到已确认的结果。', // 88c59f61
    'recovery.failure.candidate_panel_startup_check_failed.recovered': '在启用任何内容之前，新版本的面板未通过启动检查，因此服务器已自动返回上一个版本。上一个版本继续运行，无需在服务器上进行任何操作。报告此问题时，请附上更新页面中为此更新显示的原因行。', // 950d31e6
    'recovery.failure.panel_start_unverified.pending': '更新已应用，但新版本的面板未能启动。服务器所有者应在服务器上使用 sudo journalctl -u celikpanel-panel -n 50 查看面板日志。系统会自动重试完成更新，直到达到上限；此后，恢复日志会显示一次性重试命令。到了这一步，不支持返回上一个版本。', // d0dbcf78
    'recovery.failure.update_finishing_scheduler.pending': '新版本已安装并正在运行。最后一步，即重新启用证书自动续期，首次尝试未能确认，服务器正在自动重复这一步。无需任何操作。', // a1792bec
    'app.pageLoadFailed': '无法加载此部分。可能在此标签页打开期间，CelikPanel 已更新。', // cf4edb27
    'app.reload': '重新加载 CelikPanel', // b33b5a60
    'recovery.waitingHelp': '面板尚未响应。面板一响应，CelikPanel 就会打开；您无需任何操作。', // 85407447
    'recovery.waitingProlonged': '等待已超过半分钟。您也可以重新加载 CelikPanel；如果面板仍未响应，请由服务器管理员检查 CelikPanel 服务是否正在运行。', // f753a29b
    'recovery.loadingTitle': '正在打开 CelikPanel', // 74e25e99
    'recovery.loadingHelp': '您的会话已确认，面板已就绪。界面仍在加载，完成后会自动打开。', // 37f33f36
    'nav.dashboard': '首页', // 67b69646
    'nav.domains': '域名', // ced67718
    'nav.databases': '数据库', // 61d2afe2
    'nav.services': '组件', // a150ce22
    'nav.users': '用户', // 6b0cc904
    'nav.audit': '审计日志', // e4d36f9a
    'nav.addons': '商店', // ee7da936
    'login.totpLabel': '验证码', // 4369e05c
    'login.totpHint': '输入身份验证器应用中的6位验证码。', // 535dec14
    'login.useRecovery': '使用恢复代码', // 883b556c
    'login.useAuthenticator': '使用身份验证器验证码', // 1a4fb78e
    'login.recoveryLabel': '恢复代码', // 5bda8302
    'login.recoveryHint': '输入您保存的一个恢复代码。每个代码只能使用一次。', // 3964ff52
    'login.invalidCode': '代码无效。请重试。', // 497de255
    'login.verify': '验证', // eea2745e
    'panelUpdate.title': 'CelikPanel 更新', // bd653f01
    'panelUpdate.notice.sidebar': '有可用更新 · {version}', // 7ab9024c
    'panelUpdate.targetVersion': '目标版本', // 2acb4eb2
    'panelUpdate.sessionExpired': '会话已结束。重新登录后，将继续跟踪同一操作。', // 10be2ec8
    'panelUpdate.sessionExpiredBeforeStart': '会话在更新被接受之前已结束。请重新登录并检查更新。', // a57bcb49
    'panelUpdate.adminOnly': '此操作仅限主管理员账户使用。', // 76178ae9
    'panelUpdate.timeout': '响应超时；仍在跟踪同一请求标识。', // e6e2cd80
    'panelUpdate.busy': '服务器上正在进行另一项操作。', // a2d15da4
    'err.PANEL_UPDATE_UNAVAILABLE': '此安装无法使用签名更新的信任。请打开“服务器 → 安全”，查看“签名更新的信任”。', // bd5dbd07
    'err.PANEL_UPDATE_BUSY': '服务器上正在进行另一项操作。请等待其完成，然后重新检查。', // 80943435
    'err.PANEL_UPDATE_TARGET_CHANGED': '签名更新的目标已变化。请先重新检查更新，再进行确认。', // ca17500b
    'panelUpdate.rateLimited': '发送的请求过多。稍后将自动重试跟踪。', // d2054dea
    'panelUpdate.restarting': '面板或 Agent 可能正在重启；仍在跟踪同一操作。', // 906ab236
    'panelUpdate.invalidResponse': '无法验证更新请求。', // 52fa5ac8
    'panelUpdate.notFoundYet': '请求记录尚不可见；正在自动跟踪同一标识。', // 9a64868b
    'panelUpdate.notAccepted': '在安全验证时限内未出现持久的请求记录。更新未被接受；请重新检查。', // 9679869f
    'panelUpdate.identityMismatchCleared': '此浏览器跟踪的更新在服务器上早已结束，因此浏览器已停止跟踪。其他内容均未改变。请重新检查更新，以了解面板的当前情况。', // 8c65526f
    'panelUpdate.succeeded': '更新已完成。面板和 Agent 已使用新版本重启。', // a9bb2d3e
    'panelUpdate.reloading': '更新已完成。正在以 {version} 重新加载此页面…', // 07b0d09a
    'panelUpdate.failed': '无法完成更新。', // 5ba6e342
    'panelUpdate.dismissFailure': '关闭通知', // 345ebd39
    'panelUpdate.failureAcknowledgement': '关闭此通知后，您可以重新查看更新。这不会启动另一次更新。', // a1e509b7
    'panelUpdate.packageManagerBusy': '服务器当时正在进行软件包操作。CelikPanel 在更改已安装的版本或其数据之前已停止。请等待该操作完成，然后从“设置 → CelikPanel 更新”重试。', // e6cca3ca
    'panelUpdate.running': '正在应用更新；面板可能会短暂不可用。', // 0fb57040
    'panelUpdate.queued': '更新已排队。', // 8efb946a
    'panelUpdate.connectionLost': '连接中断；面板可能正在重启。将继续跟踪同一操作。', // d1057939
    'panelUpdate.markerFailed': '无法在浏览器中保存请求标识；更新未启动。', // 2be5a911
    'panelUpdate.sending': '正在发送更新请求…', // 63f80ebf
    'panelUpdate.accepted': '请求已被接受；已开始安全地跟踪状态。', // 7d114a7e
    'panelUpdate.watch': '可浏览其他页面；更新已锁定。', // e6c60200
    'panelUpdate.tracking.reading': '正在从服务器读取此更新的状态…', // 0dda01cf
    'panelUpdate.tracking.verifyingTitle': '更新已安装，正在验证', // 58236310
    'panelUpdate.tracking.verifying': '{version} 已安装，此面板正在运行该版本。更新正在验证，尚未完成；此通知会自动跟踪。您无需任何操作。', // d982f7c2
    'panelUpdate.tracking.unknown': '刚才无法读取此更新的状态，因此它仍在进行还是已经完成尚不清楚。此通知会自动重新读取；请勿启动其他更新。', // f3413410
    'panelUpdate.tracking.restarting': '面板正在重启，这是更新的一部分。此页面会自动重新连接；无需点击任何按钮。', // 405644e6
    'panelUpdate.tracking.restartOverdue': '面板未响应的时间已超过更新重启面板通常所需的时间。这并不表示更新失败：服务器保留着更新的记录，此通知会继续自动读取。如果面板仍未响应，请在服务器上检查它是否正在运行：sudo systemctl status celikpanel-panel。', // c60b1156
    'panelUpdate.lastRead': '上次读取', // 6c1b8968
    'panelUpdate.steps.label': '更新步骤', // bfadb7b8
    'panelUpdate.steps.title': '正在更新到 {version}', // c42820b8
    'panelUpdate.steps.download': '下载更新包', // 0f536e0b
    'panelUpdate.steps.verify': '检查签名和校验和', // fae6524e
    'panelUpdate.steps.prepare': '安装前检查服务器', // f52d8fbe
    'panelUpdate.steps.restart': '安装新版本并重启面板', // 7843a9a2
    'panelUpdate.steps.confirm': '验证新版本', // b8a36d0a
    'panelUpdate.steps.prepareWaits': '如果服务器上的另一项更改或软件包管理器（例如自动更新）仍在工作，更新会等待其完成（每次检查最多等待一分钟），然后自动继续，或在不做任何更改的情况下停止。无需任何操作。', // ed478b4e
    'panelUpdate.steps.restarting': '面板正在重启；此步骤可能需要几分钟。此页面会自动重新连接。', // e9c50351
    'panelUpdate.steps.locked': '更新进行期间，其他页面保持锁定。', // d18dbb66
    'panelUpdate.steps.updated': '已更新到 {version}', // da0fcccd
    'panelUpdate.steps.state.done': '已完成', // a4c3ed04
    'panelUpdate.steps.state.running': '进行中', // 2b6b853c
    'panelUpdate.steps.state.pending': '尚未开始', // e87e60a7
    'panelUpdate.steps.state.retrying': '正在自动重复', // e16949ee
    'panelUpdate.steps.retrying': '正在自动重复（第{attempt}次，共{max}次）', // 585d3344
    'panelUpdate.steps.retryingPlain': '正在自动重复', // d78d4d71
    'panelUpdate.steps.repeated': '有一个步骤已自动重复；无需任何操作。', // 7dac2c4e
    'panelUpdate.canonicalChecking': '正在检查未完成的更新...', // 5b0f042e
    'panelUpdate.interactionLocked': '检查此更新期间，页面导航暂时锁定。两分钟后会自动解锁；如果已知更新仍在进行，则会锁定到更新结束，最迟为启动后六分钟。跟踪会继续进行。', // b472b151
    'panelUpdate.ambiguous': '启动请求的响应不明确。此请求不会重复发送；将跟踪它在服务器上的确切状态。', // b191cc8a
    'panelUpdate.outcome.rolledBackTitle': '更新未完成；已恢复到上一个版本', // cd20f0e0
    'panelUpdate.outcome.rolledBack': '更新到 {target} 未完成。服务器已自动返回 {previous}，现在正在运行该版本。面板数据取自更新前创建的副本，因此更新开始后在面板中所做的更改不会保留。', // be9fcd53
    'panelUpdate.outcome.cause.candidate_panel_startup_check_failed': '原因：在启用任何内容之前，新版本的面板未通过启动检查。', // 3c7522fe
    'panelUpdate.outcome.cause.panel_start_unverified': '原因：应用更新后，新版本的面板未能启动并响应。', // 63cdb128
    'panelUpdate.outcome.cause.update_finishing_scheduler': '原因：安装新版本后，未能确认证书自动续期已重新启用。', // 94f268a2
    'panelUpdate.finishing.title': '正在完成更新', // d3b23957
    'panelUpdate.finishing.body': '{version} 已安装并正在运行。最后一步，即重新启用证书自动续期，首次尝试未能确认。服务器正在自动重复这一步。无需任何操作；此页面会自动更新。', // 172bcd46
    'panelUpdate.outcome.checkingTitle': '正在检查更新结果', // fe122a4f
    'panelUpdate.details': '详情', // 45989de4
    'panelUpdate.outcome.cause.generic': '原因：更新在完成之前失败；服务器未记录更具体的原因。', // c9cef32d
    'panelUpdate.outcome.rolledBackNext': '无需在服务器上进行任何操作，可以再次启动更新：它运行的是同一更新，因此只有当原因出在此服务器上并且已经解决时，结果才会改变。', // ff2d1e00
    'panelUpdate.outcome.rolledBackResume': '不会有任何操作自动继续：服务器保持运行 {previous}。发布更新的版本后，“检查更新”会显示该版本。', // 943abc66
    'panelUpdate.outcome.followsRecovery': '此通知会跟踪服务器上关于此更新的恢复记录，并自动刷新。它不会启动任何操作。', // 2f8f03f1
    'panelUpdate.outcome.unknownResult': '服务器尚未报告此更新的恢复结果，因此目前运行的是哪个版本尚不清楚。此通知会自动重新检查；在出现结果之前，请勿启动其他更新。', // 64c88e8d
    'panelUpdate.outcome.checking': '正在读取服务器上关于此更新的恢复记录…', // 6776948a
    'panelUpdate.outcome.serverMessage': '服务器报告：{message}', // ee1cca3b
    'panelUpdate.outcome.cause.recovery_runtime_preflight_failed': '原因：更新在只读检查阶段停止，已安装的版本尚未更改。', // dcd98da7
    'panelUpdate.outcome.stoppedTitle': '更新在更改已安装的版本之前停止', // fad92618
    'panelUpdate.outcome.stopped': '更新到 {target} 的过程在只读检查阶段停止，尚未更改已安装的版本，也未停止任何服务。服务器照常运行 {previous}。', // bf54fd47
    'panelUpdate.outcome.preflightStep.mode': '原因：向恢复工具请求了它不认识的检查类型，因此它没有检查此安装。', // 720c0a95
    'panelUpdate.outcome.preflightStep.owner': '原因：只读检查未以服务器管理员（root）权限运行，因此无法读取此安装。', // fb325118
    'panelUpdate.outcome.preflightStep.panel_database_check': '原因：面板数据库未通过只读检查。', // f05be063
    'panelUpdate.outcome.preflightStep.agent_ledger_check': '原因：Agent 的操作记录未通过只读检查；可能仍有另一项操作正在进行。', // 01ae6b23
    'panelUpdate.outcome.preflightStep.owner_metadata_probe': '原因：无法确认已安装的 CelikPanel 文件的所有者或文件权限。', // 1cd98538
    'panelUpdate.outcome.preflightStep.runtime_selection': '原因：无法验证所选的恢复运行环境。', // 82446eca
    'panelUpdate.outcome.preflightStep.runtime_revalidation': '原因：检查期间无法再次验证所选的恢复运行环境。', // f89e8b20
    'panelUpdate.outcome.preflightStep.release_boundary': '原因：无法确认更新锁的状态，或无法确认没有其他待处理的更新。', // 426e427e
    'panelUpdate.outcome.preflightStep.material_support': '原因：所选的恢复运行环境不支持此更新的恢复数据。', // d1ec5048
    'panelUpdate.outcome.preflightStep.database_support': '原因：所选的恢复运行环境不支持此更新的数据库迁移。', // 4b9d0b0b
    'panelUpdate.outcome.preflightStep.database_metadata': '原因：面板数据库的元数据不受此更新的迁移支持。', // 239061d2
    'panelUpdate.outcome.reasonLoading': '正在读取原因…', // 752ef5f1
    'panelUpdate.outcome.preflightStep.generic': '原因：只读检查无法验证当前的安装。', // 82d77493
    'panelUpdate.outcome.stoppedNext': '无需在服务器上进行任何操作，除非下方的服务器消息指出此服务器上的某种情况，例如另一项操作仍在进行或软件包管理器正忙：此时请先等其完成或解决该问题。', // dce7588e
    'panelUpdate.outcome.stoppedResume': '不会有任何操作自动继续。再次启动到 {target} 的更新是安全的。', // f3a3e4cc
    'panelUpdate.outcome.preflightNext.application_compatibility': '您的网站、邮件和 DNS 在 {previous} 上继续工作。无需在服务器上进行任何操作；请勿改动其邮件和 DNS 文件。再次启动 {target} 会以同样的方式停止。', // 1b228da2
    'panelUpdate.outcome.preflightResume.application_compatibility': '此问题将在 CelikPanel 中修正，而不是在您的服务器上：发布更新的版本后，更新卡片会显示该版本，您照常启动即可。报告此问题时，请附上“详情”下的那一行。', // 8d57377a
    'nav.settings': '设置', // 74a883a0
    'nav.menu': '菜单', // 99af6606
    'nav.collapse': '收起菜单', // d6b66785
    'nav.expand': '展开菜单', // cbe9ba79
    'common.sudoNote': '如果您以 root 身份登录，请省略 sudo。', // 558f545f
    'nav.monitoring': '监控', // 1dc83f60
    'nav.serverSetup': '服务器设置', // 69cac9ff
    'nav.dnsPeers': 'DNS 与关联服务器', // c4fc6cd6
    'nav.security': '安全', // 8f6fb4eb
    'nav.maintenance': '维护', // 17ccfa5b
    'nav.mailBackups': '邮件备份', // 954df952
    'nav.account': '我的账户', // b53181a4
    'nav.help': '使用指南', // 86a2a9ba
    'nav.group.hosting': '托管', // b4ec9bba
    'nav.group.server': '服务器', // aef7de28
    'login.subtitle': '登录您的控制面板', // f3f98056
    'login.username': '用户名', // e3b89e9d
    'login.password': '密码', // e7cf3ef4
    'login.showPassword': '显示密码', // 6aeaa6a5
    'login.hidePassword': '隐藏密码', // a60a56c5
    'login.signIn': '登录', // bfd402b2
    'login.forgot': '忘记密码？', // 30c1d8d3
    'login.signingIn': '正在登录…', // 8b9d3de8
    'login.invalid': '用户名或密码无效。', // 45b71fe9
    'login.failed': '登录失败。请重试。', // d067d2d3
    'login.tooMany': '尝试次数过多。请稍候再试。', // c21bdfaa
    'theme.label': '主题', // efb52e71
    'theme.light': '浅色', // dbcd5e7b
    'theme.dark': '深色', // 60acc53f
    'theme.system': '系统', // 6725e7bb
    'theme.skin': '风格', // 7e744141
    'theme.skin.celik': 'Celik', // ca23b986
    'theme.skin.sky': '天空', // b72804af
    'theme.skin.forest': '森林', // eed88b3a
    'theme.skin.amber': '琥珀', // a5cccbce
    'lang.label': '语言', // a4fe6526
    'user.logout': '退出登录', // 48f0d3d3
    'role.admin': '管理员', // e7d3e769
    'role.reseller': '代理商', // 6171ba98
    'role.customer': '客户', // bf376338
    'role.additional_user': '用户', // b512d97e
    'dashboard.serverInfo': '服务器信息', // 07879276
    'dashboard.hostname': '主机名', // 2db53355
    'dashboard.ipv4': 'IPv4 地址', // fa2e69b5
    'common.days': 'd', // 18ac3e73
    'common.hours': 'h', // aaa94026
    'common.minutes': 'm', // 62c66a7a
    'common.loading': '正在加载…', // ba3bbbe1
    'common.error': '出现问题。', // 0c953ab3
    'common.goFix': '前往解决', // 8c6c8d92
    'common.andMore': '另有{n}项', // 405502ba
    'err.license_required': '使用面板需要有效的服务器许可证。现有服务和计划任务仍在运行。需要由您的服务器管理员激活许可证或为其续期。', // 999f9754
    'err.AUTH_REQUIRED': '您的会话已过期，请重新登录。', // 5b3ca855
    'err.ADMIN_ONLY': '此操作需要管理员权限。', // b5ee473a
    'err.ACCOUNT_SUSPENDED': '此账户已暂停。', // 904a64bb
    'err.INTERNAL': '服务器发生内部错误。请重试；如果问题持续出现，请查看面板日志。', // b1791654
    'err.AGENT_UNREACHABLE': '无法连接此服务器上的 CelikPanel Agent，因此该请求未执行，也未更改任何内容。请服务器所有者使用 sudo systemctl status celikpanel-agent 进行检查，并使用 sudo systemctl restart celikpanel-agent 重启（只重启 Agent）。然后重试。', // e73c3c2c
    'err.PLATFORM_CAPABILITY_UNAVAILABLE': '所连接的服务器平台不支持此操作。', // 0ece60bb
    'err.PLATFORM_IDENTITY_UNAVAILABLE': '无法验证所连接服务器的平台标识。请重试；如果问题持续出现，请检查与 Agent 的连接。', // 63ffb5c7
    'err.SERVICE_STATE_UNVERIFIED': '无法验证此服务器组件的已存记录，因此未显示该记录，也未更改任何内容。当“首页”、“组件”页面或某个组件的页面处于打开状态时，CelikPanel 会自动重新检查组件；检查完成后，请再次打开此页面。', // eceabd50
    'err.HOST_MUTATION_BUSY': '另一项服务器更改或操作系统的软件包任务仍在进行。请等待其完成，然后重试。', // b947cb18
    'err.HOST_MUTATION_BUSY.package_manager_active': '此服务器的软件包管理器正忙：服务器上仍有软件包任务在进行。请等待其完成，然后重试。', // 9d5800a2
    'err.HOST_MUTATION_BUSY.agent_mutation_active': '此服务器上另一项 CelikPanel 更改仍在进行。请等待其完成，然后重试。', // 041a3228
    'err.HOST_MUTATION_BUSY.panel_operation_active': '另一项 CelikPanel 操作仍在进行。请等待其完成，然后重试。', // e3e03b69
    'err.HOST_MUTATION_BUSY.host_lock_busy': '一项未完成的更改仍占用着此服务器，等待也不会解除。重启服务器可以解除占用；如果再次出现，则需要进一步检查。', // 0989899e
    'err.HOST_MUTATION_UNAVAILABLE': 'CelikPanel 无法可靠地确认服务器已准备好接受更改。请刷新页面并重试。', // 4332d822
    'err.service_operation_busy': '另一项软件包操作已在进行。请等待其完成。', // bdd3f3ad
    'err.service_operation_busy.agent_startup': '服务器正在完成更新或重启后的启动工作。无需任何操作：一两分钟内会自动结束。然后再次点击同一按钮。', // afde54bb
    'err.service_operation_busy.agent_held': '未启动任何操作：服务器上的 Agent 暂缓所有更改，因为它无法证实一项未完成的更改在此服务器上留下了什么。网站、邮件和 DNS 仍在运行。服务器所有者（您）：请在服务器上运行 sudo systemctl restart celikpanel-agent。只有 Agent 会重启，并在启动时完成检查。然后再次点击同一按钮。', // b9170217
    'err.service_operation_request_conflict': '此请求标识已属于另一项软件包操作。请重新加载页面并重试。', // a483966e
    'err.service_operation_runner_panicked': '软件包操作意外停止。在执行其他操作之前，必须先确认服务器的最终状态。', // b209c04d
    'err.operation_state_persist_failed': '无法保存软件包操作的状态。在执行其他操作之前，请先确认服务器的状态。', // fbd5ddd8
    'err.operation_start_failed': '无法启动软件包操作。', // e456a849
    'err.service_install_failed': '无法安装并验证该服务。', // 4ff5459c
    'err.node_runtime_install_failed': '无法安装并验证 Node.js 运行环境。', // f8e88d16
    'err.vpn_users_not_applied': 'WireGuard 已安装，但 CelikPanel 无法确认其用户列表已应用。服务器所有者（您）：请先解决下方一行所指出的问题，然后打开 VPN 页面并点击“安全地重新同步”。无需重新安装 WireGuard。', // 534494a6
    'err.vpn_users_held': 'WireGuard 已安装，但无法应用其用户列表，服务器上的 Agent 也无法证实此次尝试在运行中的 VPN 上留下了什么。在完成检查之前，它会暂缓对此服务器的所有更改。Agent 重新接受更改后，请打开 VPN 页面并点击“安全地重新同步”。无需重新安装 WireGuard。', // b0459a7e
    'err.mail_profile_install_failed': '无法安装并验证该邮件方案。', // 81b9c75a
    'common.buildHint': '此面板正在运行的 git 修订版本。它来自正在运行的服务器，因此只有新的构建版本真正上线时才会改变。', // e010199d
    'common.fullCommit': '完整提交 {commit}', // 07032aab
    'common.agentMismatch': 'Agent 版本不一致', // d861842d
    'common.agentMismatchHint': '后台服务运行的构建版本（{commit}）与面板不同。请重新运行更新，使两者一致；在此之前，它们对允许哪些操作的判断可能不同。', // 7a02c23a
    'common.retry': '重试', // 942087cc
    'common.staleNotice': '刚才无法从服务器重新读取此内容，因此下方显示的是 {time} 时的情况。未更改任何内容。在重新读取之前，用于移除或更改内容的控件保持停用。', // 9766527f
    'common.resultUnknown': '连接在收到响应之前中断，因此更改是否已完成尚不清楚。不会再次发送任何内容。正在重新读取所显示的内容；请先查看，再决定是否重复操作。', // cd71a43b
    'common.resultUnknownRead': '连接在收到响应之前中断，因此更改是否已完成尚不清楚。未再次发送任何内容。此处显示的内容已于 {time} 重新读取：请先查看，再决定是否重复操作。', // 12347f57
    'common.resultUnknownMade': '连接在收到响应之前中断，未再次发送任何内容。{time} 重新读取的内容中包含该更改，说明已保存。无需重新发送。', // 3473e121
    'common.resultUnknownNotMade': '连接在收到响应之前中断，未再次发送任何内容。{time} 重新读取的内容中没有该更改，因此无法确定它已保存。您输入的内容仍在此处。如果连接中断时服务器仍在处理，更改可能稍后才出现：再次发送之前，请先重新检查。', // c891ef8e
    'common.resultUnknownUnread': '连接在收到响应之前中断，因此更改是否已完成尚不清楚。未再次发送任何内容。当前状态也无法重新读取，因此用于更改或移除内容的控件保持停用。请重新检查。', // 4a5ae3f2
    'common.checkAgain': '重新检查', // fb7099ad
    'common.technicalDetails': '技术详情', // 890ab358
    'common.cancel': '取消', // 19766ed6
    'common.continue': '继续', // 31fbef16
    'common.delete': '删除', // e2d0a549
    'operation.working': '正在服务器上处理…', // 555d31de
    'rights.grantor.administrator': '管理员', // 3633d78a
    'rights.grantor.provider': '您的服务商（{name}）', // be4fbbc5
    'common.close': '关闭', // 7d9eb7ac
    'common.back': '返回', // 76900f1b
    'common.itemsTotalOne': '1项', // d1ecad4a
    'common.itemsTotal': '{n}项', // 9d073515
    'common.remove': '移除', // c3812fc4
    'common.home': '首页', // 3a786953
    'services.notChecked': '尚未检查', // 881d23f6
    'common.copy': '复制', // e21f935f
    'nav.vpn': 'VPN', // 2762a067
    'dnssrv.continue': '继续', // 31fbef16
    'services.install': '安装', // 569ca49f
    'services.installed': '{name} 已安装。', // 1b88c332
    'services.operation.title': '正在安装 {name}', // cdcbe249
    'services.operation.removeTitle': '正在移除 {name}', // 84acd2f6
    'services.operation.removeFailedTitle': '{name}：移除已停止', // adce3808
    'services.operation.removeHint': '无需任何人处理。先移除的内容：{together}。即使您关闭此页面或面板重启，操作也会继续。', // 832f06af
    'services.operation.phase.removing': '正在移除 {name}…', // 6adf7b35
    'services.operation.phase.removeSetting': '正在停用计划扫描…', // 5646a17f
    'services.operation.phase.installingStep': '正在安装 {name}…', // 9a6d1018
    'services.operation.installTogetherHint': '无需任何人处理。在这一次操作中先安装的内容：{together}。即使您关闭此页面或面板重启，操作也会继续。', // 4dac5e59
    'services.operation.installTogetherKept': '在失败的步骤之前已安装并保留：{names}。解决问题后，请再次点击“安装”；只会安装仍缺少的内容。', // 9eb28986
    'services.operation.activeCheckInProgress': '面板仍在检查是否有正在进行的软件包操作。请稍后重试。', // 5869b007
    'services.operation.actionLocked': '另一项软件包操作或安全检查已在进行。', // 0df1303f
    'services.operation.starting': '正在启动服务器操作…', // c8c790f3
    'services.operation.running': '正在安装…', // ce9c4dee
    'services.operation.recoveringRequest': '正在检查上一个安装请求是否已到达服务器…', // 53885bec
    'common.reloadPage': '重新加载页面', // 437d0d63
    'login.panelAddressHint': '为此面板配置的 HTTPS 地址：', // b817f232
    'license.connectionRetry': '最近一次访问检查失败。正在自动重试；在最后一次确认的访问仍有效期间，当前页面会保留。', // 97b993b1
    'services.operation.reloadHelp': '重新加载会重新连接到已记录的操作，不会启动另一次安装。', // b7a98f28
    'services.operation.reconnecting': '连接中断。正在重新连接，面板保持锁定…', // d8de1714
    'services.operation.reconnectingAuto': '此页面每隔几秒会自动再次询问服务器；您无需点击任何按钮。', // d3b01c97
    'services.operation.reconnectSlow': '此页面已有一分多钟未从面板获得可用的响应，因此此操作的结果尚不清楚。这并不表示操作失败：服务器保留着操作的记录，此页面会继续自动询问。请勿再次启动该操作。如果面板仍未响应，请在服务器上检查它是否正在运行：sudo systemctl status celikpanel-panel。如果已停止，请使用 sudo systemctl start celikpanel-panel 启动，然后重新加载此页面。', // af6b9a48
    'services.operation.refreshing': '服务器操作已结束。正在确认当前的服务状态…', // 3f0cf1f1
    'services.operation.backgroundHint': '即使您关闭或重新加载此页面，安装也会在服务器上继续。您返回时，此页面会找到同一次安装并显示其进展；绝不会启动第二次安装。面板中的其他更改会等到结果明确之后再进行。', // 3d24a42f
    'services.operation.id': '操作：{id}', // f9fbf513
    'services.operation.dismiss': '关闭安装错误', // 399c6e91
    'services.operation.startFailed': '无法启动安装。服务器未返回正在进行的操作。', // 11a1d23f
    'services.operation.recoveryStorageUnavailable': '安装未启动。此浏览器不允许面板保存一条小记录，而面板需要它才能在页面重新加载后继续跟踪安装。请在浏览器中允许此网站存储数据，然后重试。', // 69394af3
    'services.operation.failedTitle': '{name}：安装失败', // 8c734dae
    'services.operation.stoppedTitle': '{name}：安装已停止', // 31e77313
    'services.operation.failedChecking': '安装失败。正在检查目前的服务状态。', // 61527721
    'services.operation.failedCheckingHint': '错误已记录。CelikPanel 正在检查哪些内容已更改，然后才会允许其他操作。安装不会自动重新启动。', // fddc1542
    'services.operation.failedConnectionHint': '安装失败，且目前无法检查服务状态。请检查面板与 Agent 的连接。CelikPanel 会重试状态检查，而不是重试安装。', // 325a2363
    'services.operation.stepLeftTitle': '{name}：已安装，还剩一个步骤', // 99980f50
    'services.operation.stepLeftChecking': '安装本身已完成，但其后的一个步骤未完成。正在检查目前的服务状态。', // 75fde470
    'services.operation.held': '服务器上的 Agent 暂缓对此服务器的所有更改。', // 89e39461
    'services.operation.heldHint': '网站、邮件和 DNS 仍在运行。服务器所有者（您）：请在服务器上运行 sudo systemctl restart celikpanel-agent。只有 Agent 会重启；它会在启动时完成检查，然后重新接受更改。此窗口会自动再次检查并关闭；不会重复安装任何内容。如果一分钟后仍显示此窗口，可以从 Agent 的日志中了解原因：sudo journalctl -u celikpanel-agent -n 50。', // 263ed984
    'services.operation.uncertainHint': '服务器的最新状态未确认。CelikPanel 正在检查同一请求；请勿启动第二次安装。如果问题持续出现，请检查与服务器的连接，并使用操作 ID 查看其日志。', // d4c93b10
    'services.operation.verifyingHint': '服务器操作已结束。CelikPanel 正在确认当前的服务状态，然后才会允许其他更改。等待此检查不会重新运行安装。', // b35ffc09
    'services.operation.failureNextStep': '请按照上方的恢复说明操作。在启动其他更改之前，请查看组件状态和报告的详情。关闭此消息不会重试该操作。', // ab8e3fe0
    'services.operation.phase.scanning': '正在检查已安装的服务…', // c1fd803a
    'services.operation.phase.syncing': '正在应用相关的服务配置…', // bd7532e4
    'services.operation.phase.syncing_dns': '正在发布所需的 DNS 配置…', // 4a7c76df
    'services.operation.phase.firewall_waiting': '等待中：此服务器上正在进行另一项更改，或软件包管理器正忙，因此防火墙更新正在等待，尚未启动任何操作。无需任何人处理：服务器空闲后会自动继续。', // 13060a34
    'services.operation.phase.package_manager_waiting': '等待中：此服务器上正在进行软件包任务，例如系统自身的更新检查。此操作尚未开始，也未更改任何内容。无需任何人处理：该任务结束后会自动开始。如果超过半分钟，此操作会停止并给出提示。', // ce7f090d
    'services.operation.failed': '服务器上的安装失败。', // dee8a39f
    'services.operation.resultUnknown': 'CelikPanel 无法确认此次安装中某个步骤的结果，因此选择停止，而不是猜测。为此无需在服务器上检查或修复任何内容。您要做的是：再次启动同一安装；已完成的内容会保留，此步骤会再应用一次。如果第二次仍停在同一步骤，请将“详情”下的那一行提供给服务器管理员或技术支持。', // fa34bca0
    'services.operation.phase.queued': '已在服务器上排队…', // a1bcfd2d
    'services.operation.phase.running': '正在安装…', // ce9c4dee
    'services.operation.phase.preparing': '正在准备软件包…', // 4ca0d085
    'services.operation.phase.downloading': '正在下载软件包…', // 47622a26
    'services.operation.phase.installing': '正在安装软件包…', // 95de7a5b
    'services.operation.phase.configuring': '正在配置服务…', // b10e30a9
    'services.operation.phase.starting': '正在启动服务…', // 7d86ad11
    'services.operation.phase.verifying': '正在验证服务…', // 2d28b633
    'services.operation.phase.finalizing': '正在完成安装…', // 18893c16
    'users.cancel': '取消', // 19766ed6
    'imp.banner': '您正在以 {name} 的身份浏览。', // fd2d1100
    'imp.bannerBy': '正在以 {name} 的身份查看。您是 {operator}；您在此处进行的所有操作都会记录在您的名下。', // facafac1
    'imp.return': '返回我的账户', // d25cdda2
    'profile.changePassword': '更改密码', // 3f9c991f
    'profile.changeEmail': '更改邮箱地址', // ff2ec261
    'profile.current': '当前密码', // 72ed2bd7
    'profile.new': '新密码', // 3dd9df44
    'profile.new2': '新密码（再次输入）', // 2b88114d
    'profile.mismatch': '两次输入的新密码不一致。', // 8298ff58
    'profile.changed': '密码已更改。', // a768c77b
    'profile.wrongCurrent': '当前密码不正确。', // 7bd90cab
    'nav.import': '导入', // 2cff9baa
    'err.REQUEST_ID_REQUIRED': '此页面是在 CelikPanel 更新之前打开的，因此服务器未接受该更改，也未更改任何内容。请重新加载页面，然后再次进行更改。', // 7da7f7b9
    'err.REQUEST_ID_REUSED': '此更改发送时使用的标识已被服务器用于另一项更改，因此未执行。请重新加载页面，然后再次进行更改。', // 00a4acae
    'err.REQUEST_IN_PROGRESS': '此更改仍在服务器上进行，未被再次启动。请稍候，然后重新加载页面查看结果；请勿再次发送。', // 096f0bdd
    'err.REQUEST_OUTCOME_UNKNOWN': '此更改进行期间，CelikPanel 重启或发生故障，因此更改是否已完成尚不清楚。它不会自动再次运行。请重新加载页面并查看当前状态；只有在更改缺失时才再次进行。', // 86d80130
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED': '此更改之前已经完成，未重复进行。其结果只显示一次，不会保存。请重新加载页面查看当前状态；如果您仍需要那项只显示一次的内容（密码或配置文件），请创建新的。', // fc8cd3cc
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed': '此更改之前已因错误而结束，相应的响应未保存；此次未再尝试。请重新加载页面并查看当前状态；只有在更改缺失时才再次进行。', // aafea473
    'common.lostAsked': '未收到此更改的响应，再次向服务器查询同一响应也没有得到，因此更改是否已完成尚不清楚。再次查询绝不会重复进行更改。', // c551ae4b
    'common.lostInterrupted': '此更改进行期间，CelikPanel 重启或发生故障，因此更改是否已完成尚不清楚。它不会自动再次运行。', // 5e4b2211
    'common.lostRunning': '此更改仍在服务器上进行，因此结果尚不清楚。它未被再次启动。', // 5240880f
    'common.lostStateReading': '正在重新读取此处显示的内容。在读取完成之前，用于更改或移除内容的控件保持停用。', // 2a9dd0f3
    'common.lostStateRead': '此处显示的内容已于 {time} 重新读取。请先查看，再决定是否重新进行更改；如果更改可能仍在进行，请稍后重新检查。', // d1a15ad2
    'common.lostStateUnread': '无法重新读取当前状态，因此用于更改或移除内容的控件保持停用。请重新检查。', // b4e5f661
    'common.lostStateMade': '此页面未收到此更改的响应，但 {time} 重新读取的内容中包含该更改，说明已完成。无需重新发送。', // 67475d28
    'common.lostStateNotMade': '{time} 重新读取的内容中没有该更改，因此无法确定它已完成。您输入的内容仍在此处。如果服务器仍在处理，更改可能稍后才出现：再次发送之前，请先重新检查。', // 93bdbcf2
    'recovery.waitingProlongedLoading': 'CelikPanel 仍在加载，完成后会自动打开。如果此页面一直没有变化，请重新加载。', // 92af90c6
    'recovery.waitingLong': '面板已有一段时间没有响应。CelikPanel 会继续自动检查，您也可以立即检查。', // 6ed33a30
    'recovery.checkNow': '立即检查', // 2937cffb
    'recovery.failure.network': '与面板的连接在收到响应之前失败（被拒绝、已关闭或无法到达）。如果情况持续，请由服务器管理员检查 CelikPanel 服务是否正在运行。', // fd460c26
    'recovery.failure.status': '服务器返回了 HTTP 错误 {status}。如果情况持续，请由服务器管理员检查 CelikPanel 服务及其日志。', // 8f294f36
    'recovery.lastKnown': '此次等待之前的最后已知状态：{cause}', // 5e831246
    'recovery.failure.invalid': '面板已响应，但此页面无法读取响应内容。重新加载 CelikPanel 可载入与面板匹配的界面。', // 47407155
};
