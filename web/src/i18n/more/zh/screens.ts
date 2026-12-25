// Written by scripts/translations.mjs; do not edit by hand.
export const screens: Record<string, string> = {
    'acct.forgot.title': '重置密码', // 59fa4379
    'acct.forgot.help': '输入您的用户名或邮箱地址。如果有匹配的账户，且其邮箱地址已确认，我们会向该地址发送用于设置新密码的链接。链接30分钟内有效，只能使用一次。', // fef46a1e
    'acct.forgot.identifier': '用户名或邮箱地址', // a6e47dc6
    'acct.forgot.submit': '发送重置链接', // 708c5d67
    'acct.forgot.sending': '正在发送…', // b8ed5279
    'acct.forgot.back': '返回登录', // 71fe31cc
    'acct.forgot.doneTitle': '请查看收件箱', // 4ee2c021
    'acct.forgot.done': '如果有匹配的账户，且其邮箱地址已确认，重置链接正在发送途中。链接30分钟内有效，只能使用一次。如果几分钟内没有收到，请先查看垃圾邮件文件夹，然后请管理员或服务商为您设置临时密码。', // 6af34437
    'acct.forgot.checking': '正在检查此服务器能否发送邮件…', // c7a70016
    'acct.forgot.owner': '没有已确认邮箱地址的服务器所有者：请在服务器上打开终端并运行此命令。它会询问管理员的用户名和新密码；账户会保留，只更换密码。', // a6f7e163
    'acct.forgot.copy': '复制', // e21f935f
    'acct.forgot.copied': '已复制', // 8d525e5f
    'acct.mail.unavailableTitle': '此服务器无法通过邮件发送重置链接', // 7952bd18
    'acct.mail.no_mail_server': '此服务器上没有邮件服务响应，因此无法通过邮件发送重置链接。请管理员或服务商为您设置临时密码；登录后您可以更改。', // a73dd6e8
    'acct.mail.no_panel_address': '此面板还没有可用于链接的域名，因此无法通过邮件发送重置链接。请管理员为您设置临时密码。', // 51020375
    'acct.mail.no_sender': '此服务器还没有可用于发信的域名，因此无法通过邮件发送重置链接。请管理员为您设置临时密码。', // 21eb3797
    'acct.mail.unknown': '无法检查此服务器能否发送邮件。您仍可以请求链接；如果没有收到，请管理员为您设置临时密码。', // 746c8d82
    'acct.link.checking': '正在检查链接…', // 8ef9b6e6
    'acct.link.resetTitle': '设置新密码', // 833b8512
    'acct.link.invitationTitle': '欢迎。请设置您的密码', // 8991e57a
    'acct.link.verifyTitle': '确认您的邮箱地址', // b835b7d6
    'acct.link.account': '账户：{username}', // 687b60b3
    'acct.link.password': '新密码', // 3dd9df44
    'acct.link.repeat': '再次输入新密码', // f97c5983
    'acct.link.mismatch': '两次输入的密码不一致。', // bb612d83
    'acct.link.hintInvitation': '保存后，您可以立即使用此密码登录。', // e68231b3
    'acct.link.hint': '保存后，此账户所有打开的会话都会退出登录，您需要使用新密码登录。如果您使用两步验证，它会保持启用。', // 5b58793f
    'acct.link.save': '保存密码', // e86cf7b8
    'acct.link.saving': '正在保存…', // 23e39291
    'acct.link.resetDone': '您的密码已更改，此账户的所有会话均已退出登录。请使用新密码登录。', // 761e26c6
    'acct.link.invitationDone': '您的密码已设置，账户已就绪。请使用您的用户名和新密码登录。', // 7988fb42
    'acct.link.verifying': '正在确认您的邮箱地址…', // 99cfd684
    'acct.link.verifyDone': '您的邮箱地址已确认。今后如果忘记密码，您可以通过邮件重置。', // 58e74fce
    'acct.link.signIn': '前往登录', // 27a0d553
    'acct.link.missing': '此页面需要通过邮件中的链接打开。请完整打开收到的链接；如果链接被截断，请重新请求一个。', // 46c6efd2
    'acct.link.unknown': '未收到响应，因此更改是否已保存尚不清楚。请尝试使用新密码登录；如果不行，请再次打开链接或重新请求一个。', // 19307ef1
    'acct.verify.title': '邮箱地址确认', // 4f710f20
    'acct.verify.verified': '已确认。密码重置邮件可以发送到此地址。', // 37269597
    'acct.verify.unverified': '尚未确认。在您确认之前，不会向此地址发送密码重置邮件。', // d80f284a
    'acct.verify.none': '没有邮箱地址。添加一个地址后，您就可以通过邮件重置密码。', // 99f2a858
    'acct.verify.send': '发送确认链接', // 356b897b
    'acct.verify.sending': '正在发送…', // b8ed5279
    'acct.verify.sent': '确认链接已交给此服务器的邮件系统，24小时内有效。如果几分钟内没有收到，请查看垃圾邮件文件夹。', // 0aa16e15
    'acct.verify.unknown': '未收到响应，因此链接是否已发送尚不清楚。请等待几分钟后再发送。', // 6ec8e928
    'acct.verify.readFailed': '无法读取确认状态。请重新加载页面。', // 76c8cc9d
    'acct.verify.noMail': '此服务器目前无法发送邮件，因此无法发送确认链接。您的管理员可以检查服务器的邮件服务。', // 9f2d918c
    'acct.invite.option': '发送邀请，而不是设置密码', // a26a6d26
    'acct.invite.optionHint': '对方通过7天内有效的链接自行设置密码。其他人既看不到也不能指定该密码。', // 05f03854
    'acct.invite.sent': '邀请已交给此服务器的邮件系统。链接7天内有效。', // 0d86776f
    'acct.invite.copyTitle': '转发邀请链接', // c68406c0
    'acct.invite.copyHelp': '请自行将此链接发送给对方，例如通过聊天消息。它在 {date} 之前有效，只能使用一次。链接只在此时显示；“可复制的新链接”会生成新链接，并使此链接失效。', // 4585360c
    'acct.invite.reason.no_mail_server': '此服务器无法发送邮件（没有邮件服务响应），因此未通过邮件发送邀请。', // 8648348e
    'acct.invite.reason.no_panel_address': '此面板还没有可用于链接的域名，因此未通过邮件发送邀请。链接采用您当前使用的地址。', // 6e9f73f7
    'acct.invite.reason.no_sender': '此服务器还没有可用于发信的域名，因此未通过邮件发送邀请。', // 013f38e7
    'acct.invite.reason.send_failed': '服务器的邮件系统未接受该邮件，因此未通过邮件发送邀请。', // fe127c8e
    'acct.invite.reason.invalid_address': '该账户的邮箱地址无法接收来自面板的邮件，因此未通过邮件发送邀请。', // dfc9dae5
    'acct.invite.reason.too_many': '过去一小时内发给此账户的邀请邮件过多，因此未通过邮件发送。', // 3e8d655f
    'acct.invite.reason.requested': '按您的要求，提供可复制的链接。', // dc9cb727
    'acct.invite.none': '账户已创建，但无法准备其邀请。请为该账户设置密码，或将其删除后重新创建。', // 90ece8ca
    'acct.invite.copy': '复制链接', // dbf362d4
    'acct.invite.copied': '链接已复制', // d12860c2
    'acct.invite.done': '完成', // 11a6767d
    'acct.invite.pendingTitle': '待接受的邀请', // 76198e63
    'acct.invite.pendingHelp': '这些账户尚未设置密码。', // 81b7c9f7
    'acct.invite.state.pending': '等待中，链接在 {date} 之前有效', // 573b94fd
    'acct.invite.state.expired': '链接已过期。请发送新链接。', // 555521e6
    'acct.invite.state.superseded': '已不再需要：该账户通过其他方式设置了密码或更换了地址，或者已被暂停。', // 963f515c
    'acct.invite.resend': '再次发送邮件', // 0f5aaf52
    'acct.invite.copyNew': '可复制的新链接', // ba0d3920
    'acct.invite.revoke': '取消邀请', // 11c9c977
    'acct.invite.revokeConfirm': '取消对 {name} 的邀请？其链接将失效。账户会保留，但在设置密码之前，任何人都无法登录该账户。', // 5bfee703
    'acct.invite.revoked': '邀请已取消。', // 134517d2
    'acct.invite.readFailed': '无法读取待接受的邀请。请重新加载页面。', // 96a660c3
    'acct.invite.status.pending': '已邀请，尚未登录', // 7b3a96a8
    'acct.invite.status.pendingHint': '正在等待对方设置密码。链接在 {date} 之前有效。', // 4d27e6df
    'acct.invite.status.expired': '邀请已过期，尚未登录', // ac12c08e
    'acct.invite.status.expiredHint': '链接已失效。请使用“重新发送邀请”发送新链接。', // 6723fbd1
    'acct.invite.status.cancelled': '邀请已取消，尚未登录', // 221e2d8a
    'acct.invite.status.cancelledUsers': '任何人都无法登录此账户。如需再次邀请，请将其删除后重新添加。', // 96bfe236
    'acct.invite.status.cancelledTeam': '目前任何人都无法登录。请通过“编辑”设置密码，或删除该成员。', // 65418fcb
    'acct.invite.rowResend': '重新发送邀请', // 6402d96e
    'acct.team.inviteHint': '此处无需密码。创建成员后，您会看到邀请是否已通过邮件发送，或看到可自行转发的链接。', // e7a0cf0d
    'acct.team.missing': '要保存，请填写：{fields}。', // 3253b578
    'acct.team.passwordRule': '密码（符合字段下方的规则）', // d8ce0abb
    'acct.team.newPasswordShort': '密码尚不符合规则；字段下方会说明还缺少什么。编辑时留空则保留当前密码。', // 67036f4d
    'acct.plan.missing': '要保存套餐，请为其命名。', // 127100f4
    'err.account_recovery_request_invalid': '无法读取该请求，因此未发送任何内容。请重新加载页面并重试。', // 4bb54982
    'err.account_recovery_too_many': '来自您地址的请求过多，因此未发送任何内容。请等待15分钟后重试。', // f9fe9cce
    'err.account_mail_unavailable': '此服务器无法发送账户邮件，因此未发送任何内容。请管理员或服务商为您设置临时密码。', // 7c357653
    'err.account_mail_unavailable.no_mail_server': '此服务器上没有邮件服务响应，因此未发送任何内容。请管理员或服务商为您设置临时密码。', // ed318c78
    'err.account_mail_unavailable.no_panel_address': '此面板还没有可用于链接的域名，因此未发送任何内容。请管理员为您设置临时密码。', // f068da02
    'err.account_mail_unavailable.no_sender': '此服务器还没有可用于发信的域名，因此未发送任何内容。请管理员为您设置临时密码。', // 816c5f67
    'err.account_mail_send_failed': '服务器的邮件系统未接受该邮件，因此未发送任何内容。请几分钟后重试；如果仍然失败，请管理员检查邮件服务。', // 924f018f
    'err.account_link_invalid': '此链接已无效：它已被使用、被更新的链接取代或已过期。未更改任何内容。请重新请求链接。', // 864d3ed4
    'err.account_link_changed_elsewhere': '保存过程中，您的账户在其他地方被更改，因此未更改任何内容。请重新请求链接。', // f854a5b7
    'err.account_email_missing': '您的账户没有邮箱地址，因此未发送任何内容。请先添加一个地址。', // 67925b3d
    'err.account_email_already_verified': '您的邮箱地址已确认，因此未发送任何内容。', // 2fbfbbbb
    'err.account_email_verification_too_many': '发给此账户的确认邮件过多，因此未发送任何内容。请等待一小时后重试。', // c3c99213
    'err.account_invitation_not_found': '找不到此邀请，因此未更改任何内容。请重新加载列表。', // f72870c8
    'err.account_invitation_superseded': '此账户已有密码，因此未发送邀请。对方可使用该密码登录，或使用“忘记密码？”。', // 632881a4
    'err.account_invitation_request_invalid': '无法读取该请求，因此未更改任何内容。请重新加载页面并重试。', // 36c5dfea
    'err.account_invitation_with_password': '邀请是让对方自行设置密码，因此不能同时指定密码。请将密码留空。', // ac9f4293
    'acct.paused.brakedTitle': '此用户名在此浏览器中已暂停登录', // bca3c46f
    'acct.paused.braked': '此用户名的错误登录次数过多，因此面板暂时不处理从此处使用它的登录。暂停会自动结束。', // 5b822b28
    'acct.paused.addressTitle': '来自您地址的登录尝试过多', // edca682c
    'acct.paused.address': '面板暂时不处理来自您互联网地址的更多登录。暂停会自动结束。', // 7165cf2d
    'acct.paused.busyTitle': '服务器正在处理大量登录', // 6af9c99c
    'acct.paused.busy': '您的登录尚未处理。请几秒后重试。', // 32e6eee4
    'acct.paused.wait': '请在{n}分钟后重试。', // c99810bb
    'acct.paused.now': '您现在可以重试。', // 4767bccb
    'acct.paused.mail': '如果您的账户有已确认的邮箱地址，则无需等待：打开邮件中的重置链接，设置新密码，然后立即在该浏览器中登录。如果收到多封重置邮件，只有最新一封中的链接有效。', // 51c8a087
    'acct.paused.mailOpen': '通过邮件重置我的密码', // 5cd1c54a
    'acct.demo.title': '演示账户', // 819adaa3
    'acct.demo.hint': '开发模式：点击一个角色即可填写表单。', // dbb113c6
    'users.rename': '更改用户名', // a090ed43
    'users.rename.dialogTitle': '更改 {name} 的用户名', // 41e54897
    'users.rename.desc': '此后该账户使用新用户名登录，目前所有的登录会话都会结束。请将新用户名告知对方。', // 9da635c0
    'users.rename.save': '保存用户名', // 27c9926c
    'users.rename.saving': '正在保存新用户名。无需其他操作；这需要几秒钟。', // cf062da5
    'users.rename.outcomeUnknown': '新用户名是否已保存尚不清楚。这不代表失败。列表已重新读取；如果仍显示旧用户名，请重试。', // ab31d3d5
    'users.renamed': '用户名已更改为 {name}。请告知对方使用它登录。', // 49b54dc5
    'account.username.title': '用户名', // b82e11da
    'account.username.desc': '您登录时使用的名称。更改后，您将使用新用户名登录；此浏览器保持登录状态，您账户的其他登录会话都会结束。', // 7ff60424
    'account.username.change': '更改用户名', // a090ed43
    'account.username.dialogTitle': '更改您的用户名', // 94545a69
    'account.username.current': '当前用户名', // 0c41221c
    'account.username.new': '新用户名', // c1d09b79
    'account.username.rule': '3到32个字符：英文字母、数字、点（.）、连字符（-）或下划线（_），以字母或数字开头。', // e58d0dba
    'account.username.password': '当前密码', // 72ed2bd7
    'account.username.passwordHint': '要求输入密码，是为了确保只有您本人能更改您的用户名。', // 22dd9fc5
    'account.username.save': '保存用户名', // 27c9926c
    'account.username.saving': '正在保存您的新用户名。无需其他操作；这需要几秒钟。', // 9b417ddc
    'account.username.outcomeUnknown': '您的新用户名是否已保存尚不清楚。这不代表失败。此页面显示的用户名已重新读取；如果仍是旧的，请重试。', // 1c1728d4
    'account.username.changed': '您的用户名已更改。今后请使用 {name} 登录。', // 4a299341
    'account.username.refusedNotFound': '您目前无法更改此账户，或者它已不存在，因此未更改任何内容。请重新加载页面，查看账户的当前情况。', // 4b9fc70d
    'account.username.refusedForbidden': '您的账户无权更改此用户名，因此未更改任何内容。管理员或该账户所属的代理商可以更改。', // 2cef6f4d
    'account.username.refusedOther': '无法保存用户名，因此未更改任何内容。请重试；如果问题持续出现，服务器管理员可以在“详情”下查看原因。', // 60d231fa
    'err.account_username_request_invalid': '无法读取该请求，因此未更改任何内容。请重新加载页面并重试。', // 36c5dfea
    'err.account_username_invalid': '无法使用此用户名，因此未更改任何内容。用户名为3到32个字符：英文字母、数字、点（.）、连字符（-）或下划线（_），以字母或数字开头。', // 9f4069ff
    'err.account_username_reserved': '此用户名为面板自身保留，因此未更改任何内容。请输入其他名称。', // 91b2f385
    'err.account_username_unchanged': '这已经是该账户的用户名，因此未更改任何内容。', // 1b3870ef
    'err.account_username_taken': '另一个账户已在使用此用户名，因此未更改任何内容。请输入其他名称。', // 1124e6e3
    'err.account_username_wrong_password': '当前密码不正确，因此未更改任何内容。请输入您登录时使用的密码。', // d0baf1ee
    'err.account_username_too_many_attempts': '尝试次数过多，因此未更改任何内容。请等待几分钟后重试。', // 6a5e1290
    'err.account_username_changed_elsewhere': '保存过程中，该账户在其他地方被更改，因此未更改任何内容。请重新加载页面并重试。', // 2d09a4b8
    'pnow.site_address_block.title': '部分网站程序缺少对云元数据地址的屏蔽', // b0b5f14e
    'pnow.site_address_block.title_off': '网站程序可能仍带有在此服务器上阻断其名称查询的屏蔽', // 3b14999b
    'pnow.site_address_block.title_not_checked': 'CelikPanel 尚未检查网站程序对云元数据地址的屏蔽', // 16d55b23
    'pnow.site_address_block.body_owner_changed': '服务器所有者更改了这些单元文件（或在其位置放置了其他内容），因此 CelikPanel 不会向其中写入使网站程序无法访问云服务商元数据地址的那一行：{domain}。请服务器所有者将该行添加到每个文件的 [Service] 部分，或添加到旁边同名且以 .d 结尾的文件夹中自己的 .conf 文件：{other} 然后运行 sudo systemctl daemon-reload，该命令不会重启任何内容。下次检查后，大约一小时内，此行会自动消失。', // e6a94e88
    'pnow.site_address_block.body_reload': '单元文件中已有使网站程序无法访问云服务商元数据地址的那一行，但 systemd 尚未读取这些文件。请管理员运行 sudo systemctl daemon-reload，该命令不会重启任何内容；CelikPanel 也会在下次检查时（大约一小时内）再次尝试。systemd 的回应记录在 Agent 日志中（sudo journalctl -u celikpanel-agent）。', // 253c0de8
    'pnow.site_address_block.body_reload_off': '该行已从单元文件中去除，但 systemd 尚未读取这些文件，因此这些程序的名称查询可能仍会失败。请管理员运行 sudo systemctl daemon-reload，该命令不会重启任何内容；CelikPanel 也会在下次检查时（大约一小时内）再次尝试。', // a277b4e6
    'pnow.site_address_block.body_busy': '这些程序或其网站当时正在进行操作，因此 CelikPanel 此次未更改它们：{domain}。无需任何人处理；CelikPanel 会在下次检查时（大约一小时内）再次尝试。', // 1db1c94d
    'pnow.site_address_block.body_in_move': '一次纳入网站限制的操作保留着这些单元的记录，因此 CelikPanel 不改动它们，留待该操作处理：{domain}。此行无需任何人处理：该操作自己的提示行会说明如何解决，之后 CelikPanel 会在首次检查时（大约一小时内）更改它们。', // 876b802a
    'pnow.site_address_block.body_move_running': '当时正在进行纳入网站限制的操作，因此 CelikPanel 此次未检查网站程序。无需任何人处理；它会在下次检查时（大约一小时内）再次尝试。', // 745189e9
    'pnow.site_address_block.body_update_running': '当时面板正在更新，因此 CelikPanel 此次未检查网站程序。无需任何人处理；它会在下次检查时（大约一小时内）再次尝试。', // ddc2c7cf
    'pnow.site_address_block.body_update_unknown': '无法读取一条面板更新记录，因此不清楚当时是否有更新正在进行，CelikPanel 此次未检查网站程序。无需任何人处理：此类记录在最后一次变动31分钟后自动失效，CelikPanel 会在下次检查时（大约一小时内）再次尝试。', // 598cb12b
    'pnow.site_address_block.body_write_failed': 'CelikPanel 无法写入这些单元文件，每个文件都保持原样：{domain}。请管理员在 Agent 日志中查看原因（sudo journalctl -u celikpanel-agent）并予以解决；CelikPanel 会在下次检查时（大约一小时内）再次尝试。', // a5a25a6b
    'pnow.site_address_block.body_read_failed': 'CelikPanel 无法读取这些单元文件，因此未更改它们：{domain}。请管理员在 Agent 日志中查看原因（sudo journalctl -u celikpanel-agent）并予以解决；CelikPanel 会在下次检查时（大约一小时内）再次尝试。', // ac972cfc
    'pnow.site_address_block.body_unexpected_form': '这些单元文件属于 CelikPanel，但其形式不是此步骤所能更改的，因此保持原样：{domain}。请管理员在 Agent 日志中查看原因（sudo journalctl -u celikpanel-agent）；CelikPanel 会在下次检查时（大约一小时内）再次查看它们。', // d46a78e4
    'pnow.site_address_block.body_folder_unreadable': 'CelikPanel 无法读取网站程序单元文件所在的文件夹，因此可能没有检查到每个程序。请管理员在 Agent 日志中查看原因（sudo journalctl -u celikpanel-agent）并予以解决；CelikPanel 会在下次检查时（大约一小时内）再次尝试。', // 8b0741c2
    'pnow.site_address_block.body_journal_unreadable': 'CelikPanel 无法读取此前一次纳入网站限制的操作记录，其中可能涉及任何程序，因此此次未更改任何程序。请管理员在 Agent 日志中查看原因（sudo journalctl -u celikpanel-agent）；CelikPanel 会在下次检查时（大约一小时内）再次尝试。', // 3d196c89
    'pnow.site_address_block.body_older': '这些单元采用较早形式的网站沙箱编写，因此 CelikPanel 不会自动向其中添加该行：{domain}。请管理员将其改为当前形式：AI 与自动化应用在“商店 → 目录管理”下使用“应用新沙箱”，Node.js 网站在“组件 → Node.js”下使用“将……个网站纳入沙箱”。之后的下次检查完成后，大约一小时内，此行会自动消失。', // e8afadc5
    'pnow.site_address_block.body_no_header': '这些单元文件没有 CelikPanel 的文件头，是由早期版本或服务器上的其他人编写的，因此 CelikPanel 不会更改它们：{domain}。请服务器所有者将该行添加到每个文件的 [Service] 部分：{other} 然后运行 sudo systemctl daemon-reload，该命令不会重启任何内容。下次检查后，大约一小时内，此行会自动消失。', // 9fe93923
    'pnow.site_address_block.body_off_waits': '此服务器使用的名称查询地址位于被拒绝的地址范围内，因此 CelikPanel 会从此处的网站程序中去除该屏蔽；对于以下单元，它正在等待当时进行中的某项操作或纳入限制的操作：{domain}。无需任何人处理；它会在下次检查时（大约一小时内）再次尝试。在此之前，这些程序的名称查询可能会失败。', // dffdefeb
    'pnow.site_address_block.body_off_failed': '此服务器使用的名称查询地址位于被拒绝的地址范围内，因此 CelikPanel 会从此处的网站程序中去除该屏蔽，但未能对以下单元执行：{domain}。这些程序的名称查询可能会失败。请管理员在 Agent 日志中查看原因（sudo journalctl -u celikpanel-agent）并予以解决；CelikPanel 会在下次检查时（大约一小时内）再次尝试。', // 35caac92
    'pnow.site_address_block.body_still_carries': '此服务器使用的名称查询地址位于被拒绝的地址范围内，因此 CelikPanel 不会在此写入该屏蔽，但按 systemd 加载的情况，这些单元文件仍带有该屏蔽，而 CelikPanel 不会更改它们（服务器所有者更改过它们，或者其形式不是 CelikPanel 所写的形式）：{domain}。这些程序的名称查询可能会失败。请服务器所有者从每个文件或其附加配置文件（drop-in）中去除列出这些地址的 IPAddressDeny= 行（使用 sudo systemctl cat 加单元名称可查看其位置），然后运行 sudo systemctl daemon-reload，该命令不会重启任何内容；或者将服务器的名称查询指向本地解析器。下次检查后，大约一小时内，此行会自动消失。', // 9094349b
    'pnow.site_address_block.body_not_read_now': '目前无法向 systemd 查询这些单元文件是否带有该屏蔽，因此 CelikPanel 未作判断：{domain}。无需任何人处理；CelikPanel 会在下次检查时（大约一小时内）再次查询。', // 18b0de91
    'pnow.site_address_block.body_older_off': '这些单元采用较早形式的网站沙箱编写，并且仍带有该屏蔽，因此其程序在此服务器上的名称查询可能会失败；CelikPanel 不会自动更改它们：{domain}。请管理员将其改为当前形式，该形式在此处不含该屏蔽：AI 与自动化应用在“商店 → 目录管理”下使用“应用新沙箱”，Node.js 网站在“组件 → Node.js”下使用“将……个网站纳入沙箱”。之后的下次检查完成后，大约一小时内，此行会自动消失。', // 7efe1e64
    'pnow.site_address_block.body_unknown': '目前无法将这些网站程序改为此版本的形式：{domain}。详情见 Agent 日志（sudo journalctl -u celikpanel-agent）；CelikPanel 会在下次检查时（大约一小时内）再次查看它们。', // 047abede
    'pnow.site_address_block.body_unknown_run': '目前无法将网站程序改为此版本的形式。详情见 Agent 日志（sudo journalctl -u celikpanel-agent）；CelikPanel 会在下次检查时（大约一小时内）再次查看它们。', // 41655e06
    'pnow.site_address_block.action': '打开监控', // 19ef7c4d
    'svcapps.sandbox.note.resolver_in_block': '此服务器通过 {address} 进行名称查询，该地址位于网站程序不得访问的云元数据地址范围内，因此 CelikPanel 不会在此向网站程序写入该屏蔽，否则它们的名称查询会中断。在网站访问范围规则生效的情况下，除名称查询外，这些规则仍会在所有端口上阻止网站访问元数据服务（除非服务器所有者放行了某个网站）。无需任何操作，任何功能也不会因此关闭。如果服务器所有者也希望使用该屏蔽，可将服务器的名称查询指向本地解析器，即在服务器自身上运行并代为向服务商解析器查询的解析器（例如 systemd-resolved）；之后 CelikPanel 会在下次检查时（大约一小时内）自动写入该屏蔽。', // 3dd73a4a
    'svcapps.sandbox.note.container': 'systemd 在此处运行于容器内（{name}），因此对云元数据地址的屏蔽和端口规则可能不起作用，CelikPanel 也无法确认。任何功能都不会因此关闭。服务器所有者可以在运行该容器的主机上，从该容器管理程序自身的设置中了解情况。', // 9f22efee
    'adminNext.you': '您（服务器管理员）', // e9f8d1e1
    'adminNext.openCatalog': '打开目录管理', // 06c282fd
    'adminNext.openUsers': '打开用户', // c8c051b2
    'adminNext.openPHPFPM': '打开 PHP-FPM', // 5dc84cb3
    'adminNext.openTool': '打开 {tool}', // 5cb0f0e1
    'adminNext.openMailSetup': '打开邮件设置', // 71f687d4
    'adminNext.openRights': '打开 {name} 的权限', // c5363dc1
    'adminNext.openAccount': '打开 {name} 的账户', // 4321183b
    'adminNext.access.notInPlan': '此订阅的套餐不包含文件访问。请在 {name} 的权限中授予；网站文件仍可在文件管理器中使用。', // 1fc47d14
    'adminNext.access.suspended': '此订阅已暂停，因此无法开放或更改访问，但仍可以关闭。请从 {name} 的账户中恢复订阅。', // a4a078dd
    'adminNext.access.sshNotInPlan': '此订阅的套餐不包含命令行。文件访问不受影响；请在 {name} 的权限中授予命令行。', // cc9b7bdd
    'adminNext.pool80': '{reseller} 的客户已使用每月流量总配额 {limit} 中的 {used}。达到 100% 时，其所有网站都会显示“已达到流量限制”，直到下月1日。请在 {reseller} 的权限中提高总配额。', // dfa44258
    'adminNext.pool100': '{reseller} 的客户已用完全部总配额 {limit}（{used}）。他们的网站会显示“已达到流量限制”，直到下月1日，或直到您在 {reseller} 的权限中提高总配额；邮件和数据库仍可正常使用。', // b3144fa3
    'adminNext.runAsRoot': '在服务器上以 root 身份运行：', // 18c8c753
    'adminNext.onDebian': '在 Debian 或 Ubuntu 上，以 root 身份：', // e5bb93f9
    'adminNext.onArch': '在 Arch Linux 上，以 root 身份：', // 38b2187a
    'adminNext.copied': '命令已复制。', // 35e1ede4
    'adminNext.copyFailed': '无法在此处复制命令。请选中后手动复制。', // 199906ee
    'adminNext.runtime.held': '{kind}在此服务器上处于安全锁定状态，因此无法在此创建或启动任何内容。确认安全后，请在“目录管理”中解除锁定，然后返回此处。', // 53714d86
    'adminNext.runtime.sandboxReduced': '{kind}正在等待：此服务器使用的是功能减少的沙箱，尚未获准用于此类内容。请修复服务器，或在“目录管理”中逐项接受缺少的保护；之后即可在此创建。', // 07386edf
    'adminNext.runtime.notOffered': '此服务器未提供{kind}。如果网站需要使用，请在“目录管理”中提供；之后即可在此创建。', // bdc6def4
    'adminNext.runtime.notGranted': '此订阅不包含{kind}。请在“用户”下将其加入该订阅的套餐；之后即可在此创建。', // 96b2deb7
    'adminNext.runtime.next.held': '确认安全后，请在“目录管理”中解除锁定。文件和设置会保留。', // 9e37d338
    'adminNext.runtime.next.sandbox_reduced': '请修复服务器，或在“目录管理”中逐项接受缺少的保护。', // 333b9d84
    'adminNext.runtime.next.not_offered': '在“商店 → 目录管理 → {kind}”中，阅读风险摘要，勾选各复选框，然后点击“提供给客户”。', // 354a186f
    'adminNext.runtime.next.not_included': '请在“用户”下将此类型加入该订阅的套餐：{kind}。', // e9eb7d36
    'adminNext.runtime.next.suspended': '请在“用户”下恢复该订阅。', // 8fd8d2a1
    'adminNext.runtime.next.oom': '请让程序减少内存使用，或在“目录管理”中提高内存限制。日志可能会显示是什么在增长。', // 1582cb0f
    'adminNext.runtime.next.wheel_unavailable': '请选择该软件包中为 Python {minor} 发布了 wheel 的版本，或在查看风险后，在“目录管理”中允许 Python 应用从源代码构建。', // cb4446b8
    'adminNext.svcapps.held': '此应用在此服务器上处于安全锁定状态，因此无法安装或启动。确认安全后，请在“目录管理”中解除锁定。', // fa3dbc64
    'adminNext.svcapps.notOffered': '此服务器未提供。如果网站需要使用，请在“目录管理”中提供。', // 08e887e0
    'adminNext.mail.keySigningFailed': 'DKIM 密钥已就绪，但无法启用 DKIM 签名，因此外发邮件仍未签名。请再次点击“生成 DKIM 密钥”；密钥会保留。如果再次失败，请在“组件”中打开邮件设置并选择“修复”。', // 892bdf06
    'adminNext.mail.autoSigningFailed': 'DKIM 密钥已就绪，但无法将 OpenDKIM 设置为使用它签名（原因见下方），因此外发邮件仍未签名。请点击“重试”；密钥会保留。如果再次失败，请在“组件”中打开邮件设置并选择“修复”。', // a84df9f3
    'adminNext.access.noSSHD': '此服务器没有 SFTP 所需的 OpenSSH 服务器。请以 root 身份使用系统的软件包管理器安装（openssh-server；在 Arch 上为 openssh），然后重新打开此页面。', // 3b4d99c6
    'adminNext.access.jailProgramsNamed': '以下工具未安装在此服务器上，因此命令行中没有：{names}。命令行的其他部分可以正常使用。请以 root 身份使用系统的软件包管理器安装它们，然后在此处重新保存访问设置。', // 88d50274
    'adminNext.access.toolsUnknown': '此系统上没有已知的 {names} 软件包：请以 root 身份使用系统的软件包管理器安装，然后重新打开此页面。', // 91360385
    'adminNext.access.confirmTitle': '安装 {packages}？', // cd81fa1f
    'adminNext.access.confirmMessage': 'CelikPanel 会在此服务器上安装发行版的官方软件包 {packages}，为命令行提供所需工具。其他内容不变；FTP 和 SFTP 继续工作。', // 7b7bf3e4
    'adminNext.access.progressTitle': '正在安装 {packages}', // 4016091e
    'adminNext.access.stepInstall': '正在安装官方软件包：{packages}', // 7e69b9ad
    'adminNext.access.stepCheck': '正在重新读取此网站的访问设置', // a53a1184
    'adminNext.webmail.not_installed': '网页邮箱已停用：此服务器上未安装 Roundcube。请安装网页邮箱组合，然后为 Roundcube 指定地址，所有邮箱即可使用。', // b777d4f2
    'adminNext.webmail.no_address': '网页邮箱已安装，但还没有自己的地址，因此各邮箱无法打开它。请在 Roundcube 页面为其指定地址，例如 mail.example.com；之后此卡片会显示该地址。', // 55907ae0
    'adminNext.webmail.not_answering': '网页邮箱已有地址，但 Roundcube 目前在该地址没有响应。请打开 Roundcube 页面，其中会说明原因以及如何重新启动。', // 95561344
    'adminNext.webmail.install': '安装网页邮箱', // 12718bde
    'adminNext.webmail.openRoundcube': '打开 Roundcube', // a79a6331
    'apps.catalogHint': '在此网站中安装现成应用。CelikPanel 会下载该应用的官方版本，与其固定的指纹核对，创建数据库，并运行应用自带的设置程序。一个网站只能有一个应用，且只有空网站才能安装，因此不会覆盖您的任何内容。', // ae1a78f6
    'apps.installedTitle': '此网站上', // fe8ce52c
    'apps.working': '正在服务器上处理。这可能需要几分钟；您无需任何操作。', // bf778fb2
    'apps.waitNothingToDo': '您无需任何操作；此页面会跟踪进展。', // 8cb79ac0
    'apps.step.database': '第1步，共3步：正在为 {name} 创建数据库。', // 3497d1f2
    'apps.step.files': '第2步，共3步：正在下载 {name}、核对其指纹并放置文件。', // 768d59b8
    'apps.step.setup': '第3步，共3步：{name} 正在进行自身设置。完成之前，网站会显示“准备中”。', // 007420e7
    'apps.step.removing': '正在移除 {name}。', // 9a190ea6
    'apps.status.applied': '已安装并正在运行。', // ee992072
    'apps.status.setupFailed': '{name} 的文件已就位，但其自身设置未完成，因此网站显示“准备中”。请点击“重试设置”，它会从停止处继续。如果再次失败，请将其移除并重新安装。', // 05d57354
    'apps.status.needsReview': '服务器的一次响应丢失，因此不清楚进行到了哪一步。请移除该应用以清理（只移除实际存在的内容），然后重新安装。', // aa373f28
    'apps.status.removeIncomplete': '移除 {name} 中途停止：无法删除其部分文件。凡是能放回占位页面的地方，网站都会显示占位页面。请再次点击“移除”，它会从停止处继续。如果再次停止，请管理员检查下列文件的所有者（必须属于该网站的用户）。', // e44c308f
    'apps.status.failed': '安装失败，网站上没有留下任何内容。', // 57ec2fda
    'apps.readyTitle': '{name} 已就绪。', // 18389b3c
    'apps.adminUser': '管理员', // e7d3e769
    'apps.adminPassword': '密码', // e7cf3ef4
    'apps.passwordOnce': '请立即保存此密码。它只显示一次；您确认后，CelikPanel 不会保留。登录后请在应用中更改密码。', // 753a40db
    'apps.savedIt': '我已保存', // d8163198
    'apps.openAdmin': '打开管理后台', // 8925ed1c
    'apps.showPassword': '显示密码（一次）', // 0bdf2e5f
    'apps.retrySetup': '重试设置', // 8e087204
    'apps.remove': '移除', // c3812fc4
    'apps.removed': '{name} 已移除。', // 25411c38
    'apps.removedKept': '{name} 已移除。移除开始后，有{count}项内容添加到网站的公开文件夹中；它们属于您，因此已保留：{items}。如果不需要，请使用文件管理器将其删除。', // a17f74f1
    'apps.removeTitle': '从此网站移除 {name}？', // cdea6a67
    'apps.removeExplain': '其文件和 Web 服务器规则将被移除，网站会重新显示占位页面。除非您在下方勾选，否则数据库会保留；您自己放在网站中的文件也会一并移除。', // 0cc7b74e
    'apps.removeDatabase': '同时删除其数据库 {database}（无法撤销）', // f227a40e
    'apps.removeData': '同时删除其数据文件夹 {folder}（您用户的文件；无法撤销）', // cee84444
    'apps.typeDomain': '输入 {domain} 以确认', // 28a181a6
    'apps.removeConfirm': '移除', // c3812fc4
    'apps.offerFirst': '此服务器尚未提供。请在“套餐与权限”的“已提供”中阅读说明后提供该应用，之后即可安装。', // abc275e4
    'apps.notOffered': '此网站无法使用。请联系{grantor}提供该应用。', // fb6ee628
    'apps.ready': '此网站已具备所需的一切。', // a75b41aa
    'apps.requirementsUnknown': '无法向服务器查询此网站是否具备所需条件。安装时会再次检查。', // bd0f63b0
    'apps.requirementsBusy': '服务器未及时响应，很可能是因为正在进行其他工作。无需任何人处理：请一两分钟后重新打开此页面；安装时也会再次检查。', // 8f71cad5
    'apps.requirementsRefused': '服务器拒绝检查此网站是否具备所需条件。请稍后重试；如果再次出现，请管理员向 CelikPanel 技术支持报告。', // 4075be1e
    'apps.phpUnsupported': '需要 PHP {range}', // f83aac69
    'apps.phpAction': '请在此网站的 PHP 设置中选择受支持的 PHP 版本。', // bd78b7dd
    'apps.missingPackages': 'PHP 缺少所需的扩展。请管理员安装：{packages}', // 9aac76bc
    'apps.installExtensions': '在“组件”中安装 PHP {php} 扩展', // ec490dba
    'apps.installExtensionsHint': '“组件”会从官方软件包安装 PHP {php} 及其标准扩展；完成后，请返回此处进行安装。', // d725c10e
    'apps.enableExtensions': 'PHP 停用了以下扩展；请管理员在 PHP 配置中启用：{extensions}', // d8eda509
    'apps.docRootNotEmpty': '网站的公开文件夹中已有文件。请使用文件管理器移动或删除它们，或使用新的子域名。', // c0f2f780
    'apps.docRootUnavailable': '无法读取网站的公开文件夹，因此目前无法在此安装任何内容。请服务器管理员检查此网站的文件夹。', // c4648ac9
    'apps.siteOccupied': '一个网站只能有一个应用。要在此安装其他应用，请先移除现有应用，或使用其他域名或子域名。', // 38895843
    'apps.siteOccupiedKeep': '一个网站只能有一个应用。要安装其他应用，请使用其他域名或子域名。', // 193bf4ee
    'apps.needsPHP.title': 'WordPress 等现成应用需要安装在 PHP 网站上，而此网站是其他类型。', // a0b35fab
    'apps.needsPHP.next': '请在“网站”部分的“网站类型”下，将此网站的类型更改为 PHP。', // bcfa7021
    'apps.needsPHP.titleProgram': 'WordPress 等现成应用需要安装在 PHP 网站上。此域名中有一个程序或 AI、自动化应用，只要它还在，就无法更改网站类型。', // aab410c1
    'apps.needsPHP.nextProgram': '请先在“程序”中将其移除，然后在“网站”部分的“网站类型”下，将此网站的类型更改为 PHP。', // 85860d13
    'apps.needsPHP.then': '返回“应用”：此处会列出此网站可以安装的应用。', // 19fdb957
    'apps.needsPHP.openType': '打开网站类型', // d8b09278
    'apps.needsPHP.openPrograms': '打开程序', // 124d48fe
    'apps.closed.title.customer': '此订阅不包含安装现成应用的功能。', // b60c1171
    'apps.closed.title.reseller': '此订阅未开放安装现成应用的功能。', // 11a57dcf
    'apps.closed.who.customer': '您的服务商', // 0250475d
    'apps.closed.next.customer': '请联系您的服务商，为此订阅添加应用安装程序。', // d61426bf
    'apps.closed.next.reseller': '请联系服务器管理员，在“商店”中为此订阅开放“一键安装 WordPress”。订阅的套餐也必须包含应用安装程序；如果是客户的订阅，由您在“用户”页面添加。', // 99b5539c
    'apps.closed.then': '之后，应用会列在此处。', // 59a9cfc5
    'apps.store.description': '允许订阅的所有者在其 PHP 网站上安装 WordPress 等现成应用。', // f93b5672
    'apps.store.given': '已授予“{subscription}”。如果订阅的套餐也包含应用安装程序，其所有者可在域名的“应用”部分安装应用。', // 02df90f2
    'apps.store.notGiven': '未授予“{subscription}”，因此其所有者无法安装现成应用。服务器管理员可在此处授予。', // 0cd83536
    'apps.store.notActive': '对“{subscription}”未生效，因此其所有者无法安装现成应用。服务器管理员可在此处重新授予。', // ffd287f0
    'apps.store.administrator': '服务器管理员无需此权限即可在任何网站上安装应用。', // 34a3a59c
    'apps.store.askProvider': '此订阅没有该权限。它由服务器管理员授予；如需获取，请联系您的服务商。', // 171df7f5
    'apps.details': '详情', // 45989de4
    'apps.licence': '许可证', // f3ec8e88
    'apps.extensions': 'PHP 扩展', // b60b4987
    'apps.database': '数据库', // fa7fe671
    'apps.disk': '空间', // 20eac5aa
    'apps.source': '来源', // 0e570ca6
    'apps.verified': '下载校验', // 4c2e1cf2
    'apps.pinnedSha': 'SHA-256 已在 CelikPanel 中固定；', // 9baebf8a
    'apps.risk': '说明', // d8da2c49
    'appOffer.title': '应用（应用安装程序）', // 3c38f021
    'appOffer.intro': '代理商和客户可以在其网站上安装的应用。只有您勾选的应用才会提供。撤回某个应用不会移除任何内容：网站会保留已有的应用，只是不能再新安装。“无限制”套餐会立即随之变化；其他套餐需要逐个添加应用。', // fc7fedde
    'appOffer.confirm': '提供 {name}？“无限制”套餐中的代理商和客户可以立即安装。说明：{risk}', // 3cade85a
    'rights.group.app': '应用', // 98e33b0f
    'dashboard.audit.action.app.credentials_shown': '查看了应用 {target} 的管理员密码（一次）', // 03893873
    'dashboard.audit.action.app.install_started': '开始安装应用 {target}', // 5cb8ba08
    'dashboard.audit.action.app.remove': '移除了应用 {target}', // e30b6fdc
    'dashboard.audit.action.app.setup_retry': '重新完成了应用 {target} 的设置', // 228188fe
    'err.APP_UNKNOWN': '此服务器的目录中没有该应用。未更改任何内容。', // 87f6ba6f
    'err.APP_ALREADY_INSTALLED': '此网站已有 {app}。未更改任何内容，也未重复启动任何操作。请在列表中打开它，或先将其移除再安装其他应用。', // cad414f3
    'err.APP_NEEDS_PHP_SITE': '应用需要安装在 PHP 网站中。未更改任何内容。请选择一个 PHP 网站，或先更改此网站的类型。', // f6ae4404
    'err.APP_PHP_UNSUPPORTED': '{app} 需要 PHP {range}；此网站运行于 PHP {php}。未更改任何内容。请在此网站的 PHP 设置中选择受支持的版本（如果缺少，请管理员在“组件”中安装），然后重新安装。', // 4dab4883
    'err.APP_EXTENSIONS_MISSING': '此服务器上的 PHP {php} 缺少 {app} 所需的扩展（{packages}）。未更改任何内容。请管理员在“组件”中安装 PHP {php}（PHP-FPM，版本 {php}），这会从官方软件包添加其标准扩展，或使用系统的软件包管理器安装这些软件包；然后重新安装。', // 4156951b
    'err.APP_EXTENSIONS_MISSING.action': '打开组件', // 6e8e28b3
    'err.APP_PREREQUISITES_UNKNOWN': '无法向服务器查询是否已为此应用做好准备。未更改任何内容。请稍后重试；如果问题持续出现，请管理员检查 CelikPanel Agent 和 PHP 是否正在运行。', // 296f113f
    'err.APP_PREREQUISITES_UNKNOWN.busy': '服务器未及时响应对 {app} 的检查，很可能是因为正在进行其他工作。未更改任何内容。无需任何人修复：请等待一两分钟，待该工作完成后重新安装。', // 2bb12a87
    'err.APP_PREREQUISITES_UNKNOWN.refused': '服务器拒绝检查此网站是否已为 {app} 做好准备。未更改任何内容。请重试；如果再次出现，请管理员将以下信息发送给 CelikPanel 技术支持：{cause}', // a5bd9c90
    'err.APP_DOCROOT_NOT_EMPTY': '网站的公开文件夹中已有文件，而应用只能安装到空网站中，以免覆盖您的内容。未更改任何内容。请使用文件管理器移动或删除这些文件，或使用新的子域名。', // 69f31f58
    'err.APP_DOCROOT_UNAVAILABLE': '无法读取网站的公开文件夹，因此未安装 {app}，也未更改任何内容。请服务器管理员检查此网站的文件夹，然后重新安装。', // 9c150248
    'err.APP_DISK_ROOM': '此应用的可用空间不足。未更改任何内容。请释放一些空间，或联系您的服务商获取更大的套餐。', // 5246ce2a
    'err.APP_NO_DATABASE_SERVER': '此服务器还没有数据库服务器，因此无法安装该应用。未更改任何内容。请您的服务商安装一个，然后重新安装。', // 757513ec
    'err.APP_NO_DATABASE_SERVER.administrator': '此服务器上未安装 MariaDB 服务器，因此无法为该应用创建数据库。未更改任何内容。请管理员在“组件”中安装 MariaDB，然后重新安装。', // 98c90538
    'err.APP_NO_DATABASE_SERVER.action': '安装 MariaDB', // ffd8c52e
    'err.APP_VERIFICATION_FAILED': '下载的 {app} 不是 CelikPanel 所固定的文件，因此已将其删除，未更改任何内容。请勿手动安装。请稍后重试；如果再次出现，请向 CelikPanel 报告。', // be7be825
    'err.APP_UNPACK_FAILED': '下载的 {app} 与固定的指纹一致，但无法安全解包，因此未更改网站上的任何内容。请稍后重试；如果再次出现，请将显示的消息一并报告给 CelikPanel。', // c3ff3589
    'err.APP_DOWNLOAD_FAILED': '无法从官方地址下载 {app}。未更改网站上的任何内容。请管理员检查此服务器能否访问互联网，然后重新安装。', // 6d7d7698
    'err.APP_SETUP_FAILED': '{app} 的文件已就位，但其自身设置未完成。网站显示“准备中”，以免他人代为完成设置。请在列表中点击“重试设置”，它会从停止处继续。安装程序自身最后的消息（如果有）显示在下方。', // 37ed80f8
    'err.APP_INSTALL_FAILED': '无法安装 {app}。下方列表会显示残留的内容（如果有）；请在那里将其移除以完成清理。', // a01d7256
    'err.APP_REMOVE_INCOMPLETE': '移除 {app} 中途停止；剩余内容位于网站的公开文件夹中。请再次点击“移除”，它会从停止处继续。如果再次停止，请管理员检查剩余文件的所有者（必须属于该网站的用户）。', // 482a1a38
    'err.APP_OPERATION_STATE': '在应用的当前状态（{status}）下无法执行此操作。未更改任何内容。列表会显示目前可以执行的操作。', // f5ddecf2
    'err.APP_REMOVE_CONFIRMATION': '输入域名以确认移除。未更改任何内容。', // a25b388b
    'certcover.title': '受保护的内容', // fecc2b5f
    'certcover.hint': '访客和邮件客户端连接到此域名的所有名称，以及它们是否受到受信任证书的保护。', // 71f2c7ea
    'certcover.checking': '正在检查受保护的内容…', // 67940270
    'certcover.unknown': '目前无法检查受保护的内容。这并不表示未受保护。', // b5f7d966
    'certcover.kind.domain': '网站', // f5123e95
    'certcover.kind.www': '带 www 的网站', // 3a1579aa
    'certcover.kind.alias': '网站的其他名称', // 24bba354
    'certcover.kind.webmail': '网页邮箱', // 9f3503b9
    'certcover.kind.mail_programs': '邮件客户端（提供给它们的名称）', // 5c9eca9d
    'certcover.kind.mail_name': '邮件名称（MX 记录和手动输入的设置）', // fda8f14d
    'certcover.kind.mail_setup': '邮件客户端的自动设置', // 7908db00
    'certcover.state.protected': '受保护', // b0ed2633
    'certcover.state.not_protected': '未受保护', // 8da8860f
    'certcover.state.unknown': '尚不清楚', // 117adf01
    'certcover.state.points_elsewhere': '指向其他位置', // 60479c08
    'certcover.state.no_address': 'DNS 中没有地址', // c68aea04
    'certcover.next.mail': '如果此域名的邮件在此服务器上，请将此名称的 A 记录指向 {ip}（{where}）。指向此处后，这里会出现“同时涵盖邮件名称”。如果邮件在其他地方，则无需任何操作。', // a35e91eb
    'certcover.next.site': '如果此名称应连接到此服务器，请将其 A 记录指向 {ip}（{where}）。指向此处后，这里会出现“使用此名称重新获取”。', // 8a5c99ce
    'certcover.where.here': '在此服务器的 DNS 记录中', // 4861d578
    'certcover.where.elsewhere': '在管理该域名 DNS 的地方，即您购买域名的公司或您的 DNS 服务', // 006d0d4c
    'certcover.ip.unknown': '此服务器的地址', // 01b4d8db
    'certcover.by.domain_certificate': '由此域名的证书保护，有效期至 {date}。', // e9dc5a42
    'certcover.by.server_mail_certificate': '由服务器的邮件证书保护，有效期至 {date}。', // 5f365793
    'certcover.by.webmail_certificate': '由网页邮箱自己的证书保护，有效期至 {date}。', // 8af8e097
    'certcover.reason.no_certificate': '此域名还没有证书。您在下方获取的证书将包含此名称。', // f18dcade
    'certcover.reason.not_in_certificate': '该名称指向此服务器，但不在证书中，因此使用它的程序会看到警告。', // 012893e0
    'certcover.reason.points_elsewhere': '该名称指向 {ips}，而不是此服务器。这不是故障：只有指向此处的名称才能包含在此服务器的证书中。', // fb4fd2b4
    'certcover.reason.no_address': '该名称在 DNS 中还没有地址，因此无法包含在证书中。', // 53bcd75f
    'certcover.reason.certificate_not_usable': '证书包含该名称，但目前无法使用；其状态显示在上方。', // 066eb917
    'certcover.reason.mail_not_using': '证书包含该名称，但邮件在该名称上仍使用服务器的证书响应。', // 47263626
    'certcover.reason.server_certificate_not_ready': '服务器的邮件证书尚未就绪。请服务器管理员在邮件设置页面获取。', // 3623273e
    'certcover.reason.mail_name_unknown': '服务器的邮件名称尚未设置。请服务器管理员在邮件设置页面设置。', // 8444e109
    'certcover.reason.webmail_no_certificate': '网页邮箱在此地址上响应，但没有该地址的证书。请服务器管理员在网页邮箱地址页面解决。', // ecc43f2c
    'certcover.reason.not_checked': '目前无法检查。这并不表示未受保护。', // 07bcbf70
    'certcover.action.cover_mail': '同时涵盖邮件名称', // 5f50a5fa
    'certcover.action.reissue': '使用此名称重新获取', // 4a1d8658
    'certcover.action.upload': '上传包含此名称的证书', // c6ea24a8
    'certcover.action.use_for_mail': '也用于邮件', // a187ba43
    'certcover.action.dns': '打开 DNS 记录', // 013522a2
    'certcover.action.mail_setup': '打开邮件设置', // d432b421
    'certcover.action.recheck': '重新检查', // fb7099ad
    'certcover.confirm.cover': '重新申请 {name} 的证书，并包含 {mailName}？之后，邮件会在 {mailName} 上使用该证书；邮件客户端保留现有设置。如果申请未成功，当前证书和邮件保持不变。', // 210bda99
    'certcover.confirm.reissue': '重新申请 {name} 的证书？该网站指向此服务器的所有名称都会包含在内。如果申请未成功，当前证书保持不变。', // b8feac40
    'certcover.confirm.useForMail': '让邮件在 {mailName} 上使用此证书？使用服务器名称设置的邮件客户端会照常工作。', // d7b7e5f3
    'certcover.done.covered': '证书现已包含 {mailName}，邮件正在使用该证书。', // 983e0067
    'certcover.done.useForMail': '邮件现已在 {mailName} 上使用此证书。', // 9c790ce0
    'certcover.note.mail_not_switched': '证书包含 {mailName}，但邮件未能开始使用它，因此邮件照常工作。请通过列表中的“也用于邮件”重试。', // b00b56d9
    'certcover.note.site_file_kept': '未包含 {mailName}，因为服务器所有者自行管理该网站的 Web 服务器文件。', // d2803117
    'certcover.form.mail': '包含 {name}（邮件）', // e8c314a0
    'certcover.form.mailHint': '这样，连接到 {name} 的程序（MX 记录和手动输入的设置）会收到该名称的证书。提供给邮件客户端的名称不变。', // a67edeea
    'certcover.form.mailElsewhere': '{name} 指向 {ips}，而不是此服务器，因此未包含在内。', // e24cb7fc
    'certcover.form.mailNoAddress': '{name} 在 DNS 中没有地址，因此未包含在内。', // 075d5369
    'certcover.form.mailIsServer': '{name} 是此服务器自己的邮件名称，并有自己的证书，因此此域名的证书不包含它。', // e6054bae
    'certcover.form.mailUnknown': '无法检查 {name} 是否指向此服务器；只有指向此服务器时，申请才会包含它。', // 7012a28a
    'certcover.mailHost.unknown': '目前无法检查此名称是否受到受信任证书的保护。', // 2895b36b
    'certcover.mailHost.protected.server_mail_certificate': '此名称受到受信任证书的保护（服务器的邮件证书，有效期至 {date}）。', // b15b88c4
    'certcover.mailHost.protected.domain_certificate': '此名称受到受信任证书的保护（此域名的证书，有效期至 {date}）。', // 373fe622
    'certcover.mailHost.fix': '打开“安全”', // 55ab2b27
    'opstep.mailCert.site': '正在重新写入邮件客户端的自动设置应答', // eaaabfd5
    'certcover.previousKept.in_use': '旧证书（certbot 的 {lineage}）仍保留，因为此服务器上的 {file} 仍在引用它，因此 certbot 会继续为其续期。当不再有任何内容引用它时，CelikPanel 会在之后的检查中将其移除。', // 42ed02d9
    'certcover.previousKept.owner_changed': '旧证书（certbot 的 {lineage}）仍保留，因为其续期设置在 CelikPanel 之外被更改。如果没有任何内容使用它，请在服务器上将其移除：sudo certbot delete --cert-name {lineage}', // 201d4273
    'certcover.previousKept.retry': '目前无法移除旧证书。无需任何操作：CelikPanel 会在下次检查时（12小时内）重试，并将原因写入其日志。', // c2802fea
    'services.phpToolProof.whyCheck': 'PHP-FPM {version} 无法打开 CelikPanel 的检查文件（HTTP {status}）；可在其“管理”窗口中点击“重新检查”进行修复', // 5c6d3e01
    'services.phpToolProof.whySaid': '它没有用自己的页面响应；服务器返回：{detail}', // dc8c6b90
    'services.installedWaitingSignatures': '{name} 已安装，正在首次下载病毒特征库，通常需要几分钟。您无需任何操作：下载完成后，其扫描程序会自动启动，“组件”会在下次检查时将其显示为运行中。', // ad7a82e7
    'services.phpToolProblem.versionGone': '{tool} 设置为使用 PHP {version}，但该版本已不再安装，因此 {tool} 无法响应。请在“组件”中打开 {tool}，并在“管理”中选择一个已安装的 PHP 版本。', // 0f3f645e
    'services.phpToolProof.moved': '{tool} 运行于 PHP {version}：它在 PHP {first} 上无法工作（{why}），因此使用了下一个已安装且具有所需扩展的 PHP 版本。您可以在 {tool} 的“管理”窗口中更改。', // 8d69b9bc
    'services.phpToolProof.notReady': '{tool} 已安装，但在 PHP {version} 上没有响应（{why}）。其状态显示为未就绪：请在“组件”中打开其“管理”窗口，那里会显示原因；点击“重新检查”会再次向它查询，而不会切换版本。', // 9d8a4a62
    'services.phpToolProof.whyMissing': 'PHP {version} 缺少 {extensions}', // 52eece29
    'services.phpToolProof.whyOther': '它没有用自己的页面响应', // 6fa97431
    'services.installRefused.notable': '未安装任何内容：安装还会带入下列未经确认的软件包，因为软件包管理器的答复在安装对话框显示之后发生了变化。请再次点击“安装”：对话框现在会列出它们供您确认。', // 7724ef8f
    'services.notable.why.new_php_version': '另一个 PHP 版本（{version}）的一部分', // f7b6ed8e
    'services.notable.why.apache': 'Apache Web 服务器', // 58e12c7a
    'services.notable.why.component': '另一个组件：{component}', // ab644249
    'services.notable.why.database_server': '数据库服务器', // 4b3b3db0
    'services.notable.why.upgrade': '已安装；虽然此次安装并未要求，但它会被升级', // 59ce04b3
    'services.notable.why.vendor_shared': '使用 {repo} 软件源的版本，而不是发行版的版本', // c6583d0a
    'services.notable.repoUnknown': '非发行版', // be49e7fe
    'services.notable.repoName.sury': 'Sury PHP', // f781b172
    'services.notable.repoName.pgdg': 'PostgreSQL (PGDG)', // 5bda3790
    'services.notable.repoName.netdata': 'Netdata', // 0be5e329
    'services.phpToolProblem.extensionsFailed': '无法为 PHP {version} 安装 {tool} 所需的 PHP 扩展，因此 {tool} 可能无法工作。请在“组件”中打开 {tool}，并在“管理”中重新选择 PHP {version} 或其他版本。', // 4508c654
    'services.mailProfiles.fallbackWarning': '{name} 已安装。目前还没有任何域名启用受信任的“安全邮件”证书，因此邮件客户端收到的是服务器的默认证书。除非有受信任的证书涵盖邮件主机名，否则它们会显示信任警告。要为某个域名使用其自己的证书，请启用受信任的证书并启用“安全邮件”。', // c86d8d9a
    'cinst.requiresTitle': '所需内容', // 143f0330
    'cinst.checking': '正在检查 {name} 所需的内容…', // cf6f74b4
    'cinst.unknownPlan': '目前无法检查 {name} 所需的内容。未更改任何内容。请点击“重试”；得到答复后，“安装”即可使用。', // 218df548
    'cinst.nothing': '无需其他内容：可独立工作。', // c30c1ac4
    'cinst.installed': '已安装', // f8b32f4e
    'cinst.installedVersion': '已安装：{version}', // 1737c41a
    'cinst.together': '尚未安装：将与 {name} 一起先行安装，采用发行版的版本。', // ed67e5be
    'cinst.unknownNeed': '是否已安装尚不清楚。请在此页面上扫描此服务器，然后重新打开此窗口。', // 688a0c41
    'cinst.forOther': '（用于 {name}）', // 24312b4e
    'cinst.reason.mail_setup': '未安装。它随邮件设置一起安装：请先使用此页面上的“邮件”卡片设置邮件，然后安装 {name}。', // aa4c3f27
    'cinst.reason.not_offered': '未安装，而且此系统不提供 {component}，因此无法在此安装 {name}。', // a290e85f
    'cinst.reason.conflict': '未安装：{holder} 在此服务器上承担相同的角色。如果 {name} 要使用 {component}，请先移除 {holder}。', // aa182631
    'cinst.reason.elsewhere': '未安装。请先在此页面上 {component} 自己的行中安装它，然后安装 {name}。', // 46381b97
    'cinst.blocked': '“安装”不可用：{name} 需要某项无法在此窗口中安装的内容。由谁处理：您。下一步：按照下方标出的行操作，然后重新打开此窗口。', // c1122a72
    'cinst.togetherSummary': '“安装”会在服务器上通过一次操作先安装 {names}，再安装 {name}。即使此页面关闭，操作也会继续；如果某个步骤失败，在此之前已安装的内容会保留，窗口中也会说明。', // 73d80a13
    'cinst.phpTitle': '{name} 使用的 PHP 版本', // 2e5d0ada
    'cinst.phpDefault': 'PHP {version}（发行版的版本）', // 7d1d7713
    'cinst.phpHint': '仅列出已安装的版本。之后您可以在“管理”窗口中将 {name} 切换到其他版本。', // 365b83cd
    'cinst.brings.component': '{component}（另一个组件）', // be5cf1e8
    'cinst.brings.new_php_version': 'PHP {version}，与此处已有的 PHP 并存', // 29cf0286
    'cinst.brings.apache': 'Apache Web 服务器', // de582289
    'cinst.brings.database_server': '数据库服务器', // 9024d8f5
    'cinst.brings.upgrade': '已安装的系统软件包将更新到更新的版本：{count}个', // 7dc6be08
    'cinst.bindFailed': '{tool} 已安装，但无法切换到 PHP {version}{why}，因此运行于 PHP {previous}。由谁处理：您。下一步：在 {tool} 的“管理”窗口中重新选择 PHP {version}，或保留 PHP {previous}。', // 5e2b4a0d
    'dashboard.audit.action.service.install.together': '安装了 {target} 及其所需内容', // cfb10308
    'dashboard.audit.action.service.install.together.failed': '未能完成 {target} 及其所需内容的安装', // fefa5673
    'dashboard.audit.action.service.install.together.recovered': '中断后完成了 {target} 及其所需内容的安装', // 48a4c40e
    'dashboard.audit.action.service.install.together.recovered.failed': '中断后未能完成 {target} 及其所需内容的安装', // 42efa05f
    'postfix.blocked.title': '按照当前设置，Postfix 无法向此服务器上的邮箱投递邮件：允许的最大邮件大于 Postfix 可以写入的最大邮箱文件。在解决此问题之前，收到的邮件会在队列中等待。', // 0daa68ae
    'postfix.blocked.action': '您作为服务器管理员可以在此解决：“修复邮件投递”会将该文件大小限制提高到最大邮件大小，不更改其他内容。之后，Postfix 会在大约一分钟内自动投递等待中的邮件。', // 3cc22c1a
    'postfix.blocked.detail': '在 /etc/postfix/main.cf 中，message_size_limit 大于：{names}。', // 4ca989df
    'postfix.blocked.fix': '修复邮件投递', // 4cbda823
    'postfix.blocked.progress': '正在修复邮件投递', // 671e0919
    'postfix.blocked.done': '邮件投递已修复：Postfix 对单个邮箱文件的限制现已与最大邮件大小一致，Postfix 也已重新加载。它会在大约一分钟内自动投递等待中的邮件；您可以在下方的队列中看到邮件发出。', // 79fd9237
    'postfix.blocked.still': '限制已保存，但 Postfix 中某项邮箱文件大小限制仍小于最大邮件大小，因此无法投递邮件；该限制可能在此期间在服务器上被更改。请在服务器上检查 /etc/postfix/main.cf 中此通知所指出的值。', // 015c522d
    'postfix.blocked.invalidTitle': 'Postfix 无法向此服务器上的邮箱投递邮件：/etc/postfix/main.cf 中某项单个邮箱文件的限制不是整数，因此 Postfix 不接受它。在更正之前，收到的邮件会在队列中等待。', // 30403864
    'postfix.blocked.invalidAction': '请服务器所有者在服务器上将 /etc/postfix/main.cf 中的 {names} 更正为以字节为单位的整数（0 表示无限制；不接受 50M 之类的单位），然后运行 sudo postfix reload。之后，Postfix 会在大约一分钟内自动投递等待中的邮件；请重新加载此页面查看。', // 7388867c
    'postfix.raised.virtual_mailbox_limit': 'Postfix 允许的最大邮箱文件已随之提高，从 {from} 提高到 {to}。', // c4724842
    'postfix.raised.mailbox_size_limit': 'Postfix 允许本地账户使用的最大邮箱文件已随之提高，从 {from} 提高到 {to}。', // 6e3d3e6e
    'postfix.unlimited.virtual_mailbox_limit': '由于最大邮件大小没有限制，Postfix 允许的最大邮箱文件现在也没有限制；此前为 {from}。', // 65f17886
    'postfix.unlimited.mailbox_size_limit': '由于最大邮件大小没有限制，Postfix 允许本地账户使用的最大邮箱文件现在也没有限制；此前为 {from}。', // 53bb6dea
    'pnow.mail_delivery_blocked.title': 'Postfix 无法向此服务器上的邮箱投递邮件', // 99a743e1
    'pnow.mail_delivery_blocked.body': '允许的最大邮件大于 Postfix 可以写入的最大邮箱文件（{other}）。在解决此问题之前，收到的邮件会在队列中等待。请管理员在 Postfix 页面通过“修复邮件投递”解决；解决后五分钟内，此行会消失。', // 05ec8c23
    'pnow.mail_delivery_blocked.body_invalid': '/etc/postfix/main.cf 中某项单个邮箱文件的限制不是整数，因此 Postfix 不接受它（{other}）。在服务器所有者于服务器上更正之前，收到的邮件会在队列中等待；Postfix 页面会说明方法。更正后五分钟内，此行会消失。', // 1565cd0a
    'pnow.mail_delivery_blocked.action': '打开 Postfix 页面', // 1b9b2aed
    'pnow.source.mail_policy': '邮件投递设置', // dbbef08e
    'life.audit.key.mailbox_file_limit_raised': 'Postfix 允许的最大邮箱文件，已随之提高（字节）', // 7bcf2d43
    'life.audit.key.local_mailbox_file_limit_raised': 'Postfix 允许本地账户使用的最大邮箱文件，已随之提高（字节）', // 05f28bb5
    'life.audit.key.mailbox_file_limit_unlimited': 'Postfix 允许的最大邮箱文件，现与邮件大小一样没有限制（此前的值，字节）', // 8849e464
    'life.audit.key.local_mailbox_file_limit_unlimited': 'Postfix 允许本地账户使用的最大邮箱文件，现与邮件大小一样没有限制（此前的值，字节）', // 1fc51a2b
    'component.phpTool.proofFailed': '{tool} 设置为使用 PHP {version}，但上次检查未得到 {tool} 自己的响应：{reason}。未切换任何内容。请点击“重新检查”：它会在 PHP {version} 上再次向 {tool} 查询，不更改其他内容，并显示检查结果。', // 03794fec
    'component.phpTool.checkAgain': '重新检查', // fb7099ad
    'component.phpTool.checkingAgain': '正在检查…', // ec963ffc
    'component.phpTool.checkWait': '正在再次查询运行于 PHP {version} 的 {tool}。最多需要半分钟；在此期间无需任何操作。', // c6c6cb2e
    'component.phpTool.checkPassed': '{tool} 在 PHP {version} 上已用自己的页面响应，现已就绪。', // afdd33be
    'component.phpTool.checkFailed': '{tool} 在 PHP {version} 上仍未用自己的页面响应：{reason}。未更改任何内容。请服务器管理员解决该原因，然后点击“重新检查”。', // fbfba1cf
    'component.phpTool.checkBusy': '此服务器上正在进行另一项更改，因此未启动检查。请在其完成后点击“重新检查”。', // e424f74c
    'component.phpTool.checkRefused': '检查未运行：{reason}。未更改任何内容。', // 86878732
    'component.phpTool.checkLost': '未收到检查的响应；未切换任何内容。卡片正在下方读取当前状态。', // a00459a9
    'component.phpTool.proofOnlyFailed': '{tool} 已运行于 PHP {version}，因此未切换或重写任何内容；它在该版本上仍未用自己的页面响应：{reason}。请解决该原因，然后点击“重新检查”。', // 037c77e1
    'component.phpTool.reconciling': '未收到响应，因此卡片正在读取当前状态（第{attempt}次，共{total}次）。不会再次发送任何内容，在此期间无需任何操作。', // 31b3aeb9
    'component.phpTool.reconcileBusy': '服务器上仍在更改某个 PHP 工具；卡片会等待其完成后再次读取。在此期间无需任何操作。', // ae2c5ad8
    'component.phpTool.reconciledMoved': '未收到响应，但现在读取到 {tool} 运行于 PHP {version} 并已就绪：切换已完成。', // 5cc8089d
    'component.phpTool.reconciledRead': '未收到响应；现在读取到 {tool} 运行于 PHP {current}。卡片下方显示的是当前状态；只有当它仍不是您想要的版本时才需要重新选择。', // 859d2191
    'component.phpTool.reconcileGaveUp': '未收到响应，且 {seconds} 秒内无法读取当前状态，因此是否已更改尚不清楚。不会再次发送任何内容。面板或其 Agent 可能正在重启：请点击“重试”以读取状态。', // 3abbc83d
    'component.phpTool.cause.check_unreadable': 'PHP-FPM {version} 无法打开 CelikPanel 的检查文件（HTTP {status}）；“重新检查”会以 PHP-FPM 可读取的文件权限重新放置该文件', // c863b06a
    'component.phpTool.cause.asset_unreadable': '其页面已响应，但样式表未以样式表形式返回（HTTP {status}），因此页面打开时会没有布局', // 3b49f16a
    'component.phpTool.cause.said': ' （服务器返回：{detail}）', // 4c38a7c4
    'svc.notInstalled': '未安装', // d177cdc0
    'svc.notInstalledHint': '此服务器上未安装 {name}。', // df2e8033
    'svc.notCheckedHint': '尚未在此服务器上检查过 {name}，因此是否已安装尚不清楚。请运行检查以了解实际情况。', // aff82b84
    'svc.checkingRecord': '正在读取此服务器上有关 {name} 的信息…', // 3d8298da
    'svc.recordUnread': '无法读取', // 51a02791
    'svc.recordUnknown': 'CelikPanel 无法读取此服务器上有关 {name} 的信息，因此未显示其状态，也不提供相关操作。这并不表示 {name} 缺失、已停止或未经检查。未更改任何内容。请重试。', // 93ec3203
    'svc.recordStale': '刚才无法重新读取 {name} 的状态，因此显示的是之前的结果。未更改任何内容。在重新读取之前，启动、停止和重启均不可用。', // f340c755
    'svc.installChecking': '正在检查是否有进行中的操作…', // 613d4922
    'svc.confirmStart': '启动 {name}？', // 4aa61b39
    'svc.confirmStop': '停止 {name}？', // d4294d4b
    'svc.confirmRestart': '重启 {name}？', // 52320eaa
    'svc.actionFailed': '无法完成该操作。', // 218a24ed
    'svc.install': '安装 {name}', // 15d27e18
    'svc.installing': '正在安装…这可能需要一分钟', // de8dcd08
    'postfix.tab.queue': '邮件队列', // e45cc4ca
    'postfix.tab.logs': '邮件日志', // 7a209e1c
    'postfix.active': '活动', // 92340695
    'postfix.deferred': '已推迟', // 1fc4d2e6
    'postfix.hold': '已保留', // 8e685d54
    'postfix.corrupt': '已损坏', // 65ab90ab
    'postfix.refresh': '刷新', // 0e916101
    'postfix.flush': '立即处理队列', // 0b73d564
    'postfix.deleteAll': '全部删除', // 97811183
    'postfix.empty': '邮件队列为空', // 0b8696d4
    'postfix.col.sender': '发件人', // c299f9b8
    'postfix.col.size': '大小', // 1af85190
    'postfix.col.arrival': '到达时间', // 794adbbc
    'postfix.confirmFlush': '立即处理邮件队列？', // 727ad57e
    'postfix.confirmDeleteAll': '删除队列中的所有邮件？此操作无法撤销。', // e1c39712
    'postfix.confirmDelete': '删除邮件 {id}？', // 9c137764
    'postfix.logsSoon': '邮件日志查看器即将推出。', // 757536f0
    'postfix.done': '队列操作已完成', // 00045f78
    'dovecot.uptime': '运行时间', // d63ab471
    'dovecot.connections': '活动连接', // c78f0593
    'dovecot.statsNote': '运行时间和连接数为实时读取。详细的登录和认证指标需要 Dovecot 的 stats 插件。', // b48639a7
    'dovecot.statsUnknown': '无法从服务器读取 Dovecot 的运行时间和连接数，因此未显示。这并不表示 Dovecot 已停止或没有连接。未更改任何内容。请重试。', // 5cbcd130
    'nginx.tab.global': '全局', // a258b30f
    'nginx.tab.ssl': 'SSL/TLS', // 0fb512e0
    'nginx.tab.rateLimits': '频率限制', // 6ed021f7
    'nginx.workerProcesses': '工作进程', // 862637da
    'nginx.workerConnections': '工作进程连接数', // 5563d10f
    'nginx.keepalive': 'Keepalive 超时', // 59826555
    'nginx.maxBodySize': '客户端请求体最大大小', // eca3dfc2
    'nginx.serverTokens': '服务器标识', // 4915ce38
    'nginx.gzip': 'Gzip', // 5eb190ff
    'nginx.sslProtocols': 'SSL 协议', // b4e62d6e
    'nginx.sslCiphers': 'SSL 加密套件', // 3b10e9bf
    'nginx.preferServerCiphers': '优先使用服务器的加密套件', // a4163d8c
    'nginx.rl.zone': '区域键', // 4a22027a
    'nginx.rl.size': '大小', // 1af85190
    'nginx.rl.rate': '频率', // 45b63ffd
    'nginx.emptyRateLimits': '未定义频率限制区域', // 4e0f0fa2
    'nginx.rl.name': '名称', // dcd1d522
    'nginx.global.checking': '正在读取 Nginx 的全局设置…', // 8fac23d6
    'nginx.global.unknown': '无法从服务器读取 Nginx 的全局设置，因此未显示。这并不表示它们未设置。未更改任何内容。请重试。', // a711e076
    'nginx.ssl.checking': '正在读取 Nginx 的 TLS 设置…', // 53388732
    'nginx.ssl.unknown': '无法从服务器读取 Nginx 的 TLS 设置，因此未显示。这并不表示它们未设置。未更改任何内容。请重试。', // 8afaf89d
    'nginx.rate.checking': '正在读取 Nginx 的频率限制区域…', // a685b1ff
    'nginx.rate.unknown': '无法从服务器读取 Nginx 的频率限制区域，因此未列出。这并不表示没有定义。未更改任何内容。请重试。', // be85909f
    'nginx.readonly': '只读，实时解析自 nginx -T。尚不支持在面板中编辑。', // 8c6ad152
    'pdns.repairTitle': '一键修复配置', // eeb0e896
    'pdns.repairDesc': '配置 SQLite（gsqlite3）后端，从 systemd-resolved 的 stub 监听器释放端口 53，将面板中的区域重新同步到 PowerDNS，并重启服务。', // 32367eb9
    'pdns.repairRun': '运行自动修复', // fc82de63
    'pdns.repairing': '正在修复…', // fb4c616e
    'pdns.repairConfirm': '这会覆盖 PowerDNS 的配置。继续？', // 5e4ac4c4
    'pdns.repairDone': 'PowerDNS 配置已修复。', // a44d422a
    'pdns.repairFailed': '配置修复失败。', // af325aae
    'pdns.repairFailedNext': '请解决上方所示的原因，然后再次点击“运行自动修复”。如果原因不明确，请查看此页面顶部的 PowerDNS 状态。', // f234f932
    'pdns.repairUnknown': '未收到服务器的响应，因此修复是否已运行尚不清楚。', // 55162170
    'pdns.repairUnknownNext': '请查看此页面顶部的 PowerDNS 状态。如果仍显示问题，请再次点击“运行自动修复”；重复运行是安全的。', // 7208d42c
    'pdns.repairSteps': '修复操作', // e1b8b720
    'pdns.step.backend': '配置 SQLite 后端（gsqlite3，支持 DNSSEC）', // 5c95bc92
    'pdns.step.conflict': '将面板中的区域重新同步到 PowerDNS', // 28c08b7e
    'pdns.step.port': '释放端口 53（stub 监听器）', // cdaf9d1f
    'pdns.step.restart': '重启服务', // 057fd244
    'pdns.managed': '由面板配置', // 16e48691
    'pdns.managedDesc': '这里特意不提供手动编辑的 PowerDNS 设置：面板会自行写入并维护该配置（SQLite 后端、端口 53、DNSSEC）。真正的 DNS 工作，即 DNS 记录，在各域名的“域名与 DNS”部分中管理。', // c04742ad
    'pdns.goDomainRecords': '管理 DNS 记录', // 9ea80a9c
    'pdns.readOnly': '只读', // 4fed3970
    'pdns.readOnlyNote': '此文件由面板管理，手动修改会在下次修复或同步时被覆盖。', // fec420a3
    'mariadb.tips': 'MariaDB 提示', // 5b2b066f
    'mariadb.tip.buffer': '调整 innodb_buffer_pool_size（约为内存的 70%）以提升性能。', // 97c01f52
    'mariadb.tip.logs': '如果服务无法启动，请查看错误日志。', // d5d0b4ab
    'vsftpd.configTitle': 'FTP 配置', // 558388a0
    'component.overview': '概览', // d4b1ea57
    'component.kind': '类型', // f5387f9b
    'component.kindService': '服务（有自己的守护进程）', // e749043c
    'component.kindRuntime': '运行环境（有多个版本，由各网站选择）', // 8d7bbef5
    'component.kindTool': '工具（仅文件，无守护进程）', // 912a8c27
    'component.unit': 'systemd 单元', // 4b2421f7
    'component.versions': '已安装的版本', // 1c06fe60
    'component.packageVersion': '已安装的版本', // 16a91770
    'component.packageVersionSource': '读取自系统的软件包数据库。', // b895b176
    'component.packageVersionKept': '于 {time} 读取自系统的软件包数据库。上次检查时软件包管理器正忙，因此显示此前读取的结果；下次检查会重新读取。', // 387fab81
    'component.packageVersionSeveral': '其软件包报告的版本不一致：', // 40f43bdd
    'component.packageVersionKeptLong': '一天多以来，每次检查时软件包管理器都处于忙碌状态。如果服务器上没有正在进行的安装或更新，请服务器管理员检查是否有软件包操作卡住。', // d9827e2b
    'component.packages': '软件包', // 40a20853
    'component.ports': '开放端口', // ea2d982b
    'component.portsNone': '无。仅限本机，未向互联网开放任何内容', // 0020f1f9
    'component.configFiles': '配置文件', // 1b82f5f5
    'component.configNone': '未找到此组件的配置文件。', // b671d43e
    'component.managed': '由面板管理', // b344bfc4
    'component.logs': '日志', // ea2100dc
    'component.logsFilter': '筛选…', // be331aa8
    'component.logsRefresh': '刷新', // 0e916101
    'component.logsEmpty': '没有日志条目', // 40ec09bf
    'component.logsEmptyHint': 'systemd 尚无 {unit} 的任何记录。', // c86dfb0e
    'component.logsFailed': '无法读取日志。', // 7f91cd47
    'component.checking': '正在读取此组件的记录…', // 8625e940
    'component.unknown': '无法从服务器读取此组件的记录，因此未显示其单元、版本、端口、配置文件和日志。这并不表示它没有这些内容。未更改任何内容。请重试。', // 917eb50c
    'component.checkingStored': '无法验证已存的记录，因此 CelikPanel 正在检查组件。未更改任何内容，您无需任何操作；检查完成后，此页面会显示相应内容。', // da4738c0
    'component.checkHeld': '此服务器上正在进行更改，因此暂时无法验证已存的记录。未更改任何内容。更改完成后，此页面会自动重新检查；点击“重试”可立即查询。', // 3cb19c46
    'component.absent': '此服务器的目录中没有组件“{id}”', // f751e1bf
    'component.absentHint': '服务器已响应，其列表中没有该组件。地址可能输入有误，或者此服务器不提供该组件。未更改任何内容。', // 6e85a55e
    'component.logsChecking': '正在读取 {unit} 的日志…', // 8249d9f0
    'component.logsUnknown': '无法从服务器读取 {unit} 的日志，因此未显示任何内容。这并不表示日志为空。未更改任何内容。请重试。', // 8f27d5b4
    'component.logsNoMatch': '日志中没有包含“{filter}”的行。', // 1f647998
    'postfix.queue.checking': '正在读取邮件队列…', // c8cf98db
    'postfix.queue.unknown': '无法从 Postfix 读取邮件队列，因此未显示。这并不表示队列为空。未更改任何内容。请重试；如果仍然失败，请在服务器上检查 Postfix 是否正在运行（sudo systemctl status postfix）。', // d183ad64
    'postfix.actionFailed': '服务器未确认该队列操作。下方正在重新读取队列。', // 64206f6b
    'postfix.deleteMessage': '删除邮件 {id}', // 125410d7
    'postfix.queue.unreadable': '无法读取邮件队列，因此未显示。这并不表示队列为空。未更改任何内容。请重试；如果仍然失败，请在服务器上运行 sudo postqueue -j 查看原因。', // d9ffa589
    'postfix.queue.unreadable.postfix_config': '无法读取邮件队列，因为 Postfix 不接受其自身的配置：/etc/postfix/main.cf 或 master.cf 中的某项设置有误，Postfix 的程序因此停止。这并不表示队列为空。未更改任何内容。请在服务器上更正 Postfix 所指出的设置，运行 sudo postfix check 直到不再输出错误，然后重试。', // ebe6b6b1
    'postfix.queue.said': 'Postfix 返回：{detail}', // b2a3e9de
    'component.phpTool.title': 'PHP 版本', // b6637025
    'component.phpTool.checking': '正在读取 {tool} 使用的 PHP 版本…', // 5cf40919
    'component.phpTool.unknown': '目前无法读取 {tool} 使用的 PHP 版本。未更改任何内容。', // 518c1420
    'component.phpTool.notInstalled': '未安装 {tool}。', // 6551b69c
    'component.phpTool.none': '尚未为 {tool} 记录 PHP 版本。请在下方选择；否则下次配置时会使用系统的默认 PHP。', // aaa16f6c
    'component.phpTool.current': '{tool} 运行于 PHP {version}。', // 7757a012
    'component.phpTool.stopped': '{tool} 运行于 PHP {version}，但 PHP-FPM {version} 未在运行，因此 {tool} 无法响应。请在 PHP-FPM {version} 的页面上启动它，或在下方选择其他版本。', // 7865fb3a
    'component.phpTool.gone': '{tool} 设置为使用 PHP {version}，但该版本已不再安装，因此 {tool} 无法响应。请在下方选择已安装的版本。', // 84de56c0
    'component.phpTool.onlyOne': '未安装其他 PHP-FPM 版本。要切换 {tool}，请先在 PHP-FPM 页面安装其他版本。', // 3fe8886f
    'component.phpTool.choose': '运行于', // f4b4b028
    'component.phpTool.apply': '使用 PHP {version}', // d0f4d36a
    'component.phpTool.moving': '正在切换到 PHP {version}…', // 0ba68dd0
    'component.phpTool.movingWait': '正在将 {tool} 切换到 PHP {version}：安装缺少的所需 PHP 扩展，检查并重新加载 Web 服务器，然后测试 {tool} 是否响应。这可能需要几分钟；在此期间无需任何操作。', // eaba9e9c
    'component.phpTool.note': '仅提供已安装的 PHP-FPM 版本。{tool} 正在使用的版本在切换 {tool} 之前无法移除。', // f025d919
    'component.phpTool.done': '{tool} 现在运行于 PHP {version}，并已在该版本上响应。', // af7bc89a
    'component.phpTool.restored': '{tool} 在 PHP {version} 上无法工作，因此已切换回 PHP {previous}。原因：{reason}', // ca42c117
    'component.phpTool.failed': '未能完成到 PHP {version} 的切换：{reason}', // efed87ca
    'component.phpTool.failedUnknown': '面板未给出原因', // 06d9f166
    'component.phpTool.answerLost': '未收到响应，因此是否已切换尚不清楚。卡片正在重新读取当前版本；请先查看，再决定是否重试。', // eda061da
    'component.phpTool.missingExtensions': '{tool} 运行于 PHP {version}，但其所需的 PHP 扩展软件包并未全部为 PHP {version} 安装，因此可能无法工作。请在下方选择 PHP {version} 并应用：切换过程会安装这些扩展并测试 {tool}。（此处读取的是已安装的软件包，而不是 PHP 是否已加载它们。）', // 993989e2
    'component.phpTool.cause.missing_extensions': 'PHP {version} 缺少 PHP 扩展 {extensions}', // bf6b69e3
    'component.phpTool.cause.extensions_install_failed': '无法为 PHP {version} 安装 PHP 扩展 {extensions}', // 475c71ff
    'component.phpTool.cause.wrong_version': '其页面由 PHP {running} 响应，而不是 PHP {version}', // 7d8e6e66
    'component.phpTool.cause.no_answer': '它在 PHP {version} 上没有响应', // f0c7b6a7
    'component.phpTool.cause.http_status': '其页面返回了 HTTP 状态 {status}', // 08458a2d
    'component.phpTool.cause.served_as_file': 'Web 服务器将其 PHP 文件作为普通文件发送，而没有运行它', // e132578c
    'component.phpTool.cause.tool_error': '其页面返回了错误', // d21aeda3
    'component.phpTool.cause.not_tool_page': '响应的内容不是它的页面', // 1702a31e
    'component.phpTool.cause.not_running': 'PHP-FPM {version} 未在运行', // f73ccdf5
    'component.phpTool.cause.version_not_installed': 'PHP {version} 未安装', // 946d5cc0
    'component.phpTool.cause.tool_not_installed': '它未安装', // 3929771b
    'component.phpTool.cause.unsupported': '此服务器只运行一个 PHP 版本，因此无需选择', // 9ad2b137
    'component.phpTool.cause.fpm_reload_failed': '安装扩展后，PHP-FPM {version} 未能重新加载', // 96bdc137
    'component.phpTool.cause.config_owner_edited': '其 Web 服务器配置（{detail}）在 CelikPanel 之外被更改，因此 CelikPanel 未覆盖它。请服务器管理员在该文件中设置 PHP 版本，或移除该文件，让 CelikPanel 写入自己的文件', // 4a3c20dd
    'component.phpTool.cause.config_prepare_failed': '无法准备其 Web 服务器配置', // b543bd69
    'component.phpTool.cause.config_read_failed': '无法读取其 Web 服务器配置', // a0e42581
    'component.phpTool.cause.config_write_failed': '无法写入其 Web 服务器配置', // 288385cc
    'component.phpTool.cause.nginx_rejected': 'Web 服务器（nginx）拒绝了新配置', // 4416e3c1
    'component.phpTool.cause.nginx_reload_failed': 'Web 服务器（nginx）未能重新加载', // 2f36382b
    'component.phpTool.cause.other': '服务器返回：{detail}', // bb53f1e6
    'services.subtitle': '此服务器上安装的所有内容：服务、运行环境和工具', // c68ee7f6
    'services.running': '运行中', // f4ccae29
    'services.stopped': '已停止', // 1a4f630a
    'services.notInstalled': '未安装', // d177cdc0
    'services.installedLabel': '已安装', // f8b32f4e
    'services.requiresLabel': '需要 {names}', // 9df85134
    'services.toolNeeds': '{name} 无法工作：未安装 {needs}。请重新安装 {needs}，或移除 {name}。', // 03c3d605
    'services.toolNeedsRemove': '移除 {name}', // e6a3c4a1
    'services.requiresHint': '请先安装 {names}，之后即可使用此项。', // a76d4855
    'services.start': '启动', // e4bb9f1e
    'services.repair': '修复并启动', // b15c17c1
    'services.repairWebmail': '修复网页邮箱', // 437b4e40
    'services.repairUnavailable': '无法修复，因为无法明确识别已安装版本的软件包。请检查已安装的版本，然后重新扫描。', // 7f8cb5ff
    'services.stop': '停止', // cae7d57b
    'services.restart': '重启', // 6b983a81
    'services.manage': '管理', // 5a234448
    'services.actionFailed': '服务操作失败', // 5821c199
    'services.action.said': '服务返回：{detail}', // ff93d749
    'services.action.ownerUnit': '该服务本身以 {owner_unit} 运行；{unit} 只是将其归为一组。', // f3fc6843
    'services.action.note.unit_marked_failed': '{unit} 已停止，未在运行。systemd 现在将 {failed_unit} 显示为失败（结果：{result}），而停止之前并非如此。该标记是 systemd 自己对单元停止过程的记录（结果为 exit-code 时，表示该单元的某个命令以错误退出），CelikPanel 不会改动它。在此状态下可以使用“启动”。要在不启动的情况下清除该标记，请在服务器上运行 {command}。', // 69ca19b3
    'services.action.note.unit_marked_failed_config': '{unit} 已停止，未在运行。systemd 现在将 {failed_unit} 显示为失败（结果：{result}），而停止之前并非如此。该标记是 systemd 自己对单元停止过程的记录，CelikPanel 不会改动它。{unit} 目前不接受其自身的配置（相关行见下方），而该单元的停止命令读取的是同一文件；在更正之前，它无法启动。要在不启动的情况下清除该标记，请在服务器上运行 {command}。', // e2bab91d
    'services.action.note.unit_not_settled': '{unit} 已停止，未在运行。CelikPanel 停止等待时，systemd 尚未完成对 {pending_unit} 的停止（其状态仍为 {state}），因此未读取到停止的最终结果；该单元最后可能被标记为失败。要查看 systemd 当前显示的状态，请在服务器上运行 {command}。不会再向该单元发送任何内容，也不会自动再次检查。', // fd670319
    'services.action.note.unit_state_not_read': '{unit} 已停止，未在运行。停止后无法从 systemd 读取 {pending_unit} 的状态，因此该单元最后是否被标记为失败尚不清楚。要查看 systemd 当前显示的状态，请在服务器上运行 {command}。不会再向该单元发送任何内容，也不会自动再次检查。', // 7417512a
    'services.scanNow': '扫描服务', // 5aa05300
    'services.rescan': '重新扫描', // ec4b3ecb
    'services.scanning': '正在扫描…', // 38d96da6
    'services.autoScanning': '正在检测已安装的组件…', // b4a0dff0
    'services.lastScan': '上次扫描：{time}', // 18ef1add
    'services.checkingNow': '正在检查此服务器…', // a13271c5
    'services.showingLastSeen': '显示的是上次看到的情况', // 4748f8ac
    'services.autoCheckFailed': '打开此页面时运行的检查未能完成，因此下方内容均未在此服务器上得到确认。请重新运行检查。', // b9ba2afa
    'services.scanFailed': '服务扫描失败。', // ba52c2a1
    'services.stateUnverifiedTitle': '服务状态需要确认', // f2d9f69c
    'services.stateUnverifiedHint': '某项服务器操作可能已完成，但无法确认最新状态，因此组件更改暂时锁定。每次打开此页面时，如果上次检查已过去几分钟，CelikPanel 会自动重新检查组件；检查显示新状态后，锁定即会解除。', // 6c527061
    'services.stateUnreadTitle': '无法读取组件状态', // ecd19f39
    'services.stateUnreadHint': '此页面未发送任何组件操作；它无法读取组件的当前状态。{reason}在扫描读取到状态之前，组件更改保持锁定；“重新扫描”会再次读取。', // 6003ee24
    'services.neverScanned': '尚未扫描服务', // 366c0983
    'services.neverScannedShort': '尚未扫描', // 50e631f6
    'services.neverScannedHint': '首次访问时会自动检测已安装的服务。缓存的结果会立即加载，并定期刷新。', // 1b0055b9
    'services.notCheckedTitle': '尚未检查此服务器', // 6ef0be81
    'services.notCheckedHint': '下列组件是此面板可以管理的组件。目前尚未在此服务器上检查任何一项，因此它们是已安装还是缺失都不清楚。请运行检查以了解实际情况。', // 61d9076d
    'services.conflictWith': '与 {name} 冲突', // 279577fe
    'services.conflictHint': '{name} 已在此服务器上承担该角色。要安装替代程序，请先将其移除。', // fde45957
    'services.cat.web': 'Web 服务器', // 5a476143
    'services.cat.database': '数据库', // 61d2afe2
    'services.cat.email': '邮箱', // 969ccbd3
    'services.cat.dns': 'DNS', // 020965a2
    'services.cat.security': '安全', // 8f6fb4eb
    'services.cat.cache': '缓存', // a76ce82a
    'services.cat.ftp': 'FTP', // e3a3425d
    'services.cat.monitoring': '监控', // 1dc83f60
    'services.cat.system': '系统', // 6725e7bb
    'services.cat.devtools': '开发工具（仅限管理员）', // 35f38217
    'services.installTitle': '安装 {name}', // 15d27e18
    'services.phpVersionNote': '已安装此发行版的默认 PHP 版本。其他版本可从 PHP 所在行的“版本”中安装；每个网站可选择自己的版本。', // 6d8c1790
    'services.expandAll': '全部展开', // a3e586be
    'services.collapseAll': '全部收起', // 25f7b372
    'services.search': '搜索服务…', // b0063315
    'services.noneInstalledYet': '此服务器上尚未安装任何内容。下方每个类别列出了可以安装的内容，现成组合排在最前。', // 2523c840
    'services.countInstalled': '共{total}个组件 · 已安装{installed}个', // 2ee152b6
    'services.mailSetupLink': '随邮件设置安装', // a4ea44c8
    'services.mailSetupHint': '此邮件服务器程序会随此类别顶部的“基础邮件”、“网页邮箱”或“带垃圾邮件防护的邮件”一起安装和设置。', // ffd366bb
    'services.installLinkInstalled': '{name} 已安装，因此没有需要安装的内容。其所在行显示在下方。', // 496b1f5f
    'services.installLinkBlocked': '无法通过此链接安装 {name}。未启动任何操作。下方其所在行会说明原因以及需要先做什么。', // ddef7a5e
    'services.bundles.chip.addNamed': '添加 {names}', // 9a9a39aa
    'services.matchCount': '显示{total}个组件中的{shown}个', // 19900787
    'services.noMatches': '没有与您的搜索匹配的组件。', // 05472718
    'services.versionToInstall': '要安装的版本', // 4dd7a9f0
    'services.versionDefault': '发行版默认', // cbcd2cb4
    'services.versionUnknown': '无法检查', // 06ae5eb7
    'services.versionsToggle': '版本', // f89ea270
    'services.instancesTitle': '已安装的版本', // 1c06fe60
    'services.instancesEmpty': '尚未安装任何版本。', // df1a67ba
    'services.systemRuntime': '系统', // bbc5e661
    'services.systemRuntimeHint': '在服务器上发现，并非由面板安装。面板只操作由它安装的内容。', // 5c94bd0a
    'services.removeVersion': '移除版本', // d94fe943
    'services.removeVersionTitle': '移除 {name} {version}？', // 82e57c58
    'services.removeVersionWarn': '移除此版本以及随之安装的软件包。在进行任何更改之前，CelikPanel 会列出使用它的网站和工具，并向软件包管理器查询确切会移除哪些内容；如果有任何未列出的内容，移除会被拒绝。', // c070eb72
    'services.versionRemoved': '版本 {version} 已移除。', // 1b43d9d6
    'services.ltsLoading': '正在从 nodejs.org 获取版本列表…', // e195ba7d
    'services.ltsFailed': '无法获取版本列表。', // d8141417
    'services.ltsRetry': '重试', // 942087cc
    'services.ltsInstalled': 'Node {major} 已安装', // 49031956
    'services.role.webServer': 'Web 服务器', // d7fcf547
    'services.role.dnsServer': 'DNS 服务器', // 9d764cc5
    'services.role.smtpServer': 'SMTP 服务器', // cd63d134
    'services.role.imapServer': 'IMAP 服务器', // ece968e7
    'services.role.kvStore': '键值缓存', // e89154a9
    'services.role.spamFilter': '垃圾邮件过滤器', // 4f71a360
    'services.versionSeveral': '多个版本', // 6bec22e0
    'services.versionFromPackages': '来自系统的软件包数据库', // 09503d0b
    'services.versionFromPackagesKept': '来自系统的软件包数据库，为此前读取的结果：上次检查时软件包管理器正忙', // 30fe059a
    'services.repo.requiredNote': '必需：此发行版不包含该组件的软件包，因此只能从厂商软件源安装。请启用该软件源以继续。', // d2bbe0a0
    'services.notOffered': '此发行版尚未提供', // 1c3dd745
    'services.notOfferedHint': '面板无法保证该组件在此 Linux 发行版上“安装后即可使用”，因此如实关闭此行，而不是在安装后才失败。', // faec6e33
    'services.unmanaged.line': 'CelikPanel 不在此服务器上管理 {name}。', // 2e28665b
    'services.unmanaged.blocks': '只要它仍处于安装状态，就无法安装 {names}。', // e59aa72c
    'services.unmanaged.remove': '如果您不使用它，请通过此行的“卸载”按钮（垃圾桶图标）将其移除。', // c3f74b84
    'services.manageDNSEngine': '管理 DNS 程序', // bbca071c
    'services.manageDNSEngineHint': '查看安装、激活、待命状态，或在 BIND 与 PowerDNS 之间进行安全切换。', // c1ae1c84
    'services.eolBadge': '已停止支持', // 154af805
    'services.eolHint': '上游已不再为此版本系列提供安全修复；仅在有无法升级的旧网站时才安装。', // ff254aca
    'services.phpVersionsHint': '各版本可并存安装；每个网站在其设置中选择自己的版本。', // 2ff51d3f
    'services.nodeInstallHint': '从 nodejs.org 下载，并与 Node.js 签名的校验和列表核对。', // b6ed039d
    'services.repo.note': '这会添加厂商软件源，并固定其签名密钥。您可以将其重新停用。', // bd1f45f6
    'services.repo.checking': '正在检查此组件是否需要额外的软件源…', // df6996eb
    'services.repo.unknown': 'CelikPanel 无法检查 {name} 在此服务器上是否需要额外的软件源，因此暂不提供安装。这并不表示缺少软件源。未更改任何内容。请重试。', // 8537bd10
    'services.repo.stale': '刚才无法重新读取 {name} 的软件源，因此下方显示的是之前的结果。未更改任何内容。在重新读取之前，无法安装，也无法更改软件源。', // 987914b3
    'services.repo.enable': '启用版本选择', // 55707740
    'services.repo.enabling': '正在启用…', // e22c2423
    'services.repo.chooseVersion': '选择版本', // ae8211ce
    'services.repo.distroDefault': '发行版默认', // 1ac5f0a0
    'services.repo.disable': '重新停用此软件源', // 42040ded
    'services.repo.confirm.enable.title': '启用 {name}？', // 76763c24
    'services.repo.confirm.enable.description': '这会将已签名的软件包来源添加到操作系统。在您选择软件包之前，不会安装任何软件包。', // 76cbf647
    'services.repo.confirm.enable.button': '启用软件源', // 7e7dcc8b
    'services.repo.confirm.disable.title': '停用 {name}？', // b7983500
    'services.repo.confirm.disable.description': '这会移除由 CelikPanel 管理的软件包来源。已从中安装的软件会保留。', // 649b5e56
    'services.repo.confirm.disable.button': '停用软件源', // 718db565
    'services.uninstall': '卸载', // fe199528
    'services.uninstalling': '正在卸载…', // a4e4bc88
    'services.retryWebmailCleanup': '重试清理网页邮箱', // 193172b2
    'services.retryingWebmailCleanup': '正在重试清理网页邮箱…', // 8ee6fe16
    'services.cleanupWebmail': '清理残留', // c719251b
    'services.cleaningWebmail': '正在清理残留…', // 66081100
    'services.cleanupWebmailHint': '永久移除残留的 Roundcube 应用数据，不会安装 Roundcube，也不会删除邮箱。', // 8b631af0
    'services.cleanupWebmailWhy': '如果此前 Roundcube 的安装或移除未完成并在此服务器上留下了文件，例如重新安装 Roundcube 失败时，请使用此功能。Roundcube 目前未安装。', // a8be6cfb
    'services.cleanupWebmailNotNeeded': 'Roundcube 已安装，因此没有需要清理的残留。要从头开始，请先从其所在行移除 Roundcube；如果之后仍有残留，就会提供清理功能。', // 990a5db5
    'services.installLinkUnavailable': '该链接要求安装 {package}，但它不是此页面可以在此安装的 PHP 版本。未启动任何操作。请在下方打开 PHP-FPM 的版本列表并选择版本。', // 2a3ab09f
    'services.cleanupWebmailTitle': '移除残留的 Roundcube 数据？', // 5e2e27ce
    'services.cleanupWebmailWarn': '这会永久移除残留的 Roundcube 应用文件和 Roundcube 自身的设置，包括其通讯录数据库。不会移除邮箱或 Maildir 数据，也不会安装 Roundcube。', // 70542d35
    'services.uninstallTitle': '卸载 {name}？', // 1725586d
    'services.uninstallWarn': '这会停止、停用并彻底清除下列软件包。依赖此服务的网站、数据库或邮件将停止工作。这样可以减小攻击面。', // 7f58d982
    'services.removal.removed.stopUnits': 'CelikPanel 会先停止 {name} 的服务，并使其不再随系统启动。', // 513e9605
    'services.removal.removed.apt': '软件包管理器（apt）会彻底清除下列软件包及其配置文件，以及仅因此次移除而不再使用的自动安装的软件包；此前就未使用的软件包会保留。在进行任何更改之前，apt 自身的模拟结果必须与此完全一致：如果会移除其他任何内容，移除将被拒绝，不做任何更改。', // 05734e1e
    'services.removal.removed.pacman': '软件包管理器（pacman）会移除下列软件包及其配置文件，以及不再被其他内容需要的依赖项。', // 437b91a2
    'services.removal.removed.packages': '软件包管理器会移除下列软件包。', // 5f6bd101
    'services.removal.removed.unsupported': '目前还无法在此系统上自动移除 {name}：CelikPanel 没有它在此软件包管理器中的软件包列表，因此“移除”会被拒绝，不做任何更改。服务器所有者可以使用操作系统的软件包管理器将其移除。', // fb414fd6
    'services.removal.warn.databaseFiles': '数据库文件可能会被删除：是否删除由软件包自身的移除脚本决定，该脚本运行时不会询问。如果这些文件重要，请先备份。', // 94618717
    'services.removal.kept.webmailTree': '邮箱和 Maildir 数据、其他网站，以及 Nginx 和 PHP-FPM 软件包均保持不变。', // da084dab
    'services.removal.hosted.certificates': 'CelikPanel 使用它续期的证书（{count}个）：{names}。这些证书将停止续期。', // c06c3e16
    'services.removal.hosted.unrecorded': 'CelikPanel 不记录哪些网站使用 {name}。', // b1acf1d8
    'services.removal.setupRequired': '服务器初始设置要求它所准备的每台服务器都有 {name}：其就绪检查会查找它，下次运行或扩展设置时会重新安装。', // 84cc438a
    'services.removal.hosted.vpn_peers': '无法再连接的 VPN 设备（{count}个）：{names}', // d7c7f41d
    'services.removal.hosted.ftp_accounts': '无法再登录的 FTP 账户（{count}个）：{names}', // 08654db9
    'services.removal.hosted.firewall.on': '面板防火墙已启用，开放了{n}个端口。CelikPanel 将无法再应用、更改或恢复它；已加载的规则可能会保留到服务器重启。', // 21043824
    'services.removal.hosted.firewall.off': '面板防火墙目前已停用；没有 {name}，CelikPanel 无法启用、更改或恢复它。', // ef383122
    'services.removal.hosted.firewall.unknown': 'CelikPanel 将无法再应用、更改或恢复面板防火墙；已加载的规则可能会保留到服务器重启。无法读取其当前状态。', // ef11a9b7
    'services.removal.nothing': '据 CelikPanel 所知，此服务器上没有任何内容依赖 {name}。在 CelikPanel 之外安装的内容可能仍在使用它。', // 939044cf
    'services.removal.checking': '正在读取移除 {name} 对此服务器的影响…', // 015d954a
    'services.removal.unknown': '无法读取移除 {name} 对此服务器的影响。未更改任何内容。您仍可以将其移除，但请先查看：“域名”和“数据库”会显示此服务器上运行的内容。', // c8e2cbc8
    'services.removal.factsUnread': '无法读取移除 {name} 会删除哪些内容，因此暂时无法移除。未更改任何内容。请重试；面板读取并显示将删除的内容后，即可移除。', // ae4f7f50
    'services.removal.factsWaiting': '目前无法向软件包管理器查询移除 {name} 会带走哪些内容（可能正在进行另一项软件包操作）。未更改任何内容，在得到答复之前，“移除”保持不可用。由谁处理：无需任何人处理；请稍后点击“重试”。', // e3c0a933
    'services.removal.removedTitle': '将移除的内容', // 3e441c53
    'services.removal.affectedTitle': '此服务器上受影响的内容', // a522c80a
    'services.removal.keptTitle': '将保留的内容', // 012db507
    'services.removal.removed.allVersions': '其所有已安装的版本以及随各版本安装的软件包也会被移除。', // f3cb6a1a
    'services.removal.removed.mailFilter': 'Postfix 会被设置为不再通过它传递邮件。', // 38cc5a12
    'services.removal.removed.databaseTools': '面板将停止提供其页面。', // eafcfe9d
    'services.removal.removed.mailConfigFolder': '其配置文件夹 {folder} 会被移除。您在其中添加的任何文件会先复制到 {kept} 下的新文件夹，只有 root 可以读取。', // 5c2d8063
    'services.removal.removed.mailQueueCount': '其队列中等待的{count}封邮件将永远不会投递。这些邮件的文件会留在 {queue} 中，直到您将其删除。', // 86c90ede
    'services.removal.removed.mailQueueOne': '其队列中等待的1封邮件将永远不会投递。该邮件的文件会留在 {queue} 中，直到您将其删除。', // 2f703151
    'services.removal.removed.mailQueueEmpty': '其队列（{queue}）中没有等待的邮件。', // d5b2d512
    'services.removal.removed.mailQueueUnknown': '无法读取其队列（{queue}）中有多少封邮件在等待。如果有，它们将永远不会投递；相应的文件会留在那里，直到您将其删除。', // 2fa52e7e
    'services.uninstalledOwnerCopied': '{name} 及其配置文件夹已移除。您可能添加过的{n}个文件的副本位于 {dir}。您自己的 systemd 附加配置文件（drop-in）已保留：{files}。', // d8c00022
    'services.uninstalledOwnerKept': '{name} 已移除。旁边属于您自己的文件已保留：{files}。', // 78739fbe
    'services.removal.removed.pgClusters': '其集群（{clusters}）会随之移除：包括 PostgreSQL 的配置、数据文件夹和日志，因此不会留下任何占用端口的内容。只要其中一个集群含有数据库，移除就会被拒绝。除 PostgreSQL 安装时创建的内容外，其中的其他内容（例如角色）会先保存到 /var/backups/celikpanel 下的压缩包中。', // 81527cf4
    'services.removal.removed.webmailTree': 'CelikPanel 会删除 Roundcube 的应用文件、其自身的设置和通讯录数据库，以及在 /webmail/ 提供网页邮箱的 Web 服务器条目。', // 006225c6
    'services.removal.command': '软件包管理器命令：', // c56152c8
    'services.removal.removed.aptKeepData': '软件包管理器（apt）会移除下列软件包，但不会彻底清除：其配置和数据会留在磁盘上。在进行任何更改之前，apt 自身的模拟结果必须与此完全一致：如果会移除其他任何内容，移除将被拒绝，不做任何更改。', // 50f19ed6
    'services.removal.kept.engineData': '数据会保留：{paths} 中的数据库和集群及其配置，包括在 CelikPanel 之外创建的内容。重新安装 {name} 后会原样使用它们。如需删除，由服务器管理员在服务器上另行操作。', // e890c80a
    'services.removal.kept.packages': 'CelikPanel 自身不会删除其他内容：不会触及网站文件、邮箱或数据库文件。软件包自身的移除脚本可能会删除该软件包创建的数据；删除哪些数据由您的发行版的软件包决定。之后您可以重新安装 {name}。', // ffc6dc18
    'services.removal.hosted.sites': '{name} 提供服务的网站（{count}个）：{names}', // 70301beb
    'services.removal.hosted.php_sites': '使用它的 PHP 网站（{count}个）：{names}', // bc3fb69e
    'services.removal.hosted.node_sites': '使用它的 Node.js 网站（{count}个）：{names}', // 0f5f0dea
    'services.removal.hosted.databases': '{name} 上的数据库（{count}个）：{names}', // 6d4c57d1
    'services.removal.hosted.mail_addresses': '此服务器上的邮箱地址和转发（{count}个）：{names}', // f7e4a4f3
    'services.removal.hosted.mail_domains': '邮件不再接受垃圾邮件检查的邮件域名（{count}个）：{names}', // 2fdad3b6
    'services.removal.hosted.mailboxes': '失去网页邮箱但邮件仍保留的邮箱（{count}个）：{names}', // 75934c4d
    'services.removal.more': '另有{n}项', // 405502ba
    'services.removal.blocks': '只要这些内容存在，CelikPanel 就不会移除 {name}：请先移动或删除它们。', // bcfb8df7
    'services.removal.requiredBy': '需要 {name} 并将停止工作的组件：{names}', // 2186df90
    'services.removal.alsoTools': '同时移除 {name} 的 Web 管理工具 {tools}；没有 {name}，它无法工作。不会删除任何数据库。', // 9731d870
    'services.removal.bundle': '现成组合“{bundle}”将不再完整。', // c2e5f8d0
    'services.removal.bundleUnnamed': '现成组合', // c1e514e2
    'services.removal.ports': '如果防火墙已启用，将根据仍安装的内容重新设置：{ports} 会关闭，除非面板或其他已安装的组件需要它们。', // c897bbbe
    'services.uninstalled': '{name} 已卸载。', // b0e80ff6
    'services.carried.on': '已启用', // 13001175
    'services.carried.off': '已停用', // ca7981b4
    'services.carried.turnOn': '启用', // 5a1f096a
    'services.carried.turnOff': '停用', // 06f0e210
    'services.carried.turningOff': '正在停用…', // c62412a2
    'services.carried.turnOffTitle': '停用 {name}？', // 855e3180
    'services.carried.verdict': '这会停用 {name}。', // 1dd09f8b
    'services.carried.name.dbmanager': 'CelikDBManager', // c0948860
    'services.carried.ports': '如果防火墙已启用，{ports} 会关闭。', // fd303e15
    'services.carried.turnedOff': '{name} 已停用。', // 5c6ff3ed
    'services.carried.turnedOffKept': '{name} 已停用。服务器所有者更改或替换过的文件保留在原处：{files}。', // 11408fa2
    'services.webmailCleanupCompleted': 'Roundcube 网页邮箱清理已完成。', // cde9ccc4
    'services.mutationReadiness.title': '暂时无法进行服务器更改。', // ff7c746a
    'services.mutationReadiness.checking': '正在检查服务器是否可以接受更改…', // 7be342bf
    'services.mutationReadiness.panel_operation_active': '另一项 CelikPanel 操作仍在进行。请等待其完成。', // 31f71143
    'services.mutationReadiness.agent_mutation_active': '此服务器上另一项组件更改仍在进行。请等待其完成。', // 34bc529f
    'services.mutationReadiness.host_lock_busy': '另一项服务器更改仍占用着操作锁。请稍候，然后重试。', // f2a42972
    'services.mutationReadiness.package_manager_active': '操作系统正在安装或更新软件包。请等待其完成。', // 4f783564
    'services.mutationReadiness.state_unverified': 'CelikPanel 无法可靠地确认服务器处于空闲状态，因此在能够确认之前，更改保持暂停。', // b26c90ab
    'services.mutationReadiness.autoResume': '此页面每隔几秒重新检查一次，并会自动解除此暂停；您无需重新加载页面。', // 81cd356b
    'services.confirm.start.title': '启动 {name}？', // 4aa61b39
    'services.confirm.start.description': '这会启动该服务的进程。使用它的功能可能会立即可以访问。', // d53beeca
    'services.confirm.start.button': '启动 {name}', // 11a49542
    'services.confirm.stop.title': '停止 {name}？', // d4294d4b
    'services.confirm.stop.description': '在重新启动之前，依赖此服务的网站或功能将不可用。', // 53a025e7
    'services.confirm.stop.button': '停止 {name}', // 300c88bb
    'services.confirm.restart.title': '重启 {name}？', // 52320eaa
    'services.confirm.restart.description': '该服务会停止并重新启动。活动连接可能会短暂中断。', // b3eb1cf6
    'services.confirm.restart.button': '重启 {name}', // 2c816c70
    'services.confirm.repair.title': '修复 {name}？', // abc219c5
    'services.confirm.repair.description': 'CelikPanel 将核对并调整其软件包和配置，并可能重启该服务。', // e9a43171
    'services.confirm.repair.button': '修复 {name}', // c510d585
    'services.confirm.install.title': '安装 {name}？', // 4344f776
    'services.confirm.install.description': 'CelikPanel 将下载并安装所需的软件，并可能启动服务。', // d2c3d9dc
    'services.confirm.install.button': '安装 {name}', // 15d27e18
    'services.installing': '正在安装…', // 530bcc35
    'services.bundles.attemptRunning': '正在安装此组合；页面会跟踪进展。', // 9af903c1
    'services.bundles.stopped.failed': '安装在 {component} 处停止；原因已显示在操作通知中。“继续”只会安装仍缺少的内容。', // dd0832ec
    'services.bundles.stopped.foreign': '此服务器上正在进行另一项操作；请在其完成后继续。', // bdae68b9
    'services.bundles.stopped.gated': '此服务器上的更改已暂停：{reason}请在重新允许更改后继续。', // 46f36b5d
    'services.bundles.stopped.refused': '{component} 的安装未启动；通知中已说明原因。请在原因解决后继续。', // bf50004a
    'services.bundles.gatedReadiness': '服务器目前还不能接受更改（原因见页面顶部）。', // dac71dcb
    'services.bundles.dialog.notNeeded': '不需要', // 9ccacf99
    'services.mailProfiles.plan.repairHint': '修复会补齐缺少的内容并验证设置；不会移除已安装的任何内容。', // 01d6cb3b
    'services.bundles.label': '现成组合：', // b2c51bdb
    'services.bundles.name.mail_core': '基础邮件', // 8f046dbd
    'services.bundles.name.mail_webmail': '网页邮箱', // 622fab29
    'services.bundles.name.mail_protected': '带垃圾邮件防护的邮件', // 6a95d719
    'services.bundles.name.db_postgresql_dbtool': 'PostgreSQL + CelikDBManager', // c4888a86
    'services.bundles.name.db_mariadb_dbtool': 'MariaDB + CelikDBManager', // 24e8252a
    'services.bundles.name.web_nginx_php': 'Nginx + PHP-FPM', // f8c85227
    'services.bundles.description.mail_core': '安装 Postfix 和 Dovecot，并将其配置为支持认证发信的邮件服务。', // 890ebcdd
    'services.bundles.description.mail_webmail': '基础邮件，外加 Nginx、PHP-FPM 和 Roundcube，因此也可以在浏览器中阅读邮件。', // dd357ce2
    'services.bundles.description.mail_protected': '基础邮件，外加 Rspamd，用于过滤收到的垃圾邮件并检查此服务器发出的邮件。', // be0b3e13
    'services.bundles.description.db_postgresql_dbtool': '为您网站的数据库安装 PostgreSQL，然后启用 CelikDBManager，以便在浏览器中管理。它监听端口 1925。', // 90a3b070
    'services.bundles.description.db_mariadb_dbtool': '为您网站的数据库安装 MariaDB，然后启用 CelikDBManager，以便在浏览器中管理。它监听端口 1925。', // 8564edd7
    'services.bundles.description.web_nginx_php': '安装 Nginx 和 PHP-FPM，并为 PHP 网站做好准备。', // 8168b369
    'services.bundles.descriptionFallback': '一起安装 {components}。', // 1bd38c37
    'services.bundles.step': '{n}/{total} · 正在安装 {component}', // 4cf8c2b8
    'services.bundles.checking': '正在检查组件…', // 0a813356
    'services.bundles.unknown': '检查组件后显示；面板会自动检查。', // 2ecf2b18
    'services.bundles.lastAttemptFailed': '上次尝试未完成。', // 5e7936cc
    'services.bundles.continue': '继续', // 31fbef16
    'services.bundles.dialog.title': '安装 {name}？', // 4344f776
    'services.bundles.dialog.titleContinue': '继续安装 {name}？', // 265882da
    'services.bundles.dialog.confirm': '安装{n}个组件', // f596ccd3
    'services.bundles.dialog.confirmOne': '安装1个组件', // 906b210c
    'services.bundles.dialog.confirmContinue': '安装其余{n}个', // 0fe8e6b3
    'services.bundles.dialog.alreadyInstalled': '已安装', // 9616d808
    'services.bundles.dialog.howItRuns': '组件会依次安装，各自显示进度。如果某个组件失败，会显示相应的说明，其后的组件不会启动安装；之后组合会显示“继续”，只安装仍缺少的内容。不会移除任何内容。', // d3ea39f7
    'services.bundles.version.recommended': '{version} · 发行版的版本 · 推荐', // 2a1df0ff
    'services.bundles.version.recommendedUnknown': '发行版的版本 · 推荐', // c1a5ed99
    'services.bundles.version.vendor': '{version} · {repo}', // 26e65a26
    'services.bundles.version.vendorRepo': '厂商软件源', // 0597f146
    'services.bundles.version.installed': '{version} · 已安装', // a4e0bbbf
    'services.bundles.version.change': '更改', // c0bf75bd
    'services.bundles.version.legend': '{name} 的版本', // dd92a5ad
    'services.bundles.version.optionDefault': '{version}：发行版的版本（推荐）', // 5b7c0e87
    'services.bundles.version.optionDefaultUnknown': '发行版的版本（推荐）', // bdaff61e
    'services.bundles.version.optionVendor': '{version}：来自 {repo}', // 82a55db8
    'services.bundles.version.runsOn': '运行于 PHP {version}', // 9a21f69c
    'services.bundles.refusal.php_extensions_unavailable': '{tool} 无法在此处运行于 PHP {version}：此服务器的软件源中没有 {packages}。请为 PHP-FPM 选择其他 PHP 版本。', // 39bed56b
    'services.bundles.refusal.php_version_unavailable': 'PHP {version} 在此服务器上不可用。请为 PHP-FPM 选择其他版本。', // 857b837f
    'services.bundles.refusal.php_version_unsupported': '{tool} 使用此系统唯一的 PHP；此处无法为其选择 PHP 版本。', // 0d40d30f
    'services.bundles.warn.distroTool': '{tool} 来自发行版，发行版针对 PHP {default} 构建并测试它。PHP {version} 通常可以工作，但发行版未对其进行测试。您可以继续。', // c84cac40
    'services.bundles.warn.eol': 'PHP 的开发者已不再为 PHP {version} 提供安全修复。', // 87d8701c
    'services.installPreview.checking': '正在向软件包管理器查询将安装的内容…', // f7a01de6
    'services.installPreview.unknown': '无法检查软件包管理器将安装哪些内容{why}。未更改任何内容。每次安装在运行之前都会在服务器上再次检查；如果会带入任何未在此处确认的内容，安装将停止，不会安装任何内容。', // 1e2ae0cb
    'services.installPreview.whyBusy': ' （正在进行另一项软件包操作）', // f6dfdf09
    'services.installPreview.reason.unmet_dependencies': '软件包管理器无法满足此次安装所需的依赖项{list}。', // 18b1f4cf
    'services.installPreview.reason.package_not_found': '此服务器的软件包列表中没有{list}。', // 37ced05c
    'services.installPreview.reason.lists_refresh_failed': '刷新 {repo} 软件源的软件包列表失败。', // 64bf7824
    'services.installPreview.reason.package_manager_busy': '服务器上的另一个程序正在使用软件包管理器（例如自动更新）。', // d232430a
    'services.installPreview.reason.timed_out': '软件包管理器未及时响应。', // 637b4b5c
    'services.installPreview.reason.agent_unreachable': '面板无法连接到服务器上的 Agent。', // d637f3dd
    'services.installPreview.reason.invalid_request': '无法在此检查该选择。', // 096688c8
    'services.installPreview.reason.other': '软件包管理器报告了错误。', // d1cebbae
    'services.installPreview.next.unmet_dependencies': '由谁处理：服务器管理员。下一步：选择发行版提供的版本，或打开此页面上的软件源卡片查看说明；然后点击“重试”。', // 4c0e0d87
    'services.installPreview.next.package_not_found': '由谁处理：服务器管理员。下一步：选择其他版本。每次安装前都会重新读取软件包列表。', // 0df3372e
    'services.installPreview.next.package_not_found_repo': 'CelikPanel 已刷新 {repo} 软件源的软件包列表，但其中仍没有所需内容。由谁处理：服务器管理员。下一步：打开此页面上的 {repo} 软件源卡片，查看软件包管理器的说明，然后点击“重试”。', // 77522730
    'services.installPreview.next.lists_refresh_failed': '由谁处理：服务器管理员。下一步：打开此页面上的 {repo} 软件源卡片，查看软件包管理器的消息（网络或签名密钥），然后点击“重试”。', // bfc67564
    'services.installPreview.next.package_manager_busy': '无需任何操作：它会自动完成。请一分钟后点击“重试”。', // 98d0362c
    'services.installPreview.next.timed_out': '目前无需任何操作：请一分钟后点击“重试”。', // e660716a
    'services.installPreview.next.agent_unreachable': '目前无需任何操作：请一分钟后点击“重试”。如果仍然失败，可能需要重启服务器上的 Agent。', // e3bfb58a
    'services.installPreview.next.invalid_request': '下一步：关闭此窗口并重新选择版本。', // 2795db4b
    'services.installPreview.next.other': '下一步：点击“重试”。如果再次出现，安装会在更改任何内容之前自行停止，并显示软件包管理器的消息。', // a6d50044
    'services.installPreview.nothingElse': '没有其他内容需要您同意：软件包管理器只会带入此组件所需的内容，其中没有另一个 PHP、Apache、其他组件或数据库服务器。', // 2c749110
    'services.installPreview.heading': '此次安装还会：', // f136e2cd
    'services.installPreview.selectedUnknown': '您选择的版本', // eda1613e
    'services.installPreview.replacedTitle': '将被替换的软件包', // d0060928
    'services.installPreview.replaced': '{distroOf} 的版本（{from}）将被 {repo} 软件源的版本（{to}）替换。', // 7e7947ae
    'services.installPreview.replacedNoVersions': '{distroOf} 的版本将被 {repo} 软件源的版本替换。', // b8a93a71
    'services.installPreview.whyOne': '原因：{selected} 仅在 {repo} 软件源中提供，并且需要该软件源版本的此软件包。', // 41049c87
    'services.installPreview.whyMany': '原因：{selected} 仅在 {repo} 软件源中提供，并且需要该软件源版本的这些软件包。', // 5499f9b4
    'services.installPreview.afterOne': '之后：此软件包的更新来自 {repo} 软件源，而不是 {distro}。', // 7f652cc9
    'services.installPreview.afterMany': '之后：这些软件包的更新来自 {repo} 软件源，而不是 {distro}。', // e736108c
    'services.installPreview.systemLibrary': '{package} 是系统库，此处的其他程序也在使用；今后它将从 {repo} 软件源更新。', // 83389e9f
    'services.installPreview.additionalTitle': '还会带入', // 4c67e78e
    'services.installPreview.note.new_php_version': '它会在此处已有的 PHP 之外另行安装，并随系统更新。', // 59f354ea
    'services.installPreview.note.apache': 'CelikPanel 通过 Nginx 提供服务；Apache 可能会尝试使用端口 80。', // c4c1577e
    'services.installPreview.note.upgrade': '操作系统自身的更新也会带来相同的版本。', // 8ad86ca0
    'services.installPreview.avoid': '如果您不想这样，请点击“取消”，然后选择 {distroOf} 自带的版本（{recommended}）。', // dfc89e2a
    'services.installPreview.avoidNoVersion': '如果您不想这样，请点击“取消”，然后选择 {distroOf} 自带的版本。', // 0f4625da
    'services.installPreview.confirm': '我已阅读上述更改并予以确认。', // 8df3251a
    'services.installPreview.distroOfUnknown': '发行版', // 9970e8dc
    'services.installPreview.distroUnknown': '发行版', // e98a0cbe
    'services.installPreview.vendorRefused': '{repo} 软件源原本会用自己的版本替换 {distro} 的以下软件包：', // fe550580
    'services.installPreview.vendorRefusedWhy': '无论确认什么，CelikPanel 都不会这样做：该软件源仅用于发行版未提供的版本。', // cd1f039b
    'services.installPreview.vendorNext': '在此服务器上，该软件源未限定到其组件。请服务器管理员在组件页面的软件源卡片上进行限定（或者，如果您自己的首选项文件有意允许这样做，则从服务器的命令行安装），然后重新检查。', // 44278e35
    'services.installPreview.existingData': '此服务器上有此前安装留下的数据：{paths}。安装会原样使用这些数据（PostgreSQL 会启动现有集群，MariaDB 会打开其中的数据库）。如果希望从空白开始，请服务器管理员先在服务器上将该文件夹移到别处。', // 4c87ae1c
    'services.phpNotReadyProof': '它已安装，但在 PHP {version} 上没有响应。请打开“管理”并选择 PHP 版本：切换过程会安装缺少的内容，并再次测试该工具。', // ed250116
    'services.phpNotReadyProofOthers': '它已安装，但在 PHP {version} 以及其他具有所需扩展的已安装 PHP 版本上都没有响应。请打开“管理”并选择 PHP 版本：切换过程会安装缺少的内容，并再次测试该工具。', // fded44c2
    'services.phpNotReadyProofModuleOff': '它已安装，但 PHP {version} 在 PHP-FPM 中停用了 {extensions}，因此无法响应。请将其启用（sudo phpenmod -v {version} -s fpm {modules}，然后 sudo systemctl restart php{version}-fpm），再在“管理”中重新选择 PHP {version}。', // 2e799a2b
    'services.bundles.operationLabel': '{component} ({n}/{total}, {bundle})', // 2b8c1a84
    'services.bundles.chip.mail_core': '基础邮件', // 8f046dbd
    'services.bundles.chip.mail_webmail': '网页邮箱', // 622fab29
    'services.bundles.chip.mail_protected': '带垃圾邮件防护的邮件', // 6a95d719
    'services.bundles.chip.db_postgresql_dbtool': 'PostgreSQL + CelikDBManager', // c4888a86
    'services.bundles.chip.db_mariadb_dbtool': 'MariaDB + CelikDBManager', // 24e8252a
    'services.bundles.chip.web_nginx_php': 'Nginx + PHP-FPM', // f8c85227
    'services.bundles.chip.install': '安装', // 569ca49f
    'services.bundles.chip.add': '添加', // 9fd728c6
    'services.bundles.chip.progress': '已安装 {n}/{total}', // a3f94803
    'services.bundles.chip.included': '已包含', // 7f0f70e6
    'services.bundles.chip.notVerified': '未验证', // 64f365a9
    'services.bundles.chip.unknown': '尚不清楚', // 53454c02
    'services.bundles.chip.verifiedLabel': '{name}，已安装并已验证', // 76d067dc
    'services.bundles.chip.includedLabel': '{name}，包含在 {other} 中，后者已安装并已验证', // c6b32e0d
    'services.bundles.short.component_requires': '需要 {required}', // 996ce356
    'services.bundles.short.component_conflict': '与 {conflicting} 冲突', // 3b4ac2c4
    'services.bundles.short.component_not_installable': '此服务器未提供', // d932c8ca
    'services.bundles.short.component_not_installable_named': '{component} 在此系统上不可用', // 33e260e2
    'services.bundles.short.dns_identity_not_ready': '正在等待邮件 DNS', // 369e46c5
    'services.bundles.short.hostname_unknown': '需要主机名', // 2de91ebd
    'services.bundles.short.database_tool_unavailable': 'CelikDBManager 无法在此面板中运行', // 152159ea
    'services.bundles.short.other': '目前无法安装', // 04d7d190
    'services.bundles.checkingBefore': '安装 {component} 前正在检查服务器…', // 27813c1a
    'services.bundles.repairEllipsis': '修复…', // fba2348f
    'services.bundles.installed.verified': '{name} 已安装并已验证。', // c7a579e3
    'services.bundles.installed.unverified': '{name} 已安装，但尚未验证。', // 260934f5
    'services.bundles.installed.included': '{name} 包含在 {other} 中，后者已安装并已验证。', // b2a67f02
    'services.bundles.installed.includedHow': '其组件通过 {other} 进行修复和检查。', // 257292ee
    'services.bundles.installed.repairHow': '修复会补齐缺少的内容，并重新检查邮件设置。不会移除任何内容。', // 954d84b0
    'services.bundles.installed.unverifiedHow': '上方有一部分未在运行。请从下方其所在行启动；页面顶部的“{rescan}”会重新读取组件。此窗口不会更改服务器上的任何内容。', // 2a5e7cc5
    'services.cleanupWebmailRow': '清理残留…', // bd1a9e17
    'services.cleanupWebmailRowNote.install': '此前 Roundcube 的安装未完成；其文件可能仍在此服务器上。', // 2ccfefaa
    'services.cleanupWebmailRowNote.removal': '此前 Roundcube 的移除未完成；其文件可能仍在此服务器上。', // 0081d4db
    'services.cleanupWebmailPath.tree': 'Roundcube 的应用文件、其自身的设置和通讯录数据库。', // d83cb210
    'services.cleanupWebmailPath.copies': '中断的安装或移除在旁边留下的副本。', // bbbd8332
    'services.cleanupWebmailPath.nginx': '在 /webmail/ 提供网页邮箱的 Web 服务器条目；之后会重新加载 Nginx。', // b9ab68bf
    'services.cleanupWebmailPath.socket': '网页邮箱的连接点（在不再有内容提供它之后）。', // e2644e8a
    'services.cleanupWebmailUntouched': '不会触及其他内容：邮箱和 Maildir 数据、其他网站、Nginx、PHP-FPM 以及已安装的软件包均保持不变。', // e04da2e7
    'services.bundles.about.mail_core': 'Postfix 和 Dovecot，配置为支持认证发信的邮件服务。', // 5adf22a6
    'services.bundles.about.mail_webmail': '基础邮件，配有 Nginx、PHP-FPM 和 Roundcube，因此也可以在浏览器中阅读邮件。', // b5553be2
    'services.bundles.about.mail_protected': '基础邮件，配有 Rspamd，用于过滤收到的垃圾邮件并检查此服务器发出的邮件。', // 0a829c02
    'services.bundles.about.db_postgresql_dbtool': '用于您网站数据库的 PostgreSQL，配有 CelikDBManager，可在浏览器中管理。', // eed4b049
    'services.bundles.about.db_mariadb_dbtool': '用于您网站数据库的 MariaDB，配有 CelikDBManager，可在浏览器中管理。', // f0c723d6
    'services.bundles.about.web_nginx_php': 'Nginx 和 PHP-FPM，已为 PHP 网站做好准备。', // 30cbde1a
    'services.bundles.mailWhy': '原因以及该怎么做', // 5a24a50b
    'services.mailProfiles.configureDNS': '配置 DNS', // a1265575
    'services.mailProfiles.dnsRequiredShort': '请先配置并发布服务器的 DNS 标识。', // 4fe3e716
    'services.mailProfiles.description.coreMail': '支持认证发信的 Postfix SMTP 和 Dovecot IMAP/POP3。', // 18a202c8
    'services.mailProfiles.description.webmail': '基础邮件，外加 Nginx、PHP-FPM 和 Roundcube 网页邮箱。', // 0c06d919
    'services.mailProfiles.description.protectedMail': '基础邮件，配有 Rspamd 垃圾邮件过滤。', // 80c62ccc
    'services.component.name.php-fpm': 'PHP-FPM', // aa8b34b8
    'services.component.name.node': 'Node.js', // 1fc0c785
    'services.component.name.python': 'Python', // 18885f27
    'services.component.name.nginx': 'Nginx', // b0146d71
    'services.component.name.apache': 'Apache', // 87ec4027
    'services.component.name.postgresql': 'PostgreSQL', // cc52d032
    'services.component.name.mariadb': 'MariaDB', // 2abb19ec
    'services.component.name.phpmyadmin': 'phpMyAdmin', // bf3d0c6b
    'services.component.name.phppgadmin': 'phpPgAdmin', // 04553b48
    'services.component.name.dbmanager': 'CelikDBManager', // c0948860
    'services.component.name.postfix': 'Postfix', // 54fefc0e
    'services.component.name.exim': 'Exim', // 630d8efe
    'services.component.name.rspamd': 'Rspamd', // 8d47ffb0
    'services.component.name.dovecot': 'Dovecot', // 087a97bc
    'services.component.name.roundcube': 'Roundcube', // 581df0d9
    'services.component.name.spamassassin': 'SpamAssassin', // bfa66a11
    'services.component.name.postfwd': '外发邮件限制（postfwd）', // f77a3054
    'services.component.name.git': 'Git', // b949c922
    'services.component.name.wireguard': 'WireGuard VPN', // 4b758822
    'services.component.name.certbot': 'Let’s Encrypt 客户端（certbot）', // 04d869d1
    'services.component.name.fail2ban': 'Fail2ban', // 453a002d
    'services.component.name.nftables': '防火墙引擎', // c74501a1
    'services.component.name.clamav': 'ClamAV', // 61252d54
    'services.component.name.bind': 'BIND', // bd3a7096
    'services.component.name.pdns': 'PowerDNS', // 01739be0
    'services.component.name.vsftpd': 'vsftpd', // 42af412d
    'services.component.name.redis': 'Redis', // a7f64157
    'services.component.name.valkey': 'Valkey', // 2392ad6b
    'services.component.name.memcached': 'Memcached', // 5b70138d
    'services.component.name.netdata': 'Netdata', // 0be5e329
    'services.component.name.cron': '计划任务（cron）', // 73687a5d
    'services.component.name.go': 'Go', // 6cc8519b
    'services.component.name.rust': 'Rust', // d9aa89fd
    'services.component.description.php-fpm': 'PHP FastCGI 进程管理器', // 669d6d9a
    'services.component.description.node': 'JavaScript 运行环境', // d7686df4
    'services.component.description.python': 'Python 运行环境（发行版）', // 11d6997b
    'services.component.description.nginx': '反向代理服务器', // 3ebff96b
    'services.component.description.apache': 'Web 服务器', // fc0480b1
    'services.component.description.postgresql': '数据库服务器', // b463e067
    'services.component.description.mariadb': '数据库服务器', // b463e067
    'services.component.description.phpmyadmin': 'MariaDB/MySQL 的 Web 管理工具', // 2dc29728
    'services.component.description.phppgadmin': 'PostgreSQL 的 Web 管理工具', // d5dcbfe6
    'services.component.description.dbmanager': '在浏览器中查看和更改 MariaDB 与 PostgreSQL 数据库。它随面板提供，无需下载任何内容。', // 89e7e37f
    'services.component.description.postfix': 'SMTP 服务器', // 971015d8
    'services.component.description.exim': 'SMTP 服务器', // 971015d8
    'services.component.description.rspamd': '垃圾邮件过滤与 DKIM', // 8b03acbf
    'services.component.description.dovecot': 'IMAP/POP3 服务器', // ae4a573e
    'services.component.description.roundcube': '网页邮箱', // 622fab29
    'services.component.description.spamassassin': '垃圾邮件过滤器', // 5399137f
    'services.component.description.postfwd': '邮箱的每小时发信限制', // c9120202
    'services.component.description.git': '用于 Git 部署的版本控制客户端', // f5c96776
    'services.component.description.wireguard': '内置 VPN 服务器', // 100c76ba
    'services.component.description.certbot': 'SSL 证书提供程序', // 71affa27
    'services.component.description.fail2ban': '入侵防护', // aaf8df1a
    'services.component.description.nftables': 'nftables：面板防火墙的数据包过滤引擎', // c2a27b4e
    'services.component.description.clamav': '杀毒软件 / 恶意软件扫描程序', // 6a4d7936
    'services.component.description.bind': 'DNS 服务器', // 3ed48b0e
    'services.component.description.pdns': 'DNS 服务器', // 3ed48b0e
    'services.component.description.vsftpd': 'FTP 服务器', // ff5dfb9b
    'services.component.description.redis': '缓存服务器', // a902ba21
    'services.component.description.valkey': '缓存服务器', // a902ba21
    'services.component.description.memcached': '缓存服务器', // a902ba21
    'services.component.description.netdata': '实时指标采集程序', // e02c89cd
    'services.component.description.cron': '运行计划任务的原生 cron 守护进程', // 410a820a
    'services.component.description.go': '来自您的 Linux 发行版的 Go 编译器和工具。版本由发行版决定，可能比最新的 Go 旧。供管理员在此服务器上自己使用；客户的程序以已构建好的形式上传，并在沙箱中运行。', // c4f2e7bd
    'services.component.description.rust': '来自您的 Linux 发行版的 Rust 编译器和 Cargo。版本由发行版决定，可能比最新的 Rust 旧。供管理员在此服务器上自己使用；客户的程序以已构建好的形式上传，并在沙箱中运行。', // 9508591b
    'services.mailProfiles.code.state_unverified': '服务状态尚未确认；下次组件检查时会进行确认。', // a1ae80a4
    'services.mailProfiles.code.state_incomplete': '读取到的服务状态不完整；下次组件检查时会重新读取。', // ab5a2760
    'services.mailProfiles.code.catalogue_incomplete': '服务器的方案目录不完整。', // 7b0318e9
    'services.mailProfiles.code.hostname_unknown': '无法读取此服务器自身的主机名，因此无法确定邮件主机名。', // 3c7f1eee
    'services.mailProfiles.code.dns_identity_not_ready': 'DNS 标识尚未就绪。在安装邮件方案之前，请先安装受支持的 DNS 服务器，并在“服务器 → DNS 与关联服务器”中保存共用的域名服务器名称和运行模式。', // 1010044c
    'services.mailProfiles.code.component_not_installable': '无法在此服务器上自动安装 {component}。', // e3ee62d5
    'services.mailProfiles.code.component_not_installable.platform': '无法在此服务器的平台上自动安装 {component}：{platform}。', // 79e6f499
    'services.mailProfiles.code.component_conflict': '{component} 与已安装的 {conflicting} 冲突。', // f8d4bf00
    'services.mailProfiles.code.component_requires': '{component} 需要{required}，但它不在此方案中。', // db9b99f9
    'services.mailProfiles.code.component_requires.many': '{component} 需要{required}，但它们不在此方案中。', // 9c0077b7
    'services.mailProfiles.requirementAnd': '和', // 6201111b
    'services.mailProfiles.role.web-server': 'Web 服务器', // d7fcf547
    'services.mailProfiles.role.smtp-server': 'SMTP 服务器', // cd63d134
    'services.mailProfiles.role.imap-server': 'IMAP 服务器', // ece968e7
    'services.mailProfiles.role.spam-filter': '垃圾邮件过滤器', // 4f71a360
    'services.mailProfiles.role.antivirus': '杀毒软件', // 00f741ee
    'services.mailProfiles.role.dns-server': 'DNS 服务器', // 9d764cc5
    'services.mailProfiles.role.kv-store': '键值存储', // ea802662
    'services.mailProfiles.code.repair_to_verify': '组件正在运行。请运行“修复”，以验证并核对调整完整的邮件方案，包括邮件 TLS 和认证发信。', // f63956cc
    'services.mailProfiles.code.webmail_unverified': '网页邮箱的运行环境是否就绪尚未确认；下次组件检查时会进行确认。', // a40aeb81
    'services.mailProfiles.code.roundcube_not_ready': 'Roundcube 已安装，但其 Unix 套接字运行环境尚未就绪。', // 96e747cd
    'services.mailProfiles.code.database_tool_unavailable': '此面板无法运行 CelikDBManager，因此只安装数据库引擎。请安装已发布的 CelikPanel 版本，然后在“组件”中启用该工具。', // b6b59361
    'services.mailProfiles.code.webmail_cannot_send': '网页邮箱无法发信：其配置没有通过加密及相应的证书设置将邮件交给此服务器的发信服务。“当前问题”中会指出相关文件和步骤。', // 86e3b12a
    'services.mailProfiles.code.partly_present': '部分组件已存在。安装此方案会补齐完整的计划，不会移除已有的服务。', // 81866c9a
    'services.mailProfiles.attemptError': '上次尝试报告：{error}', // b03a2bd7
    'services.mailProfiles.attemptUnconfirmed': '上次尝试已停止，因为 CelikPanel 无法确认其中某个步骤的结果。为此无需在服务器上检查或修复任何内容：请再次启动安装；已完成的内容会保留。', // 90b3f4a6
    'services.mailProfiles.plan.title.install': '安装 {name}', // 15d27e18
    'services.mailProfiles.plan.title.continue': '继续安装 {name}', // 2dc6ca7e
    'services.mailProfiles.plan.title.repair': '修复 {name}', // c510d585
    'services.mailProfiles.plan.description': '启动之前，请查看由服务器生成的计划。在您确认之前，不会更改任何内容。', // e661c8a2
    'services.mailProfiles.plan.component': '组件和软件包', // d5dfcd7c
    'services.mailProfiles.plan.version': '版本', // dd167905
    'services.mailProfiles.plan.installed': '已安装', // f8b32f4e
    'services.mailProfiles.plan.repositoryCandidate': '启动时软件源中的候选版本', // 57707f86
    'services.mailProfiles.plan.roundcubeNewest': '最新的已签名 1.6 版本', // a097fb91
    'services.mailProfiles.plan.serviceImpact': '对服务的影响', // 586dbe95
    'services.mailProfiles.plan.restarts': '以下服务可能会重启或重新加载：{services}。', // 4a87dba2
    'services.mailProfiles.plan.noRestarts': '预计无需重启任何守护进程。', // 94c30b81
    'services.mailProfiles.plan.firewallImpact': '对防火墙的影响', // 19ec7cf3
    'services.mailProfiles.plan.ports': '此方案需要以下入站端口：{ports}。', // 9d1d7ed8
    'services.mailProfiles.plan.noPorts': '此方案不会添加入站端口。', // 201ea8eb
    'services.mailProfiles.plan.tls': '将核对并调整邮件 TLS 和认证发信。如果没有启用受信任的“安全邮件”证书，则使用本地自签名证书作为后备。', // fab290f7
    'services.mailProfiles.plan.partialProgress': '此操作可以恢复，但如果后续验证失败，已完成的软件包和配置步骤会保留。', // 62dc50a2
    'services.mailProfiles.plan.acknowledgement': '我已查看上述软件包以及对服务、防火墙和 TLS 的影响。', // 49951f40
    'services.mailProfiles.hostname.title': '邮件主机名', // 92572393
    'services.mailProfiles.hostname.settled': '邮件服务使用已保存的地址 {hostname}。系统主机名保持不变。', // e29b9602
    'services.mailProfiles.hostname.label': '邮件服务器对外使用的名称', // 28ad9184
    'services.mailProfiles.hostname.hint': '系统主机名：{current}。请选择用于邮件服务及其证书的地址；这不会更改服务器的名称。', // dfdc4243
    'services.mailProfiles.hostname.hintUnnamed': '请选择用于邮件服务及其证书的地址。系统主机名保持不变。', // 273ca1bf
    'services.mailProfiles.hostname.placeholder': 'mail.example.com', // 406200cf
    'services.mailProfiles.hostname.invalid': '输入完整的域名，例如 mail.example.com。', // 570f810b
    'services.mailProfiles.hostname.rename': '邮件服务将使用 {hostname}。系统主机名保持不变。', // b5bf0d84
    'services.mailProfiles.hostname.source.saved': '根据之前保存的邮件主机名建议。', // dcb0ead5
    'services.mailProfiles.hostname.source.panel_certificate': '根据访问此面板所用的证书建议。', // 90d5faf9
    'services.mailProfiles.hostname.source.dns_identity': '根据 DNS 标识中此服务器自己的域名服务器名称建议。', // 476e4b8b
    'services.mailProfiles.setupRoute.note': '在此服务器上，邮件通过“服务器设置”添加，因此会经过与初始设置相同的步骤和检查：邮件主机名的公共 DNS 记录、受信任的证书及其续期、反向 DNS（PTR）以及出站端口 25。在启动任何操作之前，您可以在那里查看更改。', // e3860d94
    'services.mailProfiles.setupRoute.confirm': '在服务器设置中查看', // 610ab91d
    'services.mailProfiles.directRoute.note': '此服务器尚未完成引导式设置，因此邮件将在此直接安装，并使用临时的自签名证书。邮件主机名的受信任证书及其续期，以及反向 DNS（PTR）和端口 25 的检查，由“服务器设置”完成。', // c46d48fe
    'services.mailProfiles.hostname.change': '更改', // c0bf75bd
    'services.mailProfiles.hostname.keep': '保留 {hostname}', // 07694a2b
    'services.mailProfiles.hostname.changeEffects': '将名称从 {old} 更改为 {new}：邮件证书会为 {new} 签发，Postfix 会以 {new} 的名称响应，此服务器地址的反向 DNS（PTR）必须指向 {new}。请在您的服务器提供商处设置；在其更改之前，其他邮件服务器可能会拒收来自此服务器的邮件。', // c30ac4bb
    'services.mailProfiles.secondary.body': '此服务器是辅助 DNS 服务器：它保存主 DNS 服务器 {primary} 的区域副本，自身无法创建记录，因此无法通过此服务器上的 DNS 设置添加。请在主 DNS 服务器上或您的 DNS 服务商处为邮件主机名创建记录。', // 12401b00
    'services.mailProfiles.secondary.bodyUnnamed': '此服务器是辅助 DNS 服务器：它保存主 DNS 服务器的区域副本，自身无法创建记录，因此无法通过此服务器上的 DNS 设置添加。请在主 DNS 服务器上或您的 DNS 服务商处为邮件主机名创建记录。', // 3dfa91a8
    'services.mailProfiles.secondary.nameUnknown': '邮件主机名', // 869dd694
    'services.mailProfiles.secondary.valueUnknown': '此服务器的公共 IPv4 地址', // ac87deb3
    'services.mailProfiles.secondary.channel': '此服务器与主 DNS 服务器之间有已授权的 DNS 连接。检查邮件主机名时，初始设置会自动请求主 DNS 服务器创建此记录；只有当主 DNS 服务器拒绝或无法连接时，您才需要手动添加，届时初始设置会说明原因。', // 4421e419
    'services.mailProfiles.secondary.noChannel': '此服务器与主 DNS 服务器之间没有已授权的 DNS 连接，因此不会自动创建此记录。请手动添加：在主 DNS 服务器的“域名”下标有“此服务器自己的名称”的行中添加，或在您的 DNS 服务商处添加。', // 9ce3b116
    'services.mailProfiles.secondary.next': '然后告诉此面板，此服务器的记录在哪里创建：在“服务器设置”中，选择托管在此处的网站的 DNS 记录由谁管理。之后即可使用邮件方案。', // 7896c9bd
    'services.mailProfiles.secondary.extend': '扩展此服务器的设置', // 3845b466
    'services.mailProfiles.secondary.openSetup': '打开服务器设置', // e12c8aa4
    'services.mailProfiles.secondary.short': '邮件记录在主 DNS 服务器上或您的 DNS 服务商处创建。', // 96f20bfc
    'services.mailProfiles.plan.confirm.install': '安装 {name}', // 15d27e18
    'services.mailProfiles.plan.confirm.continue': '继续安装 {name}', // 2dc6ca7e
    'services.mailProfiles.plan.confirm.repair': '修复 {name}', // c510d585
    'services.phpNotReady': '未就绪', // 330010f4
    'services.waitingSignatures': '正在等待特征库', // a240584a
    'services.waitingSignaturesHint': '首次下载病毒特征库尚未完成，因此扫描程序还没有启动。无需任何人处理：下载会自动进行，完成后扫描程序即会启动；您打开此页面时会重新检查。如果一小时后仍显示此内容，服务器可能无法访问互联网：请服务器管理员运行 "sudo journalctl -u clamav-freshclam" 查看原因。', // 96ffe3b3
    'services.phpNotReadyStopped': 'PHP {version} 未在运行，因此无法响应。请启动 PHP-FPM {version}，或在“管理”中选择其他 PHP 版本。', // bffa2d16
    'services.phpNotReadyGone': '它运行于 PHP {version}，但该版本已不再安装，因此无法响应。请在“管理”中选择已安装的 PHP 版本。', // 0fd6cb8d
    'services.phpNotReadyExtensions': 'PHP {version} 缺少此工具所需的 PHP 扩展软件包，因此可能无法工作。请打开“管理”并重新选择 PHP {version}：切换过程会安装这些扩展并测试该工具。', // 0f14cb7a
    'services.removal.sim.exact': '软件包管理器已检查此次移除：将准确移除以下{count}个软件包。', // 5bf47356
    'services.removal.sim.refused': '软件包管理器还会移除此次移除未列出的软件包，因此 CelikPanel 拒绝执行，不做任何更改。它原本会移除：', // 7a08c452
    'services.removal.sim.busy': '正在进行另一项软件包操作，因此目前无法向软件包管理器查询。您仍可以点击“移除”：届时会重新检查，如果会移除任何未列出的内容，则会被拒绝。', // 5c05af61
    'services.removal.sim.unknown': '无法读取软件包管理器的答复。您仍可以点击“移除”：届时会重新检查，如果会移除任何未列出的内容，则会被拒绝。', // 0df92244
    'services.removal.refusedButton': '按照目前的情况，CelikPanel 会拒绝此次移除；原因见上方。', // f4d02804
    'services.removal.verdict.blocked': '目前无法移除 {name}', // 3050690d
    'services.removal.verdict.move': '将使用 {name} 的工具切换到其他版本后，即可将其移除', // 5dc246f2
    'services.removal.verdict.allowed': '这会移除 {name}。', // 7a3031bc
    'services.removal.nextTitle': '您可以做什么', // f42148c5
    'services.removal.detailsTitle': '详情', // 45989de4
    'services.removal.alsoTitle': '此服务器上同样受影响的内容', // a1a02c91
    'services.removal.wouldTitle': '此次移除会执行的操作', // 7b1e777f
    'services.removal.why.tools': '{names} 运行于 PHP {version}，将停止工作。', // b9eb9762
    'services.removal.why.toolsAll': '{names} 运行于 {name}，将停止工作。', // 548d947e
    'services.removal.why.component': '它还会移除 {component}（软件包 {packages}）。', // f81ba7d8
    'services.removal.why.default': '发行版自身的软件包 {packages} 需要它：{name} 是此系统的默认版本。', // 5006cca6
    'services.removal.why.depends': '其他软件包需要它：{packages}。', // f2b916ae
    'services.removal.why.other': '软件包管理器会更改此次移除所列内容之外的其他内容。', // 46c550d7
    'services.removal.why.installs': '移除 {name} 会使软件包管理器安装 {packages}，因为此服务器上安装的 {needers} 需要被移除的内容。移除操作绝不会安装任何内容。', // 59729d00
    'services.removal.why.installsUnknown': '移除 {name} 会使软件包管理器安装 {packages} 来替代被移除的内容。移除操作绝不会安装任何内容。', // 750465ea
    'services.removal.next.remove': '先移除 {component}', // eeb71ce2
    'services.removal.next.removeAll': '改为移除 {name} 及其所有版本', // f23fcd64
    'services.removal.next.moveTools': '请先在下方将这些工具切换到其他 PHP 版本，之后会移除此版本。', // 2ad5b86a
    'services.removal.next.depends': '如果不需要这些软件包，请服务器管理员先使用软件包管理器将其移除。', // ee73a600
    'services.removal.next.keep': '或者保留 {name}：关闭此窗口，不会更改任何内容。', // 29571d32
    'services.removal.next.installs': '如果不需要 {needers}，请服务器管理员在终端中将其移除（{command}），然后在此处重新移除 {name}。', // 85678815
    'services.removal.next.installsUnknown': '请服务器管理员找出哪个已安装的软件包需要被移除的内容，先在终端中将其移除，然后在此处重新移除 {name}。', // 53f021af
    'services.removal.next.sitesLink': '打开域名', // a17d7cf4
    'services.removal.next.databasesLink': '打开数据库', // c31674dc
    'services.removal.sim.wouldTake': '软件包管理器的检查结果：移除它会带走以下{count}个软件包。', // 4c79db15
    'services.removal.subjectAll': '{name}：所有版本（{versions}）', // 181c922c
    'services.removal.cantButton': '无法移除', // ef845940
    'services.removeSubjectTitle': '移除 {name}？', // 01c1f025
    'services.removeWhich.title': '您想移除 {name} 的哪个版本？', // 3e3dcb56
    'services.removeWhich.description': '请选择一个版本，或移除整个组件及其所有版本。目前不会更改任何内容：下一步会显示此次移除的影响。', // c335b14c
    'services.removeWhich.all': '所有版本（{versions}）', // 258de8a7
    'services.removeWhich.allHint': '彻底移除 {name}，包括所有已安装的版本。', // c8edda52
    'services.removeWhich.reading': '正在读取哪些内容使用此版本…', // 8825a1b4
    'services.version.sitesMove': '请先在各网站的设置中将这些网站切换到其他 PHP 版本。', // 5252a1f6
    'services.removal.checkingVersion': '正在读取移除 {name} 的影响：使用它的网站和工具，以及软件包管理器会移除的内容…最多需要半分钟；在此期间无需任何操作。', // dd3c337b
    'services.removal.unknownVersion': '无法读取移除 {name} 的影响。未更改任何内容。您仍可以将其移除：点击“移除”时，会检查使用它的网站，并再次向软件包管理器查询。', // e7f0e836
    'services.version.oneSite': '1个网站', // ab62b342
    'services.version.sites': '{count}个网站', // 17507e3d
    'services.version.usedBy': '正由 {who} 使用', // a3457aa9
    'services.version.unused': '据 CelikPanel 所知，没有网站或工具使用它', // f1b71c72
    'services.version.sitesOn': '运行于 PHP {version} 的网站（{count}个）：{names}。', // 1b618ab2
    'services.version.sitesLink': '打开域名', // a17d7cf4
    'services.version.moveLabel': '将它们切换到', // 560175d3
    'services.version.moveHint': '会先逐个切换各工具并在新版本上测试；只有全部切换成功后，才会移除此版本。', // aecdd60a
    'services.version.moveNone': '未安装其他 PHP 版本。请先在下方安装其他版本，然后再切换。', // 7b64515a
    'services.version.moveButton': '将它们切换到 PHP {version}，然后移除', // 471d5827
    'services.version.moving': '正在切换到 PHP {version}…', // 0ba68dd0
    'services.version.movingWait': '正在逐个将工具切换到 PHP {version}：安装各工具缺少的所需 PHP 扩展，检查并重新加载 Web 服务器，测试各工具是否响应，然后移除此版本。这可能需要几分钟；在此期间无需任何操作。', // 0d8990ad
    'services.version.movedAndRemoved': '{tools} 现在运行于 PHP {target}，并已在该版本上响应；PHP {version} 已移除。', // 2ab8954f
    'services.version.moveDone': '{tools} 现在运行于 PHP {version}，并已在该版本上响应。', // 5fd83610
    'services.version.moveRestored': '{tool} 在 PHP {version} 上无法工作，已重新运行于 PHP {previous}。原因：{reason}', // b186af3a
    'services.version.moveNotRestored': '{tool} 在 PHP {version} 上无法工作，也无法切换回原版本：{reason}。请服务器管理员检查 Web 服务器配置。', // 4466c730
    'services.version.moveNotAttempted': '{tools} 未切换。', // 417ed284
    'services.version.moveKept': 'PHP {version} 未移除。', // c3e5cfe1
    'services.version.versionsChecking': '正在读取已安装的 PHP 版本…', // 146a9f71
    'services.version.versionsUnknown': '目前无法读取已安装的 PHP 版本，因此工具可以切换到哪个版本尚不清楚。未更改任何内容。', // 4d5dac10
    'services.version.removalUnknown': 'PHP {version} 是否已移除尚不清楚：未收到响应。列表正在重新读取各版本；请先查看，再决定是否重试。', // 199409c4
    'services.operation.phase.panel_busy': '等待中：CelikPanel 自己的数据库正忙于另一项任务，因此此操作暂时无法保存进度。服务器上的工作不受影响。数据库空闲后会自动保存；不会重复启动任何操作。无需任何人处理。', // e3368d21
    'services.operation.phase.panel_stayed_busy': 'CelikPanel 自己的数据库持续忙碌约十分钟，因此无法保存此操作的进度。系统不会进行猜测：面板启动时会重新检查此操作。所有者（您）：请在此服务器上运行 sudo systemctl restart celikpanel-panel（只重启面板；网站、邮件和 DNS 仍在运行）。如果再次出现，sudo journalctl -u celikpanel-panel -n 100 会显示数据库忙碌的原因。', // 2cada326
    'conndet.title': '连接信息', // 51bfffbc
    'conndet.copyLabel': '复制{label}', // 63ba3946
    'conndet.copied': '已复制。', // d249818e
    'conndet.copyFailed': '此浏览器不允许复制，因此已选中该值：请按 Ctrl+C（Mac 上为 ⌘C）。', // a284b792
    'conndet.open': '访问已开放。', // c6fbed57
    'conndet.closed': '访问已关闭。请在下方开放，之后即可使用这些信息连接。', // 5688af3f
    'conndet.password': '密码', // e7cf3ef4
    'conndet.passwordNone': '尚未设置。请在下方设置。', // 001ed67e
    'conndet.passwordNoneClosed': '尚未设置。请在下方勾选“文件访问”，并在那里输入密码。', // 1072fae0
    'conndet.passwordNotYet': '尚未设置。', // 80e3e433
    'conndet.passwordSet': '已设置。CelikPanel 不保留密码，也无法显示；如果遗失，请在下方设置新密码。', // c5479720
    'conndet.keysOnly': '对于 SFTP，此服务器只接受 SSH 密钥。', // 43f3915e
    'conndet.server': '服务器', // b3eacd33
    'conndet.port': '端口', // f8d397a3
    'conndet.ftp': 'FTP（始终使用 TLS）', // 86be0d7e
    'conndet.ftpMissing': '此服务器上未安装；请使用 SFTP。', // cefe29b4
    'conndet.folder': '起始文件夹', // ef05c31f
    'conndet.folderHint': '您网站自己的文件夹。Web 服务器显示的文件位于其中的 public_html；程序网站的程序位于 app/bin。', // 1b3bbb94
    'conndet.ipHint': '如果该名称尚未指向此服务器，请改为连接 {ip}。', // c8eb18ac
    'conndet.passwordFor': '{username} 的密码', // 4f3d8a12
    'conndet.newPasswordFor': '{username} 的新密码', // 7dfdb1a1
    'conndet.sshLater': '此服务器尚未提供命令行（SSH）；FTP 和 SFTP 可以使用。您的服务商可以添加。', // ce38789b
    'conndet.sshLaterSFTP': '此服务器尚未提供命令行（SSH）；SFTP 可以使用。您的服务商可以添加。', // 8a574665
    'conndet.sshKept': '在此期间，此账户保留其命令行。', // 4df18b1d
    'conndet.stepSFTP': '协议 SFTP，主机 {host}，端口 {port}。', // c58ec7d3
    'conndet.stepSFTPLogon': '登录类型选择“正常”，使用用户 {username} 和您的密码；或选择“密钥文件”并使用您的密钥。', // fbabd483
    'filechg.sftpOpen': '已为 {name} 开放 SFTP，并限制在其自己的文件夹内。', // e3e259f6
    'filechg.sftpClosed': '已关闭 {name} 的 SFTP。', // c2a1915a
    'filechg.keysSaved': '{name} 的 SSH 密钥已保存到服务器（{count}个）。', // 5bc60b6e
    'filechg.keysRemoved': '{name} 的 SSH 密钥已移除。', // c26f8f32
    'filechg.ftpServer': '服务器上已设置 FTP over TLS。', // 80e003c7
    'filechg.ftpSignIn': '已设置使用账户密码登录 FTP。', // b535cf7e
    'filechg.ftpList': '可使用 FTP 的账户列表已更新。', // b9599f73
    'filechg.ftpFolder': '{name} 的 FTP 已限制在其自己的文件夹内。', // 9befe10d
    'filechg.ftpLogin': 'FTP 登录账户 {name} 已设置。', // f734c61e
    'filechg.ftpRemoved': '为没有访问权限的账户保留的 FTP 设置已删除；重新开放访问时会再次写入。', // 334c7d5e
    'filechg.fail2ban': '多次输错 FTP 密码会被阻止（Fail2ban）。', // 3c43dfdb
    'filechg.file': '服务器上的一项访问设置已更新。', // 0a7283ef
    'filechg.accountGone': '{name} 的网站已不存在，其访问权限已移除。', // d7c323da
    'filechg.accountKept': '{name} 保持不变。', // 23c51083
    'filechg.group': '{name} 加入网站账户组。', // 30e30c2e
    'filechg.shellOpen': '已为 {name} 开放命令行。', // 21f25a7a
    'filechg.shellClosed': '已关闭 {name} 的命令行。', // f8c3ce82
    'filechg.passwordSaved': '{name} 的新密码已保存到服务器。', // 549e373a
    'filechg.passwordLocked': '访问关闭期间，{name} 的密码处于锁定状态。', // 7f609d72
    'filechg.passwordUnlocked': '{name} 的密码重新可用。', // 54c2034f
    'filechg.passwordEmpty': '{name} 的空密码已移除。', // 7503e6d8
    'filechg.passwordRemoved': '{name} 的密码已移除；重新开放访问时会设置新密码。', // 2ce118e0
    'filechg.keysOnly': '{name} 可以使用其 SSH 密钥登录。', // fc334bf1
    'filechg.account': '{name} 的一项设置会更改。', // 74a705ea
    'filechg.jailUpdate': '命令行工具在此账户自己的文件夹中准备。', // e7c76574
    'filechg.jailMissing': '不在此服务器上，因此命令行中没有：{names}。', // 991a8569
    'filechg.jail': '命令行的文件夹已更新。', // 466c80ce
    'filechg.ftpKept': 'FTP 保持原样。', // 9d43904a
    'filechg.ftpRestart': 'FTP 使用新设置重新启动。', // 102299dd
    'filechg.sshReload': 'SSH 服务器读取新设置。', // 0c01d007
    'filechg.fail2banKept': 'Fail2ban 保持原样。', // 10c21cfe
    'filechg.fail2banReload': 'Fail2ban 读取新规则。', // e2ef392c
    'filechg.service': '服务器上的一项服务应用该更改。', // 4d185003
    'filechg.other': '服务器上还有一项设置会更改。', // 48848e74
    'dashboard.audit.action.webmail.address': '设置了网页邮箱自己的地址（{target}）', // cb422eca
    'dashboard.audit.action.webmail.address.failed': '未能设置网页邮箱自己的地址（{target}）', // 7b688a4b
    'dashboard.audit.action.webmail.address.dns_record.requested': '请求主 DNS 服务器添加 {target} 的地址记录', // 72bf4307
    'dashboard.audit.action.webmail.address.dns_record.added': '主 DNS 服务器添加了 {target} 的地址记录', // ca53f34b
    'dashboard.audit.action.webmail.address.dns_record.busy': '主 DNS 服务器正忙，未为 {target} 的地址记录添加任何内容', // 5dd225ab
    'dashboard.audit.action.webmail.address.dns_record.refused': '主 DNS 服务器拒绝添加 {target} 的地址记录', // 8d0fce72
    'dashboard.audit.action.webmail.address.dns_record.not_sent': '未能就 {target} 的地址记录连接到主 DNS 服务器', // b5547111
    'dashboard.audit.action.webmail.address.dns_record.unknown': '主 DNS 服务器未就 {target} 的地址记录作出响应', // 096305c0
    'dashboard.audit.action.webmail.address.recovered': '中断后确认网页邮箱自己的地址已设置（{target}）', // 5b4667f6
    'dashboard.audit.action.webmail.address.recovered.failed': '中断后发现网页邮箱自己的地址未设置（{target}）', // bb929ff0
    'dashboard.audit.action.webmail.address.remove': '移除了网页邮箱自己的地址（{target}）', // 23da0dba
    'dashboard.audit.action.webmail.address.remove.failed': '未能移除网页邮箱自己的地址（{target}）', // 125465ac
    'dashboard.audit.action.webmail.address.remove.recovered': '中断后确认网页邮箱自己的地址已移除（{target}）', // 07c05279
    'dashboard.audit.action.webmail.address.remove.recovered.failed': '中断后发现网页邮箱自己的地址未移除（{target}）', // cfe9a2ee
    'dashboard.audit.action.webmail.address.leave': '让网页邮箱保持没有地址的状态；面板不再自动为其指定（{target}）', // e403249e
    'dashboard.audit.action.versions.customer_offer': '更改了向客户提供的版本（{target}）', // 2e7d5949
    'audit.title': '审计日志', // e4d36f9a
    'audit.actingAs': '以 {name} 的身份（以该用户身份登录）', // f2e7514d
    'audit.subtitle': '谁在此服务器上做了什么，最新的排在最前。', // 9d0ca624
    'audit.empty': '尚无活动记录', // 2d3a6f4f
    'audit.col.time': '时间', // 33b93476
    'audit.col.user': '用户', // b512d97e
    'audit.col.action': '操作', // 64cff131
    'audit.col.detail': '详情', // fb5f27d5
    'audit.col.ip': 'IP', // bf550517
    'audit.resource.api_token': 'API 令牌', // 63a6d0f6
    'audit.resource.config': '配置', // b332c349
    'audit.resource.database': '数据库', // fa7fe671
    'audit.resource.database_user': '数据库用户', // 3abafff6
    'audit.resource.dns_engine': 'DNS 程序', // 0d2df242
    'audit.resource.dns_zone': 'DNS 区域', // f3cf5887
    'audit.resource.domain': '域名', // 79fa3361
    'audit.resource.remote_backup_destination': '远程备份目标', // 510938a5
    'audit.resource.email_account': '邮箱', // 0a461c04
    'audit.resource.node': '服务器', // aef7de28
    'audit.resource.panel_settings': '面板设置', // 292ac001
    'audit.resource.repo': '软件来源', // 86e734ec
    'audit.resource.security': '安全', // 8f6fb4eb
    'audit.resource.server': '服务器', // aef7de28
    'audit.resource.certificate_request': '证书请求', // 3826577f
    'audit.resource.service': '服务', // d677190e
    'audit.resource.service_plan': '客户套餐', // 639e4271
    'audit.resource.settings': '设置', // 74a883a0
    'audit.resource.subscription': '订阅', // 4999c6c6
    'audit.resource.system_database': '系统数据库', // d2e6fd63
    'audit.resource.team_member': '团队成员', // 8062dbb5
    'audit.resource.user': '用户', // b512d97e
    'audit.resource.reseller_plan': '代理商套餐', // 45d9f722
    'audit.resource.rights_notice': '权限通知', // 864a6e73
    'audit.resource.vpn_peer': 'VPN 设备', // 1565c6e7
    'dashboard.title': '首页', // 67b69646
    'dashboard.welcome': '欢迎回来，{name}', // 112b1022
    'dashboard.systemServices': '系统服务', // 6b5fc20a
    'dashboard.statusUnknown': '未知', // b764cdc0
    'dashboard.systemServicesChecking': '正在检查组件…', // ee3753af
    'dashboard.systemServicesCheckFailed': '无法检查：{reason}', // bfb63b1b
    'dashboard.systemServicesCheckHeld': '正在进行更改；完成后会显示状态。', // c6f08aca
    'dashboard.systemServicesNotRecent': '过去5分钟内未检查。此页面打开期间会自动重新检查。', // 8f97ead6
    'dashboard.systemServicesConnectionLost': '连接在收到响应之前中断。未更改任何内容。', // 56c3c450
    'dashboard.systemServicesRecordsUnread': '无法读取已存的组件记录。未更改任何内容。', // 42b6bf5c
    'dashboard.componentsNotCheckedHint': '此服务器上尚未检查任何内容，因此安装了多少组件尚不清楚。', // fdac4783
    'dashboard.componentsUncheckedOne': '有一个组件尚未检查', // f1b58599
    'dashboard.componentsUnchecked': '有{n}个组件尚未检查', // 20f1eca1
    'dashboard.domains': '域名', // ced67718
    'dashboard.databases': '数据库', // 61d2afe2
    'dashboard.quickActions': '快捷操作', // 1810407f
    'dashboard.addDomain': '添加域名', // d86476ae
    'dashboard.viewDatabases': '查看数据库', // e9cbd112
    'dashboard.os': '操作系统', // 0fcabfe6
    'dashboard.kernel': '内核', // 8a716159
    'dashboard.arch': '架构', // cd74053c
    'dashboard.uptime': '运行时间', // d63ab471
    'dashboard.cpuUsage': 'CPU 使用率', // a10efc43
    'dashboard.cores': '{n}个核心', // 3d6798b4
    'dashboard.percentValue': '{n}%', // e788d887
    'dashboard.loadValue': '负载 {n}', // ceb365da
    'dashboard.memoryUsage': '内存', // c3963aed
    'dashboard.diskUsage': '磁盘空间（/）', // 69f76758
    'dashboard.stopped': '已停止', // 1a4f630a
    'dashboard.usedOfTotal': '{used} / {total}', // 64e989aa
    'dashboard.uptimeFor': '已运行 {time}', // 1f2aefd1
    'dashboard.svcStopped': '{n}个已停止', // aa587dc4
    'dashboard.svcRunningHint': '运行中 / 已安装', // 873edcbf
    'dashboard.svcNone': '还没有服务', // 0e523254
    'dashboard.svcNoneUnitlessOne': '还没有服务。已安装的一个组件是工具，运行时不需要服务。', // 86b1655e
    'dashboard.svcNoneUnitless': '还没有服务。已安装的{n}个组件是工具和运行环境，运行时不需要服务。', // bd89848a
    'dashboard.attention': '需要处理', // c1ebc781
    'dashboard.attentionChecking': '正在检查此服务器上需要处理的事项…', // ce7797a4
    'dashboard.attentionNone': '没有需要您处理的事项。CelikPanel 已检查证书、防火墙和已安装的组件。', // cec192f7
    'dashboard.attentionNoneUnchecked': '证书和防火墙设置无需处理。已安装的组件近期未检查。', // 067a0e1a
    'dashboard.attentionNoneChecking': '证书和防火墙设置无需处理。正在检查已安装的组件…', // f3f74eaf
    'dashboard.attentionNoneCheckFailed': '证书和防火墙设置无需处理。无法检查已安装的组件。', // 7b913882
    'dashboard.attentionNoneCheckHeld': '证书和防火墙设置无需处理。进行中的更改完成后，会检查已安装的组件。', // baa91723
    'dashboard.attentionUnread': '无法读取此服务器的部分状态，因此此列表可能不完整。这并不表示存在问题。未更改任何内容。请重试。', // 4fc641ec
    'dashboard.attentionUnreadAgent': '无法读取此服务器的部分状态，因此此列表可能不完整。', // d6559040
    'dashboard.warnCountOne': '1条告警', // 123a3f4e
    'dashboard.warnCount': '{n}条告警', // a1556f33
    'dashboard.certExpires': '{domain} 的 SSL 证书将在{days}天后过期', // 424bce7f
    'dashboard.certExpired': '{domain} 的 SSL 证书已过期', // 327077ef
    'dashboard.renew': '续期', // 90c1689b
    'dashboard.certRenewalProblem': '{domain}：证书的自动续期需要服务器管理员处理（剩余{days}天）；该域名的证书部分会说明下一步', // da0504cb
    'dashboard.certWaitingOwner': '{domain}：有证书正在等待您对该网站配置文件作出选择', // 9e09a0e6
    'dashboard.certWaitingOwnerDays': '{domain}：有证书正在等待您对该网站配置文件作出选择；正在使用的证书剩余{days}天', // a55390ad
    'dashboard.certWaitingOwnerExpired': '{domain}：有证书正在等待您对该网站配置文件作出选择；正在使用的证书已于{days}天前过期', // 76394aa3
    'dashboard.openDomain': '打开域名', // 840b4fd9
    'dashboard.svcStoppedItem': '服务 {name} 已停止', // 257296ce
    'dashboard.goServices': '打开组件', // 6e8e28b3
    'dashboard.fwOffItem': '防火墙已停用，所有端口均处于开放状态', // 4cb2ecd9
    'dashboard.fwPersistenceItem': '尚未确认当前防火墙规则已保存以便重启后生效。', // 5ed6cbc1
    'dashboard.hosting': '托管', // b4ec9bba
    'dashboard.recentDomains': '最近添加的域名', // 7f599042
    'dashboard.noSsl': '无 SSL', // 7df36917
    'dashboard.mailAccounts': '邮箱账户', // a61b51ea
    'dashboard.countUnread': '无法读取', // 37b79a14
    'dashboard.bundles.notChecked': '尚未检查此服务器的组件，因此组合的情况尚不清楚。', // f89cd445
    'dashboard.bundles.checkFailed': '无法检查组件，因此组合的情况尚不清楚。', // e4ae0fac
    'dashboard.bundles.attemptRunning': '{name}：正在安装。', // aec46820
    'dashboard.bundles.attemptFailed': '{name}: {reason}', // c1e15352
    'dashboard.bundles.title': '现成组合', // 9bf353b2
    'dashboard.bundles.summary': '{verified}个已安装并已验证 · {installable}个可以安装', // 2d272294
    'dashboard.bundles.summaryVerified': '{verified}个已安装并已验证', // 6df5febc
    'dashboard.bundles.summaryInstallable': '尚未安装 · {installable}个可以安装', // ed77022c
    'dashboard.bundles.summaryNone': '尚未安装', // 010f931e
    'dashboard.bundles.unverifiedLine': '{category}：{name} 已安装，但未验证。', // c70a8743
    'dashboard.bundles.open': '在组件中打开', // 8e2311a2
    'dashboard.bundles.cat.email': '邮件', // 07ed6ccf
    'dashboard.bundles.cat.database': '数据库', // fa7fe671
    'dashboard.bundles.cat.web': 'Web', // 29751047
    'dashboard.activity': '近期活动', // 6cb44b56
    'dashboard.audit.profile.coreMail': '基础邮件', // 8f046dbd
    'dashboard.audit.profile.webmail': '网页邮箱', // 622fab29
    'dashboard.audit.profile.protectedMail': '带垃圾邮件防护的邮件', // 6a95d719
    'dashboard.audit.setupChildProfile': '在初始设置期间准备了 {target}', // a39eb5c2
    'dashboard.audit.setupChildProfileFailed': '未能在初始设置期间准备 {target}', // 6eee36f4
    'dashboard.audit.repeated': '{n}次', // 0dffdde2
    'dashboard.audit.actor.system': '系统', // 6725e7bb
    'dashboard.step.panel': '面板已安装', // ae6beb1f
    'dashboard.step.serviceScan': '刷新组件状态', // c4501efe
    'dashboard.step.serviceScanHint': '打开“组件”，运行一次新的只读服务扫描。', // cdf1c347
    'dashboard.step.dns': '激活 DNS 服务器', // f34e0100
    'dashboard.step.dnsHint': '选择并激活 BIND 或 PowerDNS，开始为域名提供解析', // f3634d25
    'dashboard.step.dnsIdentity': '配置 DNS 标识', // d25c8b45
    'dashboard.step.dnsIdentityHint': '保存共用的域名服务器名称和此服务器的运行模式。', // 2d47a3a6
    'dashboard.step.domain': '添加您的第一个域名', // c8917125
    'dashboard.step.ssl': '获取 SSL 证书', // f45b1b39
    'dashboard.step.sslHint': '使用免费的 Let’s Encrypt 证书保护面板（“设置”）或网站。', // 5aaab199
    'dashboard.step.firewall': '启用防火墙', // c4126dff
    'dashboard.step.firewallHint': '启用默认拒绝，并保存规则以便重启后生效。首页绝不会自动保存。', // 0178b564
    'dashboard.saveFirewall': '保存以便重启后生效', // fc475526
    'dashboard.step.mail': '设置并验证邮件方案', // 80aa0e63
    'dashboard.avItem': '未安装杀毒软件：您正在托管内容，但没有任何程序对其进行扫描', // 52b99db5
    'dashboard.spamItem': '邮件正在运行，但没有启用受支持的垃圾邮件过滤器', // 1d954dbf
    'dashboard.stepDone': '完成', // 11a6767d
    'dashboard.stepNext': '接下来', // 1ff57a29
    'dashboard.installService': '组件', // a150ce22
    'dashboard.openComponents': '打开组件', // 6e8e28b3
    'dashboard.noWebsite.title': '{domain} 还没有网站', // 39f8e2fd
    'dashboard.noWebsite.help': '其 DNS 记录保存在此服务器上。托管网站后，即可从这里打开 {domain}。', // 3d260457
    'dashboard.noWebsite.action': '托管网站', // c211ffb0
    'dashboard.addUser': '添加用户', // eec5c73a
    'time.justNow': '刚刚', // 7ddb44d8
    'time.minAgo': '{n}分钟前', // 2879d031
    'time.hoursAgo': '{n}小时前', // a25f26fd
    'time.daysAgo': '{n}天前', // 79062b0d
    'help.button': '帮助', // b79cac92
    'help.buttonHint': '此页面的说明：它是什么、使用提示，以及出现异常时该怎么做', // fd9cf6f4
    'help.title': '{name}：帮助', // 79a335f7
    'help.subtitle': '简明解答，不用术语', // 625d1a8b
    'help.what': '这是什么？', // 0b12ba39
    'help.tips': '提示', // 3838a4d8
    'help.troubleshoot': '看起来有异常？', // f258a4ea
    'help.footer': '仍未解决？请查看此页面的日志部分，最后几行通常会指出问题。此处的任何内容都不会更改您的服务器；阅读始终是安全的。', // 8edd3723
    'help.loading': '正在获取帮助文本…', // 773e6607
    'help.unknown': '无法从面板获取帮助文本。未更改任何内容。请重试。', // 91ab4125
    'current.checking': '正在从服务器读取当前设置…', // 0b8edb36
    'current.reload': '重新加载当前设置', // 658e2191
    'dashboard.audit.action.2fa.disable': '停用了两步验证', // 934c3d9c
    'dashboard.audit.action.2fa.enable': '启用了两步验证', // e8912f0a
    'dashboard.audit.action.2fa.recovery.generate': '生成了两步验证的恢复代码', // 3a768371
    'dashboard.audit.action.2fa.recovery.regenerate': '生成了一组新的两步验证恢复代码', // ee6d1638
    'dashboard.audit.action.2fa.setup': '开始设置两步验证', // 23a8e9fd
    'dashboard.audit.action.account.email.changed': '更改了自己的邮箱地址', // bcd922ca
    'dashboard.audit.action.account.email.verification_sent': '收到了邮箱地址确认链接', // e8419d2b
    'dashboard.audit.action.account.email.verified': '确认了自己的邮箱地址', // a468e27a
    'dashboard.audit.action.account.invitation.accepted': '接受了邀请并设置了密码', // ac61e09b
    'dashboard.audit.action.account.invitation.mail_failed': '邀请了一个账户，但邮件系统拒绝了该邮件', // 44d9a6d1
    'dashboard.audit.action.account.invitation.revoked': '取消了邀请', // 9e997632
    'dashboard.audit.action.account.invitation.sent': '发送了邀请', // bae2d11e
    'dashboard.audit.action.account.password_reset.completed': '通过邮件重置了密码', // b2c99327
    'dashboard.audit.action.account.password_reset.mail_failed': '请求重置密码，但邮件系统拒绝了该邮件', // 72090dad
    'dashboard.audit.action.account.password_reset.requested': '请求了密码重置链接', // abd7b244
    'dashboard.audit.action.app.install': '安装了应用 {target}', // 50863076
    'dashboard.audit.action.auth.login': '登录了', // 1f841473
    'dashboard.audit.action.auth.login.braked': '在10次错误尝试后，登录被暂停15分钟', // 6718b110
    'dashboard.audit.action.auth.login.2fa': '使用两步验证登录', // 06aa5898
    'dashboard.audit.action.auth.login.2fa.recovery': '使用两步验证恢复代码登录', // 19b46d93
    'dashboard.audit.action.auth.login.address_refused': '从未列入的地址以管理员身份登录，被拒绝', // 9b740c1a
    'dashboard.audit.action.auth.session.end': '结束了一个面板会话', // d5bc2482
    'dashboard.audit.action.auth.session.end_others': '结束了所有其他面板会话', // 723db485
    'dashboard.audit.action.backup.create': '创建了备份', // 75fba8d1
    'dashboard.audit.action.backup.create.failed': '未能创建备份', // 09d2af0b
    'dashboard.audit.action.backup.delete': '删除了备份', // daf2172d
    'dashboard.audit.action.backup.delete.failed': '未能删除备份', // bf92c23b
    'dashboard.audit.action.backup.remote.destination': '更改了远程备份目标', // d02a5093
    'dashboard.audit.action.backup.remote.done': '完成了远程备份操作', // 589d57eb
    'dashboard.audit.action.backup.remote.failed': '远程备份操作失败', // 52c8bc47
    'dashboard.audit.action.backup.remote.restore': '请求还原远程备份', // e0542389
    'dashboard.audit.action.backup.remote.schedule': '更改了远程备份计划', // 0f30f13c
    'dashboard.audit.action.backup.remote.send': '将备份传送到远程目标', // 5be98948
    'dashboard.audit.action.backup.restore': '还原了备份', // 0f3c9812
    'dashboard.audit.action.backup.restore.failed': '未能还原备份', // 4e0ee8b4
    'dashboard.audit.action.backup.schedule': '更改了备份计划', // 8ab22887
    'dashboard.audit.action.backup.schedule.off': '停用了备份计划', // c1e28917
    'dashboard.audit.action.config.read': '打开了配置文件 {target}', // cf11cc81
    'dashboard.audit.action.config.read.failed': '未能打开配置文件 {target}', // c50d00be
    'dashboard.audit.action.config.write': '保存了配置文件 {target}', // 45ebb7f4
    'dashboard.audit.action.config.write.failed': '未能保存配置文件 {target}', // 4a3bfa39
    'dashboard.audit.action.config.write.refused': '无权保存配置文件 {target}；未更改任何内容', // de253e90
    'dashboard.audit.action.config.write.unchanged': '保存了配置文件 {target}；内容没有变化', // 2c3486bc
    'dashboard.audit.action.database.admin_account.provision': '创建了 {target} 管理员账户', // 35deedb3
    'dashboard.audit.action.database.admin_account.provision.failed': '未能创建 {target} 管理员账户', // 0e6767ff
    'dashboard.audit.action.database.admin_account.remove': '移除了 {target} 管理员账户', // 4e5ebbfc
    'dashboard.audit.action.database.admin_account.reveal': '查看了 {target} 管理员密码', // 26016fbe
    'dashboard.audit.action.database.check': '检查了数据库 {target}', // a63c4d52
    'dashboard.audit.action.database.copy': '复制了数据库 {target}', // 5f74281c
    'dashboard.audit.action.database.copy.failed': '未能复制数据库 {target}', // 34daf22d
    'dashboard.audit.action.database.delete': '删除了数据库 {target}', // eaf38601
    'dashboard.audit.action.database.delete.unknown': '尝试删除数据库 {target}；未收到响应，因此结果尚不清楚', // a8ac5e57
    'dashboard.audit.action.deletion_hold.adopt': '将 {target} 移入删除后的残留（30天）', // bb2dd527
    'dashboard.audit.action.deletion_hold.gone': '发现 {target} 已不在删除后的残留中', // c8e6a6d9
    'dashboard.audit.action.deletion_hold.left': '将此前删除时留在原处的 {target} 移入删除后的残留（30天）', // 46b36cf5
    'dashboard.audit.action.deletion_hold.left.failed': '未能将此前删除时留在原处的 {target} 移入删除后的残留', // 27e3f85b
    'dashboard.audit.action.deletion_hold.left.unknown': '尝试将此前删除时留在原处的 {target} 移入删除后的残留；未收到响应', // eb6e7a2d
    'dashboard.audit.action.deletion_hold.remove': '从删除后的残留中删除了 {target}', // 8e464580
    'dashboard.audit.action.deletion_hold.remove.failed': '未能从删除后的残留中删除 {target}', // e69b9591
    'dashboard.audit.action.deletion_hold.remove.unknown': '尝试从删除后的残留中删除 {target}；未收到响应', // 040315f4
    'dashboard.audit.action.database.delete.partial': '开始删除数据库 {target}；未完成', // e1b9d9fc
    'dashboard.audit.action.database.export': '导出了数据库 {target}', // ecad0712
    'dashboard.audit.action.database.import': '将文件导入了数据库 {target}', // 5ca94ebb
    'dashboard.audit.action.database.import.failed': '未能将文件导入数据库 {target}', // 0610ca0f
    'dashboard.audit.action.database.postgresql.closed_to_other_accounts': '将 PostgreSQL 数据库 {target} 设为不对服务器的其他账户开放', // 13135831
    'dashboard.audit.action.database.postgresql.reopened_to_other_accounts': '将 PostgreSQL 数据库 {target} 重新对服务器的所有账户开放', // d70e5c15
    'dashboard.audit.action.database.repair': '修复了数据库 {target} 的数据表', // 882c36e1
    'dashboard.audit.action.database.remote.add': '允许某个地址连接数据库 {target}', // 8e39cad7
    'dashboard.audit.action.database.remote.offer': '更改了此服务器上数据库的外部连接设置', // 3962e600
    'dashboard.audit.action.database.right.exact': '数据库 {target} 的一项权限已收窄为其准确名称；它不再涵盖其他数据库', // bac59eab
    'dashboard.audit.action.database.remote.expire': '允许从外部连接数据库 {target} 的一个地址已到期并被移除', // 23330619
    'dashboard.audit.action.database.remote.extend': '更改了某个地址可以从外部连接数据库 {target} 的时长', // 676e5846
    'dashboard.audit.action.database.remote.mariadb_name_lookup': '更改了是否允许 CelikPanel 停用 MariaDB 主机名解析', // 83881a59
    'dashboard.audit.action.database.remote.remove': '从数据库 {target} 移除了一个地址', // daec7ca4
    'dashboard.audit.action.database.user.add': '添加了数据库用户 {target}', // 30ff5e77
    'dashboard.audit.action.database.user.password': '为数据库用户 {target} 设置了新密码', // 732fe4e5
    'dashboard.audit.action.database.user.remove': '移除了数据库用户 {target}', // a02cc60d
    'dashboard.audit.action.database_tool_open': '在某个数据库上点击了 CelikDBManager 的“打开”；记录会说明是否已打开', // 93a77e4b
    'dashboard.audit.action.database_user_password_limited': '输入了数据库用户 {target} 的当前密码；尝试次数过多，因此未向数据库查询', // 4e2fb05a
    'dashboard.audit.action.database_user_password_refused': '输入了数据库用户 {target} 的当前密码；数据库未接受', // 328e5171
    'dashboard.audit.action.database_user_password_stored': '输入了数据库用户 {target} 的当前密码；数据库已接受，面板会保留该密码', // 519fb661
    'dashboard.audit.action.database_user_password_unchecked': '输入了数据库用户 {target} 的当前密码；无法检查，因此未保留任何内容', // fb01e636
    'dashboard.audit.action.dbmanager.firewall.let_in': '为 CelikDBManager 放行了端口 1925', // 91ac9345
    'dashboard.audit.action.dbmanager.firewall.let_in.failed': '未能为 CelikDBManager 放行端口 1925', // 6f455afb
    'dashboard.audit.action.dns.engine.reinstall.accepted': '开始重新安装 DNS 程序', // 9d75be7e
    'dashboard.audit.action.dns.engine.reinstall.change_not_committed': '结束了 DNS 程序的重新安装，未更改任何内容', // 955114f8
    'dashboard.audit.action.dns.engine.reinstall.failed': '未能重新安装 DNS 程序', // 74aa0855
    'dashboard.audit.action.dns.engine.reinstall.post_commit.completed': '完成了重新安装 DNS 程序的最后步骤', // 392a1014
    'dashboard.audit.action.dns.engine.reinstall.post_commit.pending': '重新安装了 DNS 程序；最后步骤仍待完成', // 4d26b0a0
    'dashboard.audit.action.dns.engine.reinstall.succeeded': '重新安装了 DNS 程序', // 7aad152d
    'dashboard.audit.action.dns.engine.reinstall.uncertain': '尚无法确认重新安装 DNS 程序的结果', // cb47ba67
    'dashboard.audit.action.dns.engine.switch.accepted': '开始更换 DNS 程序', // 32e05e60
    'dashboard.audit.action.dns.infrastructure.record_add': '在服务器自身名称的 DNS 区域中添加了一条记录', // 48dadfdc
    'dashboard.audit.action.dns.infrastructure.record_delete': '从服务器自身名称的 DNS 区域中移除了一条记录', // 2fea181a
    'dashboard.audit.action.dns.infrastructure.record_update': '更改了服务器自身名称的 DNS 区域中的一条记录', // 70c09b12
    'dashboard.audit.action.dns.remote.host_record.created': '创建了另一台服务器请求的主机记录', // 749eadf6
    'dashboard.audit.action.dns.remote.host_record.pending': '保存了另一台服务器请求的主机记录；其发布尚未确认', // 95bbb8a5
    'dashboard.audit.action.dns.remote.host_record.present': '答复另一台服务器：其主机记录已存在', // bea9cf51
    'dashboard.audit.action.dns.remote.host_record.refused': '拒绝了另一台服务器请求的主机记录', // c9e5492e
    'dashboard.audit.action.dns.remote.host_record.updated': '更新了另一台服务器请求的主机记录', // 3a98ac12
    'dashboard.audit.action.server.setup.peer_host_record.applied': '向主 DNS 服务器请求此服务器的记录；已应用', // d2f7d829
    'dashboard.audit.action.server.setup.peer_host_record.refused': '向主 DNS 服务器请求此服务器的记录；被拒绝', // e92d35be
    'dashboard.audit.action.server.setup.peer_host_record.unknown': '向主 DNS 服务器请求此服务器的记录；尚无响应', // dfe46ce6
    'dashboard.audit.action.server.setup.peer_host_record.unsupported': '向主 DNS 服务器请求此服务器的记录；该服务器不接受此类请求', // 5bc0f4b8
    'dashboard.audit.action.dns.engine.switch.change_not_committed': '结束了 DNS 程序的更换，未更改任何内容', // 2b533b23
    'dashboard.audit.action.dns.engine.switch.failed': '未能更换 DNS 程序', // 191e6a46
    'dashboard.audit.action.dns.engine.switch.post_commit.completed': '完成了更换 DNS 程序的最后步骤', // 9d776a67
    'dashboard.audit.action.dns.engine.switch.post_commit.pending': '更换了 DNS 程序；最后步骤仍待完成', // d77c5df7
    'dashboard.audit.action.dns.engine.switch.post_commit.recovered': '完成了一次更换 DNS 程序时待完成的最后步骤', // a3e4e6ce
    'dashboard.audit.action.dns.engine.switch.reconciled_operation': '确认了此前一次更换 DNS 程序的结果', // 991cda92
    'dashboard.audit.action.dns.engine.switch.reconciled_operation.uncertain': '尚无法确认此前一次更换 DNS 程序的结果', // 90a77dd5
    'dashboard.audit.action.dns.engine.switch.recovered.change_not_committed': '重启后发现，中断的 DNS 程序更换未更改任何内容', // 1f1f2931
    'dashboard.audit.action.dns.engine.switch.recovered.failed': '重启后发现，中断的 DNS 程序更换已失败', // b5b5b14b
    'dashboard.audit.action.dns.engine.switch.recovered.post_commit.completed': '重启后完成了中断的 DNS 程序更换的最后步骤', // a0698491
    'dashboard.audit.action.dns.engine.switch.recovered.post_commit.pending': '重启后继续了中断的 DNS 程序更换；最后步骤仍待完成', // c635b8de
    'dashboard.audit.action.dns.engine.switch.recovered.succeeded': '重启后完成了中断的 DNS 程序更换', // f6262ea2
    'dashboard.audit.action.dns.engine.switch.recovered.uncertain': '重启后尚无法确认中断的 DNS 程序更换的结果', // 6f014c68
    'dashboard.audit.action.dns.engine.switch.setup.accepted': '在初始设置期间开始设置 DNS 程序', // cbba0009
    'dashboard.audit.action.dns.engine.switch.setup.completed': '在初始设置期间设置了 DNS 程序', // 6fbf6186
    'dashboard.audit.action.dns.engine.switch.setup.reconcile_required': '在初始设置期间设置了 DNS 程序；结果仍在确认中', // c5146fa5
    'dashboard.audit.action.dns.engine.switch.succeeded': '更换了 DNS 程序', // b8006e6b
    'dashboard.audit.action.dns.engine.switch.uncertain': '尚无法确认一次更换 DNS 程序的结果', // 418bae0c
    'dashboard.audit.action.dnssec.sign': '使用 DNSSEC 为 DNS 区域签名', // fa459a6f
    'dashboard.audit.action.domain.alias.add': '添加了域名别名', // c7065df8
    'dashboard.audit.action.domain.alias.add.reissue': '添加了域名别名并为其证书续期', // 8afc5fae
    'dashboard.audit.action.domain.alias.add.reissue.dependents_partial': '添加了域名别名并为其证书续期；邮件加密仍在更新中', // 1a297b1d
    'dashboard.audit.action.domain.alias.add.reissue.partial': '添加了域名别名；其证书未能完全续期', // 7028b413
    'dashboard.audit.action.domain.alias.delete': '移除了域名别名', // c0551865
    'dashboard.audit.action.domain.alias.delete.reissue': '移除了域名别名并为证书续期', // 1ff5c28d
    'dashboard.audit.action.domain.alias.delete.reissue.dependents_partial': '移除了域名别名并为证书续期；邮件加密仍在更新中', // cfd9ee6f
    'dashboard.audit.action.domain.alias.delete.reissue.partial': '移除了域名别名；证书未能完全续期', // 695da9c7
    'dashboard.audit.action.domain.create': '添加了域名', // 43874dad
    'dashboard.audit.action.domain.create.dns_pending': '添加了域名；其 DNS 记录仍待处理', // 1e8c48dd
    'dashboard.audit.action.domain.delete': '删除了域名 {target}', // 2d390aba
    'dashboard.audit.action.domain.delete.dkim_kept': '删除了域名 {target}；保留了一个并非由 CelikPanel 创建的 DKIM 密钥或表条目，或者其密钥无法移除', // b67189d1
    'dashboard.audit.action.mail.dkim.automatic.retry': '重新启动了 {target} 的 DKIM 自动设置', // c86a64d3
    'dashboard.audit.action.domain.delete.mail_runtime_absent': '删除了域名 {target}；没有安装需要清理的邮件服务', // cc330f44
    'dashboard.audit.action.domain.delete.pending': '开始删除域名 {target}；清理仍在进行中', // 1737bc27
    'dashboard.audit.action.site.files_kept': '删除了域名 {target}；其中有一个 CelikPanel 不会移除的文件夹或文件留在服务器上', // 216decba
    'dashboard.audit.action.domain.general.update': '更改了域名的常规设置', // a1dc99c1
    'dashboard.audit.action.domain.protect.add': '为文件夹设置了密码保护', // be411b9a
    'dashboard.audit.action.domain.protect.remove': '移除了文件夹的密码保护', // 4ee08b41
    'dashboard.audit.action.domain.protect.user.add': '添加或更改了受保护文件夹的用户', // 36555934
    'dashboard.audit.action.domain.protect.user.remove': '移除了受保护文件夹的用户', // d600b7bd
    'dashboard.audit.action.domain.redirect.add': '添加了重定向', // 403d64be
    'dashboard.audit.action.domain.redirect.remove': '移除了重定向', // c05ebcb3
    'dashboard.audit.action.domain.site_config.apply': '应用了 CelikPanel 的网站配置', // dcc8ecdd
    'dashboard.audit.action.domain.site_config.keep': '保留了所有者的网站配置文件', // 897071a2
    'dashboard.audit.action.domain.site_config.recreate': '重新创建了网站配置文件', // 09e733a5
    'dashboard.audit.action.domain.site_config.take': '将已改动的网站配置文件替换为 CelikPanel 的文件', // fe8b3b58
    'dashboard.audit.action.entitlement.grant': '授予了对 {target} 的访问权限', // 5db7c6d6
    'dashboard.audit.action.entitlement.revoke': '撤销了对 {target} 的访问权限', // c26c300a
    'dashboard.audit.action.file_access.disable': '关闭了网站的 FTP、SFTP 和 SSH 访问', // 3d626c1f
    'dashboard.audit.action.file_access.enable': '开放了网站的 FTP 和 SFTP 访问', // 7a9cb033
    'dashboard.audit.action.file_access.update': '更改了网站的 FTP、SFTP 或 SSH 访问', // 41525d3b
    'dashboard.audit.action.firewall.off': '停用了防火墙', // b761f886
    'dashboard.audit.action.firewall.on': '启用了防火墙', // eb6627cf
    'dashboard.audit.action.firewall.persistence.enable': '使防火墙规则在重启后仍然有效', // bc8a90a6
    'dashboard.audit.action.firewall.persistence.enable.failed': '未能使防火墙规则在重启后仍然有效', // beeb9e20
    'dashboard.audit.action.import.cpanel.complete': '导入了一个 cPanel 账户', // 3030c891
    'dashboard.audit.action.import.cpanel.complete_with_skips': '导入了一个 cPanel 账户，但不包括名称过长的数据库，因为 MariaDB 无法为其保留仅针对该名称的权限', // 7d31ea5f
    'dashboard.audit.action.import.cpanel.incomplete': '导入了一个 cPanel 账户的部分内容', // e9be9c76
    'dashboard.audit.action.mail.account.adopt': '将在服务器上发现的邮箱登记到其域名中', // 820ce13f
    'dashboard.audit.action.mail.account.password.rotate': '更改了邮箱账户的密码', // c0b17737
    'dashboard.audit.action.mail.account.recovery.confirmed': '邮箱的找回邮箱已由其所有者确认', // 13794d11
    'dashboard.audit.action.mail.account.recovery.mail_failed': '邮箱重置链接未能交给邮件系统', // 2bcffe81
    'dashboard.audit.action.mail.account.recovery.notice_failed': '邮箱找回通知未能交给邮件系统', // aa4d2289
    'dashboard.audit.action.mail.account.recovery.removed': '移除了邮箱的找回邮箱', // 8d050148
    'dashboard.audit.action.mail.account.recovery.reset_completed': '已通过找回链接重置邮箱密码', // 7612259a
    'dashboard.audit.action.mail.account.recovery.reset_requested': '已向找回邮箱发送邮箱重置链接', // 651add16
    'dashboard.audit.action.mail.account.recovery.reset_unknown': '通过找回链接进行的邮箱重置以未知结果结束', // 761fe9a4
    'dashboard.audit.action.mail.account.recovery.set': '设置了邮箱的找回邮箱', // 2e7ac774
    'dashboard.audit.action.mail.autoresponder.addresses_removed': '从自动回复中移除了不属于该邮箱的地址', // 27ab7ff2
    'dashboard.audit.action.mail.autoresponder.disable': '停用了邮箱的自动回复', // c82ee28c
    'dashboard.audit.action.mail.autoresponder.enable': '启用了邮箱的自动回复', // bcfddd1b
    'dashboard.audit.action.mail.configure': '更改了邮件设置', // 5d7f2dbf
    'dashboard.audit.action.mail.copy.start': '开始将邮件从其他服务器复制到 {target}', // 08da387a
    'dashboard.audit.action.mail.copy.stop': '停止将邮件从其他服务器复制到 {target}', // 8141b306
    'dashboard.audit.action.mail.policy': '更改了邮件策略', // e64151c2
    'dashboard.audit.action.mail.policy.written-not-reloaded': '保存了邮件策略；邮件服务未重新加载该策略', // 9cabe64b
    'dashboard.audit.action.mail.policy.written-reload-unknown': '保存了邮件策略；邮件服务是否已重新加载尚不清楚', // 92bffb8c
    'dashboard.audit.action.mail.profile.install': '安装并验证了 {target}', // 8198e119
    'dashboard.audit.action.mail.profile.install.failed': '未能安装并验证 {target}', // be61f35d
    'dashboard.audit.action.mail.profile.install.recovered': '中断后完成了 {target} 的安装', // 9ea1e71a
    'dashboard.audit.action.mail.profile.install.recovered.failed': '中断后未能完成 {target} 的安装', // 4f29814e
    'dashboard.audit.action.panel.access.settings': '更改了会话超时或管理员地址', // 9a647e72
    'dashboard.audit.action.panel.certificate': '为 {target} 设置了面板证书', // b8c622ff
    'dashboard.audit.action.panel.certificate.failed': '未能为 {target} 设置面板证书', // 66711879
    'dashboard.audit.action.security.update_origins': '将厂商软件源添加到操作系统的自动更新中（{target}）', // f8df7be5
    'dashboard.audit.action.security.update_origins.failed': '未能将厂商软件源添加到操作系统的自动更新中', // bbe4fe5e
    'dashboard.audit.action.security.os_updates_mode': '为操作系统更新选择了“{target}”设置', // 81915ff2
    'dashboard.audit.action.security.os_updates_mode.failed': '未能更改操作系统更新的自动或手动选择', // 6b735492
    'dashboard.audit.action.security.ssh_password.failed': '尝试更改 SSH 密码登录；最终没有任何改变', // 5902419d
    'dashboard.audit.action.security.ssh_password.off': '停用了 SSH 密码登录', // 0aa34e05
    'dashboard.audit.action.security.ssh_password.on': '重新启用了 SSH 密码登录', // a506e077
    'dashboard.audit.action.webmail.update': '更新了网页邮箱（Roundcube）（{target}）', // 57f53335
    'dashboard.audit.action.webmail.update.failed': '未能更新网页邮箱（Roundcube）（{target}）', // 87d47f54
    'dashboard.audit.action.webmail.update.recovered': '中断后确认网页邮箱（Roundcube）已更新（{target}）', // 294b7445
    'dashboard.audit.action.webmail.update.recovered.failed': '中断后发现网页邮箱（Roundcube）未更新（{target}）', // e52b1489
    'dashboard.audit.action.site.php_version': '更改了网站的 PHP 版本（{target}）', // 11afc336
    'dashboard.audit.action.site.hosting': '更改了网站的托管方式（{target}）', // 6ab34e9e
    'dashboard.audit.action.site.node_version': '更改了网站的 Node.js 版本（{target}）', // 354a6ffb
    'dashboard.audit.action.site.app_account': '将网站的应用改为使用网站自己的用户（{target}）', // dc2905dd
    'dashboard.audit.action.site.app_account.failed': '未能将网站的应用改为使用网站自己的用户（{target}）', // d5718aff
    'dashboard.audit.action.site.node_version.failed': '未能将网站切换到其他 Node.js 版本（{target}）', // 45d0ad37
    'dashboard.audit.action.server.os_release_reviewed': '已查看操作系统版本的变化', // 81765e3e
    'dashboard.audit.action.api_token.call': '使用 API 令牌进行了更改', // e7bb219c
    'dashboard.audit.action.api_token.create': '创建了 API 令牌', // f7c6ef36
    'dashboard.audit.action.api_token.revoke': '移除了 API 令牌', // a11b7aff
    'dashboard.audit.action.api_token.sign_in_failed': '使用的 API 令牌被拒绝', // 1d9352f5
    'dashboard.audit.action.remote_api.disable': '停用了远程 API', // 127e42de
    'dashboard.audit.action.remote_api.enable': '启用了远程 API', // c771db9a
    'dashboard.audit.action.server.reboot': '请求重启服务器', // cce8c5d6
    'dashboard.audit.action.certificate.request.create': '创建了证书请求', // 4e87000a
    'dashboard.audit.action.certificate.request.discard': '删除了证书请求', // 339d2b88
    'dashboard.audit.action.certificate.request.install': '安装了针对证书请求签发的证书', // ee68ae93
    'dashboard.audit.action.repo.confine': '将软件源 {target} 限定到其组件', // 4c4be6f5
    'dashboard.audit.action.repo.confine.failed': '未能将软件源 {target} 限定到其组件', // 48959fc4
    'dashboard.audit.action.repo.lane': '启用或补全了软件源 {target}，包括其限定和自动更新', // c2fcda24
    'dashboard.audit.action.repo.lane.failed': '未能写入软件源 {target} 的限定和自动更新', // b19685e6
    'dashboard.audit.action.repo.lane.unknown': '请求写入软件源 {target} 的更新通道；是否已写入尚不清楚', // 8f7a8a77
    'dashboard.audit.action.repo.disable': '停用了软件源 {target}', // a542cd42
    'dashboard.audit.action.repo.disable.failed': '未能停用软件源 {target}', // 912fa262
    'dashboard.audit.action.repo.disable.partial': '部分停用了软件源 {target}', // 8419a66a
    'dashboard.audit.action.repo.enable': '启用了软件源 {target}', // eca6e1f0
    'dashboard.audit.action.repo.enable.failed': '未能启用软件源 {target}', // c9614afb
    'dashboard.audit.action.repo.enable.partial': '部分启用了软件源 {target}', // c26623b3
    'dashboard.audit.action.runtime.node.install': '安装了 Node.js {target}', // 4243abc4
    'dashboard.audit.action.runtime.node.install.failed': '未能安装 Node.js {target}', // ff4c52ba
    'dashboard.audit.action.runtime.node.install.recovered': '中断后完成了 Node.js {target} 的安装', // 3d3ccf74
    'dashboard.audit.action.runtime.node.install.recovered.failed': '中断后未能完成 Node.js {target} 的安装', // 775ea2dc
    'dashboard.audit.action.runtime.node.remove': '移除了 Node.js {target}', // fbc46e65
    'dashboard.audit.action.runtime.node.remove.refresh.failed': '移除了 Node.js {target}；组件列表未能刷新', // d9ed176f
    'dashboard.audit.action.server.setup.child': '在初始设置期间准备了 {target}', // a39eb5c2
    'dashboard.audit.action.server.setup.child.failed': '未能在初始设置期间准备 {target}', // 6eee36f4
    'dashboard.audit.action.server.setup.complete': '完成了服务器初始设置', // 4b78eb8a
    'dashboard.audit.action.server.setup.dns_publisher': '确认了初始设置的 DNS 发布步骤', // 673d7808
    'dashboard.audit.action.server.setup.join_replaced': '替换了第二台服务器此前的加入，并撤回了相应的授权', // 17cf52e1
    'dashboard.audit.action.server.setup.join_code': '创建了供第二台服务器加入的代码', // babe08ea
    'dashboard.audit.action.server.setup.peer_joined': '第二台服务器已使用其代码加入', // 1b8d39a6
    'dashboard.audit.action.server.setup.peer_connected': '将此服务器加入到第一台服务器', // a2c3073f
    'dashboard.audit.action.server.setup.peer_names': '第二台服务器发送了其名称', // a298b098
    'dashboard.audit.action.server.setup.peer_names_changed': '第二台服务器在绑定后发送了不同的答复；需要新的加入代码', // c04eafae
    'dashboard.audit.action.server.setup.peer_ready': '第二台服务器报告其设置已就绪', // 4a808af0
    'dashboard.audit.action.server.setup.peer_inspection_prepare': '辅助 DNS 服务器请求此服务器准备删除检查', // 150a6d0d
    'dashboard.audit.action.server.setup.peer_inspection_activate': '辅助 DNS 服务器请求此服务器启用删除检查', // 0949233a
    'dashboard.audit.action.server.setup.peer_retire': '停止等待第二台服务器，并结束了设置连接', // 2793f3e7
    'dashboard.audit.action.server.setup.package_updates.confirm': '确认了等待中的设置步骤所带来的发行版更新', // ba79e9a4
    'dashboard.audit.action.server.setup.peer_dkim': '另一台服务器发送了其 DKIM 记录', // ea1dd213
    'dashboard.audit.action.server.setup.draft': '保存了设置选择', // 055188a3
    'dashboard.audit.action.server.setup.extend': '开始扩展服务器设置', // 1889fec2
    'dashboard.audit.action.server.setup.extend.cancel': '停止扩展服务器设置', // 27a33639
    'dashboard.audit.action.server.setup.guidance': '在引导式设置和手动设置之间作出了选择', // 0ae233d6
    'dashboard.audit.action.server.setup.mail_enrollment.continue': '继续设置邮件证书续期', // 686467cd
    'dashboard.audit.action.server.setup.mail_enrollment.retry_reviewed': '查看并重试了邮件证书续期的设置', // 8cf32e86
    'dashboard.audit.action.server.setup.revise': '重新打开设置方案以进行更改', // 7a470557
    'dashboard.audit.action.server.setup.start': '启动了服务器初始设置', // f6e734db
    'dashboard.audit.action.server_setup_mail_certificate_requested': '在初始设置期间申请了邮件证书', // 5d3ae5b6
    'dashboard.audit.action.server_setup_mail_enrollment_requested': '在初始设置期间申请了邮件证书续期', // 4819112c
    'dashboard.audit.action.service.install': '安装了 {target}', // 5417ab16
    'dashboard.audit.action.service.install.failed': '未能安装 {target}', // aa5a5491
    'dashboard.audit.action.service.install.confirmation': '请求安装 {target}；正在等待管理员确认会一并带入的内容', // 8168b5a8
    'dashboard.audit.action.service.install.recovered': '中断后完成了 {target} 的安装', // 9ea1e71a
    'dashboard.audit.action.service.install.recovered.failed': '中断后未能完成 {target} 的安装', // 4f29814e
    'dashboard.audit.action.service.reload': '重新加载了 {target}', // 3ea6b148
    'dashboard.audit.action.service.reload.failed': '未能重新加载 {target}', // 13eb4bd7
    'dashboard.audit.action.service.reload.refresh.failed': '重新加载了 {target}；组件列表未能刷新', // 4627fcb9
    'dashboard.audit.action.service.reload.unknown': '请求重新加载 {target}；结果尚不清楚', // e6a9c570
    'dashboard.audit.action.service.restart': '重启了 {target}', // 4b1e370a
    'dashboard.audit.action.service.restart.failed': '未能重启 {target}', // 1b53fb83
    'dashboard.audit.action.service.restart.refresh.failed': '重启了 {target}；组件列表未能刷新', // 358653c4
    'dashboard.audit.action.service.restart.unknown': '请求重启 {target}；结果尚不清楚', // 62e56a73
    'dashboard.audit.action.service.start': '启动了 {target}', // 127ac02b
    'dashboard.audit.action.service.start.failed': '未能启动 {target}', // 15ba3e5a
    'dashboard.audit.action.service.start.refresh.failed': '启动了 {target}；组件列表未能刷新', // 28fbd3ec
    'dashboard.audit.action.service.start.unknown': '请求启动 {target}；结果尚不清楚', // fa31b3a4
    'dashboard.audit.action.service.stop': '停止了 {target}', // 96565282
    'dashboard.audit.action.service.stop.failed': '未能停止 {target}', // afad8d1c
    'dashboard.audit.action.service.stop.refresh.failed': '停止了 {target}；组件列表未能刷新', // 34b8cd39
    'dashboard.audit.action.service.stop.unknown': '请求停止 {target}；结果尚不清楚', // a509d05a
    'dashboard.audit.action.service.php_tool_bind': '将 PHP 工具切换到其他 PHP 版本（{target}）', // 78dab81c
    'dashboard.audit.action.service.php_tool_bind.failed': '未能将 PHP 工具切换到其他 PHP 版本（{target}）', // 4e82bea9
    'dashboard.audit.action.service.uninstall': '移除了 {target}', // b0860b1a
    'dashboard.audit.action.service.uninstall.failed': '未能移除 {target}', // 077b262b
    'dashboard.audit.action.service.uninstall.firewall.failed': '移除了 {target}；防火墙规则未能更新', // e563b145
    'dashboard.audit.action.service.uninstall.mail-filter.failed': '移除了 {target}；邮件过滤设置未能更新', // 1a9a579f
    'dashboard.audit.action.service.uninstall.partial': '部分移除了 {target}', // 3de9d9c9
    'dashboard.audit.action.service.uninstall.refresh.failed': '移除了 {target}；组件列表未能刷新', // 01663eaf
    'dashboard.audit.action.settings.dns_identity_staged': '保存了服务器的 DNS 标识', // 34365b91
    'dashboard.audit.action.settings.dns_setup_published': '发布了 DNS 设置', // b73dcaf4
    'dashboard.audit.action.settings.dns_setup_saved': '保存了 DNS 设置', // b3119cc1
    'dashboard.audit.action.ssl.auto-renew': '更改了证书自动续期', // 1776b730
    'dashboard.audit.action.ssl.detach': '取消了证书在域名上的分配', // 94de9024
    'dashboard.audit.action.ssl.issue': '获取了网站证书', // 50f5fa1c
    'dashboard.audit.action.ssl.issue.dependents_partial': '获取了网站证书；邮件加密仍在更新中', // 0bbbb710
    'dashboard.audit.action.ssl.issue.partial': '获取了网站证书；未能完全启用', // 6f4d8f61
    'dashboard.audit.action.ssl.lineage.kept_for_rollback': '保留了 {target} 被替换的证书，因为某次更新的回滚副本仍在使用它；之后会自动移除', // 8b1119c8
    'dashboard.audit.action.ssl.lineage.kept_in_use': '保留了 {target} 被替换的证书：服务器上仍有文件在使用它', // 065366b7
    'dashboard.audit.action.ssl.lineage.kept_owner_changed': '保留了 {target} 被替换的证书：其续期设置在 CelikPanel 之外被更改', // 92463bc2
    'dashboard.audit.action.ssl.lineage.not_removed': '尚未能移除 {target} 被替换的证书；会再次尝试', // 8ca37fc3
    'dashboard.audit.action.ssl.lineage.removed': '移除了 {target} 被替换的证书', // 372ac02d
    'dashboard.audit.action.ssl.issue.not_pointed_allowed': '在某个名称未指向此服务器的情况下，仍申请了网站证书', // 982f3c38
    'dashboard.audit.action.ssl.mail.off': '停用了某个域名的邮件加密', // fada2131
    'dashboard.audit.action.ssl.mail.on': '启用了某个域名的邮件加密', // e6170be3
    'dashboard.audit.action.ssl.reissue': '为网站证书续期', // 57528dd7
    'dashboard.audit.action.ssl.retry': '重试启用证书', // e291b0dc
    'dashboard.audit.action.ssl.settings': '更改了域名的 HTTPS 设置', // 1109567b
    'dashboard.audit.action.ssl.upload': '上传了证书', // 138d5ef4
    'dashboard.audit.action.ssl.upload.dependents_partial': '上传了证书；邮件加密仍在更新中', // 0d63739f
    'dashboard.audit.action.ssl.upload.partial': '上传了证书；未能完全启用', // 605a6fd5
    'dashboard.audit.action.store.catalog.update': '更改了目录提供项 {target}', // 1cc47693
    'dashboard.audit.action.subscription.bootstrap': '创建了管理员的订阅', // ad26b433
    'dashboard.audit.action.system_sqlite.access.denied': '访问面板数据库被拒绝', // acab825f
    'dashboard.audit.action.system_sqlite.check.completed': '检查了面板数据库 {target}', // 29b0ebf4
    'dashboard.audit.action.system_sqlite.check.failed': '未能检查面板数据库 {target}', // c7132601
    'dashboard.audit.action.system_sqlite.check.warning': '检查了面板数据库 {target}，并发现问题', // e9f9f573
    'dashboard.audit.action.system_sqlite.optimize.completed': '优化了面板数据库 {target}', // 9f546e2a
    'dashboard.audit.action.system_sqlite.optimize.failed': '未能优化面板数据库 {target}', // 2c4552f1
    'dashboard.audit.action.system_sqlite.snapshot.failed': '未能准备面板数据库 {target} 的副本', // d979c87f
    'dashboard.audit.action.system_sqlite.snapshot.prepared': '准备了面板数据库 {target} 的副本', // 20d2b9cb
    'dashboard.audit.action.system_sqlite.snapshot.requested': '请求了面板数据库 {target} 的副本', // 5f538e45
    'dashboard.audit.action.system_sqlite.snapshot_download.completed': '下载了面板数据库 {target} 的副本', // ad20b50c
    'dashboard.audit.action.system_sqlite.snapshot_download.failed': '未能下载面板数据库 {target} 的副本', // 316c970d
    'dashboard.audit.action.system_sqlite.snapshot_download.requested': '开始下载面板数据库 {target} 的副本', // 702d0229
    'dashboard.audit.action.system_sqlite.snapshot_release.failed': '未能释放面板数据库 {target} 的副本', // c9eaa48a
    'dashboard.audit.action.team_member.create': '添加了团队成员', // 321e9903
    'dashboard.audit.action.team_member.delete': '移除了团队成员', // 04dd3f5f
    'dashboard.audit.action.team_member.update': '更改了团队成员', // 432e92aa
    'dashboard.audit.action.user.create': '创建了用户 {target}', // f6b8b9f7
    'dashboard.audit.action.user.delete': '删除了用户 {target}', // 831635f6
    'dashboard.audit.action.user.suspend': '暂停了账户 {target}', // 07129496
    'dashboard.audit.action.user.resume': '重新启用了账户 {target}', // 080f5c6e
    'dashboard.audit.action.user.password_reset': '为 {target} 设置了新密码', // 0b81feef
    'dashboard.audit.action.user.rename': '将用户名更改为 {target}', // 374cb9b7
    'dashboard.audit.action.impersonate.start': '以 {target} 的身份登录', // b13b66a3
    'dashboard.audit.action.impersonate.stop': '返回了自己的账户', // 3d36d9b8
    'dashboard.audit.action.plan.create': '创建了套餐 {target}', // ec07d3f1
    'dashboard.audit.action.plan.update': '更改了套餐 {target}', // 4dff5071
    'dashboard.audit.action.plan.delete': '删除了套餐（{target}）', // 658c883c
    'dashboard.audit.action.reseller.pool': '设置了 {target} 的代理商总配额', // 40ab2c21
    'dashboard.audit.action.subscription.plan_assign': '为 {target} 分配了套餐', // 972508b0
    'dashboard.audit.action.subscription.plan_change': '更改了 {target} 的套餐', // 125b2aea
    'dashboard.audit.action.subscription.rights': '更改了订阅的权限（{target}）', // 84cad8c5
    'dashboard.audit.action.subscription.ends_at': '更改了 {target} 的结束日期', // 8cdf23d6
    'dashboard.audit.action.subscription.transfer': '将订阅 {target} 转让给其他所有者', // e48ba3a5
    'dashboard.audit.action.subscription.transfer_request': '请求转让订阅 {target}', // fa8b07a4
    'dashboard.audit.action.subscription.transfer_request_approve': '批准了 {target} 的转让请求', // c4af66a4
    'dashboard.audit.action.subscription.transfer_request_reject': '拒绝了 {target} 的转让请求', // a72f06d5
    'dashboard.audit.action.subscription.transfer_request_cancel': '撤回了 {target} 的转让请求', // 2e6d9ad5
    'dashboard.audit.action.subscription.transfer_rotate': '更改了已转让订阅的密码和密钥', // 31432834
    'dashboard.audit.action.subscription.transfer_rotate_retry': '重试更改 {target} 的密码和密钥', // 9106d729
    'dashboard.audit.action.reseller.rights': '更改了代理商 {target} 的权限', // 8dc05580
    'dashboard.audit.action.reseller.rights_custom': '将代理商 {target} 设为“自定义”', // 7c45170e
    'dashboard.audit.action.reseller_plan.create': '创建了代理商套餐 {target}', // e3636047
    'dashboard.audit.action.reseller_plan.update': '更改了代理商套餐 {target}', // 04e413c2
    'dashboard.audit.action.reseller_plan.delete': '删除了代理商套餐 {target}', // 4048f1db
    'dashboard.audit.action.rights.notice_acknowledge': '确认已阅读权限通知', // 2f9a9179
    'dashboard.audit.action.offering.admin_offer': '更改了此服务器上提供的内容（{target}）', // 2bfe2851
    'dashboard.audit.action.subscription.suspend': '暂停了 {target} 的服务', // af081492
    'dashboard.audit.action.subscription.resume': '恢复了 {target} 的服务', // c4ce46f5
    'dashboard.audit.action.reseller.suspend': '暂停了代理商 {target} 及其客户', // 9f0916bb
    'dashboard.audit.action.reseller.resume': '恢复了代理商 {target} 及其客户', // f2b805d6
    'dashboard.audit.action.vpn.peer.add': '添加了 VPN 设备 {target}', // d17e1474
    'dashboard.audit.action.vpn.peer.delivery_ack': '将 VPN 设备 {target} 的设置标记为已交付', // a997df2b
    'dashboard.audit.action.vpn.peer.remove': '移除了 VPN 设备 {target}', // 08c03e89
    'dashboard.audit.action.vpn.setup': '设置了 VPN', // 39f5062d
    'dashboard.audit.action.vpn.sync': '同步了 VPN 设备', // 2962ea2a
    'audit.resource.mail_relay': '邮件中继', // d0c2af62
    'audit.resource.mail_server_options': '邮件服务器设置', // d497b1f3
    'dashboard.audit.action.mail.subaddressing': '更改了子地址设置', // 841dc48f
    'dashboard.audit.action.mail.sender.add': '添加了发件人列表条目', // e8d59f66
    'dashboard.audit.action.mail.sender.remove': '移除了发件人列表条目', // 8c8bb94b
    'dashboard.audit.action.mail.relay.settings': '更改了邮件中继', // 72e44310
    'dashboard.audit.action.mail.relay.test': '测试了邮件中继的登录', // 0956c7b8
    'dashboard.audit.action.mail.autoconfig.site': '启用了邮件客户端自动设置', // b58847de
    'dashboard.audit.action.mail.autoconfig.dns': '添加了邮件客户端自动设置的 DNS 记录', // 9b531ae4
    'audit.resource.mail_search_index': '搜索邮件内容', // 2ca229ff
    'audit.resource.mail_night_settings': '邮件备份', // 954df952
    'dashboard.audit.action.mail.night.settings': '更改了邮件备份保留的夜数', // a7527c36
    'dashboard.audit.action.mail.night.thin': '删除了每个邮箱除最新副本外的所有邮件副本', // a0a2f103
    'dashboard.audit.action.mail.night.start': '启动了邮箱备份', // d32f0aea
    'dashboard.audit.action.mail.search.on': '启用了搜索邮件内容', // f38fbd28
    'dashboard.audit.action.mail.search.off': '停用了搜索邮件内容', // 89ade6b6
    'dashboard.audit.action.mail.search.stop': '停止了为邮箱建立索引', // e4e08c83
    'dashboard.audit.action.mail.search.continue': '继续为邮箱建立索引', // a09fc775
    'pgc.title': 'PostgreSQL 集群', // 6c756d48
    'pgc.desc': '每个 PostgreSQL 主版本都作为独立的集群在各自的端口上运行。数据库保留在其所在的集群上，由 CelikPanel 在那里管理。服务器管理员可以在服务器上将数据库转到其他主版本：在另一个集群上创建其用户和数据库，并以该用户（而不是 postgres）登录，载入数据库的转储；手动创建的数据库在服务器上管理。不会就地转换任何内容。', // 22beaade
    'pgc.checking': '正在读取 PostgreSQL 集群…', // a8cb3d6f
    'pgc.unknown': 'CelikPanel 无法读取 PostgreSQL 集群，因此未显示任何集群。未更改任何内容。请重试。', // 0e62fa53
    'pgc.unsupported': '同时运行多个 PostgreSQL 主版本需要 Debian 或 Ubuntu 的 postgresql-common，它将每个主版本作为独立的集群运行。此系统不提供该功能，或者尚未安装 PostgreSQL。', // 1f2a1d70
    'pgc.failed': '未执行：{reason}', // 0935bc51
    'pgc.lost': '未收到响应，因此是否已执行尚不清楚。正在重新读取集群；不会再次发送任何内容。', // a7604e06
    'pgc.firewall': '防火墙不会更改：除非您自行打开端口，否则 PostgreSQL 仍只能从此服务器访问。', // 1a45335a
    'err.PG_CLUSTER_UNAVAILABLE': '未更改任何内容：没有正在运行的 PostgreSQL 可以接受此更改。请服务器管理员从“组件”启动 PostgreSQL，然后重试。', // f87553b6
    'err.PG_CLUSTER_UNAVAILABLE.removed': '未更改任何内容：PostgreSQL {version} 已从此服务器移除。其数据保留在 {data}（集群 {cluster}，端口 {port}），但那里没有程序可以响应。下一步，请服务器管理员从“组件”安装一个 PostgreSQL 版本（要访问保留的数据，请重新安装 PostgreSQL {version}），然后重试。', // 5d438767
    'err.PG_CLUSTER_UNAVAILABLE.stopped': '未更改任何内容：PostgreSQL {version}（集群 {cluster}，端口 {port}）已安装，但未在运行。下一步，请服务器管理员从“组件 → PostgreSQL”启动，或使用 sudo systemctl start {unit}，然后重试。', // 54b0c817
    'err.PG_CLUSTER_UNAVAILABLE.none': '未更改任何内容：此服务器上没有 PostgreSQL 集群。下一步，请服务器管理员从“组件”安装 PostgreSQL，然后重试。', // 8dc3c29c
    'err.PG_CLUSTER_UNAVAILABLE.major_mismatch': '未还原任何内容：此备份来自 PostgreSQL {backup_version}，而该数据库现在位于 PostgreSQL {version}（集群 {cluster}，端口 {port}）。未经您选择，CelikPanel 绝不会将一个主版本的转储载入另一个主版本。下一步，请服务器管理员并存安装 PostgreSQL {backup_version} 并还原到那里，或手动将此转储还原到新版本；备份会保留。', // cb3ff7bc
    'err.PG_CLUSTER_UNAVAILABLE.unplaced': '未还原任何内容：此备份来自 PostgreSQL {backup_version}，而 CelikPanel 的记录显示数据库位于端口 {port}，但该端口上没有运行 PostgreSQL 集群。下一步，请服务器管理员查看 PostgreSQL 页面，并将 CelikPanel 的记录更新为集群的端口，然后重试。备份会保留。', // 1925c43d
    'err.PG_CLUSTER_UNAVAILABLE.action': '打开 PostgreSQL', // 0488d77b
    'pga.server': 'PostgreSQL {version}，端口 {port}', // a9a4e9a3
    'pga.serverPort': '端口 {port}', // 36b1e9c2
    'pga.servers.aligned': 'phpPgAdmin 连接到 {running}。', // 09d81528
    'pga.servers.differs': 'phpPgAdmin 中填写的是 {configured}，但 PostgreSQL 运行于 {running}。在此处将 phpPgAdmin 切换到某个 PHP 版本，会将其列表设置为正在运行的 PostgreSQL。', // 4f8c970c
    'pga.servers.owner': 'phpPgAdmin 中填写的是 {configured}，但 PostgreSQL 运行于 {running}。其在 {path} 中的服务器列表曾在此服务器上被编辑，因此 CelikPanel 保持其原样：请自行在其中设置端口（例如 $conf[\'servers\'][0][\'port\'] = {first};）。', // cf80b5d8
    'pga.servers.none': 'phpPgAdmin 中填写的是 {configured}，但目前没有 PostgreSQL 在运行；请从 PostgreSQL 的页面启动它，之后 phpPgAdmin 即可连接。', // 2e33a6b0
    'pgc.cluster.name': 'PostgreSQL {version}，集群 {cluster}', // 681f7e4f
    'pgc.cluster.online': '运行中', // f4ccae29
    'pgc.cluster.down': '未在运行（{status}）', // 23cb1e22
    'pgc.cluster.downHint': '请使用此页面的“启动”或 sudo systemctl start {unit} 启动；运行后即可读取其端口和数据库。', // e8d4b2de
    'pgc.cluster.removed': '程序已移除，数据已保留', // 02a19bb1
    'pgc.cluster.removedHint': 'PostgreSQL {version} 的程序已从此服务器移除；此集群的数据原样保留在 {data}，其设置保留在 /etc/postgresql/{version}/{name}。它无法启动，并仍占用端口 {port}，因此新安装的版本会使用下一个空闲端口。要重新使用这些数据，请在此处安装 PostgreSQL {version}。如果您已有可靠的副本并想自行删除：sudo pg_dropcluster {version} {name}。这会永久删除数据；CelikPanel 绝不会代您执行。', // 7d302f4d
    'pgc.cluster.port': '端口', // 72e9a59f
    'pgc.cluster.data': '数据', // cec3a9b8
    'pgc.cluster.databases': '数据库', // 61d2afe2
    'pgc.cluster.databasesUnknown': '尚不清楚：{reason}', // 9226b8b1
    'pgc.cluster.noDatabases': '无（只有 PostgreSQL 自身的数据库）。', // a3eadc09
    'pgc.cluster.databaseList': '{count}: {names}', // 1355fb53
    'pgc.cluster.records': 'CelikPanel 的记录', // ce2fe534
    'pgc.cluster.noRecords': '无：据 CelikPanel 所知，此集群上没有网站或数据库。', // 0a063af6
    'pgc.cluster.record': '{name}（网站 {domain}，连接到 {host}:{port}，用户 {users}）', // 04949a67
    'pgc.records.mismatch': 'CelikPanel 的记录显示集群 {cluster} 的端口为 {record}，但该集群运行于端口 {port}（在 CelikPanel 之外更改）。新数据库和数据库工具会使用错误的端口。请更新记录，或将集群的端口改回。', // b5a688b5
    'pgc.records.sync': '将 CelikPanel 的记录更新为集群的端口', // 58cd2c3c
    'pgc.records.synced': 'CelikPanel 中集群 {cluster} 的记录现为端口 {port}。', // d0fa0bfd
    'pgc.records.unplaced': 'CelikPanel 的记录中，以下数据库所在的端口目前没有集群运行：{names}。其集群可能已停止或被移除；请在服务器上启动。集群重新响应后，可以在“数据库”页面移除记录。', // 03aaba5f
    'pgc.offers.title': '并存安装另一个主版本', // a1f1bb09
    'pgc.offers.distribution': 'PostgreSQL {major}（{candidate}，来自操作系统）：其集群将使用端口 {port}。', // a1974448
    'pgc.offers.pgdg': 'PostgreSQL {major}（{candidate}，来自 PGDG 软件源）：其集群将使用端口 {port}。', // 547e2cbe
    'pgc.offers.needsRepo': 'PostgreSQL {major} 来自 PGDG，而不是操作系统；在管理员通过此页面上的“使用 PGDG…”选择 PGDG 之前，它保持锁定。', // b287d70c
    'pgc.offers.notOffered': '已启用的软件源未为此系统提供 PostgreSQL {major}。', // 404a992c
    'pgc.offers.install': '安装 PostgreSQL {major}…', // ef7070e8
    'pgc.install.title': '将 PostgreSQL {major} 安装为独立的集群', // 89993cbe
    'pgc.install.port': '其集群 {major}/main 将使用端口 {port}：即从 5432 开始，第一个未被任何集群设置且未被监听的端口（目前已占用：{used}）。不会触及此处已有的集群。', // ea654917
    'pgc.install.keptCluster': '磁盘上仍有此前移除后留下的集群 {major}/main：安装会原样使用它及其数据，端口仍为其自己的 {port}。', // bbb6be08
    'pgc.install.noCluster': '您的 /etc/postgresql-common/createcluster.conf 中设置了 create_main_cluster = false：安装不会为 PostgreSQL {major} 创建集群。请之后使用 pg_createcluster 自行创建。', // 6d7557b9
    'pgc.install.fromDistribution': '软件包 {pkg} {candidate}，来自操作系统：其安全更新随操作系统的更新提供。', // 8c108dcd
    'pgc.install.fromPgdg': '软件包 {pkg} {candidate}，来自 PGDG 软件源：其更新来自 PGDG，而不是操作系统。', // 6b3170c4
    'pgc.install.after': '安装后，CelikPanel 会证实集群在其端口上响应，并显示实际使用的端口。您的数据库会留在目前所在的集群上。', // bd395d04
    'pgc.install.confirm': '安装 PostgreSQL {major}', // 00e1dd5d
    'pgc.install.asShown': 'PostgreSQL {major} 作为集群 {major}/main 运行于端口 {port}，与安装前显示的一致。', // 6c2220ad
    'pgc.install.otherPort': 'PostgreSQL {major} 作为集群 {major}/main 运行于端口 {port}，而不是安装前显示的 {shown}：在此期间，端口 {shown} 被占用。请使用端口 {port}。', // 42a3e093
    'pgc.port.offer': '更改端口…', // bebb38d4
    'pgc.port.title': '更改集群 {cluster} 的端口', // 951f12aa
    'pgc.port.intro': '集群 {cluster} 运行于端口 {port}。请选择新端口，然后在写入任何内容之前查看变化。', // 71823e5d
    'pgc.port.label': '新端口', // 7b5f15da
    'pgc.port.show': '显示变化', // 99ebf8a9
    'pgc.port.invalid': '输入 1024 到 65535 之间的端口。', // e42aef54
    'pgc.port.checking': '正在读取集群的配置以及当前的连接…', // 82f7e860
    'pgc.port.unknown': '无法读取将会发生的变化，因此目前无法更改。未更改任何内容。请重新显示。', // b74c1746
    'pgc.port.refused': '无法使用此端口：{reason}', // 4b13b4e1
    'pgc.port.line': '在 {path} 中只有这一行会改变：“{before}”变为“{after}”。其他各行保持不变。', // 11b517fc
    'pgc.port.restart': '集群 {cluster} 会重启：与它的所有连接都会中断几秒钟。如果它在新端口上没有响应，CelikPanel 会写回之前的文件，在旧端口上重启它，并告知您。', // 3a199ec1
    'pgc.port.records': 'CelikPanel 中连接到此集群的记录：{list}。只有在集群于端口 {to} 上响应后，这些记录才会设置为该端口。', // 4248dccd
    'pgc.port.noRecords': '据 CelikPanel 所知，没有网站或数据库连接到此集群。', // c356cb69
    'pgc.port.sessions': '当前连接：{list}。', // b6fb616a
    'pgc.port.noSessions': '目前没有任何内容连接到该集群。', // b5a1a711
    'pgc.port.sessionsUnknown': '无法读取当前的连接。', // fc3e80bd
    'pgc.port.tool': 'phpPgAdmin 自身的配置（/etc/phppgadmin/config.inc.php）连接到端口 {port}；CelikPanel 不会更改它。更改之后，phpPgAdmin 会连接到端口 {port} 上运行的任何内容，如果没有则无法连接。', // 7f199374
    'pgc.port.apps': '您自行配置的应用（网站自己的配置文件、cron 任务）会保留原来的端口；请在相应位置更改。', // 372f79fb
    'pgc.port.confirm': '更改为端口 {port}', // decf916d
    'pgc.port.busy': '正在更改集群 {cluster} 的端口，并证实它能够响应。最多需要两分钟；您无需任何操作。', // 6d4746bf
    'pgc.port.done': '集群 {cluster} 在端口 {to} 上响应（此前为 {from}）。已设置为新端口的 CelikPanel 记录：{records}。', // 892c1f55
    'pgc.port.rolledBack': '集群 {cluster} 在端口 {to} 上没有响应，因此已写回之前的配置，它重新在端口 {from} 上响应。未更改其他内容。原因：{reason}', // 4376b1fb
    'pgc.port.rolledBackDown': '集群 {cluster} 在端口 {to} 上没有响应；已写回之前的配置，但该集群在端口 {from} 上也没有响应。请查看其日志并启动它。原因：{reason}', // 81ddefc5
    'pgc.move.closed': 'CelikPanel 不会将 PostgreSQL 数据库复制到其他集群：该复制会以 PostgreSQL 管理员的权限读取并载入数据库。服务器管理员可以在服务器上转移数据库：在另一个集群上创建其用户和数据库，并以该用户（而不是 postgres）登录，载入数据库的转储。CelikPanel 会继续在数据库所在的集群上管理它；手动创建的数据库在服务器上管理。', // d3525bf3
    'pgc.proof.equal': '证明：全部{tables}个数据表在 PostgreSQL {from} 和 PostgreSQL {to} 上的行数相同。', // ddd02ffb
    'pgc.proof.differs': '未证实：{tables}个数据表中有{mismatches}个在两侧的行数不同。', // e36a1321
    'pgc.proof.table': '数据表', // 16d1c905
    'pgc.proof.source': '源中的行数', // b87dc072
    'pgc.proof.target': '副本中的行数', // 4d806ad5
    'pgc.proof.capped': '仅列出{tables}个数据表中的前{shown}个；所有数据表都已计数。', // 13b8dec1
    'pgc.proof.rolesCreated': '根据源在目标上创建的角色：{roles}。', // 0f9dfa56
    'pgc.proof.rolesKept': '以下角色在目标上已存在，因此保持原样，并使用目标自己的密码：{roles}。如果您的应用使用其中之一登录，请在切换之前检查其在目标上的密码。', // c6bf123a
    'pgc.moves.title': '数据库转移', // 06c7160e
    'pgc.moves.history': '已完成的转移（{count}）', // ea832dec
    'pgc.moves.state.copied': '{database}：已从 {from} 复制到 {to}，并已证实。', // b739acdd
    'pgc.moves.state.switched': '{database}：CelikPanel 的记录现在指向 {to} 上的副本。', // 40cc24f0
    'pgc.moves.state.switched_back': '{database}：已切回 {from}；{to} 上的副本仍然存在。', // 90394c6b
    'pgc.moves.state.source_dropped': '{database}：已从 {from} 转到 {to}；源已移除。', // 98bafc4f
    'pgc.moves.state.copy_dropped': '{database}：{to} 上的副本已移除；数据库保留在 {from} 上。', // 02d3ad40
    'pgc.moves.next.copied': '下一步由您操作：将 CelikPanel 的记录切换到 {to} 上的副本；如果不需要该副本，请将其移除。不会有任何内容自动发生。', // 90e2ceaa
    'pgc.moves.next.switched': '您的应用现在必须连接到 {to}。确认在那里正常工作后，请移除 {from} 上的源；在此之前，您可以切回。', // 8c149f62
    'pgc.moves.next.switched_back': '记录重新指向 {from}。切换之后写入 {to} 的内容只存在于 {to}。请重新切换，或移除副本。', // 5aed77af
    'pgc.moves.action.switch': '切换到副本…', // dcec4adc
    'pgc.moves.action.switch-back': '切回…', // d49a3f83
    'pgc.moves.action.drop-source': '移除源…', // 82444e21
    'pgc.moves.action.drop-copy': '移除副本…', // c8cbeeaf
    'pgc.moves.dialog.switch.title': '将 {database} 切换到 {to} 上的副本？', // 3e908459
    'pgc.moves.dialog.switch.body': '之后，CelikPanel 中 {database} 及其授权用户的记录将指向 {to}：CelikPanel 建立的新连接、数据库工具以及您看到的记录都使用端口 {port}。{from} 上的源会保留，因此您可以切回。应用自身的连接设置由您管理：请在那里将端口改为 {port}。', // 1c41cc6b
    'pgc.moves.dialog.switch-back.title': '将 {database} 切回 {from}？', // c71df229
    'pgc.moves.dialog.switch-back.body': 'CelikPanel 的记录会重新指向 {from}（端口 {port}）。切换之后写入 {to} 上副本的内容不在 {from} 上。副本会保留，直到您将其移除。', // 06cb0291
    'pgc.moves.dialog.drop-source.title': '从 {from} 移除 {database}？', // 81fad51d
    'pgc.moves.dialog.drop-source.body': '这会永久删除 {from} 上的数据库；{to} 上的副本会保留，并成为唯一的一份。只要有任何内容连接到源，此操作就会被拒绝。之后无法再切回。', // 2b37bb20
    'pgc.moves.dialog.drop-copy.title': '移除 {to} 上 {database} 的副本？', // 8018e650
    'pgc.moves.dialog.drop-copy.body': '这会删除 {to} 上的副本；{database} 保留在 {from} 上，即 CelikPanel 的记录所指向的位置。', // dedf1d6c
    'pgc.moves.done.switch': 'CelikPanel 中 {database} 的记录现在指向 {to}（端口 {port}）。请将您应用的端口改为 {port}。', // 39b096a8
    'pgc.moves.done.switch-back': 'CelikPanel 中 {database} 的记录重新指向 {from}（端口 {port}）。', // a3fb33b6
    'pgc.moves.done.drop-source': '{database} 已从 {from} 移除；它现在位于 {to}。', // 501db1c1
    'pgc.moves.sourceChanged': '复制之后，{from} 上的 {database} 又有写入，因此副本不再包含全部内容。未更改任何内容。请移除副本（如果 CelikPanel 的记录指向它，请先切回）。之后，服务器管理员可以在服务器上转移该数据库：在 {to} 上创建其用户和数据库，并以该用户（而不是 postgres）登录，载入数据库的转储。CelikPanel 会继续在数据库所在的集群上管理它；手动创建的数据库在服务器上管理。', // e51363f2
    'pgc.moves.sourceUnknown': '无法证实复制之后 {from} 上的 {database} 是否有写入，因此未更改任何内容。请重试；如果情况不变，请移除副本（如果 CelikPanel 的记录指向它，请先切回）。之后，服务器管理员可以在服务器上转移该数据库：在 {to} 上创建其用户和数据库，并以该用户（而不是 postgres）登录，载入数据库的转储。CelikPanel 会继续在数据库所在的集群上管理它；手动创建的数据库在服务器上管理。', // 69195826
    'pgc.moves.dropSourceChanged': '复制之后，{from} 上的 {database} 又有写入。{wayOn}', // 8fcf1e72
    'pgc.moves.dropSourceUnknown': '无法证实复制之后 {from} 上的 {database} 是否有写入，因此未更改任何内容。请重试；如果情况不变：{wayOn}', // 87db518e
    'pgc.moves.dropSourceWayOn': '副本可能已在使用（切换后 CelikPanel 的记录使用它），并包含此后写入的内容，因此两者都不会移除。请服务器管理员在服务器上比较源和副本，并将只有源才有的内容转移过去；当不再需要源中的任何内容时，在那里移除该数据库（其集群保持运行，直到“移除源”完成记录），然后由“移除源”将其记录下来。', // c7876ebe
    'pgc.moves.done.drop-copy': '{to} 上 {database} 的副本已移除。', // 9c12ed8c
    'pgc.removal.holds': '只要集群中仍有数据库，操作就会被拒绝：{list}。在此期间不会移除任何内容。CelikPanel 记录中的数据库，可以在其域名的“数据库”部分，通过相应卡片上的“导出”保存，然后在那里删除；服务器管理员也可以在服务器上转移数据库：在另一个集群上创建其用户和数据库，以该用户（而不是 postgres）登录并载入数据库的转储，然后在那里移除旧数据库。CelikPanel 的记录会留在数据库原来所在的集群；手动创建的数据库在服务器上管理。', // 544a6659
    'pgc.removal.unknown': '操作被拒绝：集群 {list} 未在运行，因此无法查看其中有哪些数据库。请启动它，然后重新查看。', // 252176d8
    'pgc.mariadb.noSideBySide': '操作系统的软件包不支持 MariaDB 同时运行两个主版本，因此 CelikPanel 不提供第二个 MariaDB，也不提供版本之间的转移；更换 MariaDB 主版本会就地转换数据，因此不提供。', // b95eb94a
    'dashboard.audit.action.postgresql.cluster.port': '更改了 PostgreSQL 集群的端口（{target}）', // 7f0ecbbd
    'dashboard.audit.action.postgresql.cluster.port.failed': '未能更改 PostgreSQL 集群的端口（{target}）', // ee555f73
    'dashboard.audit.action.postgresql.records.port': '将 CelikPanel 的记录设置为 PostgreSQL 集群的端口（{target}）', // 615e7c83
    'dashboard.audit.action.postgresql.database.copy': '将 PostgreSQL 数据库复制到其他集群，并已证实（{target}）', // 9aa8fc80
    'dashboard.audit.action.postgresql.database.copy.failed': '未能将 PostgreSQL 数据库复制到其他集群（{target}）', // 40995af1
    'dashboard.audit.action.postgresql.database.copy.refused': '请求将 PostgreSQL 数据库复制到其他集群；被拒绝，CelikPanel 不再进行此类复制（{target}）', // 431f8a3b
    'dashboard.audit.action.postgresql.database.switch': '将 PostgreSQL 数据库的记录切换到其副本（{target}）', // 7f17302b
    'dashboard.audit.action.postgresql.database.switch.failed': '未能将 PostgreSQL 数据库的记录切换到其副本（{target}）', // 5721b94e
    'dashboard.audit.action.postgresql.database.switch_back': '将 PostgreSQL 数据库的记录切回（{target}）', // eeafcf01
    'dashboard.audit.action.postgresql.database.drop_source': '移除了已转移的 PostgreSQL 数据库的源（{target}）', // 0a7f1b0a
    'dashboard.audit.action.postgresql.database.drop_copy': '移除了 PostgreSQL 数据库的副本（{target}）', // e992cb21
    'dashboard.audit.action.postgresql.database.drop.failed': '转移后未能移除 PostgreSQL 数据库（{target}）', // dcb84ce1
    'life.audit.key.cluster': '集群', // 164cf1ca
    'life.audit.key.database': '数据库', // 3549b002
    'life.audit.key.tables': '数据表', // d98a034f
    'life.audit.key.proved': '已证实', // ad4f0f2a
    'life.audit.key.records': '已更新的记录', // 15ef9382
    'dbconf.checking': '正在从服务器读取 {file}…', // 36dedbe4
    'dbconf.unknown': '无法从服务器读取 {file}，因此未显示其设置，也无法在此保存任何内容。这并不表示文件为空或缺失。未更改任何内容。请重试。', // 9d4be1b3
    'dbconf.files.checking': '正在读取此服务器上 {service} 有哪些配置文件…', // fda53b04
    'dbconf.files.unknown': '无法从服务器读取 {service} 的配置文件，因此未显示任何文件。这并不表示缺少文件。未更改任何内容。请重试。', // 7151f24d
    'dbconf.settingsOf': '{file} 中的设置', // 1eb10d94
    'dbconf.search': '搜索设置', // 255b076d
    'dbconf.noMatch': '没有与“{term}”匹配的设置。', // 00d52645
    'dbconf.noSettings': 'CelikPanel 在 {file} 中没有找到可以显示的设置。可以在“高级：原始文件”下读取和编辑整个文件。', // 2e0ca132
    'dbconf.beforeFirstSection': '第一个分段之前', // de1f262f
    'dbconf.sectionChanged': '{n}项中有{changed}项已更改', // 14670ab0
    'dbconf.setInFile': '在文件中设置 {name}', // ed870f87
    'dbconf.valueOf': '{name} 的值', // 407733fa
    'dbconf.commentedOut': '已注释掉：使用默认值', // 833a5fdc
    'dbconf.changed': '已更改，尚未保存', // 826f2e18
    'dbconf.note': '只有您更改的行会被重写。注释、包含指令以及此界面未显示的所有内容都会原样保留在文件中。', // 56bd6582
    'dbconf.reload': '重新加载文件', // dd1882ac
    'dbconf.stale': '此页面读取之后，{file} 在服务器上发生了变化，因此未保存任何内容。您所做的更改仍显示在下方。请重新加载文件，然后再次进行更改。', // 2819d642
    'dbconf.staleSave': '文件在服务器上发生了变化，因此“保存”不可用。请先重新加载文件。', // 2a4cc855
    'dbconf.saveUnknown': '未收到此次保存的响应，因此 CelikPanel 不清楚文件是否已更改。再次保存之前，请重新加载文件，查看服务器上的内容。', // a8b98dde
    'dbconf.says': '{service} 返回：', // 88758fce
    'dbconf.reloadSaid': '重新加载 {unit} 时报告：', // 3959db03
    'dbconf.notAccepted': '未被接受：', // 1eca68d7
    'dbconf.atLine': '第{line}行：', // fabb3a96
    'dbconf.theService': '该服务', // 7d0818e3
    'dbconf.refused.empty': '未保存任何内容：新内容为空，CelikPanel 不会用空内容替换配置文件。请重新加载文件，然后再次进行更改。', // ee781c3e
    'dbconf.refused.shape': '未保存任何内容：新内容不是 CelikPanel 可以写入的配置文件（大于 1 MB 或包含 NUL 字节）。', // 047d40db
    'dbconf.refused.syntax': '未保存任何内容：您更改或添加的一条规则不被 {service} 接受。请更正下方标出的规则，然后重新保存。', // 961948ad
    'dbconf.refused.daemon': '未更改任何内容：{service} 读取了新文件，但不接受它。请更正其所指出的内容，然后重新保存。', // 664aa585
    'dbconf.refused.lockout': '未保存任何内容：此更改会去除 PostgreSQL 的本地管理员访问，即允许服务器自身的 postgres 账户通过本地套接字连接的规则。CelikPanel 和您自己的控制台都使用它。请在任何可能拒绝它的规则之上保留一条“local all postgres peer”规则，然后重新保存。', // f1d6df6b
    'dbconf.refused.no_validator': '未保存任何内容：在替换当前文件之前用于检查此文件的程序（{name}）无法在此服务器上运行，而 CelikPanel 不会安装无法检查的数据库配置。您仍可以在服务器上直接编辑该文件。', // c74a6896
    'dbconf.refused.other': '未更改任何内容：新文件被拒绝。请更正后重新保存。', // 42f1c62a
    'dbconf.reloadFailed.restored': '更改未保留：{service} 无法使用新文件重新加载，因此 CelikPanel 已放回之前的文件，{service} 正在使用它运行。请更正该设置，然后重新保存。', // cb6be918
    'dbconf.reloadFailed.notRestored': '{service} 无法使用新文件重新加载，CelikPanel 也无法确定已放回之前的文件。下方显示的是服务器上目前的内容。请在服务器上检查该文件，在那里重新加载 {service}，然后重新加载此页面。另一个版本保留在服务器上：', // 283a8a5d
    'dbconf.saved.unchanged': '没有需要保存的内容：服务器上的文件已完全相同。', // d6a760fe
    'dbconf.saved.reloaded': '已保存。{service} 已重新读取该文件。', // c7f51fd1
    'dbconf.saved.restartRequired': '已保存。{service} 检查了该文件并予以接受。{service} 只在启动时读取此文件，因此更改会在下次重启后生效。请在您方便时从此页面顶部重启它。', // 83cc87db
    'dbconf.saved.notRunning': '已保存。{service} 未在运行，因此会在启动时读取该文件。', // 2f957104
    'dbconf.saved.written': '已保存。', // fca046cc
    'dbconf.saved.waitsForRestart': '以下设置只有在 {service} 重启后才会生效：{names}。请在您方便时从此页面顶部重启它。', // cc42d858
    'dbconf.saved.notChecked': 'CelikPanel 无法向 {service} 查询它是否接受文件的每一行。重新加载本身没有报告错误。', // a5fc4ff7
    'dbconf.saved.backup': '之前的文件保留在服务器上：', // 1ea89139
    'dbconf.raw.text': '{file} 的文本', // 2b31f4f1
    'dbconf.hba.title': 'pg_hba.conf 中的访问规则', // 2ab331c9
    'dbconf.hba.none': '此文件中没有访问规则。PostgreSQL 会因此拒绝所有连接。', // f6f49c69
    'dbconf.hba.type': '类型', // baaddf70
    'dbconf.hba.database': '数据库', // fa7fe671
    'dbconf.hba.user': '用户', // b512d97e
    'dbconf.hba.address': '地址', // 56ef8f20
    'dbconf.hba.method': '方法', // 52a0f9b6
    'dbconf.hba.localSocket': '本地套接字', // a5b5a562
    'dbconf.hba.add': '添加规则', // a27cff51
    'dbconf.hba.new': '新规则，尚未保存', // 2e5b5877
    'dbconf.hba.remove': '移除规则 {n}', // 67b658ce
    'dbconf.hba.keep': '保留规则 {n}', // c3f07bfc
    'dbconf.hba.keepShort': '保留', // 183f00f4
    'dbconf.hba.willBeRemoved': '保存时会移除', // a984eb62
    'dbconf.hba.asWritten': '按文件中的写法显示。此界面不会更改或移除它；请在“高级：原始文件”下编辑。', // 882c752a
    'dbconf.hba.order': 'PostgreSQL 使用与连接匹配的第一条规则，因此顺序很重要。新规则会添加到末尾；要将规则放在其他位置，请在“高级：原始文件”下编辑该文件。', // f41d6d41
    'dbconf.hba.incomplete': '保存之前，请填写已更改或新规则的所有字段。', // cef340cb
    'dbconf.target.rule': '规则 {n}（{file} 第{line}行）', // 0da3b928
    'dbconf.target.ruleShow': '显示规则 {n}', // 8c84dcc7
    'dbconf.target.setting': '设置 {name}', // 8be3d29c
    'dbconf.target.settingShow': '显示设置 {name}', // 290c2291
    'dbconf.refused.unchangedDiscard': '服务器上的文件未更改。“放弃更改”会使界面恢复为服务器上的当前文件。', // 19d67114
    'dbconf.reloadFailed.discard': '“放弃更改”会使界面恢复为服务器上目前的文件。', // 0e82854b
    'dbconf.why.hba.type': '“{value}”不是连接类型。请选择 local、host、hostssl 或 hostnossl。', // 0e02e0bb
    'dbconf.why.hba.noDatabase': '缺少数据库。请填写“数据库”：all 表示所有数据库，或填写一个数据库名称。', // fc779435
    'dbconf.why.hba.noUser': '缺少用户。请填写“用户”：all 表示所有用户，或填写一个用户名。', // dd9940bd
    'dbconf.why.hba.noAddress': 'host 规则需要地址。单个地址请写 203.0.113.5/32，网络请写 10.0.0.0/8，或写 all。', // a41eca08
    'dbconf.why.hba.noMask': 'IP 地址需要掩码：单个地址请写 203.0.113.5/32，网络请写 10.0.0.0/8。', // e8622f00
    'dbconf.why.hba.badCidr': '“{value}”中斜杠后的数字不是有效的掩码。IPv4 使用 0 到 32，IPv6 使用 0 到 128；/32 表示一个 IPv4 地址。', // c494772e
    'dbconf.why.hba.hostWithMask': '“{value}”不是带掩码的 IP 地址。请填写带掩码的 IP 地址（203.0.113.5/32），或不含斜杠的主机名。', // 4b18cda6
    'dbconf.why.hba.badMask': '“{value}”不是有效的掩码。请将地址和掩码写在一起，例如 203.0.113.5/32。', // 3b197e4e
    'dbconf.why.hba.maskFamily': '地址和掩码的类型不同：一个是 IPv4，另一个是 IPv6。请填写带掩码的地址，例如 203.0.113.5/32。', // 33c1a570
    'dbconf.why.hba.noMethod': '缺少方法。请选择一种，例如 scram-sha-256。', // 6ea7194b
    'dbconf.why.hba.badMethod': '“{value}”不是 PostgreSQL 认识的认证方法。请从列表中选择一种，例如 scram-sha-256。', // 3e0458c7
    'dbconf.why.hba.peerHost': '“peer”只适用于 local（套接字）规则。对于 host 规则，请选择 scram-sha-256。', // 0b7c65ad
    'dbconf.why.hba.certNoSsl': '“cert”只适用于 hostssl 规则。请将类型改为 hostssl，或选择 scram-sha-256。', // e404e87e
    'dbconf.why.hba.localGss': '“{value}”不适用于 local（套接字）规则。对于 local 规则，请选择 peer 或 scram-sha-256。', // 5b92798e
    'dbconf.why.hba.multiple': '只接受一个值的字段中填写了以逗号分隔的列表。类型、地址和方法各自只能有一个值。', // 9206e4c8
    'dbconf.why.hba.optionFormat': '方法后的“{value}”不是 name=value 形式的选项。请写成 name=value，或将其移除。', // 678e686f
    'dbconf.why.hba.optionName': 'PostgreSQL 没有名为“{value}”的选项。请检查拼写，或将其移除。', // d3ee7385
    'dbconf.why.hba.clientcert': 'clientcert 选项只适用于 hostssl 规则。请将类型改为 hostssl，或移除该选项。', // d0f43581
    'dbconf.why.hba.include': 'include 行只能包含一个文件或文件夹名称。请在其后只写一个名称。', // 176f2b63
    'dbconf.why.hba.sslOff': '当 postgresql.conf 中的 SSL 已停用时，hostssl 规则永远不会匹配。请选择类型 host，或先启用 SSL（ssl = on）。', // 4c5a20d8
    'dbconf.why.setting.unknown': '{service} 没有名为“{value}”的设置。请检查拼写，或取消勾选该设置，将其所在行注释掉。', // d53e378e
    'dbconf.why.setting.invalidValue': '“{value}”不是此设置接受的值。请查看其说明中允许的值，然后重新保存。', // 6ec268b9
    'dbconf.why.setting.needsNumber': '此设置需要数字。请输入数字，如有单位请一并输入（例如 128MB）。', // cf3a08a2
    'dbconf.why.setting.needsBoolean': '此设置需要 on 或 off。请输入 on 或 off。', // 86415297
    'dbconf.why.setting.range': '该值超出此设置接受的范围（{value}）。请输入范围内的值。', // 71b95f13
    'dbconf.why.setting.syntax': '{service} 无法读取该行。包含空格或特殊字符的值需要用单引号括起来，例如 \'%m [%p] \'。', // e9b48093
    'dbconf.why.setting.adjusted': '{service} 不会按所写的内容使用此值，而会改用 {value}。请输入允许范围内的值。', // f429f007
    'dbconf.why.setting.notBoolean': '{service} 不会将此值视为开或关，而会使用 {value}。请输入 ON 或 OFF。', // 4aadf275
    'dbconf.reloadFailed.restored_unit_reload_failed': '更改未保留，已放回之前的文件。{service} 的 systemd 单元使用新文件无法重新加载，使用之前的文件也同样无法重新加载，因此 CelikPanel 直接向 {service} 发出请求：它重新读取了之前的文件，并以您更改之前的设置运行。由于使用之前的文件时重新加载也失败，原因不仅仅是此次更改。请在服务器上运行 sudo systemctl reload {unit} 查看原因并予以更正，然后在此处重新保存更改。', // c90231b4
    'dbconf.reloadFailed.restored_running_unknown': '更改未保留，已放回之前的文件。{service} 的 systemd 单元使用新文件无法重新加载，使用之前的文件也同样无法重新加载，因此 CelikPanel 无法确定 {service} 目前以哪些设置运行：中途失败的重新加载可能已使它读取了新文件。请在服务器上运行 sudo systemctl reload {unit}，更正其报告的问题，然后重新加载此页面。', // 2c959c08
    'err.DATABASE_ENGINE_CREDENTIAL_REFUSED': '{engine} 未接受 CelikPanel 自己的账户，因此未更改任何内容。只有服务器管理员可以解决：请管理员为 {engine} 上的 CelikPanel 账户设置新密码。然后重试。', // e749a4c1
    'err.DATABASE_ENGINE_CREDENTIAL_REFUSED.administrator': '{engine} 未接受 CelikPanel 所保存的自身账户密码，因此未更改任何内容。由您解决：打开“组件 → {engine}”，在“CelikPanel 连接此服务所用的账户”下选择“更多 → 新密码…”（对于其他机器上的引擎，请在那里设置该账户的密码）。然后重试。', // 298c6c13
    'err.DATABASE_ENGINE_CREDENTIAL_REFUSED.action': '打开服务页面', // 32d7052e
    'err.DATABASE_ENGINE_UNREACHABLE': '{engine} 没有响应，因此未更改任何内容。只有服务器管理员可以解决：请管理员启动 {engine}。然后重试。', // 72ff4dbe
    'err.DATABASE_ENGINE_UNREACHABLE.administrator': '{engine} 在其记录的地址上没有响应，因此未更改任何内容。由您解决：在“组件 → {engine}”中启动它（对于其他机器上的引擎，请在那里启动或更正其地址）。然后重试。', // f47f4ffd
    'err.DATABASE_ENGINE_UNREACHABLE.action': '打开服务页面', // 32d7052e
    'err.DATABASE_ENGINE_HOST_REFUSED': '{engine} 已响应，但不允许 CelikPanel 的账户从 CelikPanel 所在的位置登录，因此未更改任何内容。只有服务器管理员可以解决：请管理员在 {engine} 上允许 CelikPanel 的账户从此服务器连接。然后重试。', // 83a66835
    'err.DATABASE_ENGINE_HOST_REFUSED.administrator': '{engine} 已响应，但不允许 CelikPanel 所用的账户从 CelikPanel 的连接地址登录，因此未更改任何内容。请您在 {engine} 自身上解决：允许该账户从此服务器的地址连接（对于此机器上的引擎，如果停用了主机名解析，还需允许 127.0.0.1 和 ::1）。然后重试。', // 409170b5
    'err.DATABASE_DELETE_FAILED': '数据库服务器未删除 {name}，因此未更改任何内容。请重试；如果再次被拒绝，服务器管理员可以在 CelikPanel 的日志中查看原因。', // 8181b7f7
    'err.DATABASE_DELETE_UNCONFIRMED': '未收到响应，因此 {name} 是否已删除尚不清楚。不会自动再次发送任何内容；正在重新读取列表。如果 {name} 仍在列表中，请再次点击“删除”：它会从停止处继续。', // 28c3a6d0
    'err.DATABASE_DELETE_USERS_LEFT': '{name} 已删除，但其用户 {users} 尚未移除，因此它仍在列表中。请再次点击“删除”以完成；如果再次被拒绝，服务器管理员可以在 CelikPanel 的日志中查看原因。', // b360f34b
    'err.DATABASE_DELETE_USERS_LEFT.unknown': '{name} 已删除；关于其用户 {users} 未收到响应，因此是否已移除尚不清楚。在移除之前，它会留在列表中：请再次点击“删除”以完成。', // 8cff59e4
    'err.DATABASE_DELETE_USERS_LEFT.unknown_rights': '{name} 已删除。其用户（{rights}）保留在数据库服务器上；关于移除他们在 {name} 上的权限，未收到响应，因此是否已完成尚不清楚。在完成之前，它会留在列表中：请再次点击“删除”以完成。', // 5541bf5a
    'err.DATABASE_DELETE_USERS_LEFT.unknown_mixed': '{name} 已删除，但其中部分工作未收到响应，因此是否已完成尚不清楚。仍需从数据库服务器移除：{pending}。保留在服务器上，但仍需移除其在 {name} 上的权限：{rights}。在完成之前，它会留在列表中：请再次点击“删除”以完成。', // 807de548
    'err.DATABASE_DELETE_USERS_LEFT.rights': '{name} 已删除。其用户（{users}）保留在数据库服务器上，但他们在 {name} 上的权限尚未能全部移除，因此它仍在列表中。请再次点击“删除”以完成；如果再次被拒绝，服务器管理员可以在 CelikPanel 的日志中查看原因。', // 667f452a
    'err.DATABASE_DELETE_USERS_LEFT.mixed': '{name} 已删除，但暂时仍在列表中。仍需从数据库服务器移除：{pending}。保留在服务器上，但在 {name} 上的权限尚未能全部移除：{rights}。请再次点击“删除”以完成；如果再次被拒绝，服务器管理员可以在 CelikPanel 的日志中查看原因。', // c510c175
    'err.DATABASE_DELETE_USERS_LEFT.sweep': '{name} 已删除，但尚未能从数据库服务器的所有账户中收回涉及它的权限，因此它仍在列表中。请再次点击“删除”以完成；如果再次被拒绝，服务器管理员可以在 CelikPanel 的日志中查看原因。', // a8570091
    'err.DATABASE_DELETE_USERS_LEFT.sweep_unknown': '{name} 已删除；关于从数据库服务器的其他账户中收回涉及它的权限，未收到响应，因此是否已完成尚不清楚。在完成之前，它会留在列表中：请再次点击“删除”以完成。', // fcc63934
    'err.DATABASE_DELETE_USERS_LEFT.exists': '{name} 已删除，但数据库服务器上又出现了同名数据库，是在删除之后创建的（手动、通过还原或由安装程序创建）。CelikPanel 不会删除它，其用户（{users}）也保持原样，因为该数据库可能正在使用他们。在该数据库消失之前，{name} 会留在此列表中：请服务器管理员在数据库服务器上决定如何处理，之后“删除”即可完成。', // 9cb68843
    'err.DATABASE_DELETE_USERS_LEFT.refused': '{name} 已删除。其用户 {refused} 保留在数据库服务器上，因为 CelikPanel 拒绝更改他们（管理员账户、属于其他角色的账户、拥有对象的账户，或无法读取其权限的账户）。{name} 会留在此列表中，直到服务器管理员在数据库服务器上决定如何处理这些账户；之后“删除”即可完成。', // e6170f1f
    'err.DATABASE_DELETE_USERS_LEFT.refused_privileged': '{name} 已删除。其用户 {refused} 保留在数据库服务器上，因为他们在那里拥有管理员权限，CelikPanel 不会更改此类账户。{name} 会留在此列表中，直到服务器管理员在数据库服务器上移除这些账户或收回这些权限；之后“删除”即可完成。', // 55a4433c
    'err.DATABASE_DELETE_USERS_LEFT.refused_member': '{name} 已删除。其用户 {refused} 保留在数据库服务器上，因为他们是另一个 PostgreSQL 角色的成员，而 CelikPanel 创建的数据库用户都不是如此，CelikPanel 不会更改此类账户。{name} 会留在此列表中，直到服务器管理员在数据库服务器上移除这些账户或该成员关系；之后“删除”即可完成。', // 409659a0
    'err.DATABASE_DELETE_USERS_LEFT.refused_owns_objects': '{name} 已删除。其用户 {refused} 保留在数据库服务器上，因为他们在那里拥有数据表或其他对象。{name} 会留在此列表中，直到服务器管理员在数据库服务器上将这些对象交给其他账户或将其移除；之后“删除”即可完成。', // 30ba11a9
    'err.DATABASE_DELETE_USERS_LEFT.refused_unreadable': '{name} 已删除。其用户 {refused} 保留在数据库服务器上，因为无法读取他们在那里拥有的内容，CelikPanel 不会更改无法检查的账户。此情况可能会自行消失：请再次点击“删除”。如果再次被拒绝，{name} 会留在此列表中，直到服务器管理员确认数据库服务器能够响应；之后“删除”即可完成。', // 6db43d20
    'err.DATABASE_DELETE_USERS_LEFT.refused_unsupported_engine': '{name} 已删除。其用户 {refused} 保留在服务器上，因为该服务器运行的是 MySQL 而不是 MariaDB，而 CelikPanel 只管理 MariaDB 上的数据库账户。{name} 会留在此列表中，直到服务器管理员在服务器上直接移除这些账户；之后“删除”即可完成。', // 03f06ec4
    'err.DATABASE_DELETE_UNVERIFIED': '此前删除 {name} 时未收到响应，而数据库服务器上现在有一个同名数据库。CelikPanel 无法判断它是同一个数据库，还是删除之后创建的，因此未删除任何内容。请服务器管理员在数据库服务器上检查；在此之前，“删除”不会更改任何内容。', // 5070a889
    'err.DATABASE_DELETE_UNVERIFIED.administrator': '此前删除 {name} 时未收到响应，而数据库服务器上现在有一个同名数据库。CelikPanel 无法判断它是同一个数据库，还是删除之后创建的，因此未删除任何内容。请在数据库服务器上检查：如果不需要，请在那里将其删除，然后在此处点击“删除”以完成。如果必须保留，请不要改动；在它消失之前，“删除”不会更改任何内容。', // 6f35c9fc
    'err.DATABASE_ENGINE_BUSY': '此数据库服务器上正在进行另一项数据库更改，因此未更改任何内容。请稍后重试。', // e9f10007
    'err.DATABASE_DELETE_RECORDS_LEFT': '{name} 已从数据库服务器删除，但 CelikPanel 中的相关记录尚未移除，因此它仍在列表中。请再次点击“删除”以完成；无需其他操作。', // e54c1380
    'dbconf.localAuth.pending': '此 PostgreSQL 的本地登录尚未受到检查（{path}）。CelikPanel 会自动进行更改；之后，通过本地套接字登录时，其管理员只能以自己的系统账户登录，其他数据库用户都需要使用密码。', // 36f7054e
    'dbconf.localAuth.changed': '自 {since} 起，此 PostgreSQL 的本地登录需要密码：通过本地套接字登录时，其管理员 {admin} 只能以 {admin} 系统账户登录（sudo -u {admin} psql），其他数据库用户都需要使用密码。请服务器管理员以该系统账户运行此前以 {admin} 登录的任务，并为其他无密码登录的任务或程序提供相应用户的密码。', // 836fdd99
    'dbconf.localAuth.failed': '此 PostgreSQL 的本地登录尚未受到检查：CelikPanel 未更改 {path}，它保持原样。', // 9f9af3c0
    'dbconf.localAuth.reason.pg_down': 'PostgreSQL 未在运行。', // 34da5648
    'dbconf.localAuth.replaced': '此 PostgreSQL 的本地登录可能尚未受到检查：CelikPanel 已替换 {path}，并在旁边保留了之前的文件。', // d1f4d3cc
    'dbconf.localAuth.reason.pg_answer': 'PostgreSQL 未说明其密码的保存方式，或哪个用户是其管理员。', // 23f49081
    'dbconf.localAuth.reason.socket_sessions': '发现有程序通过本地套接字以下列用户登录：{names}（首次为 {day}）。更改之后，这些用户在那里也必须提供密码：请检查每个程序的设置中是否有相应用户的密码（或使用密码通过 localhost 连接），然后点击该按钮。已打开的连接会保持连接。', // 4eafdb19
    'dbconf.localAuth.reason.not_loaded': 'PostgreSQL 尚未确认已读取新文件。如果它已停止，请在上方启动。', // 07e19811
    'dbconf.localAuth.reason.nopassword_roles': '以下数据库用户可以无密码登录，或使用已过期的密码登录：{names}。请在“数据库”中为每个用户设置密码（对于“数据库”中未列出的用户：以 postgres 系统账户执行 ALTER ROLE name PASSWORD \'…\' VALID UNTIL \'infinity\'）或将其移除，然后点击“重试”。', // ba4622c3
    'dbconf.localAuth.reason.record_password': 'CelikPanel 为以下账户保存的密码与 PostgreSQL 中的不一致：{names}。请在此页面的“CelikPanel 连接此服务所用的账户”中，对每个相应的行选择“更多 → 新密码…”（如果某行的账户不是 CelikPanel 的账户，例如 postgres，则该行之后会使用 CelikPanel 自己的账户），然后点击“重试”。', // 85ed1745
    'dbconf.localAuth.reason.record_socket': '以下账户通过本地套接字以 PostgreSQL 管理员身份登录，而更改之后只有其系统账户可以这样做：{names}。请在此页面的“CelikPanel 连接此服务所用的账户”中，对每个相应的行选择“更多 → 新密码…”（之后会使用 CelikPanel 自己的账户），然后点击“重试”。', // a0a280cd
    'dbconf.localAuth.reason.admin_role': 'PostgreSQL 的管理员角色是 {names}，而不是 postgres，因此 CelikPanel 不会自动更改此集群的本地登录规则；请服务器管理员自行设置。', // 450b00d0
    'dbconf.localAuth.reason.panel_account': 'CelikPanel 未能先在此 PostgreSQL 上开通自己的账户，而之后需要使用该账户。请在此页面的“CelikPanel 连接此服务所用的账户”中开通（那里会说明受阻原因），然后点击“重试”。', // f3f134c4
    'dbconf.localAuth.reason.write_failed': '无法写入该文件。请服务器管理员检查磁盘和该文件，然后点击“重试”。', // 38e406fb
    'dbconf.localAuth.more': ' 以及另外{count}个', // 189cabd3
    'dbconf.localAuth.auto': 'CelikPanel 会在一小时内自动重试。', // 1106bb48
    'dbconf.localAuth.owner': '{path} 中的规则与 CelikPanel 所设置的不同，第{line}行仍允许未经检查的本地登录，因此 CelikPanel 将该文件留给您处理。', // ca8acce4
    'dbconf.localAuth.owner_restored': '此 PostgreSQL 的本地登录再次变为不受检查：{path} 中是 PostgreSQL 最初写入的规则；CelikPanel 曾更改过一次，现在保持您恢复后的样子。', // 1e2978df
    'dbconf.localAuth.fix': '请在此页面的“访问规则”中，将“local all {admins} peer”一行放在最前，将每个“trust”行改为使用密码的方法（“scram-sha-256”；如果数据库用户仍使用旧格式的密码，则为“md5”），然后保存；此通知随后会消失。', // e5b5e371
    'dbconf.localAuth.unknown.pg_down': '无法检查本地登录：PostgreSQL 未在运行，而 {path} 中的规则只有它才能判断。请在上方启动 PostgreSQL；打开此页面时会重新读取。', // ac2df8ff
    'dbconf.localAuth.unknown.unreadable': '无法检查本地登录：无法读取 {path}。请服务器管理员确认它是普通文件，然后重新打开此页面。', // 03bbc903
    'dbconf.localAuth.unknown.record': '无法检查本地登录：无法读取 CelikPanel 关于该更改的记录 {path}。请服务器管理员将其移到别处；之后 CelikPanel 会在一小时内重新判断该文件。', // 746a91a2
    'dbconf.localAuth.unknown.refused_line': '无法检查本地登录：PostgreSQL 不接受 {path} 的第{line}行，因此仍在使用之前读取的规则。请在此页面的“访问规则”中更正该行并保存。', // 72e00aed
    'dbconf.localAuth.unknown.other': '无法检查本地登录。请重新打开此页面；详情见活动记录。', // 135d6a10
    'dbconf.localAuth.retry': '重试', // d8b8392e
    'dbconf.localAuth.changeNow': '立即进行更改', // 53080752
    'dbconf.localAuth.progress': 'PostgreSQL 的本地登录', // 72e40d23
    'dbconf.localAuth.done': 'PostgreSQL 的本地登录现在需要使用系统账户或密码。', // 91275566
    'dbconf.localAuth.notDone': '更改尚未完成；此页面顶部的一行会说明原因。', // 45535e1d
    'dashboard.audit.action.postgresql.local_auth.changed': '使 PostgreSQL 的本地登录需要密码：通过本地套接字登录时，其管理员 {target} 只能以 {target} 系统账户登录，其他用户都需要使用密码；此前以 {target} 登录的任务应以该系统账户运行，其他无密码的任务需要相应用户的密码', // fca77ca7
    'dashboard.audit.action.postgresql.local_auth.failed': '未能使 PostgreSQL 的本地登录需要系统账户或密码', // e593495f
    'dashboard.audit.action.mariadb.first_run_defaults.removed': '移除了 MariaDB 首次启动时创建的无名称示例账户和示例数据库授权', // 1d8f314d
    'dashboard.audit.action.mariadb.first_run_defaults.removed_test_used': '移除了 MariaDB 的示例账户和示例授权；数据库 {target} 中有数据表，其用户现在需要单独的授权', // c92ad4c3
    'dashboard.audit.action.mariadb.first_run_defaults.failed': '未能全部移除 MariaDB 首次启动时创建的示例账户和示例数据库授权', // 6b327cd1
    'dbenc.fact': '文本：{encoding}', // 4eb1d6b1
    'dbenc.title.unchecked': '此数据库中的文本未经检查即保存（{encoding}）', // 7a282711
    'dbenc.title.limited': '此数据库无法保存所有语言的字母（{encoding}）', // 84b0098e
    'dbenc.why.unchecked': '英文以外的字母（ç、ğ、ı、ş 以及其他所有语言的字母）以原始字节保存，未经检查，因此排序、搜索以及转到其他服务器时可能出错。', // 1fbe0977
    'dbenc.why.limited': '它创建时采用 {encoding} 编码，该编码无法容纳许多字母，土耳其语的 ğ、ı 和 ş 就在其中。', // 316a5c51
    'dbenc.who.manager': '管理此域名数据库的人员', // f3381c1a
    'dbenc.next': '如果其中还没有内容，请将其删除并重新创建。如果已有数据，请点击此卡片上的“复制”：副本会采用 UTF-8 并包含所有数据。请将网站的数据库设置指向副本，检查网站，然后删除此数据库。', // 32259ad4
    'dbenc.then': '复制时会检查每个字母。如果遇到不是有效 UTF-8 的文本而停止，则不会更改任何内容，此数据库保持原样；需要先将该文本转换为 UTF-8。新数据库始终采用 UTF-8 创建。', // b5c42127
    'dashboard.audit.action.database.limits.apply_again': '将数据库限制重新应用到此前未覆盖的数据库用户', // 97eec0f4
    'err.DB_IMPORT_SITE_MEMORY': '文件未载入：由于网站达到内存限制，载入已停止（常见原因是文件中有非常大的语句；网站自身的程序也共用该限制）。数据库已从之前创建的保险副本恢复，因此与原来一样。由谁处理：您的服务商，由其设置此网站的限制。下一步：请服务商提高网站的内存限制，或将文件拆分为较小的语句；然后重新启动导入（文件会从头载入）。', // 139dfa1a
    'err.DB_IMPORT_SITE_MEMORY.admin': '文件未载入：由于网站达到内存限制，载入已停止（常见原因是文件中有非常大的语句；网站自身的程序也共用该限制）。数据库已从之前创建的保险副本恢复，因此与原来一样。由谁处理：您（管理员）。下一步：在网站页面或其套餐中提高内存限制，或将文件拆分为较小的语句；然后重新启动导入（文件会从头载入）。', // ebb0527a
    'err.BACKUP_RESTORE_SITE_MEMORY': '备份未还原：由于网站达到内存限制，其数据库的载入已停止（网站自身的程序也共用该限制）。还原之前创建的保险副本已重新加载数据库。由谁处理：您的服务商，由其设置此网站的限制。下一步：请服务商提高网站的内存限制，然后重新还原此备份。', // 3b87442f
    'err.BACKUP_RESTORE_SITE_MEMORY.admin': '备份未还原：由于网站达到内存限制，其数据库的载入已停止（网站自身的程序也共用该限制）。还原之前创建的保险副本已重新加载数据库。由谁处理：您（管理员）。下一步：在网站页面或其套餐中提高内存限制，然后重新还原此备份。', // 1fff7044
    'pnow.dbtools_server_owner_config.title': '数据库工具的本地服务器文件在 CelikPanel 之外被更改', // f3cbb2b1
    'pnow.dbtools_server_owner_config.body': '{domain} 在 CelikPanel 之外被更改。CelikPanel 不管理该文件，也不会将其密钥写入其中，因此此服务器上的其他账户能否访问工具的本地服务器取决于该文件。只要该文件允许面板进入，工具就会继续通过面板打开：无需密钥，或者在文件仍按 CelikPanel 自己的形式要求密钥时，使用 CelikPanel 的密钥。请服务器所有者选择以下两种方式之一：删除该文件，然后在每个工具的“管理”窗口中重新选择其 PHP 版本（CelikPanel 会写入自己的形式，只响应面板），并点击“重试”；或保持该文件不变。', // 9ca58281
    'pnow.dbtools_server_owner_config.action': '重试', // d8b8392e
    'pnow.dbtools_server_owner_config.confirm': 'CelikPanel 会重新读取 {domain}，不更改其中任何内容。当该文件消失或恢复为 CelikPanel 自己的形式时，此行会消失。', // 5c9ff277
    'pnow.dbtools_server_key.title': '无法使用数据库工具的密钥文件', // 0f64af53
    'pnow.dbtools_server_key.body': '{domain} 不是 CelikPanel 写入的形式，因此 CelikPanel 不使用它，也不会用它写入任何内容。CelikPanel 读取到的情况以及目前对工具的影响：{other}。请服务器所有者删除该文件，然后点击“重试”：CelikPanel 会生成新密钥，并用它写入工具的文件。', // cb59bced
    'pnow.dbtools_server_key.action': '重试', // d8b8392e
    'pnow.dbtools_server_key.confirm': '密钥文件缺失时，CelikPanel 会生成密钥，用它写入数据库工具的文件，检查 nginx 的配置，并平滑重新加载 nginx（网站继续运行）。如果任何一步被拒绝，都会放回之前的文件。', // 89e4e905
    'pnow.dbtools_server_key_write.title': 'CelikPanel 无法写入数据库工具的密钥文件', // 3e5eda31
    'pnow.dbtools_server_key_write.body': 'CelikPanel 无法写入 {domain}。系统返回的内容以及目前对工具的影响：{other}。请服务器所有者释放磁盘空间，或使 /etc/celikpanel 可写，然后点击“重试”。', // c8dc7d59
    'pnow.dbtools_server_key_write.action': '重试', // d8b8392e
    'pnow.dbtools_server_key_write.confirm': 'CelikPanel 会重新写入密钥文件，再用它写入数据库工具的文件，检查 nginx 的配置，并平滑重新加载 nginx（网站继续运行）。如果任何一步被拒绝，都会放回之前的文件。', // 0eaa38b7
    'pnow.dbtools_server_nginx_owner.title': 'nginx 不接受其配置，因此未更改数据库工具的服务器', // 2a283b53
    'pnow.dbtools_server_nginx_owner.body': 'nginx 不接受其配置，原因不在数据库工具的文件中，因此 CelikPanel 未更改工具的服务器：{other}。请服务器所有者修复该文件，然后点击“重试”。', // 9e27cb29
    'pnow.dbtools_server_nginx_owner.action': '重试', // d8b8392e
    'pnow.dbtools_server_nginx_owner.confirm': 'CelikPanel 会重新读取 nginx 的配置；当 nginx 接受该配置时，会用密钥写入数据库工具的文件，进行检查，并平滑重新加载 nginx（网站继续运行）。如果任何一步被拒绝，都会放回之前的文件。', // a46d50a1
    'pnow.dbtools_server_failed.title': '数据库工具的本地服务器尚未做到只响应面板', // 0363636b
    'pnow.dbtools_server_failed.body': '{domain} 未按要求只响应面板的密钥。CelikPanel 发现的情况：{other}。请管理员点击“重试”：在需要更改的地方，CelikPanel 会用密钥重新写入该文件；如果 nginx 尚未加载该文件，则会重新加载一次 nginx；写入失败时会放回之前的文件。如果问题仍然存在，请服务器管理员使用 sudo nginx -t 检查 nginx。', // 75ca5b40
    'pnow.dbtools_server_failed.action': '重试', // d8b8392e
    'pnow.dbtools_server_failed.confirm': 'CelikPanel 会用密钥重新写入数据库工具的文件，检查 nginx 的配置，并平滑重新加载 nginx（网站继续运行）；工具必须能够使用该密钥响应。如果任何一步被拒绝，都会放回之前的文件。', // 9a290b62
    'dashboard.audit.action.dbtools.server.keyed': '将数据库工具的本地服务器设置为只响应面板', // dd70c803
    'dashboard.audit.action.dbtools.server.failed': '未能将数据库工具的本地服务器设置为只响应面板', // eedfc7ed
    'component.phpTool.cause.key_refused': '工具的本地 Web 服务器拒绝了其磁盘文件自身所要求的密钥，说明 nginx 运行的配置与该文件不同；请服务器管理员使用 sudo nginx -t 检查，并重新加载 nginx（sudo systemctl reload nginx），以加载该文件', // 5f6d0c85
    'component.phpTool.cause.tools_listener': '在工具的本地地址 127.0.0.1:8306 上响应的不是此服务器自己的 nginx（或无法判断），因此 CelikPanel 未向其发送工具的密钥；请服务器管理员查看端口 8306 上监听的程序（sudo ss -ltnp），将其停止，并确保 nginx 正在运行', // 817c4edb
    'domains.deletionGuide.journalUnknown.why': '该域名已从此服务器的 DNS 中移除；辅助 DNS 服务器是否也已移除尚未确认，因为此服务器未能完成上一次检查。', // f612b67b
    'domains.deletionGuide.journalUnresolved.why': '该域名已从此服务器的 DNS 中移除，但此服务器用于确认辅助 DNS 服务器也已移除该域名的记录，处于 CelikPanel 无法自行处理的状态。', // 35915708
    'domains.deletionGuide.proofTimeout.why': '该域名已从此服务器的 DNS 中移除；辅助 DNS 服务器是否也已移除尚未确认，因为检查未能及时完成。', // ed077406
    'domains.deletionGuide.catchingUp.why': '该域名已从此服务器的 DNS 中移除；辅助 DNS 服务器尚未同步。', // 1a100013
    'domains.deletionGuide.who.nobody': '您无需任何操作。', // 15a66d60
    'domains.deletionGuide.who.youAdministrator': '您（此服务器的管理员）。', // f7e41e5d
    'domains.deletionGuide.who.administrator': '此服务器的管理员。', // 7632b533
    'domains.deletionGuide.journalUnresolved.next': '请将“详情”下两条命令的输出发送给 CelikPanel 技术支持，并且不要自行删除这些文件。', // 492c3a07
    'domains.deletionGuide.journalUnresolved.nextWindow': '请打开“域名”顶部等待提示中的“详情”，将其中显示的两条命令的输出发送给 CelikPanel 技术支持；不要自行删除这些文件。', // ec9a7468
    'domains.deletionGuide.journalUnresolved.nextOther': '请告知此服务器的管理员（您的托管服务商）；您无需任何操作。', // 93da557a
    'domains.deletionGuide.stuck.nextOther': '如果情况持续，请告知此服务器的管理员（您的托管服务商）。', // 6e47c2a1
    'domains.deletionGuide.stopped.next': '请使用“详情”下的命令读取 CelikPanel Agent 的日志，并解决其中指出的问题。', // 3e3a358e
    'domains.deletionGuide.stopped.nextWindow': '请打开“域名”顶部等待提示中的“详情”，使用其中显示的命令读取 CelikPanel Agent 的日志，并解决其中指出的问题。', // f56c3c80
    'domains.deletionGuide.then.at': 'CelikPanel 会在大约 {time} 自动重新检查；确认之后，删除会自动完成。', // f255a00f
    'domains.deletionGuide.then.now': 'CelikPanel 正在重新检查；确认之后，删除会自动完成。', // 1ddf8946
    'domains.deletionGuide.then.soon': 'CelikPanel 会在几分钟内自动重新检查；确认之后，删除会自动完成。', // 944981f1
    'domains.deletionGuide.then.stuck': 'CelikPanel 每5分钟检查一次；原因消除后，删除会自动完成。', // 4151c530
    'domains.deletionGuide.then.person': 'CelikPanel 不再每隔几分钟检查此项。记录处理好之后，在此域名所在行选择“更多 → 重试此删除”，即可继续同一次删除。', // d4d30c6a
    'domains.deletionGuide.then.personOther': 'CelikPanel 不再每隔几分钟检查此项；此服务器的管理员处理好之后，删除会从停止处继续。', // 945153c9
    'domains.deletionGuide.then.stopped': 'CelikPanel 对此步骤的自动检查已结束。原因消除后，在此域名所在行选择“更多 → 重试此删除”，即可继续同一次删除。', // c4c3d969
    'domains.deletionGuide.then.stoppedOther': 'CelikPanel 对此步骤的自动检查已结束；此服务器的管理员解决原因后，删除会继续。', // ff313a0f
    'domains.deletionGuide.then.stoppedSupport': 'CelikPanel 对此步骤的自动检查已结束，在辅助服务器同步期间，此页面不提供重试；原因解决后，CelikPanel 技术支持会协助继续删除。', // aaed2bfb
    'domains.deletionGuide.stepNote.person': '正在等待此服务器的管理员处理。', // fb6a0f58
    'domains.deletionGuide.details': '详情', // 45989de4
    'domains.deletionGuide.journalUnknown.details': '为了确认辅助 DNS 服务器的情况，此服务器保留一条检查记录，每次检查使用一次。上一次检查未能完成该记录；下一次检查会新建一条，并完成此前检查中途留下的记录变更。如果检查一直卡住，请服务器管理员使用以下命令读取 CelikPanel Agent 的相关日志：', // c84b2e0d
    'domains.deletionGuide.journalUnresolved.details': '为了确认辅助 DNS 服务器的情况，此服务器保留一条检查记录（/var/lib/celikpanel-agent-private 中名称包含 dns-peer 的文件）。对于此前检查中途留下的记录变更，CelikPanel 会自动完成；但此处发现的并非此类变更，因此这些文件保持原样以供查看。请服务器管理员在此服务器上运行以下两条命令，并发送其输出：', // 6594664c
    'domains.deletionGuide.proofTimeout.details': '如果检查卡住约一刻钟，服务器管理员会收到通知。可使用以下命令读取 CelikPanel Agent 的相关日志：', // d0d195db
    'domains.deletionGuide.catchingUp.details': '如果情况持续约一刻钟，服务器管理员会收到通知。辅助 DNS 服务器必须已开机，并能通过 TCP 端口 53 连接到此服务器。可使用以下命令读取 CelikPanel Agent 的相关日志：', // 0ad263dc
    'domains.deletionGuide.finishRetry.title': '尚未完成：上一次尝试未成功', // 5ad61bc0
    'domains.deletionGuide.finishRetry.why': '此域名已从 DNS 中移除，但上一次尝试完成其余删除工作（其证书和在面板中的条目）未成功，因此它仍在列表中。此服务器会自动重试。', // 1d9f49ea
    'domains.deletionGuide.finishRetry.step': '已确认从 DNS 中移除；上一次尝试移除证书并完成删除未成功。此服务器会自动重试。', // fa665279
    'domains.deletionGuide.finishRetry.failures': '连续未成功的尝试次数：{n}。', // 6085a1ea
    'domains.deletionGuide.finishRetry.next': '下一次尝试：{time}。', // 2f61aaff
    'domains.deletionGuide.finishRetry.admin': '在下一次尝试之前，无需任何人处理。如果仍然失败，请在面板日志中查看原因（sudo journalctl -u celikpanel-panel | grep "finishing the deletion"），予以解决，然后使用“重试此删除”，它也会立即尝试。', // 6ee13ff6
    'domains.deletionGuide.finishRetry.other': '在下一次尝试之前，无需任何人处理。如果仍然失败，请联系您的服务商（此服务器的管理员），由其在服务器上查找原因。', // 6cd180cf
    'domains.deletionGuide.peerNoAnswer.why': '该域名已从此服务器的 DNS 中移除；辅助 DNS 服务器未响应此服务器的检查（可能已关机、正在重启或无法连接），因此尚未确认那里是否也已移除。', // 7901f6c7
    'domains.deletionGuide.peerRefused.why': '该域名已从此服务器的 DNS 中移除；辅助 DNS 服务器响应了此服务器的检查，但未确认其也已移除该域名。', // 5e1c94c7
    'domains.deletionGuide.peerSetup.why': '该域名已从此服务器的 DNS 中移除；目前还无法检查辅助 DNS 服务器是否也已移除，因为此服务器尚未设置用于检查它的访问权限。', // 23bcd2f7
    'domains.deletionGuide.peerAccessChanged.why': '该域名已从此服务器的 DNS 中移除；此服务器用于检查辅助 DNS 服务器的访问权限已发生变化或无法信任，因此尚未确认那里是否也已移除。', // e545f1ad
    'domains.deletionGuide.peerNotRemoved.why': '该域名已从此服务器的 DNS 中移除，但辅助 DNS 服务器的响应未表明其也已移除该域名。', // bfe0ada0
    'domains.deletionGuide.evidenceChanged.why': '该域名已从此服务器的 DNS 中移除，但在确认移除期间，此服务器或辅助 DNS 服务器的 DNS 发生了变化，因此 CelikPanel 暂不予以确认。', // 6ee85f6e
    'domains.deletionGuide.transferRefused.why': '该域名已从此服务器的 DNS 中移除；辅助 DNS 服务器不允许其自身的检查读取此服务器的域名列表，因此尚未确认那里是否也已移除。', // 543c70f1
    'domains.deletionGuide.internal.why': '该域名已从此服务器的 DNS 中移除，但此服务器无法运行自己对辅助 DNS 服务器的检查；没有人更改任何内容，DNS 应答不受影响。', // df74c47e
    'domains.deletionGuide.peerRefused.who': '您，或管理辅助 DNS 服务器的人员。', // 7b91b9d8
    'domains.deletionGuide.peerSetup.who': '您（此服务器的管理员）。', // f7e41e5d
    'domains.deletionGuide.peerAccessChanged.who': '您（此服务器的管理员）。', // f7e41e5d
    'domains.deletionGuide.peerNotRemoved.who': '您，或管理辅助 DNS 服务器的人员。', // 7b91b9d8
    'domains.deletionGuide.evidenceChanged.who': '您（此服务器的管理员）。', // f7e41e5d
    'domains.deletionGuide.transferRefused.who': '您，或管理辅助 DNS 服务器的人员。', // 7b91b9d8
    'domains.deletionGuide.internal.who': '您（此服务器的管理员）。', // f7e41e5d
    'domains.deletionGuide.peerRefused.next': '请在辅助 DNS 服务器上，检查其 DNS 服务是否正在运行，以及是否仍允许此服务器的检查。', // d8d8c981
    'domains.deletionGuide.peerSetup.next': '请在此服务器上打开“服务器设置”：那里会说明为何尚未设置对辅助 DNS 服务器的访问权限，以及如何完成设置。', // 3546aef4
    'domains.deletionGuide.peerAccessChanged.next': '如果两台服务器之间的访问权限曾被手动更改，请重新设置；CelikPanel 的设置绝不会替换已存在的访问权限（步骤见“域名”中等待提示的“详情”）。', // a198e76a
    'domains.deletionGuide.peerNotRemoved.next': '请在辅助 DNS 服务器上，检查其 DNS 服务是否正在运行，以及是否已获取此服务器最新的域名列表。', // d56d1ff6
    'domains.deletionGuide.evidenceChanged.next': '请先完成您或他人正在对此服务器的 DNS 进行的任何更改，然后在此域名所在行选择“更多 → 重试此删除”，以继续同一次删除。', // 3e621f3a
    'domains.deletionGuide.transferRefused.next': '请在辅助 DNS 服务器的 DNS 设置中允许此传送（确切的设置见“域名”中等待提示的“详情”）。', // 618e143d
    'domains.deletionGuide.internal.next': '请将 CelikPanel Agent 的日志发送给 CelikPanel 技术支持（命令见“域名”中等待提示的“详情”）。', // 2f62ef1e
    'domains.deletionGuide.then.answer.at': 'CelikPanel 会在大约 {time} 自动重新检查；辅助 DNS 服务器响应后，删除会自动完成，无需点击任何按钮。', // 1b5ccb82
    'domains.deletionGuide.then.answer.now': 'CelikPanel 正在重新检查；辅助 DNS 服务器响应后，删除会自动完成，无需点击任何按钮。', // 204ce903
    'domains.deletionGuide.then.answer.soon': 'CelikPanel 会在几分钟内自动重新检查；辅助 DNS 服务器响应后，删除会自动完成，无需点击任何按钮。', // ee042177
    'domains.deletionGuide.then.fix.at': 'CelikPanel 会在大约 {time} 自动重新检查，此后每隔几分钟检查一次；问题解决后，删除会自动完成，无需点击任何按钮。', // 66720aea
    'domains.deletionGuide.then.fix.now': 'CelikPanel 正在重新检查，此后每隔几分钟检查一次；问题解决后，删除会自动完成，无需点击任何按钮。', // f6317601
    'domains.deletionGuide.then.fix.soon': 'CelikPanel 会在几分钟内自动重新检查，此后每隔几分钟检查一次；问题解决后，删除会自动完成，无需点击任何按钮。', // 1375006f
    'domains.deletionGuide.peerNoAnswer.details': '此服务器通过 SSH 检查辅助 DNS 服务器（除非另有更改，否则为端口 22）：连接被拒绝、未能建立，或未及时得到响应。如果情况持续约一刻钟，服务器管理员会收到通知。可使用以下命令读取 CelikPanel Agent 的相关日志：', // 6caa8a52
    'domains.deletionGuide.peerRefused.details': '使用已登记的密钥通过 SSH 访问的辅助 DNS 服务器检查工具作出了响应，但未确认移除（主机密钥不同、密钥被拒绝，或工具报告了原因）。可使用以下命令读取 CelikPanel Agent 的相关日志：', // 2f5652be
    'domains.deletionGuide.peerSetup.details': '如果两台 CelikPanel 服务器通过初始设置的加入代码建立连接，初始设置会自动设置此访问权限。否则，请两台服务器的管理员使用所有者工具 dns-peer-enroll 设置一次（在此处运行 primary-prepare，在辅助服务器上运行 secondary-install 和 secondary-host-key，然后在此处运行 primary-activate）。可使用以下命令读取 CelikPanel Agent 的相关日志：', // 7cd4d7c8
    'domains.deletionGuide.peerAccessChanged.details': '此服务器用于检查辅助服务器的密钥或辅助服务器的身份与设置时不同，或者出现了另一个检查访问权限。dns-peer-enroll primary-status 可显示相关情况；primary-revoke 会将其搁置（DNS 复制继续运行），然后按首次设置的步骤重新设置。可使用以下命令读取 CelikPanel Agent 的相关日志：', // 8ec589e7
    'domains.deletionGuide.peerNotRemoved.details': '辅助 DNS 服务器自身的 DNS 状态未显示已删除的区域不存在（已加载的区域或传送状态）。可使用以下命令读取 CelikPanel Agent 的相关日志：', // e49ef642
    'domains.deletionGuide.evidenceChanged.details': 'CelikPanel 在确认移除时进行的某项比较，在此服务器上发现了不同的证据；CelikPanel 绝不会在出现此类变化时自行操作。可使用以下命令读取 CelikPanel Agent 的相关日志：', // b108c7dc
    'domains.deletionGuide.transferRefused.details': '辅助 DNS 服务器的 named 拒绝了对此服务器目录区域的本地（回环）传送。请在辅助服务器的 named 配置中，将 127.0.0.1 和 ::1 添加到目录区域的 allow-transfer，并重新加载 named；如果辅助服务器由 CelikPanel 设置，CelikPanel 下次写入其 DNS 配置时会自动加入。可使用以下命令读取 CelikPanel Agent 的相关日志：', // 3c948194
    'domains.deletionGuide.internal.details': '此服务器检查的某项内部前提条件未满足（例如其 DNS 程序记录无法选择目录检查）；在 CelikPanel 更新修复此问题之前，重新检查没有帮助，更新之后删除会自动完成。可使用以下命令读取 CelikPanel Agent 的相关日志：', // f03c4916
    'domains.deletionGuide.evidenceChanged.then': '在此服务器的 DNS 可能被手动更改期间，CelikPanel 不会自动检查此项；选择“更多 → 重试此删除”会从停止处继续。', // ca3f2228
    'domains.deletionGuide.peerHostKeyChanged.why': '该域名已从此服务器的 DNS 中移除，但辅助 DNS 服务器响应时使用的身份与此服务器所知的不同，因此不受信任，也未确认那里是否已移除。', // 46402a8b
    'domains.deletionGuide.peerHostKeyChanged.who': '您（此服务器的管理员）。', // f7e41e5d
    'domains.deletionGuide.peerHostKeyChanged.next': '请查明辅助 DNS 服务器是否确实被重新安装或更换了密钥；只有确实如此时，才重新设置检查访问权限（步骤见“域名”中等待提示的“详情”）。如果并非如此，请将其视为安全问题。', // f6816ac0
    'domains.deletionGuide.peerHostKeyChanged.details': '辅助服务器的 SSH 主机密钥不是已固定的密钥。确认重新安装或更换密钥之后：在此处运行 dns-peer-enroll primary-revoke（只搁置此检查访问权限；DNS 复制继续运行），然后按首次设置的步骤操作：在此处运行 primary-prepare，在辅助服务器上运行 secondary-install 和 secondary-host-key（如果旧通道仍在，请先在那里运行 secondary-revoke），在此处运行 primary-activate；如果辅助服务器使用 PowerDNS，请添加 --engine pdns。可使用以下命令读取 CelikPanel Agent 的相关日志：', // ac20a125
    'domains.deletionGuide.catchingUp.stuckNext': '请检查辅助 DNS 服务器是否已开机，并能连接到此服务器。', // f67737da
    'domains.deletionGuide.peerNoAnswer.stuckNext': '请检查辅助 DNS 服务器是否已开机，以及此服务器能否连接到它。', // 0ef1a1db
    'domains.deletionGuide.proofTimeout.stuckNext': '请检查是否有任务使此服务器处于忙碌状态（处理器或磁盘）；如果没有，请将 CelikPanel Agent 的日志发送给 CelikPanel 技术支持（命令见“域名”中等待提示的“详情”）。', // 0316215b
    'domains.deletionGuide.journalUnknown.stuckNext': '请将 CelikPanel Agent 的日志发送给 CelikPanel 技术支持（命令见“域名”中等待提示的“详情”）。', // 2f62ef1e
    'holding.title': '删除后的残留', // 8c8d9e96
    'holding.intro': '已删除域名和邮箱的邮件及其每夜副本，以及已删除域名在此服务器上的备份，会在此保留30天，然后删除。删除某项邮件时，也会删除其每夜副本。远程备份不受影响。', // 60a57e3d
    'holding.checking': '正在读取删除后的残留…', // b074af67
    'holding.unread': '无法读取列表；这并不表示列表为空。未更改任何内容。', // 99be8f08
    'holding.empty': '没有保留任何删除后的残留。', // f568c7b5
    'holding.summary': '项目：{n}，共 {size}；最早的一项将于 {date} 删除', // 6912d5bc
    'holding.row': '{size}；保留至 {date}，然后删除', // f455a5d0
    'holding.sizeUnknown': '大小尚不清楚', // 454b872c
    'holding.what.mail': '{domain} 的邮件', // 4d8c7b7a
    'holding.what.mailbox': '{mailbox} 的邮件', // 2b1bf968
    'holding.what.nights': '{owner} 的每夜邮件副本（{n}）', // dcb56cea
    'holding.what.backups': '{domain} 的备份（文件：{n}）', // 6460a1ca
    'holding.domainUnknown': '已删除的域名（#{id}）', // 4427f8be
    'holding.removeNow': '立即删除…', // 3fa35ddd
    'holding.removeAll': '立即全部删除…', // ad45e4f9
    'holding.download': '下载', // d6eafe82
    'holding.details': '详情', // 45989de4
    'holding.deletedAt': '自 {date} 起保留', // d42e9d65
    'holding.adopted': '由早期版本留下；其30天期限从 {date} 开始，即移入此列表的日期。', // fae10c96
    'holding.state.waiting': '其域名仍在删除中；在删除完成之前会一直保留。', // e6a223bc
    'holding.state.failed': '上一次删除尝试失败（原因见“详情”）。将于 {date} 自动重试；原因解决后，点击“立即删除…”即可马上删除。', // cac83911
    'holding.failure': '上一次尝试：{line}', // 7dfae67c
    'holding.state.unknown': '上一次删除尝试未收到响应，因此是否已删除尚不清楚。将于 {date} 自动重试。', // 05373cbe
    'holding.files.reading': '正在读取备份文件…', // 3ca457d4
    'holding.files.unread': '无法读取备份文件。请再次点击“下载”。', // d19a150c
    'holding.files.none': '其中已没有备份文件。', // f594b1d4
    'holding.confirm.title': '立即删除 {what}？', // d73673ef
    'holding.confirm.allTitle': '立即删除列表中的所有内容（{n}）？', // a97656eb
    'holding.confirm.message': '此操作无法撤销。内容会立即删除，不再等到预定日期。', // becab521
    'holding.confirm.line': '{what}: {size}', // e6dacbf4
    'holding.progress': '正在删除 {what}', // cfac3952
    'holding.progressAll': '正在删除残留内容', // 89c9beb5
    'holding.done': '{what} 已删除', // 346cc6c2
    'holding.doneAll': '已全部删除', // cd8cf820
    'holding.unfinished': '未删除：{n}；列表会说明每一项的原因，并自动重试。', // d44e1f32
    'holding.removeFailed': '未删除。', // 19271f36
    'holding.home': '删除后的残留：{size}（项目：{n}）；从 {date} 起自动删除。', // 7f4e6e5f
    'holding.open': '打开列表', // 685aaacf
    'holding.disk': '其中 {size} 是删除后的残留，无需等待即可立即删除。', // 30abcade
    'holding.diskAction': '打开删除后的残留', // b90b4de4
    'holding.mailboxKept': '其邮件及每夜副本保留30天，然后删除；使用此地址重新创建的邮箱从空白开始。', // 01b6d2ac
    'holding.mailboxKeptUntil': '{name} 已删除。其邮件（{size}）保留至 {date}。', // 5184cbdd
    'holding.mailboxAskProvider': '在此之前，您的服务商可以将其恢复。', // 953fb973
    'holding.left.row': '{size}；没有邮箱，但仍在域名的邮件文件夹中：使用此地址的新邮箱会看到这些内容。', // 2b26b653
    'holding.left.reason': '由此前的删除留下。', // 50d1a995
    'holding.left.hold': '保留30天…', // 652155aa
    'holding.left.confirmTitle': '将 {what} 保留30天？', // cc5df383
    'holding.left.confirmMessage': '它会移出域名的邮件文件夹，在此保留30天，然后删除。使用此地址的新邮箱从空白开始。', // 5de1f8f8
    'holding.left.confirm': '保留30天', // 67591e28
    'holding.left.progress': '正在将 {what} 移入列表', // e918915e
    'holding.left.done': '{what} 保留至 {date}', // deffac57
    'holding.left.absent': '{what} 已不存在；未移动任何内容', // 5d2c0ab7
    'holding.left.failed': '未移动。', // e081df4c
    'holding.left.unknown': '无法读取已删除邮箱留下的邮件文件夹；可能存在这样的文件夹。', // 8c578c2e
    'err.HOLDING_LEFT_FAILED': '未移动该文件夹。服务器返回：{line}', // 9effbdf3
    'err.HOLDING_LEFT_UNKNOWN': '未收到响应；是否已移动尚不清楚。如果它仍在列表中，请重试。', // 98bdd32d
    'err.HOLDING_LEFT_IN_USE': '此地址又有了邮箱；未移动任何内容。', // 2773c936
    'err.HOLDING_REMOVE_FAILED': '未删除；原因见该行的“详情”。它会留在列表中并自动重试；原因解决后，请再次点击“立即删除…”。', // 823578fc
    'err.HOLDING_REMOVE_BUSY': '目前正在复制某个邮箱，因此未删除任何内容。请稍后重试。', // f33dbe85
    'err.HOLDING_REMOVE_UNKNOWN': '未收到响应，因此是否已删除尚不清楚。正在重新读取列表；如果它仍在，请再次点击“立即删除…”。', // 70e9c574
    'dnsadd.next.peer': '点击“添加”，请求另一台服务器 {server} 添加以下记录（发送之前您可以先查看），或自行在那里添加。然后点击“检查”。', // 145ab748
    'dnsadd.managedBy': '此名称的 DNS 在 {zone} 的域名服务器上管理：{nameservers}。', // 857b3765
    'dnsadd.addPeer': '添加…', // aa2dcdf5
    'dnsadd.peer.title': '请求 {server} 添加该记录？', // 8571e6d8
    'dnsadd.peer.body': 'CelikPanel 将请求另一台服务器 {server} 准确地将以下内容添加到其区域 {zone}：', // 0ed622dc
    'dnsadd.peer.bodyAnyZone': 'CelikPanel 将请求另一台服务器 {server} 准确地将以下内容添加到包含此名称的区域：', // 21cf37a5
    'dnsadd.peer.transfer': '该记录会通过正常的 DNS 传送到达此服务器。', // 0674f7c1
    'dnsadd.peer.aaaa': '只有当 {server} 看到请求来自此服务器的 IPv6 地址时，才会添加 AAAA 记录；否则只添加 A 记录，网页邮箱可以凭 A 记录工作。', // 61ca2dbe
    'dnsadd.peer.keptZone': '区域中的其他内容不变。', // 713706e3
    'dnsadd.peer.keptOwner': '{server} 上此名称已有的记录会保留；此时请求会被拒绝。', // 9a5ef1d0
    'dnsadd.peer.confirm': '添加', // 9fd728c6
    'dnsadd.peer.progress': '正在 {server} 上添加记录', // 47ec9d71
    'dnsadd.step.ask': '正在请求 {server}', // a0b9a88c
    'dnsadd.step.answered': '{server} 已响应', // 47addaf0
    'dnsadd.step.write': '记录已写入 {server}', // 19f79fbe
    'dnsadd.step.writeZone': '记录已写入区域 {zone}', // 63f03e24
    'dnsadd.step.dns': '公共 DNS 已显示该记录', // a1b138b0
    'dnsadd.step.dnsNote': '页面会继续跟踪：每20秒查看一次，最多5分钟。您无需任何操作。', // 9c2ff119
    'dnsadd.step.noAnswer': '未收到响应。', // caa88c7e
    'dnsadd.doneTitle': '记录已添加', // 401aa876
    'dnsadd.notAddedTitle': '记录未添加', // 21872b83
    'dnsadd.unknownTitle': '记录是否已添加尚不清楚', // c970dc85
    'dnsadd.peer.added': '{server} 已添加 {record}。', // 814f0e4a
    'dnsadd.peer.present': '{server} 已有 {record}；无需更改。', // 6b0a2ed8
    'dnsadd.peer.saved': '{server} 已写入 {record}，但尚未确认发布；公共 DNS 会显示该记录。', // 2493725c
    'dnsadd.peer.alsoAAAA': 'AAAA 记录也已添加。', // 9c9520a3
    'dnsadd.peer.unknown': '未收到 {server} 的响应，因此记录是否已添加尚不清楚。由谁处理：您。下一步：点击“重新请求…”，这是安全的：如果 {server} 已添加该记录，它会答复记录已存在，绝不会重复添加；或点击“检查”，查看公共 DNS 显示的内容。', // e6268b3d
    'dnsadd.peer.notOffered': '此服务器无法再向 {server} 请求此记录（DNS 连接或配对已更改）。未发送任何内容。下一步：点击“检查”。', // 1e8cc7ab
    'dnsadd.refused.outside_zone': '{server} 未添加也未更改任何内容：此名称不在 {server} 为此配对保留的区域中，或者那里的另一个区域（例如某个客户的域名）包含此名称。由谁处理：您。下一步：在管理此名称 DNS 的位置添加记录（“复制”），然后点击“检查”。', // 6c42a1be
    'dnsadd.refused.zone_review': '{server} 未添加也未更改任何内容：那里包含此名称的区域目前无法接受来自此服务器的记录（例如它使用 DNSSEC 签名，或该服务器无法确认该区域属于自己）。由谁处理：{server} 的管理员。下一步：在 {server} 上检查该区域（“域名”，其 DNS 区域）；然后在此处重新点击“添加”，或自行添加记录（“复制”）。', // ab111cb5
    'dnsadd.askAgain': '重新请求…', // 129fe21d
    'dnsadd.busyTitle': '主 DNS 服务器正忙', // d0fc07eb
    'dnsadd.busySubtitle': '未添加任何内容，也未更改任何内容', // 2138798a
    'dnsadd.peer.busy': '{server} 正忙于另一项 DNS 更改。由谁处理：您，时间由您决定。下一步：稍后点击“重新请求…”；重新请求是安全的，绝不会重复添加记录。', // 3f0562a3
    'dnsadd.step.reask': '10秒内没有响应；{server} 可能仍在添加。25秒后会再请求一次，这绝不会重复添加记录。您无需任何操作。', // 611b0f12
    'dnsadd.peer.confirmed': '{server} 已确认现在有 {record}。', // 1f82adf5
    'dnsadd.refused.taken': '{server} 拒绝了该记录，未更改任何内容。它绝不会覆盖已有内容：此名称在那里可能已有其他记录，其记录可能曾被手动更改或移除，或者该区域本身不接受来自此服务器的记录。由谁处理：您，在 {server} 上操作。下一步：在该服务器的 DNS 编辑器中查看此名称及其区域并作出决定，或自行添加记录（“复制”）；然后点击“检查”。', // 5fbde4c7
    'dnsadd.refused.address': '{server} 未将此服务器的地址识别为 DNS 配对中已验证的地址，因此未添加任何内容。未更改任何内容。由谁处理：您。下一步：自行在 {server} 上添加记录（“复制”），并在“服务器设置”中查看配对的地址。', // e5ee483a
    'dnsadd.refused.invalid': '{server} 未将该请求作为主机记录接受。未更改任何内容。下一步：自行添加记录（“复制”），然后点击“检查”。', // b802b5b4
    'dnsadd.refused.not_ready': '{server} 的 DNS 目前尚未就绪（无法确认它与此服务器的连接），因此未添加任何内容。未更改任何内容。由谁处理：该服务器的管理员。下一步：查看其 DNS 页面；就绪后，在此处重新点击“添加”。', // 5978ec38
    'dnsadd.refused.unauthorized': '{server} 不再接受此服务器的 DNS 连接（已被撤销或替换）。未更改任何内容。由谁处理：您。下一步：重新连接两台服务器，或自行添加记录（“复制”）。', // 93adab21
    'dnsadd.refused.unsupported': '{server} 不接受此类请求（可能运行的是较旧的版本）。未更改任何内容。下一步：自行添加记录（“复制”），然后点击“检查”。', // df484774
    'dnsadd.refused.license': '{server} 的面板许可证未生效或无法检查，因此未处理该请求。未更改任何内容。由谁处理：该服务器的管理员。下一步：在那里检查许可证，或自行添加记录（“复制”）。', // 57d2493e
    'dnsadd.refused.unreachable': '无法连接 {server}；请求未离开此服务器。未更改任何内容。下一步：稍后重新点击“添加”，或自行添加记录（“复制”）。', // d1f8a790
    'dnsadd.aaaa.address': '未添加 AAAA 记录：{server} 未看到此请求来自此服务器的 IPv6 地址。该记录是可选的；网页邮箱可以凭 A 记录工作。您可以复制并自行添加：', // 82e16251
    'dnsadd.aaaa.unreachable': '未添加 AAAA 记录：无法通过此服务器的 IPv6 地址连接 {server}。该记录是可选的；网页邮箱可以凭 A 记录工作。您可以复制并自行添加：', // c2d584cd
    'dnsadd.aaaa.other': '未添加 AAAA 记录：{server} 未接受该记录。该记录是可选的；网页邮箱可以凭 A 记录工作。您可以复制并自行添加：', // 68ed6bee
    'dnsadd.aaaa.unknown': '关于 AAAA 记录未收到响应，因此是否已添加尚不清楚；“检查”会显示 DNS 中的内容。该记录是可选的。', // ab76d8c0
    'dnsadd.wait': '正在等待公共 DNS 显示该记录。您无需任何操作：此页面每20秒查看一次，最多5分钟。', // 9bf9cfba
    'dnsadd.waitOver.zone': '记录已添加到区域 {zone}，但公共 DNS 在5分钟内未显示。这不是错误：DNS 可能需要更长时间才能对所有人生效。下一步：几分钟后点击“检查”。不会从此处重复添加。', // 1a7692a8
    'dnsadd.waitOver.peer': '记录已在 {server} 上添加，但公共 DNS 在5分钟内未显示。这不是错误：DNS 可能需要更长时间才能对所有人生效。下一步：几分钟后点击“检查”。不会从此处重复添加。', // fcc83f84
    'dns.notServed': '这些记录目前没有对外提供：此服务器没有已激活的 DNS 程序。', // 7acc8cdb
    'ssl.status.valid': '有效', // f5162206
    'ssl.status.expiring': '即将过期', // 52ad3284
    'ssl.status.expired': '已过期', // 424a2551
    'ssl.status.none': '无证书', // 66759cc0
    'ssl.status.pending': '等待激活', // 00081351
    'ssl.status.invalid': '证书无效', // 15ddc1bb
    'ssl.status.untrusted': '证书不受信任', // c1e2ca7b
    'ssl.status.trustUnknown': '无法验证信任', // 6f9cb35b
    'ssl.status.inactive': '证书未启用', // 682f215b
    'ssl.status.incomplete': '证书涵盖的名称不完整', // 96bb36e4
    'ssl.status.dependentsPending': '等待邮件 TLS 同步', // d3d75e19
    'ssl.status.waitingForOwner': '需要对网站的配置文件作出选择', // b56fd83f
    'ssl.status.waitingForOwner.certificate': '新证书已就绪；网站的文件仍指向旧证书', // 7d6577f5
    'ssl.status.waitingForOwner.certificate_validation': '证书申请因网站的文件而停止', // 782eedbe
    'ssl.trust': '信任', // ade9248e
    'ssl.trust.trusted': '受信任', // 639538c6
    'ssl.trust.untrusted': '不受信任', // c614098b
    'ssl.trust.unknown': '未验证', // 15133907
    'ssl.trust.invalid': '无效', // 96c34a07
    'ssl.type': '类型', // baaddf70
    'ssl.type.acme': 'ACME', // a8308e8e
    'ssl.type.custom': '自定义', // 494ca78f
    'ssl.issuer': '签发者', // 39e02c46
    'ssl.expires': '到期时间', // f6725f3a
    'ssl.autoRenew': '自动续期', // abba0751
    'ssl.days': '{n}天', // 901bac8a
    'ssl.daysAgo': '已于{n}天前过期', // 42abf8be
    'ssl.remove': '取消分配证书', // 9e56d402
    'ssl.removeBlockedByHsts': '请先停用 HSTS。这会开始一段过渡期；在最后一次告知浏览器的时长到期之前，无法取消分配证书。', // 4ec46186
    'ssl.removeBlockedByHstsRetirement': '在停用 HSTS 的过渡期内，无法取消分配证书。过渡期于 {date} 结束（剩余 {remaining}）。', // b6c4a3a8
    'ssl.hstsRetirementActive': '停用 HSTS 的过渡期持续到 {date}（剩余 {remaining}）。在此之前，请保持证书和 HTTPS 主机名可用，以免再次来访的访客无法访问。', // b9987d8b
    'ssl.confirmRemove': '取消为 {name} 分配的 SSL 证书？HTTPS、强制 HTTPS 和 HSTS 将被停用；邮件会恢复使用服务器的默认证书。证书文件仍保存在服务器上。', // 89b9fc67
    'ssl.removed': '已取消分配证书', // 54c8976d
    'ssl.noCert': '未安装证书。请获取免费的 Let\'s Encrypt 证书或上传您自己的证书。', // f28e9af6
    'ssl.checking': '正在读取此域名的证书…', // b785f620
    'ssl.unknown': '无法从服务器读取此域名的证书，因此未显示其状态，目前也无法在此请求或移除证书。这并不表示该域名没有证书。未更改任何内容。请重试。', // 223fa196
    'ssl.rereading': '正在重新读取证书。下方显示的是之前的结果；在服务器响应之前，控件保持停用…', // b00e853a
    'ssl.checkingProviders': '正在读取此服务器提供的证书颁发机构…', // 52631394
    'ssl.providersUnknown': '无法读取此服务器提供的证书颁发机构，因此目前无法在此申请证书。未更改任何内容。请重试。', // b26dff51
    'ssl.tab.letsencrypt': '免费证书（ACME）', // da40de0b
    'ssl.tab.custom': '自有证书', // 90360fd1
    'ssl.letsencryptDesc': '免费的 ACME 证书：选择颁发机构，并选择是否启用自动续期。', // ea4fbca6
    'ssl.provider': '证书颁发机构', // b3412988
    'ssl.providerNote.letsencrypt': '免费，有效期90天的证书。默认选项，无需账户。', // 8e4a9690
    'ssl.providerNote.zerossl': '免费的90天证书。需要您 ZeroSSL 账户中的 EAB 凭据。', // 7fdc55dc
    'ssl.providerNote.google': '免费的90天证书。需要 Google Cloud 的 EAB 凭据。', // d85b6ecb
    'ssl.eabKid': 'EAB 密钥 ID', // 63f709ad
    'ssl.eabHmac': 'EAB HMAC 密钥', // f8087edf
    'ssl.eabHint': '位于您的证书颁发机构账户的“ACME / EAB 凭据”下。', // 20713eb9
    'ssl.email': '邮箱地址', // f2488fd4
    'ssl.emailHint': '用于续期通知和账户恢复', // 8a5c3c7e
    'ssl.autoRenewOn': '启用自动续期', // 576e959f
    'ssl.autoRenewHint': '面板会在到期前为此 ACME 证书续期。更改此项不会立即重新签发证书。', // 84856042
    'ssl.issue': '获取证书', // 374d543f
    'ssl.issuing': '正在签发…', // 0247fb13
    'ssl.issued': '证书已签发', // 67b4abcd
    'ssl.issuedWaitingForOwner': '证书已签发，但此网站的 nginx 配置文件在 CelikPanel 之外被更改，仍使用之前的证书。请服务器管理员在域名的“高级”部分的“配置文件”下作出选择。', // 089b6384
    'ssl.validationNotRun': 'CelikPanel 无法事先检查 nginx 是否为此网站提供证书验证：该网站监听 {address}，而此服务器自身无法访问该地址。申请仍已发送；如果颁发机构无法访问 {address}，答复中会予以说明。不会自动再次申请；请服务器管理员在解决答复中指出的问题后重新申请。', // 50583425
    'ssl.waitingForOwner': '此网站的 nginx 配置文件在 CelikPanel 之外被更改，尚未使用此证书；网站保留当前使用的证书。请服务器管理员在域名的“高级”部分的“配置文件”下作出选择。', // 8c59f3e8
    'ssl.waitingForOwner.validation': '此网站的 nginx 配置文件在 CelikPanel 之外被更改，不允许运行证书验证，因此上一次申请或续期已停止。请服务器管理员在域名的“高级”部分的“配置文件”下作出选择，然后重新申请证书。', // 9c5e833c
    'ssl.issueConfirm': '从 {authority} 为 {name} 签发证书？', // 15b3844b
    'ssl.issueConfirmWithMail': '从 {authority} 为 {name} 签发证书，并将 {mailName} 作为邮件 DNS 名称包含在内？', // 1a5d0de3
    'ssl.issueFailed': '无法签发证书', // a344869d
    'ssl.issueFailure.said': 'certbot 报告：{detail}', // 8f3ce9b9
    'ssl.issueFailure.checkSaid': '检查报告：{detail}', // 125ab6ff
    'ssl.issueFailure.record': 'certbot 将每次运行的记录保存在此服务器的 {record} 中。', // 1873a77c
    'ssl.issueFailure.title.previous': '{domain} 没有新证书；继续使用当前证书。', // 5041e7b0
    'ssl.issueFailure.title.none': '{domain} 没有证书；网站照常提供。', // 43ce9cc7
    'ssl.issueFailure.validation': '证书颁发机构无法确认该网站的某个名称指向此服务器。', // 9f8647a6
    'ssl.issueFailure.rate_limited': '证书颁发机构暂时拒绝：已达到其某项请求限制。', // d2e454d0
    'ssl.issueFailure.authority_unreachable': '此服务器无法连接证书颁发机构，因此未向其发出任何请求。', // 52720f21
    'ssl.issueFailure.account_unknown': '无法使用 certbot 在此证书颁发机构的账户：颁发机构已不再认识该账户，或 certbot 中有多个账户而无法选择。', // 82a97b6f
    'ssl.issueFailure.timeout': '向证书颁发机构的请求未及时完成，已停止；原因尚不清楚。', // 9bd9c386
    'ssl.issueFailure.tool': '证书未签发，且无法确定原因。', // 1e7ace3d
    'ssl.issueFailure.server_clock': '颁发机构签发了证书，但此服务器的时钟不接受它：证书自 {valid_from} 起有效，而此服务器的时间为 {server_time}。证书未安装。', // 7c4fae04
    'ssl.issueFailure.untrusted': '颁发机构签发了证书，但此服务器不信任该机构的证书链，因此未安装。', // 85d80846
    'ssl.issueFailure.names': '签发的证书所含名称与申请的名称不完全一致，因此未安装。', // 72a5cc04
    'ssl.issueFailure.unusable': '签发的证书未通过 CelikPanel 在使用前的检查，因此未安装。', // fe7849e6
    'ssl.issueFailure.next.validation': '请在域名的 DNS 记录中将网站的每个名称指向此服务器，并等待公共 DNS 显示。如果它们已经指向此处，请服务器管理员检查端口 80 是否可从互联网访问。', // 078711a3
    'ssl.issueFailure.next.rate_limited': '请等待一段时间再重新请求：在限制重置之前，请求会同样被拒绝，并计入限制。', // c1f96821
    'ssl.issueFailure.next.authority_unreachable': '请检查此服务器能否建立到互联网的 HTTPS 连接：名称解析、出站端口 443 和系统时钟。', // 469d70f8
    'ssl.issueFailure.next.account_unknown': '请在服务器上修正 certbot 在此颁发机构的账户：必须恰好有一个颁发机构认识的账户（技术详情见下方）。', // 5aa270e5
    'ssl.issueFailure.next.record': '请在服务器上查看 certbot 的记录（技术详情见下方），并更正其中指出的问题。', // b148e044
    'ssl.issueFailure.next.server_clock': '请校正此服务器的时钟，并启用时间同步。', // 9125bdf7
    'ssl.issueFailure.next.untrusted': '请更新此服务器信任的证书颁发机构（ca-certificates 软件包）。', // 67f08760
    'ssl.issueFailure.next.panelLog': '请重新请求。如果以同样的方式失败，面板日志会指出未通过的内容（技术详情见下方）。', // b5008914
    'ssl.issueFailure.next.ask': '请联系此服务器的管理员；此页面上没有可以解决该问题的操作。', // a7e372e5
    'ssl.issueFailure.next.later': '请稍后重新请求。如果以同样的方式失败，请联系此服务器的管理员。', // d6c11349
    'ssl.issueFailure.then': '不会自动再次申请。解决之后，请在此页面重新申请证书。', // 18d41b58
    'ssl.reissueTitle': '重新签发证书', // e373159d
    'ssl.reissue': '重新签发证书', // e373159d
    'ssl.reissuing': '正在重新签发…', // 6c437a99
    'ssl.reissued': '证书已重新签发', // 0bcf8e3d
    'ssl.reissueConfirm': '为 {name} 申请并安装新证书？在申请成功之前，当前证书继续有效。', // 2cfab725
    'ssl.reissueConfirmWithMail': '为 {name} 申请并安装包含 {mailName} 的新证书？在申请成功之前，当前证书继续有效。', // b1cf8abd
    'ssl.reissueConfirmMail': '为 {name} 申请并安装不含 {mailName} 的新证书？重新签发成功后，{mailName} 的邮件 TLS 将停用，因为新证书不涵盖它。', // 54189381
    'ssl.reissueDesc': '只有在您确认之后才会申请新证书。如果签发失败，当前证书会保留。', // 6f9e4a5b
    'ssl.reissueFailed': '无法重新签发证书', // 9aa66cd6
    'ssl.activationPending': '证书已保存，但尚未投入使用。请重试 Web 服务器激活。', // 89a33476
    'ssl.dependentsPending': 'HTTPS 已生效，但邮件 TLS 同步未完成。请重试相关服务。', // 55d7c78e
    'ssl.retryActivation': '重试激活', // 734761a5
    'ssl.retrying': '正在重试…', // a16c8b1c
    'ssl.retrySucceeded': '证书激活和相关服务已同步。', // 8ee9b67c
    'ssl.retryFailed': '无法完成证书激活', // f67eaef1
    'ssl.emailRequired': '请输入邮箱地址', // 6676a9b0
    'ssl.customDesc': '上传来自其他提供商（Comodo、DigiCert 等）的证书。', // bd54fb60
    'ssl.replaceCustomTitle': '更换自有证书', // 5d1c023a
    'ssl.replaceCustom': '更换自有证书', // 5d1c023a
    'ssl.replaceCustomConfirm': '更换 {name} 当前使用的自有 SSL 证书？如果上传失败，当前证书继续有效。', // 10b42fab
    'ssl.replaceCertificateTitle': '更换证书', // 3f9e77a5
    'ssl.replaceCertificateConfirm': '使用此自有证书更换 {name} 当前使用的 SSL 证书？如果验证或安装失败，当前证书继续有效。', // 4072e582
    'ssl.cert': '证书（PEM）', // 294125f6
    'ssl.key': '私钥（PEM）', // 1a5ad986
    'ssl.chain': 'CA 证书包 / 证书链（可选）', // 19001ec6
    'ssl.chainHint': '包含中间证书', // 06e25b4f
    'ssl.upload': '上传证书', // 13a1336e
    'ssl.uploading': '正在上传…', // 5ce44dd7
    'ssl.uploaded': '证书已安装', // 8f674eaa
    'ssl.uploadConfirm': '为 {name} 上传自有 SSL 证书？', // 2155fd93
    'ssl.uploadFailed': '无法上传证书', // a0791b01
    'ssl.certKeyRequired': '必须提供证书和私钥', // 6e1528a0
    'ssl.httpsSettings': 'HTTPS 设置', // 5bd0ddb8
    'ssl.forceHttps': '强制 HTTPS', // f2802712
    'ssl.forceHttpsHint': '将所有 HTTP 请求重定向到 HTTPS', // 5fdec8bf
    'ssl.forceHttpsRequiredByHsts': '启用 HSTS 期间必须保留。请先停用 HSTS。', // 7d0b5114
    'ssl.httpsCertificateRequired': '启用此设置之前，请先安装有效的证书。', // e904e3ce
    'ssl.hsts': '启用 HSTS', // bdc77312
    'ssl.hstsHint': '从5分钟的安全测试开始，并保持“强制 HTTPS”启用。', // c4976f7d
    'ssl.hstsMaxAge': '浏览器记忆时长', // 682454ed
    'ssl.hstsMaxAgeHint': '浏览器记住此名称需使用 HTTPS 的时长。', // 0d8b32c1
    'ssl.hstsMaxAge.fiveMinutes': '5分钟（安全测试）', // 4a2dc392
    'ssl.hstsMaxAge.oneDay': '1天', // fa665d95
    'ssl.hstsMaxAge.oneWeek': '1周', // c8cc5223
    'ssl.hstsMaxAge.oneMonth': '1个月', // cd8c117e
    'ssl.hstsMaxAge.sixMonths': '6个月（推荐）', // a8154fc5
    'ssl.hstsMaxAge.oneYear': '1年', // 91647bad
    'ssl.hstsMaxAge.current': '{seconds}秒（当前值）', // 5c64f1fa
    'ssl.hstsHttpsOnly': 'HSTS 只通过正常工作的 HTTPS 连接发送。选择较长时长之前，请确保所有涵盖的名称都能通过 HTTPS 工作。', // 5ade7eaf
    'ssl.willCover': '证书申请将涵盖', // 8eb1a96a
    'ssl.willCoverHint': '以下网站 DNS 名称将包含在 ACME 请求中。', // 492b24da
    'ssl.managedNamesUnknown': '服务器未返回完整的受管名称清单，因此只显示主要名称。', // f7d6f5ef
    'ssl.settingsSaved': '证书设置已保存。', // e3adc9c1
    'ssl.settingsFailed': '证书设置未保存。', // 908ff360
    'ssl.save.part.renewal': '自动续期', // c6e34081
    'ssl.save.part.https': 'HTTPS 和 HSTS 设置', // cfe64d76
    'ssl.save.part.mail': '使用此证书保护邮件', // fb29b37f
    'ssl.save.saved': '已保存：{parts}。', // 4abace2f
    'ssl.save.refused': '未保存：{part}。{reason}', // de096086
    'ssl.save.unknown': '未收到响应：{part}。是否已保存尚不清楚；未再次发送。', // 40175659
    'ssl.save.notSent': '未发送：{parts}；仍未保存。', // 68292bb2
    'ssl.save.next': '请解决原因后重新点击“保存”；只会发送仍未保存的内容。', // 8b455c04
    'ssl.usableCertificateRequired': '需要一个涵盖所有受管主机名、已启用且受信任的证书。', // 56d63ed1
    'dns.zoneMissing': 'DNS 区域未启用', // 1568c6ee
    'dns.zoneMissingHint': '{name} 的权威 DNS 区域尚未创建。', // 40ace639
    'dns.enableZone': '启用 DNS 区域', // 8456fb5c
    'dns.zoneCreated': 'DNS 区域已创建', // 2ca34eb6
    'dns.zoneCreateFailed': '无法创建 DNS 区域', // 1a70013e
    'dns.republish': '重新发布 DNS', // bb6ac7ba
    'dns.refresh': '刷新记录', // 60bf2f8d
    'dns.publishing': '正在发布…', // 582e0f1a
    'dns.zonePublished': 'DNS 区域已发布', // c74c01d7
    'dns.zonePublishFailed': '无法发布 DNS 区域', // 4b10fdc7
    'dns.addRecord': '添加记录', // 950eea03
    'dns.type': '类型', // baaddf70
    'dns.name': '名称', // dcd1d522
    'dns.nameHint': '@ 表示根域名', // dcf419f9
    'dns.content': '值', // 8e37953d
    'dns.ttl': 'TTL', // 76f6014f
    'dns.priority': '优先级', // d60dbba0
    'dns.save': '保存记录', // 0ad417a9
    'dns.cancel': '取消', // 19766ed6
    'dns.recordAdded': '记录已添加', // 401aa876
    'dns.recordAddFailed': '无法添加记录', // b15edb6d
    'dns.recordDeleted': '记录已删除', // 5e14dd15
    'dns.savedPublishing': '已保存。DNS 服务器会在一分钟内获取更改；您无需任何操作。', // 679e6c2c
    'dns.recordDeleteFailed': '无法删除记录', // 418cb5b3
    'dns.confirmDelete': '删除此记录？', // a63d4ecf
    'dns.managedRecord': '此记录在“服务器 → DNS 与关联服务器”中管理。', // 423507b5
    'dns.managedBySetup': '由服务器设置管理', // 6bd4cb4b
    'dns.managedBySetupHint': '服务器设置准备并维护此地址记录。请通过扩展服务器设置来更改它，届时会先显示更改供您查看。', // 6271a03d
    'dns.requestedByPeer': '由另一台服务器通过 DNS 连接请求', // bd89c5dd
    'dns.checking': '正在检查 DNS…', // f8b049b2
    'dns.statusUnavailable': '无法检查 DNS 服务器状态。在检查成功之前，不会将记录显示为已发布。', // 82d82724
    'dns.teamServerStatusUnavailable': '服务器级的 DNS 服务状态对团队成员隐藏。下方的域名区域、记录和 DNSSEC 状态只显示此账户可以查看的内容。', // 6a4befce
    'dns.noRecords': '还没有记录', // 762f4d2a
    'ssl.secureMail': '使用此证书保护邮件', // b28bb734
    'ssl.secureMailHint': '该证书涵盖 {name}；邮件（IMAP、POP3、SMTP）在该名称上使用它响应。提供给邮件客户端的内容不变。', // 0855de04
    'ssl.secureMailNotCovered': '无法启用：已安装的证书不涵盖 {name}。请先安装包含此 DNS 名称的证书。', // 173b0f35
    'ssl.secureMailCoverageUnknown': '在面板能够确认已安装的证书涵盖 {name} 之前，无法启用。', // 68fd7ef7
    'ssl.mailStateUnknown': '无法确认邮件 TLS 状态。更改设置之前，请刷新此页面。', // 5d864db2
    'ssl.mailStateUnknownReplacement': '在面板能够确认当前邮件 TLS 状态之前，无法更换证书。', // d38cf223
    'ssl.mailUnavailable': '由于此服务器没有邮件服务，邮件证书选项不可用。', // 30aaef02
    'ssl.mailCapabilityUnknown': '无法确认邮件服务是否可用。邮件证书操作已停用。', // 1d0290ba
    'ssl.renewalStatus': '续期', // f4a9133d
    'ssl.renewed': '已自动续期', // 5c9604a1
    'ssl.expiringSoon': '即将过期，请在您的证书提供商处续期', // e0eda0b6
    'ssl.renewal.current': '正常', // e0d1b682
    'ssl.renewal.renewed': '已自动续期', // 5c9604a1
    'ssl.renewal.expiring': '即将需要续期', // 03dee86a
    'ssl.renewal.failed': '上一次续期尝试失败', // 04e9723b
    'ssl.renewal.activationPending': '续期后的证书正在等待 Web 激活', // 11ef87da
    'ssl.renewal.dependentsPending': '续期后的证书正在等待邮件 TLS 同步', // 3a10605f
    'ssl.renewal.waitingForOwner': '正在等待服务器管理员对网站配置文件作出选择', // 78c1c8f6
    'ssl.renewedBy': '续期方', // cb5938fb
    'ssl.renewedBy.os': '操作系统的 certbot（CelikPanel 停止或移除后仍会续期）', // a065e9b8
    'ssl.renewedBy.panel': 'CelikPanel，仅在其运行时', // 882b9f4f
    'ssl.autoRenewHint.os': '操作系统的 certbot 会在到期前为此证书续期，CelikPanel 停止或移除后也是如此。停用此项会在 certbot 自身的证书配置中写入 autorenew = False。', // ed375d08
    'ssl.renewal.os.scheduled': '由操作系统的 certbot 安排', // ef80dd9e
    'ssl.renewal.os.renewed': '由操作系统的 certbot 续期', // 2a06fb46
    'ssl.renewal.os.failed': 'certbot 上一次续期失败', // e3006c08
    'ssl.renewal.os.overdue': '续期已逾期', // 737a3dc0
    'ssl.renewal.os.expired': '已过期，未续期', // 0abf05bc
    'ssl.renewal.os.scheduler_missing': '此服务器上没有任何程序运行 certbot 续期', // b50e630e
    'ssl.renewal.os.disabled': 'certbot 中的自动续期已停用', // 56da8153
    'ssl.renewal.os.deploy_incomplete': '已续期，但 Web 服务器仍提供之前的证书', // 16b7581c
    'ssl.renewal.os.hook_missing': '会续期，但续期后不会重新加载 nginx', // 68d1f3f3
    'ssl.renewal.os.hook_changed': '会续期；重新加载脚本在 CelikPanel 之外被更改', // 8cb4160c
    'ssl.renewal.os.owner_configured': '续期设置在 CelikPanel 之外被更改', // b416d221
    'ssl.renewal.os.lineage_missing': 'certbot 中已没有此证书', // 488f09a9
    'ssl.renewal.os.unknown': '续期状态尚不清楚', // 500065f4
    'ssl.renewalGuide.who': '由谁处理：服务器管理员，在服务器上操作。', // 93a6a8b5
    'ssl.renewalGuide.disabled.self': '请在下方启用“启用自动续期”。', // eb2429ea
    'ssl.renewalGuide.who.you': '由谁处理：您。', // 5a6b6bc5
    'ssl.renewalGuide.file': '文件：{file}', // ea38ba09
    'ssl.renewalGuide.resume': '打开此页面时以及每12小时，CelikPanel 会重新读取 certbot 的状态；此处无需启动任何操作。', // 09ecd75a
    'ssl.renewalGuide.panel': '此证书由早期的 CelikPanel 版本签发，只有在 CelikPanel 运行时才会续期。', // 5531e6e4
    'ssl.renewalGuide.panel.action': '请重新签发一次（下方的“重新签发证书”）：新证书由操作系统的 certbot 续期，没有 CelikPanel 也可以。在新证书启用之前，继续使用当前证书。', // a9446da6
    'ssl.renewalGuide.panel.resume': '在此之前，CelikPanel 会在运行期间于到期前30天内为其续期。', // eda970a1
    'ssl.renewal.moveFailed': '尚未转为由操作系统续期', // 0f412db7
    'ssl.renewalGuide.panel.automatic': '无需任何操作：在下次续期时（到期前30天内），CelikPanel 会将其替换为由操作系统的 certbot 续期的证书，没有 CelikPanel 也可以续期。在新证书启用之前，继续使用当前证书。下方的“重新签发证书”可以立即完成同样的操作。', // ae48ec45
    'ssl.renewalGuide.panel_move.resume': 'CelikPanel 运行期间，每12小时尝试一次转换。从到期前14天起，它会改用原来的方式为此证书续期，因此网站绝不会没有证书。', // a29c16de
    'ssl.renewalGuide.panel_move_failed.validation': 'CelikPanel 尝试将此证书转为由操作系统续期，但证书颁发机构无法通过 http（端口 80）验证网站的名称。当前证书未变，仍在使用；只有在 CelikPanel 运行时才会续期。', // 978527fb
    'ssl.renewalGuide.panel_move_failed.authority_unreachable': 'CelikPanel 尝试将此证书转为由操作系统续期，但此服务器无法连接证书颁发机构。当前证书未变，仍在使用；只有在 CelikPanel 运行时才会续期。', // 2d1cb55d
    'ssl.renewalGuide.panel_move_failed.rate_limited': 'CelikPanel 尝试将此证书转为由操作系统续期，但证书颁发机构因其频率限制暂时拒绝。当前证书未变，仍在使用；只有在 CelikPanel 运行时才会续期。', // 5bb989de
    'ssl.renewalGuide.panel_move_failed.timeout': 'CelikPanel 尝试将此证书转为由操作系统续期，但证书颁发机构未及时响应。当前证书未变，仍在使用；只有在 CelikPanel 运行时才会续期。', // 35bec4a6
    'ssl.renewalGuide.panel_move_failed.tool': 'CelikPanel 尝试将此证书转为由操作系统续期，但 certbot 在此服务器上运行失败。当前证书未变，仍在使用；只有在 CelikPanel 运行时才会续期。', // 7865570c
    'ssl.renewalGuide.panel_move_failed.other': 'CelikPanel 尝试将此证书转为由操作系统续期，但未能完成转换。当前证书未变，仍在使用；只有在 CelikPanel 运行时才会续期。', // b7a66bd5
    'ssl.renewalGuide.panel_move_failed.action': '请检查证书的每个名称是否指向此服务器、端口 80 是否可从互联网访问，以及此服务器能否连接证书颁发机构；certbot 的记录和面板日志会指出原因（技术详情见下方）。之后，下方的“重新签发证书”会立即完成转换，您也可以等待下一次尝试。', // 6b1c3ca0
    'ssl.renewalGuide.owner_configured': '此证书的 certbot 续期设置在 CelikPanel 之外被更改，因此保持原样。续期情况根据证书自身的日期判断。', // 2373c820
    'ssl.renewalGuide.unknown': '无法读取操作系统的续期状态。不会据此得出任何结论；打开此页面时会重新读取。', // e590cadc
    'ssl.renewalGuide.failed': 'certbot 尝试为此证书续期，但失败了。', // dc7806ed
    'ssl.renewalGuide.failed.action': '请检查证书的每个名称是否指向此服务器，以及端口 80 是否可从互联网访问，然后在服务器上续期（技术详情见下方），或等待：certbot 会在下次计划运行时重试。', // 6b0dd145
    'ssl.renewalGuide.overdue': '本应于 {date} 续期，但尚未进行，certbot 也没有记录任何失败。', // 14b811df
    'ssl.renewalGuide.overdue.action': '请检查 certbot 的计划是否运行，然后在服务器上续期并查看其返回内容（技术详情见下方）。', // e85fe018
    'ssl.renewalGuide.expired': '证书已过期，certbot 尚未为其续期。', // 303a9ec5
    'ssl.renewalGuide.expired.action': '请在服务器上续期（技术详情见下方），或在此处重新签发证书。', // da1d5270
    'ssl.renewalGuide.scheduler_missing': '在此服务器上未找到 certbot 定时器或 cron 条目，因此没有任何程序为此证书续期。', // 9d7c88dd
    'ssl.renewalGuide.scheduler_missing.action': '请启用 certbot 的续期定时器（技术详情见下方）。', // 2eeb2bf0
    'ssl.renewalGuide.disabled': 'certbot 对此证书的配置为不续期（autorenew = False）。', // 4cbad810
    'ssl.renewalGuide.disabled.action': '请在下方启用“启用自动续期”，或在服务器上从证书的续期文件中移除该行（技术详情见下方）。', // 8de5fffb
    'ssl.renewalGuide.deploy_incomplete': 'certbot 已为证书续期，但 nginx 无法加载（{nginx}）；访客收到的仍是之前的证书。', // a1b8dd36
    'ssl.renewalGuide.deploy_incomplete.action': '请修复 nginx 的配置，然后重新加载 nginx（技术详情见下方）。', // 0f67a21c
    'ssl.renewalGuide.deploy_incomplete_mail': 'certbot 已为证书续期，网站也已使用新证书，但邮件无法加载（Postfix：{mail}，Dovecot：{dovecot}）；邮件客户端收到的仍是之前的证书。', // 439a5263
    'ssl.renewalGuide.deploy_incomplete_mail.action': '请检查邮件配置，重建 CelikPanel 的邮件名称映射，并重新加载邮件服务（技术详情见下方）。', // b7530feb
    'ssl.renewalGuide.hook_missing': '此服务器上没有在续期后重新加载 nginx 的部署脚本，因此只有在重新加载 nginx 之后，才会使用续期后的证书。', // 24fad928
    'ssl.renewalGuide.hook_missing.action': '请在此处重新签发证书（“重新签发证书”）以恢复该脚本，或在每次续期后重新加载 nginx（技术详情见下方）。', // 895e1925
    'ssl.renewalGuide.hook_changed': 'CelikPanel 用于 certbot 的部署脚本在 CelikPanel 之外被更改，因此保持原样。', // fad7b81d
    'ssl.renewalGuide.hook_changed.action': '请确认它在续期后仍会重新加载 nginx。', // 510354ec
    'ssl.renewalGuide.lineage_missing': 'certbot 中已没有此证书（{lineage}），因此没有任何程序为其续期。', // 3352158b
    'ssl.renewalGuide.lineage_missing.action': '请在此处重新签发证书。', // b8c65afd
    'dnssec.on': '已签名', // 08251562
    'dnssec.sign': '为区域签名', // e2d06bfa
    'dnssec.signed': '区域已签名。下一步：等到您的两台 DNS 服务器都返回已签名的区域，然后在您注册域名的公司处添加以下记录。请将该步骤留到最后。', // 912d0db5
    'dnssec.dsHint': '请在您注册域名的公司处添加以下值（多数公司要求分别填写四个字段）。请等到您的两台 DNS 服务器都返回已签名的区域之后再添加：错误或过早的条目会使采用签名检查解析器的访客无法访问该域名。', // a56cd79d
    'dnssec.keyTag': '密钥标签（Key Tag）', // 74540e4a
    'dnssec.algorithm': '算法', // d704d8af
    'dnssec.digestType': '摘要类型', // 2391ddab
    'dnssec.digest': '摘要', // 6e2f80bf
    'dnssec.rawRecord': '完整记录', // 09f2fd27
    'dnssec.offHint': '安全顺序：1. 在此处为区域签名；2. 确认您的两台 DNS 服务器都返回已签名的结果；3. 最后，在您注册域名的公司处添加签名记录。', // 9e0684e3
    'dnssec.pairUnsupported': '尚未在此 DNS 服务器对（PowerDNS 主服务器加辅助服务器）上试验过签名，因此该功能已停用。无需任何操作。', // 683ec511
    'dns.checkingServer': '正在检查此服务器的 DNS…', // b07ca252
    'dns.externalTitle': 'DNS 在您的服务商处管理', // cb33f86b
    'dns.externalHelp': '请在您的 DNS 服务商处添加这些记录。此列表包含所需的值，并不证明它们已发布。连接检查会验证公共记录。', // da95a53e
    'dns.remoteHelp': '这些记录通过已授权的 CelikPanel DNS 连接管理。DNS 发布在该服务器上验证。', // 5a99f9b8
    'dns.zoneUnknown': '无法从服务器读取 {name} 的 DNS 区域，因此不会将其记录显示为当前内容。这并不表示缺少该区域。未更改任何内容。请重试。', // f3829434
    'dns.records.checking': '正在读取此域名的 DNS 记录…', // 6ffb86f1
    'dns.records.unknown': '无法从服务器读取此域名的 DNS 记录，因此未显示列表。这并不表示没有记录。未更改任何内容。请重试。', // 97e6ef6a
    'dnssec.checking': '正在检查此区域是否已签名…', // 7bf24eed
    'dnssec.unknown': 'CelikPanel 无法检查此区域是否已签名，因此不提供签名操作。这并不表示它未签名。未更改任何内容。请重试。', // 0854cbf0
    'dnssrv.title': 'DNS 基础设施设置', // 842e289b
    'dnssrv.subtitle': '配置共用的一对域名服务器，并明确将每个名称分配给对应的服务器。', // 6d378acc
    'dnssrv.checking': '正在读取此服务器的 DNS 设置…', // 22ae6637
    'dnssrv.unknown': '无法读取此服务器的 DNS 设置，因此未显示，目前也无法在此更改。这并不表示未设置 DNS。未更改任何内容。请重试。', // 2654fb5a
    'dnssrv.wizardProgress': 'DNS 设置进度', // 7ce44e35
    'dnssrv.namesAndAssignmentTitle': '名称与服务器', // 19c0f8a6
    'dnssrv.modeChoiceTitle': '如何保持 DNS 可用？', // dd6bce9c
    'dnssrv.modeChoiceDesc': '选择一台 DNS 服务器，或在第二台服务器上保留同步副本。', // 0ee7523b
    'dnssrv.assignmentTitle': '确认服务器分配', // ac3d40f0
    'dnssrv.assignmentStandaloneDesc': '两个域名服务器名称都将由此服务器响应。没有第二份 DNS 副本。', // e3002642
    'dnssrv.assignmentPairedDesc': '确认哪个名称和 IPv4 地址属于此服务器，哪个属于关联服务器。', // 1e8bb0c2
    'dnssrv.assignmentSummary': 'DNS 分配摘要', // 56b0521b
    'dnssrv.namesTitle': '共用的域名服务器名称', // b3b68a2a
    'dnssrv.namesHint': '所有托管的域名都使用这一对名称，两台服务器的面板必须保存相同的两个名称。', // 2f71cda6
    'dnssrv.namesOrderHint': '域名服务器 1 和 2 是共用的标准名称对。其顺序既不设置优先级，也不决定哪台服务器拥有哪个名称。', // b5048b7a
    'dnssrv.ns1Label': '域名服务器 1', // 95c4c888
    'dnssrv.ns2Label': '域名服务器 2', // a1d753ab
    'dnssrv.namesInvalid': '输入完整的域名服务器主机名，例如 ns1.example.com。', // fb057036
    'dnssrv.namesMustDiffer': '两个域名服务器名称必须不同。', // 1fe76bb4
    'dnssrv.namesInferredReview': '这些名称根据面板主机名推断得出。请查看；如果它们就是您想要共用的一对名称，可以保留。在最后一步操作之前，不会保存任何内容。', // 6e97298f
    'dnssrv.roleTitle': 'DNS 拓扑', // 715b9c99
    'dnssrv.role.standalone': '一台 DNS 服务器（无辅助服务器）', // a319406d
    'dnssrv.role.standalone.desc': '设置更简单，但如果此服务器不可用，域名将停止解析。', // 5ce9ddb4
    'dnssrv.role.paired': '两台 DNS 服务器（推荐）', // 898e074b
    'dnssrv.role.paired.desc': '第二台服务器保留实时的 DNS 副本，因此域名可以继续解析。', // a5ba1c45
    'dnssrv.recommended': '推荐', // d70604e8
    'dnssrv.detectedAssignment': '检测到更安全的分配方式', // 3f3ec72c
    'dnssrv.useDetectedPeer': '使用检测到的关联服务器', // 6bc431ab
    'dnssrv.peerCorrectionTitle': '已准备好经过验证的关联服务器更正', // dc1f7d57
    'dnssrv.peerCorrectionStaged': '公共 DNS 显示 {name} 位于 {ip}，是另一台服务器。表单已更正，但在您查看并保存之前，不会更改任何内容。', // a623b663
    'dnssrv.ipv4Label': 'IPv4 地址', // fa2e69b5
    'dnssrv.peerIpLabel': '关联服务器的 IPv4 地址', // a188af68
    'dnssrv.peerIpPlaceholder': '例如 203.0.113.20', // db5ee5a6
    'dnssrv.peerIpInvalid': '请输入关联服务器的有效 IPv4 地址。', // b40c74c6
    'dnssrv.peerIpSame': '这是当前服务器的地址（{ip}）。请输入另一台 DNS 服务器的 IPv4 地址。', // 66197e32
    'dnssrv.localNsLabel': '此服务器的域名服务器名称', // ad16d922
    'dnssrv.localNsPlaceholder': '选择此服务器的名称', // 52873448
    'dnssrv.localNsRequired': '选择属于此服务器的域名服务器名称。', // 61f8f820
    'dnssrv.localNsHint': '请选择解析到此服务器的名称。另一个已保存的名称会分配给关联服务器。', // 719545c2
    'dnssrv.thisServer': '此服务器', // 524e9b69
    'dnssrv.peerServer': '关联服务器', // c1ae017e
    'dnssrv.bothNames': '两个名称', // c857fb6b
    'dnssrv.peerNsLabel': '指向关联服务器的名称', // 1881e736
    'dnssrv.peerNameAutomatic': '根据此服务器的域名服务器选择自动填写。', // 28604c56
    'dnssrv.peerTcpReachable': '关联服务器（{ip}）的 TCP/53 已开放', // 369e3680
    'dnssrv.peerTcpUnreachable': '无法连接关联服务器（{ip}）的 TCP/53', // 813b3292
    'dnssrv.peerTcpOnly': '此自动检查只涵盖 AXFR 所需的 TCP/53 连接。NOTIFY 还需要在两个方向上开放 UDP/53。', // b570f431
    'dnssrv.stepsTitle': '设置检查', // eb21739a
    'dnssrv.step.aloneNoBackup': '此服务器有意单独运行。其他机器上没有 DNS 副本，因此如果它停机，其域名将停止解析。', // 35eba52c
    'dnssrv.step.localName': '{a} 必须解析到此服务器（{b}）。请在管理该域名服务器名称的位置更新地址记录。', // c028d5ea
    'dnssrv.step.peerName': '{a} 必须解析到关联服务器（{b}）。请在管理该域名服务器名称的位置更新地址记录。', // b6305219
    'dnssrv.step.peerPort': '关联服务器必须接受用于 AXFR 的 TCP/53。此自动检查会验证该连接。', // 071f8c8e
    'dnssrv.step.samePairOnPeer': '关联服务器（{a}）必须提供相同的一对域名服务器名称。系统会通过直接的 DNS 查询自动检查。', // 14cd511e
    'dnssrv.blocker.chooseRole': '请选择 DNS 拓扑。', // 74dccc78
    'dnssrv.blocker.peerIp': '请输入关联服务器的 IPv4 地址。', // 4f72525d
    'dnssrv.blocker.peerNs': '选择属于此服务器的域名服务器名称。', // 61f8f820
    'dnssrv.blocker.busy': '请等待当前保存完成。', // ad395932
    'dnssrv.blocker.names': '请输入两个不同且有效的域名服务器主机名。', // fbda1431
    'dnssrv.blocker.powerdns': '发布此 DNS 设置之前，请先安装并启动 PowerDNS。', // d171bbbf
    'dnssrv.stepContinueReady': '名称和服务器分配已就绪。继续查看。', // 73027e08
    'dnssrv.requirement.powerdnsTitle': '需要 PowerDNS', // 0a30a65f
    'dnssrv.requirement.powerdnsMissing': '在安装并运行 PowerDNS 之前，此服务器无法发布 DNS 区域。', // 87ea2ab1
    'dnssrv.requirement.powerdnsReady': 'PowerDNS 已就绪', // 5d7dd9fb
    'dnssrv.requirement.openEngine': '前往 DNS 程序卡片', // 9fc6df66
    'dnssrv.readyToSave': '可以保存', // 255249e7
    'dnssrv.readyToVerify': '已保存的设置可以重新发布。', // 142c14e3
    'dnssrv.saveAndPublish': '保存并发布 DNS 设置', // fbc75fe2
    'dnssrv.retryPublication': '重试 DNS 发布', // 3c4691f1
    'dnssrv.setupSaved': 'DNS 设置已保存并在本地发布', // 9c1dd3dc
    'dnssrv.applyIncomplete': '请求未完成。重试之前，请重新加载页面以确认已保存的状态。', // b858abe0
    'dnssrv.retryReady': '设置已保存，但仍需重试本地 DNS 发布。', // f66f1b2a
    'dnssrv.publicationPending': '设置已保存。本地 DNS 发布未完成；请修复 DNS 服务并重试发布。', // 39a0b9a8
    'dnssrv.verificationPrevious': '下方显示的检查属于上次保存的设置。请保存并发布此草稿以刷新检查。', // b1156bf1
    'dnssrv.reviewTitle': '保存前查看', // 461811ed
    'ssl.reach.checking': '正在检查 {name} 是否指向此服务器…', // 1a10793c
    'ssl.reach.blockedTitle': '目前还无法申请证书', // 99d8a40c
    'ssl.reach.unknownTitle': '无法检查该域名是否指向此服务器', // cfae93fa
    'ssl.reach.reason.one': '{names} 尚未指向此服务器', // 2fd8b70a
    'ssl.reach.reason.many': '{names} 尚未指向此服务器', // c130ded4
    'ssl.reach.nsNow': '（当前的域名服务器：{live}）', // d5d471a6
    'ssl.reach.action.ns': '请在您购买域名的公司处，将域名服务器设置为 {ns}（或将 A 记录指向 {ip}）。', // 269fa278
    'ssl.reach.action.record': '请在管理 {names} 的 DNS 的公司处，将 A 记录指向 {ip}。', // 50ebb73f
    'ssl.reach.resume': '更改生效后即可申请证书；这通常需要几个小时。点击“重新检查”可查看是否已生效。', // 0379f0ea
    'ssl.reach.mailOnly.reason': '{mail} 尚未指向此服务器，因此无法包含在证书中。', // 7e4fa40c
    'ssl.reach.mailOnly.action': '请将 {mail} 的 A 记录指向 {ip}，或申请不含它的证书。', // faf5b9ef
    'ssl.reach.leaveOutMail': '不含 {mail} 请求', // 1538bcbd
    'ssl.reach.recheck': '重新检查', // fb7099ad
    'ssl.reach.rechecking': '正在检查…', // ec963ffc
    'ssl.reach.inline.blocked': '暂不可用：域名必须先指向此服务器。请参阅此页面顶部的步骤。', // bf7e20b7
    'ssl.reach.inline.mailOnly': '包含邮件名称时不可用：{mail} 尚未指向此服务器。', // 18d4697c
    'ssl.reach.unknown': '我们无法检查 {names} 是否解析到此服务器。您仍可以申请证书；如果域名尚未指向此处，申请会失败，不会更改任何内容。', // bc7b1d46
    'ssl.reach.inline.unknown': '无法检查该域名的 DNS；您仍可以尝试请求。', // 6194f7de
    'ssl.reach.requestAnyway': '我的域名位于 Cloudflare 等代理之后，仍要请求', // af7b89f7
    'ssl.reach.proxyHint': '如果由 Cloudflare 等代理为该域名响应，证书颁发机构仍可以通过它访问此服务器。因此申请仍会发送；如果失败，会显示颁发机构给出的原因。', // f74821b0
    'err.CERTIFICATE_DOMAIN_NOT_POINTED': '未申请证书，也未更改任何内容：以下名称尚未指向此服务器：{names}。请在管理该域名 DNS 的公司处，将 A 记录指向 {ip}（如果您在那里购买了域名，请将域名服务器设置为域名“概览”中显示的名称）。更改生效后请重新申请证书；这通常需要几个小时。', // 85d264c8
    'err.CERTIFICATE_DOMAIN_NOT_POINTED.mail_name': '未申请证书，也未更改任何内容：{names} 尚未指向此服务器。请将其 A 记录指向 {ip}，或取消勾选邮件名称并申请不含它的证书。更改生效后请重新申请；这通常需要几个小时。', // 32f8c427
    'dnsov.loading': '正在从互联网读取 DNS 情况…', // 27c67b44
    'dnsov.readFailed': '刚才无法读取 DNS 情况；一分钟后会重新读取。', // 3c45a756
    'dnsov.readFailedKept': '最近一次读取失败；您看到的是 {time} 读取的内容。', // ab4c69a2
    'dnsov.checkedAt': '检查于 {time}；大约每分钟重新检查一次。', // ca0df212
    'dnsov.checkNow': '立即检查', // 2937cffb
    'dnsov.checkNowIn': '{seconds}秒后可以重新检查。', // fa9e8e87
    'dnsov.thisServer': '此服务器', // 524e9b69
    'dnsov.thisServerNamed': '此服务器（{name}）', // 8d7a14e0
    'dnsov.peerServer': '已加入的服务器', // 1c8ca93e
    'dnsov.peerServerNamed': '已加入的服务器（{name}）', // f642570f
    'dnsov.firstServer': '第一台服务器', // 832d4edf
    'dnsov.firstServerNamed': '第一台服务器（{name}）', // 2ee1678f
    'dnsov.peerNotJoined': '将加入的服务器 · 尚未连接', // 9210c635
    'dnsov.s.setup_not_done.title': '服务器设置尚未完成', // 7ff95089
    'dnsov.s.setup_not_done.why': '服务器设置尚未完成，因此还没有可检查的 DNS 情况。', // 1a5ef017
    'dnsov.s.setup_not_done.who': '您，在“服务器设置”中操作。', // 74841728
    'dnsov.s.setup_not_done.next': '打开“服务器设置”并完成设置。', // 481cc720
    'dnsov.s.setup_not_done.then': '之后，此页面会显示您的名称以及互联网返回的结果。', // 3698be74
    'dnsov.s.join_waiting.title': '初始设置正在等待服务器加入', // 45c38e75
    'dnsov.s.join_waiting.why': '还没有服务器加入 {domain} 的设置。', // 60a5f4a5
    'dnsov.s.join_waiting.who': '您，在将加入的服务器上操作。', // 960121cd
    'dnsov.s.join_waiting.next': '在该服务器上运行初始设置，并输入此服务器的地址及其加入代码（在下方创建代码）。', // 10c5171c
    'dnsov.s.join_waiting.then': '该服务器加入后，初始设置会自动继续。', // 04b7555c
    'dnsov.s.setup_running.title': '服务器设置仍在进行', // 2193758f
    'dnsov.s.setup_running.why': '{domain} 的 DNS 是当前正在进行的设置的一部分。', // 5b0ac290
    'dnsov.s.setup_running.who': '请关注设置页面；需要您处理时，那里会有说明。', // f8d00a76
    'dnsov.s.setup_running.next': '打开服务器设置。', // 29b52844
    'dnsov.s.setup_running.then': '设置完成后，此页面会显示最终情况。', // 83a115ef
    'dnsov.s.main_not_serving.title': '主 DNS 服务器未提供 {domain}', // 98b50efe
    'dnsov.s.main_not_serving.why': '{main} 有响应，但没有 {domain} 的应答：它没有提供该域名的列表。', // 8755939c
    'dnsov.s.main_not_serving.who': '您，在 {main} 上操作。', // 7786574a
    'dnsov.s.main_not_serving.next': '请在 {main} 上打开下方的“高级”，检查 DNS 程序的状态。', // 05b51065
    'dnsov.s.main_not_serving.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.backup_not_serving.title': '辅助 DNS 服务器未提供 {domain}', // 2ef535a9
    'dnsov.s.backup_not_serving.why': '{backup} 有响应，但没有 {domain} 的应答。您的域名仍由 {main} 应答，但目前没有辅助服务器。', // 5b2fa8c5
    'dnsov.s.backup_not_serving.who': '您，在 {backup} 上操作。', // 4e08f560
    'dnsov.s.backup_not_serving.next': '请在 {backup} 的面板中打开“DNS → 高级”，检查其 DNS 程序及其列表副本。', // 7398e38e
    'dnsov.s.backup_not_serving.then': '其副本重新提供后，此页面会在一分钟内显示。', // 3e00241a
    'dnsov.s.peer_not_joined.title': '将加入的服务器尚未加入', // 1cf36cb0
    'dnsov.s.peer_not_joined.why': '在它加入之前，{domain} 没有辅助 DNS 服务器。', // 1ac3bd37
    'dnsov.s.peer_not_joined.who': '您，在将加入的服务器上操作。', // 960121cd
    'dnsov.s.peer_not_joined.next': '请在该服务器上运行初始设置，并使用此服务器的代码加入。', // 0e733984
    'dnsov.s.peer_not_joined.then': '加入后，此页面会显示两台服务器。', // f84a0e34
    'dnsov.s.registrar_not_pointing.title': '需要在您的域名注册商处完成一项任务：域名服务器', // c0d00dcd
    'dnsov.s.registrar_not_pointing.why': '注册局仍为 {domain} 返回其他域名服务器（{seen}），因此互联网尚未向您的服务器查询。', // ecbf657f
    'dnsov.s.registrar_not_pointing.who': '您，在您注册 {domain} 的公司处操作。', // aca85ec6
    'dnsov.s.registrar_not_pointing.next': '将域名服务器设置为 {names}。', // b27a05de
    'dnsov.s.registrar_not_pointing.then': '此页面每分钟检查一次；更改可能需要几个小时才能生效。', // d8830d63
    'dnsov.s.domain_not_registered.title': '注册局不认识 {domain}', // 12a0d46e
    'dnsov.s.domain_not_registered.why': '没有注册局返回 {domain} 的应答：它可能尚未注册或尚未生效。', // 43960e6b
    'dnsov.s.domain_not_registered.who': '您，在您注册 {domain} 的公司处操作。', // aca85ec6
    'dnsov.s.domain_not_registered.next': '请检查该域名是否已注册并生效，然后将域名服务器设置为 {names}。', // 36c93dc7
    'dnsov.s.domain_not_registered.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.glue_missing.title': '需要在您的域名注册商处完成一项任务：IP 记录（glue）', // 2593629a
    'dnsov.s.glue_missing.why': '{name} 位于 {domain} 内，因此注册局需要它的地址；目前还没有。', // 58571031
    'dnsov.s.glue_missing.who': '您，在您注册 {domain} 的公司处操作。', // aca85ec6
    'dnsov.s.glue_missing.next': '添加 IP 记录 {name} → {ip}（“Child nameservers”、“Host records”或“Glue”）。', // c26f93ab
    'dnsov.s.glue_missing.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.provider_records.title': '您的 DNS 服务商处有记录缺失或不同', // 9f3062c5
    'dnsov.s.provider_records.why': '从互联网查看，{name}（{type}）尚未显示 {value}。', // abccf960
    'dnsov.s.provider_records.who': '您，在您的 DNS 服务商的面板中操作。', // 3a7a2e62
    'dnsov.s.provider_records.next': '将 {name}（{type}）设置为 {value}；下方的表格列出了每条记录及其值。', // 24120c0b
    'dnsov.s.provider_records.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.remote_records.title': '另一个 CelikPanel 上有记录缺失或不同', // 95e87f4b
    'dnsov.s.remote_records.why': '从互联网查看，{name}（{type}）尚未显示 {value}。', // abccf960
    'dnsov.s.remote_records.who': '保存该列表的 CelikPanel 的管理员。', // f23fce4f
    'dnsov.s.remote_records.next': '请在那里检查该记录；此服务器的名称通过 DNS 连接写入那里。', // fed83bfc
    'dnsov.s.remote_records.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.provider_mail.title': '您的 DNS 服务商处有邮件记录缺失或不同', // b116236d
    'dnsov.s.provider_mail.why': '{domain} 的 {kind} 记录不符合此服务器邮件的需要。', // 0bca4de8
    'dnsov.s.provider_mail.who': '您，在您的 DNS 服务商的面板中操作。', // 3a7a2e62
    'dnsov.s.provider_mail.next': '请输入“邮件记录”下显示的值。', // d5a41da1
    'dnsov.s.provider_mail.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.remote_mail.title': '另一个 CelikPanel 上有邮件记录缺失或不同', // d8a912fc
    'dnsov.s.remote_mail.why': '{domain} 的 {kind} 记录不符合此服务器邮件的需要。', // 0bca4de8
    'dnsov.s.remote_mail.who': '保存该列表的 CelikPanel 的管理员。', // f23fce4f
    'dnsov.s.remote_mail.next': '请在那里输入“邮件记录”下显示的值。', // 8fe97871
    'dnsov.s.remote_mail.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.server_unknown.title': '刚才无法查询一台 DNS 服务器', // 9b084174
    'dnsov.s.server_unknown.why': '{server}（{ip}）未响应此次检查；仅凭这一点并不说明它已停机。', // b14d445d
    'dnsov.s.server_unknown.who': '暂时无需任何人处理。', // 441ed85b
    'dnsov.s.server_unknown.next': '如果情况持续，请检查 {server} 是否正在运行，以及端口 53 是否开放。', // 8abfbc92
    'dnsov.s.server_unknown.then': '此页面会在一分钟后再次查询。', // 5ecb20fe
    'dnsov.s.some_unknown.title': '刚才有部分记录无法检查', // ed75dcef
    'dnsov.s.some_unknown.why': '公共解析器未答复所有查询；目前没有发现任何错误。', // 3e5d90a1
    'dnsov.s.some_unknown.who': '无需任何人处理。', // f1908ed2
    'dnsov.s.some_unknown.next': '无需任何操作。', // b6150a5c
    'dnsov.s.some_unknown.then': '此页面会在一分钟后再次查询。', // 5ecb20fe
    'dnsov.s.spreading.title': '有一个名称尚未在整个互联网上更新', // 3e38b912
    'dnsov.s.spreading.why': '{name} 尚未在所有位置显示其地址；更改可能需要几个小时才能对所有人生效。', // 211a5918
    'dnsov.s.spreading.who': '无需任何人处理：等待即可。', // b5de70a4
    'dnsov.s.spreading.next': '无需任何操作。', // b6150a5c
    'dnsov.s.spreading.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.mail_spreading.title': '有一条邮件记录尚未在所有位置更新', // 9ed796b1
    'dnsov.s.mail_spreading.why': '{kind} 记录尚未在整个互联网上显示。', // d3bb3339
    'dnsov.s.mail_spreading.who': '无需任何人处理：等待即可。', // b5de70a4
    'dnsov.s.mail_spreading.next': '无需任何操作。', // b6150a5c
    'dnsov.s.mail_spreading.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.owner_changed.title': '您的列表中 {name} 的值不同', // 8f1e2ca7
    'dnsov.s.owner_changed.why': '{name} 应显示 {value}，但此面板自己的列表中为 {seen}。这是列表中的更改，而不是延迟；它不会自行消失。', // afb67a25
    'dnsov.s.owner_changed.who': '您，列表的所有者。', // cd6103fd
    'dnsov.s.owner_changed.next': '请在记录编辑器中检查 {name}；除非是您有意更改，否则请将其改回 {value}。', // 36df571f
    'dnsov.s.owner_changed.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.engine_stopped.title': '此服务器的 DNS 程序未在运行', // 2e90e77c
    'dnsov.s.engine_stopped.why': '{engine} 已安装但未在运行，因此 {domain} 无法从此服务器得到应答，初始设置也无法完成其 DNS 检查。', // 0839b64b
    'dnsov.s.engine_stopped.who': '您，此服务器的管理员。', // c18cc4df
    'dnsov.s.engine_stopped.next': '在此服务器的终端中启动它：sudo systemctl start {unit}', // e5c0496e
    'dnsov.s.engine_stopped.then': '初始设置和此页面会在一分钟内自动重新检查；无需其他操作。', // a317064e
    'dnsov.s.engine_series_untested.title': 'PowerDNS 已更新到未经测试的版本', // a43f8cbc
    'dnsov.s.engine_series_untested.why': '系统更新将此服务器上的 PowerDNS 升级到 CelikPanel 尚未测试的版本。PowerDNS 会继续以现有记录应答。', // 3104f950
    'dnsov.s.engine_series_untested.who': '无需任何人在服务器上撤销任何操作；下一步是更新 CelikPanel。', // 2a014606
    'dnsov.s.engine_series_untested.next': '当某个版本注明已测试此 PowerDNS 版本时，请从 CelikPanel 自己的更新页面进行更新。', // df1cb7f5
    'dnsov.s.engine_series_untested.then': '在此之前，CelikPanel 不会在此服务器上发布任何 DNS 更改（新域名和记录编辑需要等待）；已安装的 PowerDNS 通过测试后会自动继续。此页面每分钟重新检查一次。', // fc875497
    'dnsov.s.engine_owner_changed.title': '在 CelikPanel 之外被更改', // 4b53c169
    'dnsov.s.engine_owner_changed.why': '此服务器的 DNS 程序提供的列表在 CelikPanel 之外被更改（例如使用 rndc）。', // acdd8e2b
    'dnsov.s.engine_owner_changed.who': '您，此服务器的所有者。', // 1203e875
    'dnsov.s.engine_owner_changed.next': '保留您的更改：无需任何操作，CelikPanel 不会覆盖它。', // 0acfdc55
    'dnsov.s.engine_owner_changed.then': '在此期间，CelikPanel 不会在此服务器上发布任何 DNS 更改（面板的记录编辑器也无法发布）；此版本不支持在直接编辑之后将此 DNS 程序交还给 CelikPanel。此页面每分钟重新检查一次。', // 131837bd
    'dnsov.s.backup_first_copy.title': '辅助 DNS 服务器正在获取第一份副本', // 050cf015
    'dnsov.s.backup_first_copy.why': '{backup} 尚未收到列表的第一份副本，因此还没有 {domain} 的应答。', // bf9140cc
    'dnsov.s.backup_first_copy.who': '无需任何人处理：列表会自动复制。', // 803349ac
    'dnsov.s.backup_first_copy.next': '无需任何操作。', // b6150a5c
    'dnsov.s.backup_first_copy.then': '获得副本后即会应答；此页面每分钟检查一次。', // 898828d1
    'dnsov.s.ok_mail_kept.title': '您的名称正确；邮件仍发往旧邮件服务器', // d94c81d9
    'dnsov.s.ok_mail_kept.why': '您选择暂时保留旧邮件服务器，因此 {domain} 的 MX 仍指向它。', // c05aa606
    'dnsov.s.ok_mail_kept.who': '您，在准备好之后操作。', // f3b02573
    'dnsov.s.ok_mail_kept.next': '在“邮件记录”下，“将邮件指向……”会在您确认后更改 MX。', // a8a4e1f7
    'dnsov.s.ok_mail_kept.then': '在此之前，您的邮件不会有任何变化。', // 2069fd10
    'dnsov.s.dkim_pending.title': '您的邮件需要完成一项任务：签名密钥（DKIM）', // 60c637f3
    'dnsov.s.dkim_pending.why': '{domain} 的 DKIM 密钥尚未创建，因此发出的邮件没有签名，可能会被标记为垃圾邮件。', // 15d01aee
    'dnsov.s.dkim_pending.who': '您，在此页面上操作。', // 58dc7d9a
    'dnsov.s.dkim_pending.next': '点击下方的“创建邮件签名密钥（DKIM）”：邮件步骤会在现有设置上运行并创建密钥。设置中的其他内容不变。', // 91943dea
    'dnsov.s.dkim_pending.then': '密钥创建后，此页面会显示密钥及其记录。', // aa0e8603
    'dnsov.s.ok_mail_elsewhere.title': '您的名称正确；MX 指向您设置的邮件服务器', // 3120b574
    'dnsov.s.ok_mail_elsewhere.why': '{domain} 的 MX 为 {seen}，是您在列表中设置的。', // 3942a038
    'dnsov.s.ok_mail_elsewhere.who': '无需任何人处理。', // f1908ed2
    'dnsov.s.ok_mail_elsewhere.next': '如果 {domain} 的邮件应发往此服务器，请在记录编辑器中更改 MX。', // dbbda8bd
    'dnsov.s.ok_mail_elsewhere.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.mail_no_mx.title': '列表中没有 {domain} 的 MX 记录', // de7db505
    'dnsov.s.mail_no_mx.why': '没有 MX 记录，邮件就无法投递到 {domain}。', // daab8aea
    'dnsov.s.mail_no_mx.who': '您，列表的所有者。', // cd6103fd
    'dnsov.s.mail_no_mx.next': '请在记录编辑器中添加 MX 记录；它指明接收邮件的服务器。', // a41fda77
    'dnsov.s.mail_no_mx.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.mail_not_in_list.title': '列表中没有 {domain} 的 {kind} 记录', // 2827ea24
    'dnsov.s.mail_not_in_list.why': '{name}（{kind}）不在此服务器中 {domain} 的 DNS 记录里，因此在互联网上任何位置都不会显示。等待并不会添加它。', // 1cc07327
    'dnsov.s.mail_not_in_list.who': '您，列表的所有者。', // cd6103fd
    'dnsov.s.mail_not_in_list.next': '请在记录编辑器（该域名的“域名与 DNS”部分）中，使用“邮件记录”下显示的值添加 {kind} 记录。', // 6c424538
    'dnsov.s.mail_not_in_list.then': '此页面每分钟重新检查一次；记录加入列表后就会显示。', // ee6df089
    'dnsov.s.ok_optional_glue.title': '您的名称正确；有一条可选的 IPv6 记录未在注册局登记', // 2b53fa5a
    'dnsov.s.ok_optional_glue.why': '注册局没有 {name} 的 IPv6 地址（glue）。没有它，一切也能通过 IPv4 正常工作；等待并不会添加它。', // 48e72a59
    'dnsov.s.ok_optional_glue.who': '您，仅当您的域名服务器也需要通过 IPv6 应答时。', // 09ff35e1
    'dnsov.s.ok_optional_glue.next': '请在您注册 {domain} 的公司处添加 IP 记录 {name} → {ip}（“Child nameservers”、“Host records”或“Glue”）。', // 597b9b6f
    'dnsov.s.ok_optional_glue.then': '此页面每分钟重新检查一次；在此之前，下方的行仍标记为可选。', // 5a18b918
    'dnsov.s.ok.title': '一切正常', // 9ca4e315
    'dnsov.s.ok.why': '从互联网看，{domain} 及其名称均正确。', // 58458ca5
    'dnsov.s.ok.who': '无需任何人处理。', // f1908ed2
    'dnsov.s.ok.next': '无需任何操作。', // b6150a5c
    'dnsov.s.ok.then': '此页面每分钟重新检查一次。', // 3b449948
    'dnsov.s.check_running.title': '检查仍在进行', // 808d2804
    'dnsov.s.check_running.why': '仍在向互联网查询。', // c1321f92
    'dnsov.s.check_running.who': '无需任何人处理。', // f1908ed2
    'dnsov.s.check_running.next': '无需任何操作。', // b6150a5c
    'dnsov.s.check_running.then': '收到结果后会在此显示。', // 263d7d9b
    'dnsov.servers.title': '您的 DNS 服务器', // 10dcc45c
    'dnsov.servers.main': '主 DNS 服务器', // 4dd66a64
    'dnsov.servers.backup': '辅助 DNS 服务器', // 9810fe5e
    'dnsov.servers.single': '单台 DNS 服务器', // e773d018
    'dnsov.servers.software': 'DNS 程序：{name}', // 98875bc1
    'dnsov.servers.noSoftware': '没有 DNS 程序', // fdf16335
    'dnsov.servers.answers.ok': '正在应答', // 1a2e91bf
    'dnsov.servers.answers.okSingle': '正在应答 · 无辅助服务器', // 16d806ca
    'dnsov.servers.answers.not_serving': '有响应，但没有该域名的应答', // 546f3953
    'dnsov.servers.answers.waiting': '尚未收到第一份副本', // e94209b7
    'dnsov.servers.answers.unknown': '刚才无法查询', // 55fb0ed8
    'dnsov.servers.answers.not_joined': '尚未连接', // 2c53805e
    'dnsov.servers.help': '所有列表都在主 DNS 服务器上编辑；辅助服务器保留副本，并在主服务器不应答时应答。', // 270e477b
    'dnsov.home.title': '域名列表的保存位置', // 2c945e6a
    'dnsov.home.provider': '在您的外部 DNS 服务商处（Cloudflare、Amazon Route 53 等）', // 7117ca7c
    'dnsov.home.remote': '在另一个 CelikPanel 上', // 732c7884
    'dnsov.home.providerNone': '您的服务器上没有 DNS 程序；端口 53 已关闭。', // 736cb2a3
    'dnsov.home.remoteNone': '此服务器上没有 DNS 程序。', // 3ceb420f
    'dnsov.home.providerHelp': '您在服务商的面板中更改记录；此页面检查从互联网看到的情况，并显示正确的值。在此版本中，面板不会自行写入服务商处。', // a5e32145
    'dnsov.home.remoteHelp': '记录保存在另一个 CelikPanel 上；此服务器的名称会写入那里。', // c2bf7ef4
    'dnsov.join.title': '加入服务器', // 817aab54
    'dnsov.join.waiting': '初始设置正在等待服务器加入：请在此创建其代码，并在该服务器上输入。', // 62e2843a
    'dnsov.join.setup_not_done': '服务器只能在服务器设置期间加入。请先完成设置。', // 72e72777
    'dnsov.join.standalone_bind': '此服务器是您唯一的 DNS 服务器，运行 BIND。在此版本中，无法为运行中的 BIND 增加辅助 DNS 服务器；您添加的服务器仍可通过自己的设置托管网站和邮件。', // 0b8c397a
    'dnsov.join.standalone_pdns': '此服务器是您唯一的 DNS 服务器。PowerDNS 的辅助 DNS 服务器在“高级 → DNS 设置”下配对。', // 26120519
    'dnsov.join.external': '您的列表在 DNS 服务商处：您添加的服务器运行自己的设置，其记录在服务商处添加。', // b998d6e8
    'dnsov.join.remote': '您的列表在另一个 CelikPanel 上：您添加的服务器使用同一 DNS 连接运行自己的设置。', // c0c63147
    'dnsov.join.backup': '此服务器是辅助 DNS 服务器；配对在主 DNS 服务器上管理。', // b4a32b47
    'dnsov.join.openSetup': '打开服务器设置', // af5096b7
    'dnsov.names.title': '{domain} 下的名称', // 20ba4b5e
    'dnsov.names.titleNoDomain': '此服务器的名称', // 9104a994
    'dnsov.names.name': '名称', // dcd1d522
    'dnsov.names.pointsTo': '应显示', // a57e32d5
    'dnsov.names.seen': '从互联网看到的情况', // 797735e8
    'dnsov.names.kind.panel': '面板地址', // 3493c591
    'dnsov.names.kind.mail': '邮件服务器和网页邮箱', // a16b079b
    'dnsov.names.kind.ns': 'DNS 服务器名称', // 398135c2
    'dnsov.names.kind.nameservers': '域名注册商处的域名服务器', // 230575a5
    'dnsov.names.kind.glue': '域名注册商处的 IP 记录（glue）', // 2c472dc7
    'dnsov.names.optional': '可选', // ec91fdd9
    'dnsov.names.optionalGlue': '可选：如果域名服务器需要通过 IPv6 应答，请在您的域名注册商处添加 {name} → {ip}。没有它，一切也能通过 IPv4 正常工作。', // df812112
    'dnsov.names.none': '还没有需要检查的名称。', // c71a8078
    'dnsov.state.ok': '正确', // 15a596e3
    'dnsov.state.missing': '尚未看到', // 08a5e8af
    'dnsov.state.different': '看到的是其他值：{seen}', // 8e85cb22
    'dnsov.state.not_yet': '尚未在注册局登记', // 3f3d66e2
    'dnsov.state.not_yetSeen': '注册局中为：{seen}', // 57b8d32e
    'dnsov.state.ownDiffers': '您自己的列表中为其他值：{seen}', // 585ba1fb
    'dnsov.state.unknown': '无法检查', // 06ae5eb7
    'dnsov.state.kept': '仍是您的旧邮件服务器：{seen}', // d948fffc
    'dnsov.state.owner': '您设置的邮件服务器：{seen}', // ba93754b
    'dnsov.state.none': '列表中没有 MX 记录', // 42dcdf15
    'dnsov.state.pending': '密钥由邮件设置创建', // 880263e3
    'dnsov.names.where.zone': '保存在此面板的列表中。', // ea73ea7a
    'dnsov.names.where.main': '保存在主 DNS 服务器上（{panel}）。', // b2e78a83
    'dnsov.names.where.provider': '保存在您的 DNS 服务商处：如果某条记录不是“正确”，请在那里输入所示的值；此页面会自动重新检查。', // ab8a7cb5
    'dnsov.names.where.remote': '保存在另一个 CelikPanel 上。', // 87e93851
    'dnsov.names.locked': '服务器自身的名称（面板和 DNS 名称）只能通过“服务器设置”更改；意外更改会中断面板或 DNS 访问。', // c6dda782
    'dnsov.mail.title': '邮件记录', // 2858837d
    'dnsov.mail.receiver': '{server} 接收 {domain} 的邮件；其邮件名称为 {host}。', // 816e212c
    'dnsov.mail.kind.mx': 'MX（邮件投递到哪里）', // fc3d8589
    'dnsov.mail.kind.spf': 'SPF（谁可以发信）', // b8bb3129
    'dnsov.mail.kind.dkim': 'DKIM（签名密钥，选择器 celik）', // 8276597b
    'dnsov.mail.kind.dmarc': 'DMARC（策略）', // d194f569
    'dnsov.mail.expected': '值：{value}', // 7991826a
    'dnsov.mail.dkimPeer': '该密钥属于配对服务器；任何已发布的密钥都算有效。', // 5ae70795
    'dnsov.mail.move': '将邮件指向 {server}', // e4a7a118
    'dnsov.mail.confirmTitle': '将 {domain} 的邮件指向 {server}？', // fd59c667
    'dnsov.mail.confirmBody': 'MX 记录目前为 {old}，将改为 {host}。读取过旧记录的服务器可能会继续使用它，最长 {ttl}（其 TTL）；此后，{domain} 的新邮件会到达 {server}，而不是您的旧邮件服务器。请先在 {server} 上创建邮箱：发往没有邮箱的地址的邮件会被拒收。已在旧服务器上的邮件会留在那里。', // f4fec025
    'dnsov.ttl.seconds': '{n}秒', // 996a4adc
    'dnsov.ttl.minutes': '{n}分钟', // 9a36ae74
    'dnsov.ttl.hours': '{n}小时', // e2f49aad
    'dnsov.ttl.oneHour': '一小时', // beac0887
    'dnsov.ttl.oneMinute': '一分钟', // de2701f4
    'dnsov.mail.savedNotPublished': 'MX 记录已保存在列表中，指向 {host}，但尚无法发布到 DNS 服务器。请打开下方的“高级”查看 DNS 程序的状态；已保存的记录会随下一次发布一起发布。', // f9225ac3
    'dnsov.mail.confirm': '立即指向', // 24e44da4
    'dnsov.mail.cancel': '暂不', // a0e63d7c
    'dnsov.mail.moving': '正在更改 MX 记录…', // afc55e3d
    'dnsov.mail.moved': 'MX 记录现在指向 {host}。更改会在接下来的几个小时内生效；此页面会随之显示进展。', // 8c1a0067
    'dnsov.mail.manyMX': '{domain} 有{count}条 MX 记录，因此面板不会替您选择：请在记录编辑器中更改。', // 60da37e6
    'dnsov.mail.noMX': '列表中没有找到 MX 记录；请在记录编辑器中添加一条。', // 97eed6a7
    'dnsov.mail.refused': '记录未更改：{reason}', // 4cd0a365
    'dnsov.mail.readFailed': '无法读取记录列表，因此未更改任何内容。请稍后重试。', // 714487ad
    'dnsov.mail.lost': '未收到响应，因此 MX 是否已更改尚不清楚。未再次发送任何内容；页面正在重新读取记录。', // 921d6794
    'dnsov.own.title': '您添加的记录', // 3e453783
    'dnsov.own.here': '您自己的记录（用于验证的 TXT、商店的 CNAME 等）在记录编辑器中添加和编辑。面板会自行管理其网站、邮件和服务器名称的记录。', // 299d01de
    'dnsov.own.open': '打开记录编辑器', // ace299a5
    'dnsov.own.main': '您自己的记录在主 DNS 服务器的 DNS 页面上添加（{panel}）；此服务器保留副本。', // f1efca12
    'dnsov.own.provider': '您直接在 DNS 服务商的面板中添加自己的记录。', // e85159dd
    'dnsov.own.remote': '您在另一个 CelikPanel 的 DNS 页面上添加自己的记录。', // 6259c6b0
    'dnsov.own.none': '此服务器上还没有 DNS 列表。', // a17b9c6a
    'dnsov.advanced': '高级', // 9f088dbe
    'dnsov.advancedHelp': 'DNS 程序、配对和技术设置；日常使用中不需要。', // f16b361f
    'dnsov.site.title': '还没有网站', // f78c28a6
    'dnsov.site.optional': '可选', // ec91fdd9
    'dnsov.site.why': '{domain} 和 www.{domain} 尚未在此服务器上显示网站。', // 35ebc30b
    'dnsov.site.help': '表单打开时会填好名称；在您于表单中确认之前，不会创建任何内容。', // 44a2c88a
    'dnsov.site.add': '托管网站', // c211ffb0
    'dnsov.site.later': '稍后', // 73b6e48a
    'dnsov.site.added': '网站已添加。上传您的文件：域名 → 该网站 → 文件。', // 9d07a985
    'dnsov.site.skipped': '您可以随时在“域名”下添加网站。', // 195999ad
    'dnsov.site.keptTitle': '该网站的部分名称已指向其他位置', // cba98e29
    'dnsov.site.keptWhy': '您的列表中已有 {names}。这些名称未更改任何内容。', // 841c9882
    'dnsov.site.keptWho': '您，时间由您决定。', // 64f53760
    'dnsov.site.keptNext': '在记录编辑器中将它们指向此服务器（{ip}），或保持原样。', // 037e360f
    'dnsov.site.keptThen': '它们指向此处后，网站就会在这些名称上响应；其他名称已经可以。', // 4d861942
    'dnsov.site.openDNS': '打开 DNS 页面', // 53f6ae5d
    'dnsov.checkTool.ownerChanged': '此服务器上的 DNS 检查工具曾被手动更改，因此 CelikPanel 将其保留，不会替换。在它恢复为 CelikPanel 的工具之前，主 DNS 服务器上的删除操作会一直等待。要使用此版本的检查工具，请服务器管理员在此服务器上运行一次以下命令：', // 6e63071a
    'err.DNS_ENGINE_CHANGE_NOT_COMMITTED.pdns_database_side_file_earlier_settings': '未更改任何内容，PowerDNS 继续应答：其数据库旁有附属文件（pdns.sqlite3-wal、-shm 或 -journal），因此 CelikPanel 无法证实其区域。此服务器的 PowerDNS 设置由早期的 CelikPanel 版本写入，只要 PowerDNS 在运行就会保留这些文件。请服务器管理员打开“组件”中的 PowerDNS 并点击“运行自动修复”，这会写入此版本的设置并重启 PowerDNS，然后重新启动同一更改。', // 097d4e72
    'err.DNS_ENGINE_CHANGE_NOT_COMMITTED.pdns_database_side_file_earlier_settings_no_repair': '未更改任何内容，PowerDNS 继续应答：其数据库旁有附属文件（pdns.sqlite3-wal、-shm 或 -journal），因此 CelikPanel 无法证实其区域。此服务器的 PowerDNS 设置由早期的 CelikPanel 版本写入，只要 PowerDNS 在运行就会保留这些文件。在此版本中，无法在此服务器上切换到 BIND 或更换其他 DNS 程序；其他一切继续正常工作。', // c3e06663
    'err.DNS_ENGINE_CHANGE_NOT_COMMITTED.pdns_authority_outside_manifest': '未更改任何内容，PowerDNS 继续应答：PowerDNS 提供了并非由 CelikPanel 发布的区域、记录或密钥（例如在 CelikPanel 之外于服务器上添加的内容），切换会将其遗漏。请服务器管理员在 CelikPanel 中添加该区域，或将其从 PowerDNS 中移除，然后重新启动同一更改。', // 640bcca4
    'err.DNS_PUBLICATION_FAILED.dns_peer_enrollment_required': 'DNS 更改已保存在此服务器上，但尚未证实辅助 DNS 服务器已移除该区域：两台服务器之间未设置检查访问权限。如果两台 CelikPanel 服务器通过初始设置的加入代码建立连接，初始设置会自动设置该权限，任一服务器的设置页面都会说明为何尚未设置；否则，请两台服务器的管理员使用所有者工具 dns-peer-enroll 设置一次（如果辅助 DNS 服务器运行 PowerDNS，请在每条命令中添加 --engine pdns）：在此处运行 primary-prepare，在辅助 DNS 服务器上运行 secondary-install 和 secondary-host-key，然后在此处运行 primary-activate。CelikPanel 每隔几分钟自动重新检查同一次发布；问题解决后会从停止处继续。', // 462810b3
    'err.DNS_PUBLICATION_FAILED.dns_peer_enrollment_changed': 'DNS 更改已保存，但与辅助 DNS 服务器的检查登记无法信任。此服务器的管理员必须检查其中关于辅助 DNS 服务器的身份记录及凭据登记。CelikPanel 每隔几分钟自动重新检查同一次发布；问题解决后会从停止处继续。', // e6d826c8
    'err.DNS_PUBLICATION_FAILED.dns_peer_inspection_unknown': 'DNS 更改已保存，但无法完成对辅助 DNS 服务器的认证检查。请此服务器的管理员和辅助 DNS 服务器的所有者检查辅助服务器是否仍允许此服务器的检查。CelikPanel 每隔几分钟自动重新检查同一次发布；问题解决后会从停止处继续。', // 1549f286
    'err.DNS_PUBLICATION_FAILED.dns_peer_native_unknown': 'DNS 更改已保存，但对辅助 DNS 服务器的本机检查未能证实已删除的区域不存在。辅助 DNS 服务器的所有者必须检查其已加载的区域和传送状态。CelikPanel 每隔几分钟自动重新检查同一次发布；问题解决后会从停止处继续。', // f65f2e5d
    'err.DNS_PUBLICATION_FAILED.dns_peer_journal_unknown': '该域名已从此服务器的 DNS 中移除；辅助 DNS 服务器是否也已移除尚未确认，因为此服务器未能完成上一次检查。您无需任何操作。CelikPanel 会自动重新检查同一次发布（间隔最长5分钟）；确认之后，删除会自动完成。', // 2ab9784f
    'err.DNS_PUBLICATION_FAILED.dns_peer_journal_unresolved': '该域名已从此服务器的 DNS 中移除，但此服务器用于确认辅助 DNS 服务器也已移除该域名的记录，处于 CelikPanel 无法自行处理的状态。由谁处理：此服务器的管理员；如果不是您，请告知管理员。CelikPanel 不再每隔几分钟检查此项；管理员处理好之后，再次删除该域名即可继续同一次删除。', // ec667f3b
    'err.DNS_PUBLICATION_FAILED.dns_peer_owner_edit_unknown': 'DNS 更改已保存，但在验证期间，本地或辅助 DNS 服务器的证据发生了变化。此服务器的管理员必须将已接受的操作与 DNS 的本机配置进行核对：比较两台服务器上的目录区域和区域序列号。CelikPanel 每隔几分钟自动重新检查同一次发布；问题解决后会从停止处继续。', // daa3783c
    'err.DNS_PUBLICATION_FAILED.dns_peer_proof_internal': 'DNS 更改已保存在此服务器上，但删除尚未得到确认：此服务器无法运行自己对辅助 DNS 服务器的检查。未发现任何一方服务器所有者进行了更改，两台服务器上都无需撤销任何内容。请服务器所有者在此服务器上使用 sudo journalctl -u celikpanel-agent | grep peer 查看 CelikPanel Agent 日志，并将这些内容报告给 CelikPanel。在 CelikPanel Agent 更新修复此问题之前，重新检查没有帮助；CelikPanel 每隔几分钟自动重新检查同一次发布，因此更新之后会从停止处继续，无需点击任何按钮。在此之前，删除保持待处理状态，DNS 应答不受影响。', // 00e68888
    'err.DNS_PUBLICATION_FAILED.dns_peer_proof_timeout': '该域名已从此服务器的 DNS 中移除；辅助 DNS 服务器是否也已移除尚未确认，因为检查未能及时完成。现在无需任何人处理：CelikPanel 会自动重新检查同一次发布（间隔最长5分钟），然后自动完成删除。如果情况持续约一刻钟，服务器管理员会收到说明处理方法的通知。', // 0f181729
    'err.DNS_PUBLICATION_FAILED.dns_peer_proof_timeout.local_check': '超时的是此服务器自己负责的检查部分，而不是辅助 DNS 服务器。', // 2c1edea2
    'err.DNS_PUBLICATION_FAILED.dns_peer_proof_timeout.peer_exchange': '未及时到达的是辅助 DNS 服务器的响应：它可能已关机、正在重启，或无法从此服务器连接。', // 64fb6f8d
    'err.DNS_PUBLICATION_FAILED.dns_peer_catching_up': 'DNS 更改已保存并在此服务器上生效，但辅助 DNS 服务器尚未同步：它未在检查时限内确认更改（可能正在重启、离线或短暂无法连接）。无需任何人处理：CelikPanel 会自动重新检查同一次发布，首次在约15秒后，之后间隔逐渐延长（最长5分钟），辅助服务器同步后即会完成；“DNS 与关联服务器”会显示下一次检查。在此之前，其他 DNS 更改需要等待。如果情况持续，请服务器管理员检查辅助 DNS 服务器是否正在运行，以及能否从此服务器通过 TCP 端口 53 连接。', // 4cf36987
    'err.DNS_PUBLICATION_FAILED.dns_peer_catalog_transfer_refused': 'DNS 更改已保存在此服务器上，但尚未证实辅助 DNS 服务器已移除该区域：辅助 DNS 服务器的 named 拒绝了检查程序对目录区域的本地传送（allow-transfer）。请辅助 DNS 服务器的所有者在该服务器上允许来自回环地址的此传送。如果辅助 DNS 服务器的 DNS 由此版本的 CelikPanel 设置，则已经允许；如果由早期版本设置，则会在 CelikPanel 下次写入该服务器的 DNS 配置时加入。如果您运行的辅助 DNS 服务器不使用 CelikPanel，请在 named 配置中将 127.0.0.1 和 ::1 添加到目录区域的 allow-transfer，并重新加载 named。CelikPanel 每隔几分钟自动重新检查同一次发布；问题解决后会从停止处继续。', // 84b55442
    'err.DNS_PUBLICATION_FAILED.agent_mutations_held': 'DNS 更改已保存，但此服务器上的 CelikPanel Agent 暂缓所有更改：它无法确认此前一项操作的结果，Agent 日志中会指出该操作。网站、邮件和 DNS 应答仍在运行。下一步：请服务器所有者在此服务器上重启 CelikPanel Agent（sudo systemctl restart celikpanel-agent）；它会在启动时重新检查同一操作，并在证实后解除暂缓。然后重试同一更改（对于域名删除，请使用“重试此删除”）；它会从停止处继续，不会重复执行任何内容。如果重启后再次出现暂缓，请保持服务器原样，并将 sudo journalctl -u celikpanel-agent -n 200 的输出发送给 CelikPanel 技术支持。', // 3cc02749
    'err.DNS_PUBLICATION_FAILED.bind_rndc_unavailable': 'DNS 更改已保存，但此服务器无法证实该区域已移除：由于没有可用的 rndc 密钥，无法向 named 查询区域状态。请服务器所有者在此服务器上解决：运行 sudo rndc-confgen -a，然后运行 sudo systemctl restart named。重启会短暂中断此服务器的 DNS 应答；在 Debian 上，单元名称同样是 named，密钥为 /etc/bind/rndc.key。然后使用“重试此删除”重试同一次发布。在此之前，删除保持待处理状态，不会更改其他内容，DNS 应答不受影响。', // a53de21b
    'err.DNS_PUBLICATION_FAILED.dns_not_listening': 'DNS 更改已保存，但尚未发布：此服务器的 DNS 服务在此服务器自己的任何地址上都没有响应（未在那里监听端口 53），因此无法检查该更改，也未更改服务器上的任何内容。此服务器上的其他更改不会暂缓。由谁处理：服务器管理员。下一步：在“DNS 与关联服务器”下检查 DNS 服务是否正在运行；如果其监听地址曾被手动更改，请将此服务器的公共地址加回。然后重试同一次发布；它会从停止处继续。', // d2a74432
    'dnsstate.pair_pending.todo_held': '请完成辅助服务器的设置，或在“DNS 与关联服务器”下检查配对。此区域中已保存的别名记录会在其确认后自动发布（每小时重试一次）；无需为它们重复任何操作。', // 3601e10c
    'dnsstate.switching.todo_held': '请在“DNS 与关联服务器”下关注切换进展。此区域中已保存的别名记录会在切换结束后自动发布（每小时重试一次）；无需为它们重复任何操作。', // 872b1e58
    'dnsstate.not_running.todo_held': '请在“DNS 与关联服务器”下启动它。之后，此区域中已保存的别名记录会自动发布（每小时重试一次）；无需为它们重复任何操作。', // 20ffa055
    'domains.delete.lost.site': '网站、其文件、额外的 FTP 登录账户、计划任务和日志', // 4f6c67e8
    'domains.delete.lost.mail': '其邮箱和转发：不再接受发往这些地址的邮件', // aa08f7ff
    'domains.delete.lost.dns': '其在 CelikPanel 中的 DNS 记录及 SSL 证书', // cf723e55
    'domains.delete.lost.schedule': '其备份计划', // 662383c5
    'domains.delete.kept.databasesUnread': '刚才无法读取该域名的数据库，因此不会删除任何数据库：它们保留在“数据库”页面上，未绑定任何域名。', // 0f0625d1
    'domains.delete.kept.databasesUnbound': '其数据库不会删除：它们保留在“数据库”页面上，未绑定任何域名，您可以在那里管理或删除。', // 6ab7342a
    'domains.delete.kept.databasesUsersUnknown': '其数据库（{n}个）会保留：刚才无法读取其中哪些用户会被移除，因此此处不提供删除。它们会出现在“数据库”页面上，未绑定任何域名，您可以稍后在那里删除。', // 85d2d384
    'domains.delete.databasesOption': '同时删除其数据库（{n}个）', // 46d78e59
    'domains.delete.databasesStay': '未勾选：其数据库（{n}个）连同用户和密码保留在“数据库”页面上，未绑定任何域名。', // c3fc39d5
    'domains.delete.databasesGo': '已勾选：其数据库（{n}个）及其中的所有内容将被删除，如下所列。', // cfbc6238
    'domains.delete.retry': '此删除在之前已启动，会从停止处继续。', // 7f9d4fe8
    'domains.delete.retryKeep': '此删除在之前已启动，会从停止处继续。按当时的选择，其数据库会保留：它们会出现在“数据库”页面上，未绑定任何域名。', // 8d230f80
    'domains.delete.retryDelete': '此删除在之前已启动，会从停止处继续。按当时的选择，其数据库会删除，不再被其他内容使用的用户也会一并删除。', // bc5e80a1
    'domains.delete.kept.backups': '其在此服务器上的备份保留30天，然后删除；远程备份目标中的副本不受影响。', // 0a33a2b6
    'domains.delete.kept.mail': '其邮箱中的邮件及每夜副本保留30天，然后删除。', // 2206e10d
    'domains.delete.kept.dns': '其他 DNS 服务商处的记录不受影响。', // 1c8b492c
    'domains.delete.typeName': '输入 {name} 以删除', // 00b2c784
    'domains.step.done.databasesKept': '已保留的数据库：{n}', // a65a6a0a
    'domains.step.done.databasesDeleted': '已删除的数据库：{n}', // 96280664
    'domains.step.done.noDatabases': '没有需要处理的数据库', // bfba7af9
    'domains.step.done.databases': '已按您的选择处理数据库', // e06b926d
    'domains.step.done.databasesStep': '数据库步骤已完成', // ad34255b
    'domains.step.note.finishing': '已确认从 DNS 中移除。此服务器正在自动移除证书并完成删除；无需任何人处理。', // 32a56b1c
    'domains.step.stillFinishing': '仍在自动完成；无需任何人处理', // 7d56a614
    'domains.deleted.databasesDeleted': '已删除的数据库：{names}。', // 48069c7c
    'domains.deleted.keptTitle': '已保留', // c159e746
    'domains.deleted.row.databases': '数据库：{names}，位于“数据库”页面，未绑定任何域名', // e08c96e4
    'domains.deleted.row.mail': '邮件：{size}，保留至 {date}，然后删除', // 5663fbce
    'domains.deleted.row.backups': '备份：{size}（文件：{n}），保留至 {date}，然后删除', // f72f9797
    'domains.deleted.row.mailNights': '每夜邮件副本：{size}（副本：{n}），保留至 {date}，然后删除', // e047dc68
    'domains.deleted.row.holdingAdmin': '{size} 已移入“维护 → 删除后的残留”，您可以在那里下载或提前删除。', // ad0a3f3c
    'domains.deleted.row.askProvider': '在 {date} 之前，您的服务商可以恢复这些邮件和备份。', // cec3e93e
    'domains.deleted.detailsTitle': '详情', // 45989de4
    'domains.deleted.detail.mail': '邮件：{path}', // 56b4e28b
    'domains.deleted.detail.backups': '备份：{path}', // 8cb6794e
    'domains.deleted.sizeUnknown': '大小尚不清楚', // 454b872c
    'domains.deleted.row.folderOther': '以该网站命名的文件夹留在服务器上：它属于之后创建的同名网站。', // 4b3a0e2b
    'domains.deleted.row.unitKept': '手动更改过的文件访问单元文件留在服务器上；网站的文件夹已卸载。如果不需要该文件，请将其移除。', // 4acd6740
    'domains.deleted.detail.mailNights': '每夜邮件副本：{path}', // b65a83f1
    'domains.deleted.detail.kept': '已保留：{path}', // ca1f06d5
    'domains.deletion.stoppedAskAdmin': '删除在完成之前于服务器上停止；已移除的内容不会恢复。请您的服务器管理员在服务器上查找并解决原因。之后，对此域名使用“重试此删除”：它会从停止处继续。', // 0aef9d99
    'domains.deletion.stoppedAtDatabases': '删除在处理该域名的数据库时停止；网站已移除，DNS 区域未改变。', // 83132154
    'err.DOMAIN_DELETION_FAILED.mail_lists_cleanup_failed': '在将此域名从服务器的发件人限制列表中移除时，删除停止。网站、DNS 区域和数据库均未改变。请服务器管理员在此服务器上打开“邮件 → 发信限制”，解决其报告的问题，然后使用“重试此删除”。不会自动重试。', // e02a5258
    'err.DOMAIN_DELETION_FAILED.site_cleanup_failed': '在从此服务器移除此域名的网站时，删除停止：其中一部分（例如计划任务、日志或文件）无法移除。DNS 区域和数据库均未改变。请服务器管理员在面板日志中找到该部分（sudo journalctl -u celikpanel-panel | grep "domain deletion"），在此服务器上检查，然后使用“重试此删除”，它会重复移除并继续。不会自动重试。', // 30457a57
    'err.DOMAIN_DELETION_FAILED.database_cleanup_failed': '删除在处理该域名的数据库时停止：网站已移除，DNS 区域未改变，尚未删除的数据库仍在列表中。请对此域名使用“重试此删除”：它会删除剩余内容并继续。如果再次停在这里，请服务器管理员确认数据库服务器正在运行（“组件”页面）。不会自动重试。', // 9e67fa92
    'err.DOMAIN_DELETION_PLAN_FIXED': '此删除已按对该域名数据库的另一种选择运行，因此未更改任何内容。请在不更改该选择的情况下使用“重试此删除”；它会按启动时的方式继续。', // 77e548ba
    'holding.left.more': '留在原处的邮件文件夹超出了一个列表可显示的数量，因此只列出其中一部分。将这些内容保留30天后，其余的会在此出现。', // d1ec213b
    'domains.deletionReason.dns_removal_failed_parent': '未能从上级域名的 DNS 区域中移除此子域名，因此删除在此步骤停止。其网站和邮件设置已移除。CelikPanel 不会自动重试，但上级域名区域的下一次成功发布（例如更改其 DNS 记录之后）也会将其移除，届时删除会自动完成。要立即完成，请服务器管理员检查“服务器 → DNS 与关联服务器”，然后使用“重试此删除”。', // dcfa6a8f
    'err.MAIL_COPY_ACTIVE': '正在从其他服务器向其中复制邮件，因此未删除任何内容。请先停止复制（该域名的“邮件”部分，“停止”），然后再删除。', // e189e980
    'domain.sections': '此域名的各部分', // 8829d739
    'domain.section.overview': '概览', // d4b1ea57
    'domain.section.site': '网站', // fa795581
    'domain.section.programs': '程序', // b6747064
    'domain.section.files': '文件', // abc7e989
    'domain.section.mail': '邮件', // 07ed6ccf
    'domain.section.databases': '数据库', // 61d2afe2
    'domain.section.dns': '域名与 DNS', // 9aa5269b
    'domain.section.security': '安全', // 8f6fb4eb
    'domain.section.backups': '备份', // 3334fee2
    'domain.section.advanced': '高级', // 9f088dbe
    'domain.section.notInPlan': '不在套餐中', // e0361a8a
    'domain.onThisPage': '本页内容：', // d8613d35
    'domain.part.type': '网站类型', // 799a755a
    'domain.part.apps': '应用', // 98e33b0f
    'domain.part.php': 'PHP 设置', // cfb9c39c
    'domain.part.fileManager': '文件管理器', // 8106f6bc
    'domain.part.access': 'FTP、SFTP 和 SSH', // 52c2da4a
    'domain.part.connection': '连接', // 639a40e8
    'domain.part.names': '名称', // c3b29e6e
    'domain.part.records': 'DNS 记录', // 00ce5813
    'domain.part.certificate': '证书（HTTPS）', // 737a2148
    'domain.part.cron': '计划任务', // 21c4a0a3
    'domain.part.logs': '日志', // ea2100dc
    'domain.part.toggleOpen': '打开', // ed077f3d
    'domain.part.toggleClose': '关闭', // 7d9eb7ac
    'domain.readOnly': '您只能查看此内容。要进行更改，请向账户所有者申请操作许可。', // 87403460
    'domain.notInPlan.title': '您的套餐不包含“{section}”', // a7696237
    'domain.notInPlan.titleDomain': '此域名的套餐不包含“{section}”', // 0b390564
    'domain.notInPlan.titleAccount': '此账户的套餐不包含“{section}”', // d5ee5104
    'domain.notInPlan.about.mail': '“邮件”为此域名提供自己的邮箱和转发地址。', // 567d2b09
    'domain.notInPlan.about.databases': '数据库保存您的网站及其应用的数据。', // 652926ab
    'domain.notInPlan.about.backups': '备份保存您网站的文件和数据库的副本，以便您在需要时还原。', // cca505de
    'domain.notInPlan.about.files': '“文件”让您在此管理网站的文件，并可通过 FTP 或 SFTP 访问它们。', // 1eb32780
    'domain.notInPlan.whoLabel': '谁可以添加', // cd8e4f7b
    'domain.notInPlan.askLabel': '需要申请的内容', // 63c68c95
    'domain.notInPlan.addLabel': '需要添加的内容', // 02a1fcfb
    'domain.notInPlan.thenLabel': '添加之后', // 9cf0f5c8
    'domain.notInPlan.who.provider': '您的服务商：{who}', // f5da61d9
    'domain.notInPlan.who.administrator': '服务器管理员：{who}', // 83c4b51b
    'domain.notInPlan.who.providerUnnamed': '您的服务商', // 0250475d
    'domain.notInPlan.who.reseller': '如果这是客户的域名，您可以在“用户”页面上该账户的权限中添加。如果是您自己的域名，则由服务器管理员添加。', // c866b2f2
    'domain.notInPlan.who.resellerNamed': '如果这是客户的域名，您可以在“用户”页面上该账户的权限中添加。如果是您自己的域名，则由服务器管理员添加：{who}。', // 8e9cff3d
    'domain.notInPlan.who.team': '账户所有者，可向其服务商申请。', // 67962933
    'domain.notInPlan.ask.own': '将“{right}”添加到您的套餐。', // d7855e00
    'domain.notInPlan.ask.team': '将“{right}”添加到该账户的套餐。', // 07be52c3
    'domain.notInPlan.ask.reseller': '权限“{right}”。', // 18ad6a87
    'domain.notInPlan.then': '此部分会在这里开放。无需安装任何内容。', // f1204f7d
    'domain.notInPlan.openUsers': '打开用户', // c8c051b2
    'domains.subdomainOf': '{name} 的子域名', // 9495f908
    'domains.ssl.active': 'SSL 证书有效', // 23937cb6
    'domains.ssl.none': '无 SSL 证书', // b1d3fc5c
    'domains.ssl.activeUntil': 'SSL 证书有效 · 最后一天为 {date}', // 48ab74e8
    'domains.ssl.activeRenews': 'SSL 证书有效 · 最后一天为 {date}，自动续期', // 17839a9f
    'domains.ssl.expiredOn': 'SSL 证书已过期 · 最后一天为 {date}', // c2247d0c
    'domains.ssl.notUsed': '有 SSL 证书，但网站未使用它', // 212620ac
    'domains.ssl.ends': 'SSL 将在{n}天后到期', // a83641d0
    'domains.ssl.endsOne': 'SSL 将在1天后到期', // 90836e7c
    'domains.ssl.endsToday': 'SSL 将在不到一天内到期', // 05f69379
    'domains.ssl.expired': 'SSL 已过期', // e450ed67
    'domains.ssl.notRenewed': '{text}，续期失败', // 52f84622
    'domains.subdomains.title': '目前无法删除 {name}', // ae622df0
    'domains.subdomains.show': '在列表中显示', // b3f0068c
    'domains.subdomains.more': '{names} 以及另外{n}个', // c9878992
    'err.DOMAIN_HAS_SUBDOMAINS.dns': '{names} 的地址保存在此域名的 DNS 中；如果删除 {domain}，它也会停止工作。请先删除 {names}。', // 85e0ee53
    'err.DOMAIN_HAS_SUBDOMAINS.dns_many': '此域名有{count}个子域名：{names}。它们的地址保存在此域名的 DNS 中；如果删除 {domain}，它们也会停止工作。请先将它们删除。', // 5861067c
    'err.DOMAIN_HAS_SUBDOMAINS.linked': '{names} 是此域名的子域名，只有先将其删除，才能删除 {domain}。请先删除 {names}。', // 4e30c639
    'err.DOMAIN_HAS_SUBDOMAINS.linked_many': '此域名有{count}个子域名：{names}。只有先将它们删除，才能删除 {domain}。请先将它们删除。', // bdc91b54
    'err.DOMAIN_HAS_SUBDOMAINS.hidden': '未删除任何内容：{domain} 下有其他账户的子域名（{count}个）。必须先将它们删除；请联系服务器管理员。', // 5a34996c
    'err.PARENT_DOMAIN_UNAVAILABLE': '未创建任何内容：{domain} 的上级域名正在删除或尚未就绪。请在“域名”页面查看其状态，然后重试。', // 7f209b61
    'domains.deletionReason.deletion_waits_for_subdomains': '此删除已启动，但只要该域名还有子域名就无法结束：{names}。请先删除该子域名；之后此删除会自动继续。如果几分钟后该域名仍在列表中，请使用“重试此删除”。', // bee9e9bc
    'domains.deletionReason.deletion_waits_for_subdomains.hidden': '此删除已启动，但只要该域名还有其他账户的子域名就无法结束。请服务器管理员先将其删除；之后此删除会自动继续。', // 78b51548
    'emg.title': '安全紧急情况', // 32dac6af
    'emg.toolsTitle': '安全紧急情况', // 32dac6af
    'emg.toolsHint': '目前没有任何问题。仅用于 {name} 出现尚无修复的安全漏洞时：您可以逐步将其撤回、停止、切换使用它的网站并将其移除。', // 5b00f305
    'emg.intro': '仅当 {name} 存在安全漏洞且没有可用补丁时使用。共四个独立步骤，从影响最小的开始：撤回、停止、切换网站、移除。绝不会删除任何客户数据。', // 88dcceaa
    'emg.rowBadge': '安全紧急情况进行中', // 32741976
    'emg.area.title': '安全紧急情况', // 32dac6af
    'emg.area.intro': 'PHP、Node.js、MariaDB 和 PostgreSQL 是客户网站直接运行所依赖的程序。如果其中之一出现尚无修复的安全漏洞，您可以逐步将其撤回、停止、切换使用它的网站并将其移除。各程序的工具位于其自己的页面上。其他组件没有此类步骤：它们按常规方式停止或移除。', // 66068066
    'emg.area.none': '没有进行中的安全紧急情况。', // e7b0752a
    'emg.area.openOne': '有进行中的紧急情况', // 522d0327
    'emg.area.unknown': '无法读取是否有进行中的紧急情况。请打开该组件的页面查看。', // 893e9504
    'emg.area.go': '打开 {name} 的紧急步骤', // 2cb75114
    'emg.version': '版本', // dd167905
    'emg.reason': '原因（例如 CVE 编号）；会告知客户', // 0f643e68
    'emg.recommended': '推荐给客户的替代方案（可选）', // 26c3c027
    'emg.recommendedNone': '无推荐', // 1687fa99
    'emg.withdraw': '因安全原因撤回 {name}（第1步）', // 4ec08283
    'emg.withdrawHelp': '任何人都无法再为新内容选择它；使用它的网站继续运行。您可以撤销此操作。', // fc0d1b95
    'emg.reading': '正在读取紧急情况…', // 3a930370
    'emg.readFailed': '无法读取紧急情况。它可能仍在进行；此页面会重试。', // a0fbdfcf
    'emg.stage.withdrawn': '因安全原因已撤回', // df38b18f
    'emg.stage.stopped': '已停止并锁定', // 98ccf3b2
    'emg.stage.removed': '已移除', // 4118fb4f
    'emg.stage.resolved': '已解决', // 5be3c2c8
    'emg.guidance.now': '当前', // fe18013d
    'emg.guidance.who': '由谁处理', // 15f513fc
    'emg.guidance.next': '下一步', // 1ff57a29
    'emg.guidance.resumes': '后续如何进行', // bd3f112f
    'emg.who.administrator': '您（管理员）', // cd915b50
    'emg.who.nobody': '无需任何人处理', // 597d97a4
    'emg.reasonLine': '原因：{reason}', // ae08e67f
    'emg.step.stop': '紧急停止（第2步）', // 931897df
    'emg.step.stopHelp': '将其停止并锁定，使其无法启动；每个受影响的网站都会显示“此网站正在临时维护”。', // 7d9d8ffa
    'emg.step.move': '切换网站（第3步）', // 2b9703b7
    'emg.step.moveHelp': '将每个受影响的网站逐个切换到其他版本，并列出无法切换的网站。', // 65b4f1b7
    'emg.step.remove': '紧急移除（第4步）', // fe709e37
    'emg.step.removeHelp': '即使有网站在使用，也会移除该软件包。文件、数据库和邮箱会保留；网站保持显示维护页面。', // cfccc4c4
    'emg.step.reenable': '重新启用（已安装补丁）', // 273b0c6e
    'emg.step.reenableHelp': '解除锁定并按原样启动，重新显示仍使用它的网站，并告知其客户问题已解决。', // ffe7b32f
    'emg.step.cancel': '撤销撤回', // d8353301
    'emg.step.continue': '继续', // 31fbef16
    'emg.progress': '已完成 {done}/{total} 步', // e8c271da
    'emg.effect.done': '已完成', // 11a6767d
    'emg.effect.pending': '等待中', // 6e293a8c
    'emg.effect.captured': '进行中', // c1f88e9d
    'emg.effect.failed': '失败', // 031a8f0f
    'emg.effect.kept': '保持所有者更改后的状态', // 3963a97f
    'emg.effect.manual': '在此服务器之外', // 12d285a9
    'emg.sites': '受影响的网站（{n}）', // ec9082e4
    'emg.sitesNone': '目前没有网站使用它。', // e777f154
    'emg.siteMaintenance': '维护页面', // 14b4f7db
    'emg.siteMoved': '已切换到 {version}', // 706b6cff
    'emg.notices': '通知：面板中{total}条，已查看{seen}条；邮件已发送{sent}封，等待{pending}封，失败{failed}封，无地址{none}个。', // a111fcef
    'emg.noticesNoMail': '无法从此服务器发送邮件，因此通知只显示在面板中。', // 66dea7f5
    'emg.confirm.title': '{step}: {name}', // 3057db30
    'emg.confirm.affects': '此操作影响', // 7332267f
    'emg.confirm.customers': '客户（{n}）', // 87398c6a
    'emg.confirm.resellers': '代理商（{n}）', // d460b561
    'emg.confirm.offeredBy': '由以下套餐和权限组合提供', // fa5210b0
    'emg.confirm.reason': '此步骤的原因（例如 CVE 编号）', // 8275245c
    'emg.confirm.target': '将网站切换到', // 81be57a2
    'emg.confirm.targetNone': '没有其他已安装且未撤回的版本。请先安装一个。', // a6cca91c
    'emg.confirm.typeName': '输入 {name} 以确认', // 3139a4bf
    'emg.confirm.password': '您的密码', // bbda702b
    'emg.confirm.keepWithdrawn': '保持撤回状态，不允许新的选择', // 18ad333e
    'emg.confirm.submit': '确认', // eebdd24a
    'emg.confirm.lost': '未收到响应，因此该步骤是否已启动尚不清楚。此页面正在重新读取紧急情况；请勿重复点击。', // ee4950d8
    'notice.emg.title': '安全通知：{name}', // 1cfe6013
    'notice.emg.what': '由于安全问题，管理员已在此服务器上停止 {name}。', // 0a7cff7b
    'notice.emg.why': '原因：{reason}', // ae08e67f
    'notice.emg.sites': '以下网站目前显示“此网站正在临时维护”：', // 3d42587f
    'notice.emg.sitesReseller': '您客户（以及您自己）的以下网站目前显示维护页面：', // 089d7a18
    'notice.emg.nothingLost': '未删除任何内容：文件、数据库和邮箱均保留。', // a336a172
    'notice.emg.todo': '该怎么做：将网站切换到其他版本。在新版本上运行后，网站会立即恢复。', // 7a1acbbe
    'notice.emg.todoWhole': '该怎么做：目前无需任何操作；管理员重新启用 {name} 后，网站会恢复。如需帮助，请联系您的服务商。', // 30bcfc23
    'notice.emg.switch': '将 {site} 切换到 {name} {version}', // 27bd40c6
    'notice.emg.switched': '{site} 现在运行于 {name} {version}。', // 03743962
    'notice.emg.switchLost': '未收到响应，因此 {site} 是否已切换尚不清楚。请打开网站查看。', // d6f56785
    'notice.emg.resolvedTitle': '已解决：{name}', // 1a84c8d4
    'notice.emg.resolved': '{name} 的安全问题已解决；网站重新显示自己的页面。您无需任何操作。', // 8865e512
    'notice.emg.seen': '标记为已查看', // 20383a22
    'notice.emg.movedTitle': '您的网站已切换：{name}', // 517d5726
    'notice.emg.moved': '由于 {name} 的安全问题，管理员已将以下网站切换到其他版本；它们重新显示自己的页面：', // 9e5475f9
    'notice.emg.movedSite': '{site} 现在运行于 {name} {version}', // 0e36c45e
    'notice.emg.movedTodo': '未删除任何内容。该怎么做：打开网站并检查是否正常工作；如有异常，请联系您的服务商。', // 6928b401
    'dashboard.audit.action.security.emergency.withdraw': '因安全原因撤回了 {target}', // c8edd3b2
    'dashboard.audit.action.security.emergency.withdraw_cancel': '撤销了对 {target} 的安全撤回', // 4eb3e752
    'dashboard.audit.action.security.emergency.stop': '在安全紧急情况中停止了 {target}', // 03b5508a
    'dashboard.audit.action.security.emergency.move': '在安全紧急情况中将网站从 {target} 切换到其他版本', // 6e382800
    'dashboard.audit.action.security.emergency.remove': '在安全紧急情况中移除了 {target}（未删除客户数据）', // 369a8234
    'dashboard.audit.action.security.emergency.reenable': '在安全紧急情况之后重新启用了 {target}', // f2277e54
    'dashboard.audit.action.security.emergency.continue': '继续执行 {target} 的安全紧急步骤', // 08b7db54
    'dashboard.audit.action.security.emergency.confirm_refused': '确认 {target} 的安全紧急步骤时被拒绝（密码错误）', // 8d7877ec
    'dashboard.audit.action.security.emergency.finished': '完成了一个安全紧急步骤（{target}）', // 174f9eb6
    'dashboard.audit.action.security.emergency.failed': '未能完成一个安全紧急步骤（{target}）', // 45707fca
    'err.EMERGENCY_EXISTS': '此组件已有进行中的紧急情况。请在下方继续。', // cbbd5a1b
    'err.EMERGENCY_BUSY': '此紧急情况的另一个步骤正在进行。请等待其完成；此页面会跟踪进展。未启动任何操作。', // a5fa1596
    'err.EMERGENCY_WRONG_STAGE': '此步骤目前不适用。请按照上方显示的下一步操作。', // f604b1ea
    'err.EMERGENCY_BAD_TARGET': '请选择组件；对于 PHP 和 Node.js，还需选择版本。', // 761e3886
    'err.EMERGENCY_BAD_MOVE_TARGET': '请选择另一个已安装且未撤回的版本。', // 4e0caa74
    'err.EMERGENCY_REASON_REQUIRED': '请填写原因（例如 CVE 编号）。未更改任何内容。', // dab6b5dd
    'err.EMERGENCY_NAME_MISMATCH': '您输入的名称不完全一致。未更改任何内容。', // 747edcf3
    'err.EMERGENCY_WRONG_PASSWORD': '密码不正确。未更改任何内容。', // c8dae86d
    'err.EMERGENCY_IMPERSONATION_REFUSED': '以其他账户的身份登录时无法确认。请先返回您自己的账户。', // fd7c8ef2
    'err.EMERGENCY_TOO_MANY_ATTEMPTS': '密码尝试次数过多。请等待几分钟后重试。未更改任何内容。', // 7bbfd6fd
    'err.VERSION_WITHDRAWN': '{name} 因安全原因在此服务器上已撤回。请选择其他版本。未更改任何内容。', // 6989a553
    'err.SECURITY_EMERGENCY_WITHDRAWN': '未更改任何内容：{name} 因安全原因在此服务器上已撤回，因此不会安装或选择它。管理员会在有修补版本后于“安全紧急情况”页面重新启用它，或改用其他版本。', // 7a0944fa
    'err.SECURITY_EMERGENCY_MAINTENANCE': '此应用已停止，因为其版本存在安全问题。请将网站切换到其他版本；应用会在新版本上启动。', // 84e02f56
    'err.VERSION_WITHDRAWN.offer': '未更改任何内容：{name} 因安全原因在此服务器上已撤回，因此无法提供。在该组件的页面上结束安全紧急情况后，即可重新提供。', // 965dd3a8
    'err.VERSION_WITHDRAWN.action': '打开该组件', // 3e67ebbe
    'err.SERVICE_APP.program_created': '未更改任何内容：有程序或 Python 应用正在使用此域名，而该应用会取代它。请先在“程序”部分移除该程序，或将应用安装到其他域名或子域名。', // 38a4b04f
    'err.HOST_STARTING': '此服务器仍在启动：其系统管理器（systemd）尚未报告就绪，因此 CelikPanel 未发送此更改，也未更改任何内容。目前无需任何人处理：请等待一分钟后重试。如果10分钟后服务器仍在启动，请服务器所有者在服务器上运行 systemctl is-system-running 和 systemctl --failed，并解决阻碍启动完成的问题。', // c50c2bfa
    'err.VERSION_NOT_OFFERED': '未更改任何内容：此服务器未向客户提供 {name} {version}。请选择已提供的版本，或请管理员提供此版本；提供哪些版本由管理员决定。', // f0fec29d
    'err.NO_VERSION_OFFERED': '未创建任何内容：此服务器未向客户提供任何 {name} 版本。请管理员提供一个版本，然后重新创建网站。', // c6c813df
    'err.NO_VERSION_OFFERED.hosting_switch': '此服务器上已安装的 {name} 版本均未向客户提供，因此网站未切换到 {name}。未更改任何内容。请管理员提供一个版本，然后重新切换网站。', // 3e25324c
    'err.panel_certificate_activation_pending': '此前一次面板证书激活仍在收尾。请稍候，然后重试。未覆盖任何证书状态。', // 6c3f5e34
    'err.USERNAME_RESERVED': '此用户名为 CelikPanel 自身在活动日志中的操作保留。未创建或更改任何内容；请选择其他用户名。', // eefdc0e1
    'err.DOMAIN_DELETION_PENDING': '此域名正在删除。在删除完成或安全重试之前，无法更改邮件设置。', // c1c03e74
    'err.MAIL_AUTORESPONDER_REFUSED': '未设置外出自动回复。未更改服务器上的任何内容。', // 9f2a573a
    'err.MAIL_AUTORESPONDER_REFUSED.owner_script': '此邮箱已有自己的邮件过滤脚本，是在 CelikPanel 之外创建的（例如在邮件客户端中）。CelikPanel 未更改它。请邮箱所有者将回复添加到该脚本中，或移除该脚本，然后您重新保存回复。', // a221648d
    'err.MAIL_AUTORESPONDER_REFUSED.owner_dovecot_conf': '服务器管理员更改过 /etc/dovecot/conf.d/96-celikpanel-sieve.conf，因此 CelikPanel 保持其原样，未更改任何内容。请管理员保留该文件（它必须为 LMTP 启用 Sieve）或将其移到别处，例如 sudo mv /etc/dovecot/conf.d/96-celikpanel-sieve.conf /root/，然后您重新保存回复。', // cc823465
    'err.MAIL_AUTORESPONDER_REFUSED.owner_transport_maps': 'Postfix 的 transport_maps 设置为服务器管理员自己的表，因此 CelikPanel 未更改任何内容。请管理员将 CelikPanel 的表 /etc/postfix/celikpanel_transport 添加到 transport_maps，然后您重新保存回复。', // 0bceba2a
    'err.MAIL_AUTORESPONDER_REFUSED.sieve_package': '无法安装 Dovecot 的 Sieve 软件包，因此未设置回复。可能正在进行另一项软件包任务：请等待几分钟后重新保存。如果仍然失败，请服务器管理员检查软件包管理器（sudo apt update）。', // 738d7315
    'err.MAIL_AUTORESPONDER_REFUSED.dovecot_rejected': 'Dovecot 未加载回复设置，因此其之前的设置保持不变，邮件照常到达。请服务器管理员运行 sudo doveadm log errors 查看 Dovecot 给出的原因，然后您重新保存回复。', // 06fb16b2
    'err.MAIL_AUTORESPONDER_REFUSED.mail_not_installed': '此服务器上未设置邮件（Postfix 和 Dovecot）。请先安装邮件服务，然后设置回复。', // 5354a63d
    'err.MAIL_AUTORESPONDER_REFUSED.no_mailbox': '服务器的邮件配置中缺少此邮箱。请重新保存该邮箱（更改其配额），然后设置回复。', // 856b4584
    'err.MAIL_AUTORESPONDER_REFUSED.dovecot_stopped': 'Dovecot 已停止，因此 CelikPanel 无法检查此邮箱，也未更改任何内容。邮件照常到达。请服务器管理员启动 Dovecot（sudo systemctl start dovecot），然后您重新保存回复。', // 9adf1310
    'err.MAIL_AUTORESPONDER_REFUSED.lmtp_rejected': 'Dovecot 不接受向此邮箱投递，因此未设置回复。邮件继续照常到达，不会被退回。请服务器管理员检查 Dovecot 的 LMTP 设置（必须保留完整地址，例如在 /etc/dovecot/conf.d/20-lmtp.conf 中），然后您重新保存回复。', // 014a0c26
    'err.MAIL_AUTORESPONDER_REFUSED.foreign_address': '不是此邮箱自己的地址：{addresses}。附加地址必须从同一账户的域名转发到此邮箱。未更改任何内容。', // 5431554d
    'err.DOMAIN_DELETION_FAILED.mail_runtime_cleanup_failed': '在从此服务器移除此域名的邮件时，删除停止。DNS 区域和网站均未改变。请服务器所有者在此服务器上解决：确切的错误见面板日志（sudo journalctl -u celikpanel-panel | grep "domain deletion"）。请检查其中指出的邮件存储文件夹，通常为 /var/mail/vhosts；如果 /var/mail 是发行版的链接，则为 /var/spool/mail/vhosts；并确认该路径中没有其他符号链接。然后使用“重试此删除”（此域名上的“删除”）重新运行同一次删除：它会重复邮件清理，并继续其余步骤。不会自动重试。', // 5d60b036
    'err.DNS_SERVER_REQUIRED': '未更改任何内容。此服务器没有已激活的 DNS 程序：请在“DNS 与关联服务器”下选择并启动 BIND 或 PowerDNS。', // f17b4d34
    'err.DNS_SERVER_REQUIRED.action': '选择 DNS 程序', // daec1db7
    'err.DNS_PEER_CATCHING_UP': '未更改任何内容：辅助 DNS 服务器尚未确认此服务器当前的区域列表。通常在上一次更改后的一分钟内就会同步；请届时重试。如果问题反复出现，请服务器管理员检查辅助 DNS 服务器是否正在运行，以及能否从此服务器通过 TCP 端口 53 连接。', // 7250eb35
    'err.DNS_PEER_CATCHING_UP.action': '打开 DNS 与关联服务器', // 08b1fe17
    'err.DNS_CHECK_TIMED_OUT': '此服务器上的 DNS 程序未及时响应，因此 CelikPanel 目前不清楚它是否就绪。请等待一分钟后重试。如果问题反复出现，请服务器管理员在“服务器 → DNS 与关联服务器”下检查 DNS 程序和服务器负载。', // a6bac872
    'err.DNS_CHECK_TIMED_OUT.nothing_changed': '此服务器上的 DNS 程序未及时响应，因此 CelikPanel 在更改之前停止：此请求未创建、更改或删除任何内容。请等待一分钟，然后再次点击同一按钮。如果问题反复出现，请服务器管理员在“服务器 → DNS 与关联服务器”下检查 DNS 程序和服务器负载。', // 199ad46d
    'err.DNS_PUBLICATION_HELD': '更改已保存在此服务器上，但尚未发布：必须先完成此前的一项 DNS 更改，因为 DNS 更改逐个发布。通常是某个已删除的域名正在等待辅助 DNS 服务器确认；该域名的页面会说明服务器管理员该怎么做。在此期间，DNS 继续以已发布的记录应答。此前的更改完成后，CelikPanel 会自动发布此更改。', // 2873f43d
    'err.DNS_PUBLICATION_HELD.dns_peer_catching_up': '更改已保存在此服务器上，但尚未发布：此前的一项 DNS 更改正在等待辅助 DNS 服务器同步，而 DNS 更改逐个发布。无需任何人处理：CelikPanel 会自动重新检查此前的更改，然后发布此更改；“DNS 与关联服务器”会显示下一次检查。在此期间，DNS 继续以已发布的记录应答。如果情况持续，请服务器管理员检查辅助 DNS 服务器是否正在运行，以及能否从此服务器通过 TCP 端口 53 连接。', // 73878330
    'err.DNS_PUBLICATION_HELD.dns_peer_proof_timeout': '更改已保存在此服务器上，但尚未发布：此前的一项 DNS 更改仍在辅助 DNS 服务器上验证，而 DNS 更改逐个发布。现在无需任何人处理：CelikPanel 会自动重新检查此前的更改，然后发布此更改；“DNS 与关联服务器”会显示下一次检查，如果情况持续，此前那个域名的页面会有更多说明。在此期间，DNS 继续以已发布的记录应答。', // fd87e744
    'err.DNS_PUBLICATION_HELD.dns_peer_journal_unknown': '更改已保存在此服务器上，但尚未发布：此前的一项 DNS 更改仍在辅助 DNS 服务器上验证，而 DNS 更改逐个发布。现在无需任何人处理：CelikPanel 会自动重新检查此前的更改，然后发布此更改；“DNS 与关联服务器”会显示下一次检查，如果情况持续，此前那个域名的页面会有更多说明。在此期间，DNS 继续以已发布的记录应答。', // fd87e744
    'err.DNS_PUBLICATION_HELD.pending_verification': '更改已保存在此服务器上，但尚未发布：此前的一项 DNS 更改仍在辅助 DNS 服务器上验证，而 DNS 更改逐个发布。现在无需任何人处理：CelikPanel 会自动重新检查此前的更改，然后发布此更改；“DNS 与关联服务器”会显示下一次检查。在此期间，DNS 继续以已发布的记录应答。', // eddfd724
    'err.DNS_PUBLICATION_HELD.action': '打开 DNS 与关联服务器', // 08b1fe17
    'err.DNS_ENGINE_WORKFLOW_REQUIRED': '对 BIND 和 PowerDNS 的更改必须通过经过查看确认的 DNS 基础设施流程进行，以保护端口 53、所有区域和回滚。', // ca2a3ed6
    'err.DNS_ENGINE_WORKFLOW_REQUIRED.action': '打开 DNS 与关联服务器', // 08b1fe17
    'err.COMPONENT_INSTALLED_BY_VERSION': '{name} 不是以单个软件包的形式安装的：请在“组件 → {name}”下选择版本。未排队任何操作，也未更改任何内容。', // a19a331a
    'err.COMPONENT_INSTALLED_BY_VERSION.action': '选择版本', // ae8211ce
    'err.DNSSEC_ENGINE_UNSUPPORTED': 'DNSSEC 管理目前要求 PowerDNS 为已激活的 DNS 程序。在此版本中，BIND 只能激活用于未签名的区域。', // 36f69ca9
    'err.DNSSEC_ENGINE_UNSUPPORTED.action': '打开 DNS 与关联服务器', // 08b1fe17
    'err.DNS_RECORD_CHANGED': '记录在读取之后发生了变化，因此未更改任何内容。请重新读取记录后再作决定。', // 70573927
    'err.DNS_SETTINGS_REQUIRED': 'DNS 标识尚未就绪。添加域名之前，请在“服务器 → DNS 与关联服务器”中保存共用的域名服务器名称，并选择运行模式。', // 04372c16
    'err.DNS_SETTINGS_REQUIRED.action': '配置 DNS 服务器对', // 193d4ffc
    'err.DNS_SETUP_REQUIRED': '此旧操作只能保存 DNS 拓扑的一部分。请查看完整的 DNS 设置，并一步完成发布。', // ea4ddad8
    'err.DNS_SETUP_REQUIRED.action': '打开 DNS 设置', // 913dfcfe
    'err.DNS_PUBLICATION_FAILED': 'DNS 区域已保存，但 DNS 服务无法发布它。请检查该服务并重试。', // 89d7dd7c
    'err.INFRASTRUCTURE_DNS_RECORD_MANAGED_BY_SETUP': '此地址记录由服务器设置维护，因此不会在此更改。请通过扩展服务器设置来更改它；查看页面会先显示更改内容。此区域中的其他记录可由您编辑。', // c10b7778
    'err.INFRASTRUCTURE_DNS_ZONE_NOT_FOUND': '此名称未记录为此服务器自己的名称。请打开“域名”查看它拥有的区域。', // ef15e0f9
    'err.DNS_ENGINE_PLAN_REJECTED': '服务器上的 Agent 拒绝了已查看的 DNS 计划。DNS 程序的更换未提交。创建新的查看之前，请确认当前的 DNS 状态；不要重试旧的确认。', // 2a1c6996
    'err.DNS_ENGINE_CHANGE_NOT_COMMITTED': 'DNS 程序的更换未提交。已确认处于操作之前的服务状态；软件包或设置文件仍可能已更改。创建新的查看之前，请刷新状态。', // 02bee434
    'err.DNS_ENGINE_CHANGE_NOT_COMMITTED.pdns_database_side_file': '未更改任何内容，PowerDNS 继续应答：其数据库旁仍有未完成写入的文件（pdns.sqlite3-wal、-shm 或 -journal），因此 CelikPanel 无法证实其区域。请服务器管理员在服务器上重启 PowerDNS（sudo systemctl restart pdns），确认 /var/lib/powerdns 中只剩下 pdns.sqlite3，然后重新启动同一更改。', // 204e0300
    'err.DNS_ENGINE_STATE_UNVERIFIED': '无法确认 DNS 服务器更改的结果。创建其他更改之前，请刷新 DNS 状态并查看结果。', // a4faf374
    'err.DNS_ENGINE_CHANGE_APPLIED_REFRESH_REQUIRED': 'DNS 服务器更改已应用，但面板的后续处理未完成。执行其他操作之前，请刷新 DNS 状态并查看结果。', // 6aef2968
    'err.DNS_CLUSTER_PEER_IS_LOCAL': '关联服务器的 IPv4 地址不能是此服务器的地址。请输入另一台 DNS 服务器的 IPv4 地址。', // b88a038c
    'err.WEB_SERVER_REQUIRED': '未安装 Web 服务器。请从“组件”安装 Nginx 或 Apache，或选择“仅 DNS”类型。', // cccf0d8f
    'err.WEB_SERVER_REQUIRED.action': '安装 Web 服务器', // ee7c6a93
    'err.PHP_REQUIRED': '未安装 PHP-FPM。请从“组件”安装，或选择静态或“仅 DNS”类型。', // 401d0032
    'err.PHP_REQUIRED.hosting_switch': '此服务器上未安装 PHP-FPM，因此网站未切换到 PHP。未更改任何内容。请服务器管理员从“组件”安装 PHP-FPM，然后重新将网站切换到 PHP。', // a0d9aa58
    'err.PHP_REQUIRED.action': '安装 PHP-FPM', // 2219c534
    'err.NO_SUBSCRIPTION': '此账户还没有订阅，请联系您的服务商分配套餐。', // 6f2647b3
    'err.NO_SUBSCRIPTION.action': '查看我的套餐', // cd34205e
    'err.QUOTA_DOMAINS_EXCEEDED': '已达到您套餐的域名数量限制。未创建任何内容。请移除一个域名，或联系您的服务商获取更大的套餐（“我的套餐”中会说明联系谁）。', // 24348fc1
    'err.QUOTA_DOMAINS_EXCEEDED.action': '查看我的套餐', // cd34205e
    'err.QUOTA_DISK_EXCEEDED': '您套餐的磁盘空间配额已满。未创建任何内容。请释放一些空间，或联系您的服务商获取更大的套餐（“我的套餐”中会说明联系谁）。', // 9765a643
    'err.QUOTA_DISK_EXCEEDED.action': '查看我的套餐', // cd34205e
    'err.QUOTA_DATABASES_EXCEEDED': '已达到您套餐的数据库数量限制。未创建任何内容。请删除不再使用的数据库，或联系您的服务商获取更大的套餐（“我的套餐”中会说明联系谁）。', // ed23409e
    'err.QUOTA_DATABASES_EXCEEDED.action': '查看我的套餐', // cd34205e
    'err.QUOTA_MAILBOXES_EXCEEDED': '已达到您套餐的邮箱数量限制。未创建任何内容。请删除不再使用的邮箱，或联系您的服务商获取更大的套餐（“我的套餐”中会说明联系谁）。', // dadf2ad9
    'err.QUOTA_MAILBOXES_EXCEEDED.action': '查看我的套餐', // cd34205e
    'err.RESELLER_POOL_EXCEEDED': '未创建任何内容：您服务商的总配额已被其所有账户的实际用量用完。请移除不再需要的内容，或向您的服务商申请更多配额；代理商可向管理员申请更大的总配额。', // 80d22539
    'err.RESELLER_CUSTOMER_LIMIT': '您的总配额不允许更多客户。未创建任何内容。请移除不再服务的客户，或向管理员申请更大的总配额。', // ed24636c
    'err.PLAN_EXCEEDS_POOL': '套餐承诺的内容不能超过您的总配额。未保存任何内容。请降低限制（在总配额有限制的项目上不能设为无限制），或向管理员申请更大的总配额。', // 1e89fa7c
    'err.PLAN_BELOW_USAGE': '此套餐低于该账户目前的用量。未更改任何内容。如果您仍要应用，不会删除任何内容；在用量低于限制之前，所列类型的新项目会被拒绝。', // b2b0529e
    'err.PLAN_NOT_AVAILABLE': '无法将此套餐分配给此账户。未更改任何内容。请选择全局套餐或您自己的套餐。', // 78787cb5
    'err.SUBSCRIPTION_CHOICE_REQUIRED': '此账户有多个订阅。未更改任何内容。请选择要应用套餐的订阅。', // adbffdfb
    'err.ENTITLEMENT_REQUIRED': '此功能需要您的订阅未包含的附加项。', // 0becd753
    'err.ENTITLEMENT_REQUIRED.action': '查看附加项', // 3d33d14d
    'err.FIREWALL_ENGINE_MISSING': '未安装防火墙引擎（nftables），请先在“组件”页面安装“防火墙引擎”。', // c216b2fd
    'err.FIREWALL_ENGINE_MISSING.action': '安装防火墙引擎', // 87b4db17
    'err.CRON_NOT_INSTALLED': '计划任务需要此服务器的 cron 服务，而该服务未安装，因此未更改任何内容。请服务器所有者安装一次：在 CelikPanel 中打开“组件”并安装“计划任务（cron）”；或在服务器上，Debian/Ubuntu 运行 sudo apt-get install cron，Arch 运行 sudo pacman -S cronie，然后运行 sudo systemctl enable --now cronie。之后请刷新此页面并重新进行更改；不会自动重试。', // 19ad7a13
    'err.CRON_NOT_INSTALLED.read': '无法显示计划任务，因为此服务器未安装 cron 服务，在安装之前不会运行任何计划任务。请服务器所有者安装一次：在 CelikPanel 中打开“组件”并安装“计划任务（cron）”；或在服务器上，Debian/Ubuntu 运行 sudo apt-get install cron，Arch 运行 sudo pacman -S cronie，然后运行 sudo systemctl enable --now cronie。之后请刷新此页面。', // 08f2243c
    'err.CURRENT_SETTINGS_UNREADABLE': 'CelikPanel 无法读取服务器上目前的设置，因此未更改任何内容。请重新加载页面并重试。', // 7a2bee12
    'err.CRON_JOB_DUPLICATE': '已有计划和命令相同的任务，因此未添加任何内容。请更改现有任务；如果它已停用，请将其启用。', // feee0022
    'err.MAIL_POLICY_INVALID': '未保存任何内容：某项邮件策略值超出 CelikPanel 可设置的范围。请更正后重新保存。', // 98dd18b3
    'err.MAIL_POLICY_INVALID.dnsbl_zone': '未保存任何内容：DNSBL 区域必须是普通主机名，例如 zen.spamhaus.org，多个区域用英文逗号分隔。请更正区域后重新保存。', // e5531709
    'err.NATIVE_CRON_REMOVAL_REFUSED': 'CelikPanel 不会移除此服务器的 cron 服务：它运行服务器上的所有计划任务，包括在面板之外创建的任务。未更改任何内容。如果确实要移除，请服务器所有者使用操作系统的软件包管理器进行。', // 56108e76
    'err.HOSTING_ROOT_NOT_TRAVERSABLE': '网站未创建，也未更改任何内容。文件夹 {directory}（权限模式 {mode}，所有者 {owner}）不允许 Web 服务器或网站用户进入 /var/www/celikpanel，因此那里的网站会显示“未找到”，其计划任务也不会运行。CelikPanel 不会更改并非由它创建的文件夹。由服务器所有者决定：要允许访问，请在服务器上运行 {command}。然后重新创建网站；不会自动重试。', // a08271af
    'err.FIREWALL_NO_SSH_SERVICE': '此服务器没有 SSH 服务，因此无法证实任何 SSH 端口。请确认您接受这一情况，然后启用防火墙。', // a284d474
    'err.FIREWALL_SSH_NOT_LISTENING': '此服务器有 SSH 服务，但没有找到正在监听的 SSH 端口。请启动 SSH 或将其移除，然后启用防火墙。', // 79714d1b
    'err.FIREWALL_SSH_DISCOVERY_FAILED': '无法确定此服务器是否有可访问的 SSH 端口，因此未更改防火墙。', // f756a8da
    'err.RUNTIME_IN_USE': '仍有网站运行于此版本。请先将它们切换到其他版本。', // 9ff5295f
    'err.SERVICE_HAS_DEPENDENTS': '此服务器上仍有内容依赖此组件。请先移除或转移它们。', // b02e8b04
    'err.FIREWALL_SYNC_FAILED': '服务操作已完成，其新状态已确认，但无法同步当前的防火墙规则。继续之前，请查看防火墙。', // 5bbf8bfb
    'err.MAIL_FILTER_SYNC_FAILED': '服务已移除，其新状态已确认，但无法同步 Postfix 的邮件过滤链。继续之前，请检查邮件流转。', // 5ca7dd4e
    'err.SERVICE_UNINSTALL_PARTIAL': '服务已停止或停用，但软件包移除未完成。已重新扫描其当前状态；重试之前，请查看该组件。', // a6c7a0b4
    'err.WEBMAIL_UNINSTALL_PARTIAL': '已检测不到 Roundcube，但无法完全确认其卸载清理和收尾工作。请使用此对话框中的“重试清理网页邮箱”安全地完成。', // b496dff5
    'err.SERVICE_STATE_REFRESH_FAILED': '无法确认操作结果和当前服务状态，因此页面对两者都不作假定。当“首页”、“组件”页面或某个组件的页面处于打开状态时，CelikPanel 会自动重新检查组件；检查完成后，请再次打开此页面。', // 8328108a
    'err.firewall_sync_failed': '服务已更改，但无法同步当前的防火墙规则。', // 066dfd76
    'err.firewall_sync_host_busy': '服务已更改，但此服务器一直处于忙碌状态（另一项更改或软件包管理器），因此未更新防火墙，也未为此启动任何操作。所有者（您）：请等待另一项更改完成，然后重新运行此操作（在服务器设置中：“查看修订后的方案”）；这会更新防火墙。', // f2328e41
    'err.mail_profile_confirmation_required': '启动之前，请查看并接受邮件方案的计划。', // fa1ccce6
    'err.mail_profile_server_hostname_invalid': '邮件主机名必须是完整的域名，例如 mail.example.com。', // cc2b2b3d
    'err.mail_profile_server_hostname_required': '此服务器还没有完整的名称，CelikPanel 也没有为其保存名称。请输入邮件服务器对外使用的名称，例如 mail.example.com；安装时会将该名称设为此服务器的名称。', // e342266f
    'err.mail_profile_dns_identity_not_ready': 'DNS 标识尚未就绪。在安装邮件组合之前，请先安装受支持的 DNS 服务器，然后在“服务器 → DNS 与关联服务器”中配置并发布域名服务器设置。', // bbc2c04b
    'err.RUNTIME_VERSION_REQUIRED': '请选择由面板安装的 Node.js 版本。', // d183a56c
    'err.RUNTIME_VERSION_REQUIRED.action': '安装版本', // f4824669
    'err.PROXY_TARGET_NOT_ALLOWED': '无法使用此目标地址。未更改任何内容。请输入该应用的公共地址。', // 5683810c
    'err.PROXY_TARGET_NOT_ALLOWED.invalid_url': '目标地址必须是 http:// 或 https:// 地址，包含主机名，且不含用户名或密码。未更改任何内容。请输入类似 https://app.example.com:8080 的地址。', // 039bc58e
    'err.PROXY_TARGET_NOT_ALLOWED.internal_address': '{host} 不是其他机器的公共地址，也不指向这样的地址。网站只能将访客转交到公共地址，以免暴露仅供此服务器或其网络内部使用的服务。未更改任何内容。请输入该应用的公共地址；对于此服务器上的应用，请使用 Node.js 网站类型。', // de7bcc2e
    'err.PROXY_TARGET_NOT_ALLOWED.this_server': '{host} 是此服务器自己的地址，或指向此服务器的名称。网站不能将访客转交到此服务器自身的服务。未更改任何内容。对于此服务器上的应用，请使用 Node.js 网站类型；要将访客引导到此服务器上的其他网站，请使用重定向。', // e917d5be
    'err.PROXY_TARGET_NOT_ALLOWED.not_resolved': '无法从此服务器查询名称 {host}，因此面板无法检查它指向哪里。未更改任何内容。请检查该名称及其 DNS 记录，然后重新保存。', // 9fbc2cf5
    'err.GENERAL_VHOST_APPLY_FAILED': 'Web 服务器拒绝了该设置。已恢复之前的数据库和运行配置。', // b5d417d1
    'err.ALIAS_CERTIFICATE_REISSUE_REQUIRED': '此别名更改需要确认更换当前使用的 ACME 证书。', // 0f6bb3c1
    'err.ALIAS_CERTIFICATE_ACTIVATION_PENDING': '别名更改已保存，但证书激活或相关服务的更新仍待完成。请查看 SSL 状态后重试。', // d4d43d86
    'err.ssl_activation_pending': '证书已签发，但 Web 服务器尚无法激活它。证书仍保留在记录中；请重试保存 HTTPS 设置。', // a2453bff
    'err.MAIL_POLICY_NOT_RELOADED': '邮件策略已保存到 /etc/postfix/main.cf，但无法重新加载 Postfix，因此 Postfix 仍以之前的设置运行。未回滚任何内容。请在服务器上运行 sudo postfix check，查看 Postfix 不接受的内容并予以更正，然后运行 sudo systemctl reload postfix。下方显示的是已保存的值。', // 9d06be83
    'err.CRON_JOB_AMBIGUOUS': '此任务在 crontab 中出现了两次，因此 CelikPanel 无法判断要更改哪一行，也未更改任何内容。请在服务器上移除其中一行（sudo crontab -u <site user> -e），然后重新加载此列表。', // 88a70fea
    'err.MAIL_POLICY_NOT_RELOADED.check': '已保存到 /etc/postfix/main.cf，但未重新加载 Postfix：其自身的检查不接受该配置。正在运行的 Postfix 会保持之前的设置，因此已保存的值尚未生效。其指出的行见下方，可能不是由此页面写入的。未回滚任何内容。请在服务器上更正该行，运行 sudo postfix check 直到不再输出错误，然后运行 sudo postfix reload。下方显示的是已保存的值。', // 2bb49674
    'err.MAIL_POLICY_NOT_RELOADED.reload': '已保存到 /etc/postfix/main.cf，Postfix 自身的检查也接受该文件，但重新加载失败，因此 Postfix 尚未采用已保存的值。未回滚任何内容。请在服务器上运行 sudo postfix reload 并查看输出。下方显示的是已保存的值。', // 46e99298
    'err.MAIL_POLICY_NOT_RELOADED.verify': '已保存到 /etc/postfix/main.cf，但重新加载之后 Postfix 不再运行，因此不处理邮件。未回滚任何内容。请在服务器上运行 sudo postfix check，启动 Postfix（sudo systemctl start postfix），并使用 sudo postfix status 确认。下方显示的是已保存的值。', // 0a1d11e4
    'err.MAIL_POLICY_RELOAD_UNKNOWN': '已保存到 /etc/postfix/main.cf，但 CelikPanel 无法确定 Postfix 是否已采用已保存的值：用于检查或重新加载 Postfix 的命令无法运行或未及时响应。这不是已确认的失败；Postfix 可能已在使用这些值。未回滚任何内容。请在服务器上运行 sudo postfix status，然后运行 sudo postfix reload。下方显示的是已保存的值。', // df43599f
    'err.BACKUP_RESTORE_IN_PROGRESS': '此域名的另一次还原仍在进行，因此此次还原未启动，也未更改任何内容。请等待其完成并检查网站；只有在仍有需要时才重新还原。', // 892666a2
    'err.SERVICE_ACTION_FAILED': '对 {unit} 的操作未生效。请在服务器上运行 {command} 查看原因并予以更正，然后在此处重复该操作。', // 6f043046
    'err.SERVICE_ACTION_FAILED.check': '未更改任何内容：{unit} 不接受其自身的配置，因此未执行该操作。请在服务器上运行 {command}，查看其不接受的内容并予以更正，然后在此处重复该操作。', // da4c9807
    'err.SERVICE_ACTION_FAILED.reload': '{unit} 报告重新加载失败。CelikPanel 无法从 {unit} 读取它目前以哪些设置运行，因此此页面既不能说它保留了原有设置，也不能说它采用了磁盘上的文件。请在服务器上运行 {command} 查看原因并予以更正，然后在此处重复该操作。', // a6df0272
    'err.SERVICE_ACTION_FAILED.reload_reread': '{unit} 的重新加载被报告为失败，但之后 PostgreSQL 自身重新读取了其配置文件：除需要重启的设置外，磁盘文件中的设置现已生效。该单元自身的重新加载命令中，有一个步骤在服务器收到信号之后失败。请在服务器上运行 {command} 查看是哪个步骤并予以更正，以便下次重新加载能如实报告。无需为这些设置重复重新加载。', // e12a8359
    'err.SERVICE_ACTION_FAILED.reload_not_reread': '{unit} 重新加载失败，PostgreSQL 未重新读取其配置文件：它仍以之前的设置运行。请在服务器上运行 {command} 查看原因并予以更正，然后在此处重复该操作。', // dbb86f67
    'err.SERVICE_ACTION_FAILED.not_running': '{unit} 未在运行，因此没有需要重新加载的内容，也未更改任何内容。如果它应当运行，请在此处使用“启动”；它会在启动时读取其配置文件。要在服务器上查看其状态，请运行 {command}。', // c7128554
    'err.SERVICE_ACTION_FAILED.start': '{unit} 未启动，或未能保持运行。请在服务器上运行 {command} 查看原因并予以更正，然后在此处重复该操作。', // 955c4d09
    'err.SERVICE_ACTION_FAILED.stop': '{unit} 未停止：它仍在运行。请在服务器上运行 {command} 查看其状态，然后在此处重复该操作。', // cb25e2ec
    'err.SERVICE_ACTION_FAILED.verify': '操作已发送，但 {unit} 未处于所要求的状态。请在服务器上运行 {command} 查看其状态，解决原因，然后在此处重复该操作。', // 34915329
    'err.SERVICE_ACTION_FAILED.command': '服务器的服务管理器未对 {unit} 执行该操作。请在服务器上运行 {command} 查看原因并予以更正，然后在此处重复该操作。', // 78d6fd1f
    'err.SERVICE_ACTION_UNKNOWN': '操作已发送，但无法确认其结果，因此未显示为已完成。这不是已确认的失败：{unit} 可能已处于您要求的状态。请在服务器上运行 {command} 查看其状态，只有在仍有需要时才在此处重复该操作。', // 45ccef9b
    'err.SITE_CONFIG_OWNER_EDITED': '此网站的 nginx 配置文件不是未经改动的 CelikPanel 文本，因此 CelikPanel 将其保留，未对其应用此更改。未更改其他内容。请在域名的“配置文件”页面选择：保留您的文件，采用 CelikPanel 的文本（您的文件会保存为带日期的副本），或手动合并两者。', // 4a54d5ea
    'err.SITE_CONFIG_MISSING': '此网站的 nginx 配置文件缺失，因此未应用此更改，也未重新创建该文件。如果是有意移除，则无需任何操作；否则请在域名的“配置文件”页面选择“重新创建”。', // 932de694
    'err.SITE_CONFIG_UNWRITABLE': 'CelikPanel 无法读取或替换此网站的 nginx 配置文件（例如它是链接，或被锁定而无法更改），因此保持该文件原样，未应用此更改。请服务器管理员在服务器上检查该文件；原因见域名的“配置文件”页面。', // c12ee356
    'err.SITE_CONFIG_EXISTS': '服务器上已有此名称的配置文件，且并非由 CelikPanel 写入，因此 CelikPanel 将其保留，未创建网站。没有留下残留。如果不再使用该文件，请在服务器上将其移走或重命名，然后重新创建网站。', // 399713fa
    'err.SITE_CONFIG_CHANGED': '页面显示之后，配置文件或 CelikPanel 的文本发生了变化，因此未执行任何操作。页面正在重新读取该文件；请查看后重新选择。', // 1a3bf4f2
    'err.SITE_CONFIG_NOT_APPLICABLE': '此选择不适用于该文件目前的状态，因此未执行任何操作。页面正在重新读取该文件；如果仍有需要，请重新选择。', // 0000bdb2
    'err.SITE_CONFIG_NOT_READ': '刚才 CelikPanel 无法读取此网站配置文件的状态。这并不表示该文件有问题，也未更改任何内容。请重试。', // 8886e25c
    'err.SITE_CONFIG_NGINX_REFUSED': 'nginx 未接受 CelikPanel 的文本（拒绝了配置或无法重新加载），因此已将您的文件放回原处，nginx 继续使用它运行。nginx 会一起检查所有网站，因此原因可能在另一个文件中；请解决 nginx 报告的问题，然后重新选择。', // 1192fdc4
    'err.SITE_CONFIG_NGINX_REFUSED.unconfirmed': 'nginx 未接受 CelikPanel 的文本（拒绝了配置或无法重新加载）。CelikPanel 已尝试放回之前的文件；是否已就位尚未确认，请服务器管理员在服务器上检查该文件。nginx 会一起检查所有网站，因此原因可能在另一个文件中；请解决 nginx 报告的问题，然后重新选择。', // 7af32789
    'err.SITE_CONFIG_OWNER_EDITED.certificate_validation': '此网站的 nginx 配置文件在 CelikPanel 之外被更改；在不更改该文件的情况下，CelikPanel 无法发布证书验证，因此未申请证书，也未更改任何内容。请服务器管理员在域名的“配置文件”页面选择：采用 CelikPanel 的文本，或将该页面显示的内容添加到文件中并重新加载 nginx；然后重新申请证书。', // 7925ccec
    'err.SITE_CONFIG_OWNER_EDITED.php_pool': '此网站的 PHP-FPM 池文件不是未经改动的 CelikPanel 文本，因此 CelikPanel 将其连同您的内容一起保留，未应用此更改。未更改其他内容。请在域名的“配置文件”页面选择：保留您的文件，采用 CelikPanel 的文本（您的文件会保存为带日期的副本），或手动合并两者。', // d1bd5d17
    'err.SITE_CONFIG_OWNER_EDITED.app_unit': '此网站的应用单元文件不是未经改动的 CelikPanel 文本，因此 CelikPanel 将其保留，未应用此更改；应用继续使用它运行。未更改其他内容。请在域名的“配置文件”页面选择：保留您的文件，采用 CelikPanel 的文本（您的文件会保存为带日期的副本），或手动合并两者。', // a746e7dd
    'err.SITE_CONFIG_MISSING.php_pool': '此网站的 PHP-FPM 池文件缺失，因此未应用此更改，也未重新创建该文件。如果是有意移除，则无需任何操作；否则请在域名的“配置文件”页面选择“重新创建”。', // 3230156b
    'err.SITE_CONFIG_MISSING.app_unit': '此网站的应用单元文件缺失，因此未应用此更改，也未重新创建该文件。如果是有意移除，则无需任何操作；否则请在域名的“配置文件”页面选择“重新创建”。', // 04a50520
    'err.SITE_CONFIG_UNWRITABLE.php_pool': 'CelikPanel 无法读取或替换此网站的 PHP-FPM 池文件（例如它是链接，或被锁定而无法更改），因此保持该文件原样，未应用此更改。请服务器管理员在服务器上检查该文件；原因见域名的“配置文件”页面。', // 9e83377a
    'err.SITE_CONFIG_UNWRITABLE.app_unit': 'CelikPanel 无法读取或替换此网站的应用单元文件（例如它是链接，或被锁定而无法更改），因此保持该文件原样，未应用此更改。请服务器管理员在服务器上检查该文件；原因见域名的“配置文件”页面。', // 33d7b6b2
    'err.SITE_CONFIG_EXISTS.php_pool': '您所选的 PHP 版本中已有此网站的 PHP-FPM 池文件，因此 CelikPanel 将其保留，未进行切换。未更改任何内容。如果不再使用该文件，请在服务器上将其移走或重命名，然后重新切换。', // 3ed53c1a
    'err.SITE_CONFIG_EXISTS.app_unit': '此网站已有应用单元文件，且并非由 CelikPanel 写入，因此 CelikPanel 将其保留，未应用此更改。未更改任何内容。请打开域名的“配置文件”页面。', // 4f985458
    'err.SITE_CONFIG_SERVICE_REFUSED': '服务未接受 CelikPanel 的文本，因此已将之前的文件放回原处，未更改其他内容。请服务器管理员在面板日志中查看该服务的消息，解决原因，然后重试。', // 3f80dfa4
    'err.SITE_CONFIG_SERVICE_REFUSED.php_pool': 'PHP-FPM 未接受 CelikPanel 的池文本（配置检查或重新加载失败），因此已将之前的池文件放回原处，PHP-FPM 继续使用它运行。未更改其他内容。请服务器管理员在面板日志中查看 PHP-FPM 的消息（sudo journalctl -u celikpanel-panel | grep "site configuration"），解决原因，然后重试。', // f882f6c4
    'err.SITE_CONFIG_SERVICE_REFUSED.app_unit': 'systemd 未采用 CelikPanel 的单元文本（重新加载失败），因此已将之前的单元文件放回原处。未更改其他内容。请服务器管理员在面板日志中查看 systemd 的消息（sudo journalctl -u celikpanel-panel | grep "site configuration"），解决原因，然后重试。', // 769340b4
    'err.SITE_CONFIG_SERVICE_REFUSED.php_pool.unconfirmed': 'PHP-FPM 未接受 CelikPanel 的池文本（配置检查或重新加载失败）。CelikPanel 已尝试放回之前的文件；是否已就位尚未确认，请服务器管理员在服务器上检查该文件。PHP-FPM 的消息以及放回文件时失败的内容见面板日志（sudo journalctl -u celikpanel-panel | grep "site configuration"）；请解决原因，然后重试。', // 83e20321
    'err.SITE_CONFIG_SERVICE_REFUSED.app_unit.unconfirmed': 'systemd 未采用 CelikPanel 的单元文本（重新加载失败）。CelikPanel 已尝试放回之前的文件；是否已就位尚未确认，请服务器管理员在服务器上检查该文件。systemd 的消息以及放回文件时失败的内容见面板日志（sudo journalctl -u celikpanel-panel | grep "site configuration"）；请解决原因，然后重试。', // 54b4f61e
    'err.CERTIFICATE_VALIDATION_UNKNOWN': '由于此服务器上的 nginx 没有响应，CelikPanel 无法检查此网站的 nginx 配置文件是否允许进行证书验证，因此未申请证书，也未更改任何内容。请服务器管理员检查 nginx 是否正在运行；然后重新申请证书。', // 5aaae135
    'err.panel_certificate_contact_email_invalid': '管理员账户没有有效的邮箱地址，而证书颁发机构需要它作为联系方式。未请求任何内容。请在“我的账户”（右上角菜单）中设置邮箱地址，然后重试。', // 2ab5cefd
    'err.panel_certificate_contact_email_invalid.action': '打开我的账户', // f5c5fb2f
    'err.ssl_contact_email_required': '未提供联系用的邮箱地址，您的账户也没有有效的地址，而证书颁发机构需要它。未申请证书；如果您正在添加网站，网站已创建。请在“我的账户”（右上角菜单）中设置邮箱地址，然后在域名的“安全”部分申请证书。', // 9b2f76d8
    'err.ssl_contact_email_required.action': '打开我的账户', // f5c5fb2f
    'err.account_email_request_invalid': '无法读取该请求，因此未更改任何内容。请重新加载页面并重试。', // 36c5dfea
    'err.account_email_invalid': '这不是面板可以使用的邮箱地址，因此未更改任何内容。请输入一个地址，例如 name@example.com；如果域名包含英文以外的字母，请使用其 ASCII 形式（xn--…）。', // ddf1edcb
    'err.account_email_unchanged': '这已经是您的邮箱地址，因此未更改任何内容。', // ea1d3383
    'err.account_email_taken': '已有其他账户使用此邮箱地址，因此未更改任何内容。请输入其他地址。', // 29878ab2
    'err.account_email_wrong_password': '当前密码不正确，因此未更改任何内容。请输入您登录时使用的密码。', // d0baf1ee
    'err.account_email_too_many_attempts': '尝试次数过多，因此未更改任何内容。请等待几分钟后重试。', // 6a5e1290
    'err.account_email_changed_elsewhere': '保存期间，您的账户在别处被更改，因此未更改任何内容。请重新加载页面并重试。', // 964aea0a
    'err.REMOVAL_WOULD_INSTALL': '未移除任何内容：软件包管理器原本会安装下列软件包，而移除操作绝不会安装任何内容。移除对话框会说明原因。', // 5640233d
    'err.REMOVAL_WOULD_REMOVE_OTHERS': '未移除任何内容：软件包管理器原本还会移除下列软件包，而此次移除并未列明它们。请保留此项，或先请服务器管理员决定如何处理这些软件包；移除对话框会说明每个软件包被移除的原因。', // f26a163a
    'err.REMOVAL_TOOLS_BOUND': '未移除任何内容：下列工具运行于此 PHP。请先将它们切换到其他 PHP 版本（移除对话框中提供此选项），或保留此版本。', // ef1a7b6c
    'err.REMOVAL_SIMULATION_FAILED': '未移除任何内容：软件包管理器无法显示此次移除会涉及哪些内容。请重试；如果仍然失败，请服务器管理员在服务器上运行软件包管理器自带的一致性检查。', // b078f28b
    'err.REMOVAL_PLAN_CHANGED': '未移除任何内容：检查移除期间，软件包管理器的答复发生了变化，可能是因为运行了另一项软件包操作。请重新打开对话框，查看它现在的说明。', // 9002bb81
    'err.REMOVAL_CHECK_UNAVAILABLE': '未切换任何工具，也未移除任何内容：目前无法向软件包管理器查询移除此版本会涉及哪些内容（可能正在运行另一项软件包操作）。请稍等片刻，然后重试。', // 1365971c
    'err.REMOVAL_UNKNOWN_AFTER_MOVES': '工具已切换，但未收到移除操作的答复，因此该版本是否已移除尚不清楚。列表会重新读取版本；重试之前请先查看。', // 33b974e9
    'err.REMOVAL_VERSION_NOT_INSTALLED': '此 PHP 版本已不再安装，因此没有需要移除的内容，也未切换任何工具。列表会重新读取版本。', // 23687d07
    'err.REMOVAL_CHECK_UNSUPPORTED': '此服务器上的软件包管理器无法检查此次移除，因此未切换任何工具，也未移除任何内容。请先在每个工具的“管理”窗口中切换它们，然后移除该版本。', // c4e411ab
    'err.REMOVAL_CHECK_FAILED': '无法读取软件包管理器关于此次移除的答复，因此未切换任何工具，也未移除任何内容。请重试；如果仍然失败，请服务器管理员在服务器上运行软件包管理器自带的一致性检查。', // cc90ba88
    'err.afterMoves.REMOVAL_PLAN_CHANGED': '该版本未移除：检查移除期间，软件包管理器的答复发生了变化，可能是因为运行了另一项软件包操作。请重新打开对话框，查看它现在的说明。', // d8f12a4c
    'err.afterMoves.REMOVAL_WOULD_INSTALL': '该版本未移除：软件包管理器原本会安装下列软件包，而移除操作绝不会安装任何内容。对话框会说明原因。', // bc0058d0
    'err.afterMoves.REMOVAL_WOULD_REMOVE_OTHERS': '该版本未移除：软件包管理器原本还会移除下列软件包，而此次移除并未列明它们。请保留该版本，或先请服务器管理员决定如何处理这些软件包。', // 85968bd8
    'err.afterMoves.REMOVAL_SIMULATION_FAILED': '该版本未移除：软件包管理器无法显示此次移除会涉及哪些内容。请重试；如果仍然失败，请服务器管理员在服务器上运行软件包管理器自带的一致性检查。', // 71431333
    'err.afterMoves.REMOVAL_TOOLS_BOUND': '该版本未移除：下列工具仍运行于该版本。请在每个工具的“管理”窗口中切换它们，然后移除该版本。', // 13fa4cba
    'err.afterMoves.REMOVAL_REFUSED': '该版本未移除。', // 4c010a6a
    'err.PHP_TOOL_MOVE_FAILED': '有一个工具无法切换到所选的 PHP 版本，因此未移除任何内容。对话框会说明哪些工具已切换，以及各工具运行于哪个版本。', // 2a5878bf
    'err.PHP_TOOL_PROBE_FAILED': '该工具在所选的 PHP 版本上无法工作，因此已恢复到之前的版本。', // cc5e7ef5
    'err.PHP_TOOL_EXTENSIONS_FAILED': '无法为该版本准备此工具所需的 PHP 扩展；它仍运行于之前的版本。', // 620d03f3
    'err.PHP_TOOL_CONFIG_REJECTED': 'Web 服务器拒绝了新配置；已保留之前的配置。', // bb21e911
    'err.PHP_TOOL_CONFIG_OWNER_EDITED': '该工具的 Web 服务器配置在 CelikPanel 之外被更改，因此 CelikPanel 未覆盖它，也未更改任何内容。请服务器管理员在该文件中设置 PHP 版本，或移除该文件，让 CelikPanel 写入自己的文件。', // 8277c9b1
    'err.PHP_VERSION_NOT_RUNNING': '该 PHP 版本已安装但未在运行。请在“组件”中启动它，然后重新选择。', // 4ece73f1
    'err.PHP_TOOL_NOT_INSTALLED': '此工具未安装。', // 44b464cf
    'err.PHP_TOOL_UNSUPPORTED': '为工具选择 PHP 版本的功能适用于 Debian 和 Ubuntu 服务器。', // 9a8f01e8
    'err.PHP_TOOL_BIND_FAILED': 'PHP 版本更改未完成。', // b13f7101
    'err.DNSSEC_PAIR_UNSUPPORTED': '尚未在此类 DNS 服务器对（PowerDNS 主服务器加辅助服务器）上试验过区域签名，因此在此版本中已停用。未更改任何内容：该区域照常应答，未签名。无需任何人处理；在针对此类服务器对完成测试后，将在此处提供签名功能。', // 5cacfaac
    'err.BACKUP_RESTORE_SAFETY_FAILED': '无法创建每次还原之前都会制作的保险副本，因此未还原任何内容，网站未改变。服务器给出的原因见下方。请解决该问题（例如释放磁盘空间，或启动数据库服务器），然后重新还原。', // 756aa6b7
    'err.BACKUP_RESTORE_LOAD_REVERTED': '数据库服务器拒绝了此备份的数据，因此还原已停止，网站已恢复到之前的状态。服务器给出的原因见下方。请还原另一个备份；如果原因不明确，请咨询您的管理员。', // b0986b2b
    'err.BACKUP_RESTORE_ROLLBACK_FAILED': '还原已停止，将网站恢复原状的操作也未完成。还原之前制作的保险副本保留在此列表中：还原它即可回到之前的状态。服务器给出的原因见下方。', // 2d12e68c
    'err.BACKUP_RESTORE_INVALID': '此备份未通过检查（例如已损坏），因此未还原任何内容，网站未改变。请选择另一个备份。', // efb410a4
    'err.BACKUP_RESTORE_FINISH_FAILED': '备份已还原，但最后一步（清理和写入磁盘）未完成。之前制作的保险副本已保留。请检查网站，如有缺失，请重新还原。', // e2d1a0ae
    'err.BACKUP_RESTORE_DATABASE_ACCOUNT': '备份中的数据库只会以该数据库自己的用户还原，而此处未存储该用户的密码，或数据库服务器未接受该密码（很可能在面板之外更改过）。未还原任何内容，网站未改变。请在“数据库”页面为该数据库的用户设置新密码，然后重新还原。', // f0c9fefd
    'err.BACKUP_RESTORE_CLIENT_UNSAFE': '此服务器的 MariaDB 客户端过旧，无法安全地加载备份（没有沙箱模式），因此未还原任何内容，网站未改变。请服务器管理员更新服务器的 MariaDB 软件包，然后重新还原。', // fe384a1a
    'err.BACKUP_RESTORE_NEEDS_ADMINISTRATOR': '此备份包含只有数据库服务器管理员才能在此创建的内容（原因见下方），而数据库只会以其自身的权限还原。未还原任何内容，网站未改变。请联系服务器管理员：管理员可以在数据库服务器上允许该操作，或手动还原此备份。', // 938bc3c1
    'err.DB_IMPORT_AUTH': '数据库服务器未接受 CelikPanel 为此数据库的用户存储的密码（很可能在面板之外更改过）。未加载任何内容。请在“数据库”页面为该用户设置新密码，然后重新导入。', // 54d20b23
    'err.DB_IMPORT_CLIENT_UNSAFE': '此服务器的 MariaDB 客户端过旧，无法安全地加载文件（没有沙箱模式）。未加载任何内容。请管理员更新服务器的 MariaDB 软件包，然后重新导入。', // 87e1321a
    'err.DB_IMPORT_FILE_REFUSED': '该文件包含 CelikPanel 不会运行的命令（所在行见下方），因此未加载任何内容，数据库未改变。请从文件中移除该行，然后重新导入。', // 136fb5be
    'err.DB_IMPORT_LOAD_FAILED': '加载文件时因错误而停止，数据库已恢复到之前的状态。服务器给出的原因和所在行见下方。请更正文件，然后重新导入。', // b5aecfc7
    'err.DB_IMPORT_ROLLBACK_FAILED': '加载文件已停止，将数据库恢复原状的操作也未完成。加载之前制作的保险副本已保留：请在“备份”部分还原它，以回到之前的状态。原因见下方。', // 19b6582a
    'err.DB_IMPORT_UPLOAD_MISSING': '上传的文件在服务器上缺失或不完整。未加载任何内容。请选择文件并重新导入。', // fbf513f3
    'err.DB_IMPORT_NO_SITE_ACCOUNT': '此域名没有可用于加载该文件的托管账户，因此未加载任何内容。请为该域名添加托管服务，然后重新导入。', // 8965fd77
    'err.DB_TOOLS_RESTORE_RUNNING': '此网站的还原或导入仍在进行，因此未启动任何操作。请等待其结束，然后重试。', // 7b3912ef
    'err.DB_COPY_FAILED': '无法创建副本，因此已将新数据库移除。原数据库未改变。服务器给出的原因见下方；请重试，如果反复出现，请咨询您的管理员。', // 0a5e6d16
    'err.DB_COPY_FAILED.kept': '无法创建副本，也无法将新数据库 {name} 移除：它仍在列表中，只复制了一部分。请在列表中将其删除。原数据库未改变。', // aa3d0390
    'err.DB_CHECK_FAILED': '数据库服务器无法检查此数据库。未更改任何内容。服务器的答复见下方。', // e0e784f6
    'err.DB_EXPORT_GONE': '此导出文件已不在服务器上（下载一次后或六小时后会被移除）。未更改任何内容。请重新导出。', // a5e84143
    'dbt.exportFailed': '无法创建导出文件。', // 997e5068
    'dbt.importFailed': '导入未完成。', // b8862559
    'dbt.copyFailed': '无法创建副本。', // 65f79259
    'dbt.checkFailed': '检查未完成。', // 9d8d1453
    'err.DATABASE_NAME_TOO_LONG': '数据库名称 {name} 过长，超出{over}。请选择更短的名称，或下划线更少的名称（每个下划线按两个字符计算）。未更改任何内容。', // 28586961
    'err.DATABASE_NAME_TOO_LONG.length': '数据库名称 {name} 过长，超出{over}。请选择更短的名称。未更改任何内容。', // eade00d6
    'err.DATABASE_CREATE_LEFT_OVER': '创建 {name} 已停止，CelikPanel 无法撤回已创建的内容：{left}。这些内容不在 CelikPanel 的列表中，在移除之前，相同的名称会被拒绝。请服务器管理员在数据库服务器上将其移除；在此期间，请选择其他名称。', // 105fd53f
    'err.DATABASE_CREATE_LEFT_OVER.administrator': '创建 {name} 已停止，CelikPanel 无法撤回已创建的内容：{left}。这些内容不在 CelikPanel 的列表中，在移除之前，相同的名称会被拒绝。请在数据库服务器上将其移除，或选择其他名称。', // b7b1f685
    'err.AUTH_STATUS_UNAVAILABLE': '面板刚才无法检查您的登录状态，因此未执行此请求。请稍后重试；如果情况持续，请管理员查看面板的日志（sudo journalctl -u celikpanel-panel）。', // ebea7cb1
    'fileAccess.title': 'FTP、SFTP 和 SSH', // 52c2da4a
    'fileAccess.desc': '使用 FileZilla 等程序连接到此网站的文件。您以网站自己的账户登录，只能看到此网站的文件夹；服务器的其他部分保持封闭。', // 2895e1d8
    'fileAccess.checking': '正在从服务器读取此网站的访问设置…', // a0474149
    'fileAccess.unknown': '刚才无法读取此网站的访问设置。未更改任何内容。请重试。', // 34b061e8
    'fileAccess.enable': '文件访问（FTP 和 SFTP）', // 5eb8c787
    'fileAccess.enableHint': 'FTP 始终加密（FTP over TLS）；不提供未加密的 FTP。SFTP 使用相同的用户名和密码，且不会开放命令行。', // 460e8245
    'fileAccess.ssh': '命令行（SSH）', // 3a8a7383
    'fileAccess.sshHint': '限定在此网站文件夹内的命令行，仅提供基本的文件工具。仅在需要时启用。', // b6077c41
    'fileAccess.sshNotInPlan': '此订阅的套餐不包含命令行。文件访问不受影响；服务商可以添加。', // 8335e390
    'fileAccess.passwordIsSet': '已设置密码。留空则保留现有密码。CelikPanel 不会存储它，也无法再次显示。', // 59890d19
    'fileAccess.passwordNone': '尚无密码。请设置密码，或在下方添加 SSH 密钥。CelikPanel 不会存储密码。', // 331ebdb2
    'fileAccess.keys': 'SSH 密钥', // f9a7470a
    'fileAccess.keysNone': '尚无密钥。密钥比密码更安全。', // 5a7c38d7
    'fileAccess.keyRemove': '移除', // c3812fc4
    'fileAccess.keyHint': '粘贴一个公钥（.pub 文件），例如 ssh-ed25519 AAAA… you@laptop。切勿粘贴私钥。', // 9c97a1ba
    'fileAccess.review': '查看更改', // 5f9c4a4c
    'fileAccess.reviewNothing': '尚未更改任何内容；请先在上方进行更改，然后查看。', // ab3fb685
    'fileAccess.passwordAfterTick': '勾选上方的“文件访问”后开放。', // 51ce09e9
    'fileAccess.apply': '应用更改', // 09fa511b
    'fileAccess.cancel': '取消', // 19766ed6
    'fileAccess.previewTitle': '服务器将进行以下更改：', // 23bb1688
    'fileAccess.previewNothing': '服务器上无需更改任何内容。', // db19347b
    'fileAccess.previewUnknown': '未收到服务器的答复，因此无法查看此更改。未更改任何内容。请重试。', // 5c7b2ace
    'fileAccess.saved': '访问已开放。请使用此部分顶部的信息进行连接。', // 14a0d6ec
    'fileAccess.closed': '访问已关闭。网站继续运行。', // 93db98ac
    'fileAccess.applying': '正在更改文件访问', // 7eba1b43
    'fileAccess.applyingStep': '正在服务器上应用更改', // 617e59ff
    'adminNext.access.rootLeftLarge': '{account} 的登录已按要求关闭，但其访问文件夹 {folder} 尚未移除：该文件夹很大，包含的文件超过一次可移除的数量。请重新保存：移除会从停止处继续；请重复操作，直到此提示消失。', // aea8f175
    'fileAccess.block.noSite': '此域名没有网站文件，因此没有可连接的内容。请先在“网站”部分的“网站类型”下为其设置网站。', // 8fa54371
    'fileAccess.block.notInPlan': '此订阅的套餐不包含文件访问。您的服务商可以添加；网站文件仍可在文件管理器中使用。', // 780fbf49
    'fileAccess.block.suspended': '此订阅未处于有效状态，因此无法开放或更改访问，但仍可将其关闭。请您的服务商续订该订阅。', // 12779f71
    'fileAccess.block.agentUpgrade': '服务器上的 Agent 尚不提供文件访问。请服务器管理员在面板自己的更新页面上完成面板更新。', // d4d40ed8
    'fileAccess.block.agentUnavailable': '服务器上的 Agent 没有响应，因此访问状态尚不清楚。未更改任何内容。请稍后重试。', // fadaa470
    'fileAccess.block.noAccount': '服务器上缺少该网站的系统账户。开放访问之前，请服务器管理员在“网站”部分检查该网站。', // cefd09ba
    'fileAccess.block.accountMismatch': '服务器上存在与此网站同名的账户，但它不属于此网站，因此 CelikPanel 不会改动它。请服务器管理员检查。', // d77c44b6
    'fileAccess.block.noSSHD': '此服务器没有 SFTP 所需的 OpenSSH 服务器。它由您的服务商（服务器管理员）安装；请与其联系。', // bc98344d
    'fileAccess.block.sshOwner': '服务器管理员手动更改过 CelikPanel 的 SSH 访问文件（/etc/ssh/sshd_config.d/60-celikpanel-file-access.conf）。CelikPanel 将其保留；在该文件被移除或恢复之前，不会更改任何内容。', // 8505408f
    'fileAccess.block.keysOwner': '此账户的密钥文件在服务器上被手动更改过。CelikPanel 将其保留，不会在此更改密钥。', // 77e8cbf7
    'fileAccess.block.passwordAuthOff': '此服务器的 SFTP 和 SSH 只接受 SSH 密钥。请在下方添加密钥；FTP 仍使用密码。', // 617b7d6d
    'fileAccess.block.ftpMissing': '此服务器上未安装 FTP，请使用 SFTP，用户名和密码相同。FTP 由您的服务商（服务器管理员）安装；如有需要，请与其联系。', // b61c5ca0
    'fileAccess.block.ftpMissingAdmin': '未安装 FTP（vsftpd），因此只能使用 SFTP。该按钮会打开 vsftpd 的安装窗口；CelikPanel 会将其设置为仅使用 FTP over TLS。', // 3f566b54
    'fileAccess.block.ftpOwner': '服务器管理员手动配置了 FTP（vsftpd），因此 CelikPanel 不会更改它。SFTP 可以使用；FTP 遵循管理员的设置。', // 6c037e06
    'fileAccess.block.selfSigned': 'FTP 使用服务器自己的证书，因此 FileZilla 会询问一次是否信任它。仅当其 SHA-256 指纹为 {sha} 时才信任。', // db761873
    'fileAccess.block.fail2ban': '未安装 Fail2ban，因此不会封禁反复输错密码的地址。建议安装。', // 2da8bf36
    'fileAccess.block.shells': '此服务器上有{count}个托管账户仍保留此版本之前的命令行。为网站开放或关闭访问时，会关闭相应订阅的命令行。', // 38f64de3
    'fileAccess.warn.ftp_not_installed': '此服务器上未安装 FTP；SFTP 可以使用。', // 47bb6f82
    'fileAccess.warn.ftp_owner_config': '此服务器上的 FTP 是手动配置的，因此 CelikPanel 未更改它；SFTP 可以使用。', // 07eca1dc
    'fileAccess.warn.ftp_rejected': '无法更新 FTP；已恢复之前的 FTP 设置。SFTP 可以使用。请服务器管理员检查 vsftpd。', // 6c813c52
    'fileAccess.warn.ftp_self_signed': 'FTP 使用服务器自己的证书；FileZilla 会询问一次是否信任它。', // 48761be9
    'fileAccess.warn.ftp_firewall_closed': 'FTP 已设置，但无法在服务器的防火墙中开放其端口，因此可能无法从外部访问 FTP；SFTP 可以使用。请服务器管理员在“组件”中重新安装 FTP 服务器（其设置会保留），这样会开放端口。', // e1c928af
    'fileAccess.warn.fail2ban_missing': '未安装 Fail2ban，因此不会封禁反复输错密码的地址。', // b4239292
    'fileAccess.warn.fail2ban_failed': '无法将 FTP 封禁规则添加到 Fail2ban；访问可以使用。', // 7a84a0c5
    'fileAccess.warn.fail2ban_owner_config': 'Fail2ban 的 FTP 规则被手动更改过，因此 CelikPanel 将其保留。', // 17245e65
    'fileAccess.warn.ssh_password_auth_off': '此服务器的 SFTP 只接受 SSH 密钥；请添加密钥，或使用密码通过 FTP 连接。', // eeb870bc
    'fileAccess.warn.jail_no_devices': '命令行的文件夹位于挂载时未启用设备文件的磁盘上，因此某些工具可能无法使用。', // 6a6d238a
    'fileAccess.warn.jail_programs_missing': '此服务器上未安装某些命令行工具，因此命令行中没有它们。命令行的其他部分可以正常使用。服务器管理员可以使用系统的软件包管理器安装它们，然后在此处重新保存访问设置。', // 7c6934ae
    'fileAccess.warn.jail_programs_missing_named': '此服务器上未安装，因此命令行中没有：{names}。命令行的其他部分可以正常使用。您的服务商（服务器管理员）可以安装它们；如有需要，请与其联系。', // d7154ce4
    'fileAccess.sshTools.missing': '尚无法启用命令行（SSH）：此服务器缺少 {names}，而命令行的工具取自服务器。FTP 和 SFTP 可以使用。', // d2330182
    'fileAccess.sshTools.kept': '在此期间，此账户保留其命令行，但没有这些工具。', // cd618db5
    'fileAccess.sshTools.admin': '在此一键安装它们：发行版的官方软件包 {packages}。安装完成后，该选项会立即出现。', // 24b29fdc
    'fileAccess.sshTools.install': '安装工具', // 34fe7b2c
    'fileAccess.sshTools.installed': '工具已安装。现在可以启用命令行。', // 2e5fcb3a
    'fileAccess.sshTools.changed': '在此期间，缺少的内容发生了变化，因此未安装任何内容。已重新读取列表；请重新安装。', // 32249616
    'fileAccess.sshTools.failed': '工具未安装。软件包管理器的消息：{reason}。请在服务器上解决此问题，然后再次点击该按钮。', // 2737df19
    'fileAccess.recipe.title': '使用 FileZilla 连接', // 52137754
    'fileAccess.recipe.username': '用户名', // b82e11da
    'fileAccess.recipe.step1': '打开“文件 → 站点管理器”，选择“新站点”。', // a51aa9e4
    'fileAccess.recipe.step2': '使用 FTP：协议选择 FTP，主机为 {host}，加密选择“要求显式的 FTP over TLS”。', // 8c9df53b
    'fileAccess.recipe.step3': '登录类型选择“正常”，用户为 {username}，并输入您的密码。', // 3ea840b1
    'fileAccess.recipe.step5': '如使用 SFTP：协议选择 SFTP，主机为 {host}，端口为 {port}，用户和密码相同，或使用您的密钥。', // e3c4a365
    'fileAccess.recipe.note': 'FTP 使用被动端口 {min}–{max}。', // 1f6c8f09
    'err.FILE_ACCESS_INVALID': 'CelikPanel 未接受此输入，因此未更改任何内容。', // 826b0272
    'err.FILE_ACCESS_UNAVAILABLE': '此域名没有网站文件，因此没有可连接的内容。请先为其设置网站。', // c28aa13b
    'err.FILE_ACCESS_NOT_PERMITTED': '此订阅的套餐不包含文件访问，因此未更改任何内容。您的服务商可以添加。', // 5f3da760
    'err.FILE_ACCESS_SSH_NOT_PERMITTED': '此订阅的套餐不包含命令行，因此未更改任何内容。文件访问不受影响。', // 086b66b9
    'err.FILE_ACCESS_SUBSCRIPTION_INACTIVE': '此订阅未处于有效状态，因此无法开放访问。请您的服务商续订。', // 9c968fbc
    'err.FILE_ACCESS_AGENT_UPGRADE_REQUIRED': '服务器上的 Agent 尚不提供文件访问，因此未更改任何内容。请服务器管理员完成面板更新。', // 4c5dc3d3
    'err.FILE_ACCESS_REFUSED': '服务器未进行该更改；原有内容仍在。', // 8cb3d03d
    'err.FILE_ACCESS_REFUSED.sshd_include_missing': '服务器的 SSH 配置不读取 CelikPanel 的访问文件，因此未开放任何内容。请服务器管理员解决此问题。', // 7fd1afa4
    'err.FILE_ACCESS_REFUSED.jail_tools_missing': '服务器缺少命令行所需的工具，因此未启用命令行。请服务器管理员先在此页面安装它们。', // 650aee8b
    'err.FILE_ACCESS_REFUSED.sshd_owner_config': 'CelikPanel 的 SSH 访问文件被手动更改过，因此 CelikPanel 未更改任何内容。请服务器管理员移除该文件，或恢复 CelikPanel 的版本。', // 80be2ef1
    'err.FILE_ACCESS_REFUSED.chroot_unsafe': '包含此服务器托管文件夹的某个文件夹不归 root 所有，或其他账户可写入，因此无法将该账户限定在自己的文件夹内。未开放任何内容。请服务器管理员修正该文件夹。', // b6f9ab92
    'err.FILE_ACCESS_REFUSED.sshd_missing': '此服务器没有 OpenSSH 服务器，因此未开放任何内容。请服务器管理员安装它。', // 547cc41f
    'err.FILE_ACCESS_REFUSED.sshd_rejected': 'SSH 服务器拒绝了新配置，因此未更改任何内容，访问保持原样。请服务器管理员检查 SSH 配置，然后重试。', // 2913eec0
    'err.FILE_ACCESS_REFUSED.no_account': '服务器上缺少该网站的系统账户，因此未更改任何内容。', // 122dd464
    'err.FILE_ACCESS_REFUSED.account_mismatch': '与此网站同名的账户不属于此网站，因此 CelikPanel 未改动它。', // 1a95a3de
    'conndet.stepFolderOptional': '可选：在“高级”选项卡中将“默认远程目录”设置为 {folder}，让程序直接打开您网站的文件夹。您网站的文件位于其中的 public_html。', // 75860839
    'conndet.folderShellHint': '您网站自己的文件夹在这里是 {folder}，旁边是命令行所需的文件夹。Web 服务器显示的文件位于其中的 public_html。', // d3133514
    'conndet.viewDetached': '您网站的文件夹目前未按要求连接到您的访问，因此您的程序可能无法打开它。您的文件是安全的。此问题由您的服务商（服务器管理员）解决；请与其联系。', // 259fc7c3
    'conndet.viewDetachedAdmin': '此网站的文件夹未按要求连接到该账户的文件访问，因此登录的程序可能无法打开它；网站及其文件均正常。请在服务器上运行 sudo systemctl restart {unit}，然后重新打开此页面。sudo systemctl status {unit} 会显示未连接的原因。', // 9bb73fdc
    'conndet.viewRefused': '刚才无法为此网站开放文件访问。未更改任何内容，您的网站照常运行。此问题由您的服务商（服务器管理员）解决；请与其联系，然后重试。', // 7b4a8d26
    'conndet.askProvider': '此问题由您的服务商（服务器管理员）解决；请与其联系，然后重试。', // 12b509a4
    'conndet.viewRefusedAdmin.view_failed': '未开放文件访问，也没有留下残留；网站照常运行。请解决服务器在下方报告的问题，然后重新保存；如果无法连接网站的文件夹，sudo systemctl status {unit} 会显示更多信息。服务器报告：', // 9316f4f5
    'conndet.viewRefusedAdmin.view_group_shared': '未开放文件访问：{name} 的组中有其他账户，因此仅该组可读取的文件夹并非只属于此网站。未更改任何内容。请在服务器上将其他账户移出该组，然后重新保存。', // 03d0c614
    'conndet.viewRefusedAdmin.view_unit_owner': '未开放文件访问：{file} 在服务器上被手动更改过，而 CelikPanel 绝不会覆盖它。未更改任何内容。请移除该文件或恢复 CelikPanel 的版本，然后重新保存。', // 17788e47
    'conndet.viewRefusedAdmin.view_name_invalid': '未开放文件访问：此网站的域名不能用作文件夹名称。未更改任何内容，网站照常运行。这是 CelikPanel 的缺陷，不是您的设置问题；请附上网站名称进行报告。', // ea6c330e
    'filechg.jailRemoved': '将命令行工具从此账户的文件夹中移出。', // 8911e5c5
    'filechg.viewMade': '为 {name} 创建自己的文件夹，其中网站的文件夹使用网站的名称。', // 25dfd3b1
    'filechg.viewChecked': '检查 {name} 中以网站名称显示网站的文件夹。', // 6d042d63
    'filechg.viewRemoved': '移除 {name} 中以网站名称显示网站的文件夹；网站的文件会保留。', // 6f817cae
    'filechg.viewKept': '尚无法完全移除 {name} 的文件夹；网站的文件不受影响。', // 4a63cb55
    'ftpLogins.title': '其他登录账户（FTP 和 SFTP）', // 5d089351
    'ftpLogins.desc': '为设计师或同事提供他们自己的登录账户，只能看到此网站的一个文件夹。他们上传的内容属于网站，因此网站可以使用和更改。登录账户不能打开命令行，也看不到其他文件夹。', // 4a7dc5f3
    'ftpLogins.checking': '正在从服务器读取此网站的其他登录账户…', // 173e4c76
    'ftpLogins.unknown': '刚才无法读取此网站的其他登录账户。未更改任何内容。请重试。', // a6ae9480
    'ftpLogins.limit': '已使用 {used}/{ceiling} 个登录账户', // d0b249d7
    'ftpLogins.limitNone': '已使用{used}个登录账户', // a1d9b078
    'ftpLogins.limitReached': '此订阅的套餐提供的登录账户已全部使用。请移除一个，或向您的服务商申请更多。', // 146ac211
    'ftpLogins.limitReachedManager': '{name} 的套餐提供的登录账户已全部使用。请在其权限中提高数量，或移除一个。', // a8da69d8
    'ftpLogins.openRights': '打开 {name} 的权限', // e141b76f
    'ftpLogins.none': '尚无其他登录账户。', // 8d4b0650
    'ftpLogins.folderLabel': '文件夹：{folder}', // 4e7d7bcd
    'ftpLogins.state.ready': '就绪', // 5fa7aac5
    'ftpLogins.state.noPassword': '没有密码：请设置新密码', // 75d26757
    'ftpLogins.state.suspended': '已随订阅暂停', // b2eaeaa0
    'ftpLogins.state.repairing': '其文件夹已被替换。服务器正在将登录账户重新连接到该文件夹；无需任何操作。', // d6c26c8d
    'ftpLogins.state.jail': '目前无法登录：{reason}', // deba19ef
    'ftpLogins.state.jailAdmin': '管理员检查该文件夹，然后运行：sudo systemctl restart {unit}', // 7815649d
    'ftpLogins.state.jailFix': '请在文件管理器中将文件夹放回原处（必须是真实文件夹，不能是链接），或使用“更改”为登录账户指定其他文件夹。', // bed77bc9
    'ftpLogins.state.unfinished': '未完成：请将其移除，然后重新添加', // 4c63b3c8
    'ftpLogins.state.notOnServer': '服务器上缺失：请将其移除，然后重新添加', // 9d9e0403
    'ftpLogins.state.readOnly': '订阅的磁盘空间已满期间为只读', // 3d81192f
    'ftpLogins.add': '添加登录账户', // 366e8aa8
    'ftpLogins.name': '登录名', // b2d6201d
    'ftpLogins.nameHint': '小写字母、数字、- 和 _，至少包含一个连字符，例如 anna-uploads。它是 FileZilla 中的用户名，之后无法更改。', // 3c486106
    'ftpLogins.folder': '此网站的文件夹', // 0cece049
    'ftpLogins.folderHint': '例如 public_html/uploads；如需整个网站，则为 public_html。该登录账户只能看到此文件夹及其中的内容。文件夹必须已存在；请先在文件管理器中创建。', // 1c2d1691
    'ftpLogins.password': '密码', // e7cf3ef4
    'ftpLogins.save': '添加登录账户', // 5d7cb49a
    'ftpLogins.cancel': '取消', // 19766ed6
    'ftpLogins.change': '更改', // c0bf75bd
    'ftpLogins.newPassword': '新密码（留空则保留当前密码）', // 5dc6a33b
    'ftpLogins.newFolder': '文件夹（不改动则保留）', // 6db4e6fc
    'ftpLogins.saveChange': '保存更改', // d4566a32
    'ftpLogins.folderMissing': '请填写该登录账户可见的文件夹。', // cba498ec
    'ftpLogins.passwordWeak': '新密码不符合其下方的规则。请更正，或清空该字段以保留当前密码。', // 2323263c
    'ftpLogins.remove': '移除', // c3812fc4
    'ftpLogins.confirmAddTitle': '添加登录账户 {login}？', // 590f874f
    'ftpLogins.confirmAdd': '{login} 只能看到 {domain} 的文件夹 {folder}，通过 SFTP 和加密的 FTP 访问。服务器会为其创建一个账户和一个封闭的文件夹；它不能打开命令行。', // c574556b
    'ftpLogins.progressAdd': '正在添加登录账户 {login}', // 53f25d8e
    'ftpLogins.confirmChangeTitle': '更改登录账户 {login}？', // a970064f
    'ftpLogins.confirmChange': '更改会立即在服务器上进行。如果更改文件夹，该登录账户已打开的连接会结束，需重新登录。', // c97de517
    'ftpLogins.progressChange': '正在更改登录账户 {login}', // 3a3b29f3
    'ftpLogins.confirmRemoveTitle': '移除登录账户 {login}？', // ec8f02c4
    'ftpLogins.confirmRemove': '{login} 将无法再登录，其已打开的连接会立即结束。它上传的文件会保留在网站中。', // 245cfdaf
    'ftpLogins.progressRemove': '正在移除登录账户 {login}', // d3c24456
    'ftpLogins.added': '登录账户 {login} 已就绪。', // 5fb9a8ca
    'ftpLogins.changed': '登录账户 {login} 已更改。', // 796e5ae2
    'ftpLogins.removed': '登录账户 {login} 已移除。', // 23a5a0bc
    'ftpLogins.connect': '登录账户如何连接', // f6892e13
    'ftpLogins.connectHost': '服务器：{host}', // 9e50bc87
    'ftpLogins.connectUser': '用户名：登录账户的名称。密码：在此设置的密码（CelikPanel 不会保留它）。', // 905e3e89
    'ftpLogins.connectSftp': 'SFTP：端口 {port}', // 04dbdcfd
    'ftpLogins.connectFtp': '加密的 FTP（FTP over TLS，在 FileZilla 中为“要求显式的 FTP over TLS”）：端口 {port}，被动端口 {min}–{max}', // bb321f23
    'ftpLogins.connectFolder': '登录账户从 /files 开始，即它在网站中的文件夹。', // 6dd84c7c
    'ftpLogins.block.noSite': '此域名没有网站文件，因此没有可供登录账户访问的内容。请先在“网站”部分的“网站类型”下为其设置网站。', // b267a316
    'ftpLogins.block.notInPlan': '此订阅的套餐不包含文件访问，因此无法添加登录账户。您的服务商可以添加该权限。', // 3c45c7b0
    'ftpLogins.block.notInPlanManager': '{name} 的套餐不包含文件访问，因此无法添加登录账户。请打开其权限进行添加。', // 10fb0559
    'ftpLogins.block.suspended': '此订阅未处于有效状态，因此无法添加或更改登录账户；它们已暂停，但仍可移除。请您的服务商续订该订阅。', // 32fbf7b7
    'ftpLogins.block.agentUpgrade': '服务器上的 Agent 尚不提供其他登录账户。请服务器管理员在面板自己的更新页面上完成面板更新。', // c5594b8d
    'ftpLogins.block.agentUnavailable': '服务器上的 Agent 没有响应，因此登录账户的状态尚不清楚。未更改任何内容。请稍后重试。', // b55facbc
    'ftpLogins.block.noSSHD': '此服务器没有登录账户所需的 OpenSSH 服务器。它由您的服务商（服务器管理员）安装。', // f93030f5
    'ftpLogins.block.noSSHDAdmin': '此服务器没有登录账户所需的 OpenSSH 服务器。请使用操作系统的软件包管理器安装它（openssh-server；在 Arch 上为 openssh），然后返回此处。', // 3ac1a467
    'ftpLogins.block.sshOwner': 'CelikPanel 的 SSH 访问文件（/etc/ssh/sshd_config.d/60-celikpanel-file-access.conf）被手动更改过，因此 CelikPanel 不会更改任何登录账户。请您的服务商移除该文件或恢复 CelikPanel 的版本。', // 5b17798a
    'ftpLogins.block.sshOwnerAdmin': '/etc/ssh/sshd_config.d/60-celikpanel-file-access.conf 被手动更改过，因此 CelikPanel 不会更改任何登录账户。请移除该文件或恢复 CelikPanel 的版本（上方的网站访问设置会重新写入它）。', // a8e11f53
    'ftpLogins.block.ftpMissing': '此服务器上未安装 FTP，因此登录账户使用 SFTP。如有需要，由您的服务商安装 FTP。', // 92f16794
    'ftpLogins.block.ftpOwner': '此服务器上的 FTP（vsftpd）是手动配置的，因此 CelikPanel 不会向其添加登录账户；登录账户使用 SFTP。', // 00d23ec1
    'ftpLogins.warn.sftp_password_off': '此服务器的 SSH 只接受密钥，而登录账户使用密码登录，因此无法使用 SFTP：登录账户通过 FTP over TLS 连接到 {host}，端口 {port}。', // 80d89778
    'ftpLogins.noSignIn.keys': '目前登录账户还无法在此服务器上登录：这里的 SSH 只接受密钥，登录账户使用密码登录，而 FTP over TLS 不可用。', // 453e8f84
    'ftpLogins.noSignIn.shells': '目前登录账户还无法在此服务器上登录：服务器自己的登录规则拒绝没有命令行的账户使用 SSH（pam_shells），而 FTP over TLS 不可用。', // 857972b4
    'ftpLogins.noSignIn.ftpMissingAdmin': '请从“组件”安装 FTP 服务器（vsftpd）；之后登录账户可通过 FTP over TLS 连接，您也可以在此添加它们。', // 867de8b7
    'ftpLogins.noSignIn.ftpOwnerAdmin': '此服务器上的 FTP（vsftpd）是手动配置的，因此 CelikPanel 不会向其添加登录账户；保留还是更改该配置由您决定。', // 119277b4
    'ftpLogins.noSignIn.sshChoiceAdmin': '允许 SSH 使用密码也可以；这由您自己决定，CelikPanel 不会更改 SSH 设置。', // 66fb7d4f
    'ftpLogins.noSignIn.provider': '请您的服务商（服务器管理员）在此服务器上提供 FTP over TLS。在此之前无法添加登录账户。', // 196e4697
    'ftpLogins.warn.sftp_shell_refused': '此服务器自己的登录规则拒绝没有命令行的账户使用 SSH（pam_shells，如 Arch Linux），因此登录账户通过 FTP over TLS 连接；使用密码的 SFTP 会被拒绝。CelikPanel 不会更改该规则。', // 24e1cb50
    'ftpLogins.warn.ftp_not_installed': '此服务器上未安装 FTP；该登录账户使用 SFTP。', // 6a318356
    'ftpLogins.warn.ftp_owner_config': '此服务器上的 FTP 是手动配置的，因此未将登录账户添加到其中；它使用 SFTP。', // 34f9cc58
    'ftpLogins.warn.ftp_rejected': '无法更新 FTP；已恢复之前的 FTP 设置，该登录账户使用 SFTP。请服务器管理员检查 vsftpd。', // 16d6e0c0
    'ftpLogins.warn.ftp_firewall_closed': 'FTP 已设置，但无法在服务器的防火墙中开放其端口，因此可能无法从外部访问 FTP；SFTP 可以使用。请服务器管理员在“组件”中重新安装 FTP 服务器（其设置会保留），这样会开放端口。', // e1c928af
    'err.FTP_LOGIN_INVALID': '无法保存此登录账户，未更改任何内容。', // bd0c5d69
    'err.FTP_LOGIN_NAME_TAKEN': '此名称在服务器上已被占用。请选择其他登录名；未更改任何内容。', // 3b954aa6
    'err.FTP_LOGIN_NOT_FOUND': '此网站没有该登录账户。正在重新读取列表。', // 4ed622a6
    'err.FTP_LOGIN_LIMIT_REACHED': '此订阅的套餐提供的登录账户已全部使用。请移除一个，或由服务商提高套餐的登录账户数量。未更改任何内容。', // 25743571
    'err.FTP_LOGIN_AGENT_UPGRADE_REQUIRED': '服务器上的 Agent 尚不提供其他登录账户。请服务器管理员先完成面板更新。', // 31a8038d
    'err.FTP_LOGIN_REFUSED': '服务器未进行此更改。', // 22931026
    'err.FTP_LOGIN_REFUSED.folder': '无法使用该文件夹：它必须是此网站中已存在的真实文件夹，且路径中没有链接。请在文件管理器中创建它（或将其放回原处），然后重试。未更改任何内容。', // 44398ce7
    'err.FTP_LOGIN_REFUSED.jail': '服务器无法将该登录账户限定在其文件夹内，因此未开放该登录账户，并已撤销之前的步骤。', // 60fe9a67
    'err.FTP_LOGIN_REFUSED.sshd_owner_config': 'CelikPanel 的 SSH 访问文件被手动更改过，因此 CelikPanel 不会更改任何登录账户。请服务器管理员移除该文件或恢复 CelikPanel 的版本。', // e085137a
    'err.FTP_LOGIN_REFUSED.unit_owner_config': '此登录账户的单元文件在服务器上被手动更改过，因此 CelikPanel 不会更改它。请服务器管理员移除该文件或恢复 CelikPanel 的版本。', // d224e52e
    'err.FTP_LOGIN_REFUSED.sshd_rejected': 'OpenSSH 未接受该更改，因此已恢复原状，未更改其他内容。请服务器管理员检查 SSH 配置。', // f3ce5318
    'err.FTP_LOGIN_REFUSED.sshd_include_missing': '服务器的 SSH 配置不读取 CelikPanel 的访问文件，因此未更改任何内容。请服务器管理员解决此问题。', // 61c11b3d
    'err.FTP_LOGIN_REFUSED.no_sshd': '此服务器没有登录账户所需的 OpenSSH 服务器。请服务器管理员先安装它。', // 1d48e44e
    'err.FTP_LOGIN_REFUSED.name_taken': '此名称在服务器上已被占用。请选择其他登录名；未更改任何内容。', // 3b954aa6
    'err.FTP_LOGIN_REFUSED.no_sign_in': '该登录账户本来就无法在此服务器上登录：服务器不接受它通过 SFTP 使用密码，也不提供 FTP over TLS，因此未创建它，并已撤销之前的步骤。您的服务商可以在服务器上更改这一点；请与其联系，然后重新添加登录账户。', // eb3e6e5c
    'err.FTP_LOGIN_REFUSED.site_account': '该网站自己的账户在服务器上缺失或已更改，因此无法添加登录账户。请服务器管理员在“网站”部分检查该网站。', // b9dbf71d
    'limits.key.ftp.max_logins': '每个订阅的额外 FTP/SFTP 登录账户', // 9fff035d
    'opstep.ftplogin.check': '正在检查登录账户、文件夹和套餐', // 280eefa6
    'opstep.ftplogin.server_change': '正在服务器上进行更改', // a0144a27
    'opstep.ftplogin.server_changeNote': '账户、其封闭的文件夹、SSH、FTP 和密码，依次检查，前一项通过后再进行下一项。', // a315bd84
    'opstep.ftplogin.finish': '正在记录结果', // 5274a596
    'dashboard.audit.action.ftp_login.add': '为网站添加了 FTP/SFTP 登录账户', // bfd35dac
    'dashboard.audit.action.ftp_login.update': '更改了网站的 FTP/SFTP 登录账户', // 532c80f3
    'dashboard.audit.action.ftp_login.remove': '移除了网站的 FTP/SFTP 登录账户', // 6fbfa7d0
    'guide.title': '使用指南', // 86a2a9ba
    'guide.subtitle': '逐章介绍如何使用 CelikPanel。同一份指南也发布在 celikpanel.net 上。', // 0f765f87
    'guide.button': '帮助', // b79cac92
    'guide.menu.page': '此页面的帮助', // 5cb512fd
    'guide.menu.guide': '使用指南', // 86a2a9ba
    'guide.menu.tour': '开始导览', // a83c4366
    'guide.loading': '正在打开指南…', // a742969f
    'guide.unknown': '刚才无法打开指南。其他功能不受影响。请重试。', // d4c6fa0d
    'guide.noTopic': '此页面还没有自己的章节，因此指南从开头打开。', // b7d8cb50
    'guide.chapters': '章节', // 9831375b
    'guide.notInGuide': '该章节不在此指南中，因此指南从开头打开。', // 0dbe1661
    'guide.close': '关闭指南', // 5a7b7451
    'guide.openFull': '在完整指南中打开', // 0e1183b5
    'guide.viewAs': '显示指南的对象', // fca7fab2
    'guide.viewAsHint': '您看到的是管理员的章节。选择角色即可阅读您的代理商和客户所看到的内容。', // d609e925
    'guide.search.label': '搜索指南', // ec7b0f09
    'guide.search.placeholder': '搜索，例如：SSH', // 32ee77e8
    'guide.search.none': '此指南中没有与“{query}”匹配的内容。请尝试其他词语，或选择一个章节。', // aeddfe19
    'guide.search.count': '{count}条结果', // d6c49c40
    'guide.search.text': '正在搜索所有章节的正文…', // 78d26e36
    'guide.search.partial': '无法获取部分章节的正文，因此只能按标题和小标题找到它们。请重新搜索以重试。', // 08477642
    'guide.note': '说明', // d8da2c49
    'guide.warning': '警告', // e981ddae
    'guide.table': '表格：{name}', // 581576c6
    'guide.external': '（在新标签页中打开）', // b7843c47
    'guide.link': '了解工作方式', // bdbd7706
    'guide.tour.label': 'CelikPanel 导览', // 42bb9089
    'guide.tour.progress': '第{step}步，共{total}步', // 0560ca6c
    'guide.tour.skip': '跳过导览', // 62762c9e
    'guide.tour.back': '返回', // 76900f1b
    'guide.tour.next': '下一步', // 1ff57a29
    'guide.tour.finish': '完成', // a6c7a84b
    'guide.tour.saveFailed': '无法保存您的选择，因此下次登录时可能会再次提供导览。其他功能不受影响。', // 6d35bd62
    'guide.tour.offer.title': '导览有新步骤', // 0c86f603
    'guide.tour.offer.text': '自您上次查看导览以来，部分页面有所变化。导览需要一分钟，您可以在任何一步停止。', // fd6c3bf5
    'guide.tour.offer.take': '开始导览', // a83c4366
    'guide.tour.offer.dismiss': '暂不', // a0e63d7c
    'guide.tour.welcome.title': '欢迎使用 CelikPanel', // a9e19898
    'guide.tour.welcome.text': '此简短导览介绍各项功能的位置。您可以在任何一步跳过，之后也可以从右上角的 ? 菜单重新查看。', // 27509e92
    'guide.tour.setup.title': '服务器设置', // 69cac9ff
    'guide.tour.setup.text': '在此完成服务器的初始设置：服务器的用途、名称以及应运行的内容。该页面会说明还缺少什么以及原因。', // 16e606e7
    'guide.tour.components.title': '组件', // a150ce22
    'guide.tour.components.text': '安装并维护服务器运行的内容：Web 服务器、PHP、邮件、DNS 和数据库。每个组件都有自己的页面。', // 06e57669
    'guide.tour.domains.title': '域名', // ced67718
    'guide.tour.domains.text': '每个网站、邮箱和 DNS 区域都属于一个域名。打开域名即可查看其各部分：网站、文件、邮件、数据库、DNS 等。', // 8b9bc5aa
    'guide.tour.users.title': '用户', // 6b0cc904
    'guide.tour.users.text': '在此创建您的套餐和客户。客户可以使用什么，取决于您为其分配的套餐。', // 1829b896
    'guide.tour.dashboard.title': '首页', // 67b69646
    'guide.tour.dashboard.text': '您的网站以及需要您关注的事项的概览。', // c4b4bbab
    'guide.tour.databases.title': '数据库', // 61d2afe2
    'guide.tour.databases.text': '为您的网站创建数据库及其用户。', // c197e12b
    'guide.tour.help.title': '每个页面都有帮助', // bd29ceb1
    'guide.tour.help.text': '在任何页面点击 ?，即可阅读指南中解释该页面的部分。完整指南和此导览也在同一菜单中。', // f95347c2
    'guide.tour.account.title': '您的菜单', // 1840663b
    'guide.tour.account.text': '您的账户：密码、邮箱地址和两步验证。也可在此退出登录。', // e13d973d
    'guide.tour.accountUser.text': '在此更改您的密码和邮箱地址，以及退出登录。', // 8de8a580
    'hostDNS.missing': '此服务器的主机名 {host} 无法在公共 DNS 中解析：没有对应的地址记录。', // 044cc279
    'hostDNS.other': '此服务器的主机名 {host} 在公共 DNS 中指向其他地址，而不是此服务器。', // f55c1739
    'hostDNS.zoneNext': '此面板提供 {zone} 区域。由谁处理：您。下一步：为此服务器添加地址记录；公共 DNS 会在几分钟内显示它。', // 66db1dd4
    'hostDNS.presentNext': '此面板上的 {zone} 区域已有对应的{records}，但公共 DNS 尚未以此应答。通常是该区域尚未委派给此服务器的域名服务器，或更改仍在传播中。由谁处理：您，在域名注册商处。下一步：在注册商处检查 {zone} 的域名服务器，然后点击“重新检查”。', // 3148c721
    'hostDNS.externalNext': '{domain} 的 DNS 不由此面板提供。由谁处理：管理该 DNS 的人。下一步：在那里添加地址记录 {host} → {ip}，然后点击“重新检查”。', // f63245de
    'hostDNS.otherNext': '公共 DNS 的应答为 {addresses}；此服务器为 {ip}。由谁处理：管理该 DNS 的人。下一步：如果这并非有意，请更改地址记录，然后点击“重新检查”。', // b6b9246e
    'hostDNS.why': '从此服务器发送邮件以及为该名称签发证书，都需要该名称可以解析。未更改服务器上的任何内容。', // cd9ea4f7
    'hostDNS.add': '添加记录…', // bdb9d792
    'hostDNS.recheck': '重新检查', // fb7099ad
    'hostDNS.openZone': '打开 {zone} 区域', // 3661e457
    'hostDNS.dialogTitle': '将地址记录添加到 {zone}', // 5ac5b09c
    'hostDNS.dialogBody': '以下记录将添加到此面板上的 {zone} 区域并发布，使 {host} 解析到此服务器：', // 442cb3a7
    'hostDNS.dialogWait': '此后几分钟内，公共解析器可能仍保留旧的“不存在”应答。', // c310020f
    'hostDNS.confirm': '添加并发布', // b635feca
    'hostDNS.added': '记录已添加到 {zone} 并发布。公共 DNS 会在几分钟内显示 {host}；届时请点击“重新检查”。', // 2df21d0d
    'hostDNS.addFailed': '无法将记录 {record} 添加到 {zone}：{reason}', // d66d7ee0
    'hostDNS.addLost': '未收到关于 {record} 的答复，因此它可能已添加，也可能未添加。不会自动重新发送：请点击“重新检查”，或打开该区域查看。', // ebbb1a60
    'license.operator.title': '此服务器使用为其签署的许可证运行', // 019eef0b
    'license.operator.help': '持有者：{holder}。有效期至 {until}。此许可证是放置在此服务器上的文件；不会在线检查，在其有效期间，面板不会联系许可证服务。', // 0c171e9e
    'license.clockBehind.operatorHelp': '此服务器的时钟早于其许可证文件的签署日期，或被调回，因此无法确认许可证。网站、邮件、DNS 和计划任务继续运行。请服务器管理员启用时间同步（例如：timedatectl set-ntp true）或校正时钟，然后点击“重新检查”。', // 830d21d1
    'license.operator.soonTitle': '此服务器的许可证文件于 {until} 到期', // 33cc48e6
    'license.operator.soonHelp': '在该日期之前，请服务器所有者使用 operator-licence 工具为此服务器签署新的许可证文件，并以 root 身份将其放置在服务器上。面板会在下一次请求时读取新文件；其他内容不变。', // a07390d1
    'license.operator.expiredHelp': '此服务器的许可证文件已到期。请服务器所有者放置为此服务器签署的新许可证文件，或者您可以在下方输入许可证密钥。只要其中之一有效，面板就会立即重新开放。网站、邮件、DNS 和计划任务继续运行。', // 761b2cf3
    'license.operatorFile.title': '此服务器有许可证文件，但未被接受', // 433bce2b
    'license.operatorFile.note': '未更改任何内容：此文件不会开放任何功能，此处显示的许可证仍按之前的方式判定。', // adba8a71
    'license.operatorFile.malformed': '文件已损坏或不完整。请服务器所有者为此服务器签署新文件并重新放置；面板会在下一次请求时读取它。', // 1cb09b82
    'license.operatorFile.unknown_format': '此面板版本不读取该类型的文件。请服务器所有者使用与此版本匹配的 operator-licence 工具签署新文件，或更新面板；面板会在下一次请求时读取该文件。', // 8ec36bc1
    'license.operatorFile.bad_signature': '文件的签名与此面板版本信任的密钥不符。请服务器所有者使用正确的密钥签署新文件并重新放置；面板会在下一次请求时读取它。', // 0fc05d1b
    'license.operatorFile.other_server': '该文件是为其他服务器签署的。请服务器所有者使用此服务器的机器 ID（cat /etc/machine-id）签署文件并重新放置；面板会在下一次请求时读取它。', // 107d53c7
    'license.operatorFile.no_key': '此面板版本不包含许可证文件所用的密钥，因此无法接受任何文件。请通过更新面板安装包含该密钥的 CelikPanel 版本；之后会在下一次请求时读取该文件。', // d4d955ea
    'license.operatorFile.not_regular': '该文件是链接，或不是普通文件。请服务器所有者使用 operator-licence 工具显示的命令，将其重新放置为普通文件；面板会在下一次请求时读取它。', // 319ed0b4
    'license.operatorFile.not_root_owned': '该文件不归 root 所有。请服务器所有者使用 operator-licence 工具显示的命令重新放置它（所有者 root，组 celikpanel，权限模式 0640）；面板会在下一次请求时读取它。', // 4cf0cb9f
    'license.operatorFile.writable': 'root 以外的用户可以更改该文件。请服务器所有者以 root 身份运行：chmod 0640 /etc/celikpanel/operator-license.json；面板会在下一次请求时读取它。', // fa275916
    'license.operatorFile.too_large': '该文件大于许可证文件可能的大小。请服务器所有者重新放置 operator-licence 工具写入的文件；面板会在下一次请求时读取它。', // 3cbffb75
    'license.operatorFile.unreadable': '面板无法读取该文件。请服务器所有者使用 operator-licence 工具显示的命令重新放置它（所有者 root，组 celikpanel，权限模式 0640）；面板会在下一次请求时读取它。', // 602b5f20
    'life.offer.title': '提供给客户', // 713f5d57
    'life.audit.pending.waiting': '有{count}条审计记录正在等待保存：记录它们时，CelikPanel 自己的数据库处于忙碌状态。它们已被保留，待数据库空闲后会立即按顺序并以各自的时间自动保存。无需任何人处理。', // df679c4e
    'life.audit.pending.stalled': '有{count}条审计记录已超过十分钟未能保存，因为 CelikPanel 自己的数据库一直拒绝它们。它们已被保留，没有丢失，并会自动重试。所有者（您）：请在此服务器上运行 sudo systemctl restart celikpanel-panel（只会重启面板；网站、邮件和 DNS 继续运行）；启动后会保存它们。如果情况持续，sudo journalctl -u celikpanel-panel -n 100 会显示原因。', // 361434f1
    'life.offer.intro': '客户从此处提供的版本中为其网站选择 {name} 版本。隐藏某个版本不会改变任何网站：已使用该版本的网站会保留它并继续运行，其所有者会看到提示。作为管理员，您始终可以选择任何已安装的版本。', // 61e7eee4
    'life.offer.toggle': '向客户提供 {name} {version}', // d4221f90
    'life.offer.offered': '已提供', // 95e7004b
    'life.offer.hidden': '对客户隐藏', // dbfe7dc4
    'life.offer.notInstalled': '（已不再安装）', // 3b5f27ee
    'life.offer.checking': '正在读取向客户提供的版本…', // 1b391f0a
    'life.offer.unknown': '无法读取向客户提供的版本。未更改任何内容。请重试。', // b6a92f02
    'life.offer.failed': '服务器未接受。', // a87846a2
    'life.offer.notSaved': '未保存：{what}。{reason}', // 1a471020
    'life.offer.savedSome': '已保存：{what}。', // 26be5b2b
    'life.offer.customerKept': '{name} {version} 不再提供给新的选择。您的网站会保留它并继续运行；切换到其他版本之前，请咨询您的管理员。', // a8b3eff2
    'life.offer.adminKept': '{name} {version} 对客户隐藏。此网站会保留它并继续运行；其所有者会看到该版本不再提供给新的选择。', // 04e19bdb
    'life.webmail.rowLocked': '正在检查服务器状态或运行其他操作，因此更新已暂停。无需任何操作：完成后该按钮会重新可用。', // d52d8407
    'life.repo.title': '软件源：{name}', // 5764606b
    'life.repo.checking': '正在读取软件源…', // 00aa8a3c
    'life.repo.unknown': 'CelikPanel 无法读取此软件源，因此不显示其任何信息。未更改任何内容。请重试。', // 661d1602
    'life.repo.state.confined': '已限定到 {component}：它添加发行版未附带的版本，绝不会替换发行版的软件包，无论是通过 CelikPanel 还是您自己运行 apt upgrade。', // 1bd7585e
    'life.repo.state.edited': '限定此软件源的规则文件 {path} 在服务器上被更改过。CelikPanel 保持其原样，不会检查它现在允许什么。', // 5e288034
    'life.repo.state.owner_rule': '此软件源的规则由您自己的首选项文件设置（{files}）。CelikPanel 保持其原样，不会写入自己的规则。', // a1e05165
    'life.repo.state.not_written': '未限定：普通的 apt upgrade 可能会用此软件源的版本替换发行版的软件包。“限定…”会在写入任何内容之前准确显示将更改什么；它现在不会更改任何已安装的软件包。', // 53446f1d
    'life.repo.state.unknown': '此软件源是否已限定到其组件尚不清楚：此服务器上的 Agent 未报告。', // d34708e2
    'life.repo.reason.lists_unreadable': '无法限定它，因为 apt 尚未下载其软件包列表。请服务器管理员运行 sudo apt-get update，然后重新点击“限定”。', // fb8ff7b0
    'life.repo.reason.write_failed': '无法限定它：无法写入规则文件（{detail}）。未更改任何内容。请点击“限定”重试。', // effab72a
    'life.repo.confineFailed': '无法限定该软件源。未更改任何内容。请重试；如果已知原因，卡片上会说明。', // 13fdcadf
    'life.repo.kept': '从此软件源安装且仍跟随它，因此会继续获得其更新（{count}）：{names}。', // 1d378e86
    'life.repo.keptMore': '{names} 以及另外{more}个', // 7a565d8f
    'life.repo.writtenBy.enable': '启用时已限定，{when}。', // b70f4e85
    'life.repo.writtenBy.panel_upgrade': '由 CelikPanel 在其更新后限定，{when}。', // 87a1495a
    'life.repo.enabledBy': '由 {who} 启用，{when}。', // 32ca305a
    'life.repo.enabledAt': '启用时间：{when}。', // 01f3d4b2
    'life.repo.enabledUnknown': '未记录其启用时间（早于此版本）。', // f5fb4cb3
    'life.repo.key': '签名密钥 {fingerprint}', // 8b191ace
    'life.repo.key.valid': '永不过期', // 712a389c
    'life.repo.key.validUntil': '有效期至 {date}', // 90d814cb
    'life.repo.key.expiring': '其签名密钥将于 {date} 过期。请服务器管理员在此之前点击下方的“获取其当前密钥”：CelikPanel 会获取该软件源目前用于签名的密钥，且仅在它是已固定的密钥时才接受。在续期之前，apt 继续工作。', // 6d92675f
    'life.repo.key.expired': '其签名密钥已于 {date} 过期：apt 不再接受此软件源的更新，因此其软件包不会更新。请服务器管理员点击下方的“获取其当前密钥”。', // 481e8f68
    'life.repo.key.unknown': '无法读取签名密钥的有效期。', // e543a5f8
    'life.repo.lists.fresh': '软件包列表日期：{date}。', // 63ff7c7b
    'life.repo.lists.missing': 'apt 尚无此软件源的软件包列表：在 sudo apt-get update 成功连接它之前，其版本和更新尚不清楚。', // 3beb8283
    'life.repo.lists.expired': '该软件源的软件包列表已过期（{date}）：apt 将其视为过时，不再从中获取更新。请服务器管理员运行 sudo apt-get update；如果错误仍然存在，则说明该软件源本身已过时。', // 3639b329
    'life.repo.aptErrors': 'CelikPanel 上次刷新软件包列表时（{when}），apt 就该软件源报告了以下内容：', // 51c2ae6d
    'life.repo.moving.title': '跟随默认版本的软件包', // 9b7b4ffa
    'life.repo.moving.item': '{package} 跟随发行版的默认版本；目前为 {exact}。', // 7c7c7fc6
    'life.repo.moving.itemNoExact': '{package} 跟随发行版的默认版本。', // 24eabc8f
    'life.repo.moving.confined': '此软件源处于限定状态时，这些软件包保持发行版的版本。如果移除该规则，普通的 apt upgrade 可能会将它们切换到其他版本。', // e9e7efd1
    'life.repo.moving.notConfined': '此软件源未限定，因此普通的 apt upgrade 可能会将这些软件包切换到其他版本。请在上方限定它。', // 0cb0192d
    'life.repo.moving.next': '可选，在服务器上：使用 {command} 保留确切版本并移除随默认版本变动的软件包。CelikPanel 不会移除它。', // d08743bd
    'life.repo.outsideUpdates': '除非将此软件源添加到操作系统的自动更新，否则自动更新不会涵盖它：请参阅“安全 → 安全更新”。', // 3584caf7
    'life.updates.title': '安全更新', // e5d43251
    'life.updates.desc': '版本内的安全修复由操作系统负责：无论有没有 CelikPanel，操作系统自己的自动更新都会安装它们。此卡片只读取操作系统报告的内容，不会启动任何更新。', // 79909498
    'life.updates.checking': '正在询问操作系统及其软件包管理器…最多可能需要一分钟。', // 60d11d6c
    'life.updates.unknown': 'CelikPanel 无法读取操作系统的更新，因此不显示相关信息。这并不表示更新已停用。未更改任何内容。请重试。', // f80871ed
    'life.updates.again': '重新检查', // fb7099ad
    'life.origin.security': '{origin} 的安全更新', // ca469ea8
    'life.origin.release': '{origin} 的小版本更新', // 2426b287
    'life.origin.updates': '{origin} 的稳定版更新', // cb35edb2
    'life.origin.backports': '{origin} 的向后移植（部分程序的较新版本）', // 93b39eae
    'life.origin.proposed': '{origin} 尚未发布的拟议更新', // 49e3635d
    'life.origin.esm': '{origin} Pro（ESM）安全更新', // 70bb6777
    'life.origin.vendor': '{origin} 的更新', // 75890281
    'life.origin.other': '其他来源（请查看确切设置）', // df8d885d
    'life.origin.distro': '您的发行版', // fa9d8bd9
    'life.origin.details': 'apt 报告的确切设置', // e7c92a03
    'life.updates.auto.onPlain': '自动更新已启用：系统每天安装{what}。', // ebc36e41
    'life.updates.reboot.waiting': '服务器正在等待重启以完成更新（例如新内核）。请在您方便时从“服务器 → 维护”重启。', // 15b1ada3
    'life.updates.auto.on': '自动更新已启用（{tool}）。', // 9301f26b
    'life.updates.auto.off.config_off': '自动更新已停用：只有在有人手动运行更新时才会安装安全修复。请使用下方命令启用，然后点击“重新检查”。CelikPanel 绝不会自动停用它。', // 31ca05d5
    'life.updates.auto.off.timer_disabled': '自动更新已设置，但运行它的定时器已停用，因此不会运行。请使用下方命令启用，然后点击“重新检查”。', // aeba8e25
    'life.updates.auto.not_installed': '未安装操作系统的自动更新，因此只能手动安装安全修复。请使用下方命令安装并启用，然后点击“重新检查”。', // 34efc250
    'life.updates.auto.not_applicable': 'Arch 没有仅含安全修复的更新；完整升级可能会更改 PostgreSQL 或 PHP 版本，因此 CelikPanel 绝不会自动运行它：请服务器管理员阅读 archlinux.org/news，然后运行 sudo pacman -Syu。', // 1740da86
    'life.updates.auto.unknown': '无法读取自动更新是否已启用。', // 475fec64
    'life.updates.lastRun.log': '上次运行：{date}。', // 28662a34
    'life.updates.lastRun.timer': '上次由定时器启动：{date}。', // 81ce2da6
    'life.updates.lastRun.pacman': '上次完整系统升级：{date}。', // 51ffc8c0
    'life.updates.lastRun.none': '此服务器上未记录它们上次运行的时间。', // 2712be86
    'life.updates.pending.some': '有{total}项更新正在等待，其中{security}项为安全更新（依据 {date} 的软件包列表）。', // f55217ef
    'life.updates.pending.someNoDate': '有{total}项更新正在等待，其中{security}项为安全更新。', // 536346ba
    'life.updates.pending.none': '没有等待的更新（依据 {date} 的软件包列表）。', // 7876ea85
    'life.updates.pending.noneNoDate': '没有等待的更新。', // a189dc37
    'life.updates.pending.securityNames': '等待的安全更新：{names}。', // c5ea544f
    'life.updates.pending.busy': '正在运行另一项软件包操作，因此未统计等待的更新。请在其完成后重新检查。', // 9390a83d
    'life.updates.pending.unknown': '无法统计等待的更新。', // f9351f10
    'life.updates.pending.checkupdatesMissing': '无法统计等待的更新：缺少 checkupdates。安装命令：sudo pacman -Syu --needed pacman-contrib fakeroot arch-audit', // 038183b0
    'life.updates.pending.checkupdatesFailed': '无法统计等待的更新：checkupdates 无法连接镜像站；这并不表示没有等待的更新。', // 249a3a09
    'life.updates.pending.someSecurityUnknown': '有{total}项更新正在等待（{date}）；其中哪些修复了漏洞尚不清楚（没有 arch-audit）。', // 748311c9
    'life.updates.vendor.covered': '{name}：自动更新也会安装其修复。', // adcc396d
    'life.updates.vendor.uncovered': '{name}：有{count}个已安装的软件包来自它，而自动更新不会安装其修复{names}。', // 2d416616
    'life.updates.vendor.uncoveredNone': '{name}：自动更新不会安装其修复。', // 9d896b54
    'life.updates.vendor.notConfined': '只有已限定到其组件的软件源才能添加到自动更新：请先在 {name} 的卡片上限定它。', // 81ce60d8
    'life.updates.dropIn.offer': '添加到自动更新…', // 5e469a22
    'life.updates.dropIn.present': 'CelikPanel 的文件 {path} 将以下软件源添加到自动更新：{origins}。删除该文件即可撤销。', // 3a9f237f
    'life.updates.dropIn.edited': '{path} 在服务器上被更改过；CelikPanel 保持其原样。', // b81b0eec
    'life.updates.dropIn.dialogTitle': '将已限定的软件源添加到自动更新？', // d9821548
    'life.updates.dropIn.dialogBody': 'CelikPanel 只写入这一个新文件，不更改其他任何内容；您自己的配置保持原样。此后，操作系统的自动更新也会安装这些软件源的修复。删除该文件即可撤销。不会重启任何服务。', // 0ccf2235
    'life.updates.dropIn.confirm': '写入文件', // 531193a7
    'life.updates.dropIn.writing': '正在写入…', // e52fe93b
    'life.updates.dropIn.done': '已写入。apt 已读取它：自动更新现在包含 {origins}。', // 43a78e53
    'life.updates.dropIn.notEffective': '文件已写入，但 apt 尚未在其配置中显示它。请重新检查；如果情况持续，请服务器管理员运行 apt-config dump 并查找 Origins-Pattern。', // e2ee459c
    'life.updates.dropIn.failed': '文件未写入：{reason}', // e3aa52d1
    'life.updates.outside.title': '不由操作系统更新', // 65d18d51
    'life.updates.outside.desc': '这些由 CelikPanel 自行安装，因此操作系统绝不会更新它们；它们的更新在各自的页面上提供，绝不会自动应用。', // b903d660
    'life.updates.outside.roundcube': '网页邮箱（Roundcube）{versions}', // 2550a537
    'life.updates.outside.node': 'Node.js {versions}', // 760a1560
    'life.updates.needrestart': '在此服务器上，needrestart 会在更新后自动重启服务。这是操作系统的行为，不是 CelikPanel 的行为。', // 201ccf1c
    'life.webmail.title': '网页邮箱更新', // 06179e1f
    'life.webmail.desc': 'CelikPanel 从 Roundcube 自己的发布版本安装了它，因此操作系统绝不会更新它。其更新在此提供，只有在您确认后才会应用。', // 7829959d
    'life.webmail.checking': '正在读取 Roundcube 的发布版本…', // adf0c41b
    'life.webmail.unknown': '无法读取是否有较新的 Roundcube。未更改任何内容。请重试。', // e9776b3a
    'life.webmail.current': '已安装：Roundcube {version}，{line} 系列的最新版本。', // 26cfbc8b
    'life.webmail.available': '{line} 系列中有 Roundcube {latest} 可用；此服务器运行 {version}。同一系列的版本包含安全修复。', // 931eaf8f
    'life.webmail.otherLine': '有更新的系列（{overall}）；CelikPanel 尚不提供切换到其他系列的功能。', // 143c88bb
    'life.webmail.checkedAt': '版本列表读取时间：{date}。', // 88a2fa7f
    'life.webmail.checkError': '无法读取 Roundcube 的版本列表（{reason}），因此是否有较新版本尚不清楚。', // 3892003c
    'life.webmail.update': '更新到 {latest}…', // c00af3f3
    'life.webmail.dialogTitle': '将网页邮箱更新到 Roundcube {latest}？', // d2a35c24
    'life.webmail.dialogBody': 'CelikPanel 会下载 Roundcube {latest}，用 Roundcube 的签名密钥检查其签名，保留您的配置、插件和网页邮箱数据库，运行 Roundcube 自己的数据库更新，然后一步将新文件放置到位。在此之前，会归档当前的网页邮箱，包括数据库。网页邮箱会有几秒钟无法使用；不会重启任何服务。如果之后网页邮箱没有响应，会将之前的文件完全按原样放回。', // 652fa7a7
    'life.webmail.confirm': '更新', // c1c1009d
    'life.webmail.updating': '正在更新网页邮箱…可能需要几分钟。在此期间无需任何操作：更新在服务器上运行，您可以离开此页面；返回时，此行会显示结果。', // 67661db1
    'life.webmail.phaseScanning': '网页邮箱在新版本上有响应；正在刷新组件列表。', // 6041020d
    'life.webmail.dialogLeave': '更新在服务器上运行。您可以关闭此窗口或页面；返回时，Roundcube 所在的行会显示结果。', // 17685ac7
    'life.webmail.lostSight': '面板有一段时间没有响应，因此此页面已停止跟踪更新。更新本身仍在服务器上继续。下一步：一分钟后重新加载此页面以读取其结果。', // 9e303ed3
    'life.webmail.answerLost': '未收到面板的答复，因此更新是否已启动尚不清楚。不会自动重新发送。下一步：重新加载此页面；如果该行仍提供更新且未显示结果，请重新点击“更新”。', // 190ec3a3
    'life.webmail.noRequestID': '此浏览器无法生成更新的标识符；请重新加载页面并重试', // 4f340ae9
    'life.webmail.busy': '正在运行另一项 CelikPanel 操作，因此未启动更新。目前无需任何操作：该操作完成后，请重新点击“更新”。', // 4d4ea924
    'life.webmail.doneNoBackup': '网页邮箱运行 Roundcube {to}，并有响应。', // fe57f5f5
    'life.webmail.rolledBackDown': '更新到 {to} 未成功，因此已将之前的 {from} 文件完全按原样放回，但网页邮箱在这些文件上也没有响应。由谁处理：服务器管理员。下一步：打开 Roundcube 的“管理”页面并使用“修复”，然后检查网页邮箱。原因：{reason}', // c7435d18
    'life.webmail.rollbackFailed': '更新到 {to} 未成功，也无法放回之前的 {from} 文件。网页邮箱可能没有响应。由谁处理：服务器管理员，在服务器上。下一步：根据此处指出的位置和备份恢复文件，然后重新点击“更新”。原因：{reason}', // 5f5fd7a4
    'life.webmail.interrupted': '更新被中断（面板重启，或无法在其 Agent 上记录更新的结束），因此 Roundcube 未更新；它仍运行 {from}。没有自动重试。下一步：重新点击“更新”。', // d5da0855
    'life.webmail.outcomeUnknown': '网页邮箱是否已更新到 {to} 尚不清楚：未收到服务器 Agent 的结果。不会自动重试。下一步：一分钟后重新加载此页面；显示的版本即为已安装的版本。如果仍不是 {to}，请重新点击“更新”。{reason}', // 11187dcd
    'life.webmail.ownerEdited': '网页邮箱未更新，也未更改任何内容：其 Web 服务器配置在 CelikPanel 之外被更改，因此 CelikPanel 不会改动它。由谁处理：您或服务器管理员，在服务器上。下一步：保留您文件的副本（sudo cp /etc/nginx/conf.d/celikpanel-webmail.conf /root/），移除该文件（sudo rm /etc/nginx/conf.d/celikpanel-webmail.conf），然后重新点击“更新”：CelikPanel 会先写入自己的文件，用 nginx 检查并重新加载，然后进行更新。之后请将您自己的内容放回 /etc/nginx/conf.d 中的另一个文件。{reason}', // 54e6a9e8
    'life.webmail.notChanged': '网页邮箱未更新，也未更改任何内容：{reason} 下一步：解决原因后，重新点击“更新”。', // 0e9b9f37
    'life.webmail.open': '打开网页邮箱', // 18746b83
    'life.webmail.openHint': '网页邮箱的地址为 {url}。邮箱用户在那里使用邮箱地址和密码登录；他们不需要面板账户。', // 4e590a7e
    'life.webmail.done': '网页邮箱已从 {from} 更新到 {to}，并有响应。之前的版本已归档到 {backup}。', // 63460635
    'life.webmail.rolledBack': '更新到 {to} 未成功，因此已将之前的 {from} 文件完全按原样放回，网页邮箱照常工作。目前无需任何操作。下一步：重新点击“更新”；如果以相同方式失败，原因中会说明应先解决什么。原因：{reason}', // 7ce776e4
    'life.webmail.failed': '网页邮箱未更新：{reason}', // 0bdb095d
    'life.webmail.notInstalled': '网页邮箱（Roundcube）未安装。', // 7256afc9
    'life.webmail.rowAvailable': '有可用更新：{latest}', // 681bc7fa
    'life.restarts.title': '服务重启与服务器重启', // cbd69775
    'life.restarts.desc': '已修补的库只有在使用它的服务重启后才会生效，新内核只有在服务器重启后才会生效。CelikPanel 显示正在等待的内容；由您选择时间。不会自动重启任何内容。', // aa50b67a
    'life.restarts.checking': '正在读取哪些服务仍在运行已被替换的代码…', // 158832b9
    'life.restarts.unknown': '无法读取哪些服务正在等待重启。这并不表示没有。未更改任何内容。请重试。', // 3dd0747e
    'life.restarts.again': '重新检查', // fb7099ad
    'life.restarts.reboot.required': '服务器正在等待重启：更新替换了内核或核心库{packages}。重启会使所有网站、邮件和面板中断约一分钟；它们会自动恢复。请服务器管理员在空闲时段使用 sudo systemctl reboot 重启。', // e3728c04
    'life.restarts.reboot.packages': ' ({packages})', // 41aa291a
    'life.restarts.reboot.kernel': '正在运行的内核为 {running}；已安装的内核为 {expected}。', // 0a07f89b
    'life.restarts.reboot.none': '服务器无需重启。', // 92f107ac
    'life.restarts.reboot.unknown': '无法读取服务器是否正在等待重启。', // 12379be5
    'life.restarts.none.needrestart': '没有服务在运行已被替换的代码（已使用操作系统的 needrestart 检查）。', // 97b3a6c7
    'life.restarts.none.maps': '没有服务在运行已被替换的代码（已在进程自己的内存映射中检查）。', // 84e03de4
    'life.restarts.some': '以下服务仍在运行已被更新替换的代码；重启后会使用已修复的版本：', // d0922af0
    'life.restarts.truncated': '无法读取所有进程；列表可能不完整。', // ab4ab394
    'life.restarts.interruption.web': '重启它会使网站中断约一秒钟；会先答复正在处理的请求。', // 13158bf5
    'life.restarts.interruption.php': '重启它会使使用它的 PHP 网站中断约一秒钟。', // 77510fc7
    'life.restarts.interruption.database': '重启它会关闭所有数据库连接；应用会重新连接，正在处理的请求可能失败。', // 8b58a967
    'life.restarts.interruption.mail': '重启它会断开进行中的邮件连接；邮件程序会重新连接，等待中的邮件会在之后投递。', // 4b06e1de
    'life.restarts.interruption.dns': '重启它会使 DNS 查询在一秒钟内得不到应答；解析器会再次查询。', // 5165d68a
    'life.restarts.interruption.panel': '重启它会重新加载 CelikPanel；此页面会自动重新连接。', // 80b5fdb8
    'life.restarts.interruption.ssh': '重启它会保留已打开的 SSH 会话；新的登录需稍等片刻。', // 1072191c
    'life.restarts.interruption.other': '重启它会使其提供的服务短暂中断。', // 780e014c
    'life.restarts.restart': '重启…', // 2c58de95
    'life.restarts.command': '在服务器上重启它：{command}', // 3f2860d2
    'life.restarts.confirmTitle': '重启 {unit}？', // 64fdcba6
    'life.restarts.confirm': '重启', // 6b983a81
    'life.restarts.restarting': '正在重启 {unit}…', // 4ca00991
    'life.restarts.done': '{unit} 已重启。', // 8cc7679b
    'life.restarts.failed': '无法重启 {unit}：{reason}', // c8bb910e
    'life.restarts.resultUnknown': '未收到答复，因此 {unit} 是否已重启尚不清楚；正在重新读取列表。', // b4bb9052
    'life.restarts.needrestartAuto': '在此服务器上，needrestart 会在更新后自动重启服务。这是操作系统的行为，不是 CelikPanel 的行为。', // 201ccf1c
    'life.restarts.libraries': '已被替换：{libraries}', // 8345eaeb
    'life.support.badge.supported': '修复支持至 {until}', // 3d6ea6f4
    'life.support.badge.ends_soon': '修复支持将于 {until} 结束', // b47e386e
    'life.support.badge.unsupported': '无安全修复', // 275524cd
    'life.support.badge.unknown': '支持情况尚不清楚', // c83932a9
    'life.support.fromDistribution': '发行版', // e98a0cbe
    'life.support.fromUpstream': '其开发者', // 28cf3dd2
    'life.support.line.supported': '{name} {version} 由{from}提供安全修复，直至 {until}。', // 5cc9d9bb
    'life.support.line.ends_soon': '{name} {version} 由{from}提供安全修复，仅至 {until}。请计划切换到更新的版本；不会自动切换任何内容。', // 407af82b
    'life.support.line.unsupported': '{name} {version} 不再获得{from}的安全修复（自 {until} 起）。在其上运行的内容继续运行；何时切换由所有者决定。', // b04df092
    'life.support.line.unknown': '{name} {version} 是否仍获得安全修复尚不清楚。', // 0609f611
    'life.support.confirm.install': '{name} {version} 不再获得安全修复（自 {until} 起）。是否仍要安装，供暂时无法切换的网站使用？', // ceeeee6c
    'life.support.confirm.choose': '{name} {version} 不再获得安全修复（自 {until} 起）。是否仍要选择它？在再次更改之前，网站会继续使用它运行。', // 8e662040
    'life.audit.key.component': '组件', // 6985ca1f
    'life.audit.key.package': '软件包', // bc4a7118
    'life.audit.key.version': '版本', // 5ca4f385
    'life.audit.key.from': '从', // 75857a45
    'life.audit.key.to': '到', // 663ea1bf
    'life.audit.key.site': '网站', // fbae041b
    'life.audit.key.lineage': 'certbot 证书系列', // 0135ec30
    'life.audit.key.file': '文件', // 3b9c358f
    'life.audit.key.support': '安全支持', // 383b7a70
    'life.audit.key.support_until': '修复支持至', // f5270b24
    'life.audit.key.confirmed_unsupported': '确认了没有安全修复的版本', // 0efc6fa1
    'life.audit.key.confirmed_installs': '已确认的软件包', // 92ecaafc
    'life.audit.key.php_version': 'PHP 版本', // b6637025
    'life.audit.key.tools': '工具', // f9d35d43
    'life.audit.key.tool': '工具', // 7c9bbe5e
    'life.audit.key.moved_tools': '先切换的工具', // ab004e3f
    'life.audit.key.moved_to': '切换到', // 4735cc50
    'life.audit.key.removed_packages': '已移除的软件包', // 4733198f
    'life.audit.key.removed_with_confirmation': '经您确认一并移除', // 9b720c81
    'life.audit.key.backup': '备份', // 54d00d86
    'life.audit.key.rolled_back': '已恢复原状', // 840a4599
    'life.audit.key.origins': '来源', // 70110e84
    'life.audit.key.rights': '权限', // 8c659fe8
    'life.audit.key.rights_added': '添加的权限', // 9ac30e05
    'life.audit.key.rights_removed': '移除的权限', // f5cd2268
    'life.audit.key.limits_to': '限制', // 8a46fd6f
    'life.audit.key.ceilings': '网站设置的最高值', // 5d046d84
    'life.audit.key.repository': '软件源', // e2885f2b
    'life.audit.key.state': '状态', // 4ba69735
    'life.audit.key.kept_total': '继续跟随它的软件包', // c37f698f
    'life.audit.key.installed_version': '已安装的版本', // b3bb8c24
    'life.audit.key.app_user': '运行身份', // 564ccf6b
    'life.app.site': '该应用以网站自己的用户（{user}）运行：它无法读取其他网站的文件。', // bcc5b2e6
    'life.app.web': '该应用以共用的 Web 用户（{user}）运行，与此版本之前创建的应用一样。以同一用户运行的其他应用可能读取其文件。不会自动切换任何内容。', // 566c2dbb
    'life.app.move': '以网站自己的用户运行（{user}）…', // 608ec25d
    'life.app.dialogTitle': '以 {user} 的身份运行该应用？', // a18c42b5
    'life.app.dialogBody': 'CelikPanel 会将应用文件夹中归 {web} 所有的文件交给 {user}，重写应用的单元文件以便以 {user} 的身份运行，并将其重启：应用会有几秒钟无法使用。之后它必须在其端口上响应。如果没有响应，会将单元文件和这些文件恢复原状，应用重新以 {web} 的身份运行。', // 32b2b31b
    'life.app.confirm': '切换并重启', // 67cc6856
    'life.app.moving': '正在切换应用并检查它是否响应…最多需要半分钟。', // 922c24ca
    'life.app.moved': '该应用现在以 {user} 的身份运行，并有响应。', // 89eacb89
    'life.app.rolledBack': '未成功，因此已恢复原状，应用重新以共用的 Web 用户运行。请服务器管理员在审计日志中查找原因，然后重试。', // 9188760a
    'life.app.failed': '应用未切换。请服务器管理员在审计日志中查找原因并检查网站，然后重试。', // 83c365c7
    'life.app.unknown': '未收到答复，因此应用是否已切换尚不清楚；正在重新读取。', // aa2454b0
    'life.isolation.tools': '由 CelikPanel 完成切换后，网页邮箱、phpMyAdmin 和 phpPgAdmin 各自以自己的账户和 PHP-FPM 池运行；未切换的工具以 Web 服务器的用户共用一个 PHP-FPM 池。每个网站以自己的用户运行，与它们分开。', // ca9fe6e7
    'life.isolation.mail': '所有邮箱都存储在同一个系统用户（vmail）下；各邮件域名由邮件服务器自己的账户分隔，而不是由不同的系统用户分隔。', // bafc5e71
    'life.node.newer': '同一系列有更新的补丁版本：Node.js {newest}（已安装：{installed}）。操作系统绝不会更新由 CelikPanel 安装的 Node.js。', // 2da5e951
    'life.node.install': '安装 {newest}…', // 704ca475
    'life.node.installTitle': '安装 Node.js {newest}？', // 33d42516
    'life.node.installBody': 'CelikPanel 会从官方发布下载 Node.js {newest}，根据已发布的校验和进行核对，并将其与 {installed} 并存安装。其他内容不变：每个网站在切换之前都保持使用 {installed}。', // b20ad180
    'life.node.installConfirm': '安装', // 569ca49f
    'life.node.sitesOn': '仍在使用 {installed}：', // d28bcc1c
    'life.node.installFirst': '请先安装 {newest}，然后切换这些网站。', // eddde054
    'life.node.move': '切换到 {newest}…', // 78c2faf1
    'life.node.moveTitle': '将 {site} 切换到 Node.js {newest}？', // 040ed183
    'life.node.moveBody': '{site} 的应用会在 Node.js {newest} 上重启：会有几秒钟无法使用。之后它必须在其端口上响应；如果没有响应，会恢复到 {installed} 并重新启动。', // 6d1128de
    'life.node.moveConfirm': '切换并重启', // 67cc6856
    'life.node.moved': '{site} 现在运行于 Node.js {version}，并有响应。', // f237468c
    'life.node.moveFailed': '{site} 未切换：{reason}', // a134cb6d
    'life.node.unknown': '未收到答复，因此结果尚不清楚；正在重新读取列表。', // 842788d5
    'life.repo.state.removed_by_owner': 'CelikPanel 曾限定此软件源，之后其规则文件 {path} 在服务器上被删除。CelikPanel 不会自动重新写入它；仅在您想恢复该规则时才在此处重新限定。', // 498f3ae9
    'life.repo.confineAgain': '重新限定…', // 6b147a81
    'life.repo.confineAsk': '限定…', // 3e1f4cbd
    'life.repo.writtenBy.owner': '从此卡片限定，{when}。', // 32fc521d
    'life.repo.reason.plan_changed': '未限定：规则将更改的内容在显示之后发生了变化。未写入任何内容。请重新打开“限定”以读取当前方案。', // 01d052df
    'life.repo.plan.title': '限定 {name}？', // df3ef3f2
    'life.repo.plan.checking': '正在读取限定后将更改的内容…', // 05548978
    'life.repo.plan.failed': '无法读取限定后将更改的内容，因此目前无法确认。未更改任何内容。请重试。', // fb37c637
    'life.repo.plan.what': '限定会写入一个 apt 规则文件：此后该软件源只为 {component} 提供发行版未附带的内容，已从中安装的软件包继续跟随它。现在不会安装、移除或更改任何软件包；差异会在下一次 apt upgrade 时体现。', // 5b3be6d4
    'life.repo.plan.same': '目前无论有没有该规则，apt upgrade 的结果都相同（有{count}项更新正在等待）。', // 4d48b6e5
    'life.repo.plan.changesTitle': 'apt upgrade 的不同之处：', // 609da43f
    'life.repo.plan.change.noLongerReplaced': '{package}：保持 {from}；如果没有该规则，apt upgrade 会将其替换为此软件源的 {before}。', // fefc0148
    'life.repo.plan.change.distroInstead': '{package}：使用发行版的 {after}，而不是此软件源的 {before}。', // f7f149d8
    'life.repo.plan.change.newlyUpgraded': '{package}：有该规则时升级到 {after}。', // 1deb6bbd
    'life.repo.plan.change.held': '{package}：保持 {from}，而不是 {before}。', // 36c17223
    'life.repo.plan.change.other': '{package}：没有该规则时为 {before}，有该规则时为 {after}。', // 8c88e228
    'life.repo.plan.still': '此软件源自己的软件包仍会获得其更新：{names}。', // 36d4c924
    'life.repo.plan.kept': '从此软件源安装并继续跟随它（{count}）：{names}。', // e1855e4a
    'life.repo.plan.file': '文件 {path} 的确切内容：', // 099d414c
    'life.repo.plan.undo': '要撤销，请在服务器上删除 {path}；之后 CelikPanel 会在此处说明，且不会自动重新写入。', // fb5b4c9a
    'life.repo.plan.confirm': '写入此规则', // 902c7c61
    'life.repo.plan.changed': '规则将更改的内容在显示之后发生了变化，因此未写入任何内容。已重新读取方案；请检查后重新确认。', // 4e5d3b51
    'life.repo.plan.unknown': '未收到答复，因此规则是否已写入尚不清楚；卡片正在重新读取。', // edb880d1
    'limits.php.title': 'PHP 限制', // 3b378940
    'limits.php.intro': '此网站上的应用不能自行提高这些限制；请在此更改。', // b180b494
    'limits.php.checking': '正在读取 PHP 设置…', // d1f774ee
    'limits.php.unknown': '无法从服务器读取 PHP 设置。', // f2822005
    'limits.php.field.memory': '每个请求的内存', // ac6dd041
    'limits.php.field.time': '最长运行时间', // 89d861df
    'limits.php.field.upload': '最大上传大小', // 47e44358
    'limits.php.field.input_vars': '输入字段数', // 7caa2025
    'limits.php.field.processes': '同时运行的 PHP 进程数', // 15295caf
    'limits.php.hint.upload': '同时设置 PHP 的文件和表单大小以及 Web 服务器的请求大小。', // c290da0c
    'limits.php.hint.time': 'Web 服务器会等待此时间再加10秒，然后才放弃。', // 1bd76578
    'limits.unit.mb': '{n} MB', // 47bee220
    'limits.unit.s': '{n} s', // 8e6df4a0
    'limits.unit.count': '{n}', // 51e8f92f
    'limits.unit.min': '{n}分钟', // 913185ba
    'limits.php.defaultOption': '默认（{value}）', // a9d65711
    'limits.php.defaultMark': '（默认）', // 1fc1ffe6
    'limits.php.custom': '自定义…', // c4e69d54
    'limits.php.customLabel': '自定义值', // aa2ff6fe
    'limits.php.reset': '恢复默认值', // bc5b45ae
    'limits.php.limitBy': '限制 {limit}（{who}）', // 8fd6bbba
    'limits.php.noLimit': '最多 {max}', // 908a358f
    'limits.php.fixed': '由服务器管理员为所有网站设置。', // 460addde
    'limits.php.processesHint': '此网站同时最多可使用 {n} × {memory} = {total} 内存。', // dfdaa259
    'limits.php.free.title': '其他 PHP 设置', // d95dd638
    'limits.php.free.display_errors': '显示错误', // 88b22b29
    'limits.php.free.error_level': '错误级别', // 3beb0986
    'limits.php.free.timezone': '时区', // b9fe1464
    'limits.php.free.short_open_tag': '短开始标签', // e533d88f
    'limits.php.opt.server': '服务器值（{value}）', // 7748f67e
    'limits.php.opt.serverUnset': '服务器值', // 7c3546e8
    'limits.php.opt.on': '已启用', // 13001175
    'limits.php.opt.off': '已停用', // ca7981b4
    'limits.php.level.all': '所有错误和提示', // c270d240
    'limits.php.level.production': '错误和警告（推荐）', // 8a94abc5
    'limits.php.level.errors': '仅错误', // 30767c16
    'limits.php.timezonePlaceholder': '服务器值，或例如 Europe/Istanbul', // 3abb4b70
    'limits.php.effective.title': 'PHP 当前使用的值', // 46d59a7b
    'limits.php.effective.intro': 'PHP 对这些设置实际使用的值，以及每个值的来源。', // f7cee75c
    'limits.php.source.site': '此网站', // fb625242
    'limits.php.source.server': '服务器', // b3eacd33
    'limits.php.source.plan': '套餐限制', // 026e2f36
    'limits.php.source.nginx_file': 'Web 服务器文件', // a9d1e5bd
    'limits.php.serverAbove': '服务器自己的值（{server}）高于服务器限制；未作选择的网站会使用该值，而网站可选择的值以限制为上限。', // b752705e
    'limits.php.ownerFile': 'Web 服务器的此项限制在 {file} 中设置，该文件在服务器上被手动更改过；CelikPanel 保持该文件原样，Web 服务器使用其中的值。', // 33fd1153
    'limits.php.save': '保存 PHP 设置', // 1a1e735e
    'limits.php.fixValues': '请更正超出限制的值，然后保存。', // 22b4794f
    'limits.php.saved': '{name} 的 PHP 设置已保存。', // 85e6c683
    'limits.php.saveFailed': '无法保存 PHP 设置。', // c57f0349
    'limits.php.closed': '此订阅不包含更改 PHP 设置；此处按现状显示。请联系{who}添加“网站的 PHP 设置”。', // ea28fd3e
    'limits.who.server': '服务器管理员', // 05999575
    'limits.who.reseller': '您的服务商', // 11aefcc5
    'limits.who.resellerNamed': '您的服务商 {name}', // 3952437c
    'limits.who.plan': '您的套餐', // c92b52fd
    'limits.who.planNamed': '套餐“{name}”', // 0a5545bb
    'limits.who.subscription': '此订阅自己的限制', // 2127d993
    'limits.php.keptNginx': 'PHP 的值已保存。此网站的 Web 服务器设置文件在服务器上被手动更改过，因此保持其原样；其中的值仍然有效。', // 8257fe22
    'limits.php.aboveLimit': '最多 {limit}。', // 362b6049
    'limits.php.belowMin': '至少 {min}。', // 58ad7f92
    'limits.php.poolAdmin': '进程管理器（管理员）', // 1d4b8c2c
    'limits.step.title': '正在保存 {name} 的 PHP 设置', // 5d767b19
    'limits.step.check': '正在根据限制检查各值', // b9c640b4
    'limits.step.pool': '正在写入 PHP 文件并使用 PHP-FPM 检查', // a975be86
    'limits.step.web_server': '正在写入 Web 服务器文件并使用 nginx 检查', // d9acb4a5
    'limits.step.poolPlain': '正在写入 PHP 文件并检查', // 785c06f2
    'limits.step.web_serverPlain': '正在写入 Web 服务器文件并检查', // ba5fd674
    'limits.plan.title': '网站设置的限制', // 6511d9c7
    'limits.plan.hint': '留空表示“以{level}为上限”。每个网站在这些限制内选择自己的值；降低限制时，会先显示哪些网站的用量更高。', // 686933fc
    'limits.plan.levelServer': '服务器的限制', // 7b4bd7cb
    'limits.plan.levelReseller': '您自己的限制', // 7c7ce968
    'limits.plan.upTo': '留空：最多 {value}', // 0217197f
    'limits.plan.atLeast': '留空：至少 {value}', // bbb6bdf8
    'limits.plan.none': '无限制', // b53557b2
    'limits.key.php.memory_limit_mb': '每个请求的 PHP 内存（MB）', // 476ebb20
    'limits.key.php.max_execution_time_s': 'PHP 运行时间（秒）', // 11343bbe
    'limits.key.php.upload_max_mb': '最大上传大小（MB）', // a05d0555
    'limits.key.php.max_input_vars': 'PHP 输入字段数', // 79856129
    'limits.key.php.max_children': '同时运行的 PHP 进程数', // 15295caf
    'limits.key.db.max_user_connections': '每个数据库用户的连接数', // 4fea6d98
    'limits.key.cron.max_jobs': '计划任务', // 21c4a0a3
    'limits.key.cron.min_interval_minutes': '任务两次运行之间的分钟数（至少）', // cb5055a1
    'limits.key.mail.mailbox_size_mb': '最大邮箱大小（MB）', // 4c1059e3
    'limits.key.mail.outgoing.mailbox': '每个邮箱的外发邮件（每小时收件人数）', // 213161e2
    'limits.key.mail.outgoing.domain': '每个域名的外发邮件（每小时收件人数）', // 12a75ba9
    'limits.key.mail.outgoing.subscription': '每个托管账户的外发邮件（每小时收件人数）', // c92a804a
    'limits.plan.overuse.title': '超出限制时', // 5af4d23c
    'limits.plan.overuse.close': '关闭：流量超限会关闭网站直至下月1日；磁盘空间超限7天会暂停', // f824ce97
    'limits.plan.overuse.notify': '仅通知：不会关闭或暂停任何内容（为保护服务器，磁盘空间已满时仍会停止上传）', // 97cfa9f1
    'limits.plan.notifyDisk': '通知阈值（磁盘空间，%）', // 4c3c9c0d
    'limits.plan.notifyTraffic': '通知阈值（流量，%）', // 86b6cfaf
    'limits.plan.notifyRange': '50 到 95 之间。', // 246d59ba
    'limits.plan.outside': '“{name}”超出其限制。请更正后保存。', // a309af80
    'limits.plan.overselling.title': '分配超过总配额', // 5b5de573
    'limits.plan.overselling.allowed': '允许：客户的限制相加可以超过总配额；其实际用量受总配额限制（默认）', // f8baf874
    'limits.plan.overselling.not_allowed': '不允许：只能分配总配额中剩余的部分', // af7bf7e7
    'limits.plan.copy': '复制', // e21f935f
    'limits.plan.copyName': '{name}（副本）', // 83ad538b
    'limits.preview.lowered': '已降低的限制：{keys}。', // 90fdac3b
    'limits.preview.sitesAbove': '有{n}个网站的用量高于新限制。它们会继续运行，并采用新限制：', // d9da040e
    'limits.preview.sitesUnread': '目前无法读取各网站自己的值，因此哪些网站的用量更高尚不清楚。仅在您可以接受时保存。', // 1557f4d5
    'limits.checking': '正在读取限制…', // 584b22c6
    'limits.unread': '无法读取限制。', // 73b74c47
    'limits.server.title': '网站设置的限制', // 6511d9c7
    'limits.server.intro': '服务器对所有代理商、套餐和网站的上限。套餐和代理商只能进一步收紧；降低的限制会在网站下一次更改时生效。', // 57bdcabd
    'limits.server.ceiling': '服务器限制', // a5c8966f
    'limits.server.none': '无限制', // f7fcff0d
    'limits.server.editable': '客户可以更改', // 6037c980
    'limits.server.failed': '无法保存该限制。', // d0b31d20
    'limits.password.title': '最低密码强度', // 469f35a6
    'limits.password.intro': '在设置或更改密码时适用，绝不影响现有密码。只能使所有者的规则更严格。', // 34e181d1
    'limits.password.owner': '所有者的规则：6个字符或该字段的最小长度，包含大写和小写字母以及一个特殊字符', // a6698e5f
    'limits.password.strong': '强：还需至少10个字符和一个数字', // fa9ac4d2
    'limits.password.very_strong': '非常强：还需至少14个字符和一个数字', // 89543498
    'limits.password.saved': '密码强度已保存。', // 825b3483
    'limits.password.failed': '无法保存密码强度。', // 705a8307
    'dashboard.audit.action.rights.offer_permission': '更改了权限 {target} 的提供状态', // 64cfbd74
    'dashboard.audit.action.offering.stale_entries_moved': '将“已提供”选项卡无法更改的项目移到各自的提供项中，状态为已撤回（{target}）', // 5d27520e
    'dashboard.audit.action.settings.limit': '更改了服务器限制 {target}', // e11dce3d
    'dashboard.audit.action.settings.password_level': '将密码强度设置为 {target}', // e59a09da
    'dashboard.audit.action.site.php_settings.refused': '尝试更改 {target} 的 PHP 设置；Web 服务器拒绝，已恢复之前的值', // 2f14809d
    'dashboard.audit.action.site.php_settings': '更改了 {target} 的 PHP 设置', // 551c1b06
    'limits.notice.title': '降低的限制使某个网站的 PHP 设置随之降低', // a82913ab
    'limits.notice.line': '{domain}：{key} 原为 {value}；新限制为 {limit}（{who}）。网站继续运行，采用 {limit}。', // 293f3ef4
    'limits.notice.todoCustomer': '下一步：如果网站需要更多，请联系{who}提高限制；否则无需任何操作。', // 569e6b7b
    'limits.notice.todoProvider': '下一步：无需任何操作，除非客户需要更多；那时请提高套餐或账户的限制。', // 5dfe56ee
    'limits.php.appWish': '{app} 需要 {wish}；限制为 {limit}（{who}），因此它获得 {limit}。它会继续工作（大文件分段上传）；如需更多，请联系{who}。', // d32e3521
    'limits.php.clamped': '此网站选择了 {value}，高于限制 {limit}（{who}）；PHP 以 {limit} 运行。请保存限制以内的值，或联系{who}提高限制。', // a2bf5096
    'rights.perm.php_settings': '网站的 PHP 设置', // 07e7cd24
    'rights.perm.php_version': '网站的 PHP 版本', // 412ef499
    'rights.perm.nginx_directives': '附加 nginx 指令', // beb3e3da
    'transfer.permission.php_settings': '网站的 PHP 设置', // 07e7cd24
    'transfer.permission.php_version': '网站的 PHP 版本', // 412ef499
    'transfer.permission.nginx_directives': '附加 nginx 指令', // beb3e3da
    'transfer.permission.database_remote': '数据库的远程访问', // 9ff6186d
    'err.SETTING_ABOVE_LIMIT': '未更改任何内容：{value} 超出限制 {limit}。请选择限制以内的值，或请设置该限制的人进行更改。', // c527c493
    'err.SETTING_UNKNOWN': '未更改任何内容：有一个值超出此设置可接受的范围。', // e5fe83a9
    'err.PHP_SETTINGS_UNREAD': '目前无法从服务器读取该网站的 PHP 设置。未更改任何内容。请稍后重试。', // e5251784
    'err.SITE_SETTINGS_NGINX_REFUSED': '未更改任何内容：Web 服务器拒绝了新的设置文件，因此已恢复之前的文件和之前的 PHP 值。', // eaa09ebd
    'err.WEB_SERVER_STOPPED': '未更改任何内容：Web 服务器（nginx）已停止。请服务器管理员在“组件”页面启动它，然后重试。', // 0999fca2
    'err.PHP_VERSION_UNDONE': '未更改任何内容：Web 服务器未采用新配置，因此网站已恢复到之前的 PHP 版本并继续工作。', // 8b1082e4
    'err.POOL_OVERSELLING_NOT_ALLOWED': '未更改任何内容：此代理商只能分配其总配额中剩余的部分，而这些限制超出了它。请选择较小的限制，或请管理员提高总配额。', // c57e07af
    'err.PASSWORD_WEAK.needs_digit': '密码必须包含一个数字（服务器的密码强度要求）。', // 42285626
    'err.SETTING_NOT_CUSTOMER_CHOSEN': '未更改任何内容：客户不为此设置选择值，因此无法固定它；仅其限制适用。', // 13e7e87e
    'limits.server.limitOnly': '仅限制', // 6e397072
    'limits.server.savedAll': '限制已保存：{keys}。', // f0b2fbc6
    'limits.server.partFailed': '未保存：{keys}。原因见各行旁边；其他行已保存。', // 3cd4ba57
    'limits.server.invalid': '{min} 到 {max} 之间。', // 1bdc4fc6
    'limits.server.fixFirst': '在每个已更改的值都处于其范围内之前，无法使用“保存”。', // ed51c11f
    'rights.offered.savedTitle': '提供的内容已保存', // 9c871cc8
    'rights.offered.failedTitle': '并非所有提供的内容都已保存', // 56c98066
    'rights.offered.unknownTitle': '提供的内容是否全部保存尚不清楚', // 8a06bd0c
    'rights.offered.stillHidden': '未更改任何内容：服务器上 {name} 仍处于隐藏状态。请重试；如果仍然隐藏，则是 CelikPanel 的缺陷，请进行报告。', // 5e50c3eb
    'rights.offered.stillOffered': '未更改任何内容：服务器仍在提供 {name}。请重试；如果仍在提供，则是 CelikPanel 的缺陷，请进行报告。', // 9b4b3849
    'rights.offered.inCatalog': '在“目录管理”中提供，那里会先显示其风险摘要。', // 77557b3a
    'rights.offered.openCatalog': '打开目录管理', // 06c282fd
    'rights.offered.withdrawn': '因安全原因已撤回：在安全紧急情况结束之前，无法提供。', // 78905345
    'rights.offered.openComponent': '打开该组件', // 3e67ebbe
    'rights.offered.remoteApiOff': '此服务器上的远程 API 已停用：即使在此处提供，目前也没有任何令牌可用。', // 58279aca
    'rights.offered.turnOn': '在设置中启用', // 818571be
    'rights.resellerLacks': '已勾选，但尚不可用：代理商 {name} 没有该权限。请先将其添加到该代理商的权限中（用户、该代理商、权限）。', // 263dba47
    'rights.resellerLacksList': '已在此账户的权限中，但尚不可用：代理商 {name} 没有{items}。请先将其添加到该代理商的权限中（用户、该代理商、权限）。', // 77265af2
    'rights.notOfferedWithdrawn': '因安全原因已在此服务器上撤回；在紧急情况结束之前，无法授予。', // 6cb0964b
    'mail.health.ptrOf': '反向 DNS（{family}）', // 77bc82ed
    'mail.addr.missing': '地址 {ip} 没有反向名称。它必须是 {host}。', // ebecb3f2
    'mail.addr.wrong_name': '{ip} 的反向名称目前是 {ptr}，而该名称并不指回此地址。它必须是 {host}。', // ea1baac1
    'mail.addr.other_name': '{ip} 的反向名称目前是 {ptr}。这样通常也能被接收，但它应当是邮件服务器自己的名称 {host}。', // ef18deef
    'mail.addr.unknown': '刚才无法查询 {ip} 的 DNS 记录。这并不表示记录缺失；稍后会重新检查。', // 551667ec
    'mail.addr.not_public': '此服务器通过私有地址 {ip} 后面的网络访问互联网，因此无法从这里检查其公共地址的反向名称。请在您的托管服务商处查看：它必须是 {host}。', // ce330a9e
    'mail.addr.no_host_name': '邮件服务器还没有完整的名称，因此无法将 {ip} 的反向名称与其比较。', // c97d7174
    'mail.addr.refused': '在此设置正确之前，Gmail 会拒收从 {ips} 发送的邮件，其他大型邮件服务商也可能拒收。', // 666b4e01
    'mail.addr.provider': '只有向您出租服务器的公司才能更改反向名称。请在其控制面板的反向 DNS（PTR）中设置，或将下方内容发送给他们。', // 4c735424
    'mail.addr.reverseTitle': '需在您的托管服务商处设置', // 99db7eea
    'mail.addr.row.address': '{family} 地址', // 4ba4f840
    'mail.addr.row.reverse': '反向名称', // 0e80c210
    'mail.addr.row.name': '名称', // dcd1d522
    'mail.addr.row.type': '类型', // baaddf70
    'mail.addr.row.value': '值', // 8e37953d
    'mail.addr.row.now': '当前', // fe18013d
    'mail.addr.row.newValue': '新值', // 7ca9b97d
    'mail.addr.recordTitle': 'DNS 记录', // ebda700d
    'mail.addr.host.missing': '在 DNS 中，{name} 不指向此服务器的地址 {ip}：缺少其 {type} 记录。没有该记录，反向名称就不算数，Gmail 会拒收从此地址发送的邮件。', // 542c7c17
    'mail.addr.host.addNext': 'DNS 区域 {zone} 在此服务器上，因此面板可以添加该记录。其他内容不变。', // 0631985c
    'mail.addr.host.zoneNext': '请在此服务器上的 DNS 区域 {zone} 中添加此记录。', // 13fea9bb
    'mail.addr.host.elsewhereNext': '此名称的 DNS 不在此服务器上。请在您管理它的地方添加此记录。', // 34f9a776
    'mail.addr.host.other': '在 DNS 中，{name} 不指向此服务器的地址 {ip}；其现有内容为：{present}。在这种情况下，Gmail 会拒收从 {ip} 发送的邮件。', // 6b548496
    'mail.addr.host.otherNext': '面板不会更改已存在的记录。如果它有误，请用下方的记录替换它。', // ab6bf951
    'mail.addr.host.pending': '{name} 的 {type} 记录已就位。外界可能稍后才能看到，有时需要几个小时。您无需任何操作。', // 6e1f4a96
    'mail.addr.add': '添加 {type} 记录', // a48fba16
    'mail.addr.addTitle': '添加邮件服务器的地址记录', // 7fd3ea84
    'mail.addr.addConfirm': '以下记录将添加到 DNS 区域 {zone}：{record}。不会更改其他记录。', // a4b6fec1
    'mail.addr.added': '记录已添加。外界可能稍后才能看到；检查会自动重新运行。', // efc630ca
    'mail.addr.already': '记录已存在；未更改任何内容。外界可能稍后才能看到。', // f6b5c265
    'mail.addr.spf': '{name} 的 SPF 记录未列出此服务器的地址 {ip}。从该地址发送的邮件可能被视为伪造，并进入垃圾邮件。', // 5746f3fb
    'mail.addr.spfNext': '如果下方的 SPF 卡片有“在 DNS 中更新”按钮，请点击它。否则请在管理此域名 DNS 的地方，用新值替换该记录。一个域名只能有一条 SPF 记录；请勿再添加第二条。', // 124c94ee
    'mail.addr.spfTitle': 'SPF 记录', // f15569b8
    'mail.addr.contact': '此服务器地址 {ips} 的 DNS 设置不正确，因此 Gmail 可能会拒收从该地址发送的邮件。服务器管理员可以解决此问题；您的账户无需任何更改。', // c8eb76e3
    'mail.addr.addedByPanel': 'CelikPanel 已自动添加 {name}（{ip}）的 {type} 记录。', // bb124908
    'mail.addr.recordFirst': '先处理上方的 {type} 记录：{name} 必须指向 {ip}，某些托管服务商才会接受它作为反向名称。之后再设置反向名称。', // 4781e2b5
    'mail.addr.setup.title': '邮件的待办事项：此服务器地址的反向名称', // 029da3ef
    'mail.addr.setup.unknown': '此服务器地址的反向名称尚不清楚', // 66ad35dc
    'mail.addr.setup.rest': '初始设置已完成，不会等待此项；邮件可以使用，但在此之前，大型邮件服务商可能会拒收。', // c7c38c66
    'mail.addr.setup.again': '重新检查', // fb7099ad
    'err.MAIL_HOST_ADDRESS_CHANGED': '未更改任何内容：邮件服务器的名称或 IPv6 地址已与显示的不同。请重新查看检查结果，然后再次点击该按钮。', // c5d4fa31
    'err.MAIL_HOST_ADDRESS_ELSEWHERE': '未更改任何内容：邮件服务器名称的 DNS 不在此服务器上。请在您管理它的地方添加该记录。', // e4248047
    'err.MAIL_HOST_ADDRESS_OTHER': '未更改任何内容：邮件服务器的名称已有另一条地址记录。请打开该 DNS 区域，决定保留哪一条。', // 9c9dcad7
    'dashboard.audit.action.dns.record_add': '添加了一条 DNS 记录', // 4e498f6a
    'mail.webmail.noAddressAdmin': '网页邮箱尚不可用。如果已安装 Roundcube，请在“组件 → 网页邮箱（Roundcube）→ 管理”中为其设置地址；如果未安装，请先在那里安装。', // 4df7c0bb
    'mail.webmail.setAddress': '打开网页邮箱设置', // 5c6a9a23
    'mail.webmail.tenant.not_installed': '此处未安装网页邮箱（Roundcube）。它由您的服务商安装；如有需要，请与其联系。在此期间可以使用邮件应用。', // 812a621b
    'mail.webmail.tenant.no_address': '网页邮箱还没有自己的地址。该地址由您的服务商设置；如有需要，请与其联系。在此期间可以使用邮件应用。', // c0a735e8
    'mail.webmail.tenant.not_answering': '网页邮箱目前没有响应，需由您的服务商检查；如果一直未恢复，请与其联系。在此期间可以使用邮件应用。', // ac848c1a
    'mail.webmail.tenant.other': '它由您的服务商设置；如有需要，请与其联系。在此期间可以使用邮件应用。', // cfcab928
    'dbtools.title': '数据库网页工具', // 218a6269
    'dbtools.hint': '在浏览器中管理数据库。任何已登录的账户都可通过面板打开该工具，它绝不会直接暴露在网络上；您使用数据库自己的用户名和密码登录该工具。', // d200e7c0
    'dbtools.open': '打开 {name}', // f687d181
    'db.teamEngineUnavailable': '目前没有可用于此域名的受支持数据库引擎。', // 294cfda4
    'databases.noServersHint': '数据库由 MariaDB 或 PostgreSQL 提供。请从“组件”安装其中之一，之后它会自动显示在此处。', // 1f5b0391
    'databases.tab.databases': '数据库', // 61d2afe2
    'databases.addDatabase': '添加数据库', // 127750b1
    'databases.col.name': '数据库', // fa7fe671
    'databases.empty.databases': '尚无数据库', // 76ea2e23
    'databases.empty.databasesHint': '在此服务器上创建您的第一个数据库', // 69960f11
    'databases.dbDeleted': '数据库已删除', // 331fdb49
    'databases.deletedNamed': '{name} 已删除。', // ad6f2978
    'databases.keptNote.otherRights': '其用户（{users}）保留在数据库服务器上，因为他们在那里还有在 CelikPanel 之外创建的账户或权限。针对 {name} 本身授予的权限已移除；涵盖多个数据库或整个服务器的权限会保留。', // 302fba54
    'databases.keptNote.unchecked': '其用户（{users}）保留在数据库服务器上，因为 CelikPanel 无法检查他们在那里还拥有什么。针对 {name} 本身授予的权限已移除；涵盖多个数据库或整个服务器的权限会保留。', // 6d602dde
    'databases.keptNote.server': '其用户（{users}）保留在数据库服务器上：CelikPanel 以自己的账户连接该服务器，不会移除那里的用户。', // 849ee7d4
    'databases.keptNote.rightsFrom': '数据库服务器上以下账户中指明 {name} 的权限也已收回；这些账户会保留：{accounts}。', // 571f29a1
    'databases.keptNote.rightsKept': '以下权限也指明了 {name}，但还涉及其他数据库，因此保持原样：{rows}。如果不需要，请在服务器上移除它们。', // d5d6323a
    'databases.keptNote.rightsMayRemain': '该数据库服务器的其他账户上可能仍有指明 {name} 的权限，因为 CelikPanel 在那里使用的账户无法移除它们。请该服务器的管理员移除。', // ca164782
    'databases.scope.admin': '此服务器上的所有数据库', // 6d4fbf3a
    'databases.scope.reseller': '您客户的数据库', // 17487869
    'databases.scope.customer': '您所有域名上的数据库', // f2f68465
    'databases.count.databases': '{n}个数据库', // 582c5344
    'databases.count.databasesOne': '1个数据库', // c9e62a76
    'databases.count.accounts': '{n}个账户', // 4749e51f
    'databases.count.accountsOne': '1个账户', // e10435f6
    'databases.count.customers': '{n}个客户', // 1a125c02
    'databases.count.customersOne': '1个客户', // 8e0c4cd1
    'databases.checking': '正在读取数据库…', // 5bc4e3ed
    'databases.unknown': '无法读取数据库。未更改任何内容。这并不表示没有数据库。', // b9bd396c
    'databases.search': '搜索名称、所有者或域名', // d986c5cc
    'databases.col.owner': '所有者', // 4b1b8aa3
    'databases.col.domain': '域名', // 79fa3361
    'databases.col.kind': '类型', // baaddf70
    'databases.col.size': '大小', // 1af85190
    'databases.col.actions': '操作', // ff8059dc
    'databases.owner.you': '您', // bb0347a4
    'databases.owner.reseller': '代理商：{name}', // 98fe80e3
    'databases.owner.isReseller': '代理商', // f5a46d56
    'databases.unbound': '未关联', // d98ebaa5
    'databases.engine.other': '其他类型', // dc8a852a
    'databases.sizeNotKnown': '目前不清楚大小', // 75298475
    'databases.added': '添加于 {date}', // 5347d045
    'databases.group.unbound': '未关联到域名', // 85aad440
    'databases.noMatch': '没有匹配的数据库。', // b97c9566
    'databases.noMatchHint': '没有名称、所有者或域名中包含“{q}”的数据库。', // 72056fc0
    'databases.clearSearch': '清除搜索', // 3b7ea517
    'databases.open': '打开', // ed077f3d
    'databases.deleteDb': '删除…', // 9ce78fe3
    'databases.noUsers': '此数据库没有用户。', // 1d6478c5
    'databases.staleWhy': '无法重新读取列表；此操作正在等待最新的答复。', // 505d7574
    'databases.empty.admin': '此服务器上还没有数据库。', // a34bce37
    'databases.empty.adminHint': '数据库在其域名页面的“数据库”部分添加。', // 6907be72
    'databases.empty.reseller': '您的客户还没有数据库。', // 51714915
    'databases.empty.customer': '您还没有数据库。', // 5ca52242
    'databases.empty.customerHint': '数据库在其域名页面的“数据库”部分添加；点击“添加数据库”即可前往。', // b7f23028
    'databases.empty.team': '此列表不向团队成员显示数据库。', // 9c50a007
    'databases.empty.teamHint': '授予您的域名的数据库位于各域名页面的“数据库”部分。', // 95f29f71
    'databases.empty.customerClosed': '您的账户未开放添加数据库；您的服务商可以开放。', // 3d0f1d6c
    'databases.noEngine.title': '此服务器上没有数据库服务', // f66654ed
    'databases.noEngine.why': '数据库由 MariaDB 或 PostgreSQL 提供，而两者均未安装。', // c811c492
    'databases.noEngine.next': '请从“组件”安装 MariaDB 或 PostgreSQL。', // 2f863f80
    'databases.noEngine.then': '安装其中之一后，此页面会自动显示内容。', // 0aa98fe0
    'databases.noEngine.tenant': '您的服务商未在此服务器上提供数据库。', // f0318291
    'databases.stopped.title': '{engine} 已安装但未在运行', // 5740735f
    'databases.stopped.why': '网站目前无法连接到其数据库。', // 345ed205
    'databases.stopped.next': '请从“组件”启动 {engine}。', // bb537886
    'databases.stopped.then': '它运行后，此提示会自动消失。', // e71c4d88
    'databases.openComponents': '打开组件', // 6e8e28b3
    'databases.enginesUnknown.title': '刚才无法读取此服务器上有哪些数据库服务正在运行', // 64391616
    'databases.enginesUnknown.why': 'CelikPanel 无法向服务器查询其服务。下方的列表来自面板自身，且是最新的。', // 5d24e86f
    'databases.enginesUnknown.next': '此页面每半分钟自动重新查询一次。', // 2e540944
    'databases.enginesUnknown.then': '如果情况持续，请在“组件”页面检查服务。', // 5acaaa83
    'databases.outsideLink': '数据库的外部连接在“安全”页面设置', // 49678f47
    'databases.resellerNoAccount': '您没有自己的托管账户，因此不会在此以您的名义开放数据库。您的客户在其各自的域名页面开放数据库。', // f078f22b
    'databases.password.title': '{name} 的用户的新密码', // c9b6983f
    'databases.password.which': '哪个用户？', // cc6ef361
    'databases.delete.title': '删除 {name}？', // a4b982a9
    'databases.delete.message': '此操作无法撤销。使用此数据库的网站将停止工作。', // 9b1fed7d
    'databases.delete.lostData': '{name} 中的所有数据表和全部数据', // c3f74533
    'databases.delete.lostDataSized': '{name}（{size}）中的所有数据表和全部数据', // f4f6389c
    'databases.delete.lostUsers': '其用户（{users}）：将从数据库服务器移除', // 2b12798b
    'databases.delete.keptDomain': '域名 {domain} 及其网站', // 278f533b
    'databases.delete.keptShared': '其用户（{users}）：还有其他数据库在使用他们，因此会保留；针对 {name} 本身授予的权限会移除', // f5f9cc07
    'databases.delete.keptAccount': '其用户（{users}）：属于数据库服务器自身或 CelikPanel 的账户，因此会保留', // 52390fed
    'databases.delete.keptServer': '其用户（{users}）：此数据库服务器以其专用账户连接，CelikPanel 不会移除那里的用户，因此会保留', // ece07655
    'databases.delete.keptServerShared': '其用户（{users}）：还有其他数据库在使用他们，且此数据库服务器以其专用账户连接，因此会原样保留在该服务器上', // c3e070ef
    'databases.delete.usersUnknown': '无法读取将移除其哪些用户，因此目前无法删除。列表会自动重新读取；请稍后重试。', // e15f40db
    'databases.delete.keptOthers': '所有者的账户和其他数据库', // cff7dbfd
    'databases.delete.typed': '输入 {name} 以删除', // 00b2c784
    'databases.delete.progress': '正在删除 {name}', // b8e18867
    'databases.pick.title': '用于哪个域名？', // a76d1d5e
    'databases.pick.hint': '数据库在该域名页面的“数据库”部分添加。', // 1f9f4cad
    'databases.pick.checking': '正在读取您的域名…', // 9998d66c
    'databases.pick.unknown': '无法读取您的域名。未更改任何内容。', // c1af45e0
    'databases.pick.none': '您目前没有可以添加数据库的域名。请先添加域名，或请您的服务商在您的套餐中开放数据库。', // fd4d4d80
    'mail.tab.accounts': '账户', // 8a7c8b67
    'mail.tab.settings': '设置', // 74a883a0
    'mail.setup.title': '邮件客户端设置', // 088eff48
    'mail.setup.hint': '使用以下设置，将此邮箱添加到 Thunderbird、Outlook、Apple Mail 或手机。', // 2aff56c9
    'mail.setup.incoming': '收件', // e301820a
    'mail.setup.incomingAlt': '收件（备选）', // 4de6c75a
    'mail.setup.outgoing': '发件', // 3619cf0b
    'mail.setup.server': '服务器', // aef7de28
    'mail.setup.port': '端口', // 72e9a59f
    'mail.setup.security': '安全', // 8f6fb4eb
    'mail.setup.username': '用户名', // e3b89e9d
    'mail.setup.usernameHint': '始终为完整的邮箱地址，例如 {example}', // b46b0c14
    'mail.webmail.title': '网页邮箱', // 622fab29
    'mail.webmail.unavailable': '此服务器上尚无可用的网页邮箱。', // 430fcc89
    'mail.catchAll.title': '全收地址（catch-all）', // c3a66c28
    'mail.catchAll.hint': '将发送到 {domain} 中不存在的邮箱的所有邮件投递到一个地址。', // 3c886945
    'mail.catchAll.destination': '投递到', // cf61d622
    'mail.catchAll.enable': '启用', // 5342e09f
    'mail.catchAll.update': '更新', // c1c1009d
    'mail.catchAll.disable': '停用', // b7e3e4aa
    'mail.catchAll.active': '未匹配的邮件会投递到 {destination}。', // a09e819a
    'mail.catchAllSaved': '全收地址已保存。', // 95198812
    'mail.catchAllRemoved': '全收地址已停用。', // 41b01c23
    'mail.catchAllInvalid': '请输入有效的目标邮箱地址。', // 938f07c5
    'mail.rbl.title': '黑名单（RBL）检查', // 99384701
    'mail.rbl.hint': '检查此服务器的发信 IP 是否在常见的邮件黑名单中，这是外发邮件被拒收的常见原因。', // 80390933
    'mail.rbl.check': '立即检查', // 2937cffb
    'mail.rbl.checking': '正在检查…', // ec963ffc
    'mail.rbl.clean': '{ip} 在所有已检查的列表中均正常。', // 73a9014c
    'mail.rbl.listed': '{ip} 被列入{n}个黑名单。', // d07417b8
    'mail.rbl.onList': '已列入', // 78797afd
    'mail.rbl.notListed': '正常', // 5137c876
    'mail.rbl.notChecked': '未检查', // d16948e7
    'mail.rbl.incomplete': '{ip}：有{n}个列表无法查询，因此此次检查不完整。', // 77dc6fef
    'mail.rbl.say.listed': '已列入 {lists}。使用这些列表的邮件服务器可能会拒收此服务器的邮件。请在每个列表自己的网站上查询此地址：网站会说明列入原因以及如何申请移除。然后在此重新检查。', // b155470a
    'mail.rbl.say.policy': '已列入策略列表 {lists}：此地址段被标记为不应直接发送邮件。这不是垃圾邮件举报，但使用该列表的邮件服务器可能会拒收此服务器的邮件。请您的托管服务商将该地址段从列表中移除，或使用该列表网站上的移除页面。然后在此重新检查。', // 860eadf3
    'mail.rbl.say.public_resolver': '无法检查 {lists}：该列表不答复通过公共 DNS 解析器（例如 1.1.1.1 或 8.8.8.8）发来的查询，而此服务器正在使用这样的解析器。这并不说明此地址的情况。要进行检查，请将服务器设置为使用托管服务商自己的 DNS 解析器（或在服务器上运行的解析器），然后重新检查。', // b6e4d177
    'mail.rbl.say.too_many_queries': '无法检查 {lists}：由于此服务器所用的 DNS 解析器发出的查询过多，该列表拒绝了查询。这并不说明此地址的情况。使用托管服务商自己的 DNS 解析器可以避免这一共用限制；请稍后重新检查。', // d740ccfd
    'mail.rbl.say.unknown_answer': '无法检查 {lists}：面板无法将该列表的答复判读为已列入或正常。这并不说明此地址的情况。请稍后重新检查；如果情况持续，请在该列表自己的网站上查询此地址。', // cc0b2bd1
    'mail.rbl.say.lookup_failed': '无法检查 {lists}：该列表未及时答复。这并不说明此地址的情况。请稍后重新检查。', // 76d80dc5
    'mail.rbl.say.older_agent': '无法检查 {lists}：服务器的管理服务版本较旧，无法区分查询被拒绝和已列入，因此不显示其答复。请完成面板更新，然后重新检查。', // 1f8a8f37
    'mail.rbl.short.listed': '此服务器的地址在 {lists} 中；某些邮件服务器可能会拒收来自此域名的邮件。您的托管服务商可以解决此问题。', // 0bca1711
    'mail.rbl.short.policy': '此服务器的地址在策略列表（{lists}）中，该列表收录不应直接发送邮件的地址。这不是垃圾邮件举报，但某些邮件服务器可能会拒收来自此域名的邮件。您的托管服务商可以解决此问题。', // 70422459
    'mail.rbl.short.notChecked': '目前无法查询某些黑名单。这并不说明此服务器地址的情况；您无需任何操作。', // ee198433
    'mail.tab.forwarding': '转发', // 70a938ee
    'mail.addAccount': '创建地址', // 464152ad
    'mail.username': '用户名', // e3b89e9d
    'mail.password': '密码', // e7cf3ef4
    'mail.passwordDialog.title': '更改邮箱密码', // 236c4725
    'mail.autoreply.title': '外出自动回复', // 6b03b33b
    'mail.autoreply.account': '邮箱', // 0a461c04
    'mail.autoreply.loading': '正在从服务器读取回复…', // 663ab3dc
    'mail.autoreply.loadFailed': '无法读取该回复。未更改任何内容。请重试。', // 888cc3b1
    'mail.autoreply.stateUnknown': '无法向服务器查询此邮箱的过滤脚本。保存时会重新检查。', // b34d8a1a
    'mail.autoreply.ownerScript': '此邮箱有自己的邮件过滤脚本，是在 CelikPanel 之外创建的。CelikPanel 不会更改它。请邮箱所有者在该脚本中添加回复，或移除该脚本，以便 CelikPanel 设置回复。', // fcb35eaf
    'mail.autoreply.installsSieve': '首次设置回复时，会在此服务器上安装 Dovecot 的 Sieve 软件包。这可能需要一分钟。', // c2ef4fb6
    'mail.autoreply.enabled': '启用自动回复', // 73de4a14
    'mail.autoreply.subject': '主题', // 68971283
    'mail.autoreply.defaultSubject': '外出', // 95175b66
    'mail.autoreply.message': '内容', // 2f77668a
    'mail.autoreply.start': '第一天（可选）', // fff4c7ad
    'mail.autoreply.end': '最后一天（可选）', // a0e7dc89
    'mail.autoreply.interval': '对同一发件人的回复间隔（天）', // 0a217ab5
    'mail.autoreply.addresses': '同时对以下地址回复（可选，用英文逗号分隔）', // 09391c7c
    'mail.autoreply.datesInvalid': '最后一天早于第一天。', // 896989b6
    'mail.autoreply.messageRequired': '请填写内容以启用回复。', // 097ac0c8
    'mail.autoreply.intervalInvalid': '回复间隔天数必须是 1 到 30 的整数。', // 08729206
    'mail.autoreply.help': '回复由邮件服务器自行发送，面板停止时也一样。日期以服务器的日期为准。邮件列表和自动发送的邮件不会收到回复。', // bafb3f10
    'mail.autoreply.removed': 'CelikPanel 已将 {addresses} 从此回复中移除：它们不是此邮箱自己的地址，因此以它们发出的回复会带有此账户并不持有的域名的签名。保存回复后，此提示会消失。', // e35a342e
    'mail.autoreply.removedOne': 'CelikPanel 已将 {addresses} 从此回复中移除：它不是此邮箱自己的地址，因此以它发出的回复会带有此账户并不持有的域名的签名。保存回复后，此提示会消失。', // 6a1a6578
    'mail.autoreply.removedOff': '无法在服务器上更改该回复，因此已将其停用。请保存以重新启用。', // 6da9f087
    'mail.autoreply.foreignPending': '不再是此邮箱自己的地址：{addresses}。尚未在服务器上将其从回复中移除；每小时会重试，并已告知管理员。请移除它们并保存，或停用该回复。', // 8c4a5476
    'pnow.mail_autoresponder_foreign.title': '{other}：外出自动回复仍以不属于该邮箱的地址回复', // c417209d
    'pnow.mail_autoresponder_foreign.agent_unreachable': 'Agent 没有响应；无法将该地址从回复中移除，也无法停用回复。请检查 Agent（sudo systemctl status celikpanel-agent），或在该邮箱的页面上停用回复。每小时会重试。', // ac59dc7b
    'pnow.mail_autoresponder_foreign.agent_build': 'Agent 与面板的版本不同（更新未完成），因此拒绝了该更改。请在更新页面完成更新，或在该邮箱的页面上停用回复。每小时会重试。', // 3c169c2b
    'pnow.mail_autoresponder_foreign.agent_failed': 'Agent 既无法将该地址从回复中移除，也无法停用回复。请在该邮箱的页面上停用回复或重新保存。每小时会重试。', // 8da27c49
    'pnow.mail_autoresponder_foreign.action': '打开邮箱列表', // b454ad3b
    'pnow.mail_signing.port25_variable': 'main.cf 的 smtpd_milters 使用变量或 { } 组写成；面板无法在端口 25 上排除 OpenDKIM，因此收到的邮件可能会被签名。请服务器所有者在 smtpd_milters 中按名称写入过滤器，然后重启面板。', // a1e5eef2
    'pnow.mail_signing.port25_variable_own_title': '端口 25 会跳过此后添加到 main.cf 的过滤器', // 15138c24
    'pnow.mail_signing.port25_variable_own': 'main.cf 的 smtpd_milters 使用变量或 { } 组写成。面板之前对端口 25 的设置（{domain}）仍然有效：它排除了 OpenDKIM，因此收到的邮件不会被签名，但此后添加的过滤器也看不到这些邮件。如果移除该设置，端口 25 将采用 main.cf 中的列表，其中可能包含 OpenDKIM。请服务器所有者在 smtpd_milters 中按名称写入过滤器，然后重启面板。', // f1d48878
    'mail.autoreply.savedOn': '外出自动回复已启用。', // 4bf52f69
    'mail.autoreply.savedOff': '外出自动回复已停用。', // a03d9a7e
    'mail.autoreply.saveFailed': '无法保存该回复。', // 045f546a
    'mail.passwordDialog.account': '邮箱', // 0a461c04
    'mail.passwordDialog.new': '新密码', // 3dd9df44
    'mail.passwordDialog.confirm': '确认新密码', // bf000421
    'mail.passwordDialog.mismatch': '两次输入的密码不一致。', // f694aaa8
    'mail.passwordDialog.sessionWarning': '现有的邮件客户端会话可能会保持连接，直到重新连接为止。之后登录需要新密码。', // 9e951fa6
    'mail.passwordDialog.submit': '更改密码', // 3f9c991f
    'mail.passwordDialog.saving': '正在更改…', // 92a0c89d
    'mail.passwordUpdated': '邮箱密码已更改。', // 4dee6f5e
    'mail.passwordUpdateFailed': '无法更改邮箱密码。', // 4bccae9a
    'mail.quota': '最大容量', // 43ad6844
    'mail.accounts': '邮箱账户', // dd9a459d
    'mail.forwarders': '转发', // eaff73a7
    'mail.addForwarder': '添加转发', // cf0bf194
    'mail.create': '创建', // 4759498a
    'mail.cancel': '取消', // 19766ed6
    'mail.source': '来源地址', // a79a2c74
    'mail.destination': '目标地址', // e4b0c21d
    'mail.col.address': '地址', // 56ef8f20
    'mail.col.quota': '最大容量', // 43ad6844
    'mail.col.forwardsTo': '转发到', // 34780568
    'mail.row.webmail': '网页邮箱', // 622fab29
    'mail.row.password': '密码…', // 9e946c0e
    'mail.row.recovery': '找回邮箱…', // 02e32157
    'mail.row.autoreply': '外出自动回复…', // 0767010c
    'mail.row.limit': '发信限制…', // 9698c707
    'mail.row.empty': '清空…', // 3030f71a
    'mail.row.delete': '删除…', // 9ce78fe3
    'mail.row.connection': '连接设置…', // 2bd41cbf
    'mail.row.connectionShow': '显示连接设置', // 6f8d0a88
    'mail.leftHeld': '此前一次删除在此地址留下的邮件（{size}）已单独保存至 {date}（维护 → 删除后的残留）；新邮箱从空白开始。', // b05f8c54
    'mail.accountCreated': '邮箱账户已创建', // babd119c
    'mail.accountDeleted': '账户已删除', // 5d670c14
    'mail.createFailed': '无法创建账户', // df102e9c
    'mail.forwarderCreated': '转发已创建', // e5ec4ce3
    'mail.forwarderDeleted': '转发已删除', // 2bcb74c6
    'mail.forwarderFailed': '无法创建转发', // 803bdbf4
    'mail.confirmDeleteAccount': '删除 {name}？', // a4b982a9
    'mail.confirmDeleteForwarder': '删除转发 {name}？', // a9e69947
    'mail.loadFailed': '无法加载邮件数据', // bc5abb73
    'mail.emptyAccounts': '尚无邮箱账户', // a42ccbc0
    'mail.emptyForwarders': '尚无转发', // cc47204b
    'db.tab.visual': '可视化设置', // d1a8d0b5
    'db.tab.access': '访问规则', // 3b3f3e95
    'db.rawFiles': '高级：原始文件', // 7d300e9d
    'db.selectConfigFile': '配置文件', // f1c216dd
    'db.fileNotFound': '未找到 {file}。', // 9d177f3f
    'mail.health.title': '送达率状况', // c083e02d
    'mail.health.rechecking': '上次检查时间：{time}。正在重新检查；您无需任何操作。', // 8790c99c
    'mail.health.mx': '接收邮件（MX）', // bbc81aae
    'mail.health.ptr': '反向 DNS（PTR）', // d3117ed2
    'mail.health.helo': '服务器主机名（HELO）', // c49fb159
    'mail.health.tls': '邮件 TLS', // fb3c7081
    'mail.health.port25': '出站端口 25', // 2e9a2475
    'mail.health.spf': 'SPF', // 155285ad
    'mail.health.dkim': 'DKIM', // 0465418b
    'mail.health.dmarc': 'DMARC', // 335fc8b1
    'mail.health.rbl': '黑名单', // 144a17bc
    'mail.health.mailcert': '邮件证书', // 38a60fb7
    'mail.health.dnssec': 'DNSSEC', // 37eafaf7
    'mail.health.ptrFix': '请在托管服务商的面板中将 {ip} 的 PTR（反向 DNS）记录设置为 {host}；没有它，大型邮件服务商常会拒收您的邮件或将其归入垃圾邮件。', // b01a6e9f
    'databases.deleteDatabase': '删除数据库 {name}', // f6403b0d
    'databases.newPassword': '新密码…', // 9eed568f
    'db.checking': '正在读取此域名的数据库…', // 28fd8171
    'db.unknown': '无法从服务器读取此域名的数据库，因此不显示列表。这并不表示没有数据库。未更改任何内容。请重试。', // baa4cffe
    'db.checkingEngines': '正在检查已安装的数据库引擎…', // c2148dbc
    'db.enginesUnknown': 'CelikPanel 无法检查此服务器上安装了哪些数据库引擎，因此目前无法在此创建数据库。未更改任何内容。请重试。', // 3bba6982
    'mailauth.tab': '认证', // 66880d2d
    'mailauth.intro': 'SPF、DKIM 和 DMARC 向接收方服务器证明您的邮件是真实的。没有它们，邮件会进入垃圾邮件。', // 4eb21ae6
    'mailauth.spfDesc': '列出哪些服务器可以为此域名发送邮件。', // e4e4ce73
    'mailauth.dkimDesc': '对外发邮件进行加密签名，使接收方可以验证其未被更改。', // 037428de
    'mailauth.dmarcDesc': '告知接收方在 SPF/DKIM 未通过时如何处理，以及将报告发送到何处。', // 7902baf0
    'mailauth.status.ok': '已在 DNS 中验证', // 74e1e3d5
    'mailauth.status.pending': '已在区域中，等待 DNS', // 647f6796
    'mailauth.status.served': '由此服务器的 DNS 提供', // 5806b365
    'mailauth.status.missing': '缺失', // 6be36ca4
    'mailauth.status.no_key': '尚无密钥', // 395c8540
    'mailauth.recordName': '记录名称', // e3f13432
    'mailauth.apply': '添加到 DNS', // d812e0a5
    'mailauth.applied': '记录已添加到 DNS 区域。', // c38a83c5
    'mailauth.generateKey': '生成 DKIM 密钥', // b621e3ba
    'mailauth.keyGenerated': 'DKIM 密钥已生成。', // 7deae7c8
    'mailauth.keySigningFailed': 'DKIM 密钥已就绪，但无法启用 DKIM 签名，因此发出的邮件仍没有签名。请重新点击“生成 DKIM 密钥”；密钥会保留。如果再次失败，由您的服务商（服务器管理员）修复邮件设置。', // b1979d12
    'mailauth.copy': '复制', // e21f935f
    'mailauth.copied': '已复制。', // d249818e
    'mailauth.dmarcPolicy': 'DMARC 策略', // 9007a0f2
    'mailauth.policy.none': 'none：仅报告', // 9bbee7d7
    'mailauth.policy.quarantine': 'quarantine：归入垃圾邮件', // 05e641b3
    'mailauth.policy.reject': 'reject：直接拒收', // e67dbc0e
    'mailauth.signingMissing': '未安装 DKIM 签名过滤器（opendkim/rspamd）。密钥和 DNS 记录已就绪；安装过滤器后，外发邮件将会签名。', // 3742a078
    'mailauth.servedNote': '此服务器的 DNS 会应答标记为“由此服务器的 DNS 提供”的记录，但从此服务器进行的公共查询未找到该域名。如果该域名在注册商处的域名服务器尚未指向此服务器，或此服务器无法连接公共 DNS 解析器，这属于正常情况。CelikPanel 中没有任何等待中的操作。如果该域名本应已经上线，请由您（域名所有者）在注册商处检查其域名服务器；每次打开此卡片时都会重新检查。', // ffce5200
    'mailauth.unresolvedNote': '无法检查实际 DNS（从此服务器无法解析该名称）。此状态仅反映区域中的内容。', // becfe60a
    'mail.col.usage': '已使用', // 750af77a
    'mail.quotaNotEnforced': '此服务器上未启用 Dovecot 配额插件，已保存的配额尚未强制执行。', // b9535328
    'mail.editQuota': '更改最大容量', // f69f0711
    'mail.quotaUpdated': '邮箱的最大容量已保存。', // 58e73ef4
    'mail.saveQuota': '保存', // 1509f561
    'mailauth.externalHelp': 'DNS 在外部管理。请将推荐的记录复制到您的服务商处，然后刷新以进行验证。', // 962a919d
    'mailauth.deliveryRecords': '邮件投递记录', // 1102f0c3
    'mailauth.remoteHelp': 'DNS 通过此域名已授权的 CelikPanel 连接进行管理。添加认证记录时，还会添加下方显示的必需的 MX 和邮件地址记录。与之冲突的现有邮件路由会保留，并列出供您查看。', // 10b98c84
    'mailauth.remoteConflict': '现有 DNS 记录与所需的邮件路由冲突。重试之前，请查看 MX 和邮件地址记录；现有记录已保留。', // fd63d65b
    'mailauth.remoteAddressRequired': '无法确认服务器地址。请先恢复服务器的公共地址，然后再发布邮件记录。', // 24cc8e06
    'mailauth.remoteUnavailable': '所分配的 DNS 连接不可用。请恢复其授权和 DNS 服务，然后重试。', // ee957e0b
    'mail.setup.checking': '正在读取连接设置…', // fda968e4
    'mail.setup.unknown': '无法从服务器读取此域名的连接设置，因此不显示。未更改任何内容。请重试。', // 87d61be8
    'mail.webmail.unknown': 'CelikPanel 无法检查此服务器上是否有可用的网页邮箱。这并不表示没有。未更改任何内容。请重试。', // f333b22d
    'mail.catchAll.checking': '正在读取此域名的全收地址…', // d24748da
    'mail.catchAll.unknown': '无法从服务器读取此域名的全收地址，因此不显示，也无法在此更改。这并不表示未设置。未更改任何内容。请重试。', // 80d50f97
    'mail.catchAll.none': '此域名未设置全收地址。', // 28974d25
    'mail.catchAll.stale': '此页面读取全收地址之后，该地址在服务器上发生了变化，因此未保存任何内容。您输入的内容仍在字段中。请重新加载当前地址，然后重新进行更改。', // 0db13407
    'mail.catchAll.reload': '重新加载当前地址', // f291f5c8
    'mail.catchAll.notSaved': '全收地址未保存。未更改任何内容。请重试。', // fe740832
    'mail.rbl.unknown': '黑名单检查未完成，因此不显示结果。这既不表示该地址已列入，也不表示它正常。请重试。', // b670cc2d
    'mail.accounts.checking': '正在读取此域名的邮箱账户…', // 5cae7bb2
    'mail.accounts.unknown': '无法从服务器读取此域名的邮箱账户，因此不显示列表。这并不表示没有账户。未更改任何内容。请重试。', // c397af8d
    'mail.forwarders.checking': '正在读取此域名的转发…', // 62cf33a0
    'mail.forwarders.unknown': '无法从服务器读取此域名的转发，因此不显示列表。这并不表示没有转发。未更改任何内容。请重试。', // 882e8292
    'mail.quota.unknown': '无法从服务器读取各邮箱账户的用量，用量列中会注明这一点。账户本身已列出。请重试。', // e1fedcee
    'mail.usageUnknown': '无法读取', // 37b79a14
    'mail.deleteForwarderNamed': '删除转发 {name}', // 40864035
    'mail.healthChecking': '正在检查送达率…', // 06fcb8c1
    'mail.healthUnknown': '无法从服务器读取此域名的送达率检查，因此不显示结果。这并不表示有检查未通过。未更改任何内容。请重试。', // f90a1ded
    'mailauth.auto.pending': 'CelikPanel 正在为此域名设置 DKIM：密钥、签名，以及 DNS 区域在此服务器上时的记录。无需任何操作；此卡片会自动更新。', // 7c078cd1
    'mailauth.auto.waiting': 'DKIM 设置正在等待此服务器上的另一项更改完成，然后会自动继续。无需任何操作。', // 236a8827
    'mailauth.auto.stale': '自动 DKIM 设置已超过30分钟没有报告，因此它是否仍在运行尚不清楚。服务器所有者（您）：请点击“重试”。它会进行检查，完成缺少的部分，并保留现有密钥；不会重复执行任何操作。之后此卡片会显示结果。', // 95cc6952
    'mailauth.auto.unknown': '未收到 DKIM 设置的答复，因此它是否已完成尚不清楚。“重试”会检查并完成设置；现有密钥会保留，不会重复执行任何操作。', // f1af5b21
    'mailauth.auto.dnsNotReady': '此域名的邮件已签名，但无法添加其 DKIM 记录：此服务器的 DNS 引擎尚未准备好发布（尚未激活，或辅助 DNS 服务器尚未同步）。请在 DNS 中查看，然后点击“重试”。', // caab1a17
    'mailauth.auto.keyFailed': '无法创建 DKIM 密钥（原因见下方），因此从此域名发出的邮件没有签名。请服务器所有者检查密钥存储位置 /var/lib/celikpanel-dkim/keys，然后点击“重试”。域名本身不受影响。', // f83bc92f
    'mailauth.auto.signingFailed': 'DKIM 密钥已就绪，但无法设置 OpenDKIM 使用它签名（原因见下方），因此发出的邮件仍没有签名。请点击“重试”；密钥会保留。如果再次失败，由您的服务商（服务器管理员）修复邮件设置。', // cad45a3f
    'mailauth.auto.dnsFailed': '邮件已签名，但无法发布 DKIM 记录（原因见下方）。记录已保存在区域中；请在 DNS 中查看 DNS 操作，然后点击“重试”。', // 75cfff0d
    'mailauth.auto.retry': '重试', // d8b8392e
    'mailauth.auto.queued': 'DKIM 设置已启动。', // c763bf15
    'mailauth.notSigned': '此 DKIM 密钥不在 OpenDKIM 的签名表中，因此从此域名发出的邮件没有签名。“重试”会设置签名；密钥会保留。', // a13c8711
    'mailauth.externalDKIM': '此域名的邮件已经签名。请在您的 DNS 服务商处添加下方的 DKIM 记录；发布后，接收方会验证签名，此卡片随后会显示“已在 DNS 中验证”。', // 4f8b7b0c
    'mailauth.checking': '正在检查此域名的 SPF、DKIM 和 DMARC 记录…', // 42d333b4
    'mailauth.unknown': '无法检查此域名的 SPF、DKIM 和 DMARC 记录，因此不显示其状态，目前也无法在此发布任何内容。这并不表示它们缺失。未更改任何内容。请重试。', // 5cf44d9b
    'systemDb.title': '系统 SQLite 数据库', // 0ca79818
    'systemDb.subtitle': '检查并安全维护 CelikPanel 和已安装服务所使用的固定 SQLite 数据库。', // 440f8e77
    'systemDb.safetyHint': '仅提供安全的预定义操作。绝不开放原始 SQL、数据表编辑或任意文件路径。', // 1f3ecec2
    'systemDb.typedSettingsHint': '此页面用于维护数据库文件，不编辑其中的数据表。请在“目录管理”中更改商店元数据，在各自的专用面板页面中更改其他设置。', // ef751511
    'systemDb.openCatalog': '打开目录管理', // 06c282fd
    'systemDb.openSettings': '打开面板设置', // c6330de5
    'systemDb.loading': '正在加载系统数据库…', // c12e6cd9
    'systemDb.refresh': '刷新', // 0e916101
    'systemDb.empty': '未找到系统 SQLite 数据库', // 8c0b3a6c
    'systemDb.emptyHint': '服务器未为此面板公布任何已登记的系统数据库。', // a51572cb
    'systemDb.noPurpose': '未提供用途说明', // cb4739fa
    'systemDb.database.panel.name': 'CelikPanel', // e5b380d6
    'systemDb.database.panel.purpose': '面板账户、域名、设置和运行元数据。', // 86cd013c
    'systemDb.database.powerdns.name': 'PowerDNS', // 01739be0
    'systemDb.database.powerdns.purpose': '由 PowerDNS 提供的权威 DNS 区域。', // d606aa68
    'systemDb.database.roundcube.name': 'Roundcube', // 581df0d9
    'systemDb.database.roundcube.purpose': 'Roundcube 网页邮箱的状态和用户首选项。', // 1e068022
    'systemDb.database.componentCatalog.name': '组件目录', // 344287dc
    'systemDb.database.componentCatalog.purpose': '已签名的组件和平台操作目录。', // 19041ef2
    'systemDb.kind': '类型', // baaddf70
    'systemDb.kind.controlPlane': '控制平面', // f15d0e7f
    'systemDb.kind.dns': 'DNS', // 020965a2
    'systemDb.kind.webmail': '网页邮箱', // 622fab29
    'systemDb.kind.catalog': '目录', // 3877d148
    'systemDb.availableActions': '可用操作', // 6a70c39b
    'systemDb.action.check': '完整性检查', // c4cd9564
    'systemDb.action.snapshot': '快照下载', // 08e1d75e
    'systemDb.action.optimize': '优化', // aa5f530a
    'systemDb.action.none': '无', // dc937b59
    'systemDb.size': '大小', // 1af85190
    'systemDb.modified': '上次修改', // 0fe1058f
    'systemDb.journalMode': '日志模式', // 557e9c31
    'systemDb.userVersion': '架构版本', // 9bbecc54
    'systemDb.pathHint': '位置提示', // 8f083994
    'systemDb.unknown': '未知', // b764cdc0
    'systemDb.unavailable': '此数据库在此服务器上不可用。', // 73a1ba7b
    'systemDb.check': '检查完整性', // 29cb4163
    'systemDb.checking': '正在检查…', // ec963ffc
    'systemDb.checked': '{name} 已通过完整性检查。', // b4889958
    'systemDb.checkFailed': '{name} 未通过所有完整性检查。外键冲突：{count}。', // 3812c58c
    'systemDb.snapshot': '下载快照', // 65f995a5
    'systemDb.snapshotting': '正在准备并验证…', // bae6568c
    'systemDb.snapshotReady': '{name} 已验证并下载。', // b8f79359
    'systemDb.snapshotInvalidResponse': '服务器返回了无效的快照准备响应。', // 0b534ec2
    'systemDb.optimize': '优化', // aa5f530a
    'systemDb.optimizing': '正在优化…', // 8f63f8c1
    'systemDb.optimizeConfirm': '现在优化 {name}？此维护命令可能需要短暂等待数据库。', // 8448df37
    'systemDb.optimized': '{name} 已优化。', // 32cabc7c
    'systemDb.noActions': '此数据库没有可用的维护操作。', // 5c6191df
    'systemDb.status.ready': '就绪', // 5fa7aac5
    'systemDb.status.healthy': '正常', // 7f1e323b
    'systemDb.status.warning': '警告', // e981ddae
    'systemDb.status.error': '错误', // 54a0e8c1
    'systemDb.status.unavailable': '不可用', // ca184496
    'systemDb.status.unknown': '未知', // b764cdc0
    'systemDb.statusMessage.ready': '数据库可用。', // 80c2a06d
    'systemDb.statusMessage.missing': '此服务器上没有该数据库文件。', // 0a684d55
    'systemDb.statusMessage.unsafe': '该数据库文件未通过安全检查。', // db5eb45a
    'systemDb.statusMessage.error': '无法安全地检查该数据库。', // f9275ddf
    'mailpolicy.title': '服务器邮件策略', // 38488d14
    'mailpolicy.desc': '适用于此服务器上所有收到的邮件。', // 18be5c28
    'mailpolicy.maxSize': '最大邮件大小（MB）', // 79d2a318
    'mailpolicy.zones': 'DNSBL 区域（用英文逗号分隔）', // d4eeb4f9
    'mailpolicy.dnsbl': '拒绝列入 DNS 黑洞列表的发件人', // 0570dd3e
    'mailpolicy.dnsblHint': '本地发件人和已通过认证的发件人绝不会被阻止；此检查仅适用于外部连接。', // 44ddc132
    'mailpolicy.rate': '限制外发邮件的速度', // edd0e584
    'mailpolicy.rateHint': '限制单个账户的发信速度，以免被入侵的邮箱大量发送垃圾邮件，导致服务器（及其域名）被暂停。', // c532bce9
    'mailpolicy.rateLabel': '每个发件人每分钟的最大邮件数', // 567ccddd
    'mailpolicy.saved': '邮件策略已应用。', // fa953588
    'mailpolicy.unknown': '无法从服务器读取当前邮件策略，因此不显示任何设置，也无法在此保存任何内容。未更改任何内容。请重试；如果仍然失败，请在服务器上检查 Postfix 是否正在运行（sudo systemctl status postfix）。', // e1519157
    'mailpolicy.stale': '此页面加载之后，邮件策略在服务器上发生了变化，因此未保存任何内容。您输入的内容仍显示在下方。请重新加载当前设置，然后重新进行更改。', // 52be536c
    'mailpolicy.dnsblLocked.variable': '无法从此页面更改 DNSBL：Postfix 中的收件人限制引用了另一项设置（$name），因此 CelikPanel 无法判断其中包含哪些检查，也不会重写它们。', // ab923c42
    'mailpolicy.dnsblLocked.malformed': '无法从此页面更改 DNSBL：CelikPanel 无法准确读取 Postfix 中的收件人限制（大括号未闭合，或 reject_rbl_client 没有区域），也不会重写它们。', // 42c986d9
    'mailpolicy.dnsblLocked.no_baseline': '无法从此页面更改 DNSBL：Postfix 中的收件人限制是手动编写的，且未同时包含 permit_mynetworks 和 permit_sasl_authenticated，因此由 CelikPanel 加入的 DNSBL 检查可能会拒绝此服务器自己的用户。', // f3c4a97c
    'mailpolicy.dnsblLocked.terminal': '无法从此页面更改 DNSBL：Postfix 中的收件人限制以 permit、reject 或 defer 结尾，因此在其后添加的 DNSBL 检查永远不会运行；应将其放在何处由您决定。', // ca7fcc9f
    'mailpolicy.dnsblLocked.other': '无法从此页面更改 DNSBL：CelikPanel 不会重写在 Postfix 中发现的收件人限制。', // c7b0e0b1
    'mailpolicy.dnsblLockedAction': '要更改它，请编辑 /etc/postfix/main.cf 中 smtpd_recipient_restrictions 的 reject_rbl_client 条目，运行 sudo systemctl reload postfix，然后重新加载此页面。邮件大小和速度限制仍可在此保存。', // 1cdd247e
    'mailpolicy.reloadSaid': '重新加载时的消息：', // 675e4b0e
    'mailpolicy.postfixSaid': 'Postfix 的消息：', // 750e29a6
    'mailpolicy.observed': 'CelikPanel 观察到的情况：', // 8b6f4b9f
    'mailpolicy.saved.notRunning': '已保存到 /etc/postfix/main.cf。Postfix 未在此服务器上运行，因此没有需要重新加载的内容；它会在启动时读取这些值。', // 653c30db
    'mailpolicy.saved.unchanged': '没有需要保存的内容：服务器已经使用完全相同的值。', // ca4a4e49
    'mailpolicy.saved.unchangedReloaded': '没有需要保存的内容：服务器已经使用完全相同的值。Postfix 已使用这些值重新加载，并正在运行。', // 809e45c1
    'mailpolicy.unreadable': '无法从服务器读取当前邮件策略，因此不显示设置，也无法在此保存任何内容。未更改任何内容。请重试。', // 03358b71
    'pwmail.checking': '正在检查哪些网站不使用密码发送邮件…', // fe6ea899
    'pwmail.coming.title': '不使用密码发送邮件的功能将在下一个 CelikPanel 版本中停用。', // c43abe06
    'pwmail.closed.title': '此服务器已停用不使用密码发送邮件的功能。', // 263820fc
    'pwmail.closed.why': '网站只能使用邮箱的用户名和密码发送邮件（端口 587 或 465 上的 SMTP）。PHP mail() 以及不使用密码通过此服务器发送的邮件会被拒绝：依赖它们的联系表单会显示错误，直到改为通过邮箱发送。这样，被入侵的网站就无法以您服务器的名义发送垃圾邮件。服务器自己的系统邮件和邮箱的外出自动回复仍会发送。', // 6b410d38
    'pwmail.closed.none': '最近{days}天内没有网站尝试不使用密码发送邮件。', // 68f4fccf
    'pwmail.closed.found': '以下网站在最近{days}天内不使用密码发送过或尝试发送过邮件。它们不使用密码的邮件现在会被拒绝。请为每个网站创建一个发信邮箱，并在网站中（例如在其 SMTP 插件中）输入其设置。', // ac10fb2b
    'pwmail.open.title': '不使用密码发送邮件的功能即将停用：CelikPanel 会在面板下次启动时执行。您无需任何操作。', // bafdc28f
    'pwmail.owner.title': '在此服务器上可能仍可不使用密码发送邮件：服务器所有者更改了 CelikPanel 用来停用此功能的邮件设置，因此 CelikPanel 保留了所有者的设置。', // 493cf393
    'pwmail.owner.todo': '由谁处理：服务器所有者。要停用此功能，请在 /etc/postfix/main.cf 中设置 CelikPanel 使用的值并重新加载 Postfix，或有意保留您自己的设置。', // 8cfe3087
    'pwmail.owner.value': '目前：{now} · CelikPanel 的值：{want}', // e31741bf
    'pwmail.owner.noMynetworks': '同一列表，但不含 permit_mynetworks', // c2b8fecd
    'pwmail.failed.title': '未能停用不使用密码发送邮件的功能。已恢复之前的设置，因此邮件照常工作。', // 6ba6e53b
    'pwmail.failed.todo': '由谁处理：服务器所有者。请在服务器上运行 sudo postfix check，并更正其报告的问题；CelikPanel 会在面板下次启动时重试。', // 7e35fb41
    'pwmail.failed.said': '发生的情况：{detail}', // e730ea8e
    'pwmail.why': '此后，此服务器上的网站只能使用邮箱的用户名和密码发送邮件（端口 587 或 465 上的 SMTP）。PHP mail() 以及不使用密码通过此服务器发送的邮件将被拒绝，这样被入侵的网站就无法以您服务器的名义发送垃圾邮件。目前尚未更改任何内容。', // fb334fae
    'pwmail.none': '最近{days}天内，此服务器上没有网站不使用密码发送邮件，因此不会有网站受影响。', // 884eb476
    'pwmail.found': '以下网站在最近{days}天内不使用密码发送过邮件，将会受到影响。请在下次更新之前为每个网站创建一个发信邮箱，然后在网站中（例如在其 SMTP 插件中）输入其设置。', // a5711caa
    'pwmail.others': '以下发件人不是此面板中的网站。请服务器所有者将其改为使用带密码的邮箱：', // dacf7dca
    'pwmail.way.sendmail': 'PHP mail() 或 sendmail 命令', // f84c6b5c
    'pwmail.way.smtp': '不使用密码的 SMTP', // aa886063
    'pwmail.count': '{count}封邮件，最后一封于 {last}', // b0573467
    'pwmail.hasMailbox': '发信邮箱：{address}', // 3e2295df
    'pwmail.create': '创建发信邮箱', // ef7f916c
    'pwmail.showSettings': '显示设置', // 1be61d24
    'pwmail.createFailed': '无法创建发信邮箱', // 97ebe5c4
    'pwmail.unread': '无法从邮件日志中读取哪些网站使用了此方式（{reason}）。未更改任何内容。请重试；如果仍然失败，请服务器所有者使用 sudo journalctl -t postfix/pickup 检查系统日志。', // ed77eb7c
    'pwmail.unreadPanel': '不使用密码发送邮件的功能将在下一个 CelikPanel 版本中停用。刚才无法检查哪些网站在使用它。未更改任何内容。请重试。', // f1a29d72
    'pwmail.shortLog': '此服务器上的邮件日志最早只到 {since}，因此不包括更早的发送记录。', // c93fe1e5
    'pwmail.incomplete': '邮件日志过大，无法完整读取；计数为最小值。', // 10ae12c4
    'pwmail.retry': '重试', // d8b8392e
    'pwmail.copy': '复制', // e21f935f
    'pwmail.copied': '已复制', // 8d525e5f
    'pwmail.copyFailed': '无法复制；请选中文本并自行复制', // 3c21bc4d
    'pwmail.set.title': '{address} 的发信设置', // 7e8fd527
    'pwmail.set.intro': '请在网站的邮件设置中（例如在其 SMTP 插件中）输入以下内容。网站必须以此地址发信。', // 8682dd32
    'pwmail.set.host': '服务器', // aef7de28
    'pwmail.set.hostUnknown': '无法读取邮件服务器名称；请使用此服务器的邮件主机名', // 15e790d9
    'pwmail.set.port': '端口', // 72e9a59f
    'pwmail.set.portValue': '587，使用 STARTTLS（或 465，使用 SSL/TLS）', // 5892b84d
    'pwmail.set.user': '用户名', // b82e11da
    'pwmail.set.from': '发件人地址', // d465bcfa
    'pwmail.set.password': '密码', // e7cf3ef4
    'pwmail.set.passwordKept': '不会再次显示。如果丢失，请在该域名的“邮件”页面设置新密码。', // 112fd916
    'pwmail.set.once': '请立即复制密码：它只显示这一次，且不存储在面板中。', // 27b6e392
    'pwmail.set.done': '完成', // 11a6767d
    'err.MAIL_ACCOUNT_EXISTS': '邮箱 {address} 已存在，因此未更改任何内容。请使用现有邮箱（如果不知道其密码，请使用列表中的钥匙按钮设置新密码），或选择其他名称。', // 86537e25
    'mfwd.newTitle': '转发地址', // f59139ef
    'mfwd.editTitle': '发往 {source} 的邮件去向', // 88c06c21
    'mfwd.source': '被转发的地址', // 8093e387
    'mfwd.destinations': '转发到', // 1850b44d
    'mfwd.destinationsHint': '一个或多个地址：每行一个，或用空格、英文逗号或分号分隔。可以直接粘贴列表。', // 2b641d50
    'mfwd.atMax': '已达到一个地址可转发的上限：{max}个地址。', // 8a314387
    'mfwd.keep': '同时保留在邮箱中', // 161a29f5
    'mfwd.says.keep': '发往 {source} 的邮件会保留在其邮箱中，同时转发到：{list}。', // 67bb567a
    'mfwd.says.only': '发往 {source} 的邮件只转发到：{list}。邮箱 {source} 不再接收邮件。', // 369ab9ba
    'mfwd.says.plain': '发往 {source} 的邮件转发到：{list}。', // 57d7f1b5
    'mfwd.save': '保存', // 1509f561
    'mfwd.saving': '正在保存…', // 23e39291
    'mfwd.saved': '转发已保存。', // 48f867ac
    'mfwd.change': '更改…', // a6b4705c
    'mfwd.changeNamed': '更改 {name} 的转发', // 76a6c176
    'mfwd.changeExisting': '更改该转发', // 228ba090
    'mfwd.failed': '转发未保存', // 719d922b
    'mfwd.row.keep': '保留在邮箱中，同时转发到：{list}。', // 323e96d5
    'mfwd.row.only': '只转发到：{list}。不再进入该邮箱。', // 8febbce7
    'mfwd.row.plain': '转发到：{list}。', // 75c22bda
    'mfwd.row.self': '保留在邮箱中，不转发到其他地方。请更改它以添加地址，或将其删除。', // c65819f9
    'mfwd.box.also': '同时转发到 {list}。', // 488b10da
    'mfwd.box.only': '只转发到 {list}；不会进入此邮箱。', // 5bc75fef
    'mfwd.problem.none': '请至少输入一个转发目标地址。', // d58cac87
    'mfwd.problem.invalid': '“{address}”不是邮件地址。请更正或移除它。', // 90f3fd81
    'mfwd.problem.twice': '{address} 列出了两次。请移除其中一个。', // 8b439393
    'mfwd.problem.tooMany': '一个地址最多可转发到{max}个地址；目前有{count}个。请移除一些。', // e21f8cd2
    'mfwd.problem.loop': '{address} 不能转发给自己：邮件会循环往复，无法送达任何人。请将其从列表中移除。', // ea94c3e1
    'mfwd.problem.self': '{address} 就是此邮箱本身。请将其从列表中移除：“同时保留在邮箱中”会将邮件保留在这里。', // 00fbbc73
    'mfwd.problem.exists': '{address} 已设置转发。请更改该转发以添加或移除地址。', // f0ffea6d
    'mfwd.problem.keepNoMailbox': '{address} 不是此处的邮箱，因此其邮件无法保留在邮箱中。请先创建邮箱，或不保留邮件直接转发。', // da5ae822
    'mfwd.problem.changed': '在此期间，此转发已被更改，因此未保存任何内容。请显示已保存的地址，检查后重新保存。', // df525d24
    'mfwd.reread': '显示已保存的地址', // 4b9e6cf2
    'mfwd.problem.notFound': '此转发已不存在；在此期间已被删除。已重新读取列表。', // 8da0eeb3
    'mfwd.problem.source': '请输入 {domain} 中要转发的地址。', // 1fd66f8d
    'mail.row.forward': '转发…', // a11593a7
    'mail.delete.forwardStays': '{address} 的转发会保留：发往此地址的邮件会继续转发到：{list}。如需停止，请在“转发”中将其删除。', // a536b005
    'mail.delete.forwardsStay': '所选邮箱的转发会保留；如需停止转发其邮件，请在“转发”中将它们删除。', // 388d74ab
    'audit.resource.email_forwarding': '邮件转发', // ba9034de
    'dashboard.audit.action.mail.back.look': '查看了邮箱副本以找回邮件', // e9dbae82
    'dashboard.audit.action.mail.back.start': '开始将邮件找回到邮箱', // b7b5dfdf
    'dashboard.audit.action.mail.back.end': '找回邮件已结束', // 5948d95c
    'dashboard.audit.action.mail.back.stop': '停止了找回邮件', // f1b4d1bb
    'dashboard.audit.action.mail.forwarding.add': '为邮件地址设置了转发', // 52d636c1
    'dashboard.audit.action.mail.forwarding.change': '更改了邮件地址的转发目标', // e9dae53c
    'dashboard.audit.action.mail.forwarding.delete': '移除了邮件地址的转发', // 91fc1054
    'mailauth.status.incomplete': '缺少内容', // 3642013e
    'mailauth.status.review': '需要您查看', // ea35f92f
    'mailauth.value.now': '当前', // fe18013d
    'mailauth.value.new': '新值', // 7ca9b97d
    'mailauth.value.needs': '此服务器所需', // e79b3c81
    'mailauth.update': '在 DNS 中更新', // 792318ec
    'mailauth.updated': '记录已在 DNS 中更新；此名称下的其他记录未改动。', // 84204062
    'mailauth.spf.incomplete': '该记录未列出服务器的以下地址：{ips}。从该地址发出的邮件可能会进入垃圾邮件。', // 0fd142a6
    'mailauth.spf.incompleteHere': '“在 DNS 中更新”只添加缺少的内容；记录中的其他内容以及此名称下的其他 TXT 记录保持原样。', // 756dcb2c
    'mailauth.spf.incompleteElsewhere': '请在您的 DNS 服务商处用新值替换此记录；请勿再添加第二条 SPF 记录。', // 4f285edf
    'mailauth.spf.several': '{name} 有多条 SPF 记录；这种情况下接收方一条都不会使用。CelikPanel 无法知道应保留哪一条，因此不会更改任何记录。请在 DNS 记录中只保留一条，并将其他记录允许的内容添加到其中；如果此后仍缺少此服务器所需的内容，此卡片会显示。', // b78cdcbf
    'mailauth.spf.redirect': '此记录使用另一个域名的 SPF 记录（redirect=），而该记录未列出服务器的以下地址：{ips}。CelikPanel 不会更改这类记录。请将下方显示的所需内容添加到它所指向的记录中，或在 DNS 记录中添加到此记录。', // 522ced91
    'mailauth.spf.lookups': '此记录使接收方进行的 DNS 查询超过10次。上限为10次，接收方会将这类记录视为无效。CelikPanel 不会更改它。请在 DNS 记录中从该记录移除您不再使用的 include: 部分，然后重新查看此页面。', // 5d0ed397
    'mailauth.spf.unreadable': '此 SPF 记录或它所使用的另一条记录有书写错误，接收方可能会将其视为无效。CelikPanel 无法知道原意，因此不会更改它。请您自己在 DNS 记录中更正该记录。', // 71dac029
    'mailauth.dmarc.several': '{name} 有多条 DMARC 记录；这种情况下接收方一条都不会使用。CelikPanel 不会更改其中任何一条。请在 DNS 记录中只保留一条。', // 0cd7a925
    'mailauth.dmarc.unreadable': '此 DMARC 记录有书写错误。CelikPanel 无法知道原意，因此不会更改它。请您自己在 DNS 记录中更正该记录。', // 8cdbcf3d
    'mailauth.dmarc.keeps': '只更改策略；记录中的其他内容（例如报告地址）保持原样。', // efc13a17
    'mailauth.refused.review': '未更改任何内容：无法安全地补全现有记录。卡片会说明原因和处理方法。', // fcddaf48
    'mailauth.refused.changed': '未更改任何内容：该记录已与显示的不同。已重新读取卡片；请查看后再次点击。', // 73898b93
    'mailauth.refused.owners': '未更改任何内容：此名称下有另一条 DKIM 记录，已保留。如果您不使用它，请先在 DNS 记录中将其删除。', // 36fdf558
    'mailauth.ownerRecord': '该区域在 {name} 已有不同的 DKIM 记录；CelikPanel 已将其保留。邮件使用此服务器的密钥签名，因此在记录与其一致之前，接收方无法验证。CelikPanel 不会更改该记录：如果您不使用它，请在 DNS 记录中将其删除，然后添加此处的记录。', // 9d3e696a
    'pnow.source.mail_remote': '邮件的远程副本', // 5360ef31
    'pnow.mail_remote.title': '邮件未到达远程位置：{value}个邮箱', // 1fd49be1
    'pnow.mail_remote.title_kept': '远程位置较旧的邮件副本未得到清理：{value}个邮箱', // 4052e6e5
    'pnow.mail_remote.action': '打开邮件备份', // de0926ad
    'pnow.mail_remote.body_program': '此服务器上缺少发送副本的程序，或该程序无法使用（{domain}）。由谁处理：管理员。下一步：打开“邮件备份”中的“远程副本”；原因和按钮都在那里。每夜副本和邮件本身照常进行。', // 4bd4cae0
    'pnow.mail_remote.body_place': '无法将位置“{other}”用于 {domain}。由谁处理：管理该位置的人。下一步：打开“邮件备份”中的“远程副本”查看原因，然后在“设置”的“远程备份”中测试目标。会自动重试发送。', // da84d8af
    'pnow.mail_remote.body_passphrase': '“{other}”的密码短语无法打开那里的副本（{domain}）：它在那里被更改过，且不是通过 CelikPanel 更改的。由谁处理：管理该位置的人。下一步：打开“邮件备份”中的“远程副本”；可采取的操作在那里。', // e09fa4e8
    'pnow.mail_remote.body_store': '“{other}”中的副本缺失、损坏或不是此服务器创建的副本（{domain}）。由谁处理：管理邮件的人。下一步：打开“邮件备份”中的“远程副本”；可采取的操作在那里。CelikPanel 不会自动新建存储库。', // df16c927
    'pnow.mail_remote.body_foreign': '“{other}”中有并非由此服务器发送的 {domain} 副本。因此不会删除任何较旧的副本；发送继续进行。由谁处理：管理员。下一步：打开“邮件备份”中的“远程副本”，并在那里指明由哪台服务器继续。', // 1586cb8b
    'pnow.mail_remote.body_ahead': '“{other}”中有一个 {domain} 副本的日期晚于上次发送的副本。在该日期过去之前，不会删除任何较旧的副本；发送继续进行。由谁处理：管理员。下一步：检查服务器的时钟，然后打开“邮件备份”中的“远程副本”。', // 1d55f73b
    'pnow.mail_remote.body_kept': '{domain} 的最新副本已发送；无法清理“{other}”中较旧的副本。下一步：打开“邮件备份”中的“远程副本”；原因和由谁处理都在那里。', // 7799ba1b
    'pnow.mail_remote.body_night': '此服务器已有两天没有为 {domain} 创建新的每夜副本，因此没有向“{other}”发送新内容。由谁处理：管理员。下一步：“邮件备份”会说明未能创建每夜副本的原因。', // c5a99dc1
    'pnow.mail_remote.body_slow': '将 {domain} 发送到“{other}”已有两天或更久未完成。无需任何人处理：发送会自动继续。如果此提示一直存在，说明到该位置的线路对这么多邮件来说太慢。', // 0b933888
    'pnow.mail_remote.body': '无法将 {domain} 的副本发送到“{other}”。由谁处理：管理员。下一步：打开“邮件备份”中的“远程副本”；原因在那里。会自动重试。', // 87c142d1
    'audit.resource.mail_remote_engine': '邮件的远程副本', // 0dde115f
    'dashboard.audit.action.backup.remote.passphrase': '查看了远程备份目标的密码短语', // d8eb2049
    'dashboard.audit.action.mail.remote.engine': '安装了将邮件副本发送到远程位置的程序', // 5db96cd0
    'dashboard.audit.action.mail.remote.failed': '有一个邮件副本无法发送到其远程位置', // 50190be4
    'dashboard.audit.action.mail.remote.own': '指明由此服务器继续处理远程位置的邮件副本', // 4396bd9b
    'dashboard.audit.action.mail.remote.plan': '更改了邮件副本的发送位置', // 3144e371
    'dashboard.audit.action.mail.remote.remove': '请求删除远程位置的邮件副本', // 398071a6
    'dashboard.audit.action.mail.remote.removed': '删除了远程位置的邮件副本', // fe09807d
    'dashboard.audit.action.mail.remote.renew': '为邮箱的远程副本新建了存储库', // 0b1ac357
    'dashboard.audit.action.mail.remote.send': '将邮件副本发送到了其远程位置', // ec6b9e38
    'dashboard.audit.action.mail.remote.unlisted': '将远程邮件副本从列表中移除；未删除该位置的任何内容', // 9ddad090
    'err.REMOTE_DESTINATION_HAS_MAIL': '邮件副本正发送到此目标，或正在那里处理，因此未移除它。请先停用远程副本（“邮件备份”中的“远程副本”），然后移除该目标。', // eef73d96
    'err.MAIL_REMOTE_UNSUPPORTED': '未更改任何内容：此系统软件包中发送邮件副本的程序过旧，或其中没有该程序（{detail}）。它适用于 Debian 13、Ubuntu 26.04 及更高版本。', // 42df1df9
    'err.MAIL_REMOTE_NOTHING_TO_SEND': '每个邮箱的最新每夜副本都已在那里，或在最近一分钟内已尝试发送。', // 4af0cacb
    'err.MAIL_REMOTE_STILL_USED': '此邮箱仍在发送到那里，因此未删除任何内容。请先停用远程副本。', // cbb72ea9
    'err.MAIL_REMOTE_CHANGED': '此远程副本已与页面显示的不同。已重新读取页面。', // e0c46212
    'err.PASSPHRASE_PASSWORD_WRONG': '密码或代码不正确。', // 22a96184
    'err.PASSPHRASE_TOO_MANY_TRIES': '尝试次数过多。请等待几分钟，然后重试。', // 1edc4a73
    'pnow.mail_signing.conf_kept_unsigned_title': '外发邮件没有 DKIM 签名', // 89fbf64d
    'pnow.mail_signing.conf_kept_unsigned': '{domain} 不是面板的文本，已保持其原样。Postfix 将邮件交给位于 inet:8891@127.0.0.1 的 OpenDKIM，但此文件未让 OpenDKIM 在那里监听，或未同时为其提供签名所需的密钥表和签名表，因此外发邮件没有签名。请服务器所有者在其中添加这些设置（面板的完整文本在 {domain}.celikpanel-pending 中），重启 OpenDKIM，然后重启面板，面板会重新检查它。', // 7155801b
    'mailvirus.checking': '正在读取邮件是否扫描病毒…', // e656684d
    'mailvirus.unread': '无法读取邮件是否扫描病毒。邮件照常工作。此页面会自动重新查询。', // 912329dc
    'mailvirus.unread.said': '服务器返回：{detail}', // 40628b75
    'mailvirus.retry': '重新查询', // 0d9ad5ef
    'mailvirus.scanning': '此处收到的、发出的以及邮箱之间往来的每封邮件都会扫描病毒，包括附件（{program}）。带有病毒的邮件会被拒收；由此服务器自身生成的此类邮件会被丢弃，并显示在投递查询中。', // 4e5bc3f1
    'mailvirus.limit.all': '邮件服务器接受最大 {limit} MB 的邮件，且全部都会扫描。无法扫描受密码保护的压缩包内部。', // f7c725cf
    'mailvirus.limit.over': '超过 {scan} MB 的邮件不经扫描即通过；邮件服务器接受最大 {limit} MB 的邮件。无法扫描受密码保护的压缩包内部。', // d63142a2
    'mailvirus.limit.unknown': '超过 {scan} MB 的邮件不经扫描即通过。无法扫描受密码保护的压缩包内部。', // 2f67246a
    'mailvirus.updater_off': '{program} 不会更新其病毒特征库：其更新程序（{updater}）在此服务器上已停用。除非由其他程序更新，否则无法识别新病毒。要启用它，请在服务器上运行：sudo systemctl enable --now {updater}', // 42f849f4
    'mailvirus.none': '邮件未扫描病毒：此服务器没有杀毒软件。邮件正常工作。ClamAV 约占用 1.1 GB 内存；此服务器有 {total} GB。', // d9a95bde
    'mailvirus.none.memoryUnknown': '邮件未扫描病毒：此服务器没有杀毒软件。邮件正常工作。ClamAV 约占用 1.1 GB 内存。', // a81827bb
    'mailvirus.none.low': '不建议在内存少于 4 GB 的服务器上使用：如果内存耗尽，其他服务可能会受到影响。', // e3850812
    'mailvirus.none.install': '安装 ClamAV', // 72692204
    'mailvirus.bridge_missing': '{program} 已安装，但缺少将其连接到邮件的小软件包（{packages}）；邮件未经扫描。邮件正常工作。{program} 运行时，CelikPanel 会在其启动后自动安装一次该软件包；如果此提示一直存在，请点击“连接”。', // c8bf169d
    'mailvirus.not_connected': '{program} 已安装，但邮件不经过它；邮件未经扫描。邮件正常工作。“连接”会将其恢复。', // c513c155
    'mailvirus.switched_off': '邮件未扫描病毒：此服务器上的扫描已被手动停用。邮件正常工作。', // 6c57e190
    'mailvirus.connect': '连接', // 1a2303ed
    'mailvirus.owner': 'Postfix 的邮件过滤器由服务器所有者安排（/etc/postfix/main.cf 或 master.cf），CelikPanel 不会改动它们，因此不清楚它们是否会扫描邮件中的病毒。', // 906a1e78
    'mailvirus.signatures': '正在下载病毒特征库。下载完成后会自动开始扫描；您无需任何操作。在此之前，邮件不经扫描即通过。', // 09d9dbc5
    'mailvirus.starting': '{program} 正在启动。稍后会自动开始扫描；您无需任何操作。在此之前，邮件不经扫描即通过。', // a5de785c
    'mailvirus.stopped': '目前未扫描邮件：{program} 未在运行。邮件仍会投递，可能略有延迟。启动它后会自动恢复扫描。', // b56595ba
    'mailvirus.stopped.memory': '目前未扫描邮件：服务器内存不足，{program} 已被停止。邮件仍会投递。请释放一些内存或增加内存，然后启动它；会自动恢复扫描。', // ca0a8dce
    'mailvirus.stopped.repeated': '目前未扫描邮件：{program} 连续多次停止，已不再重启。邮件仍会投递。原因见其自己页面上的日志；解决后请启动它。', // c7b15ce9
    'mailvirus.stopped.silent': '目前未扫描邮件：{program} 正在运行但没有响应。邮件仍会投递，可能略有延迟。重启它通常可以解决此问题。', // 89b8faa2
    'mailvirus.start': '启动', // e4bb9f1e
    'mailvirus.restart': '重启', // 6b983a81
    'mailvirus.start.failed': '无法启动杀毒软件。', // cce4a25b
    'mailvirus.start.done': '{program} 正在运行。会自动恢复扫描。', // 5026a409
    'mailvirus.log': '打开 {program} 的页面', // d9b7fe6f
    'mailvirus.setup.lowMemory': '未为您预先勾选：此服务器的内存少于 4 GB，而 ClamAV 约占用 1.1 GB。没有它，邮件不会扫描病毒；您可以稍后在“组件”中安装。', // 8c0bee25
    'mailvirus.setup.leftOut': '邮件已就绪，但无法安装 ClamAV 或将其连接到邮件，因此邮件未扫描病毒。邮件服务器的页面会说明缺少什么，并再次提供该选项。', // 0b284d1b
    'pnow.mail_virus_scan.title': '邮件未扫描病毒', // 89704fdc
    'pnow.mail_virus_scan.body_bridge_missing': 'ClamAV 已安装，但缺少将其连接到邮件的小软件包。邮件照常投递。请管理员在邮件服务器的页面上点击“连接”。', // 535b1aae
    'pnow.mail_virus_scan.body_not_connected': 'ClamAV 已安装，但邮件不经过它。邮件照常投递。请管理员在邮件服务器的页面上点击“连接”。', // 324f33f3
    'pnow.mail_virus_scan.body_switched_off': '此服务器上的扫描已被手动停用。邮件照常投递。管理员可以在邮件服务器的页面上使用“连接”重新启用它。', // ecf598a5
    'pnow.mail_virus_scan.body_silent': 'ClamAV 正在运行但没有响应。邮件会投递，可能略有延迟。请管理员在邮件服务器的页面上重启它。', // 61d1a524
    'pnow.mail_virus_scan.body_no_antivirus': '此服务器有邮件但没有杀毒软件。邮件照常投递。管理员可以从邮件服务器的页面安装 ClamAV。', // bef1673e
    'pnow.mail_virus_scan.action': '打开邮件服务器的页面', // 47393134
    'pnow.source.mail_virus': '邮件病毒扫描', // 52037a39
    'rmrule.stop.mail_virus_scan': '邮件将不再扫描病毒；邮件继续工作。', // 728e1b4a
    'err.REMOVAL_MAIL_STILL_CONNECTED': '未移除任何内容：无法先将邮件与此杀毒软件断开，邮件照常投递。原因见下方；解决后请重新尝试移除。', // c64e9502
    'err.REMOVAL_OWNER_MAIL_FILTER': '未移除或更改任何内容：服务器所有者在 Postfix 中写入的一行邮件过滤器使用了此杀毒软件。请从该行中移除下方的条目，重新加载 Postfix（sudo systemctl reload postfix），然后重新移除。', // 6e735ab3
    'audit.resource.mail_outgoing': '外发邮件限制', // 7952ec1c
    'dashboard.audit.action.mail.outgoing.mailbox': '更改了邮箱的每小时发信限制', // e9acdb43
    'dashboard.audit.action.mail.outgoing.settings': '更改了外发邮件限制', // 4a8de78f
    'dashboard.audit.action.mail.plan.limits': '更改了套餐的邮件限制', // 7a77c1a3
    'dashboard.audit.action.mail.account.empty': '清空了邮箱', // 6287f242
    'mail.empty.title': '清空 {name}', // b35ab644
    'mail.empty.confirm': '{name} 所有文件夹中的全部邮件将被永久移除。邮箱及其密码、文件夹、别名和设置会保留，邮件会继续到达。此操作无法撤销：如果仍有需要的内容，请先在邮件客户端中保留一份副本。', // 9f06a276
    'mail.empty.confirmLabel': '移除所有邮件', // b0b5e518
    'mail.empty.progress': '正在清空 {name}', // 9c0b843e
    'mail.empty.done': '邮箱已清空。', // 790d4a9f
    'mail.empty.doneCount': '邮箱已清空：移除了{n}封邮件。', // 7d579883
    'mail.aliases.label': '同时接收：', // 1f68ad20
    'mail.aliases.add': '添加别名', // a0928815
    'opstep.mailEmpty.check': '正在检查邮箱', // 39e72d76
    'opstep.mailEmpty.empty': '正在移除 {name} 的邮件（Dovecot）', // 2e90df83
    'mail.sendingResumed': '因安全原因停止的发信功能已重新开放。', // 45f127dd
    'mail.sendingResumePending': '已解除安全停止；几分钟内会自动重新开放发信。', // 9a577e74
    'mail.sendingStillPaused.manager': '发信仍处于停止状态：它是手动停止的，更改密码不会重新开放。请停止它的管理员或代理商重新开放。', // cffce278
    'mail.sendingStillPaused.customer': '发信仍处于停止状态：您的服务商手动停止了它，更改密码不会重新开放。请您的服务商重新开放。', // 9d10aba8
    'mail.bulk.selected': '已选择{n}个', // 4e80dbea
    'mail.bulk.select': '选择 {name}', // cbe2f067
    'mail.bulk.selectAll': '选择所有邮箱', // bf3868ec
    'mail.bulk.limit': '更改发信限制', // 54833cd1
    'mail.bulk.empty': '清空', // c6c094bc
    'mail.bulk.delete': '删除', // e2d0a549
    'mail.bulk.apply': '应用于所选项', // 06b8aa60
    'mail.bulk.modeDefault': '默认', // 21b111cb
    'mail.bulk.modeCustom': '自定义', // 494ca78f
    'mail.bulk.modeUnlimited': '无限制', // f7fcff0d
    'mail.bulk.perHour': '每小时收件人数', // 1bf6de4e
    'mail.bulk.limitTitle': '更改{n}个邮箱的发信限制', // 185acd45
    'mail.bulk.limitConfirm': '将在托管套餐允许的范围内，依次更改所选{n}个邮箱的每小时发信限制。', // d0f11214
    'mail.bulk.limitStep': '正在更改 {name} 的限制', // de21d812
    'mail.bulk.emptyTitle': '清空{n}个邮箱', // b3039ec4
    'mail.bulk.emptyConfirm': '所选{n}个邮箱所有文件夹中的全部邮件将被永久移除。邮箱、密码、文件夹和设置会保留。此操作无法撤销。', // 49bd940a
    'mail.bulk.emptyStep': '正在清空 {name}', // 9c0b843e
    'mail.bulk.deleteTitle': '删除{n}个邮箱', // a8e46a43
    'mail.bulk.deleteConfirm': '将依次删除所选{n}个邮箱及其所有邮件。此操作无法撤销。', // 1ba6df0c
    'mail.bulk.deleteStep': '正在删除 {name}', // b8e18867
    'mail.bulk.done': '已完成{n}个邮箱。', // 85855c5f
    'mail.bulk.limitPending': '已保存；服务器会在下一轮检查时应用，5分钟之内。', // a4eaa2d0
    'mail.bulk.limitOff': '已保存；此服务器上的外发邮件限制已停用，因此会在管理员启用后应用。', // 4efce1d3
    'mail.bulk.limitUnknown': '已保存；服务器是否已采用尚不清楚。会在下一轮检查时重新应用，5分钟之内。', // 36beba5a
    'mail.bulk.limitRefused': '已保存，但服务器拒绝了新的限制；原因见邮件服务器设置。', // ec1192b8
    'mail.bulk.someRefused': '{done}个已完成，{refused}个被拒绝；每个被拒绝的项目在上方显示其原因。请解决问题，然后对这些项目重新运行。', // ddb85226
    'mail.bulk.notStarted': '未启动，因为未收到上一项的答复。', // f3cf6c8f
    'dashboard.audit.action.mail.domain.options': '更改了域名的邮件服务选项', // 5c0ed3b1
    'mailopt.title': '此域名的邮件服务', // 3f93d48c
    'mailopt.sendOnly': '仅发送：不接收其他服务器的邮件', // 40292f1d
    'mailopt.sendOnlyHint': '适用于在别处接收邮件的域名。其邮箱可继续发信，并保留已有的邮件。', // 7ab7afd7
    'mailopt.reply': '对此域名中不存在的地址的回复', // 9069a4bc
    'mailopt.replyPlaceholder': '留空：邮件服务器自己的回复（User unknown）', // 019c0273
    'mailopt.replyHint': '仅限普通英文字母、数字和标点，以便所有邮件服务器都能显示。发件人会随拒收通知收到它。', // 480ec409
    'mailopt.catchAll': '全收地址会接收发往未知地址的邮件，因此不会拒收任何邮件。要设置回复，请移除全收地址。', // 3e777d5d
    'mailopt.save': '保存', // 1509f561
    'mailopt.progress': '正在保存 {domain} 的邮件服务', // 767f420b
    'mailopt.saved': '已保存并生效。', // 4148d5e6
    'mailopt.reading': '正在读取邮件服务选项…', // 5c83c8dc
    'mailopt.failed': '无法读取邮件服务选项。', // 9a18526b
    'mailopt.preview.sendOnly': '其他服务器发往 {domain} 的邮件会被拒收（550）。该域名的 MX 记录在此处不再使用；请将其指向接收该域名邮件的服务器。', // da1c1f19
    'mailopt.preview.receives': '{domain} 在此服务器上接收邮件。', // abb175ff
    'mailopt.preview.reply': '发往该域名中不存在的地址的邮件会被拒收，回复为：“{reply}”', // 32583168
    'mailopt.preview.defaultReply': '发往未知地址的邮件会收到邮件服务器自己的回复。', // 36ece98f
    'mailopt.preview.kept': '不会删除任何邮箱、转发或邮件。', // 32252d4f
    'opstep.mailOptions.save': '正在保存选项', // 7f1feedc
    'opstep.mailOptions.apply': '正在写入 Postfix 的映射并重新加载 Postfix', // 3b7eb213
    'mailpolicy.connections': '单个服务器可同时保持的连接数', // 5ae95b6f
    'mailpolicy.connectionsHint': '限制单个发信服务器可同时保持打开的连接数（Postfix 的默认值为 50；0 表示无限制）。如果某台服务器向邮件服务器发起大量连接，请降低此值。', // 510a6bd5
    'mail.size.noLimit': '无限制', // f7fcff0d
    'mail.size.noLimitWarn': '如果没有限制，邮箱可能会不断增大，直到服务器磁盘空间已满，而磁盘空间已满会使所有域名的邮件停止。', // 4ff0dfd7
    'mail.size.invalid': '请输入以 GB 为单位的大小，例如 0.5、1、10 或 100（最大 1024）。', // 19a9e44c
    'mail.size.usedNoLimit': '{used}，无限制', // 367eff5f
    'err.MAILBOX_SIZE_ABOVE_PLAN': '此托管套餐允许的邮箱最大为 {limit}，因此未更改任何内容。请选择 {limit} 或更小的值，或向您的服务商或管理员申请更大的套餐。', // 85e9a916
    'err.MAILBOX_SIZE_ABOVE_PLAN.no_limit': '此托管套餐允许的邮箱最大为 {limit}，因此不能选择无大小限制的邮箱，未更改任何内容。请选择 {limit} 或更小的值，或联系您的服务商或管理员。', // a4f71c79
    'mail.row.copyMail': '复制其邮件…', // bbdf2cbf
    'err.MAIL_BACK_ACTIVE': '正在将邮件找回到 {address}，因此未删除任何内容。请先停止找回（该域名的“邮件”部分 → 邮件备份 → 找回邮件 → 停止），或等待其完成，然后再删除。', // 32b610a4
    'monitoring.subtitle': '处理器、内存、磁盘和负载。每个点为30秒的平均值；历史记录保留30天。', // 5c84b777
    'monitoring.cpu': '处理器', // 54aac653
    'monitoring.vcpu': '{n} vCPU', // 5d4694f1
    'monitoring.memory': '内存', // c3963aed
    'monitoring.disk': '磁盘空间（/）', // 69f76758
    'monitoring.load': '负载（1分钟）', // 299142cf
    'monitoring.range.1h': '1小时', // f8b8883f
    'monitoring.range.6h': '6小时', // 4105ae3b
    'monitoring.range.24h': '24小时', // f0514e8d
    'monitoring.range.7d': '7天', // 7f920bb6
    'monitoring.range.30d': '30天', // ffd72805
    'monitoring.pct': '{n}%', // e788d887
    'monitoring.highest': '最高 {value}', // bbccb543
    'monitoring.shortPeak': '短时峰值 {value}', // 9f32bebc
    'monitoring.cpuHint': '曲线是全部 {n} vCPU 的平均值。短时峰值是单独一秒内的最高值；短暂的峰值属于正常现象，其本身并不是问题。', // d86630fa
    'monitoring.empty': '尚无数据。第一个点会在面板启动约一分钟后出现。', // 3483e0b6
    'monitoring.checking': '正在读取已记录的测量值…', // 3df09bce
    'monitoring.unknown': '无法从服务器读取已记录的测量值，因此不显示图表。这并不表示没有任何记录。未更改任何内容。请重试。', // 47c088d6
    'dashboard.audit.action.monitoring.alerts.settings': '更改了监控提醒设置', // dcdc4568
    'dashboard.audit.action.notifications.preferences': '更改了自己通过邮件接收的通知', // a7515184
    'dashboard.audit.action.notifications.settings': '更改了服务器范围的通知设置', // 4524a253
    'err.POSTGRESQL_PUBLIC_FAILED.refused': '数据库服务器拒绝了该操作。未更改任何内容。', // 800d7eee
    'err.POSTGRESQL_PUBLIC_FAILED.in_use': '数据库正在使用中：数据库服务器未及时授予所需的锁。未更改任何内容。请在占用它的连接结束后重试。', // 539795b7
    'err.POSTGRESQL_PUBLIC_FAILED.timeout': '数据库服务器耗时过长，已停止该操作。未更改任何内容。请重试。', // 37124df8
    'err.POSTGRESQL_PUBLIC_FAILED.connection': '与数据库服务器的连接已断开。未更改任何内容。请检查 PostgreSQL 是否正在运行，然后重试。', // 61e4ca51
    'err.POSTGRESQL_PUBLIC_FAILED.rights': '数据库服务器不允许该操作：缺少一项权限。未更改任何内容。', // 5cbecbfd
    'err.POSTGRESQL_PUBLIC_FAILED.missing': '该操作指明的某项内容在数据库服务器上不存在（用户或角色）。未更改任何内容。', // b954962d
    'pgpub.end.closed': '{name} 已不对其他账户开放', // 70d8b0ac
    'pgpub.end.notClosed': '{name} 未对其他账户关闭', // 752742fd
    'pgpub.end.unknown': '{name} 是否已对其他账户关闭尚不清楚', // 2b9634ae
    'pgpub.undo.end.opened': '{name} 已重新对所有账户开放', // 2693876c
    'pgpub.undo.end.notOpened': '{name} 未重新开放', // 8a23b724
    'pgpub.undo.end.unknown': '{name} 是否已重新开放尚不清楚', // 08383079
    'pgpub.step.notDone': '未执行；未更改任何内容', // b9b5436d
    'pgpub.step.unknown': '结果尚未确认；未重新发送', // ebfcb7ec
    'pgpub.why.server.in_use': '数据库正在使用中，数据库服务器未及时授予锁；未更改任何内容：“{detail}”', // d60622cf
    'pgpub.why.server.timeout': '数据库服务器耗时过长，已停止该操作；未更改任何内容：“{detail}”', // 3af1939d
    'pgpub.why.server.connection': '与数据库服务器的连接已断开；未更改任何内容：“{detail}”', // 43599888
    'pgpub.why.server.rights': '数据库服务器不允许该操作（缺少一项权限）；未更改任何内容：“{detail}”', // 583c4e41
    'pgpub.why.server.missing': '该操作指明的某项内容在数据库服务器上不存在；未更改任何内容：“{detail}”', // 5f9780ce
    'pnow.webmail_local_server.title': '网页邮箱的本地服务器仍向此服务器的所有账户提供 Roundcube 的文件', // 79b34a15
    'pnow.webmail_local_server.kept': '其 Web 服务器文件被手动更改过，因此 CelikPanel 将其保留，并将新文本放在旁边：{other}。在该文件包含新文本之前，此服务器的任何账户都可以通过本地套接字读取 Roundcube 文件夹中的文件并运行其中的 PHP（无法从网络进行）。请服务器所有者用该文本覆盖该文件，并重新加载 nginx（sudo nginx -t，然后 sudo systemctl reload nginx）。该文件包含相应规则后，此提示会自动消失。', // 7c3ae386
    'pnow.webmail_local_server.kept_no_text': '其 Web 服务器文件 {other} 被手动更改过，因此 CelikPanel 将其保留。在该文件更改之前，此服务器的任何账户都可以通过本地套接字读取 Roundcube 文件夹中的文件并运行其中的 PHP（无法从网络进行）。请服务器所有者将 CelikPanel 的规则写入其中：只有 /webmail/、/webmail/index.php 和 /webmail/skins/ 下的样式表会响应，其他内容一律返回未找到；然后运行 sudo nginx -t 和 sudo systemctl reload nginx。该文件包含这些规则后，此提示会自动消失。', // bbcba7f5
    'pnow.webmail_local_server.refused': '由于 Web 服务器的配置测试在 {other} 中失败，其新文本已撤回，恢复原状。在新文本写入之前，此服务器的任何账户都可以通过本地套接字读取 Roundcube 文件夹中的文件并运行其中的 PHP（无法从网络进行）。请服务器所有者更正测试指出的问题，然后重启 Agent（sudo systemctl restart celikpanel-agent）：CelikPanel 会在启动时写入新文本，此提示会自动消失。', // d9aeb3dd
    'pnow.webmail_local_server.refused_unnamed': 'CelikPanel 无法重写其文件。原因见 Agent 日志（sudo journalctl -u celikpanel-agent，含有“local server kept in its earlier form”的那一行）；例如 Web 服务器未在运行（sudo systemctl status nginx）。在文件写入之前，此服务器的任何账户都可以通过本地套接字读取 Roundcube 文件夹中的文件并运行其中的 PHP（无法从网络进行）。请服务器所有者消除该原因，然后重启 Agent（sudo systemctl restart celikpanel-agent）：CelikPanel 会在启动时写入新文本，此提示会自动消失。', // ce8ab1a3
    'pnow.service_operation_unsettled.title': '无法记录一项服务器更改', // 61f71095
    'pnow.service_operation_unsettled.body': '面板无法记录一项更改的结束（{name}），因此会拒绝其他组件和初始设置更改。请服务器所有者先检查服务器 Agent（sudo systemctl status celikpanel-agent；如已停止，请启动它），然后运行 sudo systemctl restart celikpanel-panel：只会重启面板的 Web 进程（网站、邮件和 DNS 继续运行）。面板启动时会读取已完成的内容：网页邮箱的更新或地址只会读取；安装、移除或邮件方案会从头再运行一次，并依赖其步骤可以安全重复。之后此提示会自动消失。', // a659012e
    'pnow.service_operation_unsettled.action': '打开组件', // 6e8e28b3
    'err.HOSTNAME_NOT_AVAILABLE': '无法在此添加 {name}：此名称、其上级名称或其下级名称已在此服务器上使用，或由此服务器保留。未更改任何内容。如果该名称属于您，请服务器管理员进行检查。您自己域名的子域名始终可以添加。', // 1af80a72
    'err.HOSTNAME_NOT_AVAILABLE.own_name': '您已拥有 {name}：它是您的域名之一、其 www 或邮件名称，或别名。未更改任何内容。', // a85823b4
    'err.HOSTNAME_NOT_AVAILABLE.other_account': '{name} 与账户 {holder} 的 {other} 冲突：客户或代理商的订阅绝不能持有与其他账户的名称相同，或位于其上级或下级的名称。未更改任何内容。请将其添加到持有 {other} 的账户，或您自己的订阅。', // ebf20682
    'err.HOSTNAME_NOT_AVAILABLE.server_name': '{name} 与 {other} 冲突，后者是此服务器自己的名称之一：只有管理员自己的订阅才能持有它。未更改任何内容。', // 6fee690d
    'err.HOSTNAME_NOT_AVAILABLE.remote_zone': '{name} 与 {other} 冲突，后者是此服务器为已连接的服务器发布的区域。未更改任何内容。请在发布该区域的服务器上使用它。', // 0b324c7f
    'err.HOSTNAME_NOT_AVAILABLE.account_taken': '{name} 的网站将以系统账户 {account} 运行，而该账户已属于其他网站或系统。未更改任何内容。请选择其他名称，或先移除使用该账户的内容。', // cbf897e5
    'err.HOSTNAME_NOT_AVAILABLE.site_folder_left': '刚才无法添加 {name}；未更改任何内容。请服务器管理员解决此问题，然后重新添加该名称。', // cf849f8b
    'err.HOSTNAME_NOT_AVAILABLE.site_folder_left_admin': '无法添加 {name}：服务器上仍有使用此名称的旧网站的内容（{folder}）；未更改任何内容。请将仍需要的内容移到别处，移除它，然后重新添加该名称。', // c2f1c089
    'err.APP_PORT_NOT_ALLOWED': '此端口不能作为该网站的应用端口。Node.js 网站使用 {min} 到 {max} 之间的空闲端口，且该端口未被此服务器的其他网站或服务使用。未更改任何内容。请将端口留空，面板会选择一个空闲端口。', // 174f03e6
    'err.APP_NO_FREE_PORT': '未更改任何内容：此服务器上没有可供 Node.js 网站使用的空闲端口。请服务器管理员移除不用的网站或程序，并在“当前问题”中查看程序占用了不属于自己的端口的网站。然后重新保存。', // 3ce52dae
    'nginxdh.title': '访问没有网站的名称的访客', // 22ea8a22
    'nginxdh.checking': '正在检查此服务器如何应答通过 HTTPS 访问没有网站的名称的访客…', // 6542e252
    'nginxdh.unknownRead': '无法从服务器读取此信息，因此不显示。这并不表示有任何问题。未更改任何内容。请重试。', // 0c232d51
    'nginxdh.label.who': '由谁处理', // 15f513fc
    'nginxdh.label.next': '该怎么做', // f47f1edc
    'nginxdh.label.then': '后续如何进行', // 8f9b77e6
    'nginxdh.nobody': '无需任何人处理。您无需任何操作。', // d04e24c6
    'nginxdh.active.head': '受保护', // b0ed2633
    'nginxdh.active.reject': '如果有人通过 HTTPS 以此处没有网站的名称（或直接以其 IP 地址）打开此服务器，会在显示任何证书之前被拒绝，因此绝不会看到您任何网站的名称。', // 660c0c75
    'nginxdh.active.placeholder': '如果有人通过 HTTPS 以此处没有网站的名称（或直接以其 IP 地址）打开此服务器，会收到一个不含任何网站名称的占位证书，然后连接会关闭。其浏览器会显示警告，但不会泄露您任何网站的名称。（要在出示证书之前拒绝访客，需要 nginx 1.19.4 或更高版本；此服务器上的 nginx 较旧，或无法读取其版本。）', // 12e90e4e
    'nginxdh.not_needed.head': '暂不需要', // f3ad7cf4
    'nginxdh.not_needed.reason': '此服务器上还没有网站使用 HTTPS，因此没有需要保护的内容。', // 5c88d1ba
    'nginxdh.not_needed.then': '网站获得证书时，CelikPanel 会自动进行此设置。', // f5abfe86
    'nginxdh.pending.head': '尚未设置', // 1a57d290
    'nginxdh.pending.reason': '此处有网站使用 HTTPS，但此保护尚未就位。在就位之前，如果有人以此处没有网站的名称打开此服务器，会看到您某个网站的证书：其浏览器会发出警告，且该网站的名称可见。', // 08ac08d9
    'nginxdh.pending.who': '您（服务器管理员），在此页面上。', // e7c361f6
    'nginxdh.pending.next': '点击“立即设置”。', // 938ee4f2
    'nginxdh.pending.then': 'CelikPanel 会添加一个 nginx 文件，由 nginx 检查它，然后重新加载 nginx。如果 nginx 不接受它，则不会有任何更改，并在此显示原因。下次网站的 Web 服务器设置更改时，CelikPanel 也会自动执行此操作。', // 2bb39cdc
    'nginxdh.failed.head': '设置失败', // 7a6276f4
    'nginxdh.failed.reason': '上次尝试未成功，因此此保护尚未就位。nginx 继续以原有设置运行；未更改其他内容。报告的内容：', // b1cc161b
    'nginxdh.failed.who': '服务器管理员。', // 914b0406
    'nginxdh.failed.next': '请解决上方报告的问题（在服务器上，命令 sudo nginx -t 会显示相同的消息），然后点击“重试”。', // c6598f7d
    'nginxdh.failed.then': '每次您点击该按钮时，CelikPanel 会尝试一次，并在此显示结果。', // 1d13ee87
    'nginxdh.owner_default.head': '使用您自己的设置', // 7dbc473d
    'nginxdh.owner_default.reason': '文件 {file} 已将其中一个服务器设为 HTTPS 的默认服务器，因此 CelikPanel 不会添加自己的（nginx 不能有两个）。访问未知名称的访客看到什么，由您的服务器决定。', // 29048b2d
    'nginxdh.owner_default.who': '如果这符合您的意愿，则无需任何人处理。', // 6e63f1ac
    'nginxdh.owner_default.next': '如需改用 CelikPanel 的保护，请从该文件的端口 443 各行中移除“default_server”，重新加载 nginx，然后在此点击“重新检查”。', // a6e5a4e7
    'nginxdh.owner_file.head': '已保留您的文件版本', // 297436cb
    'nginxdh.owner_file.reason': '文件 {file} 在服务器上被更改或替换过，因此 CelikPanel 完全保持其原样，绝不会覆盖它。nginx 使用其中的内容。', // 3cf36fe9
    'nginxdh.owner_file.who': '如果这符合您的意愿，则无需任何人处理。', // 6e63f1ac
    'nginxdh.owner_file.next': '要恢复 CelikPanel 的版本，请在服务器上删除该文件，在此点击“重新检查”，然后点击“立即设置”。', // 46a4731f
    'nginxdh.unknown.head': '目前尚不清楚', // 2f19e7ba
    'nginxdh.unknown.reason': 'CelikPanel 无法读取 nginx 的设置，因此无法判断此保护是否已就位。仅凭这一点并不表示有任何故障。报告的内容：', // 1a7a3611
    'nginxdh.unknown.who': '服务器管理员。', // 914b0406
    'nginxdh.unknown.next': '请在服务器上运行 sudo nginx -t。如果报告错误，请先修复其中指出的文件。然后点击“重新检查”。', // 35dbb200
    'nginxdh.unknown.then': '检查只读取，不会更改任何内容。', // 38694bdf
    'nginxdh.setup': '立即设置', // 1bce9df9
    'nginxdh.retry': '重试', // d8b8392e
    'nginxdh.running': '正在设置…', // c894bba9
    'nginxdh.check': '重新检查', // fb7099ad
    'nginxdh.version': 'nginx {version}', // f668d574
    'nginxdh.versionUnknown': 'nginx 版本尚不清楚', // 771d3d2f
    'nginxdh.lastAttempt': '上次尝试：{time}', // 4ef648c2
    'nodesandbox.title': '网站沙箱中的 Node.js 网站', // 85f77bd7
    'nodesandbox.full': '此服务器强制执行完整的网站沙箱（systemd {systemd}）。', // 78aca264
    'nodesandbox.reduced': '此服务器强制执行精简的网站沙箱（systemd {systemd}）。此处未强制执行：', // 075204f0
    'nodesandbox.inside': '有{count}个 Node.js 网站在网站沙箱中运行：每个网站只能写入自己的文件夹，只能看到自己的 Node.js 版本，只能打开自己的端口。', // fc251647
    'nodesandbox.insideMail': '它们不能通过端口 25 发送邮件；其邮件可以通过端口 465 或 587 发往外部邮件服务商，或在 CelikPanel 向网站开放时发往此服务器自己的邮件服务。', // 881dfc22
    'nodesandbox.insideOwnerFile': '服务器所有者为邮件屏蔽保留了自己的文件；它们可以访问哪些邮件端口由该文件决定。', // 6a099ee7
    'nodesandbox.needs': '仍有{count}个 Node.js 网站在早期版本的保护下运行（{running}个正在运行）。在您将其纳入沙箱之前，不会有任何变化。', // ac03c48a
    'nodesandbox.move': '将{count}个网站纳入沙箱', // bce3e6f1
    'nodesandbox.confirmTitle': '将{count}个 Node.js 网站纳入网站沙箱？', // f5cd8817
    'nodesandbox.confirmBody': '逐个网站进行：每个正在运行的应用会在沙箱中重启一次，且必须在其端口上响应；如果没有响应，或无法证实沙箱有效，会将之前的单元文件放回原处并重新启动。已停止的应用会获得新的单元文件，并保持停止。在服务器上更改过的单元文件会保留。', // b2f31050
    'nodesandbox.confirm': '纳入沙箱', // 77000c6c
    'nodesandbox.progress': '正在将 Node.js 网站纳入网站沙箱', // de2b6b63
    'nodesandbox.step': '正在逐个纳入网站并逐一证实', // c7e91b49
    'nodesandbox.done': '已纳入并证实{moved}个正在运行的网站；{rewritten}个已停止的网站获得了新的单元文件。', // 3b70dd43
    'nodesandbox.putBack': '由于证实失败，以下网站保留在之前的保护下，并重新以之前的单元文件运行：{sites}。请网站所有者让应用只监听自己的端口，并只在自己的文件夹内写入；然后重新纳入。', // 02fadb77
    'nodesandbox.skipped': '未纳入，未更改任何内容：{sites}。', // 1949711c
    'nodesandbox.edited': '以下网站在服务器上被更改过，已保持原样且未纳入：{sites}。要将其纳入，请将您自己的设置移到该单元的附加配置文件夹（或在网站的配置文件页面恢复 CelikPanel 的文本）。', // 425b37ea
    'nodesandbox.shared': '以下网站以共用的 Web 账户运行，因此尚无法纳入：{sites}。请先在每个网站的“网站”部分使用“以网站自己的用户运行”。', // d56f28e5
    'nodesandbox.unknown': '无法从服务器读取网站沙箱的状态。打开此页面时会重新读取。', // 1b4b3075
    'nodesandbox.busy': '正在将 Node.js 网站纳入沙箱。此页面会自动更新。', // e7d5b17e
    'nodesandbox.lost': '未收到答复。请再次点击该按钮：同一请求会返回第一次的答复，不会重复执行任何操作。', // b8ae6d90
    'nodesandbox.why.not_running': '未在沙箱中运行', // ab8cedaa
    'nodesandbox.why.not_listening': '未在其端口上响应', // d901a602
    'nodesandbox.why.listens_elsewhere': '监听了其他端口或公共地址', // 1c81f233
    'nodesandbox.why.port_taken': '其端口被其他程序占用', // 81293b2d
    'nodesandbox.why.property_mismatch': 'systemd 未应用沙箱（可能有附加配置文件？）', // 26d4f2d4
    'nodesandbox.why.unit_edited': '其单元文件在服务器上被更改过', // 5a01de27
    'nodesandbox.why.shared_account': '以共用的 Web 账户运行', // 0dd11ed2
    'nodesandbox.why.app_folder_not_real': '其文件夹是链接，或包含链接', // c7fcd699
    'nodesandbox.why.app_folder_not_owned': '其文件夹属于其他账户', // 13c84ef0
    'nodesandbox.why.agent_unreachable': '服务器没有响应', // c03b25bd
    'nodesandbox.why.other': '请查看审计日志', // 0a2af7ae
    'nodesandbox.site.earlier': '此应用在早期版本的保护下运行。管理员可在“组件 → Node.js”中将其纳入网站沙箱；届时它会重启一次。', // 22425ae2
    'nodesandbox.site.inside': '在网站沙箱中运行：只写入此网站的文件夹，只打开自己的端口。', // 4322c3fb
    'nodesandbox.install': '安装软件包并构建', // 17e6e294
    'nodesandbox.installTitle': '安装 {site} 的软件包？', // 55891159
    'nodesandbox.installBody': 'npm 会安装 package.json 指明的内容（如果有 package-lock.json，则完全按其指明的内容安装），然后运行项目的构建脚本（如果有）。它以网站自己的账户在网站沙箱中运行。正在运行的应用不会改变：之后请重启应用以使用新的软件包。', // 0f2e61b0
    'nodesandbox.installConfirm': '安装', // 569ca49f
    'nodesandbox.installProgress': '正在安装 {site} 的软件包', // 2a14d22e
    'nodesandbox.installStep': '在网站沙箱中运行 npm install 和构建', // c7e4e4c7
    'nodesandbox.installDone': '软件包已安装。请重启应用以使用它们。', // d774fa58
    'nodesandbox.reason.install_failed': 'npm 因错误结束；最后几行输出显示在上方。请更正项目，然后重新安装。', // 2649d38d
    'nodesandbox.reason.install_lost': '该安装步骤已不在服务器上（运行期间服务器重启）。请重新安装。', // 8bb85cd2
    'nodesandbox.reason.earlier_release': '软件包只能在网站沙箱中安装，而此应用仍在早期版本的保护下运行。请管理员在“组件 → Node.js”中将其纳入沙箱，然后重新安装。', // 2ea754bb
    'nodesandbox.reason.package_json_missing': '网站的文件夹中没有 package.json。请使用文件管理器或 SFTP 上传项目，然后重新安装。', // 023aaa04
    'nodesandbox.reason.package_json_not_file': '网站文件夹中的 package.json 是链接或文件夹。请将真实文件放在那里，然后重新安装。', // 8890d4cf
    'nodesandbox.reason.node_missing': '此服务器上未安装该网站的 Node.js 版本。请管理员在“组件 → Node.js”中安装它。', // ae2c0523
    'nodesandbox.reason.install_running': '此网站的一个安装步骤仍在运行。此处会跟踪其进展，直到结束。', // c302346d
    'nodesandbox.reason.app_folder_not_real': '网站的文件夹是链接，或包含链接。请恢复真实文件夹，然后重新安装。', // 1840e047
    'nodesandbox.reason.app_folder_not_owned': '网站的文件夹属于其他账户。请管理员将其归还给网站的账户，然后重新安装。', // 0bd3ce1e
    'nodesandbox.reason.unknown': '服务器未说明安装步骤的结果（{detail}）。请稍后重新读取状态；没有重复启动任何操作。', // 67befe85
    'dashboard.audit.action.site.node_sandbox_refresh': '将 Node.js 网站纳入了网站沙箱（{target}）', // 98095e44
    'dashboard.audit.action.site.node_install': '安装了 Node.js 网站的软件包（{target}）', // 8cc28e0b
    'err.node_signature_unreachable': '未安装 Node.js：无法从 nodejs.org 获取其下载文件或用于证明它的签名，因此未更改任何内容。这通常是网络问题：请检查此服务器能否访问 nodejs.org，然后重试。', // 35097e76
    'err.node_signature_refused': '未安装 Node.js：其校验和列表的签名有误，或由此面板不认识的密钥签署，因此未更改任何内容。请勿从其他来源安装 Node.js。如果 Node.js 新增了发布者，CelikPanel 的更新会带来新密钥。', // facb993d
    'err.node_archive_unverified': '未安装 Node.js：下载的压缩包与 Node.js 签署的校验和列表不符，该列表中没有它，或下载的文件大于 Node.js 发布的任何文件，因此未更改任何内容。请稍后重试；如果再次发生，请勿从其他来源安装 Node.js。', // cac13e01
    'opstep.stoppedHere': '在此步骤停止。其后的步骤未运行。', // 2b57ff00
    'opstep.stoppedBeforeChange': '在更改任何内容之前，于此项检查停止。', // c5d3b154
    'opstep.stepUnknown': '此步骤是否已完成尚不清楚。', // 8a165ccc
    'opstep.unread': '服务器已有一分钟没有就此更改作出答复，因此其结果尚不清楚。未重新发送任何内容。重试之前，请重新加载页面并检查当前状态。', // d259e265
    'opstep.gone': '服务器已不再保留此更改的记录，因此其结果尚不清楚。未重新发送任何内容。请在此页面检查当前状态。', // fe32e64a
    'opstep.interrupted': '此更改运行期间 CelikPanel 重启，因此它是否已完成尚不清楚。它不会自动重新运行。请在此页面检查当前状态，仅在缺少该更改时才重新进行。', // e2c11c39
    'opstep.refusedNotKept': '该更改因错误结束，错误文本未保留。未重新发送任何内容。请在此页面检查当前状态，然后重试。', // 0be81261
    'opstep.ssl.title': '正在为 {name} 获取证书', // 92bf70b4
    'opstep.ssl.check': '正在检查请求', // b33e289f
    'opstep.ssl.dns_check': '正在检查 {name} 是否指向此服务器', // 7d9e1296
    'opstep.ssl.prepare_validation': '正在为颁发机构的检查准备 Web 服务器', // 6f9d2879
    'opstep.ssl.acme': '正在向 {authority} 提出请求并证明对该域名的控制权', // c2c1eef0
    'opstep.ssl.acmeNote': '通常不到一分钟：颁发机构会访问网站进行检查。', // 6597d0d1
    'opstep.ssl.verify': '正在检查新证书', // d969af3f
    'opstep.ssl.install': '正在安装证书', // 64b19d3c
    'opstep.ssl.reload': '正在重新加载 Web 服务器', // 435e85d8
    'opstep.ssl.mail': '正在将邮件加密切换到新证书', // 72e9fedc
    'opstep.restore.title': '正在还原 {name}', // fd311a31
    'opstep.restore.check': '正在检查磁盘空间限制', // 5637fff4
    'opstep.restore.inspect': '正在读取备份并检查能否安全还原', // 4804fcbc
    'opstep.restore.restore': '正在放回文件和数据库', // 30cae242
    'opstep.restore.restoreNote': '大型网站可能需要几分钟。您无需任何操作。', // d6d6b455
    'opstep.restore.programStop': '正在停止网站的程序', // e9a0f32b
    'opstep.restore.programStart': '正在重新启动程序并等待其响应', // 3ebc58bd
    'opstep.restore.finish': '正在收尾', // 0052205c
    'opstep.backup.title': '正在备份 {name}', // 7f7afcdb
    'opstep.backup.check': '正在检查磁盘空间限制', // 5637fff4
    'opstep.backup.create': '正在创建备份', // 5ba84ce1
    'opstep.backup.createNote': '大型网站可能需要几分钟。您无需任何操作。', // d6d6b455
    'opstep.backup.finish': '正在收尾', // 0052205c
    'opstep.php.title': '正在将 {name} 更改为 PHP {version}', // 86a43ea6
    'opstep.php.check': '正在检查 PHP {version} 是否可用', // 0637e06a
    'opstep.php.pool': '正在将网站切换到 PHP {version}', // 19538f92
    'opstep.php.save': '正在保存更改', // 883afbfe
    'opstep.php.web_server': '正在将 Web 服务器指向 PHP {version} 并重新加载', // 13f27744
    'opstep.app.title': '正在安装 {name}', // cdcbe249
    'opstep.app.check': '正在检查 {name} 所需的内容', // 22765de3
    'opstep.app.database': '正在创建数据库', // dcc25ab7
    'opstep.app.files': '正在下载 {name}，检查并放置文件', // d032b9db
    'opstep.app.setup': '{name} 正在进行自身设置', // 243b6963
    'opstep.app.finish': '正在收尾', // 0052205c
    'opstep.app.reloadedNote': '打开页面时此安装已在运行；此处会跟踪其进展。', // 7d5988f4
    'opstep.wp.start': '正在发送请求', // b0a31919
    'opstep.wp.queued': '正在等待此服务器上的另一项 WordPress 任务完成', // 6f348e34
    'opstep.wp.backing_up': '正在先备份网站', // fc661c23
    'opstep.wp.updating': '正在更新 WordPress', // b2b3c69c
    'opstep.wp.cloning': '正在将网站复制到 {target}', // 4f267532
    'opstep.wp.restoring': '更新未通过检查：正在恢复备份', // 724bfb45
    'opstep.wp.finish': '正在检查结果', // 60745a88
    'opstep.common.reload': '正在重新加载 Web 服务器', // 435e85d8
    'opstep.common.mail': '正在更新邮件加密', // 546e47ed
    'opstep.common.records': '正在更新 CelikPanel 的记录', // 87ec27ec
    'opstep.sslUpload.validate': '正在检查证书及其密钥和证书链', // c9566502
    'opstep.sslUpload.install': '正在将证书保存到服务器', // c28dffbf
    'opstep.sslRemove.detach': '正在从网站移除证书', // ba980726
    'opstep.mailCert.title': '正在更改 {name} 的邮件加密', // 1c42cab7
    'opstep.mailCert.check': '正在检查证书是否涵盖 mail.{name}', // 8916b6ed
    'opstep.mailCert.mail_tls': '正在设置邮件加密并重新加载邮件服务器', // 8724c34f
    'opstep.mailCert.tlsa': '正在更新 DNS 中的 TLSA 记录', // d074c31d
    'opstep.dns.saveTitle': '正在保存 {name} 的 DNS 记录', // 3d3f0381
    'opstep.dns.deleteTitle': '正在删除 {name} 的 DNS 记录', // 1e12cdfa
    'opstep.dns.check': '正在检查记录', // 26658646
    'opstep.dns.save': '正在保存记录', // a0b288ad
    'opstep.dns.publish': '正在将区域发布到 DNS 服务器', // 1543a746
    'opstep.pdns.title': '正在修复 PowerDNS', // 17567f07
    'opstep.pdns.check': '正在检查 DNS 是否空闲，可以进行修复', // 07686abc
    'opstep.pdns.configure': '正在修复 PowerDNS 的配置', // 7d9fe1aa
    'opstep.pdns.sync': '正在重新发布所有区域', // 7cad708d
    'opstep.phpIni.title': '正在应用 PHP {version} 的 php.ini', // 145c3e92
    'opstep.phpIni.check': '正在检查设置', // cd0440fd
    'opstep.phpIni.apply': '正在写入 php.ini 并重新加载 PHP {version}', // 5f5f8496
    'opstep.hosting.title': '正在更改 {name} 的托管类型', // 6a7c7075
    'opstep.hosting.check': '正在检查新的托管类型', // 4a10b7fd
    'opstep.hosting.switch': '正在切换网站并重新加载 Web 服务器', // 8dcb57cb
    'opstep.service.check': '正在检查请求', // b33e289f
    'opstep.service.start': '正在启动 {name} 并检查其是否运行', // 419b41f6
    'opstep.service.stop': '正在停止 {name} 并检查其是否已停止', // 191f6af2
    'opstep.service.restart': '正在重启 {name} 并检查其是否运行', // bfebe904
    'opstep.service.refresh': '正在重新读取组件的状态', // f324fea0
    'opstep.malware.check': '正在检查发现的项目', // 4818e927
    'opstep.malware.quarantine': '正在将文件移到隔离区', // 000abea7
    'opstep.malware.restore': '正在将文件放回原处', // 11e1046c
    'opstep.malware.delete': '正在删除已隔离的文件', // 1673e91c
    'opstep.malware.save': '正在记录结果', // 5274a596
    'opstep.dbDelete.check': '正在检查数据库', // be13860b
    'opstep.dbDelete.delete': '正在数据库服务器上删除 {name}', // aac03cdf
    'opstep.adminRemove.check': '正在检查 CelikPanel 的账户', // c895b687
    'opstep.adminRemove.remove': '正在从数据库服务器移除 CelikPanel 的账户', // d226ddb7
    'opstep.userDelete.delete': '正在检查 {name} 是否不拥有任何内容，并删除该账户', // 4b98ad6d
    'services.operation.phase.settling_contact': '面板无法在其 Agent 上记录此更改的结束；该更改可能仍在服务器上运行。面板正在读取服务器执行了什么。您无需任何操作：此过程会自动结束。之后，网页邮箱的更新或地址只会读取；安装、移除或邮件方案会在第一次运行结束后从头再运行一次，并依赖其步骤可以安全重复，因此可能还需要同样长的时间。', // 1e8f9914
    'services.operation.phase.settling_recording': '该更改已在服务器上结束。面板正在读取其执行了什么并记录结果：网页邮箱的更新或地址只会读取；安装、移除或邮件方案会从头再运行一次，并依赖其步骤可以安全重复，因此可能还需要同样长的时间。您无需任何操作。', // 0bfd7b3f
    'services.operation.phase.unsettled': '面板无法记录此更改的结束，因此其他组件和初始设置更改正在等待。服务器所有者（您）：请先使用 sudo systemctl status celikpanel-agent 检查服务器 Agent，如已停止，请启动它（sudo systemctl start celikpanel-agent）；然后运行 sudo systemctl restart celikpanel-panel。只会重启面板的 Web 进程（网站、邮件和 DNS 继续运行）。面板启动时会读取已完成的内容：网页邮箱的更新或地址只会读取；安装、移除或邮件方案会从头再运行一次，并依赖其步骤可以安全重复。', // 5e79bcdb
    'opstep.mailPolicy.repair': '正在提高 Postfix 的邮箱文件大小限制并重新加载 Postfix', // d3e248c3
    'life.choice.title': '自动或手动更新', // 2bfc47cf
    'life.choice.intro': '由您决定此服务器如何获得操作系统更新。该设置是 apt 自己的设置，保存在服务器上的一个文件中。即使停止或移除 CelikPanel，它也继续有效。', // cf20ebd2
    'life.choice.now.auto': '目前：自动。', // 747ce394
    'life.choice.now.manual': '目前：手动。', // ccc5ae7a
    'life.choice.now.notInstalled': '目前：手动。自动更新需要 unattended-upgrades 软件包，而该软件包未安装。', // dc6e9b38
    'life.choice.now.unknown': '目前：尚不清楚，因为无法读取系统。未更改任何内容。', // 3caf35d3
    'life.choice.auto.means': '自动：系统每天安装 unattended-upgrades 设置为获取的更新，默认为安全更新。在此服务器上，它获取：{origins}。它不会自动重启服务器，也不会安装程序的新主版本。', // 67b0140b
    'life.choice.auto.meansDefault': '自动：系统每天安装 unattended-upgrades 设置为获取的更新，默认为安全更新。它不会自动重启服务器，也不会安装程序的新主版本。', // 3422001e
    'life.choice.manual.means': '手动：不会自动安装任何内容。软件包列表仍会每天刷新，以便 CelikPanel 统计等待的更新。您可在自己选择的时间，在服务器上使用 {command} 安装更新。', // 30c65bc8
    'life.choice.major': '程序的新主版本（例如 PostgreSQL 16 之后的 17，或 PHP 8.4 之后的 8.5）不是更新。它是一个独立的程序，由您在自己决定的时间安装并切换。', // bc642452
    'life.choice.switch.auto': '切换到自动…', // b5411112
    'life.choice.switch.manual': '切换到手动…', // f58bf931
    'life.choice.state.panel': '该设置位于 {path}，由 CelikPanel 写入。', // bdd3078e
    'life.choice.state.stock': '该设置位于 {path}，保持系统写入时的内容。', // 16ff1e6d
    'life.choice.state.absent': '尚无 {path}。在写入选择之前，apt 使用其自身的默认值。', // 67b2f611
    'life.choice.state.legacy': '该设置位于 {legacy}，由 CelikPanel 安装程序写入。在此选择会写入 {path} 并移除该文件，因为它会覆盖新文件的设置。', // 6e619be0
    'life.choice.state.edited': '已由所有者更改：您自己编辑了 {path}。上方的内容显示 apt 目前的行为。除非您在阅读后确认，否则 CelikPanel 不会覆盖您的文件。', // 6da8ebbd
    'life.choice.state.unreadable': '{path} 不是普通文件（例如是链接），因此 CelikPanel 不会更改它。请在服务器上手动更改该设置。', // 83107fe2
    'life.choice.state.legacyEdited': '您自己更改了 {legacy}，且它优先于 {path}。CelikPanel 保持其原样。', // cc056896
    'life.choice.state.overridden': '另一个配置文件覆盖了 {path} 的设置：apt 使用的值与此文件中的值不同。请服务器管理员使用 {command} 查找它。', // 85dac175
    'life.choice.timer.masked': 'apt 的更新定时器已被屏蔽（masked），这表示它是有意关闭的。CelikPanel 不会解除屏蔽。要允许自动更新，请服务器管理员运行 {command}，然后重新选择自动。', // 4e9d4bbe
    'life.choice.timer.disabled': 'apt 的更新定时器已停用。在此选择自动会启用它。', // c2f9824e
    'life.choice.dialog.title.auto': '切换到自动更新？', // a469a201
    'life.choice.dialog.title.manual': '切换到手动更新？', // 8be41a9a
    'life.choice.dialog.body.auto': 'CelikPanel 只写入这一个 apt 文件。此后系统每天自动安装更新。现在不会安装任何内容，也不会重启任何服务。', // 9509be9d
    'life.choice.dialog.body.manual': 'CelikPanel 只写入这一个 apt 文件。此后系统不会自动安装任何内容。已安装的内容会保留。不会移除任何内容，也不会重启任何服务。', // 701c0055
    'life.choice.dialog.current': '当前文件：', // e6cedee5
    'life.choice.dialog.currentNone': '该文件尚不存在。', // bd03ade1
    'life.choice.dialog.after': '更改后的文件：', // 92e50766
    'life.choice.dialog.ownerWarn': '此文件包含您自己的文本。替换它会移除这些文本。', // 244f83c5
    'life.choice.dialog.ownerConfirm': '我已阅读上方我的文件，并同意替换它。', // c4599373
    'life.choice.dialog.undo': '要撤销，请在此选择另一个选项，或手动编辑该文件。无论哪种方式，apt 都会继续工作。', // cabb7a52
    'life.choice.dialog.confirm': '写入文件', // 531193a7
    'life.choice.dialog.writing': '正在写入…', // e52fe93b
    'life.choice.dialog.wait': '这需要几秒钟。您无需任何操作；结果会显示在此处。', // 217a348b
    'life.choice.result.auto': '自动更新已启用。apt 自行从 {path} 读取该设置。', // 915d2b2d
    'life.choice.result.manual': '已设置为手动更新。系统不会自动安装任何内容。', // b50ce688
    'life.choice.result.timers': 'apt 的定时器 {units} 之前已停用，现已启用。', // d2bffd24
    'life.choice.result.legacy': '安装程序之前写入的文件已移除，因为它会覆盖此选择。', // 7db327c5
    'life.choice.result.overridden': '文件已写入，但 apt 未使用它，因为另一个配置文件优先。请服务器管理员使用 {command} 查找并编辑该文件，然后重新检查此卡片。', // 084dc337
    'life.choice.result.timer_masked': '文件已写入，但 apt 的更新定时器已被屏蔽（masked），因此自动更新不会运行。请服务器管理员运行 {command}，然后重新选择自动。', // 1fddb6d6
    'life.choice.result.timer_disabled': '文件已写入，但 apt 的更新定时器已停用。请服务器管理员使用 {command} 启用它。', // afeac746
    'life.choice.result.apt_config_unreadable': '文件已写入，但 apt-config 无法确认。请重新检查此卡片。如果仍未确认，请服务器管理员运行 {command} 并查找 Periodic。', // ce0eb59a
    'life.choice.failed.OWNER_EDITED': '未更改任何内容：该文件包含您自己的文本，而您没有确认替换。请重新打开该选项，阅读文本后进行确认。', // 99682595
    'life.choice.failed.CURRENT_CHANGED': '未更改任何内容：{path} 在显示之后发生了变化。卡片已重新读取它。请检查新文本并重新选择。', // 28cadb84
    'life.choice.failed.UNATTENDED_NOT_INSTALLED': '未更改任何内容：未安装 unattended-upgrades，因此无法运行自动更新。请使用下方命令安装它，然后重新选择自动。', // 43073358
    'life.choice.failed.NOT_REGULAR': '未更改任何内容：{path} 不是普通文件（例如是链接），因此 CelikPanel 不会替换它。请在服务器上手动更改该设置。', // 847a3d3e
    'life.choice.failed.other': '未更改任何内容。{reason} 您可以重试；如果反复出现，请服务器管理员使用 {command} 手动设置。', // 5c1d913b
    'life.choice.unknownResult': '未收到答复，因此文件是否已写入尚不清楚。不会自动重新启动任何操作。卡片正在重新读取系统：重新选择之前，请检查上方的内容。', // 89111a72
    'life.arch.title': '逐步更新 Arch Linux', // 68141fa5
    'life.arch.intro': 'Arch 没有仅含安全修复的更新，CelikPanel 绝不会自动运行升级。更新始终是由您在服务器上运行的完整升级。CelikPanel 统计等待的更新并显示以下步骤。', // e422be51
    'life.arch.step1': '请先阅读 https://archlinux.org/news/。有些升级需要手动步骤，新闻中会说明是哪些。', // e330cdcb
    'life.arch.step2': '在服务器上运行 {command}。切勿单独运行 pacman -Sy：部分升级可能会损坏系统。', // 5d189c9b
    'life.arch.step3': '检查是否一切正常。使用 {failed} 查看失败的单元。使用 {nginx} 测试 Web 服务器。使用 {status} 查看 PHP-FPM 和您使用的邮件服务。', // d3d429a4
    'life.arch.step4': '将正在运行的内核（{running}）与已安装的内核（{installed}）进行比较。如果两者不同，请在方便时使用 {reboot} 重启服务器。', // 56597500
    'life.arch.warnTitle': '大型升级之前', // 6f16403c
    'life.arch.warnPhp': '完整升级可能会将 Arch 的 php 软件包升级到新的主版本。为旧版 PHP 编写的网站可能会停止工作。请在升级后立即测试您的网站，或先在服务器的副本上测试。', // 5b94d69a
    'life.arch.warnPostgres': '完整升级可能会将 PostgreSQL 升级到新的主版本。此后在使用 pg_upgrade 升级其数据文件夹之前，PostgreSQL 不会启动。升级有数据库的服务器之前，请阅读 Arch 新闻和 PostgreSQL 说明。', // 21d681a4
    'life.arch.done': '完成后，请点击上方的“重新检查”：会重新读取计数。', // 2e6b5ac4
    'life.pending.title': '操作系统更新', // 9ff0c4b1
    'life.pending.checking': '正在检查等待的更新。这可能需要一分钟，您无需任何操作。', // 40c388ea
    'life.pending.unknown': '无法读取等待的更新。这并不表示没有等待的更新。请打开“安全更新”重试。', // e349a3cf
    'life.pending.total': '{count}项等待中', // 15c46d80
    'life.pending.security': '其中{count}项为安全更新', // 5c35713a
    'life.pending.securityUnknown': '其中哪些是安全更新尚不清楚。', // fa5a8235
    'life.pending.none': '没有等待的更新。', // ca4fb9ab
    'life.pending.lists': '软件包列表日期：{date}。', // 49aff4f8
    'life.pending.read': '读取时间：{date}。', // e4b84b70
    'life.pending.stale': '这是之前读取的结果；正在重新读取。', // 160ca5af
    'life.pending.mode.on': '自动更新已启用。', // e63e9959
    'life.pending.mode.off': '自动更新已停用：由您自己安装更新。', // 334d3b6e
    'life.pending.mode.arch': '在 Arch 上，请先阅读 Arch 新闻，然后自己安装更新。', // a72b9fb4
    'life.pending.mode.unknown': '无法读取自动更新是否已启用。', // 475fec64
    'life.pending.open': '打开安全更新', // a6e2775a
    'life.osinfo.updatesTitle': '此系统上的更新方式', // cfc326e8
    'life.osinfo.offersTitle': 'CelikPanel 在此系统上提供的内容', // 22a41c0f
    'life.osinfo.rolling': 'Arch Linux 是滚动发行版，没有终止日期。它是实验性的：候选版本不会在其上试验，滚动更新也可能改变现有功能，因此请用它来试用 CelikPanel，不要用于您所依赖的服务器。', // c026c5d9
    'life.osinfo.how.debian': '修复来自 Debian 的安全软件源和稳定版软件源。系统自带的工具 unattended-upgrades 可以每天自动安装，您也可以手动安装。请在“安全 → 安全更新”中选择。Debian 的一个版本只会因修复而变化；新功能随下一个版本提供。', // cef259eb
    'life.osinfo.how.ubuntu': '修复来自 Ubuntu 的安全软件源和更新软件源。系统自带的工具 unattended-upgrades 可以每天自动安装，您也可以手动安装。请在“安全 → 安全更新”中选择。Ubuntu 的一个版本只会因修复而变化；新功能随下一个版本提供。', // 51a53e6e
    'life.osinfo.how.arch': 'Arch 没有仅含安全修复的更新，也没有自动升级。请先阅读 archlinux.org/news，然后自己运行 sudo pacman -Syu。CelikPanel 在“安全 → 安全更新”中显示等待的更新和应遵循的步骤。', // 5a1180d3
    'life.osinfo.offers.apt': 'CelikPanel 在此系统上提供其所有组件。“服务器设置 → 组件”会逐一显示。', // 248344e1
    'life.osinfo.offers.arch': '在 Arch 上，CelikPanel 只安装 Arch 官方软件包。以下组件不提供，因为 Arch 的官方软件源中没有可用的软件包：phpPgAdmin 和 SpamAssassin。Redis 由 Arch 改为附带的 Valkey 取代。PowerDNS 只能作为首次安装使用，不能从 BIND 切换。“组件”页面会说明可采用的替代方法。', // 6d1d9c30
    'life.osinfo.major': '新的主版本（例如 PostgreSQL 16 之后的 17，或 PHP 8.4 之后的 8.5）是独立的程序，不是更新。更新修复您现有的版本。请在您自己决定的时间切换到新的主版本。', // c8e186ef
    'life.os.title': '操作系统', // 0fcabfe6
    'life.os.checking': '正在读取操作系统版本…', // d242d26c
    'life.os.unknown': '无法读取操作系统版本，因此它是否已更改尚不清楚。托管的服务不受影响；请重试。', // 1c0b510b
    'life.os.level.tested': '{name}：受支持且已测试；CelikPanel 的每个候选版本都会在其上运行。', // c9104a49
    'life.os.level.accepted': '{name}：受支持；CelikPanel 可在其上安装和运行，但候选版本不会在其上运行。', // 1fdf51a2
    'life.os.level.development': '{name}：实验性；CelikPanel 可在其目前的状态下安装和运行。', // 03cdeb8f
    'life.os.level.preview': '{name}：仅作为预览版检测到；CelikPanel 拒绝在其上安装组件。', // f35241c8
    'life.os.level.not_listed': '{pretty} 不在 CelikPanel 的受支持版本列表中：尚未在其上检查过 CelikPanel。托管的网站、邮件和数据库继续运行；更改任何内容之前，请查看各组件的页面。', // fb1682c7
    'life.os.patchedUntil': '发行版提供修补，直至 {date}。', // cc501832
    'life.os.changed': '自 CelikPanel 于 {date} 记录操作系统以来，它已从 {from} 变为 {to}。CelikPanel 未更改任何内容；以下是升级带来的变化以及该怎么做：', // ed3d47f2
    'life.os.change.repo_suite': '{subject} 软件源仍指明 {from}，而不是 {to}：其软件包适用于之前的版本。下一步：在其组件页面停用该软件源，然后重新启用；CelikPanel 随后会为 {to} 写入它。', // fdcf5d9c
    'life.os.change.pg_cluster_new': '出现了新的 PostgreSQL 集群 {subject}。您的数据仍在旧集群中，在您转移数据之前，旧集群会继续运行；转移数据（pg_upgradecluster）由所有者进行。下一步：转移任何内容之前，请检查哪个集群正在监听端口 5432。', // 244d5c88
    'life.os.change.pg_cluster_gone': 'PostgreSQL 集群 {subject} 已不再配置。下一步：移除任何内容之前，请检查其数据是否已转移。', // 3b426c26
    'life.os.change.php_added': '升级安装了 PHP {subject}。在您更改之前，每个网站保持使用自己的版本。', // e47ec5d1
    'life.os.change.php_removed': 'PHP {subject} 已不再安装。下一步：打开每个使用过它的网站的 PHP 设置，选择已安装的版本。', // fd5e3267
    'life.os.change.mariadb_version': 'MariaDB 已从 {from} 变为 {to}。下一步：检查 mariadb-upgrade 是否已运行（通常由软件包运行），并查看 MariaDB 的错误日志。', // b4f4944b
    'life.os.review': '标记为已查看', // bd433677
    'life.os.reviewHint': 'CelikPanel 会记录当前版本；服务器上不会有任何更改。', // 2d38b28e
    'life.os.reviewFailed': '未记录：{reason}', // ceef77e8
    'life.os.reviewUnknown': '未收到答复，因此是否已记录尚不清楚；正在重新读取版本。', // c299f32b
    'life.os.recorded': '记录于 {date}；每次读取此页面时，CelikPanel 都会将当前版本与此记录进行比较。', // f9493947
    'life.os.ownerStep': '切换到新的操作系统版本由所有者进行：CelikPanel 绝不会启动它。', // c67b0423
    'life.os.list': '受支持的版本（检查于 {date}）', // 291cd890
    'life.os.short.tested': '— 已测试', // 16d8d542
    'life.os.short.accepted': '— 受支持，未测试', // 5ddc98c2
    'life.os.short.development': '— 实验性，滚动发行', // 269e498d
    'life.os.short.preview': '— 预览版，拒绝安装', // 8279579f
    'life.os.short.not_listed': '— 未列出', // 432bbfaa
    'life.os.shortPatched': '修补至 {date}', // fd962fa5
    'panelPort.title': '面板端口', // 19e90ed2
    'panelPort.checking': '正在读取面板端口…', // 70628862
    'panelPort.unknown': '无法读取面板端口，因此此处不显示任何内容。未更改任何内容。请重试。', // 6f48865a
    'panelPort.current': '面板在端口 {port} 上响应。', // d44c9cab
    'panelPort.legacy': '此服务器在端口 {port} 成为默认值之前安装，因此保留端口 {legacy}。端口 {legacy} 也被其他托管控制面板使用。您可以在此将面板切换到其他端口。', // 89325201
    'panelPort.how': '面板会在两个端口上响应。请打开新地址并在那里确认，之后旧端口会关闭。如果{minutes}分钟内无人确认，面板会自动保持在旧端口。', // b6f2532d
    'panelPort.input': '新端口（1024–65535）', // 7acfd452
    'panelPort.provider': '如果您的托管服务商有自己的防火墙，请先在那里允许新端口。CelikPanel 只会在此服务器的防火墙中开放它。', // 83c789f0
    'panelPort.start': '更改端口', // 84bf7581
    'panelPort.label.who': '由谁处理：', // d4518f8a
    'panelPort.label.next': '该怎么做：', // efc75a42
    'panelPort.label.then': '后续如何进行：', // dd654401
    'panelPort.trial.head': '面板现在也在端口 {to} 上响应', // 9add18a1
    'panelPort.trial.who': '您，在新的浏览器标签页中。', // 24e87bf0
    'panelPort.trial.next': '请打开新地址并在那里登录：浏览器会按端口分别保存面板的登录密钥，因此新端口会要求登录一次。然后请先在那里点击“保留端口 {to}”；在保留之前，如果您使用此标签页，它也会要求登录一次。', // 513de522
    'panelPort.trial.then': '之后端口 {from} 会关闭。如果约{minutes}分钟内无人确认，面板会保持在端口 {from}，端口 {to} 会重新关闭。', // 76b059ce
    'panelPort.trial.here.head': '您已通过新端口 {to} 访问面板', // 7815494b
    'panelPort.trial.here.body': '保留它，端口 {from} 就会关闭。之后请更新您的书签。', // 1992873d
    'panelPort.open': '打开端口 {to}', // 236f94ea
    'panelPort.confirm': '保留端口 {to}', // 724ee17d
    'panelPort.cancel': '保持在端口 {from}', // 7fc6ce6e
    'panelPort.confirming': '正在保存端口 {to}。无需任何操作；这需要几秒钟。', // 374851f5
    'panelPort.done.head': '面板现在使用端口 {to}', // 03d82623
    'panelPort.done.body': '端口 {from} 已关闭。请更新您的书签。', // ba827eef
    'panelPort.back.head': '面板保持在端口 {from}', // 0c5d5fcb
    'panelPort.firewallNote': '防火墙：', // 6aed082c
    'panelPort.blocked.head': '目前无法更改端口', // 6de7d184
    'panelPort.failed': '无法启动更改。未更改任何内容。请重试。', // 364fc6b7
    'panelPort.code.PANEL_PORT_RANGE': '请选择 1024 到 65535 之间的端口。更低的端口属于 Web、邮件和 DNS 等系统服务。', // 098dbe17
    'panelPort.code.PANEL_PORT_RESERVED': '该端口属于此服务器上的其他服务。请选择其他端口。', // 41bca269
    'panelPort.code.PANEL_PORT_UNCHANGED': '面板已在使用该端口。', // b2838d4a
    'panelPort.code.PANEL_PORT_IN_USE': '此服务器上已有程序在监听该端口。未更改任何内容。请选择其他端口。', // df9aa603
    'panelPort.code.PANEL_PORT_CONFIG_CHANGED': '面板的设置文件（/etc/celikpanel/panel.env）指明的端口与面板运行所用的端口不同。有人手动更改了它，CelikPanel 不会覆盖它。请重启面板以使用该设置（sudo systemctl restart celikpanel-panel），或将该行改回。', // 656a1332
    'panelPort.code.PANEL_PORT_CONFIG_MISSING': '此面板没有 /etc/celikpanel/panel.env，因此无法在此更改其端口。', // 9706ef44
    'panelPort.code.PANEL_PORT_CONFIG_UNREADABLE': '无法使用面板的设置文件（/etc/celikpanel/panel.env）。请服务器所有者将其设为仅 root 可访问（权限模式 0600），然后重试。', // 0269a9d7
    'panelPort.code.PANEL_PORT_AGENT_UNAVAILABLE': 'CelikPanel 的 Agent 没有响应，因此无法读取设置文件。未更改任何内容。请检查 celikpanel-agent 是否正在运行，然后重试。', // c218bae9
    'panelPort.code.PANEL_PORT_PAIRED': '另一台 CelikPanel 服务器已与此服务器关联，并通过端口 {port} 连接它。更改端口会中断该关联，而此版本无法通知另一台服务器。请在此服务器上保留端口 {port}。', // e98bace6
    'panelPort.code.PANEL_PORT_CHANGE_OPEN': '已有一项端口更改正在等待。请先从新地址确认，或将其取消。', // 14cd3f18
    'panelPort.code.PANEL_PORT_FIREWALL_FAILED': '防火墙无法开放新端口，因此面板保持在原端口。请打开“防火墙”页面查看原因，然后重试。', // f3808bdd
    'panelPort.code.PANEL_PORT_CONFIRM_FROM_NEW': '请从新地址确认，以便面板知道您确实可以打开它。', // 7ed937c7
    'panelPort.code.PANEL_PORT_TIMEOUT': '未能及时确认端口 {to}，因此面板保持在端口 {from}，端口 {to} 已重新关闭。如果新地址无法打开，请检查您服务商的防火墙，然后重试。', // 0f1783bc
    'panelPort.code.PANEL_PORT_CANCELLED': '更改已取消。端口 {to} 已重新关闭。', // 5b47529a
    'panelPort.code.PANEL_PORT_RESTARTED': '面板在端口 {to} 得到确认之前重启，因此保持在端口 {from}。准备好后，请重新启动更改。', // da30ee4c
    'panelPort.code.PANEL_PORT_CONFIRM_NOT_SAVED': '面板在保存端口 {to} 时停止，该端口未保存。面板保持在端口 {from}。请重新启动更改。', // 341602a9
    'panelPort.code.PANEL_PORT_RESTART_NEEDED': '端口 {to} 已保存，但在重启之前，面板仍在端口 {from} 上运行。请重启面板（sudo systemctl restart celikpanel-panel），然后打开新地址。', // b497ff4b
    'panelPort.code.PANEL_PORT_SAVE_FAILED': '无法保存新端口。面板仍在两个端口上响应。请重新尝试确认，或保持在旧端口。', // b454adf9
    'panelPort.code.PANEL_PORT_SAVE_UNKNOWN': '新端口是否已保存尚不清楚。不会再更改任何内容。请稍后重新加载此页面。', // 6afca597
    'panelPort.code.PANEL_PORT_NO_CHANGE': '没有等待中的端口更改。已重新读取页面。', // de8d8387
    'panelPort.code.PANEL_PORT_CONFIRMING': '正在保存新端口。已重新读取页面。', // 7dcc3c64
    'panelPort.code.PANEL_PORT_UNAVAILABLE': '面板仍在启动。请稍等片刻，然后重试。', // 42d3d025
    'panelPort.code.PANEL_PORT_NO_ANSWER': '未收到答复。已重新读取页面，显示的是面板目前所知的情况。', // 84597a82
    'pw.show': '显示密码', // 6aeaa6a5
    'pw.hide': '隐藏密码', // a60a56c5
    'pw.generate': '生成强密码', // c78f8bc0
    'pw.copy': '复制', // e21f935f
    'pw.copied': '已复制', // 8d525e5f
    'pw.copyFailed': '无法复制。请选中密码并自行复制。', // 3338af45
    'pw.generated': '字段中已填入一个强密码。请在保存之前复制它，并保存在安全的地方。', // 40cfddac
    'pw.rule': '至少{min}个字符，包含一个大写字母、一个小写字母和一个特殊字符（例如 - _ . !）。', // 4cadc661
    'pw.strength': '强度：{level}', // 1b5e1ce0
    'pw.level.tooWeak': '太弱', // b92741f7
    'pw.level.acceptable': '可接受', // 4b9cfa1c
    'pw.level.strong': '强', // 30a04fdc
    'pw.level.veryStrong': '非常强', // 79d9108c
    'pw.missing': '还需要：{list}。', // 1832c096
    'pw.need.invalid_text': '不含换行符、制表符或其他控制字符', // cba80d6b
    'pw.need.too_short': '至少{min}个字符', // 16ad203f
    'pw.need.too_long': '最多{max}个字节', // 9dae166a
    'pw.need.needs_upper': '一个大写字母', // 4a277541
    'pw.need.needs_lower': '一个小写字母', // f2944ae7
    'pw.need.needs_special': '一个特殊字符（例如 - _ . !）', // e96c621a
    'err.PASSWORD_WEAK': '密码不符合规则。未更改任何内容。', // 74f89125
    'err.PASSWORD_WEAK.invalid_text': '密码不能包含换行符、制表符或其他控制字符。未更改任何内容。', // 7f5e4745
    'err.PASSWORD_WEAK.too_short': '密码必须至少有{min}个字符。未更改任何内容。', // ff1ff6b5
    'err.PASSWORD_WEAK.too_long': '密码最多可有{max}个字节。未更改任何内容。', // acb0e9a1
    'err.PASSWORD_WEAK.needs_upper': '密码必须包含一个大写字母。未更改任何内容。', // 9a394f84
    'err.PASSWORD_WEAK.needs_lower': '密码必须包含一个小写字母。未更改任何内容。', // 8d8fc188
    'err.PASSWORD_WEAK.needs_special': '密码必须包含一个特殊字符（不是字母或数字，例如 - _ . !）。未更改任何内容。', // bb719b16
    'pgc.leftover.badge': '未使用：旧版本 {version}', // dc36e1d3
    'pgc.leftover.fresh': 'PostgreSQL {version} 已从此服务器移除。此集群只包含 PostgreSQL 安装时创建的内容，因此 CelikPanel 会在启动后不久自动将其移除，端口 {port} 会随之释放。其文件的副本会在 /var/backups/celikpanel/postgresql 下保留30天。您无需任何操作。', // 700a41f2
    'pgc.leftover.kept': 'PostgreSQL {version} 已从此服务器移除，但此集群的文件仍然保留，因为其中可能有您的数据。未经管理员操作，CelikPanel 不会在此删除任何内容。它无法运行，也没有网站使用它；它只是仍占用端口 {port}。如果您不再需要它，“归档并移除”会先保留其所有文件的副本。', // d5711f97
    'pgc.leftover.reason': '保留原因：{reason}。', // 3cf1e0be
    'pgc.leftover.archive': '归档并移除', // 33e97558
    'pgc.leftover.confirmTitle': '归档并移除集群 {cluster}？', // 31998279
    'pgc.leftover.confirmBody': '首先，其文件（/etc/postgresql/{version}/{name} 中的配置、数据文件夹 {data} 及其日志）会保存在 /var/backups/celikpanel 下只有 root 可读取的归档中；完成后会显示确切的文件名。然后从服务器移除这些文件。\n它仍占用的端口 {port} 会释放。\n没有网站使用它：没有其程序，它无法运行。', // b6a6acc7
    'pgc.leftover.progress': '正在归档并移除集群 {cluster}', // 24566753
    'pgc.leftover.done': '集群 {cluster} 已归档到 {archive} 并移除。端口 {port} 已释放。', // 4f9cb546
    'pgc.leftover.failed': '该集群未归档，也未移除。', // cf1f89e4
    'pgc.leftover.unchanged': '未更改任何内容：{reason}', // c4fb5e8e
    'pgc.leftover.partial': '集群 {cluster} 已归档到 {archive}，但移除其文件的操作中途停止，因此服务器上可能仍有部分文件。归档已保留。下一步：重新尝试“归档并移除”，或自己移除剩余内容。服务器的消息：{reason}', // fb72b2a6
    'pgc.leftover.unknown': '未收到答复，因此集群 {cluster} 是否已归档并移除尚不清楚。正在重新读取集群；不会重复发送任何内容。', // a3c46b5f
    'dashboard.audit.action.postgresql.cluster.leftover.removed': '移除了已移除版本留下的残留 PostgreSQL 集群（{target}）', // 24eae639
    'dashboard.audit.action.postgresql.cluster.leftover.purged': '彻底清除了已移除的 PostgreSQL 版本留下的软件包（{target}）', // 00e6ef64
    'dashboard.audit.action.postgresql.cluster.leftover.failed': '未能移除残留的 PostgreSQL 集群（{target}）', // 6e5ed939
    'pgc.removeMajor.action': '移除 PostgreSQL {version}', // c56e61e4
    'pgc.removeMajor.confirmTitle': '移除 PostgreSQL {version}？', // f3b92518
    'pgc.removeMajor.confirmBody': 'PostgreSQL {version} 及其软件包会被彻底清除，其集群 {cluster} 也会一并移除：包括配置、数据文件夹和日志。端口 {port} 会释放。其他 PostgreSQL 版本继续运行。\n如果该集群仍包含数据库，则不会移除任何内容，并会显示原因：请先转移或移除这些数据库。\n其中超出 PostgreSQL 安装时创建范围的内容（例如角色）会先保存在 /var/backups/celikpanel/postgresql 下的归档中。', // ec720de7
    'pgc.removeMajor.progress': '正在移除 PostgreSQL {version}', // 8b8fc3a6
    'pgc.removeMajor.done': 'PostgreSQL {version} 及其集群 {cluster} 已移除。端口 {port} 已释放。', // 29620e5f
    'pgc.removeMajor.doneKept': 'PostgreSQL {version} 及其集群 {cluster} 已移除。旁边您自己的文件已保留：{files}。', // 29873f14
    'pgc.removeMajor.failed': 'PostgreSQL {version} 未移除。', // 2a103d0a
    'pgc.removeMajor.unknown': '未收到答复，因此 PostgreSQL {version} 是否已移除尚不清楚。正在重新读取集群；不会重复发送任何内容。', // b3c8b964
    'pgc.pick.label': '要编辑文件的集群', // 53008ce9
    'pgc.pick.cluster': 'PostgreSQL {version} · {name}', // 4d7da596
    'opstep.pgLeftover.check': '正在检查集群 {cluster} 是否为无人使用的残留', // 4a3d9691
    'opstep.pgLeftover.archive': '正在将其文件归档到 /var/backups/celikpanel 下，然后移除', // 8887d087
    'err.PG_NOT_A_LEFTOVER': '未更改任何内容：此集群已不再是已移除的 PostgreSQL 版本留下的残留（它已重新运行，或已不存在）。列表显示集群目前的状态。', // d094109b
    'err.PG_LEFTOVER_HAS_RECORDS': '未更改任何内容：CelikPanel 中仍有此集群上的数据库记录。请在“数据库”页面移除这些数据库记录，然后将其归档并移除。', // 44c362f1
    'err.PG_LEFTOVER_DATA_OUTSIDE_STANDARD': '未更改任何内容：此集群的数据保存在 PostgreSQL 标准位置之外，CelikPanel 不会移除并非由它放置的数据。请自行保留或移除该文件夹。', // 7020e9a7
    'err.PG_CLUSTERS_UNKNOWN': '未更改任何内容：无法读取 PostgreSQL 集群。请检查 CelikPanel Agent 是否正在运行（sudo systemctl status celikpanel-agent），然后重试。', // 2f22e3cf
    'pnow.postgresql_databases_unreadable.title': '有{value}个 PostgreSQL 数据库已有数小时无法读取', // f425774f
    'pnow.postgresql_databases_unreadable.body': '其他账户能否进入它们尚不清楚：{name}。请解决原因，然后在 PostgreSQL 页面点击“重新读取”。', // ac942d5a
    'pnow.postgresql_databases_unreadable.action': '打开 PostgreSQL', // 0488d77b
    'pnow.postgresql_databases_unreadable.title_one': '有1个 PostgreSQL 数据库已有数小时无法读取', // a1190f51
    'pnow.postgresql_databases_unreadable.body_one': '其他账户能否进入它尚不清楚：{name}。请解决原因，然后在 PostgreSQL 页面点击“重新读取”。', // d519ef50
    'pgpub.why.server': '数据库服务器拒绝了该操作，未更改任何内容：“{detail}”', // 2aac5563
    'pgpub.why.lost': '未及时收到其答复，数据库未改变', // 79a64b5e
    'pgpub.why.cluster': '其 PostgreSQL 集群未在运行', // 651fabae
    'pgpub.why.refused': '其中有一个角色名称不是 CelikPanel 写入的名称，因此未发送', // c294fff8
    'pgpub.found.rights_default': '其权限已恢复为 PostgreSQL 的默认值，是在 CelikPanel 之外设置的。', // 5abfe0ec
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.site': 'CelikPanel 自己的 PostgreSQL 账户名 {account} 同时也是网站 {domain} 的系统账户。PostgreSQL 会允许该网站通过本地套接字以此账户登录，且无需密码，因此 CelikPanel 不会创建或更改该账户。托管的数据库和网站继续运行；只有 CelikPanel 对此 PostgreSQL 的管理处于等待状态。', // 3ed1e662
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN': 'CelikPanel 自己的 PostgreSQL 账户名 {account} 同时也是此服务器上的一个系统账户，且该账户不属于任何网站。PostgreSQL 会允许以它运行的任何程序通过本地套接字以此账户登录，且无需密码，因此 CelikPanel 不会创建或更改该账户。托管的数据库和网站继续运行；只有 CelikPanel 对此 PostgreSQL 的管理处于等待状态。', // 0c2d0324
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next_site': '为 {domain} 创建备份，将其移除，然后用另一个名称重新添加。', // e001d189
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next': '由服务器所有者在服务器上移除该系统账户，或为其改名。', // 5d23b29f
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.then': '然后点击“开通 CelikPanel 账户”。', // a8a4f20b
    'err.HOSTNAME_NOT_AVAILABLE.database_role': '{name} 的网站将以系统账户 {account} 运行，而{where}中已有同名的 PostgreSQL 用户。PostgreSQL 允许系统账户通过本地套接字以同名数据库用户的身份登录，且无需密码，因此该网站将能使用该用户的数据库。未更改任何内容。请为网站选择其他名称。', // c575c5e2
    'err.HOSTNAME_NOT_AVAILABLE.database_role_domain': '{name} 的网站将以系统账户 {account} 运行，而{where}中已有同名的 PostgreSQL 用户，属于域名 {owner}。PostgreSQL 允许系统账户通过本地套接字以同名数据库用户的身份登录，且无需密码，因此该网站将能使用该用户的数据库。未更改任何内容。请为网站选择其他名称。', // 8ecea9d0
    'err.HOSTNAME_NOT_AVAILABLE.database_roles_unread': '暂时无法添加 {name}：CelikPanel 无法将此名称与此服务器的数据库用户进行核对。未更改任何内容。请几分钟后重试；如果问题持续出现，请联系服务器管理员。', // 2f187b7b
    'err.HOSTNAME_NOT_AVAILABLE.database_roles_unread_admin': '暂时无法添加 {name}：CelikPanel 无法读取此服务器的 PostgreSQL 用户，因此无法确认系统账户 {account} 是否与其中某个用户同名（{why}）。未更改任何内容。如果只是暂时故障，请几分钟后重试。否则由服务器管理员处理：启动该 PostgreSQL（“组件”），或者，如果它是不再使用的集群，请在“PostgreSQL 集群”下用“归档并移除”将其移除；然后重新添加网站。', // a4de4019
    'err.HOSTNAME_NOT_AVAILABLE.database_name_busy': '暂时无法添加 {name}：目前无法检查其名称。未更改任何内容。请稍后重试；如果问题持续出现，请联系服务器管理员。', // 89ae3866
    'err.HOSTNAME_NOT_AVAILABLE.database_name_busy_admin': '暂时无法添加 {name}：此服务器上正在创建名为 {account} 的 PostgreSQL 用户，而 {name} 的网站将使用同名的系统账户。未更改任何内容。请稍后重试：如果该用户创建成功，此名称将不能用于网站；否则可以添加该网站。', // ba5c4a46
    'err.HOSTNAME_NOT_AVAILABLE.account_kept': '{name} 的网站将以系统账户 {account} 运行，而该名称保留给 CelikPanel 自己的 PostgreSQL 账户：PostgreSQL 会允许该网站通过本地套接字以此账户登录，且无需密码。未更改任何内容。请为网站选择其他名称。', // 0caddfed
    'err.DATABASE_USER_NAME_BUSY': '暂时无法检查名称 {name} 能否用于数据库用户。未更改任何内容。请稍后重试。', // 5fbe50db
    'err.DATABASE_USER_NAME_BUSY.site_account': '此服务器上正在添加一个系统账户为 {name} 的网站，因此未创建该数据库用户。未更改任何内容。请稍后重试：该网站添加成功后，此名称将不能用于数据库用户；如果网站未添加，则可以使用此名称。', // 6f5d3feb
    'err.DATABASE_USER_NAME_RESERVED': '名称 {name} 不能用于此服务器上的数据库用户。请选择其他名称；未更改任何内容。', // 75fc8cbb
    'err.DATABASE_USER_NAME_RESERVED.system_account': '{name} 也是此服务器上某个系统账户的名称（某个网站的账户或系统自带的账户）。PostgreSQL 允许该账户以同名数据库用户的身份登录，且无需密码，因此拒绝使用此名称。请选择其他名称；未更改任何内容。', // 1f3bc554
    'pnow.source.database_roles': 'PostgreSQL 用户与网站账户', // 4be4d15e
    'pnow.postgresql_role_account.title': '网站 {domain} 能以另一位客户的 PostgreSQL 用户身份登录', // 6fe37407
    'pnow.postgresql_role_account.body': '{domain} 以系统账户 {other} 运行，而 {other} 也是另一个订阅的 PostgreSQL 用户名。PostgreSQL 允许系统账户通过本地套接字以同名用户的身份登录，且无需密码，因此该网站的程序可以读取和更改该用户的数据库。未更改任何内容。由服务器管理员决定二者中哪一个改换；通常是后创建的那个。如需改换网站：为其创建备份，将其移除，然后用另一个名称重新添加。如需改换数据库用户：在拥有它的域名的“数据库”页面上，为该数据库添加另一个用户，让应用改用新用户，然后移除旧用户；切勿移除仍有应用用来登录的数据库用户。其中任一方移除后，此行会在下一次每小时检查时消失。', // 680c8cbd
    'pnow.postgresql_role_account.action': '打开数据库', // c31674dc
    'pnow.postgresql_role_account.title_engine': '网站 {domain} 能以 CelikPanel 自己的 PostgreSQL 账户登录', // 81f6fce5
    'pnow.postgresql_role_account.body_engine': '{domain} 以系统账户 {other} 运行，而这正是 CelikPanel 自己的 PostgreSQL 账户。PostgreSQL 允许系统账户通过本地套接字以同名用户的身份登录，且无需密码，而此账户可以创建和更改数据库用户。未更改任何内容。由服务器管理员处理，必须改换的是网站：为其创建备份，将其移除，然后用另一个名称重新添加。网站移除后，此行会在下一次每小时检查时消失。', // d152095b
    'pnow.postgresql_role_account.title_unrecorded': '网站 {domain} 能以 CelikPanel 没有记录的 PostgreSQL 用户身份登录', // 3566f1a8
    'pnow.postgresql_role_account.body_unrecorded': '{domain} 以系统账户 {other} 运行，而此服务器的 PostgreSQL 中有同名用户。PostgreSQL 允许该网站的程序通过本地套接字以该用户的身份登录，且无需密码。CelikPanel 没有此服务器自己的 PostgreSQL 中这个数据库用户的记录：它可能是在服务器上创建的，可能是之前移除时留下的，也可能属于以此服务器的另一个地址登记在 CelikPanel 中的 PostgreSQL。移除任何内容之前，请先查明是哪一种情况；绝不能先移除仍有应用用来登录的数据库用户。未更改任何内容。由服务器管理员处理：为网站创建备份，将其移除，然后用另一个名称重新添加；或者，如果不需要该 PostgreSQL 用户，由服务器所有者在服务器上将其移除。如果所有者是特意为此网站创建的，则可以保留。其中任一方移除后，此行会在下一次每小时检查时消失。', // 907f2fce
    'pnow.postgresql_role_account.action_domains': '打开域名', // a17d7cf4
    'pgpub.title': '其他账户可以进入的数据库', // c9c7a1d8
    'pgpub.checking': '正在读取其他账户可以进入哪些数据库…', // a5b63672
    'pgpub.failed': '无法读取其他账户可以进入哪些数据库。未更改任何内容。', // 9ae93eb1
    'pgpub.open.title': '此服务器的所有账户都可以进入这些数据库：{n}', // cdc16e8f
    'pgpub.open.why': '它们创建于 alpha.141 之前，当时 PostgreSQL 的默认设置允许服务器的每个数据库用户连接到每个数据库，并在其中创建临时表。一位客户的数据库用户可以登录另一位客户的数据库，并看到其结构。', // 03d6260d
    'pgpub.open.who': '管理员', // 4dddc394
    'pgpub.open.next': '阅读每个数据库下方的检查结果以及关闭后会有哪些变化，然后点击“不对其他账户开放”。', // 3b86eb8f
    'pgpub.open.then': '每个数据库通过一个步骤关闭；如果它与此处显示的状态不再一致，则不作任何更改。您可以随时在此处撤销。', // 0440d2c7
    'pgpub.found.observing': '自 {since} 起监测：如果每小时检查时未发现有 CelikPanel 未为其记录的账户连接，CelikPanel 会在 {until} 之后的首次检查时自动将其关闭。您也可以现在关闭。', // e064eec3
    'pgpub.found.close_failed': '关闭失败（{time}）：{reason}。请解决其中指出的问题，然后点击“不对其他账户开放”。系统不会每小时重试，只在其状态有变化时才会重试。', // 3f59f823
    'pgpub.found.unknown_result': '关闭请求已发送，结果尚未确认；不会再次发送。它不会自动关闭。', // 9a830898
    'pgpub.found.changed_rights': '其权限已在 CelikPanel 之外被更改：{acl}', // 66ce4476
    'pgpub.found.other_roles': 'CelikPanel 未为其记录的账户在其中拥有对象或权限：{roles}。', // 6e77d02b
    'pgpub.found.other_sessions': '发现 CelikPanel 未为其记录的账户连接到它：{roles}。', // 9aee2f07
    'pgpub.found.missing_users': 'CelikPanel 为其记录的以下用户没有 PostgreSQL 账户：{roles}。请重新添加这些用户或将其从数据库中移除，然后再关闭。', // 584ab55d
    'pgpub.found.monitoring_roles': '此服务器上存在监控账户：{roles}。', // 5b0c2ab7
    'pgpub.found.replication_roles': '此服务器上存在复制账户，它们可能会通过连接读取该数据库：{roles}。', // b82bce50
    'pgpub.reach.both': '此服务器的所有账户都可以连接到它，并在其中创建临时表。', // 386b3bb9
    'pgpub.reach.connect': '此服务器的所有账户都可以连接到它。', // 9fe21efe
    'pgpub.reach.temporary': '凭其他权限可以连接的账户能在其中创建临时表。', // 49acbc0c
    'pgpub.owner': '所有者：{owner}', // edb56377
    'pgpub.gives': '关闭后，除所有者外，以下用户可以连接：{users}', // 2710829a
    'pgpub.gives.none': '关闭后，只有所有者可以连接。', // 9ecdcfde
    'pgpub.user.write': '{user}（还可创建临时表）', // df3b6cf7
    'pgpub.close': '不对其他账户开放', // 8e94ecdd
    'pgpub.confirm.title': '不再对其他账户开放 {name}？', // ab1f1465
    'pgpub.confirm.body': 'PostgreSQL 将不再允许此服务器的所有账户连接到 {name} 并在其中创建临时表。其所有者和 CelikPanel 为其记录的用户仍可进入。', // 61e5af21
    'pgpub.confirm.lost': '此服务器的其他所有账户都不能再连接到它，也不能在其中创建临时表。', // 56c4d652
    'pgpub.confirm.lostRoles': '以下账户不能再连接到它：{roles}。当前打开的连接会保持到其结束为止。', // 618d3c5c
    'pgpub.confirm.sessions': '上次读取时已连接：{roles}。其连接会保持到结束为止；之后不能再次连接。', // a6d8c2c4
    'pgpub.confirm.kept': '其数据、所有者 {owner} 以及其中的所有内容保持不变。', // 1fd7f563
    'pgpub.confirm.keptUndo': '您可以在此处撤销，或使用其下方显示的语句撤销。', // 2f5af92f
    'pgpub.progress': '正在关闭 {name} 对其他账户的开放', // cac950d0
    'pgpub.done': '{name} 已不对其他账户开放。', // b14b1a63
    'pgpub.unknown': '服务器没有响应，因此尚不清楚 {name} 是否已更改。列表正在重新读取，将显示其当前状态。', // 5cc0e68c
    'pgpub.closed.title': '已不对其他账户开放', // 05a9e0ce
    'pgpub.closed.panel': '由 CelikPanel 自动关闭，{time}', // 5bfbf37b
    'pgpub.closed.administrator': '由管理员关闭，{time}', // 4e3c6bc8
    'pgpub.undo': '撤销', // a8283ade
    'pgpub.undo.title': '重新对所有账户开放 {name}？', // b99a4ce5
    'pgpub.undo.body': '此操作会完整恢复关闭时更改的内容。之后 CelikPanel 不会再自动将其关闭，而是将其列为由管理员重新开放。', // fec814be
    'pgpub.undo.lost': '此服务器的所有账户又可以连接到 {name}。', // 712f2741
    'pgpub.undo.kept': '其数据、所有者以及内部的权限保持不变。', // ea08c32e
    'pgpub.undo.progress': '正在重新开放 {name}', // 090e5b62
    'pgpub.undo.done': '{name} 已重新对所有账户开放，与关闭前一样。', // c39c3314
    'pgpub.statements': '不通过面板撤销', // 03121068
    'pgpub.statements.how': '请以 postgres 账户运行以下语句（sudo -u postgres psql -p {port}）：', // 18950c21
    'pgpub.unread.title': '目前无法读取：{name}', // 961ef3e9
    'pgpub.unread.next': '下一次每小时检查时，或您点击“重新读取”时，会重新读取。未更改任何内容。', // 1dc6bed1
    'pgpub.reread': '重新读取', // d8cb92fa
    'pgpub.readAt': '读取时间：{time}。', // 244c7347
    'pgpub.reopened.title': '由管理员重新开放', // f14f021f
    'pgpub.reopened.at': '{time} 重新开放：由管理员决定。CelikPanel 不会自动将其关闭。', // 4f8ce701
    'err.POSTGRESQL_PUBLIC_WAITING': '更新收尾期间，面板与其 Agent 的构建版本不一致。未更改任何内容；请一分钟后重试。', // 755ceb61
    'err.POSTGRESQL_PUBLIC_CHANGED': '该数据库的状态与列表中显示的已不一致，因此未更改任何内容。列表正在重新读取；请查看后再决定。', // c43b18fd
    'err.POSTGRESQL_PUBLIC_FAILED': '数据库服务器未执行此操作。未更改任何内容。', // b41d5fcb
    'err.POSTGRESQL_PUBLIC_UNKNOWN': '无法连接到该数据库，因此尚不清楚它是否已更改。列表正在重新读取，将显示其当前状态。', // 995448b9
    'myPlan.title': '我的套餐', // d1455dee
    'myPlan.checking': '正在读取您的套餐…', // cb1266ba
    'myPlan.unknown': '无法从服务器读取您的套餐，因此未予显示。未更改任何内容。请重试。', // 81c8962c
    'myPlan.none': '您还没有套餐，因此无法添加域名、数据库或邮箱。请让下方的联系人为您分配套餐。', // 63e8a7ed
    'myPlan.noneReseller': '您无需自己的套餐，即可创建客户并从上方的总配额中为他们分配套餐。只有您自己要使用网站、数据库或邮箱时才需要套餐；请让下方的联系人为您分配。', // 2a22da9a
    'myPlan.noPlanName': '没有套餐的订阅', // 0aa4e4b8
    'myPlan.over': '此套餐低于您当前的用量。未删除任何内容。在用量降到限制以下之前，无法新建以下类型的项目：', // 681f3ee9
    'myPlan.usedOf': '{used} / {limit}', // e191398f
    'myPlan.usedUnlimited': '{used} · 无限制', // abc3325c
    'myPlan.full': '已满：无法新建项目。请移除一项，或申请更大的套餐。', // 75fcb146
    'myPlan.nearlyFull': '即将用满。', // 740cb1e0
    'myPlan.traffic': '本月流量', // c7d954d3
    'myPlan.trafficInterval': '流量每{minutes}分钟统计一次，因此网站超出限制的量可能相当于这段时间内发送的流量。每月1日重新开始计算。', // 6649353b
    'myPlan.trafficUnknown': '目前尚不清楚。{reason} 不会根据未知的数字关闭任何内容。', // d1be1ab8
    'myPlan.trafficReason.first': '首次统计尚未运行；将在{minutes}分钟内运行。无需任何操作。', // b2cb5897
    'myPlan.trafficReason.failed': '上次从服务器获取统计失败。CelikPanel 每{minutes}分钟重试一次；如果问题持续存在，由管理员检查 CelikPanel Agent 是否在运行。', // d4dd3443
    'myPlan.trafficReason.site': '某个网站的流量日志在服务器上未就位（其设置已被手动修改），因此未统计该网站。由服务器管理员决定是否放回 CelikPanel 的文件。', // aec88365
    'myPlan.trafficLimitedTitle': '您的网站显示“已达到流量限制”', // 09b9fd9c
    'myPlan.trafficLimited': '本月流量已用完。邮件、数据库和文件访问继续工作。网站会在下月1日自动重新开放，或在提高限制后的几分钟内开放：请向下方的联系人申请更大的套餐。', // 5c42e78e
    'myPlan.diskParts': '网站文件 {web} · 邮件 {mail} · 数据库 {db}', // e44adf87
    'myPlan.diskPartial': '部分内容无法测量；实际数字可能更高。', // 24e71c19
    'myPlan.diskAccessTooLargeNoLimit': '磁盘空间用量只统计了一部分：{sites} 的命令行访问所用的临时文件夹中文件过多，无法计数，因此实际数字可能更高。', // 5a663306
    'myPlan.diskFolderMissing': '服务器上缺少 {sites} 的文件夹，因此无法完整测量磁盘空间用量，磁盘空间限制带来的约束也不会解除。您的服务商（服务器管理员）可解决此问题；请联系他们。', // 6ad8c362
    'myPlan.diskNotMeasured': '磁盘空间尚未测量；将在数小时内测量。在此之前，数字来自域名页面。', // afd3e0e2
    'myPlan.diskUnknown': '上次磁盘空间测量失败（{detail}）。显示的是最后一次已知的数字；CelikPanel 会在数小时内重新测量。', // d8346209
    'myPlan.diskFullTitle': '磁盘空间已满', // 76fca11e
    'myPlan.diskFull': '无法新建任何内容，也无法上传新文件：文件管理器会拒绝上传，FTP 和 SFTP 为只读（仍可下载），PHP 网站不接收上传的文件。网站继续运行。除非用量降到限制以下，否则订阅将于 {date} 暂停。由谁处理：您删除不再需要的文件、邮件或数据库，或向下方的联系人申请更大的套餐；您的服务商或管理员可以提高限制。测量到用量低于限制后，一切会自动重新开放。', // 2b3c2879
    'myPlan.diskFullNoDate': '无法新建任何内容，也无法上传新文件：文件管理器会拒绝上传，FTP 和 SFTP 为只读，PHP 网站不接收上传的文件。网站继续运行。如果连续7天超出限制，订阅将被暂停。请删除不再需要的内容，或向下方的联系人申请更大的套餐；您的服务商或管理员可以提高限制。', // 51657811
    'usage.notice.listTitle': '流量与磁盘空间通知', // e9bdb709
    'usage.notice.seenAll': '全部标记为已读', // 02096395
    'usage.notice.yourSubscription': '您的订阅', // 917cbaf4
    'usage.notice.subscriptionOf': '{owner} 的订阅', // c8beb0dc
    'usage.notice.aSubscription': '某个订阅', // b586a2bb
    'usage.notice.traffic80Title': '{what}：每月流量已使用80%', // 9064d79d
    'usage.notice.traffic80': '本月已使用 {used} / {limit}。达到100%时，只有网站会显示“已达到流量限制”，直到下月1日；邮件和数据库继续工作。如需避免，请申请更大的套餐。', // 892e7776
    'usage.notice.traffic100Title': '{what}：每月流量已用完', // 794a9931
    'usage.notice.traffic100': '您的网站显示“已达到流量限制”（{used} / {limit}）。邮件、数据库和文件访问继续工作。网站会在下月1日自动重新开放，或在提高限制后的几分钟内开放；请向您的服务商申请更大的套餐。', // 963e7f7a
    'usage.notice.traffic100Others': '{what}（{owner}）的网站显示“已达到流量限制”（{used} / {limit}）。邮件和数据库继续工作。提高限制可立即重新开放网站，否则网站会在下月1日自动开放。', // ca70335b
    'usage.notice.traffic100Pool': '您的网站显示“已达到流量限制”：您的服务商（{reseller}）的共享流量已用完（{used} / {limit}）。邮件和数据库继续工作。网站会在下月1日或服务商的总配额提高后重新开放；请联系您的服务商。', // 70e86ccc
    'usage.notice.pool80Title': '代理商流量总配额已使用80%：{reseller}', // 3df8fece
    'usage.notice.pool80': '{reseller} 的客户已使用每月 {limit} 流量总配额中的 {used}。达到100%时，其所有网站都会显示“已达到流量限制”，直到下月1日。管理员可以提高总配额。', // dc1f00e0
    'usage.notice.pool100Title': '代理商流量总配额已用完：{reseller}', // ad85d992
    'usage.notice.pool100': '{reseller} 的客户已用完全部 {limit} 总配额（{used}）。他们的网站会显示“已达到流量限制”，直到下月1日或管理员提高总配额；邮件和数据库继续工作。', // 49c4a8c4
    'usage.notice.disk80Title': '{what}：磁盘空间已使用80%', // e5b2e6aa
    'usage.notice.disk80': '已使用 {used} / {limit}（网站文件、邮件和数据库）。达到100%时，无法新建或上传任何内容。请删除不再需要的内容，或申请更大的套餐。', // 4a47c718
    'usage.notice.disk100Title': '{what}：磁盘空间已满', // 8ccaf06c
    'usage.notice.disk100': '已使用 {used} / {limit}。无法新建任何内容，也无法上传新文件（文件管理器、FTP、SFTP 和 PHP 上传；可使用命令行的账户仍能通过 SSH 和 SFTP 写入）；网站继续运行。如果用量一直超出限制，订阅将于 {date} 暂停。请释放空间或提高限制；数小时内会重新测量并自动重新开放。', // 15b87057
    'usage.notice.countdownTitle': '{what}：2天后暂停（磁盘空间已满）', // 57256acf
    'usage.notice.countdown': '该订阅超出其 {limit} 磁盘空间已有5天（已使用 {used}）。除非用量降到限制以下或限制提高，否则将于 {date} 暂停。', // a4d6b9f3
    'usage.notice.suspendedTitle': '{what}：已暂停，磁盘空间连续7天超出限制', // c8751d80
    'usage.notice.suspended': '未删除任何内容（{used} / {limit}）。测量到用量低于限制时会自动恢复：由服务商提高限制，或恢复该订阅，以便再留出7天释放空间。', // cf4dbc09
    'usage.status.title': '套餐限制的测量需要查看', // 3ab84981
    'usage.status.trafficCollect': '上次尝试时无法从服务器读取网站流量。CelikPanel 每{minutes}分钟重试一次；在此之前，不会因流量关闭或开放任何网站。如果问题持续存在，请检查 CelikPanel Agent 是否在运行。', // f238ad4a
    'usage.status.trafficUnknown': '{n}个网站的流量未被统计，因此无法应用其每月限制。', // 56aad828
    'usage.status.trafficUnknownOne': '有一个网站的流量未被统计，因此无法应用其每月限制。', // 3c9be819
    'usage.status.trafficSite': '{name} 的流量未被统计，因此无法应用其每月限制。', // 56b50006
    'usage.status.trafficFix.vhost_kept': '该网站的 Web 服务器文件已被手动修改。请打开该网站，然后在“高级 › 配置文件”中选择“采用 CelikPanel 的”（开始统计）或“保留我的”（其流量仍无限制）。', // 058f95af
    'usage.status.trafficFix.include_missing': 'CelikPanel 的流量设置尚未写入该网站的 Web 服务器文件。请打开该网站的“高级 › 配置文件”：其中会说明原因并提供解决方法。', // 73e69732
    'usage.status.trafficFix.format_file_kept': '服务器的流量日志格式已被手动修改，因此无法统计任何网站。服务器管理员可放回 CelikPanel 的版本（请参阅“技术详情”），也可保留该修改；若保留，流量仍无限制。', // a8e2efde
    'usage.status.trafficFix.log_unreadable': '无法读取该网站的流量日志。CelikPanel 每{minutes}分钟重试一次；如果问题持续存在，由服务器管理员检查 CelikPanel Agent 是否在运行。', // acba88da
    'usage.status.trafficFix.other': 'CelikPanel 每{minutes}分钟重新检查一次。如果问题持续存在，由服务器管理员打开该网站的“高级 › 配置文件”。', // 4b38d5db
    'usage.status.openSite': '打开 {name}', // f687d181
    'usage.status.openDomains': '打开域名', // a17d7cf4
    'usage.status.trafficDetails': '流量根据 nginx 日志统计，这些日志由 /etc/nginx/conf.d/celikpanel-traffic.conf 和每个网站的 celikpanel-managed.d 文件夹写入。如果网站的文件不读取它们，则不会统计该网站。', // 9fc70b71
    'usage.status.logrotateMissing': '未安装 logrotate，因此 /var/log/celikpanel/traffic 中的小型流量日志会不断增大而不轮转；流量仍会正确统计。请用下方的命令安装操作系统的 logrotate 软件包。CelikPanel 会在一小时内检测到，并自动设置轮转。', // 251608ff
    'usage.status.logrotateKept': '轮转文件 /etc/logrotate.d/celikpanel-traffic 不是 CelikPanel 未经修改的文本，因此 CelikPanel 未改动它。请确认它仍会轮转 /var/log/celikpanel/traffic/*.log。', // 2f310766
    'usage.status.diskUnknown': '无法测量{n}个订阅；使用其最后一次已知的数字。CelikPanel 会在{hours}小时内重新测量。', // 0a53bb9b
    'usage.status.diskLow': '托管文件系统的可用空间不足10%，因此每小时测量一次磁盘空间。', // 19c83682
    'usage.status.mailQuota': 'Dovecot 未强制执行邮箱大小限制：{detail}', // eb1280ff
    'usage.status.resumes': '此处的任何问题都不会停止正在运行的服务。下一次检查发现问题已解决后，相应条目会自动消失。', // eb35dfeb
    'usage.measured.title': '从此次更新开始测量流量', // 9c2cb430
    'usage.measured.body': '流量限制最初为无限制，因此没有网站因此关闭。', // 8f8f7fbb
    'usage.measured.todo': '请在需要的套餐中设置每月限制，或将此通知标记为已读。', // 569659df
    'myPlan.contactReseller': '如需更大的套餐，请联系您的服务商 {who}。', // a6a6e74d
    'myPlan.contactAdmin': '如需更大的套餐，请联系服务器管理员 {who}。', // 076588a2
    'myPlan.pool': '您的代理商总配额', // c6a2a89f
    'myPlan.poolHint': '您可以为自己和客户的套餐分配的总量。如需增加，请联系服务器管理员。', // ce27feaa
    'myPlan.poolNone': '管理员未为您设置总配额限制。', // 03ddfaf9
    'myPlan.customers': '客户', // aabe76f1
    'myPlan.uploadsPending': '服务器上正在关闭或开放上传；几分钟内即可完成。无需任何操作。', // d898edc1
    'myPlan.uploadsError': '尚无法在服务器上更改上传设置（{detail}）。CelikPanel 每隔几分钟重试一次；如果问题持续存在，由管理员检查 CelikPanel Agent。', // 0fc86cc7
    'myPlan.uploadsSSH': '可使用命令行（SSH）的账户仍能通过 SSH 和 SFTP 写入文件；只有其 FTP 为只读。', // 4a2e2066
    'myPlan.uploadsFTPKept': '服务器的文件访问设置已被手动修改，因此 FTP 和 SFTP 仍可写入；由服务器管理员决定。', // d72057d4
    'myPlan.uploadsPHPKept': '某个网站的 PHP 设置文件已被手动修改，因此该网站仍接收上传；由服务器管理员决定。', // 1ce54d6f
    'myPlan.uploadsPHPOwnService': '某个网站自己的 PHP 服务在服务器上不存在或不完整，因此无法更改其上传设置。由服务器管理员在该网站的 PHP 设置页面上重新应用其 PHP 版本；之后上传会自动随磁盘空间状态调整。', // 77ccfeb8
    'problem.title.one': '需要先解决一个问题', // 112f236f
    'problem.title.many': '需要先解决{count}个问题', // 18dd738a
    'problem.todo': '该怎么做：', // efc75a42
    'operation.wait': '请稍候；工作结束后，此窗口会关闭或说明该怎么做。', // 23fa2a58
    'operation.completed': '已完成', // 22a970d2
    'operation.failed': '未完成', // 01925024
    'operation.blocked': '正在等待有人处理', // 26a29479
    'operation.blocked.administrator': '正在等待服务器管理员处理', // 0a1b2bed
    'operation.unknown': '结果尚不清楚', // 0e47de9b
    'operation.ok': '确定', // 565339bc
    'problem.details': '详情', // 45989de4
    'kit.detail.generic': '服务器无法执行此操作。', // e7ba432a
    'kit.detail.adminOnly': '服务器管理员可以查看服务器的详细信息。', // dfb58cdd
    'problem.failedBecause': '{sentence}。服务器返回：{reason}', // f938ca5e
    'problem.show': '显示', // 0df6f1ca
    'setup.problem.title.one': '尚无法开始设置：1个问题', // 25a6d7ce
    'setup.problem.title.many': '尚无法开始设置：{count}个问题', // a6ee5ad3
    'setup.problem.blocked.one': '尚无法开始：上方有1个问题。', // 338860bd
    'setup.problem.blocked.many': '尚无法开始：上方有{count}个问题。', // cc4ce1dc
    'setup.problem.blocked.packages': '尚无法开始：无法读取上方的软件包更新列表。', // 05378495
    'setup.problem.blocked.plan': '尚无法开始：无法确认此摘要。请返回上一步并重新查看。', // 4a982304
    'setup.problem.blocked.confirm': '如需开始，请勾选上方的确认框。', // 568787f9
    'setup.problem.fix.step': '前往“{step}”', // b3813171
    'setup.problem.fix.removeMail': '从此方案中移除邮件', // 2990cac4
    'setup.problem.fix.recheck': '重新检查', // fb7099ad
    'setup.problem.extensionNeedsSecond.what': '此更改还会影响已加入的服务器，而两台服务器配对后无法这样做。', // ae898858
    'setup.problem.extensionNeedsSecond.todo': '请保持主域名、DNS 和名称相关回答不变，只更改仅此服务器使用的内容。', // f0d5c15f
    'setup.problem.panelDomain.what': '面板地址不是有效的完整名称（例如 panel.example.com）。', // 5f8c842c
    'setup.problem.panelDomain.todo': '请更正面板地址。', // b32c71d8
    'setup.problem.contact.what': '您的账户没有有效的邮箱地址。证书颁发机构需要邮箱地址才能签发面板的 HTTPS 证书。', // 049b779e
    'setup.problem.contact.todo': '请在“我的账户”中添加您的邮箱地址，然后返回此处。', // 041451ba
    'setup.problem.panelCertUnmanaged.what': '面板设置为使用在服务器上手动选择的证书，因此设置过程无法管理其 HTTPS。', // 2bb6c14f
    'setup.problem.panelCertUnmanaged.todo': '在服务器上，从 /etc/celikpanel/panel.env 中删除 CELIKPANEL_TLS_CERT、CELIKPANEL_TLS_KEY 和 CELIKPANEL_TLS_DIR 这几行，重启面板（sudo systemctl restart celikpanel-panel），然后点击“重新检查”。', // 2d6d0968
    'setup.problem.dnsMode.what': '不支持为 DNS 列表选择的位置。', // 352747bf
    'setup.problem.dnsMode.todo': '请重新选择 DNS 列表的存放位置。', // b4e93923
    'setup.problem.remoteDNS.what': '您选择的 DNS 连接尚未就绪，或无法检查。', // 0379f7f1
    'setup.problem.remoteDNS.todo': '请选择显示为已验证的 DNS 连接，或完成等待中连接的授权。', // 61edd6a8
    'setup.problem.dnsPurposeLocal.what': '仅提供 DNS 的服务器必须自行保存 DNS 列表。', // 8da0a63e
    'setup.problem.dnsPurposeLocal.todo': '请选择此服务器作为 DNS 列表的存放位置。', // 4b243183
    'setup.problem.answersChanged.what': '此处的部分共用回答与第一台服务器发送的内容不同：主域名、DNS 服务器或域名服务器名称。', // ab7b3660
    'setup.problem.answersChanged.todo': '请将其改回第一台服务器提供的内容。如需更改，请在第一台服务器上更改，然后用新代码重新加入。', // c082bb8a
    'setup.problem.peerMailBoth.what': '第一台服务器已在接收此域名的邮件。一个域名的邮件只能送达一台服务器。', // a9a6d90f
    'setup.problem.peerMailBoth.todo': '请从此服务器的方案中移除邮件。如需改为在此处接收邮件，请在第一台服务器上移除邮件，然后重新加入。', // b5ef6ca7
    'setup.problem.peerMailHostnameTaken.what': '此服务器的邮件名称已被第一台服务器、主域名或某个域名服务器使用。每台服务器都需要自己的邮件名称。', // 3a0b0070
    'setup.problem.peerMailHostnameTaken.todo': '请前往“名称”，为此服务器指定自己的邮件名称，例如其面板名称，或在面板名称前加上 mail.。然后重新查看。', // 79018250
    'setup.problem.dnsIdentity.what': 'DNS 信息不完整：此服务器的 IPv4 地址或两个域名服务器名称缺失或有误。', // 8ecae03a
    'setup.problem.dnsIdentity.todo': '请输入 IPv4 地址和两个不同的域名服务器名称（例如 ns1 和 ns2）。', // 971c4064
    'setup.problem.dnsMigration.what': '此服务器已在运行并非由设置过程安装的 DNS 程序。设置过程绝不会接管并非由它设置的 DNS。', // 8a774041
    'setup.problem.dnsMigration.todo': '取消勾选 DNS，让此服务器保持现有 DNS 不变；或自行从服务器中移除该 DNS 程序，然后重新查看。', // 39d109aa
    'setup.problem.dnsInstalledDiffers.what': '此服务器已在运行之前设置时安装的 DNS 程序，而此方案指定了不同的 DNS 程序、角色或名称。', // 28f25b6c
    'setup.problem.dnsInstalledDiffers.todo': '请选择与之前相同的 DNS 程序和名称。设置过程绝不会替换正在运行的 DNS。', // c7770f11
    'setup.problem.pdnsUntested.what': 'PowerDNS 尚未在此系统上作为主 DNS 服务器或辅助 DNS 服务器进行过测试。', // 1471f766
    'setup.problem.pdnsUntested.todo': '请为此服务器的 DNS 选择 BIND。', // 65821027
    'setup.problem.pdnsMain.what': 'PowerDNS 尚未在此系统上作为主 DNS 服务器进行过测试。', // 734fc732
    'setup.problem.pdnsMain.todo': '请为此服务器选择 BIND，或在辅助服务器上使用 PowerDNS。', // 074d92a7
    'setup.problem.pdnsRepo.what': '此处的 PowerDNS 将从额外添加的软件来源安装，而不是从系统自带的软件包安装。', // e07772b1
    'setup.problem.pdnsRepo.todo': '请为此服务器选择 BIND，或从服务器中移除该额外来源，然后重新查看。', // 417c9a4d
    'setup.problem.pdnsOwnVersion.what': '此服务器将安装的 PowerDNS 构建版本不是 Ubuntu 26.04 自带的 PowerDNS 5.0 构建版本。', // a65d1ee4
    'setup.problem.pdnsOwnVersion.todo': '请为此服务器选择 BIND，或让 APT 安装 Ubuntu 自带的构建版本，然后重新查看。', // 1f858511
    'setup.problem.publisherEndpoint.what': '主服务器的面板地址缺失，或不是有效的 https:// 地址。', // 24ea2a54
    'setup.problem.publisherEndpoint.todo': '请输入您用来打开主服务器面板的地址，以 https:// 开头。', // 9fa99e9e
    'setup.problem.hostRestart.what': '此服务器已更新，需要先重启才能检查其防火墙。', // 2b28b5bf
    'setup.problem.hostRestart.todo': '请重启服务器，重新打开此页面，然后点击“重新检查”。您的回答会保留。', // 37802ffb
    'setup.problem.firewallKernel.what': '无法检查防火墙：防火墙无法访问此服务器的内核。未更改任何内容。', // 52f9ac60
    'setup.problem.firewallKernel.todo': '请重启服务器，然后点击“重新检查”。如果问题持续存在，“技术详情”会显示服务器报告的内容。', // d2450dd2
    'setup.problem.firewallEngine.what': '存在已保存的防火墙规则集，但未安装用于应用该规则集的程序 nftables。未更改任何内容。', // 4c569cac
    'setup.problem.firewallEngine.todo': '请用此按钮安装 nftables：它会在“组件”中打开安装窗口。然后返回设置并点击“重新检查”。', // 27d84ec7
    'setup.problem.firewallBusy.what': '另一项防火墙更改正在进行。未更改任何内容。', // a304cdbc
    'setup.problem.firewallBusy.todo': '请等待一分钟让其完成，然后点击“重新检查”。', // 0471077e
    'setup.problem.firewallUnknown.what': '无法检查防火墙。未更改任何内容。', // 8b264999
    'setup.problem.firewallUnknown.todo': '请点击“重新检查”。如果问题持续存在，“技术详情”会显示服务器报告的内容。', // 9b6c3213
    'setup.problem.dnsEngineUnsupported.what': '所选的 DNS 程序无法安装在此系统上。', // 2cf88975
    'setup.problem.dnsEngineUnsupported.todo': '请选择另一个 DNS 程序。', // 0d0d7299
    'setup.problem.serviceUnknown.what': '方案中包含此面板版本无法识别的组件。', // b9a8ee0c
    'setup.problem.serviceUnknown.todo': '请重新选择此服务器的用途。', // ff513855
    'setup.problem.mailUnsupported.what': '尚无法在此服务器的 Linux 发行版上自动设置邮件。', // ee2071b1
    'setup.problem.mailUnsupported.todo': '请从此方案中移除邮件并继续。您可以稍后使用系统自带的工具设置邮件。', // a1da03c1
    'setup.problem.serviceUnsupported.what': '{component} 无法安装在此服务器的系统上。', // 254f9b2a
    'setup.problem.serviceUnsupported.todo': '请从组件中移除 {component}。', // 9e00f39f
    'setup.problem.dependencyMissing.what': '{component} 需要另一个未选择的组件。', // d2e0e404
    'setup.problem.dependencyMissing.todo': '请同时选择 {component} 所需的组件，或移除 {component}。', // c38beb59
    'setup.problem.serviceConflict.what': '{component} 与 {other} 作用相同，不能同时安装。', // faaa8bf6
    'setup.problem.serviceConflict.todo': '请只保留其中一个。', // 0c6eb916
    'setup.problem.versionRepoUnknown.what': '暂时无法读取您所选 {component} 版本的软件来源。', // 5680fd83
    'setup.problem.versionRepoUnknown.todo': '请一分钟后点击“重新检查”。如果问题持续存在，请选择系统自带的 {component} 版本。', // 15e609f7
    'setup.problem.versionRepoRequired.what': '您选择的 {component} 版本来自此处未启用或已不再提供该版本的软件来源。', // 5b9a2738
    'setup.problem.versionRepoRequired.todo': '请选择系统自带的 {component} 版本。', // 4db384f6
    'setup.problem.mainDNSMismatch.what': '主 DNS 服务器的回答与 DNS 列表的存放位置不符。', // d16b98b6
    'setup.problem.mainDNSMismatch.todo': '请重新选择 DNS 列表的存放位置以及哪台服务器是主 DNS 服务器。', // 84b68087
    'setup.problem.componentsRequired.what': '未为此服务器选择任何用途。', // dadf336d
    'setup.problem.componentsRequired.todo': '请至少选择一项：网站、邮件或 DNS。', // ccc1955d
    'setup.problem.nodeVersion.what': '未选择 Node.js 版本。', // 64a2fb96
    'setup.problem.nodeVersion.todo': '请选择一个 Node.js LTS 版本。', // f88992d9
    'setup.problem.database.what': '不支持所选的数据库。', // 87411885
    'setup.problem.database.todo': '请选择 MariaDB 或 PostgreSQL。', // faf4706a
    'setup.problem.purpose.what': '未设置此服务器的用途。', // 8e447214
    'setup.problem.purpose.todo': '请重新选择此服务器的用途。', // ff513855
    'setup.problem.hostingRoot.what': '网站将无法打开：文件夹 {directory}（权限模式 {mode}，所有者 {owner}）使 Web 服务器无法访问网站文件。', // dcb61f59
    'setup.problem.hostingRoot.todo': '如果您允许，请在服务器上运行 {command}，然后点击“重新检查”。CelikPanel 不会更改并非由它创建的文件夹。', // ff879cbb
    'setup.problem.mailHostname.what': '邮件服务器名称不是有效的完整名称（例如 mail.example.com）。', // 0c04f7ae
    'setup.problem.mailHostname.todo': '请更正邮件服务器名称。', // 19a41521
    'setup.problem.panelAddress.what': '此服务器的公共 IPv4 地址尚不清楚。', // 5fdceaa1
    'setup.problem.panelAddress.todo': '请输入此服务器的公共 IPv4 地址。如果没有要求填写的字段，请确认服务器有公共 IPv4 地址，然后重新查看。', // fb2a8508
    'setup.problem.infraConflict.what': '一条现有的 DNS 记录与此次设置添加的名称冲突。', // b0520bc3
    'setup.problem.infraConflict.todo': '请跳过冲突的记录，或为服务器指定其他名称。冲突内容见“技术详情”。', // c7cb89af
    'setup.problem.infraOverlap.what': '此服务器上托管的另一个 DNS 区域（例如主域名下的某个客户域名）位于主域名的区域之内，或包含主域名的区域。这不是与某条记录或您所选名称的冲突。', // 54d3781a
    'setup.problem.infraOverlap.todo': '由此服务器的管理员在“域名”中查看该区域，然后重新读取方案。只有在没有其他区域位于主域名的区域之内或包含该区域时，设置过程才会添加其名称。', // fc9f45d8
    'setup.problem.importClash.what': '您选择保留的一条记录使用了此次设置分配给服务器的名称。', // a3c5424a
    'setup.problem.importClash.todo': '请跳过该记录，或为服务器指定其他名称（例如 mail2）。', // 709fd148
    'setup.problem.peerMailName.what': '已加入的服务器的邮件服务器名称无法使用：它必须是主域名下该服务器自己的名称。', // 0f1c9fef
    'setup.problem.peerMailName.todo': '请在已加入的服务器的设置中更正邮件服务器名称，然后在此处重新查看。', // 594fcbc9
    'setup.problem.renewalUnknown.what': '无法检查面板证书的自动续期。', // 3a028b00
    'setup.problem.renewalUnknown.todo': '请点击“重新检查”。如果问题持续存在，请打开“设置 → 面板地址与 HTTPS”。', // 336abe51
    'setup.problem.mailCertUnavailable.what': '无法运行邮件证书步骤：此服务器上的 CelikPanel Agent（执行系统更改的服务）比面板旧。', // f4fe13d0
    'setup.problem.mailCertUnavailable.todo': '请重启 Agent（sudo systemctl restart celikpanel-agent），然后点击“重新检查”。如果问题持续存在，说明上次面板更新未完成：请从面板的更新页面重新启动更新。', // 8caf53bd
    'setup.problem.mailEnrollBusy.what': '邮件证书正在续期。', // a6397b72
    'setup.problem.mailEnrollBusy.todo': '请等待一分钟让其完成，然后点击“重新检查”。', // 0471077e
    'setup.problem.mailEnrollUnknown.what': '无法检查邮件证书的自动续期。', // 2284f272
    'setup.problem.mailEnrollUnknown.todo': '请点击“重新检查”。如果问题持续存在，请重启服务器并再次检查。', // a71c4617
    'users.create.missing': '如需创建用户，请填写：{fields}。', // 5d65da18
    'users.create.passwordRule': '密码（符合字段下方的规则）', // d8ce0abb
    'mail.create.missing': '如需创建，请填写：{fields}。', // abc56bbf
    'ssl.issue.needsEmail': '请在此处输入邮箱地址；证书颁发机构需要它才能签发证书。', // 9e2e52eb
    'domains.add.blockedTitle': '您尚无法添加域名', // 92792a56
    'dnsstate.title.waiting': '新的 DNS 更改正在等待', // 3dfbe19b
    'dnsstate.title.backup': '这是辅助 DNS 服务器', // e3cdebea
    'dnsstate.title.notServed': '这些记录当前未提供', // ded2eee5
    'dnsstate.title.blocked': '尚无法更改 DNS', // 7a44e8f5
    'dnsstate.fix': '打开 DNS 与关联服务器', // 08b1fe17
    'dnsstate.backupServer': '辅助 DNS 服务器', // 04be7d8c
    'dnsstate.mainServer': '主 DNS 服务器', // 1f7a93cc
    'dnsstate.none.todo': '请在“DNS 与关联服务器”中选择并启动 BIND 或 PowerDNS。', // bba62cc8
    'dnsstate.pair_pending.what': '您的记录正在正常提供。新的更改会等待辅助服务器 {peer} 确认其持有相同的列表。', // 7a6f9746
    'dnsstate.pair_pending.todo': '请完成辅助服务器的设置，或在“DNS 与关联服务器”中检查配对；然后重新进行更改。', // 6e08354d
    'dnsstate.secondary.what': '此服务器是辅助 DNS 服务器：它提供从 {peer} 复制的记录。', // e3f5deb9
    'dnsstate.secondary.todo': '请在 {peer} 上添加和编辑域名与记录。', // acf1ee6e
    'dnsstate.switching.what': '正在切换 DNS 程序。新的更改会等到切换结束。', // 51910100
    'dnsstate.switching.todo': '请在“DNS 与关联服务器”中查看切换进度；然后重新进行更改。', // c3e61671
    'dnsstate.port53_conflict.what': '另一个程序正在使用 DNS 端口 53，因此无法检查 DNS 程序。', // 4fe3eab0
    'dnsstate.port53_conflict.todo': '请停止该程序；“DNS 与关联服务器”会显示是哪个程序。', // 868913e0
    'dnsstate.not_running.what': 'DNS 程序（{engine}）未运行。', // fcfbff4b
    'dnsstate.not_running.todo': '请在“DNS 与关联服务器”中启动它，然后重新进行更改。', // df35a8d3
    'dnsstate.engine_conflict.what': '两个 DNS 程序正在同时运行；只应运行 {engine}。', // e5aff31e
    'dnsstate.engine_conflict.todo': '请在“DNS 与关联服务器”中停止另一个。', // 1b11650b
    'err.DNS_SERVER_REQUIRED.pair_pending': '未更改任何内容。您的记录正在正常提供，但新的更改会等待辅助服务器 {peer} 确认其持有相同的列表。请完成其设置，或在“DNS 与关联服务器”中检查配对，然后重试。', // 3564670b
    'err.DNS_SERVER_REQUIRED.secondary': '未更改任何内容。此服务器是辅助 DNS 服务器；请在 {peer} 上添加和编辑域名与记录。', // 441bcaa9
    'err.DNS_SERVER_REQUIRED.switching': '未更改任何内容。正在切换 DNS 程序；请在切换结束后重试。', // f2be3134
    'err.DNS_SERVER_REQUIRED.port53_conflict': '未更改任何内容。另一个程序正在使用 DNS 端口 53；请停止该程序（“DNS 与关联服务器”会显示是哪个程序），然后重试。', // ce533c6a
    'err.DNS_SERVER_REQUIRED.not_running': '未更改任何内容。DNS 程序未运行；请在“DNS 与关联服务器”中启动它，然后重试。', // 812dad66
    'err.DNS_SERVER_REQUIRED.engine_conflict': '未更改任何内容。两个 DNS 程序正在同时运行；请在“DNS 与关联服务器”中停止另一个，然后重试。', // 59d392e6
    'pnow.title': '当前问题', // d689eff0
    'pnow.checking': '正在检查是否有问题…', // 3e4e8c25
    'pnow.none': '当前没有问题。此列表每分钟重新检查一次。', // 98a9a1e7
    'pnow.failed': '无法读取问题列表，因此未予显示。这并不表示没有问题。未更改任何内容。', // 858ef1da
    'pnow.retry': '重试', // d8b8392e
    'pnow.since': '自 {time} 起', // ac9e6a96
    'pnow.seen': '上次检查：{time}', // 4392d980
    'pnow.notChecked': '目前未检查：{list}。这不等于“没有问题”；此列表每分钟重新检查一次。', // b75a6a98
    'pnow.source.services': '组件（打开一次“组件”即可检查）', // 77d2f38f
    'pnow.source.metrics': '处理器和内存', // b5d727fc
    'pnow.source.disk': '磁盘空间', // 2be7bf32
    'pnow.source.certificates': '证书', // f78c06aa
    'pnow.source.mail_queue': '邮件队列', // fc2e2c9d
    'pnow.source.security_updates': '安全更新', // b6605664
    'pnow.source.sites': '网站检查', // aa796807
    'pnow.source.names': '域名和 Node.js 端口', // eda9b8d3
    'pnow.reason.checking': '正在读取', // ae8ccb99
    'pnow.reason.unreadable': '无法读取', // 37b79a14
    'pnow.reason.not_scanned': '尚未检查', // 916fd2e8
    'pnow.reason.stale': '只有旧的读数，正在等待新读数', // c533d99e
    'pnow.unknownResult': '尚不清楚 {name} 是否已启动。任何请求都不会重复发送；此列表会重新读取其状态。', // 6bf89361
    'pnow.startFailed': '无法启动。未作其他任何更改。它在“组件”中的页面会显示服务自身给出的原因。', // e9470e85
    'pnow.service_stopped.title': '{name} 未运行', // 3fee7a5c
    'pnow.service_stopped.body': '它所提供的内容（网站、邮件或 DNS）可能无法响应。您可以在此处启动它。如果再次停止，它在“组件”中的页面会显示服务自身给出的原因。服务运行后，此行会自动消失。', // 5f8e9979
    'pnow.service_stopped.action': '启动', // e4bb9f1e
    'pnow.disk_full.title': '磁盘空间已使用{value}', // bb9298bf
    'pnow.disk_full.body': '磁盘空间用满后，网站、邮件和数据库将无法再写入。由服务器所有者释放空间：清理旧备份、大型日志和不再需要的邮箱，或增加磁盘。“域名”列表会显示每个网站的用量。用量低于85%后，此行会自动消失。', // 0f688b0a
    'pnow.disk_full.action': '查看各网站的用量', // 6a5b3c09
    'pnow.certificate_expiring.title': '{domain} 的证书将在{days}天后到期', // 387acbf8
    'pnow.certificate_expiring.body': '自动续期尚未将其替换。证书到期后，访客会看到安全警告。请在该域名的“安全”部分续期；新证书就位后，此行会消失。', // 27746823
    'pnow.certificate_expiring.action': '续期', // 90c1689b
    'pnow.certificate_expired.title': '{domain} 的证书已过期', // 3f6bc5d8
    'pnow.certificate_expired.body': '访客现在会看到安全警告。请在该域名的“安全”部分续期；新证书就位后，此行会消失。', // 83e989cd
    'pnow.certificate_expired.action': '续期', // 90c1689b
    'pnow.certificate_renewal_failed.title': '{domain} 的证书续期失败', // b1f03b44
    'pnow.certificate_renewal_failed.body': '还剩{days}天。该域名的“安全”部分会显示原因和解决方法；续期成功后，此行会消失。', // f97b570f
    'pnow.certificate_renewal_failed.action': '打开证书', // 4f4236cd
    'pnow.cpu_sustained.title': '处理器已持续10多分钟处于{value}的占用率', // f8983a2f
    'pnow.cpu_sustained.body': '网站响应可能较慢。“监控”会在处理器图表下方显示平均占用率达到90%时记录的五个最繁忙的进程：由服务器所有者停止或修复相应程序。30秒平均值降到90%以下后，此行会自动消失。', // bc27e750
    'pnow.cpu_sustained.action': '打开监控', // 19ef7c4d
    'pnow.memory_sustained.title': '内存已持续10多分钟处于{value}的使用率', // 81bb2ce0
    'pnow.memory_sustained.body': '内存耗尽时，系统会停止一些程序以释放内存。“监控”会在内存图表下方显示使用率达到90%时记录的五个最大的进程：由服务器所有者重启或限制相应程序，或增加内存。使用率降到90%以下后，此行会自动消失。', // 3d553ba6
    'pnow.memory_sustained.action': '打开监控', // 19ef7c4d
    'pnow.mail_queue_deferred.title': '{value}封邮件正在邮件队列中等待', // d3560330
    'pnow.mail_queue_deferred.body': '邮件服务器尚无法投递这些邮件，正在不断重试。队列会显示接收服务器对每封邮件的答复。请排除原因，或在队列中移除不需要的邮件；数量每五分钟重新读取一次。', // cec041d4
    'pnow.mail_queue_deferred.action': '打开邮件队列', // 2736867c
    'pnow.security_updates.title': '{value}个安全更新正在等待安装', // c3d3ae43
    'pnow.security_updates.body': '它们修复操作系统软件包中的已知安全问题。请在“安全”下的“系统更新”中安装；数量会在十分钟内重新读取。', // 1ce03577
    'pnow.security_updates.action': '打开“系统更新”', // 0c994433
    'pnow.alertsNew': '“监控”中有{n}条新告警', // 1b090ca1
    'pnow.site_down.title': '{domain} 没有响应', // 8c94725e
    'pnow.site_down.body': '从此服务器访问时，该网站没有响应或返回了服务器错误。请检查 Web 服务器和 PHP 是否在运行（“监控”中的“服务”），然后打开该网站。检查每5分钟一次，下次检查正常后，此行会自动消失。', // e7607ef8
    'pnow.site_down.action': '打开网站', // 69ad873c
    'pnow.site_certificate.title': '{domain} 所提供的证书需要处理', // 0f3f79f8
    'pnow.site_certificate.body': '证书将在{days}天内到期，或对此名称无效。如果已经续期，Web 服务器可能仍在提供旧证书。请在该域名的“安全”部分续期；下次检查时，此行会消失。', // 86aa7847
    'pnow.site_certificate.action': '打开证书', // 4f4236cd
    'pnow.service_restarting.title': '{name} 不断重启', // b61c0add
    'pnow.service_restarting.body': 'systemd 在过去一小时内将其重启了{value}次：它反复失败又重新启动。它在“组件”中的页面会显示包含原因的日志。它保持运行后，此行会消失。', // 4ee176c4
    'pnow.service_restarting.action': '打开其页面', // d151e8f5
    'pnow.name_overlap.title': '{domain} 与另一个账户的名称重叠', // 2bbd693e
    'pnow.name_overlap.body': '{domain} 属于某个客户或代理商，并且位于 {other}（另一个账户的名称）之下、之上或与其相同。持有 {domain} 的人可以接管 {other} 的名称、证书和邮件。未更改任何内容。请移除 {domain}，或将持有它的订阅转让给持有 {other} 的账户；此行会自动消失。', // e75e2a80
    'pnow.name_overlap.action': '打开域名', // 840b4fd9
    'pnow.name_server_reserved.title': '{domain} 与此服务器自己的某个名称重叠', // c2656592
    'pnow.name_server_reserved.body': '{domain} 属于某个客户或代理商，并且位于 {other}（此服务器的名称）之下、之上或与其相同。持有它的人可以将该名称指向别处，或获取其证书。未更改任何内容。除非该账户确实可以持有服务器的名称，否则请移除 {domain}：只有管理员自己的订阅才能持有它。此行会自动消失。', // dfb1a5ab
    'pnow.name_server_reserved.action': '打开域名', // 840b4fd9
    'pnow.node_port_reserved.title': 'Node.js 网站 {domain} 使用了某项服务器服务的端口{value}', // 2770aee9
    'pnow.node_port_reserved.body': '其访客会被转交到端口{value}，而此服务器的一项服务正在使用该端口，因此可能可以从互联网访问该服务。未更改任何内容。请重新保存该网站的 Node.js 设置：它会获得一个空闲端口，其程序必须监听该端口。', // c060742b
    'pnow.node_port_reserved.action': '打开域名', // 840b4fd9
    'pnow.postgresql_databases_open.title': '{value}个 PostgreSQL 数据库仍对服务器的其他账户开放', // 04774043
    'pnow.postgresql_databases_open.body': '创建于 alpha.141 之前：{name}。服务器的所有账户都可以连接到这些数据库，或在已可连接的数据库中创建临时表。CelikPanel 在其中发现了它不会自行决定的情况，或关闭失败。请在 PostgreSQL 页面上阅读检查结果，然后逐个关闭；此操作可以撤销。', // 27620873
    'pnow.postgresql_databases_open.action': '查看并关闭', // 88d73a33
    'pnow.postgresql_databases_open.title_one': '1个 PostgreSQL 数据库仍对服务器的其他账户开放', // 97138230
    'pnow.postgresql_databases_open.body_one': '创建于 alpha.141 之前：{name}。服务器的所有账户都可以连接到该数据库，或在已可连接时在其中创建临时表。CelikPanel 在其中发现了它不会自行决定的情况，或关闭失败。请在 PostgreSQL 页面上阅读检查结果，然后将其关闭；此操作可以撤销。', // 0b923a9f
    'pnow.mail_signing.title': '邮件仍可能以其他客户的域名签名', // fe63e976
    'pnow.mail_signing.conf_kept': '{domain} 已被手动修改并予以保留。由服务器所有者在其中添加一行 SenderMacro {auth_authen}（面板的完整文本在 {domain}.celikpanel-pending 中），然后重启 OpenDKIM。', // 17bc016f
    'pnow.mail_signing.port25_kept': '端口 25 的 milter 设置（{domain}）已被手动修改，仍可能为收到的邮件签名。由服务器所有者从中去掉 OpenDKIM，或移除该设置让面板重新写入，然后重启面板。', // bd2e9174
    'pnow.mail_signing.submit_open': '网站的程序可以在此服务器上发送以任意域名签名的邮件。由服务器所有者在 /etc/postfix/main.cf 中设置 authorized_submit_users = root, vmail，然后重新加载 Postfix。', // b7e90d30
    'pnow.mail_signing.unsupported': '此服务器的 OpenDKIM 无法按邮箱登录名签名，因此用邮箱密码发送的邮件会按其 From: 行签名。此处没有任何设置可以改变这一点。', // c3435113
    'pnow.mail_signing.failed': '一项签名更改已被恢复原状，或 OpenDKIM 未能重新启动。邮件仍会投递。请在其组件页面上检查 OpenDKIM 是否在运行，然后重启面板。', // 58d7810c
    'pnow.mail_signing.unknown': '上次邮件更改无法确认邮件的签名方式。请重启面板以重新检查。', // a5882572
    'pnow.mail_signing.action': '打开邮件服务器', // ad896e47
    'pnow.site_limits_unapplied.title': '新的网站限制尚未应用到{value}个网站', // aae4e6ef
    'pnow.site_limits_unapplied.body': '限制更改（{domain}）后，{value}个网站仍使用之前的限制（{other}）。CelikPanel 每小时重试一次；所有网站都应用新限制后，此行会消失。', // 8774db17
    'pnow.site_limits_unapplied.action': '打开“套餐”', // 750a8ec4
    'pnow.reach_not_installed.title': '尚未限制网站在此服务器上的访问范围', // 3e644b1e
    'pnow.reach_not_installed.body': 'CelikPanel 无法使其访问范围表就位：{domain}。网站继续运行。请点击“重试”；如果再次失败，Agent 日志会说明原因（sudo journalctl -u celikpanel-agent | grep "site reach"）。', // 69f9f82d
    'pnow.reach_not_installed.action': '重试', // d8b8392e
    'pnow.reach_missing.title': '访问范围表未加载', // 2bd8fb4f
    'pnow.reach_missing.body': '有人在此服务器上运行了 nft flush ruleset，或该表在系统启动时未加载，因此网站可以访问此服务器的其他服务，例如 Redis 和邮件签名服务。网站继续运行。celikpanel-reach.service 启用时，celikpanel-reach-guard.timer 会在一分钟内重新加载该表；如果此行仍在，请点击“重试”，或在服务器上运行 sudo systemctl restart celikpanel-reach.service（sudo systemctl status celikpanel-reach.service 会说明无法加载的原因）。', // 249c5373
    'pnow.reach_missing.action': '重试', // d8b8392e
    'pnow.reach_not_loadable.title': 'nft 拒绝访问范围表', // 7a4b86d6
    'pnow.reach_not_loadable.body': 'nft 拒绝 {other}：{domain}。网站继续运行，但在该表未加载期间，它们可以访问此服务器的其他服务。在服务器上，sudo nft -c -f {other} 会显示出错的行。如果该文件在此服务器上被修改过，请放回 CelikPanel 的文本，然后点击“重试”。', // 7ab651a0
    'pnow.reach_not_loadable.action': '重试', // d8b8392e
    'pnow.reach_turned_off.title': '服务器所有者已停用访问范围表', // 06ee34d4
    'pnow.reach_turned_off.body': 'celikpanel-reach.service 已停用且该表未加载，因此此服务器上的网站在此处的访问范围不受限制，其程序可以在任意端口上响应。CelikPanel 会让其保持停用。请点击“重新启用”以启用并加载，或在服务器上运行：sudo systemctl enable celikpanel-reach.service && sudo systemctl restart celikpanel-reach.service && sudo systemctl enable --now celikpanel-reach-guard.timer', // e664090a
    'pnow.reach_turned_off.action': '重新启用', // eb549221
    'pnow.reach_file_changed.title': '访问范围表文件在此服务器上被修改过', // d8796d5f
    'pnow.reach_file_changed.body': 'CelikPanel 会按原样保留并加载 {domain}，因此端口不在其中的新网站程序不会启动。请放回 CelikPanel 的文本（位于 {other}），或将该端口添加到文件中，然后点击“重试”。', // 4474b9cd
    'pnow.reach_file_changed.action': '重试', // d8b8392e
    'pnow.reach_owner_file_broken.title': '您对访问范围表的补充内容未加载', // 15fee1bd
    'pnow.reach_owner_file_broken.body': 'nft 拒绝 {domain}：{other}。CelikPanel 的表在不含这些内容的情况下继续生效，因此该文件允许网站访问的内容目前会被拒绝。请更正该文件，然后点击“重试”（或在服务器上运行 sudo nft -f {domain}）。', // 5eac1d90
    'pnow.reach_owner_file_broken.action': '重试', // d8b8392e
    'pnow.reach_entry_failed.title': '{domain} 不在访问范围表中', // 4da05b39
    'pnow.reach_entry_failed.body': '无法检查该网站的系统账户，因此其程序和 PHP 仍可以访问此服务器的其他服务。请打开该网站查看其账户有什么问题，然后点击“重试”。', // 75df9592
    'pnow.reach_entry_failed.action': '重试', // d8b8392e
    'pnow.reach.progress': '正在更新访问范围表', // 3796cea1
    'pnow.reach.step': 'CelikPanel 正在写入并加载访问范围表', // 1a1feddd
    'pnow.reach.done': '访问范围表已就位。', // 235696b0
    'pnow.reach.still': 'CelikPanel 已完成它能做的操作，但此行仍在：其中的文字说明了接下来要在服务器上做什么。', // 233df28e
    'pnow.reach.unknown': '面板未及时响应，因此尚不清楚该表是否已更新。列表会自动重新读取；如果此行仍在，请点击“重试”。', // 9c664f10
    'err.REACH_BUSY': '此服务器上正在进行另一项更改。未更改任何内容。请在其结束后点击“重试”。', // f0564f29
    'err.REACH_NOT_RUN': 'Agent 没有响应，因此访问范围表未更新。未作其他任何更改。请一分钟后点击“重试”；如果再次失败，Agent 日志会说明原因（sudo journalctl -u celikpanel-agent | grep "site reach"）。', // 0ccb18f7
    'slim.reach.title': '此网站的程序在此服务器上可访问的内容', // bbfb3c8b
    'slim.reach.ownerPorts': '服务器所有者还允许此网站的程序访问此处的以下端口：{list}。', // 1497e1b6
    'slim.reach.ownerAny': '服务器所有者允许所有网站的程序访问此处的以下端口，但 CelikPanel 不对网站开放的端口除外：{list}。', // 6cd058a6
    'slim.reach.file': '这些端口在服务器上的 {file} 中设置，CelikPanel 绝不会更改该文件。', // acabcc1e
    'reach.portOnly': '该应用只能在此端口上响应：发往它所打开的其他任何端口的连接都无法到达该应用。', // 9ad61705
    'reach.cache': '此服务器上的网站无法访问此缓存服务器：其程序和 PHP 只能访问此服务器的 Web、邮件、DNS 和数据库服务以及它们自己的端口。服务器所有者可以放行某个网站（/etc/celikpanel-reach/allow.nft）。', // f6c0b314
    'reach.tasksMail': '一个网站的任务和程序最多可同时与此服务器保持四个邮件连接。', // 3e5c08ad
    'svcapps.reason.reach_entry': 'CelikPanel 无法让此应用在此服务器上通过自己的端口响应，因此未启动该应用，也未作其他任何更改。服务器管理员可在“监控”中查看原因；在那里解决后，请重试。', // 86b8b369
    'nodesandbox.why.reach_entry': '无法在此服务器上为其分配端口', // 5fce85aa
    'err.APP_REACH_ENTRY': 'CelikPanel 无法在此服务器上为此程序分配端口，因此未启动该程序，也未作其他任何更改。服务器管理员可在“监控”中查看原因；在那里解决后，请重试。', // 5c68446d
    'err.APP_REACH_ENTRY.held': '端口 {port} 正被此服务器上的另一个程序使用，因此未分配给此程序，也未更改任何内容。服务器管理员必须释放该端口；然后重新启动此程序。', // c2873672
    'err.RUNTIME_APP.reach_entry': '未更改任何内容：CelikPanel 无法在此服务器上为此程序分配端口。服务器管理员可在“监控”中查看原因；在那里解决后，请重试。', // 8943e964
    'pnow.reach_syncookies_always.title': '访问范围表省去了一项检查：此服务器对每个连接都以 SYN cookie 响应', // 442da7d3
    'pnow.reach_web_account.title': '{domain} 的 Node.js 程序以 Web 服务器的账户运行，不受任何网站限制的约束', // b860bf3e
    'pnow.reach_web_account.body': '它由较早的版本创建，当时程序以共享的 Web 服务器账户（{other}）运行。访问范围表和端口防护按每个网站自己的账户进行判断，因此二者都不限制此程序：它可以访问此服务器的其他服务和其他网站的程序，并在任意空闲端口上响应。请打开该网站，在其“网站”部分点击“以网站自己的用户运行”：其文件会改归该用户所有，程序会重启；如果没有响应，一切都会恢复原状。如果仍无法解决，请移除该程序并重新添加：新程序会以网站自己的用户运行。改用后，此行会消失。', // e3c99e2d
    'pnow.reach_web_account.action': '打开网站', // 69ad873c
    'pnow.reach_wide_listen.title': '{domain} 的程序正在监听此服务器上{value}个不属于它们的端口', // 0518710a
    'pnow.reach_wide_listen.action': '打开网站', // 69ad873c
    'pnow.reach_low_port_start.title': '非 root 账户可以使用此服务器上从{value}开始的端口，低于通常的1024', // 6aa52dfd
    'pnow.reach_low_port_start.body': 'net.ipv4.ip_unprivileged_port_start 为 {value}，因此网站的程序也可以监听低于1024的空闲端口。对于此服务器，访问范围表会遵循该设置；对于此服务器之外的客户端，在防火墙放行的情况下，此类程序可以通过 SYN cookie 响应（在该端口遭受洪泛时，或 tcp_syncookies 为2时）。由服务器所有者将其改回：sudo sysctl -w net.ipv4.ip_unprivileged_port_start=1024，并在 /etc/sysctl.d/99-unprivileged-port-start.conf 中写入该行，以便重启后继续生效。CelikPanel 会在几分钟内检测到，此行随后消失。', // f9d2286b
    'pnow.reach_ports_unproven.title': '{domain} 已受到限制，但其程序的端口没有条目', // ba3a045a
    'pnow.reach_ports_unproven.body': '该网站的系统账户已在访问范围表中，因此其代码受到限制，但无法证实它是此网站的账户（{detail}）。在证实之前，该网站的程序不会响应此服务器上的任何访问，包括 Web 服务器。请打开该网站查看其账户有什么问题，然后点击“重试”。', // d52dd2ea
    'pnow.reach_ports_unproven.action': '重试', // d8b8392e
    'pnow.reach_seen.kind_unproven': '在证实账户属于此网站之前，此网站的程序没有端口条目（关于其账户的那一行会说明原因）。', // 3d5244e1
    'pnow.reach_turned_off.body_masked': '在此服务器上已屏蔽：{domain}。该表未加载，因此此服务器上的网站在此处的访问范围不受限制，其程序可以在任意端口上响应。“重新启用”无法解除屏蔽，因此在您于服务器上运行 sudo systemctl unmask {domain} 之前，它不起任何作用；运行之后，请点击“重新启用”。', // 1a2ec9d5
    'pnow.reach_off_loaded.body_masked': '在此服务器上已屏蔽：{domain}。该表仍处于加载状态：其限制在服务器重启前一直有效，在此期间 CelikPanel 会继续将新程序的端口添加到表中。“重新启用”无法解除屏蔽，因此在您于服务器上运行 sudo systemctl unmask {domain} 之前，它不起任何作用；运行之后，请点击“重新启用”。', // a7efd080
    'pnow.reach_missing.body_noguard': '有人在此服务器上运行了 nft flush ruleset，或该表在系统启动时未加载，因此网站可以访问此服务器的其他服务，例如 Redis 和邮件签名服务。网站继续运行。负责重新加载该表的 celikpanel-reach-guard.timer 在此服务器上未启用，因此在加载之前会一直如此：请点击“重试”，或在服务器上运行 sudo systemctl restart celikpanel-reach.service。运行 sudo systemctl enable --now celikpanel-reach-guard.timer 可重新启用守护程序。', // 0bc927d7
    'err.REACH_SITE_REFUSED': '未创建新网站：CelikPanel 无法将其账户纳入此服务器上所有网站都须遵守的限制。请一分钟后重试；如果再次被拒绝，请联系服务器管理员。', // 145efda1
    'life.app.notRestored': '操作未成功，且恢复原状也未完成，因此该应用目前可能未在运行。服务器管理员可在“审计日志”中查看原因并修复该网站；然后请重试。', // 49374c56
    'pnow.reach_not_installed.title_loaded': '访问范围表正在限制此服务器上的网站，但 CelikPanel 没有相关记录', // 06637ceb
    'pnow.reach_not_installed.body_loaded': 'CelikPanel 的访问范围表已在此服务器上加载并正在限制网站，但面板没有将其就位的记录（执行该操作的步骤被中断）。请点击“重试”：它会写入该记录。如果失败，此行会说明原因。', // 5f8c4f5d
    'pnow.reach_not_installed.body_loaded_why': 'CelikPanel 的访问范围表已在此服务器上加载并正在限制网站，但面板无法记录其已就位：{domain}。解决该问题后，请点击“重试”：它会写入该记录。', // f9fdccd1
    'pnow.reach_seen.kind_closed_cache': '端口 {port} 是此服务器的共享缓存（Redis 或 Memcached），有意不对网站开放：任何获准进入的网站都可以读取和更改其他网站保存的内容。只有服务器所有者才能通过在 {file} 中为某个网站的账户添加条目，对该网站开放此端口。', // ba425bf0
    'pnow.reach_seen.leaves_dropped': '该端口获得允许后，或上次拒绝过去24小时后，此行会自动消失。如果该端口是内核可能分配给普通连接的端口（默认从32768起），那么在程序停止监听该端口后，关于其程序响应的那一行也会消失。', // bbc8980b
    'err.APP_REACH_ENTRY.held_admin': '端口 {port} 正被此服务器上的{holder}使用，因此未分配给此程序，也未更改任何内容。请在服务器上释放该端口（sudo ss -ltnp 会显示正在监听它的程序）；然后重新启动此程序。', // e3994e96
    'err.HOSTING_REACH_ENTRY.held_admin': '端口 {port} 正被此服务器上的{holder}使用，因此未分配给该网站的程序：更改未保存，之前的设置仍然有效。请在服务器上释放该端口（sudo ss -ltnp 会显示正在监听它的程序）；然后重新保存。', // 85bc1eb5
    'reach.holder.root': '系统管理员账户（root）', // 48e1bd44
    'reach.holder.service': '某项系统服务', // cfbf58d2
    'reach.holder.site': '另一个网站的程序', // f4326fde
    'reach.holder.account': '另一个账户的程序', // 963ee3a2
    'svcapps.op.askAdmin': '服务器管理员可在此页面上查看原因；请联系管理员，并在问题解决后重试。', // ad40cf92
    'err.NODE_ENV_REFUSED.not_node': '此网站不是 Node.js 网站，因此没有应用环境。未更改任何内容。', // 6f50d3a0
    'err.NODE_ENV_REFUSED.no_site': '未找到此网站；它可能已被移除。未更改任何内容。请重新打开域名列表。', // a36cbe40
    'err.NODE_ENV_REFUSED.invalid_request': '无法从此页面读取这些值，因此未更改任何内容。请重新加载页面并重新保存。', // 092517b5
    'err.NODE_ENV_REFUSED.env_too_many': '最多可设置{max}个值，因此未更改任何内容。请移除一些后重新保存。', // 614c7e2c
    'err.NODE_ENV_REFUSED.env_name': '名称 {name} 无法使用：名称由大写字母、数字和 _ 组成，以字母开头，最多64个字符。未更改任何内容。请更正后重新保存。', // e32de1da
    'err.NODE_ENV_REFUSED.env_reserved': '名称 {name} 由 CelikPanel 设置，或会改变程序的加载方式，因此不能在此处设置。未更改任何内容。请将其移除并重新保存。', // 97b687d7
    'err.NODE_ENV_REFUSED.env_twice': '名称 {name} 出现了两次；未更改任何内容。请移除其中一个并重新保存。', // faefb6af
    'err.NODE_ENV_REFUSED.env_secret_new': '机密值 {name} 首次保存时需要填写值。未更改任何内容。请输入其值并重新保存。', // f9c764ad
    'err.NODE_ENV_REFUSED.env_secret_short': '机密值 {name} 少于{min}个字符；过短的值无法在日志中隐藏。未更改任何内容。请输入更长的值并重新保存。', // f3bb38df
    'err.NODE_ENV_REFUSED.env_value': '{name} 的值必须是一行文本，长度为1到4096个字符。未更改任何内容。请更正后重新保存。', // 4f3b8032
    'err.NODE_ENV_REFUSED.env_values': '其中一个值无法使用，因此未更改任何内容。请检查名称和值，然后重新保存。', // c14e7fd0
    'err.NODE_ENV_REFUSED.agent_unreachable': '服务器没有响应，因此尚不清楚这些值是否已保存。正在重新读取：仅在缺失时才需重新输入。', // 81db412d
    'err.NODE_ENV_REFUSED.build_mismatch': '此服务器上的面板与其 Agent 版本不同，因此未更改任何内容。由服务器管理员完成面板的更新；然后请重新保存。', // 7aee3e90
    'err.NODE_ENV_REFUSED.env_file': '无法读取或写入服务器上该应用的环境文件，因此尚不清楚这些值是否已保存。由服务器管理员检查该文件；然后请重新保存。', // 3d343d7b
    'err.NODE_ENV_REFUSED.env_edited': '服务器上该应用的环境文件中有并非在此处设置的值（它们是直接在服务器上添加的），因此未更改任何内容。由服务器管理员将其添加到此处以便保留，或从该文件中移除；然后请重新保存。', // 19aea842
    'pnow.reach_not_run.title': '面板启动后，访问范围表未能就位', // 20275402
    'pnow.reach_not_run.body': '服务器持续繁忙或 Agent 没有响应，因此尚未限制网站在此服务器上的访问范围。网站继续运行。请点击“重试”；如果再次失败，Agent 日志会说明原因（sudo journalctl -u celikpanel-agent | grep "site reach"）。', // a4eee9bd
    'pnow.reach_not_run.action': '重试', // d8b8392e
    'pnow.reach_turned_off.body_removed': 'celikpanel-reach.service 的文件已从此服务器上移除，且该表未加载，因此此服务器上的网站在此处的访问范围不受限制，其程序可以在任意端口上响应。CelikPanel 会让其保持停用。请点击“重新启用”：CelikPanel 会重新写入该文件、启用该服务并加载该表。', // 96ef72f7
    'pnow.reach_off_loaded.title': '访问范围表将在下次重启后停用，但目前仍然生效', // 45e1d51c
    'pnow.reach_off_loaded.body': 'celikpanel-reach.service 已停用，但该表仍处于加载状态：其限制在服务器重启前一直有效，在此期间 CelikPanel 会继续将新程序的端口添加到表中。重启后，网站将不再受限制。如需保留，请点击“重新启用”。如需现在完成停用，请在服务器上运行：sudo systemctl disable --now celikpanel-reach-guard.timer; sudo nft delete table inet celikpanel_reach', // 6b577b4e
    'pnow.reach_off_loaded.body_removed': 'celikpanel-reach.service 的文件已从此服务器上移除，但该表仍处于加载状态：其限制在服务器重启前一直有效，在此期间 CelikPanel 会继续将新程序的端口添加到表中。如需保留，请点击“重新启用”：CelikPanel 会重新写入该文件并启用该服务。如需现在完成停用，请在服务器上运行：sudo systemctl disable --now celikpanel-reach-guard.timer; sudo nft delete table inet celikpanel_reach', // c367bc71
    'pnow.reach_off_loaded.action': '重新启用', // eb549221
    'pnow.reach_kept_sets_missing.title': '新网站和新程序未被添加到访问范围表', // 9d2af4b4
    'pnow.reach_kept_sets_missing.body': 'CelikPanel 保留的已修改文件 {domain} 中缺少由 CelikPanel 保持最新的集合（nft：{other}），因此新程序不会启动，新网站也不受限制。请放回 CelikPanel 的文本，或将这些集合添加到您的版本中，然后点击“重试”。', // 764a3bdd
    'pnow.reach_kept_sets_missing.action': '重试', // d8b8392e
    'pnow.reach_start_refused.title': '{domain} 的一个程序未启动', // 8fc05248
    'pnow.reach_start_refused.title_stopped': '{domain} 的一个已停止的程序在访问范围表中尚无条目', // b5d6fb64
    'pnow.reach_start_refused.body_set': 'nft 无法更改已加载的访问范围表，因此端口 {other} 上的程序未启动：{detail}。请点击“重试”：CelikPanel 会根据其记录重新加载该表；然后在该网站的页面上启动此程序。', // 2d68715b
    'pnow.reach_start_refused.body_record': 'CelikPanel 无法在此服务器上写入其访问范围表记录，因此端口 {other} 上的程序未启动：{detail}。请检查磁盘是否有可用空间（df -h /），点击“重试”，然后在该网站的页面上启动此程序。', // cff9e584
    'pnow.reach_start_refused.body_kept_file': '访问范围表文件在此服务器上被修改过，CelikPanel 会按原样保留；其中缺少端口 {other}，因此该程序未启动。请放回 CelikPanel 的文本或将该端口添加到文件中，点击“重试”，然后在该网站的页面上启动此程序。', // 8b837693
    'pnow.reach_start_refused.body_port_held': '端口 {other} 上的程序未启动：{detail}。解决后，请在该网站的页面上启动它。', // e9a7385b
    'pnow.reach_start_refused.body_stopped': '端口 {other} 上的程序保持停止状态，且无法写入其条目：{detail}。停止期间不会有任何访问被拒绝。从面板启动时，它会先获得条目；以其他方式启动时（手动启动或服务器重启时启动），它会在没有条目的情况下运行，不响应此处的任何访问。请点击“重试”立即写入。', // 7d8f447e
    'pnow.reach_start_refused.action': '重试', // d8b8392e
    'pnow.reach_start_refused.open': '打开网站', // 69ad873c
    'pnow.reach_owner_entry_unused.title': '您对访问范围表的补充内容中有一个不属于任何网站的账户', // ee200def
    'pnow.reach_owner_entry_unused.body': '{domain} 将端口 {other} 分配给账户编号 {value}，但此服务器上目前没有网站使用该账户（其网站已被删除）。以后以该编号创建的网站会获得这些端口。如果不需要，请移除该行，然后在服务器上运行：sudo nft -f {domain}', // 775a4c0a
    'pnow.reach.turnOnProgress': '正在重新启用访问范围表', // e327760a
    'pnow.reach.turnOnStep': 'CelikPanel 正在写入缺少的内容，启用 celikpanel-reach.service 及其守护程序，并加载该表', // a6704844
    'pnow.reach.turnedOn': '访问范围表已启用并已加载。', // 8c467e63
    'pnow.reach_seen.title': '{domain} 的代码访问此服务器上的端口 {port} 被拒绝', // 5bedc314
    'pnow.reach_seen.title_dropped': '{domain} 的一个程序在不属于它的端口 {port} 上响应', // 68a8b8bb
    'pnow.reach_seen.mail': '端口 25：它试图在未登录的情况下将邮件交给此服务器。从此服务器发送邮件必须先登录，因此被拒绝。网站所有者可使用邮箱的名称和密码通过端口 587 发送；如果此服务器自己的587也拒绝网站（邮件规则），则可通过外部服务商的465或587发送；该网站的卡片会告知他们。您无需更改任何内容。', // d069b389
    'pnow.reach_seen.refused': '其代码试图访问此处的端口 {port}，但被拒绝。', // d941febb
    'pnow.reach_seen.dropped': '有程序或客户端连接到了该端口（此服务器上的某个程序，或防火墙放行时的外部客户端），而其响应被丢弃，因为该端口未记录为它自己的端口。', // 27b700ed
    'pnow.reach_seen.kind_closed': '端口 {port} 有意不对网站开放：它是此服务器的一项服务，网站不得访问（网站的代码直接写入自己的文件，绝不通过 SSH 连接此服务器）；只有服务器所有者才能通过在 {file} 中为某个网站的账户添加条目，对该网站开放此端口。', // 5be8d980
    'pnow.reach_seen.kind_site': '端口 {port} 属于 {holder} 的程序。网站应通过公开名称访问另一个网站，绝不通过其程序的端口。', // b7986f63
    'pnow.reach_seen.kind_service': '端口 {port} 是此服务器的一项服务（由 root 或某个系统账户监听）。', // 3de2431e
    'pnow.reach_seen.kind_account': '此服务器上另一个账户的程序正在监听端口 {port}。', // 4b9212d4
    'pnow.reach_seen.kind_nothing': '目前此处没有其他 TCP 程序监听端口 {port}；此刻已停止的服务或使用 UDP 的服务不会在此显示。', // f432ff49
    'pnow.reach_seen.owner_reach': '如果此网站必须访问该端口，由服务器所有者在所有者文件 {file} 中为该网站的账户编号 {account} 添加条目；该文件顶部的说明介绍了具体方法。', // 6061d01c
    'pnow.reach_seen.owner_listen': '如果其程序必须在该端口上响应，由服务器所有者在所有者文件 {file} 中为该网站的账户编号 {account} 添加条目；该文件顶部的说明介绍了具体方法。', // 3c7c3fc7
    'pnow.reach_seen_more.title': '此服务器上还有{value}次网站代码被拒绝的情况', // 11698b60
    'pnow.reach_seen_more.body': '上方各行列出了前20次；这些行消失后，其他行会显示出来。在服务器上，sudo nft list set inet celikpanel_reach reach_seen 会列出全部。', // aa61c155
    'pnow.reach_seen_scan.title': '{domain} 的代码尝试了此服务器上的{value}个不同端口', // 2aa90d90
    'pnow.reach_seen_scan.body': '最近一天，此网站的代码在此处尝试了{value}个不同的端口；这正是扫描的表现。前十个：{list}。此处不提供开放这些端口的选项。请检查该网站的代码和程序，如果持续发生，请暂停该网站。上次拒绝过去24小时后，此行会消失。', // 7f17a4bf
    'slim.reachMail.title': '此网站的邮件不会以这种方式发送', // 34c100ef
    'slim.reachMail.body': '该网站的代码（联系表单或邮件插件）试图在未登录的情况下将邮件交给服务器，服务器拒绝了：发送邮件必须先登录。请在该网站的邮件设置中，使用邮箱的名称和密码通过端口 587 发送；如果此服务器在该端口上也拒绝该网站，请通过外部邮件服务商的端口 465 或 587 发送。该网站的其他部分不受影响。', // ece057f5
    'pnow.reach_seen.title_unlisted': '{domain} 的代码在此服务器上被拒绝；其端口未列出', // 6c5474f1
    'pnow.reach_seen.unlisted': '此网站的尝试被拒绝；未列出其端口，因为当时被拒绝尝试的列表已满。这并不表示原因出在此网站：当列表即将填满时，它自己的那一行会指出填满它的网站，并说明该怎么做。', // 2f4926c2
    'pnow.reach_seen.kind_closed_never': '端口 {port} 有意不对网站开放，也没有任何方式可以对网站开放它：它是此服务器的一项服务（面板、邮件系统、DNS 服务器、数据库工具，或网站代码从不需要的 FTP，因为代码直接写入自己的文件），网站不得访问。网站的代码不得使用它；如果服务器所有者的某项服务必须供网站访问，应使用另一个端口，所有者可以在 {file} 中开放该端口。', // b220ffee
    'pnow.reach_seen.leaves_unlisted': '上次拒绝过去24小时后，此行会自动消失。', // b59ff968
    'pnow.reach_seen_full.title': '此服务器上网站被拒绝访问的列表即将填满：4096个条目中已有{other}个', // fa1a90d1
    'pnow.reach_seen_full.body': '其中{value}个是 {domain} 的尝试。列表已满时，网站的尝试仍会被拒绝，但新的尝试不会列出：仅在此期间被拒绝的网站会有一行不含端口的提示。请查看该网站：打开它，检查其代码和程序，如果持续发生，请将其暂停。无需任何人清空列表：每个条目在上次拒绝过去24小时后会自动消失，因此列表会在24小时内清空；条目数低于其容量的90%时，此行会消失。', // fc6192fd
    'pnow.reach_local_range_low.title': '此服务器的本地端口范围从{value}开始，低于不对网站开放的端口', // 842b2a8f
    'pnow.reach_local_range_low.body': 'net.ipv4.ip_local_port_range 已被更改为从{value}开始。内核可能分配给普通连接的端口无法在所有状态下都对网站关闭，因此端口 {list} 上的服务只在通常状态下不对网站开放。CelikPanel 不会更改内核设置。由服务器所有者在 /etc/sysctl.d/ 下自己的文件中将该范围设置为从 {other} 以上开始，内核的默认值即符合要求：sudo sysctl -w net.ipv4.ip_local_port_range="32768 60999"，在 /etc/sysctl.d/99-local-port-range.conf 中写入 net.ipv4.ip_local_port_range = 32768 60999 这一行可使其在重启后继续生效。CelikPanel 会在大约五分半钟内检测到，此行随后消失。在范围被调低之后、CelikPanel 重新写入该表之前（大约五分半钟内；重启后则在面板的第一个步骤时），网站自己的程序可能拒绝了 Web 服务器与其建立的大约一半连接。', // 2cd4627b
    'pnow.reach_syncookies_always.body': '此服务器上的 net.ipv4.tcp_syncookies 为2，因此该表无法判断新的 TCP 连接由哪个程序响应，并省去了这项检查：如果网站的程序监听了不属于它的空闲端口，就可能收到此服务器的程序在该端口上首先发送的内容（密码或包含凭据的请求）；它的响应仍会被拒绝，除非本地客户端自己的端口号恰好是该网站的端口之一，或是所有者开放的条目。该表的其余部分均有效。在 CelikPanel 检测到更改并重新写入该表之前（最多约五分半钟；重启后则直到面板的第一个步骤），此服务器的程序无法通过 TCP 连接到位于1024及以上端口的服务，例如数据库和邮件过滤器，而 Web 服务器后面的网站自有程序会返回错误。由服务器所有者将其改回内核默认值1：sudo sysctl -w net.ipv4.tcp_syncookies=1，并在 /etc/sysctl.d/99-tcp-syncookies.conf 中写入 net.ipv4.tcp_syncookies=1 这一行，以便重启后继续生效。CelikPanel 会在几分钟内检测到，自动恢复该检查，此行随后消失。', // fb24ed8a
    'pnow.reach_wide_listen.body': '前十个：{list}。此服务器的程序无法在这些端口上连接到它们（net.ipv4.tcp_syncookies 为2时除外：如关于 SYN cookie 的那一行所述，此时这样的程序可能收到此服务器的程序在这些端口上首先发送的内容），但只要此网站占用这些端口，此服务器上的新程序就无法分配到其中任何一个，而端口被它占用的程序也无法启动。请打开该网站并停止其程序；如果持续发生，请暂停该网站。它释放这些端口后，此行会在五分钟内消失。', // 4c39e13e
    'pnow.reach_seen.leaves': '该端口获得允许后，或上次拒绝过去24小时后，此行会自动消失。', // d63019eb
    'err.HOSTING_REACH_ENTRY': 'CelikPanel 无法在此服务器上为该网站的程序分配端口，因此更改未保存，之前的设置仍然有效。服务器管理员可在“监控”中查看原因；在那里解决后，请重新保存。', // a7ee9dcc
    'err.HOSTING_REACH_ENTRY.held': '端口 {port} 正被此服务器上的另一个程序使用，因此未分配给该网站的程序：更改未保存，之前的设置仍然有效。服务器管理员必须释放该端口；然后请重新保存。', // 40d975c6
    'runtime.risk.inside_services': '打开到此服务器自身各项服务的连接：Web 服务器、数据库、邮件登录端口、DNS、该网站自己的程序、服务器所有者已开放的内容，以及其账户可以打开的本地套接字；凡有登录要求的，各自仍会要求登录。在尚未限制网站在此服务器上的访问范围期间（服务器管理员可在“当前问题”中看到），还包括在此监听的其他所有内容，其他网站的程序和 CelikPanel 自己的端口也在内', // df609893
    'err.RUNTIME_APP.port_taken': '未更改任何内容：此服务器上没有可供程序使用的空闲内部端口。由服务器管理员移除未使用的程序；如果有网站的程序占用了不属于它们的端口，可在“当前问题”中看到。', // adcc9429
    'pnow.reach_unsupported.title': '未限制网站在此服务器上的访问范围：未安装 nftables', // d5e428af
    'pnow.reach_unsupported.body': '此服务器没有 nftables（即其 nft 程序），因此 CelikPanel 无法使其访问范围表就位，网站可以访问在此服务器上监听的所有内容，包括其他网站的程序。网站继续运行。由服务器所有者安装发行版的 nftables 软件包（Debian 和 Ubuntu：sudo apt install nftables；Arch：sudo pacman -S nftables）。然后在此处点击“重试”：CelikPanel 会立即使该表就位。除此之外，在面板下次启动（sudo systemctl restart celikpanel-panel）之前，该表不会就位；面板启动几分钟后，该表才会就位。安装 nftables 后，大约五分钟内，此行会变为提示该表未就位并提供“重试”的另一行，直到该表就位。', // 546c718e
    'pnow.reach_unsupported.action': '重试', // d8b8392e
    'pnow.reach_not_in_place.title': '未限制网站在此服务器上的访问范围：访问范围表未就位', // 2c2f8174
    'pnow.reach_not_in_place.body': 'CelikPanel 的访问范围表在此服务器上未就位，因此网站可以访问在此监听的所有内容，包括其他网站的程序。网站继续运行。在面板下次启动之前，该表不会自动就位。请点击“重试”；如果没有效果，Agent 日志会说明原因（sudo journalctl -u celikpanel-agent | grep "site reach"）。', // e3dbc202
    'pnow.reach_not_in_place.action': '重试', // d8b8392e
    'life.app.reach': '操作未成功：CelikPanel 无法在此服务器上为该程序分配端口，因此已恢复原状，该程序重新以共享的 Web 用户运行。服务器管理员可在“当前问题”中查看原因；在那里解决后，请重新切换。', // 3be31881
    'users.createFailed': '未创建用户', // 88023e5b
    'users.changeFailed': '未进行更改', // 6b856b21
    'plans.saveFailed': '未保存套餐', // 8003e406
    'plans.deleteFailed': '未删除套餐', // b0588478
    'dnssec.signFailed': '未为区域签名', // 3e112205
    'domains.deleteFailed': '未删除域名', // 53f661dd
    'backup.createFailed': '未创建备份', // 4b945628
    'backup.restoreFailed': '未还原备份', // 54a95501
    'backup.deleteFailed': '未删除备份', // b50da61c
    'backup.downloadFailed': '无法下载备份', // 3a72fd64
    'backup.auto.saveFailed': '未保存备份计划', // c45f1593
    'mailauth.autoFailed': '自动邮件设置未加入队列', // 8f391a98
    'mailauth.keyFailed': '未创建 DKIM 密钥', // 7745e36a
    'mailauth.applyFailed': '记录未添加', // 21872b83
    'mail.quotaFailed': '未更改邮箱的最大容量', // 888e851e
    'mail.deleteAccountFailed': '未删除邮箱', // a1ee2fc9
    'mail.deleteForwarderFailed': '未删除转发', // 204e51f8
    'databases.deleteDbFailed': '未删除数据库', // da653f67
    'addons.grantFailed': '未授予附加项', // cb147780
    'addons.revokeFailed': '未收回附加项', // 15654d35
    'panelCert.failedTechnical': '未能签发 {domain} 的证书。面板继续使用当前证书。原因见“技术详情”：请解决后重新申请证书。', // a59f84a4
    'secret.shownOnce': '此密码仅在此时显示。请复制并妥善保管：它不会被存储，也无法再次显示。', // d3658f78
    'secret.copy': '复制密码', // e8cd8b5d
    'secret.saved': '我已保存，关闭', // 85f0ca76
    'secret.copied': '已复制。', // d249818e
    'secret.copyFailed': '无法复制。请选中密码并手动复制。', // 667343dc
    'ddb.title': '数据库', // 61d2afe2
    'ddb.subtitle': '{domain} 的数据库', // dd494af3
    'ddb.create': '创建数据库', // 5d16b650
    'ddb.creating': '正在创建…', // c79ed949
    'ddb.formTitle': '新建数据库', // be755201
    'ddb.name': '数据库名称', // e97a0773
    'ddb.prefix': '其完整名称将为 {name}', // e5686563
    'ddb.tooLong': '此名称超长{over}个字符：请缩短。', // 32ba27c7
    'ddb.tooLongUnderscores': '此名称超长{over}个字符：请缩短，或减少下划线（每个下划线按两个字符计算）。', // 5f47e3bb
    'ddb.nameCharacters': '名称只能包含字母 a–z、数字和下划线（不能包含带重音的字母、连字符或空格）。', // d0c72c1b
    'ddb.type': '数据库引擎', // 814f6923
    'ddb.password': '密码', // e7cf3ef4
    'ddb.passwordPlaceholder': '强密码', // c7353a2e
    'ddb.createdAt': '创建时间：', // 22d435a3
    'ddb.namePasswordRequired': '请输入名称和密码。', // a7984ca9
    'ddb.created': '已创建数据库 {name}', // a9cd2359
    'ddb.createFailed': '未创建数据库', // f4a3c79a
    'ddb.confirmDelete': '删除数据库 {name}？其所有数据都会丢失；此操作无法撤销。', // 4bb2579e
    'ddb.deleted': '已删除数据库 {name}', // 05cf352e
    'ddb.deleteFailed': '未删除数据库', // da653f67
    'err.service_operation_busy.settling': '未启动任何操作：面板尚无法记录上一次服务器更改的结束，正在读取服务器所执行的内容（被中断的安装会先再运行一次）。无需任何人处理：该更改完成后，此状态会自动结束。然后请再次点击同一按钮。', // 06ea3230
    'err.service_operation_rerun_host_busy': '由于服务器持续繁忙（软件包管理器或其他更改），无法重新运行被中断的更改；其首次运行执行了什么尚不清楚。作为管理员，请您在该组件的页面上检查其状态，并在需要时重新启动更改。现在可以再次进行其他更改。', // 957c3ad0
    'err.service_operation_reread_host_busy': '由于服务器持续繁忙，无法读取被中断的更改的结果；是否已完成尚不清楚。作为管理员，请您在其页面上检查状态，并在需要时重新启动。现在可以再次进行其他更改。', // 423002b9
    'err.service_operation_busy.unsettled': '未启动任何操作：面板无法记录上一次服务器更改的结束。作为服务器所有者，请您先检查服务器 Agent（sudo systemctl status celikpanel-agent；如已停止，请启动），然后运行 sudo systemctl restart celikpanel-panel（只有面板的 Web 进程会重启；网站、邮件和 DNS 继续运行）。面板启动时会记录已执行的内容。然后请再次点击同一按钮。', // 97d194dc
    'rbak.settings.title': '远程备份', // 067b6e54
    'rbak.settings.desc': '将网站备份的副本存放在此服务器之外的存储中', // e1ebbcce
    'rbak.title': '远程备份目标', // 8969636a
    'rbak.intro.server': '备份目标是由您控制的、位于别处的存储：S3 兼容的对象存储或 SFTP 服务器。每个备份在传送之前都会在此服务器上加密。您可以将备份目标提供给账户；之后他们可以为自己的网站选择该目标。', // 3994dabb
    'rbak.intro.own': '您自己位于别处的存储，即 S3 兼容的对象存储或 SFTP 服务器，用于存放您网站的备份。每个备份在传送之前都会在此服务器上加密。', // 00eeb197
    'rbak.checking': '正在读取远程备份目标…', // 15488372
    'rbak.unknown': '暂时无法读取远程备份目标。未更改任何内容。请重试。', // c3492100
    'rbak.empty': '尚无备份目标', // 9f3adf69
    'rbak.emptyHint': '请添加由您控制的 S3 兼容存储或 SFTP 服务器。没有备份目标时，本地备份仍正常工作。', // b2972571
    'rbak.add': '添加备份目标', // 88954d53
    'rbak.edit': '更改', // c0bf75bd
    'rbak.editNamed': '更改 {name}', // 0363a167
    'rbak.remove': '移除', // c3812fc4
    'rbak.removeNamed': '移除 {name}', // e6a3c4a1
    'rbak.cancel': '取消', // 19766ed6
    'rbak.test': '测试连接', // a7d3d357
    'rbak.kind.s3': 'S3 兼容存储', // 400766ab
    'rbak.kind.sftp': 'SFTP 服务器', // 7660713a
    'rbak.scope.server': '整个服务器', // abbf608b
    'rbak.scope.own': '您的', // 54b26f7d
    'rbak.scope.reseller': '您的服务商的', // 8a4e2ca6
    'rbak.offered': '已提供给账户', // 566dd6fd
    'rbak.offeredByAdmin': '管理员提供以下备份目标；您可以在每个网站的页面上，在“高级 → 备份”中选择：', // 6ac190fe
    'rbak.passCheck': '密码短语标识 {check}', // 4ac2df18
    'rbak.passCheckHint': '此备份目标的密码短语的简短标识，便于您辨别它使用的是哪个密码短语。', // 4e6b06a9
    'rbak.fingerprint': '服务器密钥 {fingerprint}', // 7bcfefbe
    'rbak.lastTest.ok': '上次测试通过：{time}', // 72f06620
    'rbak.lastTest.failed': '上次检查未通过（{time}）：{what}', // 9b0da503
    'rbak.lastTest.none': '尚未测试', // b4c137e3
    'rbak.addRefused.administrator': '此服务器不提供自有远程备份目标。只有管理员才能提供。', // 9e609934
    'rbak.addRefused.reseller': '您的服务商的权限中不包含自有远程备份目标。管理员可以加入此权限。', // e698298f
    'rbak.addRefused.subscription': '您的订阅权限中不包含自有远程备份目标。您的服务商可以加入此权限。', // 52649a60
    'rbak.addRefused.role': '远程备份目标由账户的所有者管理。', // b3f17933
    'rbak.addRefused.tail': '仍可在每个网站的页面上，在“高级 → 备份”中选择管理员提供的备份目标。本地备份继续工作。', // 6848608d
    'rbak.form.addTitle': '添加远程备份目标', // bfaf9ee0
    'rbak.form.editTitle': '更改 {name}', // 0363a167
    'rbak.form.desc': 'CelikPanel 会在保存前测试连接：写入一个小文件，将其读回，然后删除。', // a99d05ee
    'rbak.form.name': '名称', // dcd1d522
    'rbak.form.nameHint': '仅供您自己识别，例如“办公室 NAS”或“B2 存储桶”。', // 65e631a7
    'rbak.form.kind': '类型', // baaddf70
    'rbak.form.kindFixed': '已保存的备份目标无法更改类型。如需其他类型，请添加新的备份目标。', // e7cfcf33
    'rbak.form.endpoint': '端点地址', // be6c76ab
    'rbak.form.endpointHint': '存储服务商的 S3 地址。点击示例即可填入，然后更正其中的区域或账户部分：', // 3a15bae6
    'rbak.form.region': '区域', // d3a008ef
    'rbak.form.regionHint': '如果服务商不要求，请留空。Cloudflare R2 使用“auto”。', // c675e2f2
    'rbak.form.bucket': '存储桶', // c83b6579
    'rbak.form.prefix': '存储桶中的文件夹（可选）', // 8ef85ca8
    'rbak.form.prefixHint': '备份会存放在此文件夹下，例如“celikpanel”。', // 0aad842c
    'rbak.form.accessKey': '访问密钥 ID', // 14eb0f96
    'rbak.form.accessKeyKeep': '已保存：{masked}。留空则保留。', // 87ae9312
    'rbak.form.secretKey': '秘密访问密钥', // 3de6b754
    'rbak.form.secretHint': '加密存储在此服务器上。不会再次显示。', // 08b634f7
    'rbak.form.secretKeep': '已保存一个密钥。留空则保留；它绝不会显示。', // 82e12e79
    'rbak.form.virtualHosted': '虚拟主机式地址（bucket.endpoint）', // e159db6d
    'rbak.form.virtualHostedHint': '默认停用：使用路径式地址（endpoint/bucket），所有 S3 兼容服务商都支持。仅在您的服务商要求时启用。', // 00b69cdc
    'rbak.form.host': '服务器地址', // 8be89710
    'rbak.form.port': '端口', // 72e9a59f
    'rbak.form.user': '用户名', // b82e11da
    'rbak.form.auth': '登录方式', // 11aaa142
    'rbak.form.authPassword': '密码', // e7cf3ef4
    'rbak.form.authKey': '私钥', // 477bf990
    'rbak.form.sftpSecretKeep': '已保存密码或密钥。两项均留空则保留；它绝不会显示。', // e593e9dd
    'rbak.form.password': '密码', // e7cf3ef4
    'rbak.form.privateKey': '私钥', // 477bf990
    'rbak.form.privateKeyHint': '请粘贴完整的私钥（OpenSSH 或 PEM 格式，本身不带密码短语）。私钥会加密存储，不会再次显示。', // 0eb6763e
    'rbak.form.path': '服务器上的文件夹', // 21b418c1
    'rbak.form.pathHint': '例如 /backups/celikpanel。该文件夹必须存在，且此用户必须能够写入。', // 729a0717
    'rbak.form.offer': '提供给账户', // 32be62f7
    'rbak.form.offerHint': '之后代理商和客户可以为自己的网站选择此备份目标。他们只能看到其名称和类型，绝不会看到其设置。', // b1cf8637
    'rbak.form.passphrase': '密码短语', // e7611f05
    'rbak.form.passphraseAgain': '再次输入密码短语', // 47b97578
    'rbak.form.passphraseHint': '至少{min}个字符。传送到此备份目标的每个备份都用它加密。', // aded8af8
    'rbak.form.passphraseShort': '密码短语必须至少包含{min}个字符。', // b16c4c43
    'rbak.form.passphraseMismatch': '两次输入的密码短语不一致。', // ea08d373
    'rbak.form.writtenDownNeeded': '勾选“我已记下密码短语”后才能保存。', // a200c49c
    'rbak.form.generate': '生成强密码短语', // c2f608b5
    'rbak.form.show': '显示', // 0df6f1ca
    'rbak.form.hide': '隐藏', // ac20a57b
    'rbak.form.passphraseWarning': '请记下此密码短语，并将其妥善保管在此服务器之外的安全位置。不使用 CelikPanel 打开这些备份时需要它。如果此服务器或面板丢失，CelikPanel 无法将其找回，而没有它就无法打开备份。', // 75c41260
    'rbak.form.writtenDown': '我已记下密码短语，并将其保存在安全的地方。', // 113cfbfb
    'rbak.form.passphraseFixed': '密码短语无法更改：已存放在此备份目标的备份需要它。其标识为 {check}。如需使用新的密码短语，请添加新的备份目标。', // 41dfaef3
    'rbak.form.required': '请填写连接所需的所有字段。', // a839a32e
    'rbak.form.save': '测试并保存', // be8494fb
    'rbak.form.saved': '备份目标已通过测试并保存。', // b854fa77
    'rbak.form.saveFailed': '未保存备份目标。', // 9b16d51c
    'rbak.test.title': '连接测试', // 4da16886
    'rbak.test.step.connect': '连接', // 1a2303ed
    'rbak.test.step.write': '写入一个小型测试文件', // 2841215f
    'rbak.test.step.read': '读回该文件', // b2228a90
    'rbak.test.step.delete': '删除该文件', // 2fac7d57
    'rbak.test.passed': '通过', // 284d1e8c
    'rbak.test.failedStep': '未通过', // 6c4eddb4
    'rbak.test.ok': '测试通过：CelikPanel 可以在此处写入、读取和删除。', // 50797fbb
    'rbak.test.lost': '未收到测试的响应，因此结果尚不清楚。未保存任何内容。', // df31ab74
    'rbak.test.lostTodo': '请重新运行测试。', // 987bfbce
    'rbak.hostKey.titleNew': '确认 SFTP 服务器的密钥', // 010a4b64
    'rbak.hostKey.titleChanged': 'SFTP 服务器显示了不同的密钥', // 3c4cf6da
    'rbak.hostKey.intro': '在传送任何内容之前，请确认这确实是您的服务器。以下是它所显示的密钥的指纹：', // 8c0fe5a4
    'rbak.hostKey.howTo': '请在 SFTP 服务器上运行此命令（或请服务器所有者运行），并比较以 SHA256 开头的部分：', // 76ca4e9c
    'rbak.hostKey.otherTypes': '如果该服务器使用其他类型的密钥，请改用相应的文件，例如 ssh_host_ecdsa_key.pub 或 ssh_host_rsa_key.pub。', // 14d5e774
    'rbak.hostKey.changedWarning': '密钥发生变化可能表示服务器已重新安装，也可能表示有人在中间窃听。只有在服务器所有者告知您密钥已更改且指纹一致时，才应确认。', // 425736d4
    'rbak.hostKey.match': '指纹一致', // d247c130
    'rbak.hostKey.noMatch': '指纹不一致', // 60929daa
    'rbak.hostKey.stopped': '未传送或保存任何内容。请检查服务器地址，并向服务器所有者确认它使用哪个密钥。', // 7101303e
    'rbak.hostKey.confirmed': '已确认的指纹：{fingerprint}', // 700c9232
    'rbak.remove.title': '移除 {name}？', // 01c1f025
    'rbak.remove.body': 'CelikPanel 将停止使用此备份目标并移除其计划。已存放在那里的备份不会被删除：它们保留在备份目标，仍可用 gpg 和密码短语打开。', // af7d59fb
    'rbak.remove.confirm': '从 CelikPanel 中移除', // 27f9179e
    'rbak.remove.done': '备份目标已从 CelikPanel 中移除。存放在那里的备份未受影响。', // 410fd639
    'rbak.remove.failed': '未移除备份目标。', // 17e661aa
    'rbak.policies.title': '所有网站的备份计划', // 7fec51ed
    'rbak.policies.intro': '按计划将每个网站的备份传送到整个服务器共用的备份目标。这是面板自动化功能：本地备份及其自己的计划会继续独立工作。', // b3b3eef1
    'rbak.policies.checking': '正在读取所有网站的备份计划…', // 9e6b6c04
    'rbak.policies.unknown': '暂时无法读取所有网站的备份计划。未更改任何内容。请重试。', // 254f4162
    'rbak.policies.empty': '尚无适用于所有网站的备份计划。', // 5d239f30
    'rbak.policies.add': '为所有网站添加备份计划', // b65bd312
    'rbak.policies.needServer': '请先添加备份目标；所有网站的备份计划使用整个服务器共用的备份目标。', // bb69174e
    'rbak.sched.destination': '备份目标', // 293d404a
    'rbak.sched.frequency': '频率', // 7710cdf1
    'rbak.sched.daily': '每天', // b36c2611
    'rbak.sched.weekly': '每周', // 29751324
    'rbak.sched.type': '内容', // f8cf83a7
    'rbak.sched.files': '文件', // abc7e989
    'rbak.sched.full': '文件和数据库', // 17d8fd49
    'rbak.sched.keepDaily': '保留的每日副本数（0–{max}）', // d3f735a4
    'rbak.sched.keepWeekly': '保留的每周副本数（0–{max}）', // a5b36cce
    'rbak.sched.enabled': '已启用', // 13001175
    'rbak.sched.enabledHint': '停用后，计划会保留，但不会传送任何内容。', // 33540878
    'rbak.sched.keepDailyRange': '保留的每日副本数必须是0到90之间的整数。', // 8084f3fe
    'rbak.sched.keepWeeklyRange': '保留的每周副本数必须是0到104之间的整数。', // 17b5af5c
    'rbak.sched.keepNone': '请至少保留一个每日或每周副本。', // 6639858e
    'rbak.sched.save': '保存计划', // 0012e3ae
    'rbak.sched.saved': '计划已保存。', // 0ef6a98b
    'rbak.sched.saveFailed': '未保存计划。', // 66b958d9
    'rbak.sched.off': '停用', // 06f0e210
    'rbak.sched.offDone': '计划已停用。已传送的备份保留在备份目标。', // 2eb5897f
    'rbak.sched.offFailed': '未停用计划。', // f3c22a14
    'rbak.sched.summary': '{frequency}，{type}；保留{daily}个每日副本和{weekly}个每周副本', // 183f8694
    'rbak.sched.paused': '已停用', // ca7981b4
    'rbak.sched.everySite': '所有网站，由管理员设置', // e1654499
    'rbak.sched.heldByAdmin': '此计划由管理员设置；只有管理员可以更改。', // 463b28c9
    'rbak.site.title': '远程副本', // 2e46d4da
    'rbak.site.intro': '此网站的备份副本，存放在此服务器之外的存储中，离开服务器之前会先加密。', // 27aa1ab6
    'rbak.site.checking': '正在读取此网站的远程副本…', // fdae2b50
    'rbak.site.unknown': '暂时无法读取此网站的远程副本。未更改任何内容。请重试。', // e2490fdc
    'rbak.site.noDestination': '尚无可存放此网站备份的远程备份目标。', // 8aa02288
    'rbak.site.addAdmin': '请在“设置 → 远程备份”中添加备份目标，然后返回此处。', // fb201e44
    'rbak.site.addOwn': '请在“我的账户”中添加您自己的备份目标，然后返回此处。', // e8cb96d9
    'rbak.site.askProvider': '请让您的服务商提供备份目标，或加入“自有远程备份目标”权限。', // a8b8e573
    'rbak.site.resumes': '一旦有可用的备份目标，就会显示在此处。在此期间，本地备份继续工作。', // d736740c
    'rbak.site.openSettings': '打开“设置 → 远程备份”', // 658888d7
    'rbak.site.openAccount': '打开我的账户', // f5c5fb2f
    'rbak.site.operations': '最近的传送与还原', // fa34dbf4
    'rbak.site.noOperations': '尚未传送或还原任何内容。', // f0b954c0
    'rbak.site.schedules': '计划', // 221ff19c
    'rbak.site.schedulesNote': '计划会创建新备份并将其传送。这是面板自动化功能；上方的本地备份计划独立工作。', // f5ab4e88
    'rbak.site.noSchedules': '尚无计划传送此网站的备份。', // 42c54d8a
    'rbak.site.addSchedule': '添加计划', // 3d19f1ac
    'rbak.op.upload': '传送到 {destination}', // f6fe8783
    'rbak.op.restore': '从 {destination} 还原', // 361eae2f
    'rbak.op.scheduled': '按计划', // 4724f344
    'rbak.op.started': '开始于 {time}', // 0bcb3dc8
    'rbak.op.finished': '完成于 {time}', // 2c2609d6
    'rbak.op.progress': '进度', // 4664827f
    'rbak.op.sizeUnknown': '大小尚不清楚', // 720d432e
    'rbak.op.bytes': '{done} / {total}', // e7a467ec
    'rbak.phase.waiting': '正在排队', // 937a9137
    'rbak.phase.backup': '正在创建本地备份', // 6eb916af
    'rbak.phase.upload': '正在加密并传送', // 9ab6bff0
    'rbak.phase.verify': '正在备份目标处检查', // 5992a53e
    'rbak.phase.retention': '正在移除超出计划保留数量的副本', // 982cdcfe
    'rbak.phase.download': '正在下载', // 740223b6
    'rbak.phase.import': '正在此服务器上检查下载的备份', // 504ce99f
    'rbak.phase.restore': '正在还原', // a6771d72
    'rbak.phase.done': '完成', // a4c3ed04
    'rbak.send.button': '同时传送到…', // c70218b2
    'rbak.send.rowLabel': '将 {name} 同时传送到远程备份目标', // 207bdac8
    'rbak.send.title': '将副本传送到远程备份目标', // 4890add9
    'rbak.send.body': '{name} 会用备份目标的密码短语加密后传送。本地备份保留在此处。', // 67b7cb9b
    'rbak.send.confirm': '传送', // f6f4688f
    'rbak.send.queued': '传送已开始。此页面会跟踪进度；您可以离开。', // 825ce818
    'rbak.send.already': '此备份已在传送到该目标的途中；此页面会跟踪该次传送。', // 27bd30f0
    'rbak.send.failed': '传送未开始。', // c23cfb2d
    'rbak.objects.title': '备份目标上的备份', // cf74f16f
    'rbak.objects.show': '显示备份目标上的备份', // 3cc011bb
    'rbak.objects.checking': '正在向备份目标查询此网站的备份…', // 8e7d06cc
    'rbak.objects.unknown': '无法读取备份目标的列表。未更改任何内容。请重试。', // bf876b06
    'rbak.objects.empty': '此备份目标上尚无此网站的备份。', // 79b41ecf
    'rbak.objects.manual': '手动传送', // 213a5667
    'rbak.objects.schedule': '按计划', // 4724f344
    'rbak.objects.otherServer': '来自另一台服务器', // 5df36a54
    'rbak.objects.noSidecar': '没有校验和文件', // 0de977a1
    'rbak.objects.noSidecarHint': '旁边的 .json 文件缺失，因此无法比较其校验和。备份自身的完整性检查仍会运行。', // 3e32362f
    'rbak.objects.restore': '还原', // a76e13b9
    'rbak.objects.restoreNamed': '还原 {name}', // 7ad48313
    'rbak.objects.restoreRunning': '此网站正在进行还原；完成后才能启动另一次还原。', // 9ff2ad5e
    'rbak.restore.title': '从远程副本还原？', // 1f0dee8c
    'rbak.restore.from': '{name}，来自 {destination}', // a321dc10
    'rbak.restore.replacesFiles': '此操作会用此备份中的文件替换网站的文件。', // a15caf73
    'rbak.restore.replacesFull': '此操作会用此备份中的内容替换网站的文件及其数据库。', // 6f48147d
    'rbak.restore.replacesDatabase': '此操作会替换此备份中的数据库。', // a0c165c1
    'rbak.restore.safety': '在替换任何内容之前，CelikPanel 会在此服务器上保留当前状态的保险备份；您可以从本地列表中将其还原。', // 41b61e3c
    'rbak.restore.quota': '订阅的磁盘空间配额适用：如果还原内容超出配额，则在替换任何内容之前就会被拒绝。', // 851d3fc0
    'rbak.restore.follow': '下载可能需要一段时间。此页面会跟踪进度；您可以离开。', // 8470ea60
    'rbak.restore.confirm': '还原', // a76e13b9
    'rbak.restore.queued': '还原已开始。此页面会跟踪进度；您可以离开。', // 13136da1
    'rbak.restore.already': '此还原已在进行中；此页面会跟踪进度。', // f0e32fb1
    'rbak.restore.failed': '还原未开始。', // c529fe49
    'rbak.help.title': '远程副本的工作方式', // 04b8a813
    'rbak.help.encrypted': '每个副本在传送之前，都会在此服务器上用备份目标的密码短语加密。存储服务商只能看到加密文件。', // edfa7a1d
    'rbak.help.open': '不使用 CelikPanel，您也可以在任何装有 gpg 的计算机上打开副本：下载 .cpbak.gpg 文件，将密码短语单独存入一个文件（PASSFILE），然后运行：', // e809c3bd
    'rbak.help.openNote': '每个副本旁边的 .json 文件说明它是哪个备份，并保存其校验和；gpg 打开副本时也会检查其自身的完整性。', // 7c16a1c0
    'rbak.help.automation': '按计划传送是面板自动化功能。本地备份及其计划照常工作；即使移除 CelikPanel，已传送的副本仍可使用。', // 97d5ea8b
    'rbak.result.waiting': '等待中', // 6e293a8c
    'rbak.result.in_progress': '进行中', // c1f88e9d
    'rbak.result.retrying': '正在重试', // a6bad3e5
    'rbak.result.done': '已完成', // 11a6767d
    'rbak.result.prerequisite': '前提条件未满足', // f6d858d0
    'rbak.result.verified_failure': '已确认失败', // b0ba9a68
    'rbak.result.unknown': '结果未知', // 9bab3b56
    'rbak.who.label': '由谁处理', // 15f513fc
    'rbak.who.none': '无需处理：没有需要执行的操作', // 0cd5e13a
    'rbak.who.panel': 'CelikPanel，自动', // e0aac22e
    'rbak.who.destination_owner': '备份目标的所有者', // 9b6d7679
    'rbak.who.administrator': '服务器管理员', // 1b3ecf77
    'rbak.who.account_owner': '网站所有者', // 41834141
    'rbak.who.you': '您', // 08b04193
    'rbak.next.label': '下一步', // 1ff57a29
    'rbak.next.generic': '请阅读原因，解决问题，然后重新开始。', // a21b516c
    'rbak.resumes.label': '之后', // 0597f441
    'rbak.resumes.waiting': '它会自动开始。', // 6158b059
    'rbak.resumes.in_progress': '如果面板重启，会检查并继续同一操作。', // 9f030846
    'rbak.resumes.retrying': '同一操作会继续；任何内容都不会重复传送。', // 10c39a26
    'rbak.resumes.failure': '任何操作都不会自动重新运行。请在排除原因后重新启动；下一次计划运行也会重试。', // 6add1c27
    'rbak.resumes.test': '请在更正后重新运行测试；未保存任何内容。', // 9f02510c
    'rbak.resumes.refusal': '未更改任何内容。请在更正后重试。', // 2e4b250e
    'rbak.waiting.what': '正在等待轮到它：远程操作逐个运行。', // d34e30b8
    'rbak.waiting.todo': '无需任何操作；此页面会跟踪该操作。', // f4308090
    'rbak.running.what': '进行中：{phase}。', // f328aba6
    'rbak.retrying.what': '上次尝试未完成：{what}', // dc944851
    'rbak.retrying.todo': '目前无需任何操作：CelikPanel 会自动重试。', // 333d21b9
    'rbak.retrying.at': '下一次尝试：{time}。', // 2f61aaff
    'rbak.done.upload': '已加密、传送并在备份目标处检查。', // 541b3a4c
    'rbak.done.restore': '已下载、检查、解密并还原。之前状态的保险备份在本地列表中。', // 680db6c2
    'rbak.done.todo': '无需任何操作。', // b6150a5c
    'rbak.code.REMOTE_CREDENTIALS.what': '存储不接受该访问密钥、秘密密钥、密码或私钥。', // b71629f4
    'rbak.code.REMOTE_CREDENTIALS.todo': '请在备份目标中输入有效的登录信息，进行测试，然后重新传送。', // 393598a3
    'rbak.code.REMOTE_PERMISSION.what': '存储拒绝了请求：此密钥或用户无权在那里写入、读取、列出或删除。', // b3784eb8
    'rbak.code.REMOTE_PERMISSION.todo': '请在存储服务商处允许此密钥或用户在该存储桶或文件夹中写入、读取、列出和删除，然后重新传送。', // b1e89b61
    'rbak.code.REMOTE_NOT_FOUND.what': '备份目标中指定的存储桶或文件夹不存在。', // 62f7f201
    'rbak.code.REMOTE_NOT_FOUND.todo': '请创建该存储桶或文件夹，或更正备份目标中的名称，然后重新传送。', // b8cb437e
    'rbak.code.REMOTE_HOST_KEY.what': 'SFTP 服务器显示的密钥与之前确认的不同。未传送任何内容。', // 4e3ddb9c
    'rbak.code.REMOTE_HOST_KEY.todo': '请向 SFTP 服务器的所有者确认其密钥是否已更改。只有在确已更改时，才应测试备份目标并确认新指纹。', // 63fd8e58
    'rbak.code.REMOTE_HOST_KEY_CONFIRM.what': '首次连接之前，必须确认 SFTP 服务器的密钥。', // 3a68f3a1
    'rbak.code.REMOTE_HOST_KEY_CONFIRM.todo': '请将该指纹与服务器报告的指纹进行比较，仅在两者一致时确认。', // ef1dca96
    'rbak.code.REMOTE_HOST_KEY_CONFIRM.resumes': '您确认后，测试会使用该密钥重新运行。', // 43365a01
    'rbak.code.REMOTE_FULL.what': '存储已满或已达到其限制。', // b8d5c4b6
    'rbak.code.REMOTE_FULL.todo': '请在存储服务商处释放空间或提高限制，然后重新传送。', // d1178297
    'rbak.code.SERVER_CLOCK.what': '存储拒绝了此服务器的时间：服务器时钟不正确。', // e72351a6
    'rbak.code.SERVER_CLOCK.todo': '请校正此服务器的时钟（启用时间同步），然后重新传送。', // e02740f9
    'rbak.code.REMOTE_SETTINGS.what': '备份目标的某项设置缺失或有误。', // 66de7ae7
    'rbak.code.REMOTE_SETTINGS.todo': '请检查备份目标的每个字段，更正缺失或错误的内容，然后进行测试。', // 8ad24b97
    'rbak.code.REMOTE_DESTINATION_NOT_ALLOWED.what': '此备份目标的地址属于此服务器，或属于私有或保留网络，或者是指向那里的名称。代理商或客户的备份目标必须是另一台计算机的公共地址，因此 CelikPanel 不会连接到它。', // 7d6f59fb
    'rbak.code.REMOTE_DESTINATION_NOT_ALLOWED.todo': '由备份目标的所有者在备份目标中输入存储的公共地址并进行测试。对于位于服务器私有网络中的存储，服务器管理员可以将其添加为提供给账户的备份目标。', // c4575f46
    'rbak.code.REMOTE_DESTINATION_NOT_ALLOWED.what.test': '此地址属于此服务器，或属于私有或保留网络，或者是指向那里的名称。您添加的备份目标必须是另一台计算机的公共地址。未保存也未传送任何内容。', // ed910e58
    'rbak.code.REMOTE_DESTINATION_NOT_ALLOWED.todo.test': '请在备份目标中输入存储的公共地址，然后重新保存。对于位于服务器私有网络中的存储，服务器管理员可以将其添加为提供给账户的备份目标。', // 9c078a5b
    'rbak.code.REMOTE_DESTINATION_NOT_ALLOWED.what.upload': '此备份目标的地址属于此服务器，或属于私有或保留网络，或者是指向那里的名称。代理商或客户的备份目标必须是另一台计算机的公共地址，因此此次运行未传送任何内容，也未创建远程副本。该网站的本地备份未受影响。', // 882ca7cd
    'rbak.code.REMOTE_DESTINATION_NOT_ALLOWED.what.restore': '此备份目标的地址属于此服务器，或属于私有或保留网络，或者是指向那里的名称。代理商或客户的备份目标必须是另一台计算机的公共地址，因此未下载任何内容，网站保持原样。', // 49ed6396
    'rbak.code.REMOTE_ADDRESS_UNCHECKED.what': '暂时无法读取此服务器自己的网络地址，因此无法检查备份目标的地址。未传送任何内容。', // 85ac3361
    'rbak.code.REMOTE_ADDRESS_UNCHECKED.todo': '请稍后重试；下一次计划运行也会重试。如果问题持续出现，服务器管理员可在面板日志中找到原因。', // 0c16ab96
    'rbak.code.REMOTE_UNREACHABLE.what': '无法从此服务器连接到存储。', // 9d0fc42c
    'rbak.code.REMOTE_UNREACHABLE.todo': '目前无需任何操作：CelikPanel 会自动重试。如果一直失败，请检查能否从此服务器连接到存储（地址、防火墙），然后重新传送。', // e0f87e92
    'rbak.code.REMOTE_TIMED_OUT.what': '该操作未在时间限制内完成。', // 9d70f375
    'rbak.code.REMOTE_TIMED_OUT.todo': '目前无需任何操作：CelikPanel 会自动重试。如果一直失败，请检查与存储的连接。', // 5c5f553c
    'rbak.code.REMOTE_INTEGRITY.what': '收到的内容与传送或记录的内容不一致。', // 110cf411
    'rbak.code.REMOTE_INTEGRITY.todo': 'CelikPanel 会自动重新传送。如果一直失败，请测试备份目标并查看存储服务商的状态。', // 34c86031
    'rbak.code.DECRYPT_FAILED.what': '备份目标的密码短语无法打开此备份：它是用其他密码短语创建的，或文件已损坏。', // 0e90e888
    'rbak.code.DECRYPT_FAILED.todo': '请用 gpg 和为其记录的密码短语打开（请参阅其 .json 文件），或选择其他副本。', // ebf1f1b8
    'rbak.code.PANEL_RESTARTED.what': '该操作运行期间，面板重启了。', // e622947d
    'rbak.code.PANEL_RESTARTED.todo': '无需任何操作：CelikPanel 会自动检查并继续同一操作。', // 3c208f3c
    'rbak.code.LOCAL_BACKUP_FAILED.what': '无法为此次传送创建本地备份。', // 18f1794c
    'rbak.code.LOCAL_BACKUP_FAILED.todo': '请在上方手动创建备份以查看原因。管理员可以检查服务器的磁盘空间和日志。', // 15130bb9
    'rbak.code.LOCAL_READ_FAILED.what': '传送期间无法读取本地备份。', // a7b5e153
    'rbak.code.LOCAL_READ_FAILED.todo': '目前无需任何操作：CelikPanel 会自动重试。如果一直失败，由管理员检查服务器的磁盘。', // 4243ce1d
    'rbak.code.LOCAL_BACKUP_UNREADABLE.what': '无法打开本地备份以进行传送。', // 278fd286
    'rbak.code.LOCAL_BACKUP_UNREADABLE.todo': '目前无需任何操作：CelikPanel 会自动重试。如果一直失败，请创建新备份并传送该备份。', // d43c98da
    'rbak.code.LOCAL_BACKUP_MISSING.what': '本地备份已不存在。', // efe20fc8
    'rbak.code.LOCAL_BACKUP_MISSING.todo': '请创建新备份并传送该备份。', // 1274249c
    'rbak.code.LOCAL_IMPORT_FAILED.what': '无法将下载的备份交给此服务器的备份存储。', // 93b4efde
    'rbak.code.LOCAL_IMPORT_FAILED.todo': '目前无需任何操作：CelikPanel 会自动重试。如果一直失败，由管理员检查服务器的磁盘空间。', // 8a2baa49
    'rbak.code.LOCAL_IMPORT_REFUSED.what': '此服务器拒绝了下载的备份。', // 1ceb6d4d
    'rbak.code.LOCAL_IMPORT_REFUSED.todo': '请在备份目标处选择其他副本，或请管理员查看“技术详情”中的原因。', // 42984231
    'rbak.code.LEGACY_BACKUP.what': '此备份是在当前格式之前创建的，无法传送。', // a86e1a44
    'rbak.code.LEGACY_BACKUP.todo': '请创建新备份并传送该备份。', // 1274249c
    'rbak.code.DISK_QUOTA.what': '订阅的磁盘空间配额已满，因此无法还原备份。', // 4505613b
    'rbak.code.DISK_QUOTA.todo': '请在订阅中释放空间，或向您的服务商申请更大的套餐，然后重新还原。', // 2607bf96
    'rbak.code.DATABASE_GONE.what': '此备份中的某个数据库已不属于此网站。', // 734a7cf9
    'rbak.code.DATABASE_GONE.todo': '请为此网站重新创建该数据库，然后重新还原。', // 4ecfcb8f
    'rbak.code.DATABASE_ACCOUNT.what': '未还原任何内容：备份中的数据库只能以该数据库自己的用户还原，而该用户在此处没有已存储的密码，或数据库服务器不接受该密码。', // 60460ecd
    'rbak.code.DATABASE_ACCOUNT.todo': '请在“数据库”页面上为该数据库的用户设置新密码，然后重新还原。备份会保留。', // 17052490
    'rbak.code.DATABASE_CLIENT_UNSAFE.what': '未还原任何内容：此服务器的 MariaDB 客户端过旧，无法安全加载备份（没有沙箱模式）。', // 5ca1cf6d
    'rbak.code.DATABASE_CLIENT_UNSAFE.todo': '由服务器管理员更新服务器的 MariaDB 软件包，然后请重新还原。备份会保留。', // 41eff41e
    'rbak.code.DATABASE_NEEDS_ADMINISTRATOR.what': '未还原任何内容：备份中包含只有数据库服务器管理员才能在此处创建的内容，而数据库只能以自己的权限还原。', // 4b0b1f5e
    'rbak.code.DATABASE_NEEDS_ADMINISTRATOR.todo': '请联系服务器管理员：管理员可以在数据库服务器上允许此操作，或手动还原此备份。备份会保留。', // 8d41e034
    'rbak.code.PG_CLUSTER_REMOVED.what': '未还原任何内容：此数据库所在的 PostgreSQL 版本已从此服务器上移除；其数据仍保留，但没有程序可以在那里响应。', // 8818ed2c
    'rbak.code.PG_CLUSTER_REMOVED.todo': '由服务器管理员在“组件”中重新安装该 PostgreSQL 版本（其数据已保留），然后请重新还原。备份会保留。', // 55db9659
    'rbak.code.PG_CLUSTER_STOPPED.what': '未还原任何内容：此数据库所在的 PostgreSQL 已安装但未运行。', // c13f14d5
    'rbak.code.PG_CLUSTER_STOPPED.todo': '由服务器管理员在“组件”中启动 PostgreSQL，然后请重新还原。备份会保留。', // 0e48bff1
    'rbak.code.PG_CLUSTER_NONE.what': '未还原任何内容：此服务器上没有运行 PostgreSQL。', // bd6c858f
    'rbak.code.PG_CLUSTER_NONE.todo': '由服务器管理员在“组件”中安装 PostgreSQL，然后请重新还原。备份会保留。', // 8e2f4ce8
    'rbak.code.PG_MAJOR_MISMATCH.what': '未还原任何内容：创建此备份的 PostgreSQL 主版本与该数据库目前所在的主版本不同。除非由您选择，否则 CelikPanel 绝不会将一个主版本的转储加载到另一个主版本中。', // 6f0b00a4
    'rbak.code.PG_MAJOR_MISMATCH.todo': '由服务器管理员在当前版本旁安装备份所用的 PostgreSQL 版本以便还原到该版本，或手动将转储加载到新版本中。备份会保留。', // e1188487
    'rbak.code.PG_CLUSTER_UNPLACED.what': '未还原任何内容：根据 CelikPanel 的记录，此数据库所在的端口上没有运行 PostgreSQL。', // 1b7c4197
    'rbak.code.PG_CLUSTER_UNPLACED.todo': '由服务器管理员打开 PostgreSQL 页面，将 CelikPanel 的记录更新为该集群的端口，然后请重新还原。备份会保留。', // 5cde6024
    'rbak.code.DESTINATION_REMOVED.what': '该备份目标已从 CelikPanel 中移除。', // c01b9d77
    'rbak.code.DESTINATION_REMOVED.todo': '请为此网站选择其他备份目标。', // 7e5395ee
    'rbak.code.DESTINATION_NOT_AVAILABLE.what': '此备份目标不能存放此网站的备份：它未被提供，或网站的所有者已更改。', // c613af6b
    'rbak.code.DESTINATION_NOT_AVAILABLE.todo': '请为此网站选择其他备份目标。', // 7e5395ee
    'rbak.code.SITE_REMOVED.what': '该网站已移除。', // d3bca723
    'rbak.code.SITE_REMOVED.todo': '对于此网站，无需任何操作；其副本保留在备份目标。', // 6e7dc7a4
    'rbak.code.SITE_CHANGED.what': '在该操作等待期间，网站已被删除、改名或转移到另一个订阅，或其名称已归另一个网站所有。未向任何网站写入内容。', // 87f9d9fe
    'rbak.code.SITE_CHANGED.todo': '对于此操作，无需任何处理。已在备份目标上的副本会保留在那里；因此中断的传送不是可用的副本，如果备份目标仍列出它，您可以将其删除。', // 49e698d5
    'rbak.code.SITE_UNCHECKED.what': '在下一步之前无法读取该网站的记录；未写入任何内容。', // 4414d6b5
    'rbak.code.SITE_UNCHECKED.todo': '目前无需任何操作：CelikPanel 会自动重试。如果最后一次尝试也失败，请重新启动该操作。', // a44de7f1
    'rbak.code.SUBSCRIPTION_SUSPENDED.what': '订阅已暂停，因此无法向其中还原任何内容。', // 4c0a284d
    'rbak.code.SUBSCRIPTION_SUSPENDED.todo': '请让您的服务商恢复订阅，然后重新还原。', // 9c373dbb
    'rbak.code.RESTORE_IN_PROGRESS.what': '此网站的另一次还原仍在进行中。', // 85e1f13c
    'rbak.code.RESTORE_IN_PROGRESS.todo': '请等待其完成，检查网站，仅在仍有需要时重新还原。', // 6044ca11
    'rbak.code.RESTORE_FAILED.what': '还原未成功。之前状态的保险备份在本地列表中。', // 9f976b28
    'rbak.code.RESTORE_FAILED.todo': '请检查网站。如有需要，请从本地列表中还原保险备份，或选择其他副本。', // 9002ece5
    'rbak.code.RESTORE_RESULT_UNKNOWN.what': '尚不清楚还原是否已完成：未收到服务器 Agent 的响应。', // 3cff521c
    'rbak.code.RESTORE_RESULT_UNKNOWN.todo': '请先检查网站的文件和数据库。仅在网站不符合预期时重新还原；保险备份在本地列表中。', // 48b763f4
    'rbak.code.NOT_RESTORABLE.what': '无法安全还原此备份：其内容不完整或不安全。', // 373c7ef1
    'rbak.code.NOT_RESTORABLE.todo': '请在备份目标处选择其他副本。', // 3cd42143
    'rbak.code.WRONG_SITE.what': '此远程备份属于另一个网站。', // fafe3108
    'rbak.code.WRONG_SITE.todo': '请在该网站的页面上，在“高级 → 备份”中将其还原，或选择此网站的副本。', // 26224899
    'rbak.code.REMOTE_KEY.what': '无法在备份目标处为该备份命名。', // e7876d9f
    'rbak.code.REMOTE_KEY.todo': '由管理员查看“技术详情”中的原因。', // 695e1522
    'rbak.code.REMOTE_PASSPHRASE.what': '不接受该密码短语：它必须为一行，长度不少于表单中说明的要求，且不能以空格开头或结尾。', // 884039dd
    'rbak.code.REMOTE_PASSPHRASE.todo': '请更正密码短语，或生成一个。', // 5506f4ee
    'rbak.code.REMOTE_PASSPHRASE_FIXED.what': '备份目标的密码短语无法更改：已存放在那里的备份需要它。', // eef0bb8c
    'rbak.code.REMOTE_PASSPHRASE_FIXED.todo': '如需使用新的密码短语，请添加新的备份目标。', // 14103ab2
    'rbak.code.REMOTE_SCHEDULE.what': '该计划无效。', // f4231e0f
    'rbak.code.REMOTE_SCHEDULE.todo': '请选择每天或每周、文件或完整备份；每日副本保留0到90个，每周副本保留0到104个，总共至少一个副本。', // 2f7a710c
    'rbak.code.REMOTE_SCHEDULE_ADMINISTRATOR.what': '此计划由管理员设置；只有管理员可以更改或停用。', // 238af928
    'rbak.code.REMOTE_SCHEDULE_ADMINISTRATOR.todo': '请让管理员更改。', // b4fdbb76
    'rbak.code.REMOTE_DESTINATION_BUSY.what': '使用此备份目标的一次传送或还原仍在等待或进行中。', // 3ac6960c
    'rbak.code.REMOTE_DESTINATION_BUSY.todo': '请在其完成后再移除备份目标。', // 3acbcac2
    'rbak.code.CONFIRM_REQUIRED.what': '还原会替换网站的文件（如为完整备份，还包括数据库），因此必须确认。', // 0400b998
    'rbak.code.CONFIRM_REQUIRED.todo': '请在还原的对话框中确认。', // 1c9a2497
    'rbak.code.UNKNOWN_OPERATION.what': 'CelikPanel 无法识别此类操作，因此未执行任何操作。', // 08a322a0
    'rbak.code.UNKNOWN_OPERATION.todo': '请从此页面重新启动传送或还原。', // 60a8736b
    'rmrule.firstTitle': '必须先转移或移除', // b6b31643
    'rmrule.togetherTitle': '将一并移除', // d57d0af7
    'rmrule.stopsTitle': '哪些功能会停止', // 1d89be7a
    'rmrule.next': '由谁处理：您。下一步：通过各自的链接转移或移除上方的每个项目，然后重新打开此窗口；此处没有剩余项目时，即可移除 {name}。', // 10da51df
    'rmrule.more': '以及另外{n}个', // 827ab950
    'rmrule.removeFirst': '先移除 {name}', // 1f06d7e0
    'rmrule.kind.component': '{name} 需要它，且自身也在使用中，因此不会一并移除。', // dad6b827
    'rmrule.kind.sites': '{count}个网站由它提供。请在网站的页面上移除该网站，或将其改为仅 DNS。', // 5de44b94
    'rmrule.kind.apache_sites': '{count}个网站运行于 Apache。请在各网站的页面上将其切换到 nginx，或移除该网站。', // 44cd5fd9
    'rmrule.kind.php_tools': '{count}个 PHP 工具也运行于此版本。请逐个打开，在其“管理”窗口中切换到其他 PHP 版本。', // a32d4369
    'rmrule.kind.php_sites': '{count}个网站运行于此版本。请打开每个网站并更改其 PHP 版本。', // 007ed90e
    'rmrule.kind.node_sites': '{count}个网站运行于此版本。请打开每个网站并更改其 Node.js 版本。', // 345daf2d
    'rmrule.kind.node_service_apps': '{count}个应用运行于此版本（例如 n8n）。请先在其网站的页面上移除该应用。', // 9e176fe5
    'rmrule.kind.python_apps': '{count}个 Python 应用运行于此版本。请先在其网站的页面上移除。', // ccfb6be2
    'rmrule.kind.databases': '{count}个数据库存储在其中。请先在所属域名的“数据库”部分，用各数据库卡片上的“导出”将其保存，然后在那里删除。', // dbc5ace5
    'rmrule.kind.mail_addresses': '{count}个邮箱或转发正在使用它。请先在该域名的“邮件”部分移除。', // c6b7df5e
    'rmrule.kind.dns_zones': '{count}个 DNS 区域由它提供。', // 98deb96b
    'rmrule.kind.certificates': '{count}个证书通过它续期。没有它，这些证书会在90天内到期，HTTPS 将停止工作。', // b65c914a
    'rmrule.kind.panel_firewall': '面板防火墙依靠它运行。请先在“安全”页面上停用防火墙。', // cbaa467b
    'rmrule.kind.panel_firewall_unknown': '目前无法读取面板防火墙的状态，因此尚不清楚防火墙是否依靠它运行。未更改任何内容。请稍后重试。', // e7278606
    'rmrule.kind.vpn_peers': '{count}个 VPN 设备通过它连接。请先在 VPN 页面上移除。', // 6f9ef54a
    'rmrule.kind.malware_quarantine': '{count}个文件保留在恶意软件隔离区中。请先在该网站的“恶意软件扫描”部分将其放回原处或删除。', // 8d198b0c
    'rmrule.togetherHint': '没有其他程序使用它们，而且没有 {name} 它们无法工作。它们会先从服务器上移除。', // 002004da
    'rmrule.togetherKeep': '保留：那么现在无法移除 {name}，因为这些项目会停止工作。请重新勾选此框以一并移除。', // 24858771
    'rmrule.setting.malware_schedule': '每周的计划恶意软件扫描（将停用）', // 1585ceb9
    'rmrule.stop.webmail': '{count}个邮箱的网页邮箱会停止。邮件继续收发。', // 87ed180e
    'rmrule.stop.spam_filtering': '{count}个邮件域名的垃圾邮件过滤会停止。邮件仍会投递，但不经过滤。', // 4476605e
    'rmrule.stop.ban_protection': '不再封禁反复登录失败的地址。登录和防火墙继续工作。', // 424c74b2
    'rmrule.stop.malware_scans': '恶意软件扫描会停止。已在隔离区中的文件保留在原处。', // 07e6c493
    'rmrule.stop.ftp': '{count}个托管账户将无法使用 FTP。SFTP 继续工作。', // f1a0e97a
    'rmrule.stop.monitoring': '实时监控仪表盘会停止。网站和服务继续运行。', // 28ace6bb
    'rmrule.stop.unknown_use': 'CelikPanel 不记录哪些网站使用它，因此无法说明谁会受影响。此服务器上使用它的所有内容都会停止。', // 70c83fb9
    'rmrule.stop.toolchain': '此服务器上将不再有编译器。托管的内容均不使用它。', // 07dde4d9
    'rmrule.stop.outgoing_limits': '每小时外发邮件限制和邮箱的安全停用将失效。邮件继续收发，不受限制。', // 11091bf0
    'rmrule.stop.database_tool': '用于管理数据库的网页会关闭。数据库会保留。', // 4677bd47
    'rmrule.nothingStops': '此服务器上没有任何内容需要它。', // b65e65b5
    'rmrule.withdraws': '已提供给客户：{count}个条目（位于{sets}个套餐或账户中）会随之撤回。已在使用它的网站列在上方，因此不会有网站受损。', // 6968f695
    'rmrule.unitsUnknown': '目前无法读取哪些应用运行于此版本。您点击“移除”时，服务器会重新检查；如果仍有应用在运行，则会拒绝。', // 3eff58c7
    'rmrule.done': '已移除：{names}。', // 80d75635
    'rmrule.removedSoFar': '已先行移除：{names}。请再次点击“移除”以继续；已经移除的内容会被跳过。', // c399392a
    'rmrule.install.title': '{name} 需要先安装其他组件', // 250cafff
    'rmrule.install.why': '没有这些组件，{name} 无法工作。请先安装它们；在您点击按钮之前，不会安装任何内容。', // 89e7273d
    'rmrule.install.role': '以下任意一个都可以承担{role}的作用。', // 70edc008
    'rmrule.install.none': '目前这些组件都无法在此处安装。请在“组件”中打开相应的行查看原因。', // fe560fe2
    'rmrule.install.first': '先安装 {name}', // 0b746f59
    'rmrule.install.next': '由谁处理：您。下一步：安装缺少的组件；然后再次点击 {name} 的“安装”。', // 2790b9dd
    'rmrule.emergencyTitle': '需要它的项目（紧急移除仍会进行；这些项目会停止或失去它）', // b2164e32
    'dashboard.audit.action.service.uninstall.together': '移除了 {target} 以及只有它使用的组件', // 791eadc3
    'dashboard.audit.action.service.uninstall.together.failed': '未能完成 {target} 及相关组件的一并移除', // 51902fa0
    'dashboard.audit.action.service.uninstall.together.recovered': '在中断后完成了 {target} 及相关组件的一并移除', // c76902e7
    'dashboard.audit.action.service.uninstall.together.recovered.failed': '在中断后未能完成 {target} 及相关组件的一并移除', // 221047b1
    'rmrule.needs': '{name} 需要 {needs}，但它未安装，因此无法工作。由谁处理：您。下一步：用此处的按钮安装 {needs}；{name} 会保留其设置。', // 4176c92e
    'err.REMOVAL_NEEDS_TOGETHER': '某些组件只能与它一并移除：没有其他程序使用它们，而且没有它，它们无法工作。未移除任何内容。由谁处理：您。下一步：在移除窗口中保持它们的勾选状态，然后再次点击“移除”。', // d346b834
    'services.removal.traces.title': '在此服务器上发现的 CelikPanel 之外的内容 — 它们使用 {name}，移除后将停止工作：', // a5396ee9
    'services.removal.traces.webConfig': '{path}，第{line}行：Web 服务器将请求转交给 {endpoint}', // 372346e0
    'services.removal.traces.unit': '服务 {unit} 依赖于它（{relation}）', // e30af788
    'services.removal.traces.process': '{process}（进程 {pid}）当前已连接到它（{endpoint}）', // be952221
    'services.removal.traces.next': '这些内容不是由 CelikPanel 设置的，CelikPanel 也不会更改它们。由服务器所有者先逐一检查 — 将其改为使用其他程序，或将其移除 — 然后再移除 {name}。', // 90edfcb3
    'services.removal.traces.none': '在服务器自身的痕迹中，也没有 CelikPanel 所知的内容使用 {name}：没有 Web 服务器配置指向它，您的服务均不依赖它，目前也没有本地程序连接到它。', // 96acb531
    'services.removal.traces.partial': '服务器自身的部分痕迹无法读取（{sources}）；此处显示的是可以读取的内容。', // 594b7dc8
    'services.removal.traces.source.web_config': 'Web 服务器配置', // 41af7763
    'services.removal.traces.source.units': '服务文件', // bdf50de9
    'services.removal.traces.source.connections': '打开的连接', // c27f6db2
    'err.REPO_STATUS_UNAVAILABLE': '由于服务器 Agent 不可用，无法检查软件源状态。请重试。', // c9d85d35
    'err.REPO_PACKAGES_UNAVAILABLE': '软件源已启用，但无法加载其软件包列表。如果该软件源为可选，仍可使用发行版默认版本。', // dd7d7484
    'err.REPO_AGENT_UNAVAILABLE': '服务器 Agent 无法完成软件源操作。请重试；如果问题持续存在，请查看审计日志。', // c4fe4f7e
    'err.REPO_INVALID_REQUEST': '软件源请求无效。', // ab1e7ff6
    'err.REPO_UNSUPPORTED_SYSTEM': '此操作系统不支持受管软件源。', // c4f2d5f3
    'err.REPO_UNSUPPORTED_DISTRIBUTION': '此受管软件源不适用于检测到的发行版或其版本。', // 266b5c13
    'err.REPO_KEY_UNTRUSTED': '软件源的签名密钥与已固定的发布者指纹不符。未更改任何内容。', // 2c971f25
    'err.REPO_ENABLE_FAILED': '无法启用该软件源。之前的来源和密钥已保留。', // 3f628c18
    'err.REPO_DISABLE_FAILED': '无法停用该软件源。', // c9686b1c
    'err.REPO_CONFIGURATION_INVALID': '软件源配置已偏离预期。请使用“启用/修复”重新验证并发布受信任的配方。', // 4c056e77
    'err.REPO_STATUS_FAILED': '无法验证软件源配置。', // c0ba6d75
    'err.REPO_PACKAGES_FAILED': '无法读取软件源的软件包列表。', // 997a2b05
    'rights.title': '权限', // 2aeb0528
    'rights.edit': '权限', // 2aeb0528
    'rights.for': '{name} 的权限', // 04c9726b
    'rights.intro': '此客户可以使用的内容：全部（无限制）、某个套餐，或为此账户选择的一组权限（自定义）。', // a411ba4c
    'rights.introReseller': '此代理商可以分配给其客户的内容，以及其总配额：其客户实际可以使用的总量。', // 08925314
    'rights.newIntro': '已选择“无限制”。如果此账户应使用套餐或自己的一组权限，请在此处更改。', // ae7f1421
    'rights.newIntroReseller': '已选择“无限制代理商”。如需分配代理商套餐或单独的权限和总配额，请在此处更改。', // 791738d0
    'rights.tab.resellerPlans': '代理商套餐', // ce2b9d9d
    'rights.tab.offered': '已提供', // 95e7004b
    'rights.state.unlimited': '无限制', // 11dde17d
    'rights.endsAt.title': '结束日期', // 14303aa0
    'rights.endsAt.never': '永不结束。只能手动结束。', // 265e75d2
    'rights.endsAt.current': '于 {date} 结束（00:00 UTC）。', // 25067fb6
    'rights.endsAt.save': '设置结束日期', // 32a6cc59
    'rights.endsAt.clear': '永不结束', // e868864d
    'rights.endsAt.hint': '到达该日期时，订阅的所有服务都会暂停；不会删除任何内容。', // 60461259
    'rights.endsAt.pastWarning': '该日期已到：保存后会立即暂停订阅。', // d8f3adbd
    'rights.endsAt.saved': '订阅现在将于 {date} 结束。', // 2a4621be
    'rights.endsAt.cleared': '订阅现在永不结束。', // a3d1e04a
    'rights.endsAt.lost': '未收到响应；下方显示的日期是服务器当前保存的日期。', // 46186316
    'err.SUBSCRIPTION_ENDS_AT_INVALID': '不接受该结束日期；未更改任何内容。请选择类似 2027-01-31 的日期。', // 449acba8
    'rights.state.unlimitedReseller': '无限制代理商', // 24c066d5
    'rights.state.plan': '套餐：{name}', // 9580c740
    'rights.state.custom': '自定义', // 494ca78f
    'rights.choice.plan': '套餐', // 4d6b5f56
    'rights.choice.resellerPlan': '代理商套餐', // eb1d03cd
    'rights.choice.planHint': '账户跟随套餐：套餐更改时，账户也随之更改。', // e88c27a0
    'rights.choice.customHint': '为此账户逐项选择。套餐更改不会影响它。', // 4d40d829
    'rights.unlimitedHint': '此服务器上提供的所有内容，无限制，包括现在和以后提供的内容。', // 0166b19b
    'rights.unlimitedHintReseller': '您自己权限中的所有内容，不另设限制。', // 33c74e02
    'rights.unlimitedShort': '无限制', // 11dde17d
    'rights.choosePlan': '选择套餐', // 4c6fab7d
    'rights.noPlan': '尚无套餐。请先创建一个，或选择“无限制”或“自定义”。', // 1a01fb27
    'rights.noResellerPlan': '尚无代理商套餐。请先创建一个，或选择“无限制代理商”或“自定义”。', // c680e99b
    'rights.createPlan': '创建套餐', // 7f7eafae
    'rights.now': '当前', // fe18013d
    'rights.followsPlan': '跟随套餐：对套餐的更改会应用到此账户。', // 133b5a08
    'rights.unlimitedFollows': '管理员提供的所有内容均已开放，包括以后提供的内容。', // f853a43f
    'rights.unlimitedResellerFollows': '管理员提供的所有内容均可分配，包括以后提供的内容。', // 15a06a01
    'rights.subscription': '订阅', // 4999c6c6
    'rights.noSubscription': '此账户没有订阅。创建订阅时会设置其权限。', // 1551ab1b
    'rights.adminWorkspace': '这些是管理员自己的网站：没有限制，也不设置权限。', // 6d8769c3
    'rights.poolUsed': '其客户当前的用量：{customers}个客户、{domains}个域名、{databases}个数据库、{mailboxes}个邮箱、磁盘空间 {disk}、本月网站流量 {traffic}。', // 64c57236
    'rights.part.quantities': '数量', // 21e67915
    'rights.part.quantitiesHint': '0表示无限制。磁盘空间包括网站文件、邮件和数据库的总和。', // 453c8917
    'rights.part.pool': '总配额', // f1302427
    'rights.part.poolHint': '此代理商的所有客户合计实际可以使用的量。0表示无限制。代理商可以分配给客户的总量可以超过此数；但他们的实际总用量不能超过它。', // dd3d1c61
    'rights.part.permissions': '操作许可', // abccc78c
    'rights.part.permissionsHint': '该账户可以执行哪些操作。未勾选的内容不会向其显示。', // 5ee97a4a
    'rights.part.software': '软件', // 9b3289a3
    'rights.part.softwareHint': '该账户可以选择哪些软件和版本。没有勾选任何版本的软件不可用。', // 49269b26
    'rights.notOffered': '此服务器未提供。请先在“用户 → 已提供”中提供。', // 401ea2c6
    'rights.notYours': '不在您自己的权限中。管理员可以加入。', // 562400a2
    'rights.softwareNone': '此服务器上尚未安装可提供的软件。', // d2968a26
    'rights.installedUnknown': '暂时无法读取已安装的软件，因此只列出已在某组权限中指定的软件。未更改任何内容。请稍后重试；如果问题持续存在，由管理员检查 CelikPanel Agent 是否在运行。', // dffb745c
    'rights.group.acme': '免费证书', // f0b23af4
    'rights.group.extension': '其他软件', // 19690267
    'rights.group.runtime': '程序', // b6747064
    'rights.software.program': '自有程序（由该账户上传并运行）', // 7bbc9d47
    'rights.qty.customers': '客户', // aabe76f1
    'rights.qty.domains': '域名', // ced67718
    'rights.qty.databases': '数据库', // 61d2afe2
    'rights.qty.mailboxes': '邮箱', // b23105d5
    'rights.qty.disk': '磁盘空间', // 340e0cf3
    'rights.qty.traffic': '每月流量', // 8d287c54
    'rights.qty.trafficHint': '流量是网站在一个自然月内（按服务器时间）发送给访客的数据量。用完后，只有网站会显示“已达到流量限制”，直到下月1日；邮件、数据库和文件访问继续工作。流量每5分钟统计一次，因此网站超出限制的量可能相当于这段时间内发送的流量。', // df164ce5
    'rights.qty.trafficHintPool': '总配额中的流量是其所有客户的网站本月的实际总量。用完后，所有客户的网站都会显示“已达到流量限制”，直到下月1日或总配额提高。流量每5分钟统计一次。', // 56d352a4
    'rights.perm.dns_edit': '编辑 DNS 记录', // 267b049a
    'rights.perm.dnssec': 'DNSSEC', // 37eafaf7
    'rights.perm.mail': '邮件（邮箱、转发、自动回复）', // cfa98792
    'rights.perm.databases': '数据库', // 61d2afe2
    'rights.perm.cron': '计划任务', // 21c4a0a3
    'rights.perm.file_manager': '文件管理器', // 8106f6bc
    'rights.perm.backups': '备份', // 3334fee2
    'rights.perm.ssl_acme': '免费证书（Let’s Encrypt 等）', // 068fcb82
    'rights.perm.ssl_custom': '上传自有证书', // a8308210
    'rights.perm.site_protect_redirects': '受保护的文件夹和重定向', // 1523f2eb
    'rights.perm.site_proxy': '反向代理网站类型', // 0e4ff72b
    'rights.perm.app_installer': '应用安装程序（WordPress）', // 741ef4b7
    'rights.perm.vpn': 'VPN', // 2762a067
    'rights.perm.team_members': '其他用户（团队）', // a836d9f2
    'rights.perm.file_access': '文件访问（FTP 和 SFTP）', // 5eb8c787
    'rights.perm.ssh': '命令行（SSH）', // 3a8a7383
    'rights.perm.wordpress_tools': 'WordPress 工具', // 61d63075
    'rights.perm.malware_scan': '恶意软件扫描结果', // 1dabfc40
    'rights.perm.remote_api': '远程 API（API 令牌）', // ca52febd
    'rights.perm.database_remote': '数据库的远程访问', // 9ff6186d
    'rights.perm.remote_backup_destinations': '自有远程备份目标', // bca89101
    'rights.perm.service_apps': 'AI 与自动化应用', // 5c61d4e5
    'rights.perm.program_apps': '上传的程序', // 699104e5
    'rights.perm.python_apps': 'Python 应用', // cc14455e
    'rights.perm.program_jit': '运行时编译代码的上传程序', // 2ee0af7f
    'rights.permHint.program_jit': '仅在包含“上传的程序”时有效。', // fe5c7694
    'rights.review': '查看更改', // 5f9c4a4c
    'rights.back': '返回编辑', // 69a02c64
    'rights.confirm': '继续', // 31fbef16
    'rights.confirmAnyway': '仍然继续（不会删除任何内容）', // 2d7dd991
    'rights.saved': '权限已保存。所有显示权限的列表均已更新。', // cea9b46f
    'rights.saveFailed': '无法保存权限。', // d32c31c0
    'rights.leavesPlan': '此更改会使该账户脱离“{name}”套餐，变为“自定义”。之后对该套餐的更改不会影响它。是否继续？', // 8d966ae5
    'rights.leavesPlanReseller': '此更改会使该代理商脱离“{name}”代理商套餐，变为“自定义”。之后对该套餐的更改不会影响它。是否继续？', // 6226d629
    'rights.bindsPlan': '该账户今后将跟随“{name}”套餐：之后对套餐的更改会应用到它。已在运行的内容会继续运行。是否继续？', // 2fe246f4
    'rights.becomesUnlimited': '该账户将变为“无限制”：可使用现在和以后提供的所有内容，无限制。是否继续？', // 20d634ef
    'rights.becomesUnlimitedReseller': '该代理商将变为“无限制代理商”：可分配提供的所有内容，没有总配额。是否继续？', // 56a9ead1
    'rights.changeCustom': '今后，这些就是该账户自己的权限。已在运行的内容会继续运行；只会拒绝新使用被收回的内容。是否继续？', // 83e0a91b
    'rights.preview.accounts': '跟随它的账户：{n}。', // 61eaf9f6
    'rights.preview.added': '新增：', // 6f9a8fa4
    'rights.preview.removed': '收回：', // 04a2d1fb
    'rights.preview.inUse': '当前正在使用（会继续运行，但不能再次选择）：', // 5c3d64bc
    'rights.preview.over': '已超出新限制（不会删除任何内容；在用量降到限制以下之前，无法新建以下类型的项目）：', // 1a708d78
    'rights.preview.nothingElse': '没有新增或收回任何内容。', // a89cd3db
    'rights.inUse.line': '{item}: {used}', // f7e395c6
    'rights.inUse.sites': '{n}个网站', // ed02e405
    'rights.inUse.databases': '{n}个数据库', // 2713004a
    'rights.inUse.mailboxes': '{n}个邮箱', // 24712867
    'rights.inUse.vpn': '{n}个 VPN 设备', // 4e699b42
    'rights.over.line': '{what}：已使用 {used}，限制为 {limit}', // 66a3955d
    'rights.over.account': '{account}: {sentence}', // 89860604
    'rights.over.reseller': '代理商 #{id}：{sentence}', // 424ea77a
    'rights.checking': '正在读取权限…', // 5753a269
    'rights.unknown': '无法从服务器读取权限，因此未予显示。未更改任何内容。请重试。', // 4c3dbd32
    'rights.catalogChecking': '正在读取可授予的内容…', // 772aaab4
    'rights.catalogUnknown': '无法从服务器读取可授予的内容，因此暂时无法编辑权限。未更改任何内容。请重试。', // 82de1c1b
    'rights.plansChecking': '正在读取套餐…', // 4d4f335e
    'rights.plansUnknown': '无法从服务器读取套餐。未更改任何内容。请重试。', // 9ea3a60e
    'rights.col.rights': '权限', // 2aeb0528
    'rights.col.resellers': '代理商', // 8bd2477f
    'rights.summary.everything': '提供的所有内容', // fea8f957
    'rights.summary.allPermissions': '所有操作许可', // 2d8ae8b5
    'rights.summary.allSoftware': '所有软件', // 5ad594dc
    'rights.summary.permissions': '{n}项操作许可', // 00e06ac4
    'rights.summary.software': '{n}种软件', // 4d8c0e5c
    'rights.builtin': '内置', // 78a6a8fe
    'ready.starter': '入门版', // 262b4ff6
    'ready.standard': '标准版', // ef669154
    'ready.pro': '专业版', // 957b0b87
    'ready.reseller.starter': '代理商入门版', // 046acec7
    'ready.reseller.standard': '代理商标准版', // fee5c393
    'ready.reseller.pro': '代理商专业版', // 273467e4
    'ready.mark': '就绪', // 5fa7aac5
    'ready.choice': '{name}（预设套餐）', // e25a35bd
    'ready.summary': '提供的所有内容，部分除外', // 48405a07
    'ready.note': '这是预设套餐。在首次保存之前，它会授予此服务器上提供的所有内容，包括您以后安装的内容，但以下除外：{items}。上方的勾选显示了目前的情况；保存更改后，它会变为普通套餐，内容与这些勾选完全一致。', // 20d577eb
    'rights.builtinHint': '开放此服务器上提供的所有内容，无限制，并会立即包含以后提供的所有内容。它无法编辑或删除；如需较少的权限，请创建套餐。', // 0eb2c9a5
    'rights.builtinHintOwnField': '开放您自己权限中的所有内容，不另设限制，并会立即包含以后授予您的内容。它无法编辑或删除；如需较少的权限，请创建套餐。', // 09aed9e3
    'rights.builtinHintReseller': '允许代理商分配提供的所有内容，没有总配额，并会立即包含以后提供的所有内容。它无法编辑或删除；如需较少的权限，请创建代理商套餐。', // 1ce334aa
    'rights.plan.narrowing': '有{n}个账户跟随此套餐。收回的内容在已使用的地方会继续运行，但不能再次选择。是否保存？', // 6ded1034
    'rights.plan.narrowingReseller': '有{n}个代理商及其套餐和客户跟随此套餐。收回的内容在已使用的地方会继续运行，但不能再次选择。是否保存？', // cb8a4e49
    'rights.plan.confirm': '保存', // 1509f561
    'rights.plan.everythingKept': '此套餐包含提供的所有内容。除非您更改勾选，否则其操作许可和软件保持不变。', // b2890fca
    'rights.plan.deleteConfirm': '删除代理商套餐“{name}”？只有在没有代理商使用它时才能删除。', // a0ec2281
    'rights.resellerPlans.purpose': '适用于使用此服务器向自己的客户销售托管服务的人：套餐决定代理商可以分配的内容，以及其所有客户合计最多可以使用的量（其总配额）。如果您没有代理商，则不需要此标签页。', // 643abdb7
    'rights.resellerPlans.hint': '更改套餐会更新使用它的所有代理商。', // b9bb2a0e
    'rights.resellerPlans.empty': '尚无代理商套餐', // 7ac266af
    'rights.resellerPlans.emptyHint': '创建一个套餐，即可快速为多个代理商授予相同的权限。', // cd597f56
    'rights.offered.intro': '此服务器上可以授予代理商和客户的内容。安装软件并不会将其授予任何人；必须在此处提供。隐藏某个项目不会影响正在运行的内容：只是不能再选择它。无限制套餐会立即随之变化。', // 28bd6673
    'rights.offered.yes': '已提供', // 95e7004b
    'rights.offered.no': '已隐藏', // 7e6fefff
    'rights.offered.toggle': '提供 {name}', // 8fc2ef09
    'rights.offered.failed': '服务器未接受。', // a87846a2
    'rights.offered.notSaved': '未保存：{what}。{reason}', // 1a471020
    'rights.offered.savedSome': '已保存：{what}。', // 26be5b2b
    'rights.offered.applying': '正在保存提供的内容', // 61ef13bf
    'rights.offered.stepOffer': '正在提供 {name}', // 9444c25b
    'rights.offered.stepHide': '正在隐藏 {name}', // 4201208e
    'rights.offered.stepRead': '正在重新读取提供的内容', // 0e58df42
    'rights.offered.next': '未保存的内容仍在页面上标出：请排除原因，然后再次点击“保存”，或点击“放弃更改”。', // d0b8d64c
    'rights.notice.migratedOne': '此次更新后，有1个账户变为“无限制”', // 20b7dec3
    'rights.notice.migratedMany': '此次更新后，有{n}个账户变为“无限制”', // be86b6dd
    'rights.notice.migratedWhy': '这些账户之前没有订阅，因此无法创建任何内容。现在每个账户都有权限，没有套餐的账户为“无限制”，因此它们现在可以使用提供的所有内容。', // 0424c530
    'rights.notice.migratedTodo': '请逐一检查。设置其权限，或保持“无限制”并标记为已读。', // b80758ee
    'rights.notice.setRights': '设置其权限', // 889d64f0
    'rights.notice.keep': '保持无限制', // f45dbd6d
    'rights.notice.keepAll': '全部保持无限制', // 740c2436
    'rights.notice.seen': '已读', // 8894cf30
    'rights.notice.ackFailed': '无法将该通知标记为已读。', // 17292e45
    'rights.notice.poolTitle': '您的总配额即将用完', // aca786c2
    'rights.notice.poolTitleAdmin': '某个代理商的总配额即将用完', // 19957c72
    'rights.notice.pool80': '{what}：已使用 {detail}（达到或超过80%）。', // 8768291f
    'rights.notice.pool100': '{what}：已使用 {detail}。总配额已满：您的客户无法继续添加。', // b3cf5e8e
    'rights.notice.pool80Admin': '{name} - {what}：已使用 {detail}（达到或超过80%）。', // de6a5460
    'rights.notice.pool100Admin': '{name} - {what}：已使用 {detail}。总配额已满：其客户无法继续添加。', // fd16d27a
    'rights.notice.poolTodo': '请移除不再需要的内容，或向管理员申请更大的总配额。', // 164af620
    'rights.notice.poolTodoAdmin': '请在“账户 → 权限”中提高该代理商的总配额，或保持不变：不会删除任何内容，只会拒绝新的使用。', // 08e9a5f1
    'rights.my.unlimited': '提供的所有内容均对您开放，无限制。', // 789b5017
    'rights.my.plan': '您的权限跟随此套餐。', // 6c080165
    'rights.my.custom': '您的权限是专为您的账户选择的。', // 1830e99a
    'rights.my.poolUsedHint': '您的所有客户合计的实际用量与您的总配额的对比。您可以分配给客户更多；但他们的实际总用量不能超过总配额。如需增加，请联系服务器管理员。', // 9c596d0c
    'rights.my.allocated': '已通过套餐分配：{customers}个客户、{domains}个域名（仅供参考）。', // 226c9087
    'err.RIGHT_NOT_GRANTED': '未更改任何内容：{name} 在此处不可用。请联系{grantor}加入；加入后即可使用。已在运行的内容会继续运行。', // e762f095
    'err.RIGHT_NOT_GRANTED.administrator': '未更改任何内容：此服务器未提供 {name}。请联系{grantor}提供；提供后即可使用。已在运行的内容会继续运行。', // 9cba77a5
    'err.RIGHT_NOT_GRANTED.reseller': '未更改任何内容：{name} 不在您的服务商的权限中。请联系{grantor}加入。已在运行的内容会继续运行。', // 7a0a730c
    'err.RIGHT_NOT_GRANTED.subscription': '未更改任何内容：{name} 不在此订阅的权限中。请联系{grantor}加入；加入后即可使用。已在运行的内容会继续运行。', // b7fdbe33
    'err.RIGHT_NOT_GRANTED.action': '查看我的套餐', // cd34205e
    'err.NOT_OFFERED': '未更改任何内容：此处未提供 {name}。请选择已提供的项目，或联系{grantor}提供。已在运行的内容会继续运行。', // e0237caa
    'err.NOT_OFFERED.administrator': '未更改任何内容：此服务器未提供 {name}。请选择已提供的项目，或联系{grantor}提供。已在运行的内容会继续运行。', // d9aec237
    'err.NOT_OFFERED.reseller': '未更改任何内容：您的服务商的权限不包含 {name}。请选择已提供的项目，或联系{grantor}加入。已在运行的内容会继续运行。', // ad1ca163
    'err.NOT_OFFERED.subscription': '未更改任何内容：此订阅的权限不包含 {name}。请选择已提供的项目，或联系{grantor}加入。已在运行的内容会继续运行。', // 5702e5e9
    'err.NOT_OFFERED.server': '未更改任何内容：此服务器目前不允许“{name}”。只有服务器管理员可以允许。已在运行的内容会继续运行。', // 7febb6b5
    'err.NOT_OFFERED.action': '查看我的套餐', // cd34205e
    'err.RIGHTS_OUTSIDE_GRANTOR': '未更改任何内容：无法授予以下项目，因为它们不在您自己的权限中，或此服务器未提供。请取消勾选，或先让这些项目加入您的权限：', // e4cc3451
    'err.RIGHTS_CHANGE_CONFIRM': '请查看更改内容，然后确认。尚未更改任何内容。', // 10c869be
    'err.RIGHTS_LEAVES_PLAN': '此更改会使该账户脱离其套餐。请查看后再确认。尚未更改任何内容。', // 2d21fbb8
    'err.PLAN_NARROWING_CONFIRM': '此操作会从使用该套餐的账户收回一些项目。请查看后再确认。尚未更改任何内容。', // c30c68a4
    'err.RIGHTS_UNKNOWN_ITEM': '未更改任何内容：某个项目不是已知的操作许可或软件。请重新加载页面并重新选择。', // 738d3bcb
    'err.RIGHTS_INSTALLED_UNKNOWN': '未更改任何内容：暂时无法读取已安装的软件。请稍后重试；如果问题持续存在，由管理员检查 CelikPanel Agent 是否在运行。', // 61201b9b
    'err.RIGHTS_ADMIN_WORKSPACE': '管理员自己的网站没有限制，也不设置权限。未更改任何内容。', // 6d9df515
    'err.BUILTIN_PLAN_FIXED': '内置的无限制套餐无法更改或删除。如需较少的权限，请创建新套餐。未更改任何内容。', // 4b88aa38
    'err.PLAN_NAME_RESERVED': '“Unlimited”和“Unlimited reseller”是内置套餐的名称。请选择其他名称。未更改任何内容。', // 08af5304
    'err.RESELLER_PLAN_IN_USE': '有代理商正在使用此套餐。请先将他们转到其他套餐，或改为“自定义”。未删除任何内容。', // 45383300
    'rights.topic.dns': '域名与 DNS', // 61a0c20c
    'rights.topic.mail': '邮件', // 07ed6ccf
    'rights.topic.databases': '数据库', // 61d2afe2
    'rights.topic.sites': '网站与 PHP', // 697a369c
    'rights.topic.files': '文件与访问', // 2883ac35
    'rights.topic.apps': '应用', // 98e33b0f
    'rights.topic.security': '安全与证书', // 66340c00
    'rights.topic.backups': '备份', // 3334fee2
    'rights.topic.account': '账户、团队与 API', // e981a405
    'rights.topic.other': '其他', // f97e9da0
    'rights.notOfferedCatalog': '此服务器未提供。请先在“商店 → 目录管理”中提供。', // a688908d
    'err.OFFERED_IN_CATALOG': '未更改任何内容：此项目在“目录管理”中提供，提供之前会在那里显示其风险摘要。', // b5e2d702
    'err.OFFERED_IN_CATALOG.action': '打开目录管理', // 06c282fd
    'runtime.tab': '程序', // b6747064
    'runtime.title': '程序与 Python 应用', // 43674ee9
    'runtime.desc': '在此域名上运行您自己构建的程序（Go、Rust 或适用于此服务器的任何其他程序）或 Python Web 应用。它以此网站自己的账户在封闭的沙箱中运行，只在服务器内部监听，并在此域名的地址上通过 HTTPS 打开。', // fa47993c
    'runtime.checking': '正在从服务器读取此域名的程序…', // 79d0496e
    'runtime.unknown': '暂时无法读取此域名的程序。未更改任何内容。请重试。', // 6439f66b
    'runtime.refresh': '刷新', // 0e916101
    'runtime.refreshNote': '重新读取程序的状态，并访问一次其健康检查路径。', // 0cdcea45
    'runtime.lost': '未收到响应，因此结果尚不清楚。页面已重新读取；再次点击前请先查看：重复点击“部署”或“移除”会返回同一操作。', // 4fc96651
    'runtime.serverSaid': '服务器返回：{message}', // 7bf9a094
    'runtime.actionDone': '完成。', // ed251864
    'runtime.stopNotDeployed': '没有可停止的内容：程序尚未部署，因此未在运行。请点击“部署”启动它。', // 93fb6f43
    'runtime.kindUnavailable': '此版本不支持上传的程序。', // ea9ff8c0
    'runtime.label.who': '由谁处理：', // d4518f8a
    'runtime.label.next': '接下来：', // 5693e770
    'runtime.label.resume': '之后：', // fa36c4e4
    'runtime.who.you': '您（网站所有者）', // 1bc9410d
    'runtime.who.administrator': '服务器管理员', // 749d8886
    'runtime.who.grantor': '管理员或您的服务商', // fed85e13
    'runtime.who.provider': '您的服务商（{name}）', // be4fbbc5
    'runtime.who.youThenAdministrator': '先由您处理；如果问题持续存在，由管理员处理', // 32ba8f5b
    'runtime.who.nobody': '无需任何人处理；会自动继续', // cae9fc96
    'runtime.class.verified_failure': '发现问题', // 64ea2d0d
    'runtime.class.prerequisite': '需要先完成', // c9a77419
    'runtime.class.unknown': '尚不清楚', // 117adf01
    'runtime.block.noSite': '此域名在此服务器上没有网站。请先为该域名添加托管；然后程序才能使用它。', // 80674bdc
    'runtime.block.suspended': '此订阅已暂停，因此无法创建或启动程序。订阅恢复后，程序会恢复。', // 97b7023e
    'runtime.block.held': '{kind}处于管理员设置的安全锁定中。在解除之前，无法创建或启动任何内容；解除后请返回此处。', // d42abd98
    'runtime.block.notGranted': '此订阅不包含{kind}。请联系{grantor}加入；加入后即可在此处创建。', // f49b9ab0
    'runtime.block.levelUnknown': '服务器未说明它执行的沙箱级别，因此暂时无法创建程序。未更改任何内容。请一分钟后点击“刷新”。', // 07e07357
    'runtime.block.sandboxReduced': '{kind}需要等待：此服务器执行的沙箱不完整，而管理员尚未对其接受这种情况。由管理员在“商店 → 目录管理”中查看；之后您即可在此处创建。', // 1ae4d17a
    'runtime.block.diskFull': '此订阅的磁盘空间已满，因此无法创建程序。请删除不再需要的文件，或申请更多空间；然后返回此处。', // 1eee85fb
    'runtime.block.noCertificate': '您现在可以创建程序，但它只能通过 HTTPS 打开，而 {domain} 尚无证书。请在部署前到该域名的 SSL 页面获取免费证书。', // 147dc042
    'runtime.closed.administrator': '此服务器不允许{kind}。由管理员决定是否可以使用；在此之前，您无需在此处进行任何操作。', // 11b4f083
    'runtime.closed.reseller': '{kind}不在您的服务商的权限中。请联系{grantor}加入。', // a26c80ee
    'runtime.closed.subscription': '{kind}不在此订阅的权限中。请联系{grantor}加入。', // b21c5c95
    'runtime.closed.add_on': '{kind}需要此订阅没有的附加项。请联系{grantor}加入。', // 66d01972
    'runtime.sandbox.full': '此服务器执行完整的网站沙箱。', // 12b93cce
    'runtime.sandbox.reduced': '此服务器执行的网站沙箱不完整。缺少：', // 5227cc13
    'runtime.sandbox.reducedAbove': '上述不完整的网站沙箱同样适用于它们。', // e108331b
    'runtime.sandbox.unknown': '服务器没有响应；其沙箱级别尚不清楚。未更改任何内容。', // d441846a
    'runtime.risk.title': '程序可以做什么、哪些行为会被阻止以及仍存在哪些风险', // 516528c4
    'runtime.risk.canDo': '它可以', // f79b3f0d
    'runtime.risk.blocked': '沙箱会阻止', // 7502f213
    'runtime.risk.network': '网络', // 1744b964
    'runtime.risk.remains': '仍存在的风险', // 428c4255
    'runtime.risk.any_code': '以网站自己的账户运行其所有者上传的任何代码', // de8fd52a
    'runtime.risk.own_folder': '只读写自己的网站文件夹', // 01e05770
    'runtime.risk.own_port': '在自己的端口上监听，CelikPanel 通过网站的 HTTPS 地址发布该端口；如果发现程序在 127.0.0.1 以外的地址上监听，“部署”时会被拒绝，之后会在其卡片上报告', // 56504e5a
    'runtime.risk.own_outbound': '打开到互联网的连接（例如连接到某个 API）', // f3cd9c85
    'runtime.risk.other_sites': '其他网站的文件和进程', // 611f4ce3
    'runtime.risk.panel_files': 'CelikPanel 的文件、密钥和数据库', // 39902d3b
    'runtime.risk.privileges': '成为 root 或获得任何其他特权', // cbd33317
    'runtime.risk.mail_ports': '通过端口 25 向任何地方发送邮件（包括本地邮件服务器），以及通过此服务器自己的端口 465 和 587 发送邮件，除非这些端口属于 CelikPanel 的邮件服务，该服务要求提供邮箱的名称和密码', // daf7ad07
    'runtime.risk.metadata': '云服务商的元数据地址', // 0e3e6daf
    'runtime.risk.other_listen': '在自己端口之外的任何端口上监听', // 74c7490b
    'runtime.risk.system_interpreters': '启动自己文件夹之外的任何程序（/bin/sh、python3 和其他系统程序）', // ad976198
    'runtime.risk.https_only': 'CelikPanel 通过 Web 服务器，在该域名的地址上以 HTTPS 向访客发布它', // 4c21c3a0
    'runtime.risk.outbound_open': '到互联网的外发连接是开放的，但端口 25 和元数据地址除外；邮件可以通过外部邮件服务商的端口 465 或 587 发出', // 168d9136
    'runtime.risk.outbound_open_set': '到互联网的外发连接是开放的，但元数据地址除外。此应用可以访问哪些邮件端口由此服务器设置；请咨询服务器管理员', // 12a9f116
    'runtime.risk.outbound_open_no_block': '到互联网的外发连接是开放的，但元数据地址除外', // f8691e4f
    'runtime.risk.outbound_abuse': '程序可能被用来攻击互联网上的其他服务器或对其进行洪泛；责任会归于此服务器的地址。', // 0ef15ac4
    'runtime.risk.mail_apis': '通过端口 2525 或服务商的 HTTP 邮件 API 发送的邮件不会被阻止。', // dde64120
    'runtime.risk.cpu_memory_share': '在其限制范围内，程序与其他所有网站共享服务器的处理器和内存。', // d244d9e3
    'runtime.risk.reduced_level': '在沙箱不完整的服务器上，该服务器所缺少的保护不起作用。', // 83334c20
    'runtime.risk.customer_code': 'CelikPanel 不检查程序的行为；其代码和更新由程序所有者负责。', // f672e87d
    'runtime.limits': '每个程序最多可使用{memory} MB 内存、单个处理器的{cpu}%以及{tasks}个进程。', // 33a65be3
    'runtime.notCovered': '不包括的内容：端口 2525 和 HTTP 邮件 API 不会被阻止，程序自身的外发流量不计入流量限制。', // a27494f2
    'runtime.upload.title': '如何上传您的程序', // 8d9e7942
    'runtime.upload.step1': '通过 SFTP（或 SSH）将程序上传到 {dir} 文件夹。该文件夹与 public_html 并列，文件管理器无法访问；在您的 SFTP 程序中，它就是下方显示的文件夹。用户名和服务器位于“文件 → FTP、SFTP 和 SSH”顶部的“连接信息”中。', // 113b0ae3
    'runtime.upload.step2': '使网站的账户能够执行它：文件权限为755或750（通过 SFTP 或 SSH 执行 chmod 755）。其他账户不得能够更改它，并且带有 setuid 或 setgid 的文件会被拒绝。', // 0c740c28
    'runtime.upload.step3': '它必须在 127.0.0.1 上监听其 PORT 环境变量中的端口；CelikPanel 会为其设置 HOST=127.0.0.1 和 PORT。', // e63701ff
    'runtime.upload.step4': '在参数中，{placeholder} 会替换为端口，例如 --listen=127.0.0.1:{placeholder}。', // c02a6abf
    'runtime.upload.step5': '请使用为此服务器构建的程序（Linux，与其处理器匹配）。脚本只有在其解释器位于应用文件夹内时才能运行：无法访问 /bin/sh 和 python3。', // 786ea737
    'runtime.upload.folder': '服务器上的应用文件夹（供服务器管理员使用）：{folder}', // 470f5233
    'runtime.upload.sftpFolder': '您的 SFTP 程序中的文件夹：', // 5a829b1e
    'runtime.upload.openAccess': '打开“文件 → FTP、SFTP 和 SSH”', // 068d439a
    'runtime.upload.notPublic': '切勿将程序的文件放入 public_html：访客可以下载其中的内容。', // 3662954e
    'runtime.upload.jit': '在运行时编译代码的程序（Node.js、Java 等）需要在其“设置”中启用“此程序在运行时编译代码”；否则它会在启动时停止，因为保护机制禁止同时可写且可执行的内存。或者，让 Node.js 在运行时不编译代码也可以启动（--jitless；运行较慢），或将 Node.js 应用作为 Node.js 网站运行（“网站 → 网站类型”）。', // 769c00de
    'runtime.upload.jitAsk': '在运行时编译代码的程序（Node.js、Java 等）在此处会在启动时停止，因为保护机制禁止同时可写且可执行的内存。此类程序需要“运行时编译代码的上传程序”操作许可；请联系{grantor}为此订阅加入。或者，让 Node.js 在运行时不编译代码也可以启动（--jitless；运行较慢），或将 Node.js 应用作为 Node.js 网站运行（“网站 → 网站类型”）。', // 27f1c282
    'runtime.jit.label': '此程序在运行时编译代码（Node.js、Java 等）', // baaa2277
    'runtime.jit.hint': '仅在您的程序需要时启用。启用后，程序可以创建同时可写且可执行的内存，而保护机制通常禁止这样做。其他保护保持不变。点击“部署”后，更改才会生效。', // ccb5d4d5
    'runtime.jit.clearing': '停用后，需要此设置的程序在下次“部署”时将无法启动。', // 3e8fbe33
    'runtime.jit.notGranted': '此订阅不包含“运行时编译代码”，因此在此设置启用时，“部署”会被拒绝。请联系{grantor}加入，或停用此设置，然后保存并部署。正在运行的程序会继续运行。', // 0028eeaf
    'runtime.jit.summary': '运行时编译代码', // efdb0b31
    'runtime.jit.on': '已启用', // 13001175
    'runtime.jit.off': '已停用', // ca7981b4
    'runtime.jit.pending': '下次“部署”时生效', // b1d24dca
    'runtime.jit.cause': '如果此程序在运行时编译代码（Node.js、Java 等），这很可能就是原因：它需要“此程序在运行时编译代码”设置。', // 084dcaa4
    'runtime.jit.turnOn': '在设置中启用', // 818571be
    'runtime.jit.turnOnHint': '此操作会勾选“设置”中的复选框；尚未保存任何内容。然后点击“保存”，再点击“部署”。', // dc2c5b4b
    'runtime.jit.owner': '此服务器的所有者通过自己的设置为此程序重新启用了该限制。从程序下次启动起，将再次禁止同时可写且可执行的内存；在其移除自己的设置之前，此设置不起作用；请咨询服务器管理员。“部署”不会改变这一点。', // 22a326ba
    'runtime.jit.ownerCause': '如果此程序在运行时编译代码（Node.js、Java 等），这很可能就是原因：此服务器的所有者通过自己的设置为其重新启用了该限制。请让服务器管理员移除该设置，然后重新启动程序。', // fe4a6f2d
    'runtime.jit.ownerOff': '此服务器的所有者通过自己的设置为此程序停用了该限制。在此设置停用期间，“部署”会在保护检查步骤停止程序，并且不会开放它。', // ceba0b4a
    'runtime.jit.ownerOffTurnOn': '请启用此设置，或让服务器管理员移除其设置。', // d07cdb16
    'runtime.jit.ownerOffAsk': '请让服务器管理员移除其设置，或联系{grantor}为此订阅加入“运行时编译代码”。', // b0694852
    'runtime.jit.askGrantor': '只有此订阅包含“运行时编译代码的上传程序”时，此类程序才能在此处运行；请联系{grantor}加入。或者，为 Node.js 使用 --jitless，或使用 Node.js 网站。', // e5eedf5f
    'runtime.upload.database': '设置数据库：将程序自己的设置命令作为计划任务运行一次（“高级 → 计划任务”）。该任务以此网站的账户运行，但不会获得程序的环境变量（包括机密值），因此该命令需要自己的数据库设置。运行后请移除该任务。如需加载 SQL 文件，请使用“数据库”部分的“导入”。', // 3ed54b8d
    'runtime.create.title': '创建程序', // 9339d045
    'runtime.create.button': '创建', // 4759498a
    'runtime.create.done': '已创建。如果尚未上传程序，请先上传，然后点击“部署”。', // f980dabd
    'runtime.entry': 'app/bin 中的程序文件', // c8e4988e
    'runtime.entry.hint': 'app/bin 下的文件名，例如 server 或 release/api。', // ba07e15e
    'runtime.args': '参数', // 7f816072
    'runtime.args.hint': '每行一个参数。只能使用字母、数字和 . _ @ : / + = , -；{placeholder} 会替换为端口。不能包含空格或引号。', // 64241fe6
    'runtime.health': '健康检查路径', // 8bf458df
    'runtime.health.hint': '每次启动后，CelikPanel 会访问此路径；成功或客户端状态（低于500）视为正常。只有程序响应后，网站才会切换到该程序。', // 6e47d35d
    'runtime.settings.title': '设置', // 74a883a0
    'runtime.settings.edit': '设置', // 74a883a0
    'runtime.settings.saved': '已保存。下次部署时生效。', // 25b5f657
    'runtime.settings.invalid': '请更正上方标出的字段后再保存。', // fe56b5e9
    'runtime.settings.applies': '更改会在下次“部署”时生效；正在运行的程序不会改变。', // a1771bc3
    'runtime.app.entry': 'app/bin/{entry}', // 28a42961
    'runtime.app.state.created': '已创建，尚未部署', // c19586cd
    'runtime.app.state.deploying': '正在部署', // 4338bdb0
    'runtime.app.state.running': '运行中', // f4ccae29
    'runtime.app.state.stopped': '已停止', // 1a4f630a
    'runtime.app.state.failed': '上次部署失败', // e40a1528
    'runtime.app.state.removing': '正在移除', // f9afd890
    'runtime.app.state.unknown': '状态尚不清楚', // 304c11c1
    'runtime.app.memory': '已使用{mb} MB 内存', // 47f191e3
    'runtime.app.restarts': '已重启{count}次', // 189e8f01
    'runtime.app.open': '打开网站', // 69ad873c
    'runtime.app.portLabel': '端口', // 72e9a59f
    'runtime.app.port': '127.0.0.1:{port}（仅限服务器内部）', // a1a2807c
    'runtime.app.noArgs': '无', // 140bedbf
    'runtime.app.healthOk': '已响应（HTTP {status}）', // c5a33ce9
    'runtime.app.healthBad': '响应不正常（HTTP {status}）', // cb3dc4d1
    'runtime.app.notDeployed': '尚未部署。请上传程序，然后点击“部署”：CelikPanel 会检查文件，在沙箱中启动它，证实保护有效，访问健康检查路径，然后才将网站切换到该程序。', // c28912a2
    'runtime.deploy': '部署', // 4c236daa
    'runtime.redeploy': '重新部署', // 23232b03
    'runtime.deployBlocked': '解决上述问题后，“部署”和“启动”会重新可用。', // ddb8651d
    'runtime.deployBlocked.deploy': '解决上述问题后，“部署”会重新可用。', // 4a86fdbb
    'runtime.start': '启动', // e4bb9f1e
    'runtime.stop': '停止', // cae7d57b
    'runtime.restart': '重启', // 6b983a81
    'runtime.logs': '日志', // 21e49eb2
    'runtime.logs.title': '日志的最后几行（机密值已隐藏）', // 42e1dbb0
    'runtime.logs.empty': '日志为空。', // 7261125c
    'runtime.independent': '此程序不依赖 CelikPanel 也能运行：它是 systemd 服务 {unit}，其文件位于 {folder}。服务器所有者可以用“sudo systemctl stop {unit}”将其停止。', // dca738cf
    'runtime.independent.customer': '此程序在服务器上作为独立的服务运行，因此即使 CelikPanel 本身未运行，它也会继续运行。', // 8c5c0a4f
    'runtime.env': '环境', // 9e471951
    'runtime.env.title': '环境变量', // b9967f94
    'runtime.env.hint': '程序从其环境中读取的值。机密值不会再次显示；如需保留，请将其字段留空。', // 38414039
    'runtime.env.key': '键', // 99a52df3
    'runtime.env.value': '值', // 8e37953d
    'runtime.env.secret': '机密', // 7e32a729
    'runtime.env.secretSet': '已设置并隐藏。仅在需要替换时输入新值。', // a376c27b
    'runtime.env.secretReplace': '已设置（输入即可替换）', // ebc6c686
    'runtime.env.add': '添加值', // e2f9f33f
    'runtime.env.removeRow': '移除 {key}', // 20b11835
    'runtime.env.empty': '尚无任何值。', // 65375850
    'runtime.env.save': '保存', // 1509f561
    'runtime.env.saved': '已保存。', // fca046cc
    'runtime.env.restart': '保存会将程序重启一次，使其读取新值。', // a8092c87
    'runtime.env.problem.format': '{key}：大写字母、数字和 _，以字母开头', // bd112fb3
    'runtime.env.problem.reserved': '{key} 由 CelikPanel 或沙箱设置', // 76487b19
    'runtime.env.problem.twice': '{key} 出现了两次', // f671f146
    'runtime.env.problem.value': '{key}：一行文本，1到4096个字符', // 94582f98
    'runtime.env.refusedNames': '以下名称由 CelikPanel 或沙箱设置，因此会被拒绝：{names}，以及以 {prefixes} 开头的名称。', // c21fc555
    'runtime.env.paste': '粘贴多个', // 0eaa116e
    'runtime.env.pasteLabel': 'NAME=value 格式的行，与 .env 文件相同', // b2a57973
    'runtime.env.pasteHint': '空行和以 # 开头的行会被跳过。列表中已有的名称会被替换。在您点击“保存”之前，不会保存任何内容。', // 74543f37
    'runtime.env.pasteAdd': '添加到列表', // 6b62dd0b
    'runtime.env.pasteDone': '已添加{added}个，已替换{replaced}个。请检查，然后点击“保存”。', // daca99f1
    'runtime.env.pasteDoneSame': '已添加{added}个，已替换{replaced}个，{same}个原本就相同。请检查，然后点击“保存”。', // 2143dc4d
    'runtime.env.pasteAllSame': '全部{same}个均已在列表中且值相同；未更改任何内容。', // 8498f4cb
    'runtime.env.pasteLine.no_equals': '第{line}行：没有 = 符号，因此未添加。', // ee324773
    'runtime.env.pasteLine.format': '第{line}行：{key} 不是可用于程序的名称（大写字母、数字和 _，以字母开头），因此未添加。', // 3db57d46
    'runtime.env.pasteLine.reserved': '第{line}行：{key} 由 CelikPanel 或沙箱设置，因此未添加。', // e1763764
    'runtime.env.pasteLine.value': '第{line}行：{key} 的值必须为一行，长度为1到4096个字符，因此未添加。', // 675ea8d9
    'runtime.env.pasteLine.twice': '第{line}行：{key} 在后面的行中再次出现；使用后面的那一行。', // 0cb2357d
    'runtime.env.pasteLine.limit': '第{line}行：列表最多可包含{max}个值，因此未添加 {key}。', // f70fd905
    'runtime.starting': '程序正在启动；CelikPanel 正在重新检查。', // d3ae30a0
    'runtime.remove': '移除程序', // fb361988
    'runtime.remove.title': '从 {domain} 移除程序', // c6ce4fde
    'runtime.remove.keep': '服务会被移除，该域名会重新显示网站。除非您在下方另行选择，否则上传的程序及其数据会保留在应用文件夹中。', // 92db00e8
    'runtime.remove.files': '同时删除应用文件夹（程序、其数据和设置）。此操作无法撤销。', // 6b04376b
    'runtime.remove.confirm': '输入 {domain} 以同时删除该文件夹', // 9238e5f4
    'runtime.op.kind.deploy': '部署', // 4c236daa
    'runtime.op.kind.remove': '移除', // 6b7b357f
    'runtime.op.running': '{kind}正在进行：{step}。无需任何操作；此页面会自动更新。', // e0957d4e
    'runtime.op.step.validate': '正在检查程序文件', // 0b4e2fcf
    'runtime.op.step.render': '正在写入受保护的服务', // 2ac1ad48
    'runtime.op.step.restart': '正在启动程序', // 457509b8
    'runtime.op.step.proof': '正在证实沙箱并等待端口', // 9f74e22e
    'runtime.op.step.health': '正在访问健康检查路径', // 69708b68
    'runtime.op.step.publish': '正在将网站切换到该程序', // 314346ab
    'runtime.op.step.done': '完成', // a4c3ed04
    'runtime.op.step.unpublish': '正在将该域名切换回网站', // 69fc8684
    'runtime.op.step.remove': '正在移除服务', // 00a28891
    'runtime.op.step.stop': '正在停止程序', // a5faba48
    'runtime.op.step.listen': '正在等待程序响应', // e40b7a34
    'runtime.out.system': '系统自身的消息：{message}', // adae5c6d
    'runtime.out.tool': 'pip 自身的输出：{message}', // bcbcbf15
    'runtime.visitors.before': '{domain} 的访客看到的内容与之前相同。', // 50ca54f4
    'runtime.visitors.answer': '在部署可正常工作的版本之前，{domain} 的访客会看到程序自身的响应（HTTP {status}）。', // 5929abc1
    'runtime.visitors.down': '在程序响应之前，{domain} 的访客会看到错误页面。', // 5b672aff
    'runtime.visitors.rollback': '程序已使用之前的环境重新启动；{domain} 的访客会看到它的响应。', // 86e081be
    'runtime.op.failed.verified_failure': '{kind}在“{step}”步骤停止：服务器发现了问题。', // accf273d
    'runtime.op.failed.prerequisite': '{kind}在“{step}”步骤停止：需要先完成某项操作。', // 9a6a0a95
    'runtime.op.failed.unknown': '{kind}在“{step}”步骤停止：结果尚不清楚。', // e3b96769
    'runtime.state.other': '服务器报告“{code}”。请点击“刷新”；如果问题持续存在，由管理员在服务器上检查该程序。', // b5be5a08
    'runtime.state.agent_unreachable': '服务器没有响应，因此程序的状态尚不清楚。未更改任何内容。', // 56c85f94
    'runtime.state.agent_unreachable.next': '请一分钟后点击“刷新”。如果仍然如此，由管理员检查 CelikPanel Agent 服务是否在运行。', // be4d6015
    'runtime.state.agent_unreachable.resume': '服务器响应后，状态会立即重新显示；程序本身不受影响。', // a3dc7117
    'runtime.state.suspended': '此订阅已暂停，因此程序已停止，无法部署或启动。', // b43f85ab
    'runtime.state.suspended.next': '请让管理员或您的服务商恢复订阅。', // 2d4449e5
    'runtime.state.suspended.resume': '订阅恢复后，程序会恢复原状。', // a36a595f
    'runtime.state.held': '{kind}处于管理员设置的安全锁定中，因此已全部停止。', // e7334990
    'runtime.state.held.next': '请等待管理员解除锁定。您的文件和设置会保留。', // 15ebc8ee
    'runtime.state.held.resume': '解除锁定不会启动任何内容；之后请在此处点击“启动”。', // 29f1a309
    'runtime.state.not_offered': '{kind}需要等待服务器管理员在此服务器上重新允许；例如，更新改变了管理员在允许之前阅读的风险摘要之后，就会出现这种情况。', // 3850fcb1
    'runtime.state.not_offered.next': '请让服务器管理员登录面板，打开“商店 → 目录管理 → {kind}”，勾选各项并点击“提供给客户”。', // 97264910
    'runtime.state.not_offered.resume': '完成后，“部署”和“设置”会在此处自动重新可用。', // 1bc942f0
    'runtime.state.not_included': '此订阅不包含{kind}。', // 9eed9eb8
    'runtime.state.not_included.next': '请联系{grantor}加入此类型：{kind}。', // 7f88ef27
    'runtime.state.not_included.resume': '加入后，“部署”和“设置”会重新可用。', // e4415f59
    'runtime.state.keeps': '正在运行的内容会继续运行，已部署的程序仍可启动、停止和重启；日志、环境和移除功能照常可用。“部署”和保存设置需要等待。', // 027cf97a
    'runtime.state.sandbox_reduced': '{kind}：此服务器执行的沙箱不完整，而管理员尚未对其接受这种情况，因此无法部署或启动此程序。', // 4b784021
    'runtime.state.sandbox_reduced.next': '由管理员修复服务器，或在“商店 → 目录管理”中逐项接受缺少的保护。', // dc63f0f3
    'runtime.state.sandbox_reduced.resume': '完成后，“部署”和“启动”会立即重新可用。', // a9478787
    'runtime.state.no_certificate': '程序只能通过 HTTPS 打开，而 {domain} 尚无证书。', // 162f6828
    'runtime.state.no_certificate.next': '请在此域名的 SSL 页面获取免费证书。', // 6c50bfb5
    'runtime.state.no_certificate.resume': '请点击“部署”。', // 4ebb16c0
    'runtime.state.disk_full': '此订阅的磁盘空间已满，因此拒绝部署。', // f2b16973
    'runtime.state.disk_full.next': '请删除不再需要的文件，或申请更多磁盘空间。', // c75801bf
    'runtime.state.disk_full.resume': '有可用空间后，“部署”会重新可用；正在运行的程序会继续运行。', // 8245acbe
    'runtime.state.entry_missing': '{dir}/{entry} 处尚无程序。', // 985d9bc6
    'runtime.state.entry_missing.next': '请通过 SFTP（或 SSH）将程序上传到 {dir}/{entry}，或在“设置”中更正文件名。该文件夹与 public_html 并列，因此文件管理器无法访问；用户名和服务器位于“文件 → FTP、SFTP 和 SSH”顶部的“连接信息”中。', // bdc5054b
    'runtime.state.entry_missing.resume': '请点击“部署”。', // 4ebb16c0
    'runtime.state.entry_not_executable': '{dir}/{entry} 不可执行。', // 4b0e65f3
    'runtime.state.entry_not_executable.next': '请将其文件权限设置为755（通过 SFTP 或 SSH 执行 chmod 755）。', // 6f8af82a
    'runtime.state.entry_not_executable.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_link': '{dir}/{entry} 是一个链接。CelikPanel 只启动真实的文件，因此链接绝不会指向网站之外。', // 3dd4fd89
    'runtime.state.entry_link.next': '请将程序文件本身上传到该位置，以替换链接。', // c5c81b08
    'runtime.state.entry_link.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_not_regular': '{dir}/{entry} 不是文件（例如，它是文件夹）。', // b981c38e
    'runtime.state.entry_not_regular.next': '请将程序文件本身放在那里，或在“设置”中指定正确的文件。', // e1c9bbaf
    'runtime.state.entry_not_regular.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_not_owned': '{dir}/{entry} 不属于此网站自己的账户，因此不会启动。', // c97a32aa
    'runtime.state.entry_not_owned.next': '请用此网站自己的 SFTP 登录账户重新上传（“文件 → FTP、SFTP 和 SSH”顶部的“连接信息”）。如果仍然显示此提示，由管理员将该文件归还给网站的账户。', // d2892651
    'runtime.state.entry_not_owned.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_setid': '{dir}/{entry} 带有 setuid 或 setgid 权限，绝不允许这样做。', // 2b020bcf
    'runtime.state.entry_setid.next': '请将其文件权限设置为755（通过 SFTP 或 SSH 执行 chmod 755）。', // 6f8af82a
    'runtime.state.entry_setid.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_writable': '服务器上的其他账户可以更改 {dir}/{entry}。', // 5e057078
    'runtime.state.entry_writable.next': '请将其文件权限设置为755，使只有网站的账户才能更改它。', // 3402f0dd
    'runtime.state.entry_writable.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_unknown_format': '{dir}/{entry} 既不是适用于此服务器的程序，也不是脚本。', // c6b15ba9
    'runtime.state.entry_unknown_format.next': '请上传已编译的 Linux 程序（例如用 GOOS=linux 构建），而不是压缩包或 Windows、macOS 文件。', // 5a203b38
    'runtime.state.entry_unknown_format.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_wrong_arch': '{dir}/{entry} 是为与此服务器不同的处理器构建的，因此无法在此处运行。', // a7e206db
    'runtime.state.entry_wrong_arch.next': '请为此服务器的处理器构建（大多数服务器为 amd64，部分为 arm64），然后重新上传。', // f19994a5
    'runtime.state.entry_wrong_arch.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_interpreter': '{dir}/{entry} 是一个脚本，其解释器位于应用文件夹之外。程序无法启动 /bin/sh、python3 或自己文件夹之外的任何内容。', // 8a034d61
    'runtime.state.entry_interpreter.next': '请上传已编译的程序，或将解释器放入应用文件夹，并在脚本的第一行指定它。', // 2e6f3257
    'runtime.state.entry_interpreter.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.entry_unreadable': '服务器无法读取程序文件，因此尚不清楚它能否运行。目前没有发现它有任何问题。', // c405d0b5
    'runtime.state.entry_unreadable.next': '请点击“刷新”。如果仍然如此，由管理员在服务器上检查该网站的账户及其应用文件夹。', // 116f51c5
    'runtime.state.entry_unreadable.resume': '文件可以读取后，此提示会消失，您即可部署。', // a391e160
    'runtime.state.app_folder_not_owned': '应用文件夹不属于此网站的账户，因此不会启动任何内容。', // febc4629
    'runtime.state.app_folder_not_owned.next': '由服务器管理员将应用文件夹归还给网站的账户；管理员可在此页面底部看到该文件夹的路径。', // b1fe008a
    'runtime.state.app_folder_not_owned.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.app_folder_not_real': '应用文件夹是一个链接（或其路径中有链接），而不是此网站的真实文件夹，因此不会启动程序。保护机制只绑定网站自己的文件夹。', // 255d22aa
    'runtime.state.app_folder_not_real.next': '请将该链接替换为真实的应用文件夹（您的 SFTP 程序会将其显示为链接）。', // cecbe7ef
    'runtime.state.app_folder_not_real.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.restart_loop': '程序启动后立即反复停止，因此系统不再将其重启。', // 68063a26
    'runtime.state.restart_loop.next': '请打开日志查看原因，修复程序或其设置，然后重新部署。', // 8ae26978
    'runtime.state.restart_loop.resume': '“部署”或“启动”会重新运行它。', // 7fb326ae
    'runtime.state.oom': '程序使用的内存超出其限制，系统已将其停止。', // d0451648
    'runtime.state.oom.next': '请让程序减少内存使用，或向管理员申请更高的限制。日志可能会显示是什么在增长。', // 269c8202
    'runtime.state.oom.resume': '“启动”或“部署”会重新运行它。', // 3eda453e
    'runtime.state.listens_elsewhere': '程序不仅在 127.0.0.1 上监听，还在公共地址上监听，因此已被停止。', // eb13d019
    'runtime.state.listens_elsewhere.next': '请使其从环境中读取 HOST 和 PORT，并只在 127.0.0.1 上监听（或在其参数中使用 {placeholder}）。', // d73c2275
    'runtime.state.listens_elsewhere.resume': '请重新部署。', // aa3056dd
    'runtime.state.port_taken': '另一个程序已在此程序的内部端口{port}上监听，因此此程序无法启动。', // 2fd9c9c2
    'runtime.state.port_taken.next': '由管理员在服务器上找到并停止另一个程序。', // d9725be0
    'runtime.state.port_taken.resume': '请点击“启动”或“部署”。', // 40207476
    'runtime.state.not_listening': '程序正在运行，但未在 127.0.0.1:{port} 上监听。', // 776d49cf
    'runtime.state.not_listening.next': '请使其从环境中读取 PORT（或在其参数中使用 {placeholder}），并在 127.0.0.1 上监听。日志会显示它的行为。', // 35da21d0
    'runtime.state.not_listening.resume': '请重新部署。', // aa3056dd
    'runtime.state.health_failing': '程序正在运行，但其健康检查路径 {path} 的响应不正常。', // 0d539d99
    'runtime.state.health_failing.next': '请打开日志；上传一个对 {path} 返回成功状态的版本并重新部署，或者，如果程序本身正常，请在“设置”中更改健康检查路径。', // bb4b9423
    'runtime.state.health_failing.resume': '请点击“刷新”重新检查，或重新部署。', // fc633737
    'runtime.reason.other': '服务器未给出其他原因。请打开日志，然后重试；如果再次出现，由管理员在服务器上检查该程序。', // e34c6849
    'runtime.reason.entry_invalid': '程序文件名无效。请在“设置”中更正（app/bin 下的文件），然后重新部署。由谁处理：您。', // 82f70a1e
    'runtime.reason.entry_unreadable': '无法在服务器上读取程序文件。请重新上传，然后重新部署；如果再次出现，由管理员检查应用文件夹。', // 93470f56
    'runtime.reason.unit_edited': '程序的服务文件在服务器上被修改过；CelikPanel 将其保持原样，并将自己的文本放在旁边。由管理员将修改内容移到附加配置文件（drop-in）文件夹，或移除该文件；然后请重新部署。', // f030460a
    'runtime.reason.unit_render': '无法准备受保护的服务文件，因此未更改任何内容。由管理员检查上传程序的限制；然后请重新部署。', // 4678781b
    'runtime.reason.unit_write': '无法写入受保护的服务文件，因此未启动任何内容。由管理员检查服务器的磁盘和 /etc/systemd/system；然后请重新部署。', // 5b9696b8
    'runtime.reason.unit_dir': '无法在服务器上准备 CelikPanel 需要的某个文件夹。由管理员检查服务器的磁盘；然后请重试。', // 24af7301
    'runtime.reason.unit_copy': '无法在移除之前将服务文件搁置备用。请重试；如果再次出现，由管理员检查 /etc/systemd/system。', // 202845e1
    'runtime.reason.unit_remove': '无法移除该服务。请重试；如果再次出现，由管理员在服务器上检查该服务。', // 1b07ff75
    'runtime.reason.unit_missing': '服务器上没有该程序的服务。请重新部署。', // ef31cb86
    'runtime.reason.env_remove': '无法移除环境文件。请重试；如果再次出现，由管理员检查 /etc/celikpanel-runtime。', // b107a0d6
    'runtime.reason.env_file': '无法在服务器上读取或写入环境文件。请重新输入这些值；如果再次出现，由管理员检查 /etc/celikpanel-runtime。', // 6ab5b96c
    'runtime.reason.sandbox_helper': '保护机制的辅助程序无法就位，因此未启动任何内容。由管理员检查 /usr/lib/celikpanel-sandbox；然后请重新部署。', // 74177793
    'runtime.reason.sandbox_egress': '邮件端口封锁无法就位，因此未启动任何内容。由管理员检查 /usr/lib/celikpanel-sandbox；然后请重新部署。', // fde4eec4
    'runtime.reason.sandbox_proof': '程序已启动，但无法证实其保护有效，因此已将其停止且未开放。由管理员排除原因（通常是服务文件被修改）；然后请重新部署。', // ceb8e923
    'runtime.reason.site_folder': '服务器上缺少该网站的文件夹，或该文件夹与预期不符。由管理员检查该网站；然后请重新部署。', // 6ad9a19b
    'runtime.reason.site_account': '该网站自己的系统账户缺失，或与此网站不匹配。由管理员在服务器上检查该网站。', // 6f1cc57c
    'runtime.reason.build_mismatch': '面板与服务器 Agent 的版本不同。由管理员完成面板更新；然后请重试。', // ada31e3b
    'runtime.reason.systemctl': '系统的服务管理器拒绝了此步骤。请打开日志，然后重试；如果再次出现，由管理员检查该服务。', // d072684d
    'runtime.reason.start_failed': '程序在启动过程中停止。请打开日志查看原因，修复后重新部署。', // c1f6b2a9
    'runtime.reason.publish': '程序正在运行，但无法将该域名切换到它。请重新部署；程序不会被启动两次。', // 73646a7a
    'runtime.reason.unpublish': '无法将该域名切换回网站。请重试移除；如果再次出现，由管理员检查该网站的 Web 服务器文件。', // 766749bc
    'runtime.reason.files': '服务已移除，但应用文件夹中的部分文件无法删除。请重试，或通过 SFTP（或 SSH）删除。', // 49397fe9
    'runtime.reason.verify': '无法在服务器上确认移除结果。请点击“刷新”；如果程序仍在列表中，请重试。', // 2692f265
    'runtime.reason.app_missing': '该程序的记录已不存在。请点击“刷新”。', // f6a6feea
    'runtime.reason.invalid_request': '服务器因请求不完整而拒绝。请点击“刷新”并重试；如果再次出现，由管理员检查面板与 Agent 的版本是否相同。', // 83e5c89b
    'runtime.admin.title': '上传的程序和 Python 应用', // 372de5ea
    'runtime.admin.desc': '您的客户自行构建并上传的程序（Go、Rust 或适用于此服务器的任何程序），以网站自己的账户在网站沙箱中运行。在您阅读程序可以做什么并将其提供之前，一切均不开放。代理商和套餐只能收窄您所提供的内容。', // 8b2465ee
    'runtime.admin.kind.program': '上传的程序', // 699104e5
    'runtime.admin.offered': '已提供', // 95e7004b
    'runtime.admin.notOffered': '未提供', // 95a607c4
    'runtime.admin.counts': '已创建{total}个，{running}个运行中', // 219872a2
    'runtime.admin.acceptedReduced': '已在接受不完整沙箱的情况下提供', // bb160ca5
    'runtime.admin.offerStale': '{kind}：此版本更改了风险摘要。请重新阅读并重新提供；在此之前，任何人都无法创建、保存其设置或部署。正在运行的内容会继续运行，“启动”不受影响。', // 5abd33ef
    'runtime.admin.levelGap': '此服务器现在执行的沙箱不完整，而您的提供并未涵盖这种情况，因此无法部署或启动此类内容。请修复服务器，或在下方逐项接受缺少的保护并重新提供。正在运行的内容会继续运行。', // 6a230bdf
    'runtime.admin.levelUnknown': '服务器未说明它执行的沙箱级别，因此暂时无法提供。请一分钟后重新读取页面。', // 696337fd
    'runtime.admin.portRange': '每个程序会获得一个介于{from}和{to}之间的内部端口。', // a085e568
    'runtime.admin.limitsTitle': '每个程序的限制', // d0315b30
    'runtime.admin.memory': '内存（MB）', // 1099c097
    'runtime.admin.cpu': '处理器（单个核心的%）', // e55de171
    'runtime.admin.tasks': '进程', // 4a81a7ba
    'runtime.admin.acceptGaps': '如需在此处提供，请逐项接受缺少的保护：', // a8368f1e
    'runtime.admin.acceptGap': '我接受：{gap}', // 4734e5ba
    'runtime.admin.readRisks': '我已阅读上传的程序可以做什么、沙箱会阻止什么以及仍存在哪些风险。', // fd255b79
    'runtime.admin.offer': '提供给客户', // 6cb52d25
    'runtime.admin.withdraw': '停止提供', // 23de2b31
    'runtime.admin.withdrawNote': '任何人都不能再创建或部署程序；正在运行的程序会继续运行。', // 70d6540b
    'runtime.admin.hold': '安全锁定', // 3892fd7f
    'runtime.admin.holdNote': '立即停止所有上传的程序，并在您解除锁定之前阻止其启动。绝不会删除文件。', // 58300ded
    'runtime.admin.holdReason': '原因（例如某个安全公告）', // e8dd14bc
    'runtime.admin.release': '解除锁定', // 7ee8566a
    'runtime.admin.releaseNote': '任何程序都不会自动启动；由各所有者重新启动自己的程序。', // 4871af32
    'runtime.admin.released': '锁定已解除。未启动任何内容；由各所有者重新启动自己的程序。', // d429b2f5
    'runtime.admin.held': '处于安全锁定中：{reason}', // c95db649
    'runtime.admin.held.stopped': '已停止：{list}', // 38d24730
    'runtime.admin.held.notStopped': '无法停止：{list}。请在服务器上检查。', // 7c5f023f
    'runtime.admin.lost': '未收到响应，因此尚不清楚是否已更改。页面已重新读取；再次点击前请先查看。', // afb43ce2
    'err.RUNTIME_APP.no_site': '未更改任何内容：此域名在此服务器上没有网站。请先为该域名添加托管。', // c3903d42
    'err.RUNTIME_APP.suspended': '未更改任何内容：此订阅已暂停。订阅恢复后，可以重新部署和启动程序。', // 0f31a8bb
    'err.RUNTIME_APP.held': '未更改任何内容：管理员已对此类型设置安全锁定。解除锁定后，可以重新部署或启动。', // f4d769f2
    'err.RUNTIME_APP.kind_unavailable': '未更改任何内容：此类程序无法在此版本中运行。', // f4f5f586
    'err.RUNTIME_APP.agent_unreachable': '服务器没有响应，因此结果尚不清楚。重试之前，请点击“刷新”读取状态。', // 3d24aca6
    'err.RUNTIME_APP.sandbox_reduced': '未更改任何内容：此服务器执行的沙箱不完整，且尚未对此类型接受这种情况。由管理员在“商店 → 目录管理”中查看。', // d7d0cc73
    'err.RUNTIME_APP.entry_invalid': '程序文件是 app/bin 下的一个名称：字母、数字、. _ 和 -，最多四层文件夹，绝不能包含“..”。', // 6770029e
    'err.RUNTIME_APP.args_invalid': '每个参数只能包含字母、数字和 . _ @ : / + = , - 以及 {port}；不能包含空格、引号、$ 或 %。最多32个参数，每个最多256个字符。', // 49c0b807
    'err.RUNTIME_APP.health_path_invalid': '健康检查路径以 / 开头，且只能包含字母、数字和 . _ ~ / -。', // 75397a91
    'err.RUNTIME_APP.site_type': '未更改任何内容：此域名已在运行 Node.js 应用或 AI 应用。请为该程序使用单独的域名或子域名。', // 6003ef63
    'err.RUNTIME_APP.site_features': '未更改任何内容：此网站有受保护的文件夹或重定向，而程序无法沿用它们。请先将其移除，然后创建程序。', // f8d41335
    'err.RUNTIME_APP.already_created': '未更改任何内容：此域名已有程序。请更改其设置，或先将其移除。', // 3f2219b1
    'err.RUNTIME_APP.not_created': '此域名尚无程序。', // 7725b5a2
    'err.RUNTIME_APP.busy': '未更改任何内容：此程序的另一项操作仍在进行中。它会自动继续；请等待其完成。', // 641ccf87
    'err.RUNTIME_APP.no_certificate': '未更改任何内容：程序只能通过 HTTPS 打开，而 {domain} 尚无证书。请在该域名的 SSL 页面获取免费证书，然后部署。', // 48d5aacb
    'err.RUNTIME_APP.not_deployed': '程序尚未部署；请先点击“部署”。', // ccf64aa3
    'err.RUNTIME_APP.env_edited': '未更改任何内容：服务器上的环境文件中有手动添加的值。如需保留，请在此处添加这些键；或从该文件中移除，然后重新保存。', // 1182a14b
    'runtime.reason.env_edited': '服务器上的环境文件中有手动添加的值，因此 CelikPanel 未将其覆盖。如需保留，请在此处添加这些键，或从该文件中移除。', // 40fd8955
    'err.RUNTIME_APP.env_values': '未更改任何内容：某个环境变量无效。键由大写字母、数字和 _ 组成；值为一行，1到4096个字符；新的机密值至少需要8个字符；最多64个值。', // 72f51cbd
    'err.RUNTIME_APP.logs_unavailable': '暂时无法从服务器读取日志。请重试。', // 7dde05f2
    'err.RUNTIME_APP.confirm_files': '如需同时删除应用文件夹，请输入域名 {domain}。不输入则保留该文件夹。', // 51a93493
    'err.RUNTIME_APP.app_created': '未更改任何内容：有程序正在使用此域名。请先在“程序”部分将其移除。', // 06f648eb
    'err.RUNTIME_APP.unit_missing': '服务器上没有该程序的服务。请重新部署。', // ef31cb86
    'err.RUNTIME_APP.systemctl': '系统的服务管理器拒绝了此操作。请打开日志查看原因，然后重试。', // 9802043b
    'err.RUNTIME_APP.env_file': '无法在服务器上写入环境文件，因此尚不清楚这些值是否已保存。请重新输入。', // b62cb684
    'err.RUNTIME_APP.invalid_request': '服务器因请求不完整而拒绝。请点击“刷新”并重试。', // f7f856df
    'err.RUNTIME_APP.risk_changed': '未更改任何内容：自打开此页面以来，风险摘要已更改。请重新阅读，然后提供。', // e2928864
    'err.RUNTIME_APP.limits': '内存必须为64到65536 MB，处理器为10到1600%，进程为16到8192。', // be8f1fe9
    'err.RUNTIME_APP.hold_reason': '请写明锁定程序的原因（例如某个安全公告），最多500个字符。', // 2046845d
    'runtime.kind.choose': '此域名上将运行什么？', // 3ecbdc56
    'runtime.kind.program': '我自己构建的程序（Go、Rust 或适用于此服务器的任何程序）', // e912bc6c
    'runtime.kind.python': 'Python Web 应用（Django、Flask、FastAPI 或任何 WSGI 或 ASGI 应用）', // dbc58cf0
    'runtime.python.create': '创建 Python 应用', // 42b0f1e7
    'runtime.python.version': '此服务器的 Python 为 {minor}，由操作系统自带。', // af8dfd5c
    'runtime.python.wheelsOnly': '软件包只来自 PyPI，且必须是预构建包（wheel）；没有适用于 Python {minor} 的 wheel 的软件包会被拒绝，并指出其名称。', // 3477503d
    'runtime.python.sourceBuilds': '软件包只来自 PyPI；管理员还允许在此服务器上从源代码构建软件包。', // 046e713d
    'runtime.python.missing': '此服务器上尚无法使用 Python 应用：{why}。由谁处理：服务器管理员。此标签页会自动更新。', // b948b7ef
    'runtime.python.why.os_unsupported': 'CelikPanel 不在此操作系统上运行 Python 应用', // 77e74a86
    'runtime.python.why.not_installed': '未安装 Python 3', // b3a064c2
    'runtime.python.why.other_python': '服务器的 python3 不是系统自带的 Python，而 CelikPanel 只使用系统自带的 Python', // 70433b4f
    'runtime.python.why.binary_missing': '未安装此服务器自带的 Python', // 7beef48f
    'runtime.python.why.venv_module': '未安装 Python 的 venv 模块', // 221a65f3
    'runtime.python.why.no_pins': '此 CelikPanel 版本尚不支持该 Python 版本；更新后即可支持', // ed9c1507
    'runtime.python.why.unread': '无法向服务器查询其 Python', // 6f9b21c1
    'runtime.python.server': '应用服务器', // d5466d3b
    'runtime.python.server.wsgi': '使用 gunicorn 的 WSGI（Django、Flask）', // b00d1d71
    'runtime.python.server.asgi': '使用 uvicorn 的 ASGI（FastAPI、Starlette）', // 8015b279
    'runtime.python.callable': '应用（模块:对象）', // 427fbb7f
    'runtime.python.callable.hint': '应用服务器从 app/src 导入您的应用的方式，例如 mysite.wsgi:application（Django）或 main:app（Flask、FastAPI）。', // f7dd3cf8
    'runtime.python.workers': '工作进程', // 7a1ec9fe
    'runtime.python.workers.hint': '1到{max}：应用内存限制中每128 MB 对应一个工作进程，最多8个。', // ec83ba5f
    'runtime.python.workersCount': '{count}个工作进程', // 874d63e4
    'runtime.python.app': 'Python 应用 {callable}', // fb1e2d86
    'runtime.python.notDeployed': '尚未部署。请将代码上传到 app/src，然后点击“部署”：CelikPanel 会检查 requirements.txt，在正在运行的环境旁从 PyPI 构建新环境，在沙箱中启动应用，证实保护有效，访问健康检查路径，然后才将网站切换到该应用。', // 42992a68
    'runtime.upload.python.title': '如何上传您的 Python 应用', // 60397d77
    'runtime.upload.python.step1': '通过 SFTP（或 SSH）将代码上传到 app/src 文件夹。该文件夹与 public_html 并列，文件管理器无法访问；在您的 SFTP 程序中，它就是下方显示的文件夹。用户名和服务器位于“文件 → FTP、SFTP 和 SSH”顶部的“连接信息”中。', // 58de8a1f
    'runtime.upload.python.step2': '请将 requirements.txt 放入 app/src。包含 -e、git 或其他 Web 地址、本地路径或其他软件包索引的行会被拒绝，并指出该行。', // 19bdc64a
    'runtime.upload.python.step3': '请以“模块:对象”的形式指定应用，与 gunicorn 或 uvicorn 从 app/src 导入它的方式相同。', // eb64030b
    'runtime.upload.python.step4': '每次部署都会在正在运行的环境旁构建新环境；构建失败不会改变任何正在运行的内容。', // 3a7a3028
    'runtime.upload.python.step5': 'CelikPanel 在 127.0.0.1 和应用自己的端口上启动应用服务器；这些不由您的代码选择。', // 46dc7f01
    'runtime.op.step.build': '正在从 PyPI 构建 Python 环境（可能需要几分钟）', // daddc698
    'runtime.state.runtime_missing': '此服务器自带的 Python 或其 venv 模块尚未就绪，因此无法在此处构建 Python 应用。', // a3c05baf
    'runtime.state.runtime_missing.next': '由管理员在“组件”下安装“Python”（服务器自带的软件包）。', // bab92bde
    'runtime.state.runtime_missing.resume': '请点击“部署”；在此期间，正在运行的应用会继续运行。', // 56db4503
    'runtime.state.src_missing': '尚无包含您代码的 app/src 文件夹（或者它是链接或文件）。', // 08134e04
    'runtime.state.src_missing.next': '请通过 SFTP（或 SSH）将代码和 requirements.txt 上传到 app/src，该文件夹与 public_html 并列，文件管理器无法访问。', // 2f0a7dae
    'runtime.state.src_missing.resume': '请点击“部署”。', // 4ebb16c0
    'runtime.state.venv_missing': '应用运行所用的环境已不在应用文件夹中。', // fb051ea4
    'runtime.state.venv_missing.next': '请点击“部署”：会根据 requirements.txt 构建新环境。', // 791fe59e
    'runtime.state.venv_missing.resume': '部署结束后，应用会重新启动。', // f1f5b36e
    'runtime.state.requirements_refused': 'requirements.txt 中的某一行要求安装 CelikPanel 不安装的内容（见下方）。未构建任何内容，正在运行的应用也未更改。', // 025c0119
    'runtime.state.requirements_refused.next': '请更改或移除该行：软件包只来自 PyPI，按名称和版本指定。', // 9dde0d21
    'runtime.state.requirements_refused.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.wheel_unavailable': '某个软件包在 PyPI 上没有适用于此服务器 Python 的预构建包（wheel），或不存在；服务器在下方指出了其名称。正在运行的应用未更改。', // 76ec2eca
    'runtime.state.wheel_unavailable.next': '请选择该软件包中发布了 Python {minor} 的 wheel 的版本，或询问管理员是否可以允许从源代码构建。', // 5de4b9fe
    'runtime.state.wheel_unavailable.resume': '请再次点击“部署”。', // 2fec97fa
    'runtime.state.build_failed': '构建 Python 环境失败；pip 的最后几行输出见下方。正在运行的应用未更改。', // 1bde6f4e
    'runtime.state.build_failed.next': '请阅读 pip 的输出，修正 requirements.txt（通常是版本冲突或哈希值错误），然后重新部署。', // 1fc693ee
    'runtime.state.build_failed.resume': '下次部署时会构建全新的环境。', // 1a87f9aa
    'runtime.state.pypi_unreachable': '构建过程无法连接到 pypi.org，因此尚不清楚能否安装您的软件包。正在运行的应用未更改。', // decb5037
    'runtime.state.pypi_unreachable.next': '请几分钟后再次点击“部署”。如果问题持续存在，由管理员检查服务器能否访问 https://pypi.org。', // 26669078
    'runtime.state.pypi_unreachable.resume': '部署会从头开始；不会留下构建到一半的内容。', // 1121c70c
    'runtime.req.line': '{file}，第{line}行：{why}', // 15240eff
    'runtime.req.text': '该行内容：{message}', // ae134730
    'runtime.req.editable': '不安装可编辑模式的软件包（-e）；请改为指定软件包名称及其版本。', // 5435c347
    'runtime.req.vcs': '不安装来自 git 或其他版本控制系统的软件包；请使用 PyPI 上的软件包。', // 74a959f5
    'runtime.req.url': '不安装来自 Web 地址的软件包；请按名称使用 PyPI 上的软件包。', // d7444d3a
    'runtime.req.path': '不会将本地文件和文件夹作为软件包安装；请将自己的代码放入 app/src。', // e5588fda
    'runtime.req.index_url': '不使用其他软件包索引；软件包只来自 PyPI。', // d654a0e5
    'runtime.req.extra_index_url': '不使用额外的软件包索引；软件包只来自 PyPI。', // 3788d0f7
    'runtime.req.trusted_host': '不允许信任其他主机。', // dd2a894a
    'runtime.req.find_links': '不安装来自其他位置（-f）的软件包。', // 498980f3
    'runtime.req.constraint_outside': '不读取 app/src 之外的约束文件。', // fea2cd85
    'runtime.req.nested_outside': '不读取 app/src 之外的需求文件。', // dd733de6
    'runtime.req.nested_missing': '此行指定的文件不在 app/src 中。', // 242005f7
    'runtime.req.option': 'requirements.txt 中不允许使用此 pip 选项。', // 01b28fca
    'runtime.req.syntax': '无法将此行识别为软件包名称和版本。', // cb09fd67
    'runtime.req.too_large': 'requirements.txt 及其包含的文件过大（最多16个文件，每个256 KiB，总计4000行）。', // 97d3f4df
    'runtime.req.nested_too_deep': '需求文件的包含层级超过四层。', // 258130c3
    'runtime.reason.build_files': '无法在服务器上写入构建的输入文件，因此未构建任何内容。请重试；如果再次出现，由管理员检查 /run/celikpanel-rtbuild。', // d14d4fa8
    'runtime.reason.build_record': '服务器无法记录此次构建，因此未启动构建。请重试；如果再次出现，由管理员检查服务器的磁盘。', // ad2b0e71
    'runtime.reason.reach_entry': 'CelikPanel 无法让此程序在此服务器上通过自己的端口响应，因此未启动该程序，也未作其他任何更改。管理员可在“监控”中查看原因；解决后请重新部署。', // 641dd469
    'runtime.risk.pypi_packages': '从 PyPI 将软件包安装到自己的环境中', // 1bf49624
    'runtime.risk.pypi_third_party': 'PyPI 软件包是他人编写的代码。CelikPanel 只检查文件是否与 PyPI 发布的哈希值一致，不检查软件包的行为。', // 8666726c
    'runtime.risk.interpreter_exec': 'Python 应用可以启动服务器的其他程序，并在运行时生成代码；只有沙箱限制它们可以访问的内容。', // f95c6322
    'runtime.risk.source_builds': '从源代码构建软件包时，会在部署期间于同一沙箱中运行各软件包自己的构建代码。', // ffe8754a
    'runtime.admin.kind.python': 'Python 应用', // cc14455e
    'runtime.admin.python.version': '此服务器的 Python：{minor}（操作系统自带）。CelikPanel 会为每个应用添加固定版本的 gunicorn 或 uvicorn。', // df52f9ee
    'runtime.admin.python.missing': '尚无法提供 Python 应用：{why}。', // 0de03689
    'runtime.admin.python.install': '请在“组件”下安装“Python”；然后在此处提供。', // fa714b24
    'runtime.admin.sourceBuilds': '同时允许从源代码构建软件包', // 0b92e807
    'runtime.admin.sourceBuilds.note': '默认停用。启用后，对于没有预构建 wheel 的软件包，pip 可能会在部署期间（在沙箱中）运行该软件包自己的构建代码；上方的风险摘要对此有说明。', // 9e065f4d
    'runtime.admin.readRisks.python': '我已阅读 Python 应用可以做什么、沙箱会阻止什么以及仍存在哪些风险，包括来自 PyPI 的第三方软件包。', // be5236d1
    'err.RUNTIME_APP.runtime_missing': '未更改任何内容：此服务器自带的 Python 及其 venv 模块尚未就绪。由管理员在“组件”下安装“Python”。', // 9be93063
    'err.RUNTIME_APP.python_settings': '应用的格式为“模块:对象”（例如 main:app），应用服务器为 WSGI 或 ASGI，工作进程数为1到{max}。', // 4486a183
    'err.RUNTIME_APP.python_moved': '未更改任何内容：此应用是为与服务器当前版本不同的 Python 设置的。请打开“设置”并保存一次，将其切换到服务器的 Python，然后部署。', // 3789821d
    'runtime.risk.jit_memory': '如果所有者启用了“运行时编译代码”，程序可以创建同时可写且可执行的内存；其余保护仍会限制它可以访问的内容。套餐可以不包含“运行时编译代码的上传程序”操作许可。', // 981179f4
    'err.RUNTIME_APP.jit_create_not_granted': '未创建任何内容：此订阅不包含“运行时编译代码的上传程序”。请联系{grantor}加入，或在停用该设置的情况下创建程序。', // 561d1066
    'err.RUNTIME_APP.jit_not_granted': '未更改任何内容：此订阅不包含“运行时编译代码”。请联系{grantor}加入，或在程序的“设置”中取消该设置并部署。正在运行的程序会继续运行。', // 2b8b1664
    'err.RUNTIME_APP.jit_kind': '未更改任何内容：只有上传的程序才能设置为在运行时编译代码。', // 422cf49b
    'err.RUNTIME_APP.jit_settings_not_granted': '未更改任何内容：此订阅不包含“运行时编译代码的上传程序”。请联系{grantor}加入。如果保持该复选框原样，则可以保存其他设置。', // f47f061e
    'err.RUNTIME_APP.settings_changed': '未保存任何内容：此程序的设置在此期间已被更改（例如在另一个窗口中）。现在显示的是当前设置，替换了您未保存的更改。请重新进行更改并保存。', // 5b2d2a4b
    'runtime.reason.jit_not_granted': '此程序设置为在运行时编译代码，而此订阅不包含该项，因此部署在作出任何更改之前已停止。请联系{grantor}加入“运行时编译代码的上传程序”，或在“设置”中取消该设置，然后保存并部署。正在运行的程序会继续运行。', // 595f651e
    'runtime.reason.gate_unread': 'CelikPanel 无法读取自己的记录（谁点击了“部署”，或此订阅的操作许可），因此部署在作出任何更改之前已停止。请再次点击“部署”。如果再次发生，由服务器管理员在 CelikPanel 的日志中查找无法读取其数据库的原因。正在运行的程序会继续运行。', // f977673b
    'audit.resource.runtime': '上传的程序', // 699104e5
    'dashboard.audit.action.runtime.create': '创建了一个上传的程序', // 5cb69c5b
    'dashboard.audit.action.runtime.deploy': '开始部署一个上传的程序', // 975bdf33
    'dashboard.audit.action.runtime.env': '更改了一个上传的程序的环境', // 96c853c4
    'dashboard.audit.action.runtime.hold': '对上传的程序设置了安全锁定', // e8b3eee2
    'dashboard.audit.action.runtime.offer': '提供了上传的程序', // 304b7bc6
    'dashboard.audit.action.runtime.release': '解除了上传的程序的安全锁定', // 6abc8444
    'dashboard.audit.action.runtime.remove': '开始移除一个上传的程序', // 5f29c2fc
    'dashboard.audit.action.runtime.restart': '重启了一个上传的程序', // 7258b239
    'dashboard.audit.action.runtime.settings': '更改了一个上传的程序的设置', // 7bccd697
    'dashboard.audit.action.runtime.start': '启动了一个上传的程序', // c617038a
    'dashboard.audit.action.runtime.stop': '停止了一个上传的程序', // 92b6df31
    'dashboard.audit.action.runtime.withdraw': '停止提供上传的程序', // 920a8f6a
    'securityAudit.title': '安全检查', // 7efbf220
    'securityAudit.description': '只读检查会尽可能比较已确认的实时状态，并将未经证实的实时行为标记为未知。', // 079aaed8
    'securityAudit.readOnly': '只读扫描。它不会更改任何设置，也绝不会运行自动修复。', // 5bf54199
    'securityAudit.refresh': '重新运行', // 3e310b75
    'securityAudit.checking': '正在检查…', // ec963ffc
    'securityAudit.loadFailed': '无法运行安全检查。', // 1e0d1bf9
    'securityAudit.invalidResponse': '无法验证安全检查的响应。', // 69748471
    'securityAudit.summaryHealthy': '所有支持的检查均已通过。', // 1c0c26d0
    'securityAudit.summaryIssues': '需要处理：{fail}项失败，{warning}项警告，{unknown}项未知。', // 52558340
    'securityAudit.status.pass': '已通过', // 436fe71b
    'securityAudit.status.warning': '警告', // e981ddae
    'securityAudit.status.fail': '失败', // 031a8f0f
    'securityAudit.status.unknown': '未知', // b764cdc0
    'securityAudit.check.firewallEngine': '防火墙引擎', // c74501a1
    'securityAudit.check.firewallDefaultDrop': '默认拒绝策略', // fc5ae025
    'securityAudit.check.firewallPersistence': '重启后的防火墙', // e9cfc320
    'securityAudit.check.listeners': '可访问的服务与防火墙', // 74bfb2a5
    'securityAudit.check.ssh': 'SSH 身份验证', // 13f9507e
    'securityAudit.check.reboot': '待重启', // 904fff2a
    'securityAudit.check.signedUpdate': '签名更新的信任', // 82af0efb
    'securityAudit.check.tlsCertificate': '面板 TLS 证书', // 2ab5da3c
    'securityAudit.check.tlsSelfSigned': '自签名 TLS', // d758fa62
    'securityAudit.check.tlsExpiry': 'TLS 有效期', // 64df965e
    'securityAudit.check.tlsKeyMatch': 'TLS 证书/密钥对', // b1fe9498
    'securityAudit.check.tlsHostname': '面板地址与证书', // 421661b7
    'securityAudit.code.tlsHostnameMatch': '证书对您打开面板所用的地址有效。', // 5ebb97a1
    'securityAudit.code.tlsHostnameMismatch': '证书对您打开面板所用的地址无效，因此浏览器会在该地址显示警告。请使用证书涵盖的名称（见下方）打开面板，或在“设置”中为此名称获取证书。', // 49517168
    'securityAudit.code.tlsHostnameAddress': '您通过 IP 地址打开了面板。通过 IP 地址访问时，面板显示其启动证书，因此浏览器会显示警告；请使用证书涵盖的名称（见下方）打开面板。', // 95f7b27a
    'securityAudit.tlsNames': '面板证书涵盖', // 8b77f3f2
    'securityAudit.listenerFindings': '端口检查结果', // 093a2003
    'securityAudit.listenerFinding': '{protocol}/{port}: {detail}', // 5c75fbc7
    'securityAudit.tcpAllowlist': '生效的 TCP 允许列表', // a59dc35f
    'securityAudit.udpAllowlist': '生效的 UDP 允许列表', // 202b3b89
    'securityAudit.generatedAt': '检查时间', // 0c252225
    'securityAudit.build': '已验证的构建版本', // 53d850cf
    'securityAudit.keyFingerprint': '更新密钥指纹', // 7661b464
    'securityAudit.none': '无', // dc937b59
    'securityAudit.code.unknown': '无法识别该结果代码；此检查不视为通过。', // 0c826496
    'securityAudit.code.platformUnsupported': '此平台尚无法证实此项检查。', // e91f5eb9
    'securityAudit.code.firewallEngineAvailable': '已验证的 nftables 引擎可用且可读取。', // 36ca9e73
    'securityAudit.code.firewallEngineUnavailable': '已验证的 nftables 引擎不可用。', // 7a47b7f7
    'securityAudit.code.firewallStateUnreadable': '无法安全读取生效的防火墙状态。', // e7bdc557
    'securityAudit.code.firewallDisabled': 'CelikPanel 的实时默认拒绝防火墙表不存在。', // 73f06e64
    'securityAudit.code.firewallPolicyDrop': '生效的入站基础链采用默认拒绝策略。', // 34769407
    'securityAudit.code.firewallPolicyNotDrop': '生效的入站基础链未采用默认拒绝。', // 24b3283a
    'securityAudit.code.firewallPolicyAmbiguous': '生效的入站策略较复杂或不明确，因此未标记为安全。', // fb4eff57
    'securityAudit.code.firewallPersistenceReady': '实时策略有可供重启后使用的有效快照。', // 5a195c9b
    'securityAudit.code.firewallPersistenceMissing': '重启后，不会从已验证的快照恢复防火墙。', // 70c2dc45
    'securityAudit.code.firewallPersistenceStale': '存在已保存的防火墙规则，但未生效。', // bc8d18ea
    'securityAudit.code.firewallPersistenceInvalid': '已保存的防火墙快照无效或不安全。', // bcd51ba0
    'securityAudit.code.firewallPersistenceUnverified': '无法验证防火墙的持久保存状态。', // ae116ba5
    'securityAudit.code.listenersMatchAllowlist': '防火墙允许的每个端口都有服务在监听；被阻止的监听端口不会对外暴露。', // 7d2974b6
    'securityAudit.code.listenerNotAllowed': '有服务正在监听生效的防火墙允许列表之外的端口。', // da5fc81c
    'securityAudit.code.allowedNoListener': '防火墙开放了此端口，但没有公共服务在其上监听。', // 487f4a5d
    'securityAudit.code.listenerStateUnreadable': '无法安全读取监听套接字。', // 7d2eb81c
    'securityAudit.code.listenerStateAmbiguous': '在明确的默认拒绝允许列表生效之前，无法比较监听端口。', // 634cc183
    'securityAudit.code.findingLimitExceeded': '端口检查结果的数量超出了检查上限。', // 10ecd8f6
    'securityAudit.code.sshKeyOnly': 'SSH 的密码登录和键盘交互式登录已停用；root 已禁用或仅限密钥登录。', // b2f4e389
    'securityAudit.code.sshPasswordAuthEnabled': 'SSH 的密码或键盘交互式身份验证已启用。', // ae60bac3
    'securityAudit.code.sshNonKeyAuthEnabled': '磁盘上配置的 SSH 策略启用了非密钥的身份验证方法。', // 16862218
    'securityAudit.code.sshRootLoginUnrestricted': '磁盘上配置的 SSH 策略允许不受限制的 root 登录。', // 23be90f0
    'securityAudit.code.sshPolicyUnreadable': '无法安全读取磁盘上配置的 sshd 策略。', // 0022eb03
    'securityAudit.code.sshPolicyAmbiguous': '磁盘上配置的 sshd 策略包含条件规则或不支持的规则，因此未标记为安全。', // 092a6150
    'securityAudit.code.sshPolicyLiveUnverified': '磁盘上配置的 SSH 策略停用了检测到的非密钥方法，但正在运行的守护进程的启动参数和重新加载状态未经证实。', // 4878c2e3
    'securityAudit.code.rebootNotRequired': '该受支持的操作系统报告没有待处理的重启。', // 2e542b3a
    'securityAudit.code.rebootRequired': '操作系统报告需要重启。', // 8e9dc082
    'securityAudit.code.rebootStateUnknown': '面板无法判断此服务器是否需要重启：此操作系统不报告该信息。如果您更新了内核或系统库，请在空闲时段重启服务器。在 Arch Linux 上，如果 `uname -r` 与 `pacman -Q linux` 显示的版本不同，则需要重启。', // abfdb8ba
    'securityAudit.code.signedUpdateIdentityUnverified': '此服务器上的更新签名密钥格式正确且与此版本匹配，但面板无法自行证实它是发布者的密钥。作为管理员，请您将其指纹与发布者通过其他渠道（例如官方下载页面）提供给您的指纹进行比较。如果一致，则无需其他操作。', // f85b445d
    'securityAudit.code.signedUpdateNotEnrolled': '签名更新的信任尚未完全登记。', // 62ffd860
    'securityAudit.code.signedUpdateUnsafe': '签名更新的信任文件存在，但其元数据或内容不安全。', // 96005877
    'securityAudit.code.signedUpdateUnreadable': '无法安全检查签名更新的信任。', // 4a14921f
    'securityAudit.code.tlsCertificateValid': '配置的证书文件可读取且结构有效；这并不能证实正在运行的监听程序已重新加载它。', // ff4c9cd7
    'securityAudit.code.tlsNotManaged': 'TLS 已停用，或未配置有效的证书来源。', // 09b4825d
    'securityAudit.code.tlsIncomplete': '配置的 TLS 证书/密钥对不完整或不安全。', // 4cd4fed1
    'securityAudit.code.tlsUnreadable': '无法安全读取配置的 TLS 文件。', // 9ad46a00
    'securityAudit.code.tlsInvalid': '面板证书的结构无效。', // 2a24214d
    'securityAudit.code.tlsMetadataUnsafe': '配置的 TLS 路径、所有权、文件权限或链接元数据不安全。', // 684811b6
    'securityAudit.code.tlsLiveUnverified': '无法将正在运行的 TLS 监听程序与配置的证书文件进行安全比较。', // 27a8861a
    'securityAudit.code.tlsLiveMismatch': '正在运行的 TLS 监听程序提供的证书与配置的证书文件不同。', // 9eafcfe4
    'securityAudit.code.tlsUnknown': '无法根据当前配置的证书文件证实此 TLS 属性。', // 4072476b
    'securityAudit.code.tlsSelfSigned': '面板证书是自签名证书；浏览器无法建立公共信任。', // 69807e93
    'securityAudit.code.tlsNotSelfSigned': '该证书不是自签名证书；此本地检查不推断证书颁发机构的信任。', // 7e754038
    'securityAudit.code.tlsChainUnverified': '配置的证书不是自签名证书，但证书颁发机构链、主机名和运行中监听程序的信任未经证实。', // 35a3010f
    'securityAudit.code.tlsValid': '面板证书目前有效，剩余有效期超过30天。', // 1f11222f
    'securityAudit.code.tlsExpiring': '面板证书将在30天内到期。', // bef5131e
    'securityAudit.code.tlsExpired': '面板证书已过期。', // 454d95ea
    'securityAudit.code.tlsNotYetValid': '面板证书尚未生效。', // e600566c
    'securityAudit.code.tlsKeyMatch': '证书与私钥匹配。', // e280f29c
    'securityAudit.code.tlsKeyMismatch': '证书与私钥不匹配，或密钥无效。', // 9f73a292
    'f2b.tab.jails': 'Jail', // 236a3ea2
    'f2b.tab.banned': '已封禁的 IP', // 0ece5643
    'f2b.tab.config': '配置', // b332c349
    'f2b.col.jail': 'Jail', // 564ce883
    'f2b.col.banned': '已封禁', // 05eb2107
    'f2b.col.ip': 'IP 地址', // 0302a467
    'f2b.unban': '解除封禁', // 25fb5989
    'f2b.confirmUnban': '从 {jail} 中解除对 {ip} 的封禁？', // ace05b05
    'f2b.unbanned': '已解除 IP 封禁', // fdbb22f1
    'f2b.emptyJails': '没有启用的 jail', // 489db7ff
    'f2b.emptyBanned': '没有已封禁的 IP', // bd101143
    'f2b.jails.checking': '正在读取 Fail2ban 的 jail…', // 5d236b35
    'f2b.jails.unknown': '无法从服务器读取 Fail2ban 的 jail，因此未列出。这并不表示没有。未更改任何内容。请重试。', // 86ddf6b3
    'f2b.banned.checking': '正在读取 Fail2ban 已封禁的地址…', // 08c4c0ea
    'f2b.banned.unknown': '无法从服务器读取 Fail2ban 已封禁的地址，因此未列出。这并不表示没有封禁任何地址。未更改任何内容。请重试。', // d9f1c1b8
    'f2b.config.checking': '正在读取 Fail2ban 的设置…', // 84649372
    'f2b.config.unknown': '无法从服务器读取 Fail2ban 的设置，因此未予显示。未更改任何内容。请重试。', // 8d7d29e8
    'f2b.banTime': '封禁时长', // 2a1290c5
    'f2b.findTime': '检测时间窗口', // c4dad32a
    'f2b.maxRetry': '最大重试次数', // e3151eaa
    'f2b.ignoreIp': '忽略的 IP（白名单）', // a721f88c
    'f2b.configReadonly': '只读。尚不支持编辑 Fail2ban 配置。', // f1c57671
    'vpn.title': 'VPN', // 2762a067
    'vpn.subtitle': '通过内置的 WireGuard 服务器进行安全的远程访问', // 40adfb1f
    'vpn.serverRunning': 'VPN 服务器正在运行 — {endpoint}', // 124474a2
    'vpn.serverStopped': 'VPN 服务器已安装但未运行', // 74c13996
    'vpn.notInstalled': '未安装 WireGuard — 请先在“组件”中安装', // 19af2515
    'vpn.installWireGuard': '安装 WireGuard', // c88cbd54
    'vpn.notOffered': '此服务器未提供 VPN。如有需要，请咨询您的服务商。', // 70d2706e
    'vpn.peerCount': '已配置{count}个设备', // 1b384d73
    'vpn.setup': '启动 VPN 服务器', // b501ae45
    'vpn.setupDone': 'VPN 服务器已启动。', // 160eb2a3
    'vpn.addPeer': '添加设备', // 5469d968
    'vpn.peerNamePlaceholder': '设备名称（例如 work-laptop）', // 1c7bc7fd
    'vpn.issue': '创建配置', // 12d8184e
    'vpn.peerAdded': '设备已添加。', // ce577425
    'vpn.peerRemoved': '设备已移除 — 其访问权限立即失效。', // fa11ee47
    'vpn.deleteConfirm': '移除“{name}”？其 VPN 访问会立即停止。', // 93c92b1a
    'vpn.removeDevice': '移除 {name} 的 VPN 访问权限', // 2a8c634c
    'vpn.configTitle': '{name} 的配置', // 3c10b13f
    'vpn.configOnce': '仅显示一次 — 私钥不会被存储。请立即下载并导入 WireGuard 应用。', // d67307de
    'vpn.configNotShown': '设备 {name} 已添加；没有重复添加。其配置未能到达此页面，而配置只显示一次且不会存储，因此无法再次显示。如果 {name} 在下方列表中，请将其移除；然后重新添加该设备以获取新配置。', // 7846d670
    'vpn.deliveryAckFailed': '服务器无法确认送达。请保持此页面打开并重试；未经确认的访问权限会自动移除。', // 88cf7dd5
    'vpn.retryDeliveryAck': '重试确认', // b7d849d6
    'vpn.deliveryConfirmed': '配置已确认送达。', // 7f433e20
    'vpn.savedClose': '我已保存 — 关闭', // 6f4fc122
    'vpn.download': '下载 .conf', // 75ff03a7
    'vpn.copy': '复制', // e21f935f
    'vpn.copied': '已复制。', // d249818e
    'vpn.peers': '设备', // 4ba5121d
    'vpn.noPeers': '尚无 VPN 设备', // 9dfdfda4
    'vpn.noPeersHint': '创建配置以连接笔记本电脑或手机。', // 364ddd13
    'vpn.colName': '名称', // dcd1d522
    'vpn.colIP': 'VPN 地址', // 3518938a
    'vpn.colStatus': '上次握手', // 39d6b521
    'vpn.colTraffic': '流量', // 4876efb7
    'vpn.colState': '状态', // 920e413c
    'vpn.online': '已连接', // 22965568
    'vpn.neverConnected': '从未连接', // 0dac3736
    'vpn.tabOverview': '概览', // d4b1ea57
    'vpn.tabDevices': '设备', // 4ba5121d
    'vpn.tabPolicy': '服务器策略', // 2b06fa63
    'vpn.valueUnavailable': '不可用', // 67a926f7
    'vpn.serverTitle': 'WireGuard 服务器', // ec12df65
    'vpn.running': '运行中', // f4ccae29
    'vpn.notRunning': '未运行', // 9e3856ee
    'vpn.releaseManaged': '由版本管理', // 056e50d5
    'vpn.endpoint': '公共端点', // 7725dd50
    'vpn.protocolPort': '协议 / 端口', // 92c292af
    'vpn.activeDevices': '已授权的设备', // 9a17e699
    'vpn.desiredLedger': '期望状态记录', // 6c07f45f
    'vpn.syncReady': '期望状态与实时状态一致', // 3fec0589
    'vpn.syncAttention': '同步需要处理', // 08c2968a
    'vpn.syncDescription': '{pending}项操作等待中，{errors}项操作失败。', // 277b7e0d
    'vpn.sqliteDesiredState': 'SQLite 存储设备的期望状态；Agent 将完整快照应用到 WireGuard。', // 316a0cc8
    'vpn.resync': '安全地重新同步', // 5788a447
    'vpn.resyncDone': 'VPN 的期望状态已重新同步。', // 6137cd99
    'vpn.serverPolicyCard': '服务器策略', // 2b06fa63
    'vpn.serverPolicyHint': '查看固定的接口、隧道、DNS 和主机要求。', // 8d651730
    'vpn.viewPolicy': '查看服务器策略', // b35236b6
    'vpn.deviceCard': '设备访问', // 4f8a807b
    'vpn.manageDevices': '管理设备', // 3511575c
    'vpn.keyCard': '服务器公钥', // 3bff38fd
    'vpn.qrAlt': '{name} 的 WireGuard 二维码', // 069b0d7b
    'vpn.scanQR': '请在 WireGuard 应用中扫描。', // 8fb0547a
    'vpn.subscriptionRequired': '每个设备都属于一个具有有效 VPN 权限的订阅。', // afb6d904
    'vpn.subscription': '订阅', // 4999c6c6
    'vpn.selectSubscription': '选择订阅', // ed19c102
    'vpn.deviceName': '设备名称', // 155106be
    'vpn.noSubscriptions': '没有可访问的订阅具有有效的 VPN 访问权限。请先授予 VPN 附加项，再签发设备配置。', // f6df85d4
    'vpn.deviceStateHint': '期望状态与已应用状态分开显示，以便失败的移除操作仍然可见。', // 79880afd
    'vpn.desiredState': '期望状态', // 125bdb16
    'vpn.syncState': '已应用状态', // 56eeed0f
    'vpn.desiredActive': '访问有效', // 3658ccac
    'vpn.desiredRevoked': '访问已撤销', // 42849e0b
    'vpn.sync.pending': '等待中', // 331551b0
    'vpn.sync.applied': '已应用', // 0c79a9c2
    'vpn.sync.error': '失败', // 031a8f0f
    'vpn.policyTitle': '由版本管理的服务器策略', // 79aff312
    'vpn.readOnly': '只读', // 8ac76735
    'vpn.policyDescription': '这些值由此 CelikPanel 版本固定，不能作为原始命令、路径或端口进行编辑。', // 23429fa1
    'vpn.noEditableProfile': '此版本没有可编辑的网络配置。请更改经过验证的版本策略，而不是单独的主机命令。', // ed24794e
    'vpn.interface': '接口', // c26b3ed4
    'vpn.network': 'VPN 网络', // 9690a7c2
    'vpn.serverAddress': '服务器 VPN 地址', // dc88b00d
    'vpn.clientDNS': '客户端 DNS', // 0d213fa5
    'vpn.allowedIPs': '客户端 AllowedIPs', // 86d839d6
    'vpn.tunnelMode': '隧道模式', // c024f475
    'vpn.fullTunnel': '全隧道', // 7773dab2
    'vpn.publicKey': '服务器公钥', // 3bff38fd
    'vpn.hostRequirements': '主机要求', // f9698187
    'vpn.hostRequirementsHint': 'Agent 会先验证这些要求，然后才报告设置成功。', // c6f88524
    'vpn.reqFirewall': '防火墙', // f12efc4d
    'vpn.reqFirewallHint': '入站 UDP/51820 必须可以访问。', // 2db7cc3e
    'vpn.reqForwarding': 'IPv4 转发', // c5eaffce
    'vpn.reqForwardingHint': '必须转发全隧道的客户端流量。', // 01ee9bf6
    'vpn.reqNAT': '出站 NAT', // a8e9d479
    'vpn.reqNATHint': '客户端流量通过已验证的默认接口发出。', // c9bdef9e
    'vpn.required': '必需', // 4850b174
    'vpn.notRequired': '非必需', // 5fe2851c
    'vpn.managedSafetyTitle': '面板中不提供原始主机设置', // d6508458
    'vpn.managedSafetyHint': 'CelikPanel 会验证并应用固定的策略。此页面不接受 shell 命令、任意文件路径或自定义监听端口。', // 1486ada4
    'firewall.title': '防火墙：', // 6aed082c
    'firewall.on': '已启用', // 13001175
    'firewall.off': '已停用', // ca7981b4
    'firewall.onHint': '只有这些端口可以访问；其他所有端口均被阻止。', // aff206f9
    'firewall.offHint': '所有端口均开放（发行版默认）。启用后只开放正在运行的服务所用的端口。', // 73aee7b6
    'firewall.noEngine': '未安装引擎', // 91a4c71f
    'firewall.noEngineHint': '面板防火墙需要其引擎（nftables）— 请从下方的“安全”部分安装“防火墙引擎”。如果改用 ufw / 云防火墙，请保持停用。', // c12c033d
    'firewall.unknown': '状态未知', // e412d872
    'firewall.unknownHint': 'CelikPanel 无法验证当前生效的防火墙规则。在能够安全读取状态之前，控件保持禁用。', // 8d7d14c0
    'firewall.loadFailed': '防火墙状态请求失败。', // ec8fa01b
    'firewall.invalidResponse': '服务器返回了无效的防火墙状态响应。', // 399bf636
    'firewall.controlUnavailable': '不可用', // ca184496
    'firewall.turnOn': '启用', // 5a1f096a
    'firewall.turnOff': '停用', // 06f0e210
    'firewall.onDone': '防火墙已启用 — 只开放必需的端口。', // e403397c
    'firewall.offDone': '防火墙已停用 — 所有端口均开放。', // 0a201109
    'firewall.changeFailed': '无法更改防火墙设置。', // 1afb711e
    'firewall.confirm.enable.title': '启用 CelikPanel 防火墙？', // ac0d661d
    'firewall.confirm.enable.description': '默认拒绝策略会立即应用。已验证的 SSH、面板和正在运行的服务的端口保持开放。', // 85411cde
    'firewall.confirm.enable.button': '启用防火墙', // 01129e1f
    'firewall.confirm.disable.title': '停用 CelikPanel 防火墙？', // 159a315c
    'firewall.confirm.disable.description': 'CelikPanel 的规则将被移除，所有网络端口将恢复为发行版默认状态。', // a1bdae77
    'firewall.confirm.disable.button': '停用防火墙', // cb4cc6be
    'firewall.confirm.save.title': '保存此防火墙规则以便重启后生效？', // e37746de
    'firewall.confirm.save.description': '服务器重启后，会自动恢复当前已验证的实时规则。', // 99a9f48a
    'firewall.confirm.save.button': '保存以便重启后生效', // fc475526
    'firewall.persistenceMissing': '实时规则未保存，重启后不会保留。', // e3615eda
    'firewall.saveForReboot': '保存以便重启后生效', // fc475526
    'firewall.persistenceSaved': '防火墙规则已保存，重启后仍会生效。', // e07f1f15
    'firewall.persistenceSaveFailed': '无法保存防火墙规则以便重启后生效。', // 620cf954
    'firewall.persistence.stale': '存在已保存的规则，但未生效。', // 9850de4d
    'firewall.persistence.invalid': '已保存的防火墙规则无效。', // cd17b0bf
    'firewall.persistence.unverified': '无法验证防火墙的持久保存状态。', // ae116ba5
    'firewall.ssh.no_ssh_service.state': '此服务器没有 SSH 服务，因此没有保持开放的 SSH 端口。', // 2bf9e910
    'firewall.ssh.ssh_not_listening.state': '此服务器有 SSH 服务，但无法证实有正在监听的 SSH 端口。请先启动 SSH，再启用防火墙。', // 1c8eba6c
    'firewall.ssh.discovery_failed.state': '无法确定此服务器是否有可访问的 SSH 端口，因此无法启用防火墙。', // 5793ed33
    'firewall.ssh.no_ssh_service.title': '此服务器没有 SSH 服务。', // 1b419bde
    'firewall.ssh.no_ssh_service.body': '防火墙通常会保持此服务器的 SSH 端口开放，让您始终有办法重新进入服务器。此处没有可保持开放的 SSH 服务。如果此后您无法使用面板，则需要通过服务商的控制台才能访问此服务器。', // 39adc357
    'firewall.ssh.no_ssh_service.acknowledgement': '我了解此服务器没有 SSH 服务，并且如果无法使用面板，我需要通过服务商的控制台才能访问它。', // 3944abcb
    'firewall.ssh.no_ssh_service.confirm': '仍然启用防火墙', // 2b08e4ec
    'firewall.compact.on': '防火墙已启用', // b344bab1
    'firewall.compact.ports': '开放端口：{n}', // 1ceb4e78
    'firewall.compact.settings': '在“安全”中管理', // 6bcb5885
    'securityPage.subtitle': '此服务器安全吗？在一处查看其防火墙、Fail2ban，以及对其对外暴露内容的只读检查。', // c507d2b1
    'securityPage.f2b.desc': '封禁反复登录 SSH、邮件和其他服务失败的地址。', // b7faea28
    'securityPage.f2b.checking': '正在读取组件记录…', // d54c4b6a
    'securityPage.f2b.unknown': '无法读取 Fail2ban 是否已安装。', // 9451807d
    'securityPage.f2b.running': '运行中。', // 117f7d1e
    'securityPage.f2b.installedUnknown': '已安装。尚未读取它是否在运行；其组件页面会读取。', // e54cea22
    'securityPage.f2b.notRunning': '已安装但未运行：目前不会封禁反复登录失败的地址。请在其组件页面上启动它。', // e483ff7e
    'securityPage.f2b.notInstalled': '未安装：不会封禁反复登录失败的地址。您可以从“组件”中安装。', // f98ebac9
    'securityPage.f2b.notChecked': '尚未在此服务器上检查。“组件”页面会运行检查。', // 3203b92b
    'securityPage.f2b.manage': '管理 Fail2ban', // 9850758e
    'securityPage.f2b.openComponents': '打开组件', // 6e8e28b3
    'pnow.database_remote_filter_timer.title': '此服务器在重启后可能停留在未完全启动的状态', // 2a4be35d
    'pnow.database_remote_filter_timer.body': '数据库端口地址过滤的定时器（{domain}）在服务器上被 CelikPanel 之外的操作修改过，并保留了 systemd 的默认顺序，这在云服务器上会造成启动顺序循环：重启后，服务器可能一直处于“正在启动”状态（此时无法运行面板的更新），或者数据库端口在最初30秒内没有地址过滤。由管理员在服务器上该文件的 [Unit] 下添加 DefaultDependencies=no、Conflicts=shutdown.target 和 Before=shutdown.target，使其关闭默认依赖且不含 After= 行（包括其附加配置文件（drop-in）），然后运行 sudo systemctl daemon-reload。CelikPanel 会将该文件保持原样；更改后一分钟内，此行会自动消失。', // 12c0e273
    'pnow.database_remote_filter_timer.action': '打开“安全”', // 55ab2b27
    'pnow.database_remote_filter_timer_uncorrected.title': '此服务器在重启后可能停留在未完全启动的状态', // 2a4be35d
    'pnow.database_remote_filter_timer_uncorrected.body': 'CelikPanel 无法自动更正自己的数据库端口地址过滤定时器文件（{domain}），因此该定时器在云服务器上仍会造成启动顺序循环：重启后，服务器可能一直处于“正在启动”状态（此时无法运行面板的更新），或者数据库端口在最初30秒内没有地址过滤。由管理员在 Agent 日志中查看原因（sudo journalctl -u celikpanel-agent | grep \'database remote access\'），例如磁盘已满，并排除该原因；或在该文件的 [Unit] 下添加 DefaultDependencies=no、Conflicts=shutdown.target 和 Before=shutdown.target，然后运行 sudo systemctl daemon-reload。CelikPanel 每十分钟自动重试一次；文件正确后一分钟内，此行会消失。', // bd3d74f9
    'pnow.database_remote_filter_timer_uncorrected.action': '打开“安全”', // 55ab2b27
    'pnow.database_remote_filter_timer_unreadable.title': '无法读取过滤定时器：此服务器在重启后可能停留在未完全启动的状态', // 277dd0b1
    'pnow.database_remote_filter_timer_unreadable.body': 'Agent 无法读取数据库端口地址过滤的定时器文件或其某个附加配置文件（drop-in）（{domain}），因此尚不清楚它在云服务器上是否会造成启动顺序循环（重启后，服务器可能一直处于“正在启动”状态，此时无法运行面板的更新）。由管理员在 Agent 日志中查看是哪个文件及其原因（sudo journalctl -u celikpanel-agent | grep \'database remote access\'），并使该文件恢复可读取。Agent 每分钟会自动重新读取一次；文件可读取后一分钟内，此行会消失。', // 335e8f1d
    'pnow.database_remote_filter_timer_unreadable.action': '打开“安全”', // 55ab2b27
    'pnow.dbtools_port_panel.title': '数据库工具无法打开：面板自身使用了端口 1924', // 317a5c58
    'pnow.dbtools_port_panel.body': 'phpMyAdmin 和 phpPgAdmin 在端口 1924 上打开，而此面板在该端口保留给这些工具之前就已设置为监听该端口。由管理员更改面板端口（“设置 → 面板 → 面板端口”）；面板在新端口上重启后，这些工具即可打开。网站和数据库不受影响。', // d4c898cb
    'pnow.dbtools_port_panel.action': '打开面板端口设置', // 925fe80d
    'pnow.dbtools_port_site.title': '数据库工具无法打开：网站 {domain} 使用了端口 1924', // 31292fe8
    'pnow.dbtools_port_site.body': 'phpMyAdmin 和 phpPgAdmin 在端口 1924 上打开，而 Node.js 网站 {domain} 正在使用该端口。由管理员重新保存该网站的 Node.js 设置：它会获得一个空闲端口，其程序必须监听该端口。然后在数据库页面点击“重试”；其他内容不会改变。', // 239d2263
    'pnow.dbtools_port_site.action': '打开域名', // 840b4fd9
    'pnow.dbtools_port_other.title': '数据库工具无法打开：另一个程序正在监听端口 1924', // cdf691dd
    'pnow.dbtools_port_other.body': 'phpMyAdmin 和 phpPgAdmin 在端口 1924 上打开，而此服务器上的另一个程序正在监听该端口。由服务器所有者将其停止或改用其他端口（sudo ss -ltnp \'sport = :1924\' 会显示是哪个程序），然后点击“重试”：面板会在自身内部打开该端口，不会更改服务器上的任何内容。', // 6a764d34
    'pnow.dbtools_port_other.action': '重试', // d8b8392e
    'pnow.dbtools_port_unchecked.title': '数据库工具无法打开：面板无法检查哪个网站使用了端口 1924', // 6d784cb2
    'pnow.dbtools_port_unchecked.body': '使用端口 1924 之前，面板会查看是否有 Node.js 网站登记在该端口上；暂时无法读取该信息，因此面板未使用该端口。由管理员点击“重试”：面板会重新查看。', // a70a7c54
    'pnow.dbtools_port_unchecked.action': '重试', // d8b8392e
    'pnow.dbtools_firewall.title': 'CelikPanel 的防火墙尚未放行端口 1924', // 59f3cdb6
    'pnow.dbtools_firewall.body': '数据库工具在端口 1924 上打开，而在 CelikPanel 的防火墙中放行该端口未成功，因此无法从外部访问这些工具。由管理员点击“打开端口”（与安装时进行的防火墙更新相同）；如果再次失败，“防火墙”页面会说明原因。', // 6ea1016f
    'pnow.dbtools_firewall.body_not_opened': '数据库工具在端口 1924 上打开，而 CelikPanel 的防火墙未放行该端口，因此无法从外部访问这些工具。面板没有自动打开它：防火墙中有 CelikPanel 自身规则之外的更改，或者面板曾打开过1924，但之后它被关闭，可能是有意为之。由管理员点击“打开端口”（与安装时进行的防火墙更新相同：将防火墙设置为 CelikPanel 自身的规则，包括1924），或保持关闭。', // 4a2fe278
    'pnow.dbtools_firewall.body_not_recorded': 'CelikPanel 的防火墙未放行端口 1924，因此无法从外部访问数据库工具。面板无法记录它已打开该端口，因此没有自动打开。由管理员点击“打开端口”（会应用 CelikPanel 自身的防火墙规则）。', // 7ba4a8e2
    'pnow.dbtools_firewall.action': '打开端口', // a4dac639
    'pnow.dbtools.firewallOpen': 'CelikPanel 的防火墙仍放行端口 1924，因此可以从互联网访问占用该端口的程序；“关闭端口 1924”会重新应用 CelikPanel 自身的规则，在这些工具无法使用1924期间，该端口不会放行。', // f2c28fb2
    'pnow.dbtools.firewallClose': '关闭端口 1924', // 28770a7b
    'pnow.dbtools.failed': '操作未成功；正在重新读取下方的列表。', // cbe6baa4
    'pnow.dbtools.stillHeld': '端口 1924 仍被占用，因此这些工具尚无法打开。该行说明了首先要做什么。', // b39e065e
    'svcapps.tab': 'AI 与自动化', // ecfb33b2
    'svcapps.title': 'AI 与自动化应用', // 5c61d4e5
    'svcapps.desc': '在此域名上运行 n8n 等应用。它以此网站自己的账户在封闭的沙箱中运行，只在服务器内部监听，并在此域名的地址上通过 HTTPS 打开。', // 76400149
    'svcapps.checking': '正在从服务器读取此域名的应用…', // 2edf4d45
    'svcapps.unknown': '暂时无法读取此域名的应用。未更改任何内容。请重试。', // 14c9ee03
    'svcapps.notGranted': '此订阅不包含 AI 与自动化应用。请联系{grantor}加入；加入后即可安装。', // 56242cc2
    'svcapps.noSite': '此域名在此服务器上没有网站。请先为该域名添加托管；然后应用才能使用它。', // 490330fd
    'svcapps.suspended': '此订阅已暂停，因此无法安装或启动应用。订阅恢复后，应用会恢复。', // 77d0cdcc
    'svcapps.noCertificate': '应用只能通过 HTTPS 打开，而此域名尚无证书。请先在该域名的 SSL 页面获取免费证书，然后再安装。', // 97dc0bcb
    'svcapps.useSubdomain': '提示：请使用单独的子域名（例如 n8n.{domain}），以便您的网站保持不变。', // 723ae1f3
    'svcapps.availabilityUnknown': '服务器目前无法说明哪些应用可以在此处运行。下次检查后，下方的列表可能会改变。', // 5b24e4f5
    'svcapps.version': '版本 {version}', // a1874512
    'svcapps.licence': '许可证：{licence}', // 478e20af
    'svcapps.source': '官方来源', // a0d02d2d
    'svcapps.resources': '最多使用{memory} MB 内存和单个 CPU 的{cpu}%；约{disk} MB 磁盘空间，计入此订阅。', // 437be0ba
    'svcapps.closed.administrator': '此服务器未提供。由管理员决定可以使用哪些应用。', // 8cf6bd05
    'svcapps.closed.reseller': '不在您的服务商的权限中。请联系{grantor}加入。', // 6c62c0f4
    'svcapps.closed.subscription': '不在此订阅的权限中。请联系{grantor}加入。', // f702f85e
    'svcapps.closed.licence': '无法通过代理商使用。此应用的许可证限制将其作为托管服务提供给他人，因此不对代理商及其客户开放。由管理员决定是否改变这一点；在此之前，您无需在此处进行任何操作。', // 21fb4c52
    'svcapps.heldNote': '管理员已对此应用设置安全锁定。在解除锁定之前，无法安装或启动它。', // a786d7ed
    'svcapps.line.or': ' 或 ', // e1a3e78c
    'svcapps.line.need.node': '需要 Node.js {versions}。', // e7e2e7bb
    'svcapps.line.need.node.plain': '需要此服务器上没有的 Node.js 版本。', // 7f479706
    'svcapps.line.need.python': '需要 Python {versions}。', // be7467ed
    'svcapps.line.need.python.plain': '需要此服务器上没有的 Python 版本或模块。', // 69b9fdd2
    'svcapps.line.found.node': '此服务器有 Node.js {versions}。', // 9d93fdf5
    'svcapps.line.found.node.none': '此服务器上尚未安装 Node.js。', // bbc097fe
    'svcapps.line.found.python': '此服务器的操作系统自带 Python {versions}。', // 723d0d0f
    'svcapps.line.found.python.none': '在此服务器上未找到 Python。', // 3af109b0
    'svcapps.line.found.venv': '已有 Python {versions}，但未安装其 venv 模块（操作系统的 python3-venv 软件包）。', // 60ab07fb
    'svcapps.line.next.admin.runtime_missing': '您的下一步：在“组件 → Node.js”下安装 Node.js {version}（在其版本列表中选择 {version}）。安装后，此处的“安装”即可使用。', // 0bd86f24
    'svcapps.line.next.admin.runtime_missing.plain': '您的下一步：在“组件 → Node.js”下安装它所需的 Node.js 版本。安装后，此处的“安装”即可使用。', // c2b468f2
    'svcapps.line.next.account.runtime_missing': '由管理员在此服务器上安装 Node.js {version}；完成后，您即可在此处安装。', // 2a32b75f
    'svcapps.line.next.account.runtime_missing.plain': '由管理员在此服务器上安装它所需的 Node.js 版本；完成后，您即可在此处安装。', // 3e5db9bb
    'svcapps.line.next.admin.venv_missing': '您的下一步：在“组件 → Python”下安装缺少的内容；这会从操作系统添加 python3-venv。安装后，此处的“安装”即可使用。', // 25cf90f6
    'svcapps.line.next.account.venv_missing': '由管理员在此服务器上安装 Python 的 venv 模块；完成后，您即可在此处安装。', // 1a37ba09
    'svcapps.line.next.admin.os_unsupported': '没有可为此安装的内容：操作系统自带的软件包不提供该 Python 版本，而 CelikPanel 不会添加外部软件来源。待 {app} 支持 Python {found} 后即可在此处使用，或在系统自带 Python {versions} 的服务器上使用。在此之前，此服务器上的客户和代理商看不到它，也无法提供它。', // 9259ce71
    'svcapps.line.next.admin.os_unsupported.plain': '没有可为此安装的内容：操作系统自带的软件包不提供它所需的 Python，而 CelikPanel 不会添加外部软件来源。此服务器上的客户和代理商看不到它，也无法提供它。', // 43034cdf
    'svcapps.line.next.account.os_unsupported': '无法在此服务器上安装。', // 5e244f32
    'svcapps.line.action.node': '安装 Node.js {version}', // 7c594297
    'svcapps.line.action.node.plain': '安装 Node.js', // 69a87753
    'svcapps.line.action.python': '安装 Python 的 venv 模块', // ca37d4bb
    'svcapps.unavailable.probe_failed': '暂时无法检查此应用能否在此处运行。请一分钟后重试。', // e2980f64
    'svcapps.unavailable.deferred': '在此版本中不可用。', // d5e56ec9
    'svcapps.deferred.command_agent': '这是一个会在服务器上运行命令并读取不可信文本的 AI 智能体。在共享服务器上，这会给其他客户带来风险，因此此版本不提供。', // d2bd4deb
    'svcapps.deferred.command_agent_installer': '这是一个会在服务器上运行命令的 AI 智能体；其唯一的官方安装程序是需要下载的脚本，而 CelikPanel 不会运行该脚本。此版本不提供。', // 8e1ef196
    'svcapps.deferred.command_agent_postgres': '这是一个在服务器上驱动命令行智能体的 AI 智能体平台，默认无需登录。此版本不提供。', // a8f26c7f
    'svcapps.licence.sustainable_use': 'n8n 的 Sustainable Use License（可持续使用许可证）允许用于您自己的内部业务或个人用途；将 n8n 本身作为付费服务提供给他人则受到限制。在商业提供之前，请查看该许可证。', // cb594496
    'svcapps.licence.resellerClosed': '不通过代理商提供：由于此许可证，CelikPanel 不会将其纳入代理商的权限和套餐，代理商的客户也无法安装。您仍可将其提供给自己的客户。', // bb774af9
    'svcapps.licence.branding': 'Open WebUI 的许可证要求保留其名称和标志（如需移除，用户数须少于50人，或须获得作者许可或企业许可证）。', // 3af1d1a4
    'svcapps.risk.canDo': '它可以做什么', // 55e8e93f
    'svcapps.risk.disabled': 'CelikPanel 停用的功能', // f68da050
    'svcapps.risk.network': '它需要的连接', // 96020aad
    'svcapps.risk.remains': '仍存在的风险', // 57c70dfc
    'svcapps.risk.workflows_outbound': '运行调用互联网上的网站和服务的工作流', // 77d18f09
    'svcapps.risk.stores_credentials': '存储您提供给其工作流的密码和密钥（加密存储在自己的文件夹中）', // 62d0cb83
    'svcapps.risk.webhooks_public': '互联网上任何人都可以调用的 webhook 地址', // 0823794a
    'svcapps.risk.code_node_sandboxed': '在其 Code 节点中运行 JavaScript，使用 n8n 自己的沙箱，不含服务器模块', // 70aced08
    'svcapps.risk.chat_llm': '通过您输入的服务商密钥与 AI 模型聊天', // 6703fdbb
    'svcapps.risk.stores_documents': '将聊天记录和上传的文档存储在自己的文件夹中', // 15dc7143
    'svcapps.risk.web_fetch': '可应您的要求在聊天中读取网页', // 7d8f3c8e
    'svcapps.risk.runs_host_commands': '自行在服务器上运行命令', // 27cdb6e6
    'svcapps.risk.execute_command': 'Execute Command 节点（在服务器上运行 shell 命令）', // 1ce0d9a2
    'svcapps.risk.local_file_trigger': 'Local File Trigger 节点（监视服务器的文件）', // 28f0f724
    'svcapps.risk.community_packages': '在运行期间从 npm 安装社区节点', // 338cc757
    'svcapps.risk.python_code': 'Code 节点中的 Python', // 255d03d1
    'svcapps.risk.env_access': '从工作流中读取自己的设置和密钥', // f858b82c
    'svcapps.risk.file_access_outside': '访问自己数据文件夹之外内容的文件节点', // 4d3cc962
    'svcapps.risk.git_hooks': 'Git 节点中的 Git 钩子', // c9ec16ae
    'svcapps.risk.telemetry': '向厂商发送使用情况报告', // c4cdee20
    'svcapps.risk.code_execution': '聊天中的代码执行', // 4ff6ba82
    'svcapps.risk.code_interpreter': '代码解释器', // 7550106a
    'svcapps.risk.functions_safe_mode': '函数（安全模式）', // ecb88a1d
    'svcapps.risk.signup': '开放注册：最初只有您输入的管理员可以登录', // 3014c8e9
    'svcapps.risk.community_sharing': '与 Open WebUI 社区共享', // 29d4ecee
    'svcapps.risk.ollama': '本地 Ollama 连接', // f260590e
    'svcapps.risk.update_check': '自动更新检查', // 243140d2
    'svcapps.risk.npm_registry_install': 'npm 软件包仓库，安装期间', // 9bafa9c6
    'svcapps.risk.pypi_install': 'PyPI，安装期间', // 063c4e45
    'svcapps.risk.model_download': 'Hugging Face，首次启动时下载小型嵌入模型', // f4e0fcfd
    'svcapps.risk.llm_providers': '您输入了密钥的 AI 服务商', // 922e552b
    'svcapps.risk.any_outbound': '工作流调用的任何地址', // 4939741e
    'svcapps.risk.prompt_injection': 'AI 读取的文本（网页、邮件、文档）可能会试图操控它。请只提供它所需的密钥和数据。', // 03ce5658
    'svcapps.risk.loopback_reachable': '与任何网站的代码一样，它可以访问此服务器的 Web、邮件登录、DNS 和数据库服务、其网站自己的程序、服务器所有者已开放的内容，以及其账户可以打开的本地套接字。在尚未限制网站在此服务器上的访问范围期间（服务器管理员可在“当前问题”中看到），还可以访问在此监听的其他所有内容。', // 9eafd724
    'svcapps.risk.outbound_abuse': '工作流可以向互联网发送大量请求；此类流量由服务器所有者负责。', // a8ddeffc
    'svcapps.risk.admin_can_reenable': '应用自己的管理员（客户）可以在应用内重新启用已停用的功能；这些功能仍然只在沙箱内运行。', // 7882e704
    'svcapps.risk.cross_tenant': '共享服务器上其他客户的安全。', // 73c8b323
    'svcapps.install': '安装', // 569ca49f
    'svcapps.installTitle': '在 {domain} 上安装 {name}', // 920e96c5
    'svcapps.ownerEmail': '应用管理员的邮箱地址', // 5b5876a0
    'svcapps.ownerPassword': '应用管理员的密码', // d507fd5e
    'svcapps.ownerHint': '您用这些信息登录应用。其他任何人都无法抢先占用该应用。CelikPanel 不会存储该密码。', // 2eca54c6
    'svcapps.keysTitle': 'AI 服务商密钥（可选）', // 45cba6ba
    'svcapps.keyHint': '只保存在服务器上该应用自己的设置文件中（仅此网站的账户可以读取）。CelikPanel 不会存储它，也不会再次显示它。您也可以稍后在应用内添加密钥。', // ec7b8874
    'svcapps.confirmReplace': '{domain} 将显示 {name}，而不是其当前网站。网站的文件保留在原处，移除应用后会恢复显示。', // 37899bff
    'svcapps.readRisks': '我已阅读 {name} 可以做什么以及仍存在哪些风险。', // c692b38a
    'svcapps.check.owner': '请输入有效的邮箱地址。', // 58964d2c
    'svcapps.op.running': '服务器正在处理：{step}。您可以离开此页面；无需任何操作。操作会自动继续，此页面会跟踪进度。', // e60820a8
    'svcapps.op.step.prepare': '正在检查已固定的下载文件并准备文件夹', // 9b9e71f4
    'svcapps.op.step.installing': '正在安装（以此网站的账户运行 npm 或 pip；可能需要几分钟）', // 236a6f18
    'svcapps.op.step.activate': '正在写入并启动服务', // ef285536
    'svcapps.op.step.verify': '正在等待应用在服务器内部响应（首次启动可能需要几分钟）', // b3fd44e4
    'svcapps.op.step.publish': '正在通过 HTTPS 将该域名切换到应用', // 6c41858d
    'svcapps.op.step.finalize': '正在移除旧版本的文件', // 2ebde6ad
    'svcapps.op.step.unpublish': '正在恢复该域名的网站', // 78509ef1
    'svcapps.op.step.remove': '正在停止服务并移除其文件', // 8590e582
    'svcapps.op.failed.verified_failure': '{kind}失败。', // fc83e82b
    'svcapps.op.failed.prerequisite': '{kind}正在等待先解决某个问题。', // 9cddcf0c
    'svcapps.op.failed.unknown': '{kind}的结果尚不清楚。', // 085731a8
    'svcapps.op.kind.install': '安装', // 1e142e62
    'svcapps.op.kind.update': '更新', // 2937013f
    'svcapps.op.kind.uninstall': '移除', // e57388d1
    'svcapps.op.retry': '重试', // d8b8392e
    'svcapps.op.serverSaid': '服务器返回：{message}', // 7bf9a094
    'svcapps.op.done.note': '上次操作：{message}', // 45e3c0ae
    'svcapps.reason.install_failed': 'npm 或 pip 因错误停止。请打开下方的安装日志查看原因；排除原因（通常是缺少构建工具或无法访问互联网），然后重试。由谁处理：您；如涉及服务器软件包，则由管理员处理。', // ac38f9bf
    'svcapps.reason.install_lost': '服务器上已没有该安装步骤（服务器可能已重启）。请重试；它会从头开始。', // 3acb03f1
    'svcapps.reason.install_timeout': '安装未在两小时内完成。请查看安装日志，然后重试。', // 6a33e467
    'svcapps.reason.start_failed': '应用在启动过程中停止。请打开其日志查看原因，然后重新启动，或重试安装。', // d8b5b0f5
    'svcapps.reason.start_timeout': '应用未及时响应。它可能仍在启动；请一分钟后重新读取状态，或打开其日志。', // be61f42c
    'svcapps.reason.exposed': '应用在公共地址上监听，而不是只在服务器内部监听，因此 CelikPanel 已将其停止且未开放。由管理员检查该应用的设置文件（docs/AI-APPS.md）。', // ebfa49ef
    'svcapps.reason.port_taken': '另一个程序已在使用该应用的内部端口，因此应用已被停止。由管理员找到该程序；然后请重试。', // 93189025
    'svcapps.reason.interrupted': '准备安装期间，面板重启了。尚未运行任何内容；请重新安装（您需要重新输入密钥）。', // f4b54655
    'svcapps.reason.agent_unreachable': '服务器没有响应，因此结果尚不清楚。重试之前，请重新读取状态。', // 1e19b3e3
    'svcapps.reason.download_failed': '无法下载已固定的文件，或该文件与其指纹不符，因此未使用。请检查服务器的互联网访问，然后重试。', // 0fe914ec
    'svcapps.reason.unit_edited': '该应用的服务文件在服务器上被修改过，因此 CelikPanel 将其保留。由管理员将这些修改移到服务器响应中指出的附加配置文件（drop-in）文件夹（向管理员显示），或移除该文件；然后请重试。', // b25d64d2
    'svcapps.reason.env_edited': '该应用的设置文件在服务器上被修改过，因此 CelikPanel 将其保留，且未保存您的更改。由管理员将服务器上的修改移到服务器响应中指出的附加配置文件（drop-in）文件夹（向管理员显示），或移除该文件；然后请重试。', // c409e2d4
    'svcapps.reason.publish': '应用正在运行，但无法将该域名切换到它。请重试；应用不会被安装两次。', // 630ec72d
    'svcapps.reason.site_account': '该网站自己的系统账户缺失，或与此网站不匹配。由管理员在服务器上检查该网站。', // 6f1cc57c
    'svcapps.reason.build_mismatch': '面板与服务器 Agent 的版本不同。由管理员完成面板更新；然后请重试。', // 102d4d31
    'svcapps.reason.withdrawn': '此应用已从 CelikPanel 的目录中撤回，因此不再安装或更新。已有的安装会继续运行，并可在此处移除。', // 3eba2878
    'svcapps.reason.busy': '此应用的另一次安装仍在服务器上进行中。请等待其完成。', // ea0b3b93
    'svcapps.reason.runtime_missing': '此服务器上未安装此应用所需的 Node.js 版本（上方该应用的那一行指出了版本）。由管理员在“组件 → Node.js”下安装；然后请重试。', // 8387d87b
    'svcapps.reason.venv_missing': '此服务器上未安装 Python 的 venv 模块。由管理员在“组件 → Python”下安装；然后请重试。', // 3acd319c
    'svcapps.reason.os_unsupported': '此应用无法在此服务器的操作系统上运行。', // ed8834d1
    'svcapps.reason.files': '服务已移除，但应用的部分文件无法移除。请重试。', // 4206d7d1
    'svcapps.reason.sandbox_proof': '应用已启动，但无法证实其保护有效（服务器的响应说明了原因，仅向管理员显示），因此已将其停止且未开放。由管理员排除原因（通常是服务文件被修改）；然后请重试。', // 1ca83356
    'svcapps.reason.sandbox_helper': '保护机制的辅助程序无法就位，因此未启动任何内容。由管理员检查 /usr/lib/celikpanel-sandbox；然后请重试。', // 0f4baf4c
    'svcapps.reason.app_folder_not_real': '应用的文件夹是一个链接（或其路径中有链接），而不是此网站的真实文件夹，因此不会启动应用。请用文件管理器或 SFTP 将该链接替换为真实的文件夹，然后重试。', // f2164542
    'svcapps.reason.app_folder_not_owned': '应用的文件夹不属于此网站的账户（或其他账户可以更改其上级文件夹），因此不会启动应用。由管理员更正所有者；然后请重试。', // b9bdcfa3
    'svcapps.reason.app_folder_unreadable': '无法检查应用的文件夹，因此未启动任何内容，结果未知。由管理员在仅向管理员显示的服务器响应中查看原因；然后请重试。', // 5575f7ba
    'svcapps.reason.sandbox_egress': '邮件端口封锁无法就位，因此未启动任何内容。由管理员检查 /usr/lib/celikpanel-sandbox；然后请重试。', // 8e1a3757
    'svcapps.reason.sandbox_render': '无法写入受保护的服务文件，因此未更改任何内容。由管理员检查限制和网站账户。', // 72fb3f8e
    'svcapps.withdrawnInstalled': '{name} 已从 CelikPanel 的目录中撤回。它会在此处继续运行，但 CelikPanel 不再更新它。您可以在下方将其停止、启动或移除。', // 4ee162e7
    'svcapps.needsSandbox': '此应用使用较早版本的保护运行。由管理员应用新的保护；应用会重启一次。', // 6aff6775
    'svcapps.state.running': '运行中', // f4ccae29
    'svcapps.state.stopped': '已停止', // 1a4f630a
    'svcapps.state.unknown': '状态未知', // e412d872
    'svcapps.state.notServing': '运行中，但尚未响应', // 7ca22d32
    'svcapps.memory': '已使用{mb} MB 内存', // 47f191e3
    'svcapps.open': '打开应用', // 688daef4
    'svcapps.start': '启动', // e4bb9f1e
    'svcapps.stop': '停止', // cae7d57b
    'svcapps.restart': '重启', // 6b983a81
    'svcapps.logs': '日志', // 21e49eb2
    'svcapps.installLog': '安装日志', // 4ddf949b
    'svcapps.logsTitle': '日志的最后几行（密钥和密码已隐藏）', // 13c687b6
    'svcapps.logsEmpty': '日志为空。', // 7261125c
    'svcapps.update': '更新到 {version}', // 839c0d0a
    'svcapps.updateNote': '此面板版本中有更新的固定版本。更新时会将其安装在正在运行的版本旁，准备就绪后才会切换。', // f726dedb
    'svcapps.keys': '更改密钥', // 76ae6432
    'svcapps.save': '保存', // 1509f561
    'svcapps.keysSaved': '已保存。应用已重启以读取这些密钥。', // 48877aa5
    'svcapps.keyClear': '移除此密钥', // 5e9ca3f3
    'svcapps.newOwnerPassword': '新的管理员密码', // 90a64e08
    'svcapps.uninstall': '移除应用', // 633d43ca
    'svcapps.uninstallTitle': '从 {domain} 移除 {name}', // fac9bc06
    'svcapps.uninstallKeep': '服务和应用的程序文件会被移除；该域名会重新显示其网站。除非您在下方另行选择，否则应用的数据（工作流、聊天记录、其数据库）会保留在其文件夹中。', // 15c1044f
    'svcapps.removeData': '同时删除应用的数据。此操作无法撤销。', // 6e9b7d79
    'svcapps.confirmDomain': '输入 {domain} 以同时删除数据', // a12939e2
    'svcapps.independent': '此应用不依赖 CelikPanel 也能运行：它是 systemd 服务 {unit}，其文件位于 {folder}。服务器所有者可以用“sudo systemctl stop {unit}”将其停止。', // c8473fc0
    'svcapps.independent.customer': '此应用在服务器上作为独立的服务运行，因此即使 CelikPanel 本身未运行，它也会继续运行。', // 1fdab9bf
    'svcapps.actionDone': '完成。', // ed251864
    'audit.resource.service_app': 'AI 或自动化应用', // 2e0a81ea
    'err.SERVICE_APP': '无法更改该应用。', // 4a2ffd34
    'err.SERVICE_APP.licence_reseller': '未更改任何内容：{app} 的许可证（{licence}）限制将其作为托管服务提供给他人，因此不对代理商及其客户开放。由管理员决定是否改变这一点；在此之前，您无需在此处进行任何操作，其他所有应用和权限照常工作。', // 78107a8b
    'err.SERVICE_APP.held': '未更改任何内容：管理员已对 {app} 设置安全锁定。解除锁定后，可以重新安装或启动。', // 013beba5
    'err.SERVICE_APP.deferred': '未更改任何内容：{app} 在此版本中不可用。', // 6678dc8b
    'err.SERVICE_APP.risk_changed': '未更改任何内容：自打开此页面以来，风险摘要已更改。请重新阅读，然后提供。', // e2928864
    'err.SERVICE_APP.no_site': '未更改任何内容：此域名在此服务器上没有网站。请先为该域名添加托管。', // c3903d42
    'err.SERVICE_APP.suspended': '未更改任何内容：此订阅已暂停。', // 7e8af9cc
    'err.SERVICE_APP.certificate_missing': '未更改任何内容：{domain} 尚无证书，而应用只能通过 HTTPS 打开。请先在 SSL 页面获取免费证书。', // 0d6abdb3
    'err.SERVICE_APP.site_type': '未更改任何内容：此域名已在运行 Node.js 应用或其他应用。请使用单独的域名或子域名。', // 22a444d2
    'err.SERVICE_APP.confirm_replace': '请确认该域名将显示此应用，而不是其当前网站。', // 793efbca
    'err.SERVICE_APP.owner_login': '请输入有效的应用管理员邮箱地址。', // 5db4f5bd
    'err.SERVICE_APP.secret_value': '其中一个密钥不是此应用的设置，或不是单行文本。', // f8ef5831
    'err.SERVICE_APP.already_installed': '未更改任何内容：此域名已有应用。请先将其移除，或使用其他域名或子域名。', // c22987b1
    'err.SERVICE_APP.busy': '未更改任何内容：此应用的另一项操作仍在进行中。它会自动继续；请等待其完成。', // 6b8d3d1e
    'err.SERVICE_APP.not_installed': '此域名未安装任何应用。', // bff7a9a6
    'err.SERVICE_APP.no_update': '此版本中没有此应用更新的固定版本。', // fd135cac
    'err.SERVICE_APP.os_unsupported': '未更改任何内容：{app} 无法在此服务器的操作系统上运行。它需要 {runtime} {needs}，而操作系统自带的软件包不提供该版本。', // d575d386
    'err.SERVICE_APP.runtime_missing': '未更改任何内容：{app} 需要 {runtime} {needs}，但此服务器上未安装。由管理员在“组件 → {runtime}”下安装；然后请重新安装该应用。', // 24c4c4cc
    'err.SERVICE_APP.venv_missing': '未更改任何内容：此服务器上未安装 Python 的 venv 模块。由管理员在“组件 → Python”下安装；然后请重新安装该应用。', // 162d3ad9
    'err.SERVICE_APP.withdrawn': '未更改任何内容：{app} 已从 CelikPanel 的目录中撤回，因此不再提供、安装或更新。已有的安装会继续运行，并可在其域名的“程序”部分移除。', // 8b866a26
    'err.SERVICE_APP.probe_failed': '未更改任何内容：服务器无法说明该应用能否在此处运行。请一分钟后重试。', // 61e0c974
    'err.SERVICE_APP.confirm_data': '如需同时删除应用的数据，请输入域名 {domain}。不输入则保留数据。', // df167bc0
    'err.SERVICE_APP.app_installed': '未更改任何内容：有 AI 或自动化应用正在使用此域名。请先在“程序”部分的“AI 与自动化”下将其移除。', // 9ac52621
    'err.SERVICE_APP.no_port': '未更改任何内容：此服务器上没有可供应用使用的空闲内部端口。由服务器管理员移除未使用的应用；如果有网站的程序占用了不属于它们的端口，可在“当前问题”中看到。', // e236e45f
    'err.SERVICE_APP.limits': '内存必须为256到65536 MB，CPU 为10到1600%，进程为32到8192。', // b2ce9b39
    'err.SERVICE_APP.hold_reason': '请写明锁定该应用的原因（例如 CVE 编号），最多500个字符。', // 3ffb3878
    'err.SERVICE_APP.owner_in_app': '请在应用内更改此应用的管理员密码。', // 3b35b8c6
    'err.SERVICE_APP.logs_unavailable': '暂时无法从服务器读取日志。请重试。', // 7dde05f2
    'err.SERVICE_APP.agent_unreachable': '服务器没有响应，因此结果尚不清楚。重试之前，请重新读取状态。', // 45abd795
    'err.SERVICE_APP.site_features': '未更改任何内容：此网站有受密码保护的文件夹，而应用无法沿用它们。请先移除其保护。', // d0212ec5
    'err.SERVICE_APP.sandbox_refresh_changed': '未更改任何内容：自打开此页面以来，需要新沙箱的应用数量已改变。页面已重新读取；请核对数量后再次点击。', // 81cba474
    'err.SERVICE_APP.sandbox_refresh_running': '未启动新的操作：新沙箱已在应用中。完成后，此页面会自动更新。', // af91e1aa
    'dashboard.audit.action.service_app.offer': '提供了一个 AI 或自动化应用', // aa02bc89
    'dashboard.audit.action.service_app.withdraw': '撤回了一个 AI 或自动化应用', // 18ecefc1
    'dashboard.audit.action.service_app.hold': '对一个 AI 或自动化应用设置了安全锁定', // db3ab6a4
    'dashboard.audit.action.service_app.release': '解除了一个 AI 或自动化应用的安全锁定', // fdea00e8
    'dashboard.audit.action.service_app.install': '开始安装一个 AI 或自动化应用', // a510864f
    'dashboard.audit.action.service_app.update': '开始更新一个 AI 或自动化应用', // df0ebe2f
    'dashboard.audit.action.service_app.start': '启动了一个 AI 或自动化应用', // 0961975b
    'dashboard.audit.action.service_app.stop': '停止了一个 AI 或自动化应用', // 30089189
    'dashboard.audit.action.service_app.restart': '重启了一个 AI 或自动化应用', // 257b0b52
    'dashboard.audit.action.service_app.keys': '更改了一个 AI 或自动化应用的密钥', // 50e8c8ea
    'dashboard.audit.action.service_app.uninstall': '开始移除一个 AI 或自动化应用', // fea56293
    'dashboard.audit.action.service_app.sandbox_refresh': '将新的网站沙箱应用到了 AI 与自动化应用', // d465ea8b
    'svcapps.sandbox.full': '此服务器强制执行完整的网站沙箱（systemd {systemd}）。', // 78aca264
    'svcapps.sandbox.reduced': '此服务器执行的网站沙箱不完整（systemd {systemd}）。缺少：', // 9f9dc0a7
    'svcapps.sandbox.reducedPlain': '此服务器执行的网站沙箱不完整：缺少部分保护。服务器管理员可解决此问题。', // 9d254808
    'svcapps.sandbox.gap.systemd_old': 'systemd 版本低于249：没有端口绑定规则。由管理员改用受支持的系统。', // 8b734c67
    'svcapps.sandbox.gap.systemd_unknown': '无法读取 systemd 版本；级别尚不清楚。', // c16e0448
    'svcapps.sandbox.gap.bpf_missing': '此服务器的 systemd 不支持 BPF，因此有一条规则未执行：使程序只能在自己的内部端口上监听的规则。', // 67032cda
    'svcapps.sandbox.gapMore.bpf_missing': '因此，在此服务器上，当拥有某个端口的服务重启时，网站的程序、计划任务和 PHP 可能会占用该端口；在它们释放端口之前，该服务无法启动。除此处列出的内容外，沙箱均已生效，在公共地址上监听的应用仍会被停止。由谁处理：服务器管理员。CelikPanel 无法启用 BPF；管理员在“商店 → 目录管理”中接受此项缺失后，即可在此处部署上传的程序和 Python 应用。', // 95480698
    'svcapps.sandbox.gap.cgroup_v2_missing': '没有 cgroup v2：绑定规则、对云服务商元数据地址的屏蔽和邮件封锁均无法附加。', // 715245b0
    'svcapps.sandbox.gap.nft_cgroup_missing': 'nftables 无法匹配程序所属的组：没有邮件封锁，因此应用可以通过此服务器发送邮件。', // cb700db5
    'svcapps.sandbox.smtp': '应用无法通过端口 25 向任何地方发送邮件，包括本地邮件服务器。它们可以通过外部邮件服务商的端口 465 或 587 发送；如果此服务器提供自己的邮件服务，则只有使用邮箱的名称和密码才能通过该服务发送。已拒绝{count}次尝试。', // 8899d023
    'svcapps.sandbox.smtpIdle': '邮件封锁会在第一个应用启动时加载。', // 66a8e48a
    'svcapps.sandbox.smtpNotCovered': '不包括的内容：端口 2525 和邮件 API。', // 4ae74145
    'svcapps.sandbox.smtpOwnerFile': '服务器所有者为邮件封锁保留了自己的文件；该文件决定应用可以访问哪些邮件端口。', // 8dac8736
    'svcapps.sandbox.egressKept': 'egress.nft 在服务器上被修改过；CelikPanel 会将其保留，并将自己的文本放在旁边（.celikpanel-pending）。如果您的文件无法加载，应用将不会启动。', // 8f6271d0
    'svcapps.sandbox.edited': '{count}个应用的服务文件在服务器上被修改过；这些文件不会被更改。请将修改内容移到附加配置文件（drop-in）文件夹，然后重新应用。', // bb17aee5
    'svcapps.sandbox.needs': '{count}个应用使用较早的保护运行（{running}个运行中）。应用新沙箱会将每个正在运行的应用重启一次，并证实其保护有效；已停止的应用保持停止。由谁处理：您。', // a350e9fe
    'svcapps.sandbox.apply': '将新沙箱应用到{count}个应用', // bc3e9097
    'svcapps.sandbox.busy': '正在应用新沙箱。无需任何操作；此页面会自动更新。', // 6fd65d79
    'svcapps.sandbox.result': '正在重启：{started}。保持停止：{rewritten}。未处理：{skipped}。', // 77517145
    'svcapps.sandbox.skip.unit_edited': '服务文件已被修改', // 985ae0dc
    'svcapps.sandbox.skip.update_first': '请先更新', // 706588b9
    'svcapps.sandbox.skip.busy': '另一项操作正在进行', // 26a59cb3
    'svcapps.sandbox.skip.agent_unreachable': '服务器没有响应', // c03b25bd
    'svcapps.sandbox.lost': '未收到响应；结果尚不清楚。请再次点击：会返回同一请求的结果，任何内容都不会启动两次。', // a4dd1d05
    'svcapps.sandbox.unknown': '服务器没有响应；沙箱状态尚不清楚。未更改任何内容。', // 1816b3ce
    'svcapps.admin.title': 'AI 与自动化应用', // 5c61d4e5
    'svcapps.admin.desc': '客户可以在自己的网站上作为服务运行的第三方应用。已安装并不等于已提供：在您阅读它可以做什么并将其提供之前，一切均不开放。代理商和套餐只能收窄您所提供的内容。', // 0189b4a6
    'svcapps.admin.offered': '已提供', // 95e7004b
    'svcapps.admin.notOffered': '未提供', // 95a607c4
    'svcapps.admin.offerStale': '此版本更改了该应用的版本或风险摘要。请重新阅读并重新提供；在此之前，任何人都无法安装或更新它。正在运行的内容会继续运行。', // 4b62bfc0
    'svcapps.admin.offer': '提供给客户', // 6cb52d25
    'svcapps.admin.withdraw': '停止提供', // 23de2b31
    'svcapps.admin.withdrawNote': '任何人都不能再安装或更新它；正在运行的应用会继续运行。', // 72f92c55
    'svcapps.admin.hold': '安全锁定', // 3892fd7f
    'svcapps.admin.holdNote': '立即停止此应用的所有安装，并在您解除锁定之前阻止其启动。绝不会移除数据。', // 93a12313
    'svcapps.admin.holdReason': '原因（例如 CVE 编号）', // fb641dd6
    'svcapps.admin.release': '解除锁定', // 7ee8566a
    'svcapps.admin.releaseNote': '任何应用都不会自动启动；由各所有者重新启动自己的应用。', // 9ef025a8
    'svcapps.admin.held': '处于安全锁定中：{reason}', // c95db649
    'svcapps.admin.installs': '已安装{total}个，{running}个运行中', // 2ff4d6db
    'svcapps.admin.limits': '每个安装的限制', // b481b379
    'svcapps.admin.memory': '内存（MB）', // 1099c097
    'svcapps.admin.cpu': 'CPU（单个核心的%）', // 7123e043
    'svcapps.admin.tasks': '进程', // 4a81a7ba
    'svcapps.admin.runtime.panel': '使用面板的 Node.js 运行环境。', // 94f14db8
    'svcapps.admin.runtime.distribution': '使用操作系统自带的运行环境。', // 106cf3bf
    'svcapps.admin.held.stopped': '已停止：{list}', // 38d24730
    'svcapps.admin.held.notStopped': '无法停止：{list}。请在服务器上检查。', // 7c5f023f
    'svcapps.admin.deferredTitle': '此版本不提供', // d2e5085f
    'license.updatePanel': '更新 CelikPanel', // e52b3a4b
    'license.updateHelp': '在激活之前或许可证过期之后，您都可以安装已签名的 CelikPanel 更新。更新不会激活或续期您的许可证；其他管理操作保持锁定。', // b612c86b
    'license.connectionTitle': '无法验证面板连接', // 31078460
    'license.connectionHelp': '无法读取最新的访问状态。这并不表示许可证有问题。请重新检查，或重新加载页面以重新连接。已接受的设置可能仍在服务器上进行；重新连接后会检查其已保存的进度。', // bbba687b
    'license.lockError': '无法验证面板访问权限。请检查您的连接，然后重试。', // 6e40ff63
    'license.lockCheck': '正在检查面板访问…', // ce43fd2c
    'license.tenantHelp': '您的服务器管理员必须激活或续期 CelikPanel 许可证。请联系管理员以恢复面板访问。', // 63861df2
    'license.tenantTitle': '无法访问面板', // 6620c8a9
    'settings.section.license': '许可证', // c011d609
    'settings.section.license.desc': '服务器许可证、激活和每年续期。', // ca78ac49
    'license.inUse': '此许可证已绑定到另一台服务器。请使用此服务器的密钥，或在您的 celikpanel.net 账户中通过“Change server / IP”解除旧的绑定。', // 15ecd476
    'license.unknownKey': '未接受此密钥。请从您的 celikpanel.net 账户复制当前密钥，然后重试。', // 52319f52
    'license.expiredHelp': '此许可证已过期。请在您的 celikpanel.net 账户中续期，然后重试。', // 47380b70
    'license.tryLater': '许可证请求过多。请等待几分钟后重试。', // 30bd720d
    'license.unavailable': '无法连接到许可证服务。请检查服务器的连接，然后重试。', // b37d9510
    'license.actionFailed': '无法验证该许可证。请在您的 celikpanel.net 账户中查看其状态，然后重试。', // 83ce28c2
    'license.setupTitle': '激活此服务器', // 5c165c15
    'license.setupIntro': '您的面板已安装。请将 celikpanel.net 账户中的许可证密钥粘贴到此处。', // 5e15467d
    'license.readyTitle': '您的许可证有效', // 1cf2c3ad
    'license.setupSuccess': '您的服务器已绑定。现在可以准备 DNS 和您需要的服务。', // 89866ebc
    'license.getKey': '获取免费的许可证密钥', // 4f1b3da0
    'license.showKey': '显示密钥', // 9a663fdd
    'license.hideKey': '隐藏密钥', // 0614b215
    'license.keyInvalid': '密钥格式不正确。请使用您的 celikpanel.net 账户中的“Copy key”。', // dc175d1b
    'license.title': 'CelikPanel 许可证', // 7cd0a6fc
    'license.description': '每个许可证用于一台使用中的服务器。一年期限从许可证创建时开始。', // d6159cb0
    'license.loadFailed': '无法读取许可证状态。请重新检查。', // b231f4e3
    'license.state.active': '许可证有效', // 200fa0f1
    'license.state.missing': '为此服务器激活许可证', // bfe32af0
    'license.state.invalid': '无法验证许可证', // 5328b593
    'license.state.expired': '许可证已过期 — 需要续期', // 67c7d72c
    'license.state.verification_unavailable': '无法进行许可证验证 — 请检查网络连接', // 88a81364
    'license.expires': '到期时间', // f6725f3a
    'license.restricted': '使用面板需要有效的许可证。现有的网站、邮件、数据库和计划任务继续运行。', // 5fa571b5
    'license.refresh': '重新检查', // fb7099ad
    'license.manage': '我的 celikpanel.net 账户和许可证', // 567f091b
    'license.key': '许可证密钥', // f73a7956
    'license.keyHelp': '请从您的 celikpanel.net 账户获取密钥。此密钥不是您的面板登录密码。', // 4e020034
    'license.activate': '激活许可证', // 8aec53c8
    'license.noticeUnverified': 'CelikPanel 暂时无法验证许可证。这并不表示您的许可证缺失或已过期，也未更改任何内容。现有的网站、邮件、数据库和计划任务继续运行。您可以在“许可证”中重新检查。', // 895610c3
    'license.noticeOpen': '打开“许可证”', // 7dea7420
    'license.lastCheck': '上次成功的许可证检查：{since}', // f9d38e9d
    'license.offline.title': '目前无法连接到许可证服务', // 4cf8b138
    'license.offline.help': '无需任何操作：面板会依据上次成功的检查继续工作到 {until}，并会自动重新检查。网站、邮件、DNS 和计划任务不受影响。', // 0518327b
    'license.offline.waitTitle': '许可证服务要求此服务器等待', // 7eeb49d0
    'license.offline.waitHelp': '无需任何操作：面板会依据上次成功的检查继续工作到 {until}，并会在稍后自动重新检查。', // 8a51277a
    'license.offline.answerTitle': '许可证服务的响应无法使用', // 0c2d1a97
    'license.offline.answerHelp': '无法验证上次的响应，因此未更改任何内容。目前无需任何操作：面板会依据上次成功的检查继续工作到 {until}，并会自动重新检查。如果此消息持续一天，请联系技术支持。', // dab55dc3
    'license.offline.soonTitle': '需要在 {until} 之前检查许可证', // 019ecf97
    'license.offline.soonHelp': '自 {since} 起，此服务器一直未能连接到许可证服务。请服务器管理员确认此服务器可以打开 https://celikpanel.net（通过端口 443 的外发 HTTPS，DNS 正常工作），然后点击“重新检查”。如果 celikpanel.net 本身无法访问，则无需其他操作：面板会保持开放到 {until}，并在下次检查成功后自动继续。无论哪种情况，网站、邮件和 DNS 都会继续运行。', // 9bca5514
    'license.clock.title': '此服务器的时钟似乎不正确', // 7b9d8788
    'license.clock.help': '许可证服务已响应，但其响应的日期晚于此服务器的时钟，因此无法使用。请服务器管理员启用时间同步（例如：timedatectl set-ntp true），然后点击“重新检查”。在此之前，面板会依据上次成功的检查继续工作到 {until}。', // 3c438dfe
    'license.offlineEnded.title': '许可证检查逾期：管理功能已暂停', // 7750c2e0
    'license.offlineEnded.help': '此服务器已超过7天未能连接到许可证服务（celikpanel.net），因此管理功能已暂停。这并不表示您的许可证已被移除或已过期。网站、邮件、DNS 和计划任务继续运行。请服务器管理员确认此服务器可以打开 https://celikpanel.net（通过端口 443 的外发 HTTPS，DNS 正常工作），然后点击“重新检查”。检查成功后，管理功能会立即开放。', // 639cde2f
    'license.clockBehind.title': '此服务器的时钟不正确：管理功能已暂停', // 62edea8a
    'license.clockBehind.help': '此服务器的时钟早于上次许可证检查的时间，或被向后调整过，因此无法确认许可证。网站、邮件、DNS 和计划任务继续运行。请服务器管理员启用时间同步（例如：timedatectl set-ntp true）或校正时钟，然后点击“重新检查”。', // 336e27b7
    'license.noticeOffline': '无需任何操作：面板会继续工作到 {until}，并会自动重新检查。', // e8a98ee9
    'license.noticeOfflineSoon': '自 {since} 起，此服务器一直未能连接到 celikpanel.net。请打开“许可证”，查看在 {until} 之前该怎么做。', // f42902d5
    'settings.subtitle': '面板的地址、许可证、更新以及服务器设置。', // fe17ee88
    'settings.sections': '设置分区', // e26d51d3
    'settings.section.panel': '面板地址与 HTTPS', // e3349d9f
    'settings.section.panel.desc': '面板域名和 HTTPS 证书。', // e07a89f8
    'settings.section.updates': 'CelikPanel 更新', // bd653f01
    'settings.section.updates.desc': '检查已签名的版本，仅在明确确认后安装。', // f4312711
    'settings.section.updates.available': '有可用更新 · {version}', // 7ab9024c
    'panelUpdate.notice.region': 'CelikPanel 更新', // 5f834f73
    'panelUpdate.notice.dashboard': '有新的 CelikPanel 版本可用：{version}', // b59e6186
    'panelUpdate.notice.review': '查看并更新', // 0b72cbfa
    'panelUpdate.notice.later': '稍后提醒我', // fec8bf60
    'panelUpdate.before.title': '更新之前', // 7124d6ce
    'panelUpdate.before.restart': '面板及其 Agent 会重启一次，约需{seconds}秒。', // a2dadf20
    'panelUpdate.before.services': '更新期间，托管的网站、邮件、DNS 和数据库继续运行。', // cdd3c557
    'panelUpdate.before.backup': '这是测试版：建议在更新之前为重要数据创建最新的备份。', // a9043f35
    'panelUpdate.before.manual': '任何操作都不会自动开始：只有在您点击下方按钮后，更新才会开始。', // 5034a5d0
    'panelUpdate.before.follow': '您可以在此页面上查看每个步骤；重启后，页面会自动重新连接。', // 8023dba2
    'panelUpdate.auto.label': '自动检查更新', // 04fd6c4d
    'panelUpdate.auto.help': '面板每12小时向 celikpanel.net 查询一次是否有更新的已签名版本。不会自动安装任何内容。', // 61afa7f9
    'panelUpdate.auto.unknown': '当前设置尚不清楚。', // 8af54a9b
    'panelUpdate.auto.failed': '无法保存该设置，设置保持不变。请重试。', // dddacea7
    'settings.2fa.title': '两步验证', // b6824cc8
    'settings.2fa.on': '已启用', // 13001175
    'settings.2fa.desc': '使用身份验证器应用（Google Authenticator、Authy、1Password…）为登录添加第二步。', // b9efe984
    'settings.2fa.reauthHint': '更改两步验证之前，请确认您的当前密码。其他已登录的设备将被退出登录。', // da38bcdd
    'settings.2fa.reauthFailed': '无法验证当前密码。', // cda40a11
    'settings.2fa.setup': '设置两步验证', // 6d1e87ee
    'settings.2fa.step1': '请将此密钥添加到您的身份验证器应用。', // b14f76fb
    'settings.2fa.step2': '请输入它显示的6位代码以确认。', // 9e6fc42a
    'settings.2fa.openApp': '在身份验证器应用中打开', // fa57e628
    'settings.2fa.enterCode': '验证码', // 3ee75029
    'settings.2fa.verify': '启用', // 5342e09f
    'settings.2fa.enabled': '两步验证现已启用。', // ded23077
    'settings.2fa.badCode': '该代码无效。', // f61edbd3
    'settings.2fa.disableHint': '请输入您的密码和当前代码以停用两步验证。', // 13cc2586
    'settings.2fa.disable': '停用', // 06f0e210
    'settings.2fa.disabled': '两步验证已停用。', // ad45c261
    'settings.2fa.disableFailed': '密码或代码不正确。', // 92fa2fed
    'settings.2fa.checking': '正在检查此账户是否已启用两步验证…', // ac0af56c
    'settings.2fa.unknown': 'CelikPanel 无法检查此账户是否已启用两步验证，因此既不提供启用，也不提供停用。这并不表示它已停用。未更改任何内容。请重试。', // 4050f453
    'settings.2fa.resultUnknown': '连接在收到响应之前中断，因此尚不清楚是否已更改。CelikPanel 正在重新读取当前状态；不会重复发送任何内容。', // 5c8bddcc
    'users.subtitle': '创建和管理代理商与客户', // 51fa0a0d
    'users.tab.accounts': '账户', // 8a7c8b67
    'users.tab.plans': '客户套餐', // 5e6eb2aa
    'users.add': '添加账户', // ee7ee583
    'users.col.user': '用户', // b512d97e
    'users.col.role': '角色', // 14736a2e
    'users.col.status': '状态', // 920e413c
    'users.col.parent': '所有者', // 4b1b8aa3
    'users.col.usage': '订阅 / 域名', // d26f16f9
    'users.col.rights': '权限', // 2aeb0528
    'users.rights.mixed': '因订阅而异', // 5ae435d9
    'users.role.admin': '管理员', // e7d3e769
    'users.role.reseller': '代理商', // 6171ba98
    'users.role.customer': '客户', // bf376338
    'users.role.additionalOf': '{owner} 的其他用户', // 72bd3b63
    'users.status.active': '有效', // 92340695
    'users.status.suspended': '已禁止登录', // 0192be34
    'users.form.username': '用户名', // e3b89e9d
    'users.form.email': '邮箱', // 969ccbd3
    'users.form.password': '密码', // e7cf3ef4
    'users.form.role': '角色', // 14736a2e
    'users.create': '创建', // 4759498a
    'users.created': '账户已创建。', // 535392a6
    'users.suspend': '禁止登录', // eb44c5cb
    'users.activate': '允许登录', // ae68567a
    'users.delete': '删除', // e2d0a549
    'users.loginAs': '以该用户身份登录', // d5cea4da
    'users.deleteConfirm': '删除 {name}？只有当该账户不再有客户、域名、数据库或其他使用中的资源时才能删除；否则面板会拒绝并说明还剩什么。此操作无法撤销。', // 2186b70e
    'users.suspendConfirm': '禁止 {name} 登录？该用户会立即退出登录，且无法再登录。这不会停用其网站或其他服务；如需停用，请使用“暂停服务”。', // 9bcf4d09
    'users.suspended': '已禁止登录。', // 2903b096
    'users.activated': '已允许登录。', // 75ac85c6
    'users.deleted': '账户已删除。', // d812c355
    'users.empty': '尚无账户', // 84a7e271
    'users.emptyHint': '请在上方创建您的第一个代理商或客户。', // 3de38f0c
    'users.checking': '正在读取账户…', // 77878601
    'users.unknown': '无法从服务器读取账户，因此未显示列表。这并不表示没有账户。未更改任何内容。请重试。', // 779cba73
    'users.plansUnknown': '无法从服务器读取套餐，因此暂时无法在此处创建账户。这并不表示没有套餐。未更改任何内容。请重试。', // 6bd74d23
    'team.title': '团队成员', // 74156382
    'team.subtitle': '只为其他用户授予其所需的访问权限', // 40b022f8
    'team.add': '添加团队成员', // c5c0835f
    'team.retry': '重试', // d8b8392e
    'team.empty': '尚无团队成员', // 27a40d20
    'team.emptyHint': '创建团队成员，并授予其对所选订阅或域名的访问权限。', // 61d9998e
    'team.col.member': '团队成员', // 8062dbb5
    'team.col.status': '状态', // 920e413c
    'team.col.access': '访问权限', // ec5ba0ab
    'team.col.actions': '操作', // ff8059dc
    'team.editorCreate': '新建团队成员', // 3cb13e51
    'team.editorEdit': '编辑 {name}', // 2313fe21
    'team.identity': '账户详情', // 17be95e1
    'team.identityHint': '此人使用自己的用户名和密码登录。', // ab20c0fb
    'team.username': '用户名', // e3b89e9d
    'team.email': '邮箱', // 969ccbd3
    'team.password': '密码', // e7cf3ef4
    'team.newPassword': '新密码', // 3dd9df44
    'team.newPasswordHint': '留空则保留当前密码。', // 2a3a9a1d
    'team.status': '状态', // 920e413c
    'team.status.active': '有效', // 92340695
    'team.status.suspended': '已暂停', // e392a389
    'team.securityNote': '更改密码、状态或访问权限会使该成员退出现有会话。', // d76a83af
    'team.accessTitle': '访问权限', // 49e984ab
    'team.accessHint': '权限会累加。订阅访问权限适用于其所有域名；针对域名的授权可以增加访问权限，“管理”高于“查看”。', // 09e6ec6e
    'team.subscriptionTitle': '订阅访问权限', // ff8e9ffb
    'team.subscriptionHint': '对订阅中当前和以后的所有域名授予所选权限。', // 53abb8fd
    'team.domainTitle': '域名访问权限', // 3f223a98
    'team.domainHint': '为某个特定域名增加访问权限。', // 43fbf099
    'team.noSubscriptions': '没有可授权的订阅。', // dbbd312d
    'team.noDomains': '没有可授权的域名。', // c0108251
    'team.allView': '全部查看', // 23a69d0c
    'team.allManage': '全部管理', // 47cfc043
    'team.clear': '清除', // 83b12c22
    'team.mode.none': '无访问权限', // 9b1f0823
    'team.mode.view': '查看', // dcc839a4
    'team.mode.manage': '管理', // 5a234448
    'team.capability.files': '文件', // abc7e989
    'team.capability.databases': '数据库', // 61d2afe2
    'team.capability.mail': '邮件', // 07ed6ccf
    'team.capability.dns': 'DNS', // 020965a2
    'team.capability.ssl': 'SSL', // 07f9736e
    'team.capability.cron': '计划任务', // 21c4a0a3
    'team.capability.backups': '备份', // 3334fee2
    'team.capability.php': 'PHP', // 0a6a1534
    'team.capability.statistics': '统计', // a656107e
    'team.create': '创建成员', // 701ab9dc
    'team.save': '保存更改', // dd0ae7a5
    'team.cancel': '取消', // 19766ed6
    'team.edit': '编辑', // 464c4ffd
    'team.suspend': '暂停', // 4948e134
    'team.activate': '激活', // 24433c70
    'team.delete': '删除', // e2d0a549
    'team.suspendConfirm': '暂停 {name}？该用户会立即退出登录，且无法再登录。', // a4b0f4f4
    'team.deleteConfirm': '删除 {name}？其账户和权限将被移除。您的订阅、域名和网站不会被删除。', // 2ab665ef
    'team.created': '团队成员已创建。', // 641b25ed
    'team.updated': '团队成员已更新。', // 98e0da09
    'team.suspended': '团队成员已暂停。', // cd1d1eb4
    'team.activated': '团队成员已激活。', // 8f4c809c
    'team.deleted': '团队成员已删除。', // 044bcc07
    'team.noAccess': '未授予访问权限', // a6972918
    'team.accessSummary': '{scopes}个范围内的{grants}项授权', // ec2a12e8
    'team.loadFailed': '无法加载团队成员。', // 3cb7dc5b
    'team.saveFailed': '无法保存团队成员。', // c9ffa8f0
    'team.actionFailed': '团队成员操作失败。', // b29d03bf
    'plans.add': '添加套餐', // 263bea61
    'plans.deleteConfirm': '删除客户套餐“{name}”？', // ac73e215
    'plans.col.name': '套餐', // fa8ed0bd
    'plans.col.domains': '域名', // ced67718
    'plans.col.databases': '数据库', // 61d2afe2
    'plans.col.mail': '邮箱', // b23105d5
    'plans.col.disk': '磁盘空间', // 340e0cf3
    'plans.col.subscribers': '订阅数', // a344c89d
    'plans.form.name': '套餐名称', // c0657726
    'plans.created': '套餐已创建。', // e6874407
    'plans.updated': '套餐已更新。使用此套餐的订阅也已更新。', // e1e49309
    'plans.updatedOver': '套餐已保存，但低于当前用量。未删除任何内容；在用量降到限制以下之前，无法新建所列类型的项目。', // 78c21838
    'plans.belowUsage': '这些限制低于使用此套餐的部分账户的当前用量。未更改任何内容。如果仍然保存，不会删除任何内容；在用量降到限制以下之前，这些账户无法新建所列类型的项目。', // f527b2e7
    'plans.saveAnyway': '仍然保存（不会删除任何内容）', // 1ae5783d
    'plans.deleted': '套餐已删除。', // ffd25c5f
    'plans.edit': '编辑', // 464c4ffd
    'plans.empty': '尚无客户套餐', // 09521bcc
    'plans.emptyHint': '套餐是可重复使用的配额模板，用于开通客户。', // bcea14b0
    'plans.checking': '正在读取套餐…', // 4d4f335e
    'plans.unknown': '无法从服务器读取套餐，因此未显示列表。这并不表示没有套餐。未更改任何内容。请重试。', // 2182d610
    'plans.unlimited': '无限制', // 11dde17d
    'settings.audit.checking': '正在从服务器读取审计日志…', // b9056741
    'settings.audit.unknown': '暂时无法读取审计日志，因此尚不清楚是否有记录。未更改任何内容。请重试；如果一直失败，请检查面板服务是否在运行。', // a63c42c0
    'plans.purpose': '适用于您的客户：套餐决定一个客户账户可以使用的内容，例如多少个域名、多少个邮箱以及多少磁盘空间。', // 7c111a4d
    'plans.hint': '0表示无限制。每月流量只统计网站流量；达到100%时，只有网站会关闭到下月1日。更改套餐会更新使用它的所有账户。', // 9c5fe9db
    'plans.col.owner': '所有者', // 4b1b8aa3
    'plans.ownerGlobal': '所有人（全局）', // 3f168466
    'users.changePlan': '套餐', // fa8ed0bd
    'users.planFor': '{name} 的套餐', // 16de534d
    'users.planNone': '尚无可分配给此账户的套餐。请先在“客户套餐”标签页中创建一个。', // 2f240f46
    'users.planApply': '应用套餐', // 52a9a8b1
    'users.planApplyAnyway': '仍然应用（不会删除任何内容）', // 8de5c877
    'users.planApplied': '套餐已应用。该账户的限制已更新。', // 1b67a6cf
    'users.planAppliedOver': '套餐已应用，但低于当前用量。未删除任何内容；在用量降到限制以下之前，无法新建所列类型的项目。', // 2c560893
    'users.pool': '代理商总配额', // f9fccd29
    'users.poolFor': '{name} 的总配额', // 7090bda2
    'users.poolHint': '此代理商可以为自己和客户的套餐分配的总量。0表示无限制。可以保存低于已分配量的总配额：不会收回任何内容，但在降到总配额以内之前，会拒绝新的分配。', // 005145c9
    'users.poolChecking': '正在读取总配额…', // b533ee5e
    'users.poolUnknown': '无法从服务器读取总配额。未更改任何内容。请重试。', // 2b4d4be9
    'users.poolAllocated': '当前已分配：{customers}个客户、{domains}、{disk}。', // 3c08ee3d
    'users.poolDomains': '{n}个域名', // b9baf88c
    'users.poolDomainsUnlimited': '域名无限制', // 1ec4abb4
    'users.poolDisk': '{n} MB 磁盘空间', // fea0edda
    'users.poolDiskUnlimited': '磁盘空间无限制', // fc20cf7f
    'users.poolRemove': '移除限制', // 8e38cd34
    'users.poolSaved': '总配额已保存。', // d13afab6
    'users.poolSavedOver': '总配额已保存。它低于已分配的量：未收回任何内容，但在降到总配额以内之前，会拒绝新的分配。', // 7384a7c1
    'addons.title': '组件商店', // af19dcb0
    'addons.subtitle': '管理订阅的产品权限。服务器软件在“组件”中安装和管理。', // 28e24b1e
    'addons.noSubs': '没有订阅', // d03bf907
    'addons.noSubsHint': '请先创建客户和套餐。', // b7de2b1b
    'addons.loadingTitle': '正在加载商店', // 1bb9bb3a
    'addons.loadingHint': '正在检查目录、平台支持和订阅权限…', // 7f861288
    'addons.loadFailed': '无法加载商店。', // c746cb10
    'addons.retry': '重试', // d8b8392e
    'addons.refresh': '刷新', // 0e916101
    'addons.uncategorized': '其他', // f97e9da0
    'addons.subscription': '订阅', // 4999c6c6
    'addons.subscriptionContext': '此订阅的权限', // e884648c
    'addons.boundaryHint': '商店只授予产品权限。如需安装或管理服务器软件，请打开“组件”。', // 99a3265d
    'addons.vendor': '厂商：{vendor}', // 28e00461
    'addons.catalogTitle': '目录', // 3877d148
    'addons.resultCount': '显示{shown}个，共{total}个', // f3d25c92
    'addons.search': '搜索', // 49c266ba
    'addons.searchPlaceholder': '搜索产品…', // ce755aca
    'addons.category': '类别', // 292c06f0
    'addons.allCategories': '所有类别', // 9d5097a8
    'addons.category.applications': '应用', // 98e33b0f
    'addons.category.automation': '自动化', // d909750b
    'addons.category.backup': '备份', // 3334fee2
    'addons.category.containers': '容器', // a22daa7f
    'addons.category.development': '开发', // 21b6a798
    'addons.category.dns': 'DNS', // 020965a2
    'addons.category.email': '邮箱', // 969ccbd3
    'addons.category.monitoring': '监控', // 1dc83f60
    'addons.category.network': '网络', // 1744b964
    'addons.category.security': '安全', // 8f6fb4eb
    'addons.status': '状态', // 920e413c
    'addons.allStatuses': '所有状态', // 8ee57323
    'addons.state.available': '可用', // e6744473
    'addons.state.included': '已包含', // ba829a98
    'addons.state.comingSoon': '即将推出', // 4f7d6401
    'addons.state.unsupported': '此处不支持', // 07edbdb7
    'addons.state.notKnownYet': '状态尚不清楚', // 6d0706e5
    'addons.check.running': '正在检查此服务器的组件… 列表会自动更新；您无需任何操作。', // 9fcc8a74
    'addons.check.held': '此服务器上正在进行一项更改；组件检查正在等待其结束。列表会自动更新。', // caee0347
    'addons.check.others': '此服务器的组件状态尚不清楚。CelikPanel 会在服务器管理员打开面板时进行检查；列表会自动更新。', // 7bde2f4b
    'addons.check.failed': '组件检查未能完成。{reason} 由谁处理：您。请重新检查；如果仍然失败，“组件”页面会显示阻碍原因。', // 734f8811
    'addons.check.stillUnknown': '检查已结束，但仍无法读取组件状态。', // 7736d1cd
    'addons.check.noAnswer': '服务器未给出可用的响应。', // 0cbfc487
    'addons.check.retry': '重新检查', // fb7099ad
    'addons.entitlement.owned': '已授予访问权限', // 3a6a2dbe
    'addons.entitlement.expired': '访问权限已过期', // 5b6d8ff7
    'addons.entitlement.suspended': '访问权限已暂停', // 38295d7a
    'addons.empty': '商店尚未发布任何产品', // b1f56ab2
    'addons.emptyHint': '经过验证的目录尚未发布适用于此服务器的产品。', // 53b21231
    'addons.noResults': '没有符合这些筛选条件的产品', // b0605193
    'addons.noResultsHint': '请更改搜索内容、类别或状态筛选条件。', // e1e88984
    'addons.clearFilters': '清除筛选条件', // 7179ea00
    'addons.action.grant': '授予访问权限', // 8693768c
    'addons.action.granting': '正在授予…', // c0668408
    'addons.action.remove': '移除访问权限', // bb349bfe
    'addons.action.removing': '正在移除…', // d4b09919
    'addons.confirmRemove': '从此订阅中移除“{name}”的访问权限？此操作只更改产品权限；不会卸载服务器软件。', // 666c46d3
    'addons.action.openComponents': '在组件中打开', // 8e2311a2
    'addons.action.manageComponents': '在“组件”中管理', // 9aafe438
    'addons.action.openDomainApps': '打开域名', // 2fbe0239
    'addons.action.comingSoon': '即将推出', // 4f7d6401
    'addons.action.unsupported': '此服务器不支持', // 4d754ef0
    'addons.action.included': '包含在订阅中', // 84a28898
    'addons.action.unavailable': '目前不可用', // 3848efcf
    'addons.granted': '附加项已授予。', // 14f792ee
    'addons.revoked': '附加项已收回。', // 5dd76a37
    'addons.admin.viewLabel': '商店管理视图', // 3ab6ee9c
    'addons.admin.storeTab': '订阅商店', // 46e68084
    'addons.admin.catalogTab': '目录管理', // 5ec1dc68
    'addons.admin.loading': '正在加载目录管理…', // 604fb5da
    'addons.admin.loadFailed': '无法加载目录管理。', // 5f7de5c4
    'addons.admin.saveFailed': '无法保存该目录项目。', // 8cb5540b
    'addons.admin.invalidResponse': '服务器返回了无效的目录项目。', // bdf7f781
    'addons.admin.saved': '目录项目已保存。', // 8d76ab07
    'addons.admin.noChanges': '该目录项目已是最新。', // 5cb6f9cc
    'addons.admin.discardConfirm': '放弃未保存的目录更改？', // d35a03b1
    'addons.admin.discard': '放弃更改', // f9bfa3dc
    'addons.admin.sqliteTitle': '单一的面板 SQLite 数据库', // 651db82b
    'addons.admin.sqliteHint': '商店提供项、组件绑定和订阅权限存储在面板数据库中，并通过此类型化的管理界面进行更改。', // a0abdacd
    'addons.admin.releaseSeedHint': '新的可运行产品只能通过已签名的 CelikPanel 版本添加。管理员可以在此处编辑展示信息和组件绑定，或下架可用的提供项；浏览器无法创建或发布可执行的配方。', // 1dbe6bd1
    'addons.admin.boundaryTitle': '权限不等于安装', // dcee5530
    'addons.admin.boundaryHint': '授予商店权限绝不会安装、启动或移除服务器软件。这些操作仍在“组件”中进行。', // 5d4738df
    'addons.admin.offerings': '商店提供项', // 3806b647
    'addons.admin.search': '搜索 ID、名称、厂商或类别…', // 1b81203a
    'addons.admin.searchLabel': '搜索商店提供项', // 6935a9c3
    'addons.admin.activeRights': '{count}项有效权限', // a2de5489
    'addons.admin.editOffering': '提供项的信息与绑定', // 77160082
    'addons.admin.id': '不可更改的 ID', // 9b391fb4
    'addons.admin.kind': '不可更改的类型', // 6f08646d
    'addons.admin.entitlementMode': '权限授予模式', // c1b6e83a
    'addons.admin.managePath': '管理路径', // 22d17413
    'addons.admin.vendor': '厂商', // f8aa82b4
    'addons.admin.publishGuard': '发布不可用的提供项由版本管理，无法在此处进行。', // d8184210
    'addons.admin.stateRetired': '已下架', // a9f71bc2
    'addons.admin.sortOrder': '排序值', // 3c9b3028
    'addons.admin.name': '显示名称', // 2b7f6a84
    'addons.admin.description': '说明', // 526e0087
    'addons.admin.icon': '图标键', // e1eb5eea
    'addons.admin.tags': '标签', // 1331275b
    'addons.admin.tagsHint': '以逗号分隔，最多12个不重复的标签。', // 7ade31a4
    'addons.admin.bindings': '组件绑定', // 857ac453
    'addons.admin.bindingsHint': '绑定使商店了解平台支持情况；它们不会运行生命周期操作。', // 3783b829
    'addons.admin.selectedCount': '已选择{count}个', // 529aacfd
    'addons.admin.lifecycleImpactTitle': '此更改会影响现有权限', // b6622598
    'addons.admin.lifecycleImpact': '{count}项有效的订阅权限可能会变得无法使用。保存需要明确确认，并会记入审计日志。', // 83933efe
    'addons.admin.lifecycleConfirm': '将此提供项设为不可用？在已签名的版本重新发布它之前，将停止新的授权。', // 35c519e7
    'addons.admin.lifecycleConfirmActive': '将此提供项设为不可用？这可能会使{count}项有效的订阅权限失效。您的确认会记入审计日志。', // f14904a7
    'addons.admin.concurrencyHint': '过时的编辑会被拒绝并重新加载；相同的重试不会产生重复的审计记录。', // fd0d30e1
    'addons.admin.save': '保存目录项目', // 029d8f39
    'addons.admin.saving': '正在保存…', // 23e39291
    'addons.admin.empty': '未选择目录提供项', // 8674b831
    'addons.admin.policyTitle': '由版本管理的操作策略', // 7b293cfd
    'addons.admin.policyManagement': '管理', // e5124877
    'addons.admin.releaseManaged': '由版本管理 · 只读', // e6eb1f79
    'addons.admin.policyFormat': '目录格式', // 649a3454
    'addons.admin.policyVerification': '签名验证', // 337c04b8
    'addons.admin.implemented': '已实现', // bf546638
    'addons.admin.policyActivation': '运行环境激活', // e7a77a1e
    'addons.admin.pending': '等待中', // 331551b0
    'addons.admin.policyHint': '安装/启动/停止/移除命令和原始 SQL 绝不会在浏览器中显示或供编辑。已签名的 Manifest V2 验证已存在，但生产运行环境的激活仍在等待中。', // bdd31238
    'addons.admin.policyComponents': '显示{count}个由版本管理的组件', // 49e05fa9
    'addons.admin.component': '组件', // ce54f0e2
    'addons.admin.lifecycle': '声明的生命周期', // dacbfec9
    'addons.admin.source': '策略来源', // 18f31833
    'addons.admin.readOnly': '由版本管理', // ca1cc9f6
    'panelCert.title': '面板证书', // 128b6c6c
    'panelCert.current': '面板的地址是 {domain}。', // 12386ac8
    'panelCert.openCurrent': '打开', // acfe1b40
    'panelCert.change': '更改地址', // 924eb001
    'panelCert.selfSigned': '面板正在使用自签名证书 — 浏览器会显示警告。请在下方为您的面板域名获取真正的证书。', // e5f25813
    'panelCert.real': '面板正在使用受信任的证书（{issuer}）。续期会自动进行。', // 66ce6163
    'panelCert.expires': '有效期至 {date}', // d658db08
    'panelCert.domain': '面板域名', // 621b6287
    'panelCert.issue': '获取证书', // 374d543f
    'panelCert.issuing': '正在获取证书…', // f8d5660e
    'panelCert.issued': '证书已签发。面板正在重启以使用该证书。', // 7c8bee7a
    'panelCert.failed': '无法获取证书', // c0ecba7d
    'panelCert.checking': '正在读取面板使用的证书…', // a66e71a6
    'panelCert.unknown': '无法从服务器读取面板使用的证书，因此未显示其状态，也暂时无法申请新证书。这并不表示证书缺失或无效。未更改任何内容。请重试。', // 61e8f29c
    'panelCert.notReadable': '面板已响应，但在其证书文件夹中未找到可以读取的证书，因此无法说明自己使用的是哪一个。未更改任何内容。', // dd6d31d8
    'panelCert.failedPlain': '未能为 {domain} 签发证书，服务器也未给出原因。面板会继续使用当前证书。请检查上方的三个步骤，然后重新申请证书。', // c97dbed2
    'panelCert.notRecorded': '服务器没有 {domain} 的证书申请记录，因此该申请并未启动，也未更改任何内容。上方的证书状态已重新读取；您可以重新申请证书。', // a03e8a1f
    'panelCert.unconfirmed': 'CelikPanel 无法确认 {domain} 的证书申请结果：此页面未收到有关它的响应。该申请可能仍在运行、已完成或已失败。没有启动其他任何操作；在此申请的结果明确之前，不会提供第二次申请。如果面板已使用新证书重启，它现在会在 {address} 上响应。', // b8688ef1
    'panelCert.checkAgain': '重新检查', // fb7099ad
    'panelCert.openSecure': '打开安全地址', // 9ee02553
    'panelCert.reopen.title': '已为 {domain} 签发证书', // 96c7c3a5
    'panelCert.reopen.body': '面板正在重启以使用新证书。该证书仅对 {domain} 有效，因此此页面将在{seconds}秒后在面板的安全地址 {address} 重新打开。由于这是不同的地址，您可能需要在那里重新登录。', // da14ba72
    'panelCert.reopen.reload': '面板正在重启以使用新证书。此页面将在{seconds}秒后重新加载，以便浏览器使用新证书。', // 30b2c540
    'panelCert.reopen.stay': '留在此处', // ef8d633e
    'panelCert.reopen.stayed': '面板已重启以使用新证书，该证书仅对 {domain} 有效。此页面保持不变；浏览器可能会在此地址上显示证书警告。面板的安全地址是 {address}。', // 08f4b2fe
    'panelCert.hint': '该域名必须已解析到此服务器，且端口 80 必须可以访问。首次使用时会安装 certbot；之后会自动续期。面板会重启几秒钟。', // ec76b756
    'panelUpdate.description': '面板和 Agent 只应用与已确认的操作系统和架构相符的已签名软件包。', // 1c0be148
    'panelUpdate.check': '检查更新', // f26f3275
    'panelUpdate.checking': '正在检查…', // ec963ffc
    'panelUpdate.currentVersion': '当前版本', // a74487de
    'panelUpdate.currentCommit': '当前提交', // b04e8a9c
    'panelUpdate.targetPlatform': '目标平台', // c3fc92b4
    'panelUpdate.sequence': '序号', // 0740f4ba
    'panelUpdate.archiveSize': '软件包大小', // df358ee3
    'panelUpdate.bytes': '{size}字节', // 6a73dcfb
    'panelUpdate.sha256': 'SHA-256', // bbd07c4f
    'panelUpdate.start': '更新到 {version}', // 839c0d0a
    'panelUpdate.ready': '服务器已准备好更新。', // 3586230e
    'panelUpdate.installed': '已安装：', // b92fd7f8
    'panelUpdate.targetCommit': '目标提交', // c0e65dea
    'panelUpdate.technical': '技术详情', // 890ab358
    'panelUpdate.status.justNow': '刚刚', // 7ddb44d8
    'panelUpdate.status.checkingNow': '正在向 celikpanel.net 查询是否有更新的已签名版本…', // b70fda67
    'panelUpdate.status.reading': '正在读取上次更新检查…', // adfcd6f0
    'panelUpdate.status.readFailed': '无法读取上次更新检查的结果。未更改任何内容；您可以立即检查。', // d8b97f29
    'panelUpdate.status.never': '此面板尚未检查过更新。', // 4daf8ef4
    'panelUpdate.status.current': '您使用的是最新版本（{age}自动检查）。', // 9e208215
    'panelUpdate.status.currentManual': '您使用的是最新版本（{age}检查）。', // 697b55d3
    'panelUpdate.status.available': '{version} 可用（{age}发现）。', // bd2ef9f1
    'panelUpdate.status.lastFailed': '上次自动检查：{age} — {reason}。', // 4251a114
    'panelUpdate.status.lastFailedManual': '上次检查：{age} — {reason}。', // 586b018a
    'panelUpdate.status.lastSkipped': '上次自动检查已跳过（{age}）：{reason}。', // b59feda3
    'panelUpdate.status.next': '下次检查将在 {time} 自动进行；您也可以立即检查。', // 7e0b948e
    'panelUpdate.status.off': '自动检查已停用。请点击“检查更新”立即查看。', // fb29372e
    'panelUpdate.status.openChecking': '正在向 celikpanel.net 查询最新版本…', // d7803854
    'panelUpdate.status.openCheckingKnown': '此次检查之前已知：{known}', // 9e61693f
    'panelUpdate.status.openCheckingWait': '更新按钮正在等待此响应，最多约一分钟。任何操作都不会自动开始。', // d3f647d8
    'panelUpdate.status.openSkipped': '打开时未重新检查：{reason}。', // 2c691481
    'panelUpdate.status.openSkippedRecentUpdate': '打开时未重新检查，因为不到一小时前在此服务器上启动过更新。', // b82e53e5
    'panelUpdate.status.openUnknown': '打开时进行的检查未及时响应，因此其结果尚不清楚。', // 8d8a2085
    'panelUpdate.status.openUnread': '无法读取打开时进行的检查：面板返回了错误或无法读取的响应。', // d87dbae6
    'panelUpdate.status.shownFrom': '显示的是上次检查的结果（{age}）；您可以立即检查。', // f5e62125
    'panelUpdate.status.lastChecked': '上次检查：{age}。', // e008b881
    'panelUpdate.stoppedNoticeOpen': '请先关闭有关已停止更新的通知（“关闭通知”）；之后此按钮会启动到 {version} 的更新。任何操作都不会自动开始。', // 2dfcd9a4
    'panelUpdate.stoppedNoticeStart': '之前到 {version} 的更新在更改已安装版本或其数据之前已停止。点击“更新到 {version}”会关闭该通知，重新检查服务器，然后启动更新。任何操作都不会自动开始。', // cd3e7c4f
    'panelUpdate.stoppedNoticeNotClosed': '无法在此浏览器中关闭有关已停止更新的通知，因此未启动任何操作。请用“关闭通知”将其关闭，然后再次点击“更新到 {version}”。', // d3df86ea
    'panelUpdate.starting': '正在启动…', // bbe5fc3b
    'panelUpdate.unsupported': '这一对构建版本不支持已签名的更新渠道。', // 8a9b5232
    'panelUpdate.previousAttempt.title': '此版本已在此服务器上失败过', // 6e469c6a
    'panelUpdate.previousAttempt.rolledBackTitle': '此版本已在此服务器上尝试过并已回滚', // 968d33f2
    'panelUpdate.previousAttempt.recovered': '曾在此处启动 {version}，该次尝试于 {time} 结束。更新未完成，服务器已恢复到 {current}，即它现在运行的版本。', // 652c8974
    'panelUpdate.previousAttempt.noCause': '服务器未记录该次尝试的更具体原因。', // 04366e1b
    'panelUpdate.previousAttempt.again': '再次启动会运行相同的更新。如果原因出在此服务器上并且已排除，结果可能会不同；否则结果预计相同。更正后的版本发布后，会在此处作为更新的版本提供。下方按钮仍会启动 {version}。', // cb213cbb
    'panelUpdate.previousAttempt.failed': '{version} 曾于 {time} 在此服务器上尝试，但未完成；此服务器现在运行 {current}。除非已排除原因，否则再次启动会重复相同的更新。', // cb79a982
    'panelUpdate.previousAttempt.cause': '记录的原因：{cause}。', // 41e729d9
    'panelUpdate.previousAttempt.stoppedTitle': '之前到此版本的更新在更改已安装版本之前已停止', // dfad628b
    'panelUpdate.previousAttempt.stopped': '{version} 曾于 {time} 在此服务器上尝试，并在更改已安装版本或其数据之前停止；此服务器照常运行 {current}。再次启动是安全的；如果为该次尝试记录的原因指出了此服务器上的某种情况，请先解决。', // cafab88b
    'panelUpdate.outcome.preflightStep.compatibility': '原因：无法启动服务器的恢复工具，或无法确认其安装。由服务器管理员根据下方服务器的消息进行检查；更正后，可以安全地再次启动更新。', // 11f64385
    'panelUpdate.outcome.packageManagerBusy': '原因：服务器的软件包管理器正忙，例如正在进行自动安全更新。未更改任何内容。', // 6e0a1117
    'panelUpdate.outcome.preparationUnconfirmedStopped': '到 {target} 的更新在更改已安装版本或停止任何服务之前已停止。服务器照常运行 {previous}。', // 4dce930d
    'panelUpdate.outcome.preparationUnconfirmed': '原因：服务器的恢复工具无法确认自己为新版本所做的准备，因此更新在停止任何服务之前已停止。已安装的版本及其数据未被更改；恢复工具自己为新版本所做的准备可能只完成了一部分。', // 4dd5ff36
    'panelUpdate.outcome.preparationUnconfirmedNext': '由服务器所有者在服务器上运行一次下方的命令，并按其响应操作。任何操作都不会自动开始。', // be3c5a59
    'panelUpdate.outcome.preparationUnconfirmedCommandNote': '此命令只读取，不作任何更改。', // d1aef870
    'panelUpdate.outcome.preparationUnconfirmedAnswers': '如果它显示没有记录恢复工具包的切换、替换工具包已准备好，或切换已确认完成：请再次启动到 {target} 的更新；它会先重复同样的检查。如果它显示替换启动程序已安装或替换工具包已选定：请按其提示运行 sudo /usr/libexec/celikpanel/recovery recover，然后再次启动更新。如果它显示无法确认切换的凭据：请保持恢复文件和此次更新的日志不变，且不要启动更新；需要先解决其响应末尾括号中指出的凭据问题。在此之前，服务器照常运行 {previous}。', // 4a616033
    'panelUpdate.previousAttempt.preparationUnconfirmed': '{version} 曾于 {time} 在此服务器上尝试，并在更改已安装版本或其数据之前停止；此服务器照常运行 {current}。服务器的恢复工具无法确认自己为该版本所做的准备，这些准备可能只完成了一部分。再次启动更新之前，由服务器所有者运行一次下方的命令，并按其响应操作。', // 98ecadfa
    'panelUpdate.outcome.packageManagerBusyNext': '软件包管理器完成后，请再次启动到 {target} 的更新；“设置”中的更新卡片会显示软件包管理器何时空闲。任何操作都不会自动开始。', // 341c6efd
    'panelUpdate.previousAttempt.packageManagerBusy': '{version} 曾于 {time} 在此服务器上尝试。服务器的软件包管理器正忙，例如正在进行自动安全更新。未更改任何内容；此服务器照常运行 {current}。软件包管理器完成后，请再次启动更新。', // 84533206
    'panelUpdate.previousAttempt.packageManagerFree': '软件包管理器已完成。可以再次启动更新。', // 51d86149
    'panelUpdate.previousAttempt.packageManagerStillBusy': '软件包管理器仍然正忙。此卡片会自动重新检查，并显示何时可以启动更新；任何操作都不会自动开始。', // c4e4fe3d
    'panelUpdate.outcome.preflightStep.idle_probe': '原因：面板操作队列的检查未通过。', // dc6cb031
    'panelUpdate.outcome.preflightStep.agent_idle': '原因：Agent 报告有一项操作仍在进行中，或需要先恢复。', // ded72c67
    'panelUpdate.outcome.preflightStep.bind_compatibility': '原因：无法确认受管的 BIND DNS 配置与新版本兼容。', // 6c2614e8
    'panelUpdate.outcome.preflightStep.application_compatibility': '原因：无法确认所记录的邮件和 DNS 状态与新版本兼容。', // 6fd43322
    'panelUpdate.outcome.preflightStep.bootstrap_state': '原因：面板数据库不是此更新所要求的那个确切的先前版本。', // ec9ffac9
    'panelUpdate.outcome.preflightStep.site_layout': '原因：此服务器上有较早版本的文件夹，而此版本只能安装在全新安装的服务器上。在此处再次启动会以同样的方式停止。', // 53b08e69
    'panelUpdate.outcome.preflightStep.agent_processes': '原因：仍有另一个程序在面板的 Agent 下运行。未更改任何内容。请等待几分钟后再次启动更新；如果再次在此处停止，请先重启服务器。', // 7ddd9a93
    'panelUpdate.outcome.preflightClass.concurrent_write': '原因：检查读取面板数据库时，面板正在保存数据，2秒后再次读取时也是如此。服务器没有任何问题。', // d54d2d9a
    'panelUpdate.outcome.preflightClass.operation_active': '原因：面板的另一项操作仍在排队或运行。请等它完成后再重新启动更新。', // c66ec3a7
    'panelUpdate.checkFailed': '无法检查更新。', // 0bb602c9
    'panelUpdate.randomFailed': '无法生成安全的请求标识；未启动更新。', // 5d08fc2f
    'panelUpdate.card.installedVerifying': '已安装，正在确认', // 5cc669ca
    'panelUpdate.card.reading': '正在读取到 {version} 的更新状态…', // 971bcbd8
    'panelUpdate.card.applying': '正在应用到 {version} 的更新。更新完成后，即可再次检查更新。', // 96506eb2
    'panelUpdate.card.verifying': '{version} 已安装，此面板正在运行该版本。更新仍在确认中；完成后即可再次检查更新。您无需任何操作。', // 2ff7b2e5
    'panelUpdate.card.unknown': '暂时无法读取到 {version} 的更新状态，因此尚不清楚更新是否已完成。此页面会自动重新读取。请不要启动另一次更新。', // 5fa9d30a
    'panelUpdate.card.restarting': '作为到 {version} 的更新的一部分，面板正在重启。此页面会自动重新连接；无需点击任何按钮。', // 68cb21ca
    'account.subtitle': '您自己的登录信息：用户名、密码、邮箱地址和两步验证。', // a111e717
    'account.password.title': '密码', // e7cf3ef4
    'account.password.desc': '更改您的登录密码。会先要求输入当前密码。', // 783c4a5d
    'account.email.title': '我的邮箱地址', // cf41d1f0
    'account.email.desc': 'CelikPanel 为您的账户保存的地址。对于管理员，它也是申请面板的 HTTPS 证书时提供给证书颁发机构的联系方式。您使用用户名登录，而不是此地址。', // 95d51a25
    'account.email.checking': '正在读取您的邮箱地址…', // 5f8beb76
    'account.email.unknown': '暂时无法读取您的邮箱地址。这并不表示没有设置。', // b1f70aa8
    'account.email.none': '未设置地址。', // 8a16f77e
    'account.email.change': '更改邮箱地址', // ff2ec261
    'account.email.dialogTitle': '更改您的邮箱地址', // 36c0a5cf
    'account.email.current': '当前地址', // 71a3048b
    'account.email.new': '新的邮箱地址', // bb0d06f5
    'account.email.password': '当前密码', // 72ed2bd7
    'account.email.passwordHint': '需要输入密码，以确保只有您能更改此地址。', // f9e6e944
    'account.email.save': '保存地址', // 0cbb913f
    'account.email.saving': '正在保存您的新地址。无需其他操作；这需要几秒钟。', // 4ed3379b
    'account.email.outcomeUnknown': '尚不清楚您的新地址是否已保存。这并不表示失败。此页面上显示的地址已重新读取；如果仍是旧地址，请重试。', // 4eb75ba2
    'account.email.changed': '您的邮箱地址已更改。', // 75568297
    'dnsPeers.subtitle': '您的每个域名指向哪台服务器，以及从互联网看到的情况。', // a7c80e51
    'setup.mailEnrollment.retry': '重试已查看的交接', // 7a504cc7
    'setup.guide.mailEnrollmentUnrecorded': '已查看的邮件续期请求尚无经确认的受理记录。检查会自动继续。服务器管理员在检查技术详情中所示的进程后，可以在下方重试原先已查看的交接。会保留同一请求和准备工作。', // 3bbae31a
    'setup.kind.mail_enrollment': '准备独立的邮件证书续期', // 48061adf
    'setup.mailEnrollment.continue': '继续已记录的操作', // 556bd61f
    'setup.mailEnrollment.sent': '正在检查同一操作', // 4d4002b9
    'setup.mailEnrollment.checking': '已请求继续。正在检查同一操作；尚未确认是否完成。', // b4c42c5f
    'setup.mailEnrollment.unknown': '无法确认是否已继续。同一操作仍在检查中。如果问题持续存在，请先查看其技术详情，再继续。', // c1db1d9a
    'setup.mailEnrollment.busy': '服务器仍在忙于另一项更改，因此未启动任何操作。该更改完成后，请再次选择同一操作；会保留同一请求。', // 319e76fa
    'setup.guide.mailEnrollmentHostBusy': '此服务器忙于另一项更改超过30分钟，因此未交接邮件续期请求，也未更改任何内容。由您（服务器所有者）完成或停止该更改（如已知，技术详情会指出它），然后在下方选择“重试已查看的交接”。设置会以同一请求继续。', // 0f10895e
    'setup.guide.mailEnrollmentRecorded': '邮件续期的准备工作已记录；其最终结果尚未确认。检查会自动继续。如果进度已停止，服务器管理员可以排除所报告的原因，然后在下方继续这项已记录的操作。', // 72c1445b
    'setup.guide.mailEnrollmentRollback': '邮件续期的准备工作正在恢复到之前的状态。检查会自动继续。如果恢复已停止，服务器管理员可以排除所报告的原因，然后在下方继续同一恢复。', // 994ab037
    'setup.guide.mailEnrollmentUnknown': '尚无法确认邮件续期的结果。针对同一请求的检查会继续。如果问题持续存在，由服务器管理员检查技术详情中所示的进程；请不要启动另一次设置。', // 87305d94
    'setup.guide.mailEnrollmentFailed': '邮件续期的准备工作未完成。在查看新方案之前，由服务器管理员检查技术详情中记录的结果。', // 1ef652c6
    'setup.guide.progressIntro': '在此处跟踪设置步骤及其记录的结果。', // f6c65681
    'setup.guide.buildChangedTitle': '更新后请查看剩余的设置', // 1a6fc572
    'setup.guide.buildChanged': '此方案经查看后，CelikPanel 进行了更新。现有的操作结果和已安装的服务均予保留。在启动剩余步骤之前，请查看修订后的方案。', // 511b4ae9
    'setup.guide.failedTitle': '继续之前需要处理', // c9519476
    'setup.guide.confirmTitle': '正在检查上次操作的结果', // 72e40f63
    'setup.guide.waitTitle': '设置正在等待满足某项要求', // 3944f84d
    'setup.guide.runningTitle': '此步骤会做什么', // 83556f49
    'setup.guide.license': '请打开“许可证”设置，检查 CelikPanel 许可证并按照那里的消息操作。恢复访问后，设置即可继续。此操作等待期间，请不要启动另一次设置。', // 4b1a9c35
    'setup.guide.confirm': '上次操作的结果尚未确认。CelikPanel 正在检查已保存的结果；目前还无法说明该步骤是否已完成。请不要再次启动它。', // 342e66b1
    'setup.guide.failed': '此操作已停止。请阅读下方的错误并解决所报告的要求，然后再查看新方案。已完成的步骤会保留；已停止的操作不会自动重试。', // 20eac292
    'setup.guide.primary': '此服务器是主 DNS 服务器：{local}（{localIP}）。预期的辅助 DNS 服务器是 {peer}（{peerIP}）。', // a1ba3db3
    'setup.guide.secondary': '此服务器是辅助 DNS 服务器：{local}（{localIP}）。预期的主 DNS 服务器是 {peer}（{peerIP}）。', // 4d152c39
    'setup.guide.startSecondary': '当此服务器的 DNS 步骤显示为已完成后，请启动辅助 DNS 服务器的 DNS 设置，并以此服务器作为其主 DNS 服务器。在此之前，请不要将辅助 DNS 服务器指向此服务器。您无需等待此服务器的其余设置完成。', // 42405754
    'setup.guide.startPrimary': '如果主 DNS 服务器尚未配置，请立即启动其 DNS 设置。它必须提供这些区域，并允许此辅助 DNS 服务器传送它们。如果此操作已经停止，请先解决该要求，再查看新方案。', // 0c5e51ed
    'setup.guide.pairUnverified': '这对 DNS 服务器尚未确认。仅凭这一点并不表示配对服务器已离线。', // 457cf7ae
    'setup.guide.pairChecks': '如果两台服务器都已配置，请检查它们的角色、名称和 IP 地址是否匹配，DNS 是否在 TCP/UDP 端口 53 上响应，以及是否允许正确的 DNS 服务器进行区域传送。公共的域名服务器 A/AAAA 记录与已传送区域的版本也必须一致。', // bd2ba8c7
    'setup.guide.nativeDNS': 'DNS 服务使用标准 DNS 协议交换区域。这些传送不需要连接到远程面板。', // 2a34c1e4
    'setup.guide.standalone': '此服务器独自管理该域名的 DNS：两个域名服务器名称 {local} 和 {second} 都指向此服务器（{localIP}）。没有辅助 DNS 服务器，也无需在其他服务器上进行任何操作。', // 6ff60cd3
    'setup.guide.standaloneRegistrar': '由您（服务器所有者）在域名注册商处将 {local} 和 {second} 填写为该域名的域名服务器；在要求填写地址的地方，两者都填写此服务器的地址 {localIP}。允许两个名称使用同一地址。设置会自动重新检查，并在两个名称都能从互联网得到响应后继续。', // 0ebebff8
    'setup.guide.standaloneUnverified': '设置尚未看到此服务器的 DNS 就绪且两个名称都能从互联网得到响应。仅凭这一点并不表示出了故障：在域名注册商处所作的更改可能需要几分钟到几小时才能生效。', // 8eeca5ee
    'setup.guide.standaloneChecks': '如果持续如此，请在此服务器上检查其 DNS 程序是否正在运行并在 TCP/UDP 端口 53 上响应，并在域名注册商处检查两个名称是否都已填写且显示此服务器的地址。', // cb7096ed
    'setup.guide.accessDNSPreparedStandalone': '设置中有 {zone} 的已查看的记录方案。由您（服务器所有者）在域名注册商处检查 {zone} 是否使用域名服务器 {first} 和 {second}，并且在要求填写地址（glue）的地方，两者都填写了此服务器的地址 {ip}；允许两个名称使用同一地址。', // 25208eab
    'setup.guide.infrastructureDNSWaitingStandalone': 'DNS 发布正在等待此服务器的 DNS 程序就绪。程序启动期间无需任何人处理；设置会自动重新检查。如果持续如此，请在此服务器上打开“DNS 与关联服务器”查看原因。', // ddf437e8
    'setup.infrastructure.delegationStandalone': '请在域名注册商处为此区域填写两个域名服务器名称，并在要求填写地址（glue）的地方都填写此服务器的地址；允许两个名称使用同一地址。设置不会更改域名注册商处的设置。', // 06459a4f
    'setup.guide.manualRecords': '对于托管在此处的网站，请自行在主 DNS 服务器上创建或更改其 DNS 记录。辅助 DNS 服务器会收到传送的副本。', // a09143db
    'setup.guide.automaticRecords': '如果您选择了自动管理记录，请在向导询问时授权这一单独的连接。此权限用于管理记录，与 DNS 传送无关。', // 6d39e878
    'setup.guide.publisher': '请在下方授权已查看的主 DNS 服务器连接，以便此服务器可以向其发送 DNS 记录更改。此步骤用于自动管理记录，而不是用于标准的 DNS 传送。', // 97df9305
    'setup.guide.existingDNS': '此方案使用现有的 DNS 连接。如果该步骤无法完成，请检查已批准的连接是否可用以及是否已授权。现有的 DNS 管理归属保持不变。', // 25ffdecf
    'setup.guide.certificateDNS': '证书使用 {domain}。请在您的 DNS 服务商处将此名称指向此服务器的公网 IP 地址，并等待公共记录可以解析。', // e56670fb
    'setup.guide.certificateChecks': '如果证书或续期出现问题，请检查相关名称的 A/AAAA 记录、端口 80 上用于 HTTP 验证的访问，以及所报告的证书或续期错误。仅提出证书申请并不能证明安全访问已就绪。', // 04618f49
    'setup.guide.component': '当前组件显示在下方。如果准备工作停止，所报告的错误决定下一步操作。选择组件并不能代替所需的凭据或许可证；如果报告了经确认的请求，请按其操作。', // 36f993f2
    'setup.guide.installFailed.preflight': '未安装 {component}：CelikPanel 在安装前进行的检查未通过。', // 5943ada7
    'setup.guide.installFailed.package_install': '服务器的软件包管理器无法安装 {component}。', // f1f94d26
    'setup.guide.installFailed.configure': '已安装 {component}，但 CelikPanel 无法配置它。', // 0aca3f02
    'setup.guide.installFailed.unit_start': '已安装并配置 {component}，但其服务未启动。', // 911d3385
    'setup.guide.installFailed.verify': '已安装 {component}，但最终检查未发现它在运行。', // e12b708c
    'setup.guide.installFailedDetail': '服务器报告：{detail}', // a0abc75e
    'setup.guide.installFailedAction.package': '由服务器管理员在此服务器上解决软件包管理器指出的问题：例如无法访问软件包镜像、磁盘空间不足，或存在冲突或被保留的软件包。', // b20d13b9
    'setup.guide.installFailedAction.service': '由服务器管理员在此服务器上查看此服务的状态和日志（sudo systemctl status 和 sudo journalctl -u，后接服务名称），并解决其中报告的问题。', // 7ad5f946
    'setup.guide.installFailedAction.other': '由服务器管理员在此服务器上检查上述原因并予以解决。', // d0ffedcc
    'setup.guide.installFailedResume': '然后选择“查看修订后的方案”并重新启动设置。已完成的步骤和已安装的组件会保留；设置不会自动重试。', // 2c3a30bf
    'setup.guide.installFailedWithoutMail': '如需在没有邮件的情况下继续，请选择“查看修订后的方案”，并将用途选为“网站托管”。排除原因后可以添加邮件。', // f313d881
    'setup.guide.resultUnknown': 'CelikPanel 无法确认此步骤的结果，因此设置在此处停止，而不是进行猜测。无需为此在服务器上检查或修复任何内容。', // 489b5c96
    'setup.guide.resultUnknownNext': '您需要做的：选择“查看修订后的方案”并重新启动设置。设置会保留已完成的内容，并再次执行此步骤。', // 2dd9d40b
    'setup.guide.resultUnknownAgain': '如果设置第二次在同一步骤停止，请将技术详情下的那一行提供给服务器管理员或技术支持。', // 6039e51f
    'setup.failure.install': '有一个设置组件无法安装和确认。', // f0c5ccf5
    'setup.guide.firewall': '已查看的防火墙规则必须保持 SSH 和面板访问可用。如果确认失败，请先检查所报告的访问或防火墙要求，再应用其他方案。', // 7496f921
    'setup.guide.verification': '请解决下方的检查项，然后使用“重新检查要求”。结果尚不清楚表示检查未能完成；这并不证明某个服务缺失或已停止。', // 7454a9bc
    'setup.guide.mailIdentity': '请检查邮件服务名称的正向 DNS，并请服务器提供商设置匹配的反向 DNS（PTR）。面板地址和系统主机名无需变成邮件地址。', // cced5025
    'setup.guide.mailDelivery': '请检查所报告的邮件投递结果，以及服务器提供商是否允许通过端口 25 的外发 SMTP。如果提供商阻止该连接，请与其联系。', // db26565c
    'setup.guide.externalChecks': '请在管理这些记录的 DNS 服务商或主 DNS 服务器上检查记录。此选择不需要安装本地 DNS 服务器，也不需要授权远程面板。', // 8882ff9f
    'setup.guide.checkUnknown': '请根据所报告的检查和技术详情确定未满足的要求。请不要仅因无法确认某个服务的状态就重新安装它。', // f26d004a
    'setup.guide.unknown': '此步骤尚未确认更具体的要求。请查看下方的当前状态和所报告的错误；仅靠等待可能无法解决缺失的要求。', // 352a270c
    'setup.guide.queued': '设置已从此处显示的步骤开始。面板稍后就会启动它，此页面会自动更新；您无需任何操作。', // a3ff6235
    'setup.guide.monitoring': '这项进行中的操作会自动重新检查。您可以关闭此页面，之后再返回此操作。失败的操作需要执行所示的恢复操作；刷新页面不会重新启动它。', // 161a56d7
    'setup.guide.more': '检查项以及如何继续', // f45ea608
    'accessHold.licenseTitle': '暂时无法确认面板访问权限', // 3da07e50
    'accessHold.licenseHelp': 'CelikPanel 刚才无法读取此服务器的许可证结果。这并不表示您的许可证缺失或已过期。', // ca4b7c9f
    'accessHold.availabilityTitle': '面板暂时没有响应', // ef332584
    'accessHold.availabilityHelp': 'CelikPanel 无法确认面板已就绪。它可能正在重启。', // 1b728b7f
    'accessHold.authTitle': '暂时无法确认您的会话', // 4110126f
    'accessHold.authHelp': 'CelikPanel 刚才无法读取您的会话。这并不表示您已退出登录。', // c515f7bc
    'accessHold.waitingHelp': '面板尚未响应。响应后，此页面会立即从原处继续。', // 91f7b668
    'accessHold.resume': '您暂时无需任何操作。CelikPanel 会自动重新检查。访问权限确认后，此页面会从原处继续，并保留您输入的内容。在此之前，无法更改此页面上的任何内容。', // 43281a36
    'accessHold.prolonged': '这已超过半分钟。您可以继续等待，自动检查会继续进行；也可以重新加载 CelikPanel。重新加载会丢弃您在此页面上输入但未保存的所有内容。', // 4067f9c9
    'accessHold.sessionEnded': '您的会话已结束。请登录以返回之前的页面。您在那里输入但未保存的内容没有保留。', // 88851f7d
    'accessHold.signinDuplicate': '由于您的浏览器将面板的登录 cookie 发送了两次，您已退出登录；为保护您的账户，面板两个都没有使用。请重新登录以继续。同一域名下的另一个网站为整个域名设置的、与面板同名的 cookie 会留在浏览器中：您登录后面板会忽略它，但您退出登录后，此提示可能会再次出现。请告知服务器管理员，并只通过面板自己的地址打开面板。', // 7f7e2f95
    'accessHold.signinBeforeUpdate': '面板已更新，而此次登录是在更新之前进行的。请重新登录以继续；服务器上未更改任何内容。', // faf0e695
    'accessHold.signinNotKept': '您的登录已被接受，但您的浏览器没有保留它，因此面板看不到它。这通常表示面板前面的某些内容（例如代理）更改了面板的 cookie。请通过面板自己的 HTTPS 地址打开面板并重新登录。如果您通过代理访问，该代理必须原样传递面板的 cookie。', // 53da86e9
    'accessHold.signinLogInAsEnded': '您通过“以该用户身份登录”登录的账户已无法再以这种方式使用，因此您已从该账户和您自己的账户退出登录。请使用您自己的账户重新登录；服务器上未更改任何内容。', // 5feccae1
    'accessHold.signinProofMissing': '此浏览器中没有此次登录的面板登录密钥：其网站数据已被清除，面板在另一个地址或端口上打开，或者登录是由较早版本面板的页面进行的。请重新登录；服务器上未更改任何内容。', // 8e0dca31
    'accessHold.signinProofMismatch': '此浏览器发送的登录 cookie 不属于此页面的登录，因此未使用它，也未更改任何内容。请重新登录。如果一直如此，说明 {host} 上的另一个网站或服务正在替换面板的 cookie：由服务器管理员检查该主机名上运行着什么。', // 1398b554
    'accessHold.signinProofNotKept': '此浏览器不允许面板保存其登录密钥，因此在关闭此标签页后、重新加载页面后以及在每个新标签页中，您都需要重新登录。', // 69f0521b
    'accessHold.signinProofNotDelivered': '此浏览器与面板之间的某个环节移除了面板的登录密钥，因此无法从此处使用面板：面板要求每个请求都带有该密钥。此浏览器已退出登录；服务器上未更改任何内容。由负责此浏览器与面板之间环节（服务器前面的代理或安全程序，或者您自己的网络或电脑上的此类程序）的人员允许标头 X-CelikPanel-Session-Proof 双向通过，或者直接打开面板而不经过它。然后请重新登录；登录成功后，此提示会自动消失。', // eccfb0e4
    'accessHold.signinProofTwoFactorOn': '发生这种情况时，正在启用两步验证，并且该更改已应用：两步验证现已启用，您刚刚设置的身份验证器条目会在下次登录时提供代码。无法显示其恢复代码；登录后，请在“我的账户”的“恢复代码”下用“生成新代码”创建新的恢复代码。', // 7250f568
    'accessHold.updateReload': '无法加载 CelikPanel 的某个部分，很可能是因为此标签页打开期间 CelikPanel 进行了更新。此页面稍后会重新加载，以载入当前版本。您在此页面上输入但未保存的所有内容都会丢失。', // 0b58fb42
    'accessHold.updateReloadTitle': '此页面即将重新加载', // 9bb8cfaa
    'accessHold.updateTitle': '面板没有响应；可能是更新正在将其重启', // 388722f6
    'accessHold.updateHelp': '从此浏览器启动了一次更新，但此处尚未看到其结束。应用更新期间面板会重启，因此可能会短时间没有响应。在面板响应之前，尚不清楚许可证是否有效；对此尚未作出任何判定。', // c7dff758
    'start.updates.action': '检查更新', // f26f3275
    'start.account.action': '保护您的账户', // 17068093
    'start.reseller.title': '准备您的客户账户', // ab8b98c1
    'start.reseller.hint': '在分配给您的资源范围内管理客户，然后管理他们的托管域名。DNS 和服务器服务由您的服务器管理员准备。', // 36d6230c
    'start.reseller.action': '管理客户', // 487c7837
    'start.customer.title': '让您的网站上线', // f4704e4d
    'start.customer.hint': '从您的域名开始。其工具会引导您完成 DNS 连接、网站文件、HTTPS 和备份。如果所需的服务不可用，请联系您的服务商。', // 6554169e
    'start.customer.sequence': '网站发布步骤', // 0a27d07f
    'start.customer.dns': '添加或打开您的域名，并按照其连接说明在您的 DNS 服务商处操作。', // 61bb8c18
    'start.customer.publish': '上传网站文件，根据需要配置数据库，然后在域名设置中启用 HTTPS。', // 8a73a747
    'start.customer.backup': '在发布正式内容之前，请在该域名的高级工具中安排备份，并检查能否还原。', // a80e34f9
    'start.additional.hint': '打开分配给您的域名，使用您的账户所有者授予的工具。', // 66632dc5
    'start.additional.empty': '请您的账户所有者为您分配域名以及您需要的权限。', // 2bbccd7a
    'start.panel.dns': '选择一个面板地址，例如 panel.example.com。在其当前的 DNS 服务商处，将 A 记录指向此服务器的公网 IPv4 地址。只有在 IPv6 可用时才使用 AAAA 记录。', // 88a72293
    'start.panel.check': '请等待该地址解析到此服务器，并且可以从外部访问端口 80 以进行证书验证。此面板证书不需要本地 DNS 程序。', // c69c10aa
    'start.panel.issue': '在下方输入该地址并申请证书。这会保护面板；网站证书在各个域名中单独管理。', // 03a8daf7
    'setup.choiceTitle': '您想如何准备此服务器？', // 08b331b5
    'setup.choiceIntro': '使用向导选择用途，并一并查看所需的服务、DNS 和安全访问。您也可以从面板自行配置它们。', // cf2860b2
    'setup.choiceLegacy': '此服务器是从较早版本升级而来。请选择是否使用设置向导；此选择不会更改其现有配置。', // 003c44e4
    'setup.useWizard': '使用向导设置', // 7d612db1
    'setup.manual': '自行配置', // 4914ac98
    'setup.manualHelp': '您的选择会为此服务器保存，因此不会再次显示此提示。您可以在“服务器 → 服务器设置”中重新打开向导。安全和服务要求仍然适用。', // 540bf709
    'setup.choiceFailed': '无法确认您的选择。请重新加载当前状态并重试；必须先完成或解决进行中的设置。', // e9bd074c
    'setup.settingsTitle': '服务器设置', // 69cac9ff
    'setup.pageSubtitle': '此服务器为何种用途而准备、设置向导，以及为服务器添加更多用途。', // b7dbfbd5
    'setup.dashboardOpenPage': '打开服务器设置', // e12c8aa4
    'setup.manualSelected': '您已选择自行配置此服务器。设置向导不会自动打开。', // d7a55327
    'setup.openWizard': '打开设置向导', // 0879a9e4
    'setup.title': '设置您的服务器', // 8e991076
    'setup.intro': '回答几个问题，然后查看摘要。在您确认之前，服务器上不会有任何更改。', // 7efe1550
    'setup.loading': '正在检查服务器设置…', // 87236e30
    'setup.loadFailedTitle': '无法检查服务器设置', // b5c89ae0
    'setup.loadFailed': '请重新连接并重试。未启动任何安装。下方的访问和恢复设置仍然可用。', // 69f43773
    'setup.recovery': '访问与恢复', // d975e6ab
    'setup.recoveryAccess': '面板地址与 HTTPS', // e3349d9f
    'setup.recoveryDNS': 'DNS 与关联服务器', // c4fc6cd6
    'setup.dashboardTitle': '按用途准备此服务器', // a52abbc9
    'setup.dashboardLegacy': '查看现有配置并选择设置方案。在您启动已查看的方案之前，不会有任何更改。', // ccc90ad7
    'setup.dashboardResume': '您的设置已保存。请从上次离开的地方继续。', // 9d4be2fc
    'setup.dashboardReady': '服务器用途', // c7d788c7
    'setup.dashboardAction': '查看服务器设置', // 9e07f2cb
    'setup.resume': '继续设置', // c5702c19
    'setup.steps': '设置步骤', // 1eba9022
    'setup.step.purpose': '用途', // d4e8830a
    'setup.step.access': '访问与 DNS', // 0a757f56
    'setup.step.review': '摘要', // 8e76a94a
    'setup.step.progress': '安装', // 569ca49f
    'setup.purpose.custom': '自定义设置', // e15bc5fd
    'setup.purpose.custom.help': '选择您需要的组件。CelikPanel 会添加其依赖项并检查整个方案。', // 29e05f82
    'setup.step.components': '组件', // a150ce22
    'setup.nextComponents': '管理组件', // 2a499940
    'setup.components.customize': '自定义组件', // 0e6f295e
    'setup.components.localDNSRequired': '未选择任何托管组件。如需准备仅用于 DNS 的服务器，请选择“在此服务器上管理 DNS”。您也可以返回并选择组件。', // 20afd9f0
    'setup.components.title': '选择您的组件', // 4f4a4407
    'setup.components.help': '已根据您的角色预先选择。依赖项会自动添加；有冲突的选项会被阻止并说明原因。', // 3144ad5c
    'setup.components.preserve': '现有的组件和数据会保留。取消选择不会卸载任何内容。', // 177efe11
    'setup.components.inventoryUnknown': '无法确认已安装的组件。请先刷新组件列表，再继续。', // 6338e152
    'setup.components.savedUnavailable': '此设置向导不再提供部分已保存的选项。请将其从此方案中移除以继续。', // f89b19f4
    'setup.components.removeUnavailable': '移除不可用的选项', // 80d4d4e6
    'setup.components.loading': '正在检查受支持和已安装的组件…', // 405f8c52
    'setup.components.loadFailed': '无法加载组件列表。请重试以自定义此方案。', // 6409670e
    'setup.components.chooseRequired': '请至少选择一个组件，或选择使用本地 DNS 的“自定义设置”来准备 DNS 服务器。', // bea9415e
    'setup.components.installed': '已安装', // f8b32f4e
    'setup.components.requiredBy': '{names} 需要此组件', // 1534388c
    'setup.components.unavailable': '无法在此服务器上通过设置进行安装。', // b91d20f8
    'setup.components.conflicts': '与 {names} 冲突。请先取消该选择。', // deb04856
    'setup.components.together': '这些服务作为一套受支持的邮件设置一并准备。', // 8d893f50
    'setup.components.includes': '包括所需的组件：{names}。', // 2171aa5e
    'setup.components.keep': '保留现有安装', // 53d911aa
    'setup.components.optional': '可选组件', // f603f541
    'setup.components.reviewTitle': '此方案中的组件', // a06d6d65
    'setup.packageUpdates.title': '同时更新的发行版软件包', // 1277d0f5
    'setup.packageUpdates.help': '安装这些组件时，还会从您的发行版获取已安装软件包的以下更新，且不会超出其当前版本。启动设置即表示确认这些更新；不会在未询问的情况下更新其他任何内容。', // b3fcc58c
    'setup.packageUpdates.unknown': 'CelikPanel 尚无法读取这些组件还会更新哪些已安装的发行版软件包（软件包管理器可能正忙），因此无法依据此次查看启动设置。无需任何人进行修复：请稍等片刻，然后刷新方案；这会重新读取列表，而不会更改服务器。然后确认并启动设置。', // c024f617
    'setup.packageUpdates.changedBeforeStart': '您查看方案后，此设置还会带来的发行版更新发生了变化，因此设置未启动。由您（服务器所有者）重新阅读下方的方案，然后确认并启动设置。', // 5a5789a5
    'setup.hostStarting.start': '此服务器仍在启动（systemd 尚未报告其就绪），因此设置未启动，也未更改任何内容。无需任何人处理：请稍等片刻，待服务器启动完成后再启动设置。', // 56262017
    'setup.hostUnidentified': '无法制定方案：CelikPanel 无法识别此服务器，因为其检查拒绝了某个系统工具或文件。原因：{cause}。未更改任何内容。由您（服务器所有者）在服务器本身更正此问题，然后重新查看方案。', // a46b0ac5
    'setup.agentUnreachable.start': 'CelikPanel 无法连接到此服务器上的 Agent，因此设置未启动，也未更改任何内容。由您（服务器所有者）检查 Agent 是否正在运行（sudo systemctl status celikpanel-agent；如果已停止，则运行 sudo systemctl start celikpanel-agent）；然后启动设置。', // 46835b5f
    'setup.hostBusy.start': '此服务器上正在进行另一项更改（例如正在从“组件”安装某个组件），因此设置未启动，也未更改任何内容。无需任何人进行修复：请等待其完成（其进度显示在它自己的页面上），然后启动设置。', // 093bcd3e
    'setup.packageUpdates.refresh': '刷新方案', // aaa2a9da
    'setup.packageUpdates.waitReview': '查看更新', // a0c45b3e
    'setup.packageUpdates.waitHelp': '安装此组件及其后的组件时，还会从您的发行版获取已安装软件包的以下更新，且不会超出其当前版本。确认后，设置会从此步骤继续；已完成的内容不会重复执行。', // ded2e9d7
    'setup.packageUpdates.waitNone': '软件包管理器现在没有列出其他更新。请确认，以便设置从此步骤继续。', // 9b2ce22f
    'setup.packageUpdates.waitConfirmLabel': '我已查看这些发行版更新，并确认将其用于此次设置。', // 23d15027
    'setup.packageUpdates.waitConfirm': '确认并继续', // bae9a133
    'setup.packageUpdates.waitUnread': 'CelikPanel 尚无法读取这些更新（软件包管理器可能正忙）。无需任何人进行修复：请稍等片刻，然后重新查看；设置也会自动重新询问。', // 5eb2a5b3
    'setup.packageUpdates.waitChanged': '您查看更新后，它们再次发生了变化，因此未确认任何内容。请重新查看更新并确认新的列表。', // c0c1a644
    'setup.packageUpdates.waitFailed': '暂时无法读取或确认这些更新。请重新读取设置状态；未安装任何内容。', // 79db5572
    'setup.components.dependency': '所需的依赖项', // 9bad7106
    'setup.components.toInstall': '准备组件', // 3677869d
    'setup.components.category.web': 'Web 与应用', // 75f61342
    'setup.components.category.database': '数据库与工具', // 2602cddf
    'setup.components.category.email': '邮箱', // 969ccbd3
    'setup.components.category.cache': '缓存', // a76ce82a
    'setup.components.category.security': '安全', // 8f6fb4eb
    'setup.components.category.other': '其他组件', // 61c2d910
    'setup.purposeTitle': '您将把此服务器用于什么？', // 8bb3571a
    'setup.purpose.web': '网站托管', // c1e27c03
    'setup.purpose.web.help': '使用 PHP 和 MariaDB 托管网站。不包括邮件服务。', // ec2eb118
    'setup.purpose.web_mail': '网站与邮件托管', // 9517db2d
    'setup.purpose.web_mail.help': '托管网站、邮箱和网页邮箱，并提供邮件防护。', // 0a4c29a9
    'setup.purpose.application': '应用服务器', // e75487f4
    'setup.purpose.application.help': '准备 Node.js 运行环境、Web 访问以及您的应用所需的数据库。', // b096ef56
    'setup.purpose.dns': 'DNS 服务器', // 95c16f9b
    'setup.purpose.dns.help': '管理权威 DNS，或提供经确认的辅助副本。', // ba99338f
    'setup.accessTitle': '设置面板地址和 DNS 方式', // 586c2115
    'setup.panelDomain': '面板地址', // 3493c591
    'setup.dnsMappingMismatch': '配对服务器已保存的域名服务器名称与为其显示的名称不同。请先检查这些名称，再继续。', // 96a49505
    'setup.pdnsPrimaryPaused': 'PowerDNS 尚不能作为一对 DNS 服务器中的主 DNS 服务器。请保持 DNS 运行；并选择 BIND 作为主 DNS 服务器。待提供支持后，请查看新方案。', // b39f8c4f
    'setup.savedPeerName': '配对服务器已保存的域名服务器名称', // 2ec35916
    'setup.useDisplayedPeer': '使用为配对服务器显示的名称', // 7d70745c
    'setup.dns.local.shortTitle': '此服务器', // 524e9b69
    'setup.dns.external.shortTitle': '外部 DNS 服务商', // b38c4f80
    'setup.dns.existing.shortTitle': '现有的 CelikPanel DNS', // bd1aa720
    'setup.dns.local.shortHelp': '将此服务器与另一台 DNS 服务器一起使用。', // a99dc59d
    'setup.dns.external.shortHelp': '将 DNS 保留在您的服务商处。请添加 CelikPanel 显示的记录。', // 54b502e8
    'setup.dns.existing.shortHelp': '连接到您已在使用的 CelikPanel DNS 服务器。', // 74e5bb53
    'setup.mailHostname': '邮件服务器名称', // b016f419
    'setup.dnsTitle': 'DNS 记录将在哪里管理？', // 90380203
    'setup.dns.local': '在此服务器上管理 DNS', // 0f9a1b84
    'setup.dns.local.help': '安装受支持的权威 DNS 程序，并将其与托管在别处的 DNS 服务器配对。', // c2f5956d
    'setup.dns.external': '使用外部 DNS 服务商', // 86e70cf0
    'setup.dns.external.help': '将 DNS 保留在您的服务商处。CelikPanel 会显示需要添加的记录并进行检查。不会安装本地 DNS 服务器。', // 6ced0279
    'setup.dns.existing': '使用现有的 CelikPanel DNS 基础设施', // 8026cb12
    'setup.dns.existing.help': '授权连接到现有的 CelikPanel DNS 服务器。由它管理此服务器的 DNS 区域；不需要本地 DNS 程序。', // f3b8fdc5
    'setup.nodeVersion': 'Node.js 版本', // 290b868b
    'setup.nodeHelp': '从 Node.js 官方列表中选择受支持的长期支持（LTS）版本。', // e5f09f4a
    'setup.database': '数据库引擎', // 814f6923
    'setup.continue': '继续', // 31fbef16
    'setup.back': '返回', // 76900f1b
    'setup.review': '查看设置方案', // dcd3a4fe
    'setup.reviewTitle': '将设置的内容', // ec6c9551
    'setup.reviewHelp': '只会执行下方列出的内容。现有数据会保留；不受支持或有冲突的组件会使方案停止。', // 260bd9b5
    'setup.publisher.management': '托管在此处的网站的 DNS 记录', // f1702800
    'setup.publisher.manual': '我将在主 DNS 服务器上管理记录', // 25de143e
    'setup.publisher.automatic': '通过 CelikPanel 连接管理记录', // c7eea523
    'setup.publisher.manualHelp': '此服务器接收辅助 DNS 副本，并且可以托管网站和邮件。请自行在主 DNS 服务器上创建它们的 DNS 记录；CelikPanel 会显示所需的记录并进行确认。不需要主 DNS 服务器的面板地址。', // 3acfe2ba
    'setup.publisher.endpoint': '主 DNS 服务器的面板地址', // 65eb14d8
    'setup.publisher.endpointRequired': '请输入主 DNS 服务器的 HTTPS 面板地址以继续。', // d21f6a55
    'setup.publisher.setupHelp': '设置会先准备辅助 DNS 和安全的面板访问。然后请在此向导中授权与主 DNS 服务器的连接。该连接确认后，托管设置会继续。', // 792a1881
    'setup.publisher.reviewTitle': '托管在此处的网站的 DNS 管理', // d192d0d0
    'setup.publisher.waitingTitle': '连接到主 DNS 服务器', // 8290a1d3
    'setup.publisher.waitingHelp': '辅助 DNS 已准备好。请在主 DNS 服务器的面板上打开“服务器 → DNS 与关联服务器”，创建 DNS 发布注册代码。在下方输入该代码，确认连接，然后继续此设置。', // c99e8fd5
    'setup.publisher.pairWaiting': '正在等待另一台 DNS 服务器。请以相反的 DNS 角色和匹配的域名服务器地址启动其已查看的设置。这对服务器确认后，此设置会自动继续。', // a732a83d
    'setup.publisher.continue': '使用此连接并继续设置', // 7beeda1b
    'setup.publisher.bindFailed': '无法为此设置确认该连接。请检查两个面板是否都已是最新版本，以及主、辅助 DNS 服务器的地址是否与已查看的方案一致，然后重试。', // 42059a59
    'setup.publisher.bound': '已接受连接。设置正在继续。', // fb1d40df
    'setup.kind.dns_publisher': '授权 DNS 发布到 {target}', // 7d0a0c9d
    'setup.kind.dns_readiness': '在托管设置之前确认这对 DNS 服务器', // a68e563d
    'setup.kind.dns_readiness.standalone': '在托管设置之前检查此服务器的 DNS', // 6f267c8b
    'setup.kind.dns': '配置 DNS：{target}', // 25b292ef
    'setup.kind.service': '准备组件：{target}', // 350fe59e
    'setup.component.cron': '计划任务（cron）', // 73687a5d
    'setup.kind.runtime': '准备运行环境：{target}', // 6d035840
    'setup.kind.mail_profile': '准备邮件方案：{target}', // 9cdb1569
    'setup.kind.firewall': '应用并保存防火墙规则', // fc644133
    'setup.kind.panel_certificate': '保护面板访问：{target}', // bf611f4c
    'setup.kind.verify': '确认已准备好的服务器', // e5539b6a
    'setup.firewallReview': '永久防火墙规则', // 7968c0ca
    'setup.firewallHelp': '保留当前的 SSH 和面板访问，允许下方所需的端口，并在重启后恢复这些规则。服务器会在应用之前检查管理访问。', // 236b9cd8
    'setup.noPorts': '没有其他端口', // 07790c4b
    'setup.certificateContact': '证书联系邮箱', // 517f62ac
    'setup.hostnameChange': '系统主机名将更改为', // 88fe2f9b
    'setup.externalAfter': '对于每个新域名，请在您的服务商处准确添加 CelikPanel 显示的 DNS 记录。在记录得到确认之前，不会将域名报告为已发布。', // ff2b4cb6
    'setup.mailAfter': '邮件域名需要各自经确认的 SPF、DKIM、DMARC 和 TLS 记录。在服务器提供商处对 PTR 所作的更改仍是一项单独的必需工作。', // 3173e65d
    'setup.planBlocked': '启动之前请解决以下要求', // 2678e441
    'setup.confirm': '我已查看组件、访问规则和标识更改，并希望启动此方案。', // dfaccdb7
    'setup.start': '启动已查看的设置', // 9fabdf22
    'setup.conflict': '设置已在另一个会话中更改。请先重新加载此页面以查看已保存的值，再继续。', // 49a6ebcd
    'setup.saveFailed': '无法保存您的设置草稿。请检查连接，然后重试。', // a1a32bcb
    'setup.saveRefused': '服务器未接受此回答（{reason}）。请在此步骤更正，或返回它所属的步骤，然后继续。', // e61adfc4
    'setup.planFailed': '无法确认该方案。请检查输入内容，然后重新查看。', // 04e23378
    'setup.storageFailed': '由于此浏览器无法保存恢复标记，设置未启动。请允许网站存储，然后重试。', // 82df6499
    'setup.resuming': '正在检查是否已有设置操作…', // 51e82882
    'setup.installing': '正在准备您的服务器', // cb6bf4de
    'setup.confirmingPrevious': '正在确认上一项操作的结果。确认完成后，设置会继续。', // c761271f
    'setup.reconnecting': '正在重新连接到设置', // 4327e4f3
    'setup.uncertain': '结果尚未确认。请不要启动另一次安装。此页面每隔几秒会自动重新查询服务器，您无需任何操作。', // 19d994e1
    'setup.startReceived': '服务器已收到启动请求，并在设置开始之前再次检查方案；在小型服务器上，这可能需要一分钟。请不要启动另一次安装。此页面每隔几秒会自动重新查询服务器，并在设置开始后立即显示；您无需任何操作。', // 5de1108d
    'setup.startAbsent': '服务器已响应，但您确认的启动没有对应的设置在运行，因此没有安装任何内容。启动请求未到达服务器，或在设置开始之前就已结束（例如面板重启了）。由您（服务器所有者）点击“继续已确认的设置”。它会再次发送同一个已确认的启动请求，绝不会开始第二次安装；之后此页面会跟踪设置。', // 5d265fa9
    'setup.reconnect': '重新连接到此操作', // 1fc934ab
    'setup.operationFailed': '设置需要处理', // 39d845bc
    'setup.waiting': '正在等待确认', // 83f3593a
    'setup.verifying': '正在确认结果', // 245c18e3
    'setup.verify': '重新检查要求', // e7a257c1
    'setup.verifyChecking': '正在检查要求…', // db7fbaae
    'setup.verifyWaiting': '正在等待满足要求', // 0eeea833
    'setup.verifyStillWaiting': '检查已完成。以下要求仍需处理：', // 93b36ada
    'setup.verifyUnknown': '部分检查无法完成。尚未确认服务器已就绪：', // fd7194b5
    'setup.revise': '查看修订后的方案', // 1e5db497
    'setup.details': '技术详情', // 890ab358
    'setup.secureAddress': '在面板的安全地址继续', // f0398773
    'setup.operation.pending': '等待中', // 6e293a8c
    'setup.operation.running': '进行中', // c1f88e9d
    'setup.operation.succeeded': '已完成', // 22a970d2
    'setup.verificationFailed': '无法确认是否完成。请重新连接以获取最新的检查结果；服务器尚未标记为就绪。', // fa5086ed
    'setup.completeTitle': '您的服务器已就绪', // 8dff7f03
    'setup.completeHelp': '设置已通过所需的检查。您现在可以使用已准备好的基础设施。', // 181bea9e
    'setup.completeServices': '已确认面板访问、防火墙和所选的基础设施。每个网站或邮件域名会在您添加时单独检查。', // e43071f0
    'setup.extend.title': '扩展此服务器的设置', // 3845b466
    'setup.extend.help': '添加此服务器还应承担的用途（例如邮件），或更正主机名。扩展只安装和配置您添加的内容。它绝不会移除、停止或替换任何已安装的内容，您的网站会继续运行。每项更改开始之前，您都可以先查看。', // 5964183c
    'setup.extend.action': '扩展设置', // 0b262e00
    'setup.extend.intro': '请按您想添加的内容回答同样的问题。已安装的组件保持不变，摘要会显示有哪些更改，在您确认之前不会开始任何操作。', // 58733be0
    'setup.extend.stop': '停止扩展', // 06fe3ddd
    'setup.extend.stopHelp': '停止后，此服务器会恢复到设置完成时的状态。不会移除任何已安装的内容。', // b6d13d05
    'setup.extend.failed': '无法开始扩展。服务器未作更改；请重试。', // 6fcdfa72
    'setup.extend.busy': '此服务器上正在进行设置。请在其完成后再扩展设置；此页面会显示其进度。', // f76cb420
    'setup.extend.notReady': '此服务器的设置尚未完成。请改为继续当前的设置。', // be2277e6
    'setup.extend.stopFailed': '无法确认是否已停止。此页面已重新读取设置，并显示其当前状态。', // f02f3fda
    'setup.extend.changesTitle': '更改内容', // 9f036d41
    'setup.extend.noChanges': '没有设置项更改。此次运行会重新检查现有设置，并只安装下方列为新增的内容。', // 2543f84e
    'setup.extend.installTitle': '将安装', // d94fa7f5
    'setup.extend.nothingToInstall': '没有需要安装的新内容。', // 0fa1d292
    'setup.extend.keptTitle': '已安装，保持不变（{count}）', // ca07501d
    'setup.extend.none': '无', // 140bedbf
    'setup.extend.field.dnsMode': 'DNS 记录的管理位置', // 75022302
    'setup.extend.dashboardTitle': '正在扩展此服务器的设置', // 0d877c40
    'setup.extend.dashboardDraft': '您添加的内容已保存，但尚未开始。服务器会照常运行。', // 36f37725
    'setup.extend.dashboardRunning': '扩展正在进行。其页面会显示进度；无需在此处进行任何操作。', // 01441348
    'setup.extend.continue': '继续扩展', // 854d4e79
    'setup.extend.showProgress': '显示其进度', // 73082b06
    'setup.nextWebsite': '添加您的第一个网站', // cbfc9588
    'setup.nextWebsiteMore': '添加网站', // fbfc7226
    'setup.nextDashboard': '前往首页', // 7a9470bc
    'setup.nextApplication': '添加您的应用的域名', // df64432e
    'setup.nextDNS': '打开 DNS 与关联服务器', // 08b1fe17
    'setup.blocker.existing': '选择已授权的 CelikPanel DNS 连接，并确认其当前是否就绪。', // 4773373b
    'setup.blocker.panelDomain': '请输入有效的公共面板主机名。', // 6209781a
    'setup.blocker.panelDNS': '请将面板主机名指向此服务器，并等待 DNS 确认。', // e3c01908
    'setup.blocker.panelTLS': '请设置与面板地址匹配的有效且受信任的面板 HTTPS 证书。', // 71c8e15f
    'setup.blocker.renewal': '尚未确认面板证书的自动续期。请打开“设置 → 面板地址与 HTTPS”。', // 0a49f0ec
    'setup.blocker.firewall': '永久防火墙规则和管理访问需要确认。', // 20b63607
    'setup.guide.dnsAgentFailed': '此服务器上的 DNS 操作失败，且 CelikPanel 尚未确认服务器已恢复到该操作之前的状态。设置在此步骤暂停，不会再次启动该操作。由服务器管理员在此服务器上运行技术详情中所示的状态命令，并按其报告操作。设置会自动重新检查同一操作。', // 7ca81e8a
    'setup.guide.dnsRecoveryHeld': 'DNS 操作未完成，CelikPanel Agent 既无法将其完成，也无法确认其已撤销，因此未将其显示为已撤销。Agent 会保留该操作的记录，在问题解决之前，DNS 更改一直被阻止。设置在此步骤暂停，不会再次启动该操作。由您（服务器管理员）在此服务器上运行技术详情中所示的状态命令，并按其报告操作；如有适用的恢复命令，它会指出。设置会自动重新检查同一操作，并在结果得到确认后继续，或提供修订后的方案。', // 2eb5709e
    'setup.guide.dnsJournalRetained': '设置尚未启动 DNS 安装，因为 CelikPanel Agent 仍保留着较早一项 DNS 操作的记录，该操作既未完成，也未确认已撤销，而该记录会阻止新的 DNS 更改。未启动任何操作。由您（服务器管理员）在此服务器上运行技术详情中所示的状态命令，并按其报告操作。设置会自动重新检查，并在该记录解决后启动安装。', // 82dcb58e
    'setup.guide.dnsResultUnknown': '几分钟后，此服务器 DNS 步骤的结果仍不清楚。这不是已确认的失败，任何操作都不会启动两次。服务器管理员可以在此服务器上运行技术详情中所示的状态命令，并检查 CelikPanel Agent 是否正在运行。设置会继续检查同一操作。', // b7fd9143
    'setup.guide.dnsNotAdmitted': 'CelikPanel Agent 尚未接受 DNS 安装，因此此服务器上未启动任何操作，也未更改任何内容。设置会以同一操作自动重新询问 Agent；目前无需任何人处理。如果此消息持续数分钟，服务器管理员可以在此服务器上用 sudo systemctl status celikpanel-agent 和 sudo journalctl -u celikpanel-agent -n 50 检查 Agent。', // 53cb46b0
    'setup.guide.dnsNotAdmittedFailed': 'CelikPanel Agent 超过30分钟未接受 DNS 安装，因此此步骤已停止。未安装或更改任何内容，CelikPanel 已释放为其预留的 DNS 操作。由您（服务器管理员）在此服务器上用 sudo systemctl status celikpanel-agent 和 sudo journalctl -u celikpanel-agent -n 50 检查 Agent，并解决其报告的问题；然后选择“查看修订后的方案”。', // a11c4943
    'setup.guide.licenseUnverified': '暂时无法检查 CelikPanel 许可证。这并不表示许可证缺失或无效。检查成功后，设置会立即自动继续。如果持续如此，服务器管理员可以打开“许可证”设置并重新检查。现有服务继续运行。', // 25796782
    'setup.guide.dnsRolledBack': 'DNS 程序的安装未完成，并已撤销：没有 DNS 程序在运行，它安装的软件包（如有）保持停止状态。未更改其他任何内容，也无需重启。由您（服务器管理员）选择“查看修订后的方案”，然后保留此 DNS 程序以重试，或选择另一个；设置会按新方案继续。', // 52df97b4
    'setup.blocker.hostRestart': '此服务器已更新，必须先重启才能检查其防火墙。请重启服务器，然后重新打开设置；您的草稿会继续保留，未更改任何内容。', // dd542130
    'setup.blocker.firewallKernel': '防火墙引擎无法访问此服务器的内核，因此无法检查防火墙。未更改任何内容。由服务器管理员重启服务器或检查其内核的 nftables 支持（原因见技术详情），然后重新打开设置。', // 833a31fa
    'setup.blocker.firewallEngine': '存在已保存的防火墙规则，但未安装 nftables，因此无法检查防火墙。未更改任何内容。请在“组件”页面安装“防火墙引擎”，然后重新打开设置。', // e41afda1
    'setup.blocker.firewallBusy': '另一项防火墙更改正在进行，因此尚无法检查防火墙。未更改任何内容。请等待其完成，然后重新打开设置。', // bcda0e88
    'setup.blocker.firewallUnknown': '无法检查防火墙。未更改任何内容。由服务器管理员解决技术详情中所示的原因，然后重新打开设置。', // 52d253bb
    'setup.blocker.dnsIdentity': '请配置域名服务器标识，并确认所选的 DNS 程序。', // 3e7f7082
    'setup.blocker.redundancy': '请确认有一台独立托管的 DNS 服务器提供所需的区域。', // dc43d631
    'setup.blocker.mailHostname': '请输入有效且完整的邮件服务器主机名。', // cdb276ff
    'setup.blocker.mailDNS': '请完成邮件标识、TLS 和投递检查。', // 08057e97
    'setup.blocker.services': '所选的依赖项并未全部安装且正常运行。请打开“组件”查看。', // 1eb72ce0
    'setup.blocker.profile': '此服务器不支持完整的所选方案。请选择兼容的用途。', // 0db11336
    'setup.blocker.mailUnsupported': '尚无法在此服务器的 Linux 发行版上自动设置邮件：CelikPanel 无法在此处安装和配置其邮件服务器。服务器管理员可以选择“网站托管”，在没有邮件的情况下继续，或使用操作系统自己的工具安装和配置邮件。', // 04bed9ce
    'setup.blocker.hostingRoot': '此服务器上的网站将无法工作：文件夹 {directory}（模式 {mode}，所有者 {owner}）不允许 Web 服务器或网站用户通过它访问 /var/www/celikpanel。CelikPanel 不会更改并非由它创建的文件夹。由服务器所有者决定：如需允许访问，请在服务器上运行 {command}，然后重新选择“查看设置方案”。', // f6295679
    'setup.blocker.operation': '另一项服务器操作仍在进行。请等待其结果得到确认。', // acf9a3d4
    'setup.blocker.packageBusy': '另一项任务可能是自动更新。没有任何问题。请等待其完成，然后选择“查看修订后的方案”并重新启动设置。已完成的步骤会保留。', // 1a143108
    'setup.blocker.packageBusyTitle': '设置已停止：此服务器上正在运行另一项软件包任务', // 079df8af
    'setup.blocker.changeBusy': '请等待该更改完成，然后选择“查看修订后的方案”并重新启动设置。已完成的步骤会保留。', // cecb8d57
    'setup.blocker.changeBusyTitle': '设置已停止：此服务器上仍在进行另一项 CelikPanel 更改', // 17d46e05
    'setup.blocker.hostHeld': '等待并不能解决此问题。由服务器管理员重启服务器，然后选择“查看修订后的方案”并重新启动设置；已完成的步骤会保留。如果重启后再次出现这种占用，则需要进行调查。', // 420af1f7
    'setup.blocker.hostHeldTitle': '设置已停止：一项未完成的更改仍占用着此服务器', // 2c44ead0
    'setup.blocker.hostBusy': '另一项服务器更改或软件包任务仍在运行。请等待其完成，然后选择“查看修订后的方案”并重新启动设置。已完成的步骤会保留。', // 0258e2f6
    'setup.blocker.hostBusyTitle': '设置已停止：此服务器正忙于另一项更改', // cadbdb06
    'setup.handover.title': '在此次设置期间，面板会重启一次', // 611edc49
    'setup.handover.notice': '在“保护面板访问：{host}”步骤中，面板会获取其证书，并重启一次以开始使用它。届时此页面会短时间断开连接。这是计划之中的：设置会在服务器上继续，此页面会自动重新连接。您无需任何操作。', // 389ee09c
    'setup.handover.address': '该步骤完成后，也可以通过面板的安全地址打开面板：', // a920cee8
    'setup.handover.addressHelp': '您需要在那里重新登录，设置会显示相同的进度。如果浏览器在该地址显示证书警告，说明该步骤尚未完成，此页面会继续自动跟踪设置。', // 67bdfea9
    'setup.handover.stepNote': '面板会在此处重启一次。', // 46280dee
    'setup.handover.dropTitle': '面板会在此步骤重启', // 0b3929d3
    'setup.handover.drop': '设置正在保护 {host} 的面板访问时，此页面断开了连接。这是预期之中的：面板会在此步骤重启一次，以开始使用其新证书。设置会在服务器上继续，此页面会自动重新连接。请不要再次启动设置。', // d0d7b478
    'setup.handover.dropAddress': '如果几分钟后此页面仍未重新连接，请在面板的安全地址继续：', // e957a372
    'setup.blocker.unknown': '有一项必需的检查需要处理。请查看其详情以及下方的访问或 DNS 设置。', // 9dfda4a3
    'setup.blocker.contact': '管理员账户没有有效的邮箱地址，而证书颁发机构需要它作为联系方式。未请求任何内容。请在“我的账户”（右上角菜单）中设置邮箱地址，然后重试。', // 2ab5cefd
    'setup.blocker.contactAction': '打开我的账户', // f5c5fb2f
    'setup.blocker.node': '请选择可用的 Node.js LTS 版本。', // 6078a8ee
    'setup.blocker.database': '请选择受支持的数据库引擎。', // 311b604f
    'setup.resumeConfirmed': '继续已确认的设置', // bad99197
    'setup.staleStart': '此浏览器仍保留着一条此服务器不认识的设置启动记录。服务器可能在那之后被重置并重新安装过。此服务器上未启动任何操作，旧记录现已移除。需要您做的：重新输入您的回答并确认方案；只有在那之后，设置才会启动。', // e18c6b45
    'setup.blocker.remote': '请选择已确认的 DNS 连接，或完成对待处理连接的授权。', // 41c8342d
    'setup.remote.title': '连接到 DNS 服务器', // d3d50268
    'setup.remote.help': '请在该 DNS 服务器上打开“服务器 → DNS 与关联服务器”，生成连接代码。在此处输入其受信任的 HTTPS 面板地址和该代码。只能更改属于此连接的域名。', // 42ee99fb
    'setup.remote.choose': '选择已授权的 DNS 连接', // b5b01a88
    'setup.remote.failed': '无法确认 DNS 连接。请检查服务器地址、HTTPS 证书和授权。在创建另一个连接之前，请先继续任何待处理的连接。', // ba6040a0
    'setup.remote.pending': '正在等待授权结果。请继续此连接。', // 27c8c8a0
    'setup.remote.resume': '继续连接', // 62e052c5
    'setup.remote.connect': '连接另一台 DNS 服务器', // 9af5ee84
    'setup.remote.endpoint': 'DNS 服务器的 HTTPS 面板地址', // e67e7bc2
    'setup.remote.code': '一次性连接代码', // f27f1552
    'setup.remote.authorize': '授权 DNS 连接', // 4787c201
    'setup.remote.accessTitle': 'DNS 发布权限', // ff1ef066
    'setup.remote.accessHelp': '允许另一台 CelikPanel 服务器通过此 DNS 服务器发布其域名。这只授予 DNS 权限；不会共享面板账户和网站数据。', // c861906b
    'setup.remote.grantConfirm': '我要授权一台 CelikPanel 服务器在此处创建和管理自己的 DNS 区域。', // b1e33cda
    'setup.remote.generate': '生成连接代码', // b9b99d0a
    'setup.remote.expires': '请在 {date} 之前使用，仅限使用一次。请对此代码保密。', // b5c8efc5
    'setup.remote.hideCode': '隐藏代码', // b92c5b5b
    'setup.remote.revoked': '权限已撤销', // 42849e0b
    'setup.remote.revoke': '撤销 DNS 更改权限', // c42165a9
    'setup.remote.revokeConfirm': '撤销此服务器进行新的 DNS 更改的权限？现有区域会继续提供。', // fe92fc90
    'setup.editPlan': '编辑方案', // 799a7a72
    'setup.reviseHelp': '如需更改已保存的输入内容，请编辑剩余的方案。已完成的服务和配置会保留。只有在每个安装步骤都结束后才允许编辑。', // 7ea49c59
    'setup.reviseBlocked': '方案暂时无法编辑。可能仍有服务器操作在运行；请重新连接并检查其结果。', // 91886b84
    'setup.blocker.ssh': '服务器无法确认可用的 SSH 访问端口。请先恢复管理访问，再应用防火墙。', // a3662f64
    'setup.blocker.installedDiffers': '此服务器已在运行此设置较早一次运行所安装的 DNS 程序，而此方案指定了另一个程序，或另一个角色或地址。设置绝不会替换它：请在方案中选择该 DNS 程序（以及相同的名称），或先在“服务器 → DNS”中更改它。', // 8a601da5
    'setup.blocker.clockSkew': '此服务器的时钟比证书颁发机构的时钟慢{seconds}秒，因此刚签发的证书在此处尚未生效，也未投入使用。未更改其他任何内容。由您（服务器所有者）启用时间同步（timedatectl set-ntp true）或校正时钟；然后选择“查看修订后的方案”以重新签发。', // 40471aee
    'setup.blocker.clockSkewUnknown': '此服务器的时钟比证书颁发机构的时钟慢，因此刚签发的证书在此处尚未生效，也未投入使用。由您（服务器所有者）启用时间同步（timedatectl set-ntp true）或校正时钟；然后选择“查看修订后的方案”以重新签发。', // 26c5b2f5
    'setup.blocker.migration': '现有的 DNS 管理归属与此方案不同。请先查看“服务器 → DNS 与关联服务器”，并使用受支持的迁移方式，再进行更改。', // 2a9d434f
    'setup.nodeChoose': '选择 Node.js 版本', // f4412747
    'setup.nodeUnavailable': '无法加载 Node.js 版本列表。', // d9e6d4cf
    'setup.nodeSaved': '之前的选择', // dcbc6857
    'setup.kind.mail_certificate': '保护邮件访问：{target}', // c7a21f5d
    'setup.licenseWaiting': '需要激活许可证才能继续', // 9705036b
    'setup.blocker.mailIdentity': '请确认邮件主机名及与其匹配的公共 DNS 和反向 DNS（PTR）记录。', // b16d18e3
    'setup.blocker.mailDelivery': '外发 SMTP 连接尚未就绪。请与服务器提供商确认端口 25 的访问。', // fb055189
    'setup.blocker.peerIPv6': '初始设置尚无法确认配对域名服务器的 IPv6 地址。请使用仅发布 IPv4 的域名服务器，或使用外部 DNS。', // aac3a9f8
    'setup.remote.authorityNotReady': '此服务器必须先有运行正常且具备独立冗余的 DNS 发布程序，才能授权其他服务器。', // 989994ad
    'setup.remote.selectionUnavailable': '之前选择的连接不可用', // fae2781d
    'setup.remote.proof.checking': '正在确认 DNS 服务器和发布授权…', // cc4efe83
    'setup.remote.proof.verified': '已确认 DNS 权威和发布授权。在开始更改之前，设置方案会重新检查它们。', // f34a9595
    'setup.remote.proof.failed': '无法确认当前的 DNS 权威或授权。请检查 DNS 服务器、连接和独立的辅助 DNS 服务器，然后重试。', // aeb3d3c3
    'setup.remote.connectConfirm': '允许此服务器通过 {endpoint} 发布和管理自己的 DNS 区域。', // 16aa144f
    'setup.remote.disconnect': '断开 DNS 访问连接', // a9d2d889
    'setup.remote.disconnectConfirm': '停止通过 {endpoint} 进行新的 DNS 更改？现有的 DNS 区域会继续提供。使用此连接的域名需要先恢复 DNS 管理，才能进行进一步更改。', // 1fff5616
    'setup.remote.copyFailed': '无法复制代码。请从输入框中选中并复制。', // 7ca09692
    'setup.remote.unnamedClient': '已连接的 CelikPanel 服务器', // 5a125710
    'setup.remote.managementTitle': '与 DNS 服务器的连接', // a781ff6f
    'setup.remote.managementHelp': '管理此服务器的发布授权。默认连接在服务器设置中选择；现有域名保留为其分配的 DNS 管理方式。', // 932cd18a
    'setup.remote.manageConnections': '管理已授权的连接', // 9246ed8d
    'setup.remote.reviewTitle': '已查看的 DNS 连接', // 67e5b5eb
    'setup.remote.reviewHelp': '新域名使用这台已授权的 DNS 服务器。现有域名保留其已记录的 DNS 管理归属。', // 7ee50428
    'setup.stepState.waitingOwner': '等待您处理', // 9f760ab2
    'setup.stepState.unknown': '无法检查', // 9ca2ca48
    'setup.stepState.failed': '失败', // 031a8f0f
    'setup.stepState.stopped': '已停止', // 1a4f630a
    'setup.stepState.notStarted': '未开始', // ba35f0c4
    'setup.stepState.waitingReverseDNS': '正在等待反向 DNS', // a11eb1ab
    'setup.stepState.finishing': '正在完成设置', // af7a4074
    'setup.stepState.unconfirmed': '尚未确认', // 96584d78
    'setup.guide.reverseDNSPropagation': '在服务器提供商处所作的更改可能需要几分钟到几小时才能到达公共 DNS，因为 DNS 解析器会保留旧名称，直到其保存的副本过期。更改之后，您无需再在 CelikPanel 中进行任何操作。', // 626ddc74
    'setup.finishingTitle': '正在完成设置', // af7a4074
    'setup.finishing': '每项检查均已通过。面板正在完成设置，您无需任何操作。完成后，此页面会自动更新。', // 753cc911
    'setup.finishingSlow': '每项检查均已在约一分钟前通过，但服务器尚未确认设置已完成。这并不表示设置失败；结果尚不清楚。请重新加载此页面以读取当前状态。如果仍显示此消息，服务器上的设置运行可能已停止。重启面板会从最终检查处继续同一设置，而不会重复已完成的步骤：请在服务器上运行 sudo systemctl restart celikpanel-panel。托管的网站和服务继续运行。', // 4da39463
    'setup.reloadPage': '重新加载此页面', // 9e0c11b7
    'setup.reconnectSlow': '面板已超过一分钟未响应此页面，因此此次设置的结果尚不清楚。这并不表示设置失败。此页面会继续自动查询；请不要启动另一次安装。如果仍没有响应，请在服务器上检查面板是否正在运行：sudo systemctl status celikpanel-panel。如果已停止，请用 sudo systemctl start celikpanel-panel 启动它，然后重新加载此页面。', // fe6cc564
    'setup.guide.verificationWaiting': '每个安装步骤都已结束。设置正在最终检查处等待：', // 8e8214de
    'setup.guide.verificationResume': '设置会自动重新检查，并在每项检查都通过后完成。如需立即检查，请使用“重新检查要求”。', // ed166ba6
    'setup.guide.revisedTitle': '设置已停止：其方案已重新打开', // 0fe76f2f
    'setup.guide.revised': '此次设置运行因其方案被重新打开以供编辑而停止。这不是失败：未撤销任何内容，已安装的组件保持不变。任何操作都不会自动继续。', // 0d66469d
    'setup.guide.revisedChecks': '停止时，其最终检查仍在等待：', // 8bc01e5e
    'setup.guide.revisedNext': '下一步：查看方案并重新启动。届时会重新运行最终检查。', // b9b3e7cd
    'setup.check.mailIdentity.reverseDNS': '此服务器的地址 {ip} 的反向 DNS（PTR）名称是 {ptr}；邮件服务器期望的是 {hostname}。请在服务器提供商处设置，而不是在 CelikPanel 中：可在提供商的控制面板中设置，或请其技术支持将 {ip} 的反向 DNS 设置为 {hostname}。', // 1c760bd1
    'setup.check.mailIdentity.reverseDNSMissing': '无法确认 {ip} 的反向 DNS（PTR）名称；邮件服务器期望的是 {hostname}。请在服务器提供商处设置，而不是在 CelikPanel 中：可在提供商的控制面板中设置，或请其技术支持将 {ip} 的反向 DNS 设置为 {hostname}。', // cf7f3c05
    'setup.check.mailIdentity.reverseDNSFrom': '公共解析器 {resolver} 报告，{ptr} 是此服务器地址 {ip} 的反向 DNS（PTR）名称；邮件服务器期望的是 {hostname}。请在服务器提供商处设置，而不是在 CelikPanel 中：可在提供商的控制面板中设置，或请其技术支持将 {ip} 的反向 DNS 设置为 {hostname}。', // 747f9e89
    'setup.check.mailIdentity.reverseDNSMissingFrom': '公共解析器 {resolver} 报告 {ip} 没有反向 DNS（PTR）名称；邮件服务器期望的是 {hostname}。请在服务器提供商处设置，而不是在 CelikPanel 中：可在提供商的控制面板中设置，或请其技术支持将 {ip} 的反向 DNS 设置为 {hostname}。', // 522d3f93
    'setup.check.mailIdentity.reverseDNSDisagree': '各公共解析器对此服务器地址 {ip} 的反向 DNS（PTR）名称尚不一致：{resolver} 报告 {ptr}，而另一个解析器给出了不同的结果。邮件服务器期望的是 {hostname}。在服务器提供商处所作的更改生效期间，解析器会出现这种不一致。如果您尚未将 {ip} 的反向 DNS 设置为 {hostname}，请在服务器提供商处设置，而不是在 CelikPanel 中。', // 4e98ea37
    'setup.check.mailIdentity.reverseDNSMissingDisagree': '各公共解析器对此服务器地址 {ip} 的反向 DNS（PTR）名称尚不一致：{resolver} 报告没有名称，而另一个解析器报告了一个名称。邮件服务器期望的是 {hostname}。在服务器提供商处所作的更改生效期间，解析器会出现这种不一致。如果您尚未将 {ip} 的反向 DNS 设置为 {hostname}，请在服务器提供商处设置，而不是在 CelikPanel 中。', // d4c7f753
    'setup.check.mailIdentity.forwardDNS': '{ip} 的反向 DNS 指出的名称是 {hostname}，但 {hostname} 并未指回 {ip}。请在您管理 {hostname} 的 DNS 的地方，将其 A 记录设置为 {ip}，然后重新检查要求。', // 3e4bec0d
    'setup.check.mailIdentity.mailName': '此服务器上的邮件服务使用名称 {current}，而不是 {hostname}。请查看方案，在其中更正邮件主机名，然后重新启动设置。', // 8334077a
    'setup.check.mailIdentity.mailNameUnread': '此服务器上的邮件服务未使用名称 {hostname}。请查看方案，在其中更正邮件主机名，然后重新启动设置。', // 69658621
    'setup.check.mailIdentity.address': '检测到的此服务器地址 {ip} 不是公网地址，因此无法确认其邮件标识。请向服务器提供商索取可到达此服务器的公网 IPv4 地址，然后重新检查要求。', // 5ccb36ef
    'setup.check.mailIdentity.addressMissing': '无法检测到此服务器的公网地址，因此无法确认其邮件标识。请向服务器提供商索取可到达此服务器的公网 IPv4 地址，然后重新检查要求。', // d25920e5
    'setup.check.notRead': '{check}：暂时无法检查，因此尚不清楚是否满足。这并不表示未满足该要求。', // 5851e5cb
    'setup.check.name.panel_https': '面板安全地址（HTTPS）', // daa1c679
    'setup.check.name.panel_renewal': '面板证书续期', // dc80f365
    'setup.check.name.dns': 'DNS', // 020965a2
    'setup.check.name.firewall': '防火墙', // f12efc4d
    'setup.check.name.services': '所选组件', // 765f67dd
    'setup.check.name.mail_tls': '邮件加密（TLS）', // 54759eac
    'setup.check.name.mail_identity': '邮件标识（主机名和反向 DNS）', // 14419a3f
    'setup.check.name.mail_delivery': '外发邮件（端口 25）', // 012e3071
    'setup.check.name.other': '一项必需的检查', // b02e5dac
    'setup.check.mailIdentity.reverseDNSUnknown': '暂时无法查询 {ip} 的反向 DNS；这并不说明它是否已设置。请重新检查要求。', // bd4bd511
    'setup.check.mailIdentity.notCanonical': '方案中的邮件主机名 {name} 不是完整的主机名（例如 mail.example.com）。请查看方案，将其更正，然后重新启动设置。', // 37d82d25
    'setup.check.mailIdentity.notCanonicalUnread': '方案中的邮件主机名不是完整的主机名（例如 mail.example.com）。请查看方案，将其更正，然后重新启动设置。', // df85d595
    'setup.step.domain': '此服务器', // 524e9b69
    'setup.step.count': '服务器数量', // 2c4ddc07
    'setup.step.name': '简称', // 4ff8035c
    'setup.step.roles': '它将做什么', // 200dfdb4
    'setup.step.names': '名称', // c3b29e6e
    'setup.step.dnshome': 'DNS 列表的位置', // 5b234a77
    'setup.components.category.ftp': 'FTP', // e3a3425d
    'setup.components.category.monitoring': '监控', // 1dc83f60
    'setup.components.category.system': '系统', // 6725e7bb
    'setup.components.category.dns': 'DNS', // 020965a2
    'setup.components.reason.dnsStep': '在 DNS 步骤中选择：一台服务器只运行一个 DNS 程序（BIND 或 PowerDNS）。', // f3847da1
    'setup.components.reason.automatic': '服务器自己的计划任务服务。仅在缺失且有网站需要时安装；如已存在则保持不变，面板不会改动它。', // bec4e48c
    'setup.components.reason.integration': '尚待与 CelikPanel 集成，因此向导不会安装它。Nginx、Postfix 和内置的 SFTP 可完成相同的工作。', // bf23af68
    'setup.components.reason.repository': 'Debian 和 Ubuntu 不提供它的软件包；它只能从其厂商软件源安装。请在设置完成后于“组件”页面安装，在那里可以查看并启用该软件源。', // a8c37514
    'setup.components.reason.afterSetup': '请在设置完成后于“组件”页面安装：设置尚无法确认其辅助服务是否正在运行。', // 0ff189ad
    'setup.components.installedVersion': '✓ 已安装 · {version}', // 23cb021f
    'setup.components.installedKeep': '保持已安装状态；此次设置不会改动它。', // 02433047
    'setup.components.version': '版本', // dd167905
    'setup.components.versionDistribution': '{version} · 发行版版本 · 推荐', // bc238eab
    'setup.components.versionDistributionUnknown': '发行版版本 · 推荐', // 31b39907
    'setup.components.versionVendor': '{version} · 来自 {repo}', // 5c89cbae
    'setup.components.versionVendorNote': '此版本的更新来自厂商软件源。', // 94876b18
    'setup.components.versionChange': '更改', // c0bf75bd
    'setup.components.versionClose': '关闭', // 7d9eb7ac
    'setup.components.versionLocked': '{repo} 中的其他版本已锁定：此服务器上未启用该软件源。如需使用，请在设置完成后于“组件 → {name}”中启用它。', // 7f8ebb3b
    'setup.components.versionUnknownRepo': '{repo} 中的其他版本：无法读取该软件源的状态，因此使用发行版版本。', // 6698e677
    'setup.components.versionPHPTools': 'phpMyAdmin、phpPgAdmin 和网页邮箱继续使用发行版的 PHP；此处选择的版本用于您的网站。', // 846925a4
    'setup.components.summary': '{count}个待安装', // 0e6cb87c
    'setup.components.summaryKept': '{count}个已安装，保持不变', // b1619926
    'setup.components.summaryHost': '版本：{system} 软件源', // acd3f791
    'setup.components.catalogueNote': '此列表与“组件”页面来自同一目录；在那里添加的组件也会出现在此处。', // ffe7aa7a
    'setup.components.always': '始终包含：防火墙引擎（nftables）· 证书续期（certbot）。', // 9aae914d
    'setup.step.records': '现有记录', // 4a69cd19
    'setup.step.mail': '邮件记录', // 2858837d
    'setup.kind.mail_dns': '准备 {target} 的邮件记录（DKIM）', // 8e77c568
    'setup.check.name.mail_identity_ipv6': 'IPv6 反向 DNS', // 968fe9ff
    'setup.check.mailIdentity6.missing': 'IPv6 地址 {ip} 没有指向 {hostname} 的反向 DNS（PTR）。请在服务器提供商的面板中将其设置为 {hostname}；否则通过 IPv6 发送的邮件会被拒收。设置会自动重新检查。', // 50c1c6cc
    'setup.check.mailIdentity6.mismatch': 'IPv6 地址 {ip} 的反向 DNS（PTR）是 {ptr}，而不是 {hostname}。请在服务器提供商的面板中将其更改为 {hostname}。设置会自动重新检查。', // 3d50376c
    'setup.check.mailIdentity6.unknown': '暂时无法读取 IPv6 地址 {ip} 的反向 DNS。目前无需任何操作；稍后会重新读取。', // 8ad8b238
    'setup.check.dns.publisherMissing': '此服务器没有经确认的连接，无法在主 DNS 服务器 {primary} 上发布其域名的记录。由您（服务器所有者）在 {primary} 上创建新的加入代码，用它重新加入此服务器，然后重新查看此方案。', // c448c459
    'setup.check.dns.publisherUnconfirmed': '主 DNS 服务器 {primary} 暂时无法确认它会接收此服务器的域名记录：它没有响应，或其 DNS 服务器对尚未就绪。它重启或繁忙期间，无需任何人处理；设置会自动重新检查。如果持续如此，请打开 {primary} 的面板，并在那里查看“DNS 与关联服务器”。', // 14e072a7
    'setup.check.dns.backupNotServing': '此服务器尚未提供主 DNS 服务器的列表，或域名服务器名称 {ns1} 和 {ns2} 在互联网上尚未显示其地址。更改生效期间，无需任何人处理；设置会自动重新检查。如果持续如此，请在此服务器上打开“DNS 与关联服务器”。', // 0562b950
    'setup.check.dns.setupChanged': '此次运行开始后，设置被更改，因此其 DNS 检查不再适用。由您（服务器所有者）重新查看方案并启动它。', // 5bd8d598
    'setup.check.dns.engineStopped': '此服务器的 DNS 程序（{engine}）已安装但未运行，因此设置无法完成其 DNS 检查。由您（管理员）在此服务器的终端中用 sudo systemctl start {unit} 启动它。设置会在一分钟内自动重新检查。', // 3dc104fe
    'setup.check.dns.engineNotReady': '此服务器的 DNS 程序尚未安装、运行并由 CelikPanel 管理。请在此服务器上打开“DNS 与关联服务器”查看原因；设置会自动重新检查。', // 01ac4c29
    'setup.check.dns.pairNotReady': '这两台 DNS 服务器尚未作为一对就绪：辅助 DNS 服务器尚未复制此服务器的列表。如果辅助 DNS 服务器的设置仍在进行，则无需任何人处理；否则请在那里启动或继续设置。设置会自动重新检查。', // 34b8ba91
    'setup.check.dns.nameserversNotPublic': '域名服务器名称 {ns1} 和 {ns2} 在互联网上尚未显示其地址。请按此页面所示在域名注册商处填写它们；更改生效后，设置会自动完成。', // 51562a3f
    'setup.guide.verificationOverdue': '这种情况已持续超过30分钟，因此可能不只是延迟。由您（服务器所有者）处理上方的项目，然后重新检查。设置也会继续自动检查；已安装的所有内容保持不变。', // 6374537d
    'setup.v5.wait.server_setup_peer_inspection_unreachable': '此服务器已就绪，并正在与主 DNS 服务器一起设置一项检查，用于确认已删除的域名也已从此辅助服务器上消失。无法连接到主 DNS 服务器。如果它只是短暂离线，则无需任何操作；否则请检查其面板是否正在运行。此服务器会自动重试。', // aa3da34c
    'setup.v5.wait.server_setup_peer_inspection_main_agent': '此服务器已就绪，并正在与主 DNS 服务器一起设置删除检查，但主 DNS 服务器的 CelikPanel Agent 没有响应。如果持续如此，由主 DNS 服务器的所有者在那里用 sudo systemctl status celikpanel-agent 检查。此服务器会自动重试。', // 8d09a851
    'setup.v5.wait.server_setup_peer_inspection_agent': '此服务器已就绪，并正在与主 DNS 服务器一起设置删除检查，但此服务器的 CelikPanel Agent 没有响应。如果持续如此，请在此处用 sudo systemctl status celikpanel-agent 检查。此服务器会自动重试。', // d515da4b
    'setup.v5.wait.server_setup_peer_inspection_main_pair': '此服务器已就绪，并正在设置删除检查。主 DNS 服务器尚未完成 DNS 配对中自己的部分。无需任何操作；此服务器会自动重新查询。', // 9d0dde63
    'setup.v5.wait.server_setup_peer_inspection_backup_pair': '此服务器已就绪，并正在设置删除检查，但其自身的 DNS 配对尚未记录为已设置。无需任何操作；此服务器会自动重新查询。', // 07a4b20d
    'setup.v5.wait.server_setup_peer_inspection_ssh_port': '此服务器已就绪，但无法设置删除检查：该检查通过端口 22 连接到此服务器的 SSH，而此处的 SSH 在其他端口上监听。由您（服务器所有者）让 OpenSSH 也在端口 22 上监听（见下方的那一行），或者如果不需要该检查，请在主 DNS 服务器上选择“停止等待已加入的服务器”。此服务器会自动重新检查。', // 1c74b120
    'setup.v5.wait.server_setup_peer_inspection_failed': '此服务器已就绪，但删除检查设置中的某个步骤被拒绝；未覆盖任何内容。下方的那一行指出了服务器和原因；由该服务器的所有者解决，此服务器会在几分钟内自动重试。', // 972043c3
    'setup.v5.wait.server_setup_peer_inspection_ssh_unreachable': '删除检查已在两台服务器上设置，但主 DNS 服务器无法连接到此服务器的 SSH 端口 22。由您（服务器所有者）在此服务器前面的每个防火墙中（例如托管服务商的防火墙）允许来自主 DNS 服务器的 TCP 端口 22 传入连接。此服务器会自动重新检查。', // 9d382d81
    'setup.v5.inspection.title': '两台服务器之间的删除检查', // 9dd7d597
    'setup.v5.inspection.ready': '已设置：删除域名时，主 DNS 服务器（{main}）会自动确认辅助服务器（{backup}）也已将其移除。无需任何操作。这是两台服务器上的普通配置，没有面板也能继续工作。', // 1cbef82b
    'setup.v5.inspection.existing': '发现服务器所有者之前设置的删除检查，并原样保留；未更改任何内容。如果已删除的域名一直处于待处理状态，请用所有者工具 dns-peer-enroll 的状态命令在两台服务器上进行比较。', // f8c5c6ca
    'setup.v5.inspection.owner_conflict': '未自动设置：其中一台服务器上已有由所有者创建或更改的检查设置、文件或 SSH 配置，设置绝不会覆盖它们。未更改任何内容。在此问题解决之前，已删除的域名会一直处于待处理状态，之后的 DNS 更改也会排在其后等待。由所有者用所有者工具 dns-peer-enroll（其状态命令）查看这些内容，然后保留或撤销它们，并用该工具完成检查的设置。', // bfee9906
    'setup.v5.inspection.revoked': '服务器所有者已在辅助服务器上停用删除检查，设置不会重新启用它。在用所有者工具 dns-peer-enroll 重新设置该检查之前，已删除的域名会一直处于待处理状态；在此期间 DNS 会继续响应。', // cba81ecc
    'setup.v5.inspection.inspector_unavailable': '未自动设置：辅助服务器上没有随软件包提供的检查程序（该安装是从较早版本更新而来）。在用经确认的发布归档中的所有者工具 dns-peer-enroll 设置该检查之前，已删除的域名会一直处于待处理状态。', // a4bdd97d
    'setup.v5.inspection.unsupported': '未自动设置：两个面板中有一个尚不提供此功能。请在较旧面板自己的更新页面中更新它；在此之前，除非用所有者工具 dns-peer-enroll 设置该检查，否则已删除的域名会一直处于待处理状态。', // a447836a
    'setup.v5.inspection.link_ended': '未设置：在检查设置完成之前，主 DNS 服务器停止了等待辅助服务器。在两台服务器上用所有者工具 dns-peer-enroll 设置该检查之前，已删除的域名会一直处于待处理状态。', // ccbc60fc
    'setup.v5.inspection.working': '正在两台服务器之间设置。无需任何操作。', // c0cd64be
    'setup.v5.inspection.unreachable': '等待中：辅助服务器无法连接到主 DNS 服务器（{main}）。它会自动重试。', // 6db430df
    'setup.v5.inspection.main_agent': '等待中：主 DNS 服务器的 CelikPanel Agent 没有响应。会自动重新查询。', // 46b23161
    'setup.v5.inspection.agent': '等待中：辅助服务器的 CelikPanel Agent 没有响应。会自动重新查询。', // 170eba8a
    'setup.v5.inspection.main_pair': '正在等待主 DNS 服务器（{main}）完成 DNS 配对中自己的部分。无需任何操作。', // 9a48d1d3
    'setup.v5.inspection.backup_pair': '正在等待辅助服务器的 DNS 配对记录为已设置。无需任何操作。', // 92ade39f
    'setup.v5.inspection.ssh_port': '等待所有者处理：该检查通过端口 22 连接到辅助服务器（{backup}）的 SSH，而那里的 SSH 在端口 {ports} 上监听。请在辅助服务器的 /etc/ssh/sshd_config 中，在当前的 Port 行旁边添加“Port 22”，运行 sudo sshd -t，然后重新加载 OpenSSH；CelikPanel 的防火墙会打开 OpenSSH 监听的端口。会自动重新检查。', // a96e88ef
    'setup.v5.inspection.failed': '等待所有者处理：{side}服务器上的某个步骤被拒绝；未覆盖任何内容，已准备的文件予以保留。由该服务器的所有者在那里用 sudo journalctl -u celikpanel-agent | grep "peer inspection" 查看原因并予以解决；该步骤会在几分钟内自动重试。', // 89d5aabb
    'setup.v5.inspection.ssh_unreachable': '等待所有者处理：主 DNS 服务器（{main}）无法连接到辅助服务器（{backup}）的 SSH 端口 22。请在辅助服务器前面的每个防火墙中（例如托管服务商的防火墙）允许来自 {main} 的 TCP 端口 22 传入连接。会自动重新检查。', // 41ed4183
    'setup.v5.inspection.ssh_host_key_mismatch': '等待所有者处理：主 DNS 服务器已连接到 {backup} 的 SSH 端口 22，但它以不同于辅助服务器的服务器密钥作出响应。请检查 {backup} 是否确实是辅助服务器的地址，以及中间是否没有其他设备代其响应。会自动重新检查。', // 9ce0bac0
    'setup.v5.inspection.ssh_auth_refused': '等待所有者处理：位于 {backup} 的辅助服务器 SSH 拒绝了该检查的密钥。请在辅助服务器上用 sudo /opt/celikpanel/dns-owner-tools/dns-peer-enroll secondary-status（PowerDNS 请添加 --engine pdns）和 SSH 日志进行检查。会自动重新检查。', // f95934c1
    'setup.v5.inspection.ssh_credential': '等待中：主 DNS 服务器无法读取自己用于该检查的密钥。由其所有者在那里查看 CelikPanel Agent 日志（sudo journalctl -u celikpanel-agent | grep "peer inspection"）。会自动重新检查。', // 148ca293
    'setup.v5.inspection.side.main': '主 DNS', // d4106f1c
    'setup.v5.inspection.side.backup': '辅助 DNS', // 0ffde6d4
    'setup.v5.join.title': '加入现有服务器', // a8b221c1
    'setup.v5.join.help': '请在第一台服务器上打开其设置页面并创建加入代码。在此处输入它的地址和该代码。主域名、DNS 服务器及其名称随后会来自那台服务器；您在此处只选择此服务器自己的角色和名称。', // 790ef42b
    'setup.v6.kind.title': '此服务器将作为什么？', // 911f4f48
    'setup.v6.kind.first': '第一台服务器', // 89bf53bc
    'setup.v6.kind.first.help': '全新设置请选择此项，无论您将使用一台还是多台服务器。您将在此处输入您的主域名。', // 82f0e13b
    'setup.v6.kind.join': '加入现有服务器', // a8b221c1
    'setup.v6.kind.join.help': '如果第一台服务器已设置完成并显示加入代码，请选择此项。此服务器随后会从它那里获取主域名。', // eac4d714
    'setup.v6.kind.pick': '请选择一项以继续。', // 293f6178
    'setup.v6.kind.checking': '尚无法读取此服务器的连接状态，因此暂不提供加入功能。未更改任何内容。请重试；如果一直失败，请重新加载页面。', // 66554729
    'setup.v5.join.address': '第一台服务器的地址', // 4db59c32
    'setup.v5.join.addressHelp': '请包含端口，与其设置页面上显示的完全一致，例如 https://203.0.113.10:1923（在 alpha.114 之前安装的服务器使用 :2083）。', // f18ea5d8
    'setup.v5.join.code': '加入代码', // ebc122ef
    'setup.v5.join.codeHelp': '24个字符；连字符可省略。', // 6cc9ab16
    'setup.v5.join.submit': '加入', // fd30fe68
    'setup.v5.join.retry': '重试', // d8b8392e
    'setup.v5.join.joining': '正在加入…', // 6bbb89ee
    'setup.v5.join.invalid': '请输入第一台服务器的地址（包含端口）及其24个字符的代码。', // 827b59c4
    'setup.v5.join.running': '此服务器的设置正在运行；服务器须在其设置开始之前加入。', // fba33688
    'setup.v5.join.failed': '无法从此页面发送加入请求。未更改任何内容；请重试。', // 838c4a81
    'setup.v5.join.detected': '在此处看到的此服务器的公网 IPv4 地址：{ip}。第一台服务器会检查加入请求是否来自该地址。', // 13a4f2d9
    'setup.v5.join.noPublic': '此服务器自己的地址（{ip}）不是公网地址，因此第一台服务器不会看到加入请求来自该地址。', // c16b0846
    'setup.v5.join.publicIPv4': '此服务器的公网 IPv4 地址', // ecdf1729
    'setup.v5.join.publicIPv4Help': '在使用 1:1 NAT 的云上，服务器的网卡使用私有地址。请输入提供商为此服务器显示的公网 IPv4 地址，并在面板的环境变量中将 CELIKPANEL_SERVER_IP 设置为该地址，以便 DNS 步骤也使用它。', // 4f66af46
    'setup.v5.join.publicInvalid': '请按提供商所示输入此服务器的公网 IPv4 地址。', // 2add181d
    'setup.v5.join.publicRequired': '此服务器自己的地址不是公网地址（例如位于 1:1 NAT 之后），因此未发送任何内容。请按提供商所示输入其公网 IPv4 地址，然后重新加入。', // efe5a9e0
    'setup.v5.join.draftRetry': '此服务器已加入第一台服务器，但其回答尚未能在此处保存。请点击“重试”：不会重复加入，只会应用其回答。', // 07b9b7d2
    'setup.v5.join.state.unknown': '未收到第一台服务器的响应。请重试：只会重复同一次加入，绝不会进行第二次。', // 61f70cbd
    'setup.v5.join.state.unreachable': '无法通过此地址连接到第一台服务器。未发送任何内容，代码仍未使用。请检查该地址以及第一台服务器是否正在运行，然后重试。', // fd18f580
    'setup.v5.join.state.wrongServer': '此地址上的服务器不是该代码所属的服务器，因此未发送任何内容。请在第一台服务器的设置页面上核对地址。', // ba6127a3
    'setup.v5.join.refused.server_setup_join_code_wrong': '代码不正确（从此地址最多可输错5次；总共还剩{left}次）。请在第一台服务器的设置页面上核对。', // 75fc3c72
    'setup.v5.join.refused.server_setup_join_code_used': '此代码已被使用。请在第一台服务器上创建新代码。', // 95dda70b
    'setup.v5.join.refused.server_setup_join_code_expired': '此代码已过期。请在第一台服务器上创建新代码。', // 8b111ebd
    'setup.v5.join.refused.server_setup_join_code_exhausted': '此代码输错次数过多。请在第一台服务器上创建新代码。', // 214479ed
    'setup.v5.join.refused.server_setup_join_code_unavailable': '第一台服务器没有加入代码。请在其设置页面上创建一个。', // 79bfa197
    'setup.v5.join.refused.server_setup_join_source_mismatch': '该请求并非来自此服务器自己的地址。请不经代理，直接从此服务器加入。', // ed56c62a
    'setup.v5.join.refused.server_setup_join_not_waiting': '第一台服务器的设置没有在等待服务器加入，或在创建代码后已更改。请在那里创建新代码。', // 9c9512de
    'setup.v5.join.refused.server_setup_join_rate_limited': '短时间内尝试次数过多。请等待一分钟，然后重试。', // b2fd600e
    'setup.v5.join.refused.server_setup_join_pdns_untested_system': '此设置使用 PowerDNS 提供 DNS，而 PowerDNS 尚未在此服务器的系统上测试过，因此此服务器无法加入。未更改任何内容，代码仍然有效。请在第一台服务器上选择“查看修订后的方案”，并为 DNS 选择 BIND；或从 Debian 13、Ubuntu 24.04 或 Ubuntu 26.04 服务器加入。', // 64440668
    'setup.v5.join.refused.server_setup_join_same_server': '这就是第一台服务器本身。请从需要加入的服务器上加入。', // 8f62484c
    'setup.v5.join.refused.server_setup_join_certificate_unavailable': '第一台服务器没有在其 IP 地址上提供自己的有效证书，因此无法通过代码配对。由其所有者恢复该证书并重启其面板；然后请重新加入。', // b5483a46
    'setup.v5.join.refused.server_setup_join_address_not_public': '此服务器的地址不是公网服务器地址，因此无法加入。', // 47ee62f8
    'setup.v5.join.refused.server_setup_peer_version_incompatible': '两个面板运行的版本无法相互加入。请在较旧面板自己的更新页面（“设置 → 更新”）中更新它，然后重试。', // 359143b2
    'setup.v5.join.refused.other': '第一台服务器拒绝了加入（{code}）。', // 7a855b82
    'setup.v5.joined.title': '已加入第一台服务器', // 93b419bc
    'setup.v5.joined.help': '以下回答来自第一台服务器 {server}（{ip}），并保持不变：主域名 {domain}；主 DNS 服务器：{main}；域名服务器 {ns1} 和 {ns2}。', // c5e819a8
    'setup.v5.joined.mainFirst': '第一台服务器', // b801cf24
    'setup.v5.joined.mainThis': '此服务器', // 98bf14a4
    'setup.v5.joined.imported': '第一台服务器为 {domain} 准备的{count}条记录会写入此服务器的区域。', // 1cdd8523
    'setup.v5.joined.firstServer': '第一台服务器', // b801cf24
    'setup.v5.dns.main.title': '主 DNS 服务器', // 4dd66a64
    'setup.v5.dns.main.this': '此服务器', // 524e9b69
    'setup.v5.dns.main.thisHelp': 'ns1 是此服务器；将加入的服务器会成为辅助 DNS 服务器。', // c2ea1d80
    'setup.v5.dns.main.second': '将加入的服务器', // e48070ca
    'setup.v5.dns.main.secondHelp': '此服务器会准备列表，并在将加入的服务器加入之前不安装任何 DNS 程序。之后由那台服务器保存列表，此服务器则作为辅助 DNS 服务器安装；ns1 是那台服务器。', // 15d84db5
    'setup.v5.dns.mainName': '主 DNS 服务器的名称（ns1）', // 603ab3bf
    'setup.v5.dns.backupName': '辅助 DNS 服务器的名称（ns2）', // 50c824a5
    'setup.v5.dns.second.title': '将加入的服务器 · 尚未连接', // 9210c635
    'setup.v5.dns.second.help': '此服务器的设置开始后，它的地址和名称会随加入代码一起提供。此处无需输入任何内容。', // caae3a2c
    'setup.v5.dns.standalone.title': '由此服务器管理该域名的 DNS', // d93d6af9
    'setup.v5.dns.standalone.help': '两个域名服务器名称都指向此服务器；没有辅助 DNS 服务器。', // 91a2f22a
    'setup.v5.dns.standalone.ns1': '第一个域名服务器名称（ns1）', // 3f7f2f25
    'setup.v5.dns.standalone.ns2': '第二个域名服务器名称（ns2）', // 91d155d9
    'setup.v5.dns.standalone.choice': '在此服务器上', // eaed033c
    'setup.v5.dns.joined.help': '此服务器是 {domain} 的{role}。名称和第一台服务器的详情来自加入过程；请选择此服务器的 DNS 程序。', // b0b18a33
    'setup.v5.dns.joined.roleMain': '主 DNS 服务器', // 1f7a93cc
    'setup.v5.dns.joined.roleBackup': '辅助 DNS 服务器', // 04be7d8c
    'setup.v5.review.second': '将加入的服务器 · 尚未连接：此设置开始后，它会用代码加入；届时会添加其地址和名称。', // 4f9cc0eb
    'setup.v5.review.joined': '已加入第一台服务器 {server}（{ip}）；此设置开始时，会将此服务器的名称发送给它。', // 45863178
    'setup.v5.peerSetup.title': '{server} 尚未完成其设置', // 620d17f3
    'setup.v5.peerSetup.titleUnnamed': '已加入的服务器尚未完成其设置', // 9a0462ca
    'setup.v5.peerSetup.why': '此服务器已可提供自己的服务。在已加入的服务器报告其设置就绪之前，它会保持设置连接打开，以便那台服务器仍可完成设置或重试失败的步骤。', // 76bca5c3
    'setup.v5.peerSetup.who': '由您在 {server} 上处理', // a3cd0942
    'setup.v5.peerSetup.next': '请在 {server} 上打开设置并在那里完成，或重试它指出的步骤。', // af7c8ccd
    'setup.v5.peerSetup.then': '两台服务器都已就绪；随后此服务器会自动结束设置连接。', // 7d02484d
    'setup.v5.peerSetup.ready': '两台服务器都已就绪：{server} 已报告其设置完成，设置连接已结束。', // 379e8791
    'setup.v5.peerSetup.reporting': '此服务器已就绪，但尚未告知主 DNS 服务器；在此之前，此服务器会保留设置连接中自己的一端，并会自动重新报告。如果主服务器只是短暂离线，则无需任何人处理；否则请检查主 DNS 服务器的面板是否正在运行。', // b00a1e9d
    'setup.v5.peerSetup.retired': '此服务器已停止等待 {server} 并结束了设置连接。', // 93eb1c9a
    'setup.v5.peerSetup.stop': '停止等待已加入的服务器', // c97148f2
    'setup.v5.peerSetup.stopHelp': '这会立即结束设置连接。如果 {server} 尚未完成其设置，之后它将无法再与此服务器一起完成。请仅在该服务器不会完成设置时执行此操作，例如它已被移除。此服务器上的其他内容不会改变。', // b3d69d45
    'setup.v5.peerSetup.stopConfirm': '结束设置连接', // 10db04a3
    'setup.v5.peerSetup.keepWaiting': '继续等待', // b9ad2e4e
    'setup.v5.peerSetup.stopFailed': '暂时无法结束设置连接。请重新读取此页面；未更改任何内容。', // 6c80e83a
    'setup.v5.card.title': '将加入的服务器使用代码加入', // 5d6019f5
    'setup.v5.card.why': '此服务器的设置正在等待将加入的服务器：其地址和名称会随加入一起提供。', // 90c206cf
    'setup.v5.card.who': '由您在将加入的服务器的设置页面上处理', // abb34418
    'setup.v5.card.next': '请在此处创建代码。在将加入的服务器上选择“加入现有服务器”，并输入此服务器的地址和该代码。', // 3acd4311
    'setup.v5.card.then': '已加入的服务器加入并开始其设置后，此处的设置会自动继续。', // 62e1b969
    'setup.v5.card.create': '创建加入代码', // 391f22d2
    'setup.v5.card.createAgain': '创建新代码', // dae5fe23
    'setup.v5.card.creating': '正在创建…', // c79ed949
    'setup.v5.card.address': '此服务器的地址', // 209aee90
    'setup.v5.card.code': '加入代码', // ebc122ef
    'setup.v5.card.expires': '有效期至 {time}。输错次数：每个地址最多5次，总共还剩{left}次。代码只能使用一次。', // 7ab50f7d
    'setup.v5.card.shownOnce': '代码只在此刻显示。如果丢失，请创建新代码；旧代码会失效。', // 1998320c
    'setup.v5.card.active': '有一个代码在 {time} 之前有效（输错次数：每个地址最多5次，总共还剩{left}次）。代码仅在创建时显示；如需再次使用，请创建新代码。', // 0eb80113
    'setup.v5.card.joined': '已加入：{server}（{ip}）。正在等待其设置开始；它会将其名称发送到此处。', // 798e150a
    'setup.v5.card.named': '已加入：{server}（{ip}），面板 {panel}。设置在此处继续。', // ef3f5fad
    'setup.v5.card.namedMail': '已加入：{server}（{ip}），面板 {panel}，邮件 {mail}。设置在此处继续。', // 8b4280fa
    'setup.v5.card.second': '已加入的服务器', // 983e01c3
    'setup.v5.card.readFailed': '暂时无法读取加入状态；会自动重新读取。', // bf6bf690
    'setup.v5.card.error.server_setup_join_not_waiting': '只有在此设置等待服务器加入时才能创建代码。', // ade8df14
    'setup.v5.card.error.server_setup_join_bound': '已有一台服务器加入此设置；不需要代码。', // b3884a29
    'setup.v5.card.error.server_setup_join_reopen_required': '此次设置运行已使用已加入的服务器之前的回答。请重新打开此服务器的方案并再次启动，然后在此处创建新代码。', // 71e03591
    'setup.v5.card.error.server_setup_join_finished': '此服务器的设置已与一台已加入的服务器一起完成。此版本不支持在设置完成后再次加入服务器。', // 7ba60594
    'setup.v5.card.error.server_setup_join_certificate_unavailable': '此面板没有在其 IP 地址上提供自己的有效证书（其自签名面板证书缺失、损坏或已过期），而将加入的服务器正是检查该密钥，因此无法通过代码配对。由服务器所有者恢复面板自己的证书（面板 tls 文件夹中的 panel.crt 和 panel.key，例如从备份中恢复）并重启面板；然后请重试。', // 09d2a96c
    'setup.v5.card.error.other': '无法创建代码。未更改任何内容；请重试。', // 5eedfe3a
    'setup.v5.blocker.extensionNeedsSecond': '此更改也涉及已加入的服务器：它已获得此服务器的共同回答、名称和邮件选择，而此版本不支持在配对后更改它们。由您（服务器所有者）保持共同回答不变，只更改仅由此服务器使用的内容，或重新设置两台服务器。', // 629be706
    'setup.v5.blocker.answersChanged': '共同回答（主域名、DNS 服务器、域名服务器名称）必须与第一台服务器提供的一致。如需更改，请更改第一台服务器的方案并重新加入。', // 0966f362
    'setup.kind.peer_join': '服务器使用代码加入', // 21c729d5
    'setup.kind.peer_names': '将此服务器的名称发送到第一台服务器', // da00bf47
    'setup.v5.wait.server_setup_peer_join_waiting': '正在等待将加入的服务器。请在此页面上创建加入代码，并在那台服务器上输入。', // b13c8df2
    'setup.v5.wait.server_setup_peer_names_waiting': '已加入的服务器已用代码连接。正在等待其设置开始，届时会将其名称发送到此处。', // 6f5f69a7
    'setup.v5.wait.server_setup_peer_join_changed': '服务器加入后，回答发生了更改（在此服务器上或已加入的服务器上）。请在此处创建新的加入代码，并在已加入的服务器上输入；之后设置会自动继续。', // 9c6061fb
    'setup.v5.wait.server_setup_peer_join_reopen_required': '此次设置运行使用已加入的服务器的回答后，这些回答又发生了更改。请重新打开此服务器的方案并再次启动，然后在此处创建新的加入代码，并在已加入的服务器上输入。', // 13fe2d84
    'setup.v5.wait.server_setup_peer_names_clash': '无法将用代码加入的服务器的名称添加到区域（见详情）。请在该服务器的方案中更改它们，或在“域名”中更改有冲突的记录。', // e2d34658
    'setup.v5.wait.server_setup_peer_zone_overlap': '主域名的区域目前无法接收用代码加入的服务器的名称：托管在此服务器上的另一个 DNS 区域位于它的内部或包含它。这与那台服务器的名称无关。由谁处理：此服务器的管理员。下一步：在“域名”中查看该区域；该区域不再重叠后，设置会自动继续。', // f2308212
    'setup.v5.wait.server_setup_peer_names_outside_domain': '用代码加入的服务器的名称不在主域名之下。请在该服务器的方案中更改它们。', // 394bc154
    'setup.v5.wait.server_setup_peer_names_invalid': '用代码加入的服务器发送了此服务器无法使用的名称。请重新查看该服务器的方案。', // c6b5356b
    'setup.v5.wait.server_setup_peer_mail_both': '创建加入代码的服务器已在接收主域名的邮件（加入时已将该回答提供给此服务器），而一个域名只能有一个邮件接收方。由您（服务器所有者）从此服务器的方案中移除邮件组件；或者，如需改为在此处接收邮件，请在那台服务器上移除邮件并重新加入；然后重新查看此方案。', // 9cc56c34
    'setup.v5.wait.server_setup_peer_names_unreachable': '无法连接到创建加入代码的服务器，因此无法发送此服务器的名称。请检查它是否正在运行；设置会自动重新询问。', // f81d824f
    'setup.v5.wait.server_setup_peer_names_unknown': '未收到创建加入代码的服务器的响应。设置会再次发送相同的名称；任何内容都不会执行两次。', // fadca1f5
    'setup.v5.wait.server_setup_join_certificate_unavailable': '此面板没有在其 IP 地址上提供自己的有效证书（其自签名面板证书缺失、损坏或已过期），而将加入的服务器正是检查该密钥，因此无法通过代码配对。由服务器所有者恢复面板自己的证书（面板 tls 文件夹中的 panel.crt 和 panel.key，例如从备份中恢复）并重启面板；然后请重试。', // 09d2a96c
    'setup.v5.wait.server_setup_completion_plan_changed': '此服务器已保存的回答与此次设置运行的方案不再一致，因此未将设置标记为已完成。请在此页面上重新查看方案；设置会自动重新检查。', // a8086603
    'setup.v5.wait.server_setup_completion_waiting': '所有设置步骤都已结束；设置在标记为已完成之前正在等待最终检查。使用两台服务器时，这通常是配对服务器仍在完成自己的设置。除非持续如此，否则无需在此处进行任何操作；设置会自动重新检查。', // 33472ab7
    'setup.v5.wait.server_setup_completion_unknown': '无法检查设置是否已完成：无法读取其方案或用代码加入的服务器的绑定。无需在此处进行任何操作；设置会自动重新检查。', // da7131e9
    'setup.v5.wait.server_setup_peer_link_revoked': '两台服务器之间的设置连接已结束（一方的设置已完成、所有者停止了等待，或重新运行了设置），因此不会再通过它发送任何内容。请在创建先前代码的服务器上创建新的加入代码（如果就是此服务器，则在此页面上创建），并在将加入的服务器上于其设置的第一步中输入；重新启动设置后，设置会继续。', // 3eef2042
    'setup.v5.wait.server_setup_peer_link_missing': '此服务器已不再加入到创建加入代码的服务器。请从设置的第一步重新加入，然后查看方案。', // d8104df0
    'setup.v5.wait.server_setup_peer_names_bound': '创建加入代码的服务器的设置已在使用此服务器之前的名称。请保留这些名称，或重新打开该服务器的方案。', // 3d2c16a2
    'setup.v5.wait.server_setup_peer_names_changed': '创建加入代码的服务器已在使用此服务器之前的回答。请在那里创建新的加入代码，在此处的加入步骤中输入，然后重新查看并启动此方案；之后设置会以这些回答继续。', // 50873573
    'setup.v5.wait.server_setup_peer_ready_unreachable': '此服务器已就绪，但尚未能告知主 DNS 服务器（无法连接到它，或其响应已丢失）。如果它只是短暂离线，则无需任何操作；否则请检查主 DNS 服务器的面板是否正在运行。此服务器会自动重新报告。', // 0cb1fa29
    'setup.v5.wait.server_setup_peer_ready_identity_changed': '主 DNS 服务器以不同于此服务器加入时的标识（TLS 密钥）作出响应，因此未发送任何内容。这是经确认的状态，不是网络问题。由您（服务器所有者）在主 DNS 服务器上创建新的加入代码，并重新加入此服务器。', // f6f16f29
    'setup.v5.wait.server_setup_peer_ready_refused': '主 DNS 服务器未接受此服务器关于其设置已就绪的报告，尽管此服务器已就绪。由您（服务器所有者）在主 DNS 服务器上打开设置；如果它仍在等待此服务器，请在那里选择“停止等待已加入的服务器”。此服务器会自动重新报告。', // 691f8993
    'setup.v5.wait.server_setup_plan_changed_by_rejoin': '此次运行使用已加入的服务器之前的加入后，它又用新代码重新连接到此设置，因此此次运行已停止。已完成的服务器更改会保留。由您（服务器所有者）在此处选择“查看修订后的方案”；之后设置会按修订后的方案以新的加入继续。', // 6e6b8bdd
    'setup.v5.wait.server_setup_host_starting': '此服务器仍在启动（systemd 尚未报告其就绪，或 CelikPanel Agent 尚未响应），因此 CelikPanel 无法访问该主机。未启动任何新操作；服务器启动完成后，设置会重新检查此步骤已保存的操作并继续。无需任何人处理。', // 00cdc84e
    'setup.v5.wait.server_setup_host_not_started': '此服务器仍未完成启动：systemd 已连续超过10分钟报告其正在启动，因此 CelikPanel 未运行此步骤。由您（服务器所有者）在此服务器上运行 systemctl is-system-running 和 systemctl --failed，并解决阻碍启动完成的问题；然后选择“查看修订后的方案”。', // 39cba02c
    'setup.v5.wait.server_setup_panel_busy': 'CelikPanel 自己的数据库暂时忙于另一项任务，因此此步骤刚才无法保存进度。这不是服务器的问题，也不是此步骤所设置的软件的问题。设置会在几秒钟内使用已保存的操作自动重试同一步骤，因此任何内容都不会启动两次。无需任何人处理。', // a2340807
    'setup.v5.wait.server_setup_panel_stayed_busy': 'CelikPanel 自己的数据库持续繁忙约十分钟，因此设置停止了此步骤，而不是猜测其结果。由您（服务器所有者）在此服务器上运行 sudo systemctl restart celikpanel-panel（它只重启面板；网站、邮件和 DNS 继续运行），然后选择“查看修订后的方案”；已完成的步骤会保留。如果再次出现，sudo journalctl -u celikpanel-panel -n 100 会显示是什么使数据库繁忙。', // ff1e1f11
    'setup.v5.wait.server_setup_pdns_untested_system': 'PowerDNS 尚未在此服务器的系统上测试过，因此设置未安装它，也未更改任何内容。由您（服务器所有者）选择“查看修订后的方案”，并为此服务器的 DNS 选择 BIND；之后设置会按新方案继续。', // 861ea3f9
    'setup.v5.wait.server_setup_host_busy': '此服务器上正在进行另一项更改（例如正在从“组件”安装某个组件，或软件包管理器正忙），因此此步骤正在等待，未启动任何操作。无需任何人处理：另一项更改完成后，设置会自动继续此步骤。', // cd2f3dc4
    'setup.v5.wait.server_setup_host_stayed_busy': '此服务器持续繁忙超过30分钟，因此此步骤无法启动，也未安装任何内容。由您（服务器所有者）完成或停止此服务器上的另一项更改（如已知，详情会指出它）；然后选择“查看修订后的方案”。', // 1cc6fb01
    'setup.v5.wait.service_operation_rerun_host_busy': '此步骤曾被中断，面板重新启动后，由于服务器持续繁忙（软件包管理器或另一项更改），无法再次运行；其第一次运行做了什么尚不清楚。由您（服务器所有者）完成或停止此服务器上的另一项更改，然后选择“查看修订后的方案”；已完成的步骤会保留。', // 9a104cad
    'setup.v5.wait.mail_tls_sync_host_busy': '邮件服务器已安装，但由于此服务器上正在进行另一项更改，无法设置其证书。未更改其他任何内容。由您（服务器所有者）在另一项更改完成后选择“查看修订后的方案”；已安装的邮件服务器会保留。', // 847eb4a5
    'setup.v5.wait.server_setup_agent_not_answering': '此服务器上的 CelikPanel Agent 已超过10分钟没有响应，因此 CelikPanel 无法访问该主机，也未运行此步骤。由您（服务器所有者）在此服务器上运行 sudo systemctl status celikpanel-agent；如果已停止，则运行 sudo systemctl start celikpanel-agent；然后选择“查看修订后的方案”。', // b105adee
    'setup.v5.wait.server_setup_distribution_updates_changed': '查看方案后出现了新的发行版更新，因此未安装任何内容。由您（服务器所有者）在下方选择“查看更新”并确认；之后设置会从此步骤继续，已完成的内容不会重复执行。', // 5c6e0a09
    'setup.v5.wait.server_setup_distribution_updates_unread': 'CelikPanel 无法读取安装此组件还会更新哪些发行版软件包，因此未安装任何内容。暂时无需任何人处理：设置会自动重新询问；您也可以在下方选择“查看更新”，立即读取并确认它们；之后设置会从此步骤继续。', // 3740e04c
    'setup.v5.wait.server_setup_peer_names_final': '创建加入代码的服务器已使用此服务器之前的回答完成设置。此版本不支持在设置完成后更改它们；请在此方案中保留之前的回答。', // c7c99b06
    'setup.v5.wait.server_setup_peer_version_incompatible': '两个面板运行的版本无法协同工作。由您在较旧面板自己的更新页面（“设置 → 更新”）中更新它；之后设置会自动重新询问。', // 3531382b
    'setup.v5.wait.other': '正在等待加入中的服务器（{code}）。设置会自动重新询问。', // 9de86ee3
    'setup.v7.site.title': '{domain} 的网站是否将放在此服务器上？', // 1e8af709
    'setup.v7.site.here': '是，在此处托管', // c3ee8540
    'setup.v7.site.here.tag': '推荐', // d70604e8
    'setup.v7.site.here.help': '设置完成后，{domain} 和 www.{domain} 会从此服务器打开，并由免费的 Let’s Encrypt 证书保护。', // 90347c07
    'setup.v7.site.elsewhere': '否，其网站在别处', // cca1b989
    'setup.v7.site.elsewhere.help': '{domain} 只会在此处保存其 DNS 记录；其网站在别处。您可以稍后通过“托管网站”添加该网站。', // aad84378
    'setup.v7.review.siteHere': '{domain} 和 www.{domain}：设置会在最后一步于此服务器上创建该网站，并附带免费证书。该域名指向您的域名服务器后，网站即可打开。', // 70c516b6
    'setup.v7.review.siteElsewhere': '{domain} 和 www.{domain} 不会从此服务器打开：此处只保存它们的 DNS 记录，而您没有为它们导入地址。如果该网站在别处运行，请在“现有记录”中导入其地址，否则域名服务器的更改生效后，网站将无法打开。', // 941ada52
    'setup.kind.main_site': '创建网站 {target} 及其证书', // eafca1bc
    'setup.kind.infrastructure_dns': '准备服务器地址的 DNS 记录：{target}', // 2da8569c
    'setup.kind.access_dns': '在签发证书之前确认公共 DNS：{target}', // c4f8a8f6
    'setup.kind.database_tool': '启用 CelikDBManager，以便在浏览器中管理数据库（它在端口 1925 上监听；您可以在“组件”中将其停用）', // 4f04474e
    'setup.v7.ready.tasksOne': '{server} 已就绪，还有1件事需要您处理', // 5f67f016
    'setup.v7.ready.tasksMany': '{server} 已就绪，还有{count}件事需要您处理', // eb7ee42e
    'setup.v7.ready.tasksHelp': '设置已完成，各项服务正在运行。以下事项由您处理；每项都说明了该做什么以及在哪里做。', // f68af796
    'setup.v7.site.done': '{domain} 和 www.{domain} 是此服务器上的网站，由证书保护。', // 3bbf9077
    'setup.v7.site.certPending': '网站 {domain} 已创建，但其证书尚未能签发：{reason} 在 {domain} 可以从此服务器打开后，请在该域名的 SSL/TLS 页面申请证书。', // 97428e7d
    'setup.v7.site.certWaitingOwner': '{domain} 的证书已签发，但该网站的配置文件由您自己管理，尚未使用该证书。SSL/TLS 页面会说明需要更改什么。', // dbb66c9e
    'setup.v7.site.failed': '无法创建网站 {domain}：{reason} 解决该问题后，请通过“托管网站”添加它。', // f562f5df
    'setup.v7.site.dnsOnly': '{domain} 已存在于此处，但没有网站，因此设置将其保持原样。请打开该域名以添加托管。', // 522b4695
    'setup.v7.site.reasonUnknown': '未说明原因。', // 662a3270
    'setup.v7.task.registrar': '请在您注册 {domain} 的公司处将其指向您的域名服务器：{servers}。在此之前，{domain} 及其下的名称不会从这些服务器打开。', // 693990f8
    'setup.v7.task.webmailAddress': '网页邮箱已安装，但尚无自己的地址，因此邮箱无法在浏览器中打开它。请在网页邮箱设置中为其指定一个地址，那里会给出建议名称；在此期间邮件应用可以正常使用。', // b98002be
    'setup.v7.action.ssl': '打开 SSL/TLS', // c2ec553f
    'setup.v7.action.domain': '打开域名', // 840b4fd9
    'setup.v7.action.dns': '打开 DNS 页面', // 53f6ae5d
    'setup.v7.action.components': '打开组件', // 6e8e28b3
    'setup.v7.dbtool.on': '已启用 CelikDBManager，以便在浏览器中管理您的数据库。它在端口 1925 上监听；您可以在“组件”中将其停用。', // 678350b8
    'setup.v7.dbtool.onNotReady': '已启用 CelikDBManager，但尚无法访问它。“组件”会显示原因以及该怎么做；您也可以在那里将其停用。', // 5cfd40a2
    'setup.v7.dbtool.off': 'CelikDBManager 已停用；数据库引擎已安装。{reason}', // 9eb2fa74
    'setup.v7.dbtool.turnOn': '请在“组件”中启用它。', // 570f9586
    'setup.v7.dbtool.unknown': '数据库引擎已安装。尚不清楚是否已启用 CelikDBManager；“组件”会显示其状态并可将其启用。', // cbaa058c
    'setup.v7.purpose.mail': '您来到此处是为了向此服务器添加邮件；只有邮件步骤会改变。', // 2472205e
    'setup.v7.purpose.dkim': '您来到此处是为了创建邮件的签名密钥（DKIM）；只有邮件步骤会改变。', // ced44be1
    'setup.v7.purpose.back': '返回之前的页面', // 1575857b
    'setup.v7.engine.fixed': 'DNS 程序：{engine}，已在运行；不会在此处更改。', // 4c54bc02
    'svc.mailSetup.title': '安装 {name}', // 15d27e18
    'svc.mailSetup.titleDKIM': '创建邮件签名密钥（DKIM）', // a72a1f08
    'svc.mailSetup.intro': '在此窗口中将邮件添加到此服务器已完成的设置。不会询问或更改设置中的其他任何内容。', // cbb0b7fe
    'svc.mailSetup.hostname': '邮件主机名', // fcb082d8
    'svc.mailSetup.hostnameHelp': '邮件客户端连接时使用的名称，例如 {proposal}。设置会将其指向此服务器。', // bb3721f7
    'svc.mailSetup.hostnameJoined': '{first} 是第一台服务器的邮件名称，并继续用于 {domain}。此服务器的邮件使用自己的名称，例如 {proposal}。', // 37b59796
    'svc.mailSetup.hostnameTaken': '{name} 已被第一台服务器或您的域名服务器使用。请使用其他名称，例如 {proposal}。', // 32b20e26
    'svc.mailSetup.hostnameInvalid': '请输入完整的名称，例如 {proposal}。', // d9adca0a
    'svc.mailSetup.hostnameFixed': '邮件主机名：{name}', // 4c2d351d
    'svc.mailSetup.review': '显示步骤', // 450a5922
    'svc.mailSetup.reading': '正在读取设置将执行的内容。尚未更改任何内容。', // e5f14233
    'svc.mailSetup.stepsTitle': '将依次执行的内容', // cb952fe6
    'svc.mailSetup.blocked': '以下步骤尚无法开始：', // ed0b9264
    'svc.mailSetup.confirm': '我已阅读这些步骤。立即开始。', // 2b8504c0
    'svc.mailSetup.start': '启动', // e4bb9f1e
    'svc.mailSetup.running': '正在安装邮件。您可以关闭此窗口；工作会继续进行，此页面会再次显示它。', // 1563db1c
    'svc.mailSetup.done': '邮件已安装，并由 {host} 保护。', // 47cff309
    'svc.mailSetup.doneDKIM': '邮件步骤已完成。DNS 页面会显示签名密钥及其记录。', // fa6e84a4
    'svc.mailSetup.failed': '邮件安装已停止。', // 07bb409b
    'svc.mailSetup.failedNext': '不会再启动任何操作。请打开服务器设置，查看原因并更改方案；或者停止，并让服务器保持此窗口打开之前的状态。', // 328be619
    'svc.mailSetup.stop': '停止并让服务器保持原状', // 9c60d371
    'svc.mailSetup.openSetup': '打开服务器设置', // e12c8aa4
    'svc.mailSetup.readFailed': '无法读取这些步骤，因此未更改任何内容。请重试。', // 21b01f20
    'svc.mailSetup.busy': '此服务器上正在进行另一次设置运行。请等待其完成，然后重试。', // 5210563f
    'svc.mailSetup.unknown': '未收到服务器的响应。此窗口会重新读取状态；任何内容都不会启动两次。', // b43ad0ee
    'svc.mailSetup.close': '关闭', // 7d9eb7ac
    'svc.mailSetup.checkAgain': '重新检查', // fb7099ad
    'setup.v8.names.mailHelpOwn': '邮件需要自己的名称，该名称由此服务器的面板名称构成（例如面板 boston.{domain} 对应 mail.boston.{domain}）。', // c592442c
    'setup.guide.certificateRequesting': '正在为 {domain} 申请证书。无需任何人处理；这最多需要几分钟。', // fa7cd89d
    'setup.guide.certificate.unresolved': '证书颁发机构发现 {domain} 在公共 DNS 中不存在或没有地址。由您（服务器所有者）在管理该域名 DNS 的地方将 {domain} 指向此服务器（{ip}），等待其可以解析，然后选择“查看修订后的方案”。', // e6f1bee2
    'setup.guide.certificate.elsewhere': '{domain} 指向 {seen}，而不是此服务器（{ip}），因此证书颁发机构检查的是另一台服务器。由您（服务器所有者）在管理该域名 DNS 的地方将 {domain} 的记录更改为 {ip}，等待其可以解析，然后选择“查看修订后的方案”。', // 7967a899
    'setup.guide.certificate.unresolvedProven': '证书颁发机构未找到 {domain} 的地址，尽管设置自己在不久前的检查中看到 {domain} 指向此服务器（{ip}）。证书颁发机构会自行查询该域名的域名服务器，其中某一台可能尚未提供此记录。由您（服务器所有者）或管理该域名 DNS 的人员确保该域名的每台域名服务器对 {domain} 都返回 {ip}，等待几分钟，然后选择“查看修订后的方案”。', // d4ebfec1
    'setup.guide.certificate.elsewhereProven': '证书颁发机构为 {domain} 访问到的是 {seen}，尽管设置自己在不久前的检查中看到 {domain} 只指向此服务器（{ip}）。证书颁发机构会自行查询该域名的域名服务器，其中某一台可能仍在提供另一个地址。由您（服务器所有者）或管理该域名 DNS 的人员确保该域名的每台域名服务器对 {domain} 都只返回 {ip}，等待几分钟，然后选择“查看修订后的方案”。', // 005882fb
    'setup.guide.certificate.dns.caa_lookup': '证书颁发机构无法查询 {domain} 的 CAA 记录：该域名的域名服务器没有给出可用的响应。这并不是禁止签发证书的记录。由您（服务器所有者）或管理该域名 DNS 的人员确保该域名的每台域名服务器都响应 CAA 查询（空响应也可以），然后选择“查看修订后的方案”。', // 4c0f2dd7
    'setup.guide.certificate.dns.dnssec': '证书颁发机构无法验证 {domain} 的 DNSSEC 签名，因此不信任该域名的 DNS 响应。由您（服务器所有者）或管理该域名 DNS 的人员确保域名注册商处的 DS 记录与该区域当前的签名密钥一致；如果该区域未签名，则移除该 DS 记录；然后选择“查看修订后的方案”。', // c1599ff6
    'setup.guide.certificate.port80': '证书颁发机构已为 {domain} 访问到此服务器（{ip}），但无法在端口 80 上完成检查。由您（服务器所有者）确保互联网与此服务器之间没有任何设备（例如服务器提供商的防火墙）阻止端口 80，然后选择“查看修订后的方案”。', // 26b20d0d
    'setup.guide.certificate.challenge': '证书颁发机构已访问到 {domain} 的一个地址，但无法在那里的端口 80 上完成检查：该名称指向另一台服务器，或端口 80 在途中被阻止。由您（服务器所有者）检查这两点，然后选择“查看修订后的方案”。', // 2df5ac56
    'setup.guide.certificate.unreachable': '此服务器无法连接到证书颁发机构，因此未对 {domain} 进行任何检查。由您（管理员）检查此服务器能否向互联网建立 HTTPS 连接并解析名称，然后选择“查看修订后的方案”。', // c98e9712
    'setup.guide.certificate.refused.rate_limited': '证书颁发机构目前拒绝 {domain}：近期为其签发的证书或失败的尝试过多（其频率限制）。由您（服务器所有者）等待，该限制会在一小时到一周内自动解除，然后选择“查看修订后的方案”。', // ab30cbb5
    'setup.guide.certificate.refused.caa': '证书颁发机构拒绝了 {domain}：该域名的一条 CAA 记录不允许签发。由您（服务器所有者）在管理该域名 DNS 的地方移除该 CAA 记录，或在其中允许 letsencrypt.org，然后选择“查看修订后的方案”。', // bb827a88
    'setup.guide.certificate.refused.rejected_name': '证书颁发机构不为 {domain} 签发证书。由您（服务器所有者）在修订后的方案中为其指定一个公共域名下的名称。', // 882d96e5
    'setup.guide.certificate.refused.contact': '证书颁发机构拒绝了联系邮箱地址，即您的管理员账户的地址。由您（服务器所有者）将其更改为可用的地址，然后选择“查看修订后的方案”。', // e1ec88a6
    'setup.guide.certificate.refused.other': '证书颁发机构因设置无法识别的原因拒绝了 {domain} 的证书。由您（管理员）在此服务器上查看 /var/log/letsencrypt/letsencrypt.log 的末尾，然后选择“查看修订后的方案”。', // 1332f6d5
    'setup.guide.certificate.unknown': '设置无法判断为何未签发 {domain} 的证书；未发现该名称有已知问题。由您（管理员）在此服务器上查看 /var/log/letsencrypt/letsencrypt.log 的末尾，了解证书颁发机构的响应，然后选择“查看修订后的方案”。', // 43b3f727
    'setup.v5.wait.server_setup_dns_publisher_waiting': '正在等待主 DNS 服务器接受此服务器的发布连接。在其 DNS 服务器对就绪且其域名服务器在公共 DNS 中可见后，它就会接受；设置会自动重新询问。', // 5ab43c49
    'setup.v5.wait.server_setup_dns_publisher_local_waiting': '此辅助 DNS 服务器会等待，直到它提供主 DNS 服务器的列表，且两个域名服务器名称在公共 DNS 中都可见。设置会自动重新询问。', // 15498e49
    'setup.v5.wait.server_setup_peer_dkim_zone_waiting': '主 DNS 服务器尚未准备好主域名的区域。设置会自动重新发送此服务器的 DKIM 记录。', // 61a746ec
    'setup.v5.wait.server_setup_peer_dkim_publishing': '主 DNS 服务器已保存此服务器的 DKIM 记录，并正在发布它。设置会自动重新检查。', // 5a20cb26
    'setup.v5.wait.server_setup_peer_dkim_unreachable': '无法连接到主 DNS 服务器，因此无法发送此服务器的 DKIM 记录。设置会自动重新询问。', // b0f5347d
    'setup.v5.wait.server_setup_peer_dkim_unknown': '未收到主 DNS 服务器的响应。设置会再次发送同一条记录；任何内容都不会执行两次。', // b453221d
    'setup.v5.wait.server_setup_peer_dkim_removed': '设置为此服务器写入的 DKIM 记录已被主 DNS 服务器的所有者在那里移除，而所有者的删除会予以保留。由您（服务器所有者）在主 DNS 服务器的“域名”中自行重新添加该记录，或保持移除状态；后者意味着从此服务器发出的邮件不会为主域名签名。', // e98f4ad2
    'setup.v5.wait.server_setup_dns_publisher_refused': '主 DNS 服务器拒绝了此服务器的发布连接：其注册代码已过期、已被撤回或已被使用。请在主 DNS 服务器上创建新的加入代码，重新加入此服务器，然后重新查看此方案。', // c186ef14
    'setup.v5.wait.server_setup_peer_dkim_conflict': '主 DNS 服务器上此名称已有另一条并非由设置写入的 DKIM 记录。请在那里的“域名”中更改或移除它，然后重新查看此服务器的方案。', // 16446a56
    'setup.v5.wait.server_setup_peer_dkim_not_running': '主 DNS 服务器的设置未在运行。如果它即将开始，则无需在此处进行任何操作；否则请在主 DNS 服务器上启动或继续设置。此服务器会自动重新发送其 DKIM 记录。', // 9701e4dc
    'setup.v5.wait.server_setup_peer_dkim_not_bound': '主 DNS 服务器的设置尚未纳入此服务器；在获得此服务器的名称后就会纳入（如果它在加入步骤等待，请在那里检查）。设置会自动重新发送 DKIM 记录。', // 97fb3cdd
    'setup.v5.check.peerDKIM': '正在等待配对服务器的 DKIM 记录：该服务器的邮件设置完成后，会将其发送到此处。无需在此处进行任何操作；设置会自动重新检查。', // a5a16615
    'setup.v5.wait.server_setup_dns_publisher_peer_busy': '主 DNS 服务器 {server} 正忙、正在重启或正在完成自己的设置，因此尚未能接受此服务器的发布连接。无需任何人处理：设置会自动重新询问。', // 3413b245
    'setup.v5.wait.server_setup_dns_publisher_peer_license': '主 DNS 服务器 {server} 响应称其面板许可证未激活或无法检查，因此目前不接受任何连接。由其所有者在 {server} 上激活或续期许可证；之后设置会自动继续。', // 3df0685a
    'setup.v5.wait.server_setup_dns_publisher_peer_unexplained': '主 DNS 服务器 {server} 未接受此服务器的发布连接，也未说明原因。它重启或完成自己的设置期间会出现这种情况。暂时无需任何人处理：设置会自动重新询问，并在30分钟后说明需要检查什么。', // f2d60a03
    'setup.v5.wait.server_setup_dns_publisher_unconfirmed': '主 DNS 服务器 {server} 已连续30分钟拒绝此服务器的发布连接，且未说明原因。由您（服务器所有者）打开 {server} 的面板，检查其自身的设置是否已完成。如果已完成，请在那里创建新的加入代码，用它重新加入此服务器，然后重新查看此方案。', // d266a4aa
    'setup.v4.state.ok': '正确', // 15a596e3
    'setup.v4.state.notYet': '尚未', // 3b82aae1
    'setup.v4.state.waiting': '等待中', // 80cfa3e7
    'setup.v4.state.unknown': '无法检查', // 06ae5eb7
    'setup.v4.item.glue4': '{name} → {ip}（IP 记录，IPv4）', // 8d5fbd1f
    'setup.v4.item.glue6': '{name} → {ip}（IP 记录，IPv6，可选）', // c31488e0
    'setup.v4.item.nameservers': '{domain} 的域名服务器：{names}', // a82198cd
    'setup.v4.item.answersMain': '主 DNS 服务器（{ip}）对该域名作出响应', // 9fd4ef81
    'setup.v4.item.answersBackup': '辅助 DNS 服务器（{ip}）对该域名作出响应', // 0541201a
    'setup.v4.item.imported': '您的服务器对导入的记录和邮件记录的响应与区域发布的内容一致（{matched}/{total}）', // 5547c770
    'setup.v4.why.notRegistered': '域名注册局尚不认识 {domain}：请检查该域名是否已注册并处于有效状态。', // 113570ec
    'setup.v4.why.nameservers': '域名注册局仍返回：{seen}。请在域名注册商处填写上方的两个名称。', // d52a58a9
    'setup.v4.why.glueMissing': '域名注册局尚无此名称的 IP 记录；请在步骤1中填写。', // 1fe57dcb
    'setup.v4.why.glueWrong': '域名注册局中此名称的记录为 {seen}；请在步骤1中更正。', // 40b04a95
    'setup.v4.why.glue6': '如果域名注册商没有 IPv6 字段，请跳过；IPv4 已足够。', // 379272cd
    'setup.v4.why.backupWaiting': '在辅助 DNS 服务器设置完成并收到列表后会作出响应。', // e31fbc67
    'setup.v4.item.checkRunning': '检查仍在进行；收到结果后会显示。', // bc0ef83b
    'setup.v4.why.noNameservers': '域名注册局中有 {domain}，但尚无其域名服务器：请在域名注册商处填写上方的两个名称。', // 07693298
    'setup.v4.why.imported': '部分导入的记录响应不同；请在更改生效之前于“域名”页面检查它们。', // 33ad85a7
    'setup.v4.why.importedUnknown': '暂时无法从您的服务器读取部分记录；无需任何操作，一分钟后会重新查询。', // 9b061580
    'setup.v4.doneTitle': '域名注册商处的所有事项均已完成', // 507b0324
    'setup.v4.doneWhy': '域名注册局已提供您的域名服务器，并且您的两台服务器都能从互联网得到响应。', // 85ebe3a6
    'setup.v4.doneNext': '无需任何操作；更改到达所有缓存可能还需要一段时间。', // 7a60a3a7
    'setup.v4.early': '仍然立即执行', // a47d11ca
    'setup.v4.earlyRefused': '尚不行：主 DNS 服务器尚不能从互联网对该域名作出响应，因此现在在域名注册商处更改会使该域名得不到响应。此页面会自动重新检查。', // bc199dd2
    'setup.v4.earlyWarn': '如果域名注册商接受，在辅助服务器设置完成之前，{domain} 只由主 DNS 服务器响应；在此期间没有辅助服务器。', // 3c4874bc
    'setup.v4.earlyWarnTR': '只有两台域名服务器都能响应时，.tr 域名注册局才接受更改，因此现在 {domain} 很可能会被拒绝：请先设置辅助 DNS 服务器。', // b5778856
    'setup.v4.reading': '正在从互联网检查…', // 0b9f3827
    'setup.v4.readFailed': '暂时无法读取检查结果；稍后会重试。上方的值仍然正确。', // 7611447a
    'setup.v4.glueHelp': '您的域名服务器位于 {domain} 之内，因此需要先填写它们的 IP 记录；没有这些记录，许多域名注册商会拒绝第2步。该设置称为“Child nameservers”、“Host records”、“Register nameservers”或“Glue”（在土耳其语面板中为“Özel ad sunucusu”或“Host kaydı”）。如果没有 IPv6 字段，IPv4 已足够。', // b7035f1e
    'setup.v4.ipv6Optional': 'IPv6（可选）', // 41ffb373
    'setup.v4.trNote': '只有两台域名服务器都已能对 {domain} 作出响应时，.tr 和 .com.tr 域名注册局才接受域名服务器的更改。', // e1ee35f5
    'setup.v4.seenTitle': '从互联网看到的情况', // 797735e8
    'setup.v4.checkedAt': '上次检查时间：{time}；大约每分钟重新检查一次。', // d2e39fc5
    'setup.v4.item.answersThis': '此服务器（{ip}）对该域名作出响应', // 76d388c5
    'setup.v4.standalone.laterTitle': '您的域名注册商：在此服务器响应之后', // 2c207745
    'setup.v4.standalone.laterWhy': '当此服务器能从互联网对 {domain} 作出响应后，请在域名注册商处填写两个域名服务器名称；下方的“从互联网看到的情况”会显示这一点。两个名称都指向此服务器的地址，允许两个名称使用同一地址。在此之前，{domain} 会继续在原处正常工作。', // a095e8e2
    'setup.v4.standalone.alreadyWhy': '{domain} 已在使用这些域名服务器，且域名注册商处所需的 IP 记录正确。设置只是在等待此服务器对该域名作出响应。', // d27a82f0
    'setup.v4.standalone.doneWhy': '域名注册局已提供您的域名服务器，并且此服务器能从互联网对该域名作出响应。', // dca8cd1f
    'setup.v4.standalone.nsHelp': '在“域名服务器”中选择自定义域名服务器，填写这两个名称并移除旧的名称。两个名称都指向此服务器的地址；允许两个名称使用同一地址。您导入的记录会继续有效；更改生效后，跳过的记录会失效。', // 98f7005c
    'setup.v3.blocker.importClash': '某条导入的记录使用了此次设置分配给某台服务器的名称。请返回“现有记录”并跳过它，或为该服务器指定其他名称（例如 mail2），然后重新查看。', // ab9c41cd
    'setup.v3.records.title': '您的域名的现有记录', // f35aeb4f
    'setup.v3.records.help': '这些是 {domain} 目前在互联网上使用的记录（只读，不会有任何更改）。导入的记录会写入您服务器上的列表，因此在您于域名注册商处更改域名服务器之后，它们会继续有效。', // 4eaa3de8
    'setup.v3.records.reading': '正在从互联网读取…', // c781452e
    'setup.v3.records.failed': '暂时无法读取这些记录。请重试；如果继续，则不会导入任何内容。', // 829e9c76
    'setup.v3.records.none': '在 {domain} 下所读取的名称中，未找到现有记录。', // dc6a8ff2
    'setup.v3.records.import': '导入', // 2cff9baa
    'setup.v3.records.skip': '跳过', // 28d03596
    'setup.v3.records.skipHelp': '已跳过：域名注册商处的域名服务器更改生效后，它会失效。', // d683888d
    'setup.v3.records.clash': '不导入', // a37f7e6b
    'setup.v3.records.clashHelp': '{name} 是此次设置分配给此服务器的名称，因此不会导入旧记录。', // a704363d
    'setup.v3.records.mailClash': '{name} 指向您当前的邮件服务器。如果此服务器使用该名称，域名服务器更改后，发往它的邮件会立即转到此处。如需在您准备好之前让旧邮件继续工作，请为此服务器指定其他邮件名称。', // 2e24adde
    'setup.v3.records.useMail2': '将 {name} 用于此服务器', // f5b5137f
    'setup.v3.records.unread': '暂时无法读取：{names}。公共 DNS 解析器未得到响应，也无法读取 {domain} 的指向。未能读取的内容不会导入。由您稍后重试，或继续；无法读取的内容只是不会导入。', // a0c416b7
    'setup.v3.records.delegatedHere': '{domain} 已指向这些服务器：{servers}。它们尚未安装 DNS，因此没有响应，也没有可导入的内容。您无需在此处进行任何操作：请继续。设置会为此服务器自己的名称创建记录，并在安装 DNS 后，{domain} 会开始由这些服务器响应。', // 7007836e
    'setup.v3.records.elsewhereUnread': '{domain} 使用这些域名服务器：{servers}。它们刚才没有响应，因此无法读取以下名称：{names}。未能读取的内容不会导入；在您于域名注册商处更改之前，{domain} 会继续在原处正常工作。由管理这些域名服务器的人员（您的 DNS 服务商，通常是您自己）检查它们是否响应。然后请在此处重试，或在没有这些记录的情况下继续。', // f5719dba
    'setup.v3.records.retry': '重新读取', // d8cb92fa
    'setup.v3.records.count': '{imported}条待导入，{skipped}条已跳过。', // c81a1a97
    'setup.v3.records.extra': '其他名称（例如 shop）', // 62eeb225
    'setup.v3.records.look': '查询', // 0a20261c
    'setup.v3.records.limit': '互联网不提供某个域名的完整记录列表：只会读取常见名称（域名本身、www、mail、webmail、autodiscover、_dmarc）以及您输入的名称。请添加您使用的其他名称。', // 6bbb672e
    'setup.v3.mail.title': '您的域名的邮件记录', // 9ab77602
    'setup.v3.mail.helpLocal': '这些记录使 {domain} 能够通过此服务器收发邮件。它们会写入您服务器上的列表，并可继续在“域名”页面编辑。', // 9be702aa
    'setup.v3.mail.helpExternal': '请在您的 DNS 服务商处为 {domain} 添加这些记录。设置开始后，它们会以便于复制的形式再次显示，并附上从互联网看到的状态。', // 6622b984
    'setup.v3.mail.helpElsewhere': '{domain} 的列表保存在别处：请在保存它的地方添加这些记录（在主 DNS 服务器上或另一个 CelikPanel 上）。', // 797bc6f2
    'setup.v3.mail.mxKept': '不变 — 邮件继续发往 {old}', // e595a597
    'setup.v3.mail.spfMerged': '已与您当前的 SPF 合并：会添加此服务器，不会移除任何内容。', // 01cb4946
    'setup.v3.mail.dkim': '其密钥会在设置过程中、邮件安装之后创建，并自动发布。', // f11cdb24
    'setup.v3.mail.mxTitle': '传入邮件应在何时转到此服务器？', // 03176b46
    'setup.v3.mail.mxLater': '稍后，待我准备好时', // fac16a8f
    'setup.v3.mail.mxLaterHelp': '您当前的邮件会继续工作。请先在此处创建邮箱，然后在 DNS 页面一步切换 MX。', // c87c1461
    'setup.v3.mail.mxNow': '当前', // fe18013d
    'setup.v3.mail.mxNowHelp': '域名服务器的更改生效后，传入邮件会立即发往 {host}。发往此处没有邮箱的地址的邮件会被拒收：请先创建邮箱。', // 02db8551
    'setup.v3.mail.dmarcKeep': '保留我的 DMARC 策略', // 7be5c021
    'setup.v3.mail.dmarcKeepHelp': '您当前的策略会原样导入。', // 14e2b165
    'setup.v3.mail.dmarcAdd': '使用推荐的策略', // e57e1aa8
    'setup.v3.mail.dmarcAddHelp': 'p=none：仅报告，不会因此拒收任何邮件。', // 394f71db
    'setup.v3.mail.ptrTitle': '服务器提供商处的反向 DNS（PTR）', // 65518784
    'setup.v3.mail.ptrHelp': '接收方服务器会检查此服务器的地址是否指向 {host}。请在服务器提供商的面板中设置（通常称为“Reverse DNS”或“PTR”）；CelikPanel 无法设置它。设置的最后一项检查会从互联网读取它。', // 00bd3e44
    'setup.v3.mail.port25': '部分提供商会关闭外发端口 25；如果无法发送邮件，请要求他们打开该端口。', // 25d978f5
    'setup.v3.review.imported': '现有记录：已导入{imported}条，已跳过{skipped}条。域名服务器更改后，导入的记录会继续有效；跳过的记录会在更改生效后失效。', // 12a97377
    'setup.v3.review.mailNow': '域名服务器更改后，{domain} 的邮件会转到 {host}（会写入 MX、SPF、DKIM、DMARC）。', // 079a977d
    'setup.v3.review.mailLater': '{domain} 的邮件会继续发往您当前的邮件服务器；会写入 SPF、DKIM 和 DMARC，由您稍后切换 MX。', // 3f26af05
    'setup.v3.provider.kept': '按照您的选择，暂时保留您的旧邮件服务器。', // 02def62f
    'setup.v3.provider.pending': '设置创建 DKIM 密钥后（在安装邮件之后）显示。', // 26075ec2
    'setup.v3.provider.value': '值', // 8e37953d
    'setup.v2.thisServer': '此服务器', // 524e9b69
    'setup.v2.thisServerNamed': '此服务器（{name}）', // 8d7a14e0
    'setup.v2.recommended': '推荐', // d70604e8
    'setup.v2.ready': '{server} 已设置完成', // 5c639db6
    'setup.v2.domain.title': '您的主域名是什么？', // 3eac2925
    'setup.v2.domain.help': '您的服务器的名称都位于该域名之下，例如此面板为 {example}。您只需拥有该域名。', // 999c632e
    'setup.v2.domain.label': '主域名', // ca0d27c6
    'setup.v2.domain.hint': '请不要输入“www”或“http”。示例：example.com', // 0b5657c3
    'setup.v2.domain.invalid': '请输入类似 example.com 的域名。', // 6463e266
    'setup.v2.count.title': '您将使用多少台服务器？', // fdbcab92
    'setup.v2.count.one': '一台服务器', // bfb26d09
    'setup.v2.count.one.help': '更简单。如果此服务器停止运行，您的域名也会停止响应。', // 8272f341
    'setup.v2.count.two': '两台服务器', // 63cfdaef
    'setup.v2.count.two.help': '更安全：如果其中一台停止运行，另一台会继续为您的域名作出响应。请先设置此服务器，然后设置第二台。', // e162c381
    'setup.v2.name.title': '此服务器的简称', // adfa15ec
    'setup.v2.name.help': '简称有助于您区分各台服务器，例如 frankfurt 或 boston。面板地址会据此给出建议（{example}）。', // 9f34ac8d
    'setup.v2.name.label': '简称', // 4ff8035c
    'setup.v2.name.suggested': '根据此计算机的主机名（{host}）给出的建议。您可以按需更改。', // 93939fcd
    'setup.v2.name.optional': '可选。如果不填写，页面会显示“此服务器”，面板地址以“panel”开头。', // 08cd7901
    'setup.v2.name.invalid': '只能使用字母、数字和连字符，不能使用点。', // 92f68784
    'setup.v2.roles.title': '{server} 将做什么？', // cbcc2065
    'setup.v2.roles.help': '请选择一项或多项。每个角色会预先选择其所需的组件；它们列在下方。', // 01800a0f
    'setup.v2.role.web': '网站', // bec8768f
    'setup.v2.role.web.help': '您的网站和数据库在此服务器上运行。', // 6471f740
    'setup.v2.role.mail': '邮箱', // 969ccbd3
    'setup.v2.role.mail.help': '邮箱和网页邮箱位于此服务器上。', // 0adc9547
    'setup.v2.role.dns': 'DNS（域名列表）', // 6d235426
    'setup.v2.role.dns.helpTwo': '告诉互联网每个名称指向哪台服务器。您的两台服务器中，一台是主 DNS 服务器，另一台保存副本（辅助 DNS 服务器）。如需将列表保留在外部 DNS 服务商处，请取消勾选；这样此处不会安装 DNS 程序。', // bd4eaa29
    'setup.v2.role.installs': '安装：', // 3c3edaba
    'setup.v2.role.dnsInstalls': '您在 DNS 步骤中选择的 DNS 程序（BIND 或 PowerDNS）', // 40ef092e
    'setup.v2.roles.customizeHelp': '用于逐个选择组件、查看版本，或添加缓存、Node.js 等附加内容。', // c93f8899
    'setup.v2.roles.customized': '✓ 已自定义组件。', // 0d1d5830
    'setup.v2.roles.seeComponents': '查看组件', // a5bd472e
    'setup.v2.roles.reset': '恢复推荐的组合', // 736db9b5
    'setup.v2.roles.always': '每次设置还包括防火墙（保留您的 SSH 和面板访问）以及证书续期。', // 1337b894
    'setup.v2.roles.required': '请至少选择一个角色。', // c1c028e1
    'setup.v2.names.title': '此服务器的名称', // aca0506d
    'setup.v2.names.help': '根据您的主域名给出的建议。您可以按需更改。', // 36b80a7d
    'setup.v2.names.panel': '面板地址（您在此处登录）', // 82d5f841
    'setup.v2.names.mail': '邮件服务器和网页邮箱地址', // 77feaa95
    'setup.v2.names.mailHelp': '如果将加入的服务器也处理邮件，则每台服务器都需要自己的邮件名称，由其自己的面板名称构成（例如面板 boston.{domain} 对应 mail.boston.{domain}）。', // 9e85f4c9
    'setup.v2.names.pointTo': '它们都将指向此服务器：{ip}。', // fa05058e
    'setup.v2.names.siteNote': '您的域名的当前记录（{domain}、www.{domain}、mail 及其他）会在“现有记录”步骤中读取；您导入的记录会在您的服务器上继续有效。', // 84e3c160
    'setup.v2.names.outsideZone': '使用您自己的 DNS 时，此名称必须以 {domain} 结尾。', // 114a4312
    'setup.v2.names.outsideZoneShort': '使用您自己的 DNS 时，面板名称和邮件名称必须以您的主域名结尾。', // dd724847
    'setup.v2.names.invalid': '请输入完整的名称，例如 panel.example.com。', // 7ee9e07d
    'setup.v2.dns.title': '该域名的列表应保存在哪里？', // f4819b5e
    'setup.v2.dns.help': '此列表告诉互联网 {domain} 下的每个名称指向哪台服务器。', // 1e9c6366
    'setup.v2.dns.local': '在我自己的服务器上', // 604fdeef
    'setup.v2.dns.local.help': '您的两台服务器共同保存该列表：一台是主 DNS 服务器，另一台是辅助服务器。所有更改都在面板中进行。', // 2035bded
    'setup.v2.dns.external': '在外部 DNS 服务商处（Cloudflare、Amazon Route 53、您的域名注册商…）', // 76db2509
    'setup.v2.dns.external.help': '列表保留在服务商处，不会改动您的记录。CelikPanel 会准确显示需要添加哪些记录，并从互联网检查它们；它不会自行将记录写入服务商。', // 79ce9710
    'setup.v2.dns.existing': '在另一个 CelikPanel 上', // 732c7884
    'setup.v2.dns.existing.help': '如果已有另一台 CelikPanel 服务器保存该列表，请连接到它。', // f8a7ca57
    'setup.v2.dns.withChoice': '选择此项时', // d7f68e22
    'setup.v2.dns.external.point1': '此服务器上不会安装 DNS 程序，也不会打开端口 53。', // 697e7949
    'setup.v2.dns.external.point2': '设置开始后，需要在服务商处添加的记录会以便于复制的形式显示，并从互联网进行检查。', // 7d93d767
    'setup.v2.dns.external.point3': '在此版本中，面板不会自行将记录写入服务商。', // 3ff1f212
    'setup.v2.dns.thisMain': '此服务器 · 主 DNS 服务器', // b08475a9
    'setup.v2.dns.thisBackup': '此服务器 · 辅助 DNS 服务器', // de4f585c
    'setup.v2.dns.ipv4': '公网 IPv4 地址', // edb2e22a
    'setup.v2.dns.detected': '在此服务器上检测到。', // 5fe4a523
    'setup.v2.dns.software': 'DNS 程序', // 0d2df242
    'setup.v2.dns.bind.help': '应用广泛、历史悠久的 DNS 程序；可用作主服务器或辅助服务器。', // e16919d1
    'setup.v2.dns.pdns.helpMain': '仅在 Debian 13 或 Arch Linux 上首次安装时可用作主 DNS 服务器；在 Ubuntu 26.04 上仅可用作单台服务器自己的 DNS 服务器。', // 8e237d0e
    'setup.v2.dns.pdns.helpBackup': '可以在辅助 DNS 服务器上运行；主服务器可以运行 BIND 或 PowerDNS。', // 4f95da9f
    'setup.v2.dns.oneSoftware': '一台服务器同一时间只运行一个 DNS 程序（两者都使用端口 53）。', // c76a6a57
    'setup.v2.engine.untested': '在此系统上尚未测试过用作主 DNS 服务器；请使用 BIND，或在辅助服务器上选择 PowerDNS。', // 0600aabd
    'setup.v2.engine.untestedSystem': 'PowerDNS 尚未在此系统上测试过，无论用作主 DNS 服务器还是辅助 DNS 服务器。请在此系统上使用 BIND 提供 DNS。', // 8421d3cd
    'setup.v2.engine.notDebianArchive': '此服务器会从其他软件源（例如 repo.powerdns.com 或 backports）安装 PowerDNS，而 CelikPanel 只使用 Debian 自己的构建版本运行主 DNS 服务器；请使用 BIND，或由服务器所有者移除或限定该软件源。', // e390d710
    'setup.v2.engine.untestedVersion': '此服务器会安装的 PowerDNS 版本尚未测试过用作主 DNS 服务器；请使用 BIND，或在辅助服务器上选择 PowerDNS。', // 049e5816
    'setup.v2.engine.notOfficialRepository': '此服务器会从并非 Arch Linux 官方 extra 软件源的软件源安装 PowerDNS，而 CelikPanel 只使用 Arch 自己的构建版本运行主 DNS 服务器；请使用 BIND，或由服务器所有者从 /etc/pacman.conf 中移除该软件源。', // 9952d921
    'setup.v2.engine.pairUntested': '在此系统上，PowerDNS 可用作单台服务器自己的 DNS 服务器，但尚不能用作一对服务器中的主 DNS 服务器。请为这对服务器的主服务器使用 BIND，或将此服务器设置为单独使用自己的 DNS。', // 56de992a
    'setup.v2.engine.ownUntestedVersion': '此服务器会安装此处所示的 PowerDNS 构建版本，但 CelikPanel 在此处只使用 Ubuntu 26.04 自己的 PowerDNS 5.0 构建版本运行 PowerDNS。请使用 BIND，或由服务器所有者使 APT 安装 Ubuntu 自己的构建版本，然后重新检查。', // ec582701
    'setup.v2.engine.notUbuntuArchive': '此服务器会从其他来源（PPA、-proposed、-backports 或厂商软件源）安装此处所示的 PowerDNS 构建版本，但 CelikPanel 在此处只从 Ubuntu 自己的软件仓库运行 PowerDNS。请使用 BIND，或由服务器所有者移除或限定该来源，然后重新检查。', // f6e8375b
    'setup.v2.engine.installedDiffers': '此服务器已在运行此设置较早一次运行所安装的 DNS 程序；设置绝不会切换它。请选择该程序，或先在“服务器 → DNS”中更改它。', // 81156007
    'setup.v2.engine.existing': '此服务器上已在运行另一个 DNS 程序，设置绝不会切换它；请选择该程序。', // e9e16ef8
    'setup.v2.engine.paused': '在此版本中，已暂停将 PowerDNS 用作主 DNS 服务器；请使用 BIND。', // c41f0df2
    'setup.v2.engine.unsupported': '在此系统上未提供。', // 4b46ef37
    'setup.v2.engine.unknown': '无法读取此服务器的 DNS 状态；请重新加载页面。', // bc1e43ab
    'setup.v2.engine.notOffered': '在此服务器上，所选的 DNS 程序不可用于此用途；请选择另一个。', // 01f5ebc3
    'setup.v2.blocker.mainDNS': '选择了“主 DNS 服务器”，但此服务器并不保存 DNS 列表。请返回 DNS 步骤并重新选择。', // 7aa4dbfe
    'setup.v2.review.untouched': '不会改动的内容', // 4eaeae56
    'setup.v2.review.registrar': '域名注册商处的设置：在您更改之前，{domain} 会继续在原处正常工作。', // b7a732db
    'setup.v2.review.registrarHere': '域名注册商处的设置：{domain} 已指向这些服务器（{servers}），因此无需在那里更改任何内容。设置安装 DNS 后，{domain} 会由这些服务器响应。', // cd5381cb
    'setup.v2.review.registrarHereStandalone': '域名注册商处的设置：{domain} 已在使用这些域名服务器（{servers}），因此无需在那里更改任何内容。设置安装 DNS 后，{domain} 会由此服务器响应。', // 80a86ed5
    'setup.v2.review.provider': 'DNS 服务商处的记录：面板不会改动它们。', // ff24ece6
    'setup.v2.review.installed': '已安装的组件及其数据、您的 SSH 访问以及现有的防火墙规则（只会添加）。', // 9456b94f
    'setup.v2.copy': '复制', // e21f935f
    'setup.v2.copied': '已复制', // 8d525e5f
    'setup.v2.access.title': '现在如何访问面板', // 314c751b
    'setup.v2.access.current': '当前地址', // 71a3048b
    'setup.v2.access.help': '在 {name} 于互联网上指向此服务器之前，面板会使用临时证书在此地址上打开：浏览器会提示连接不是私密连接。这是预期之中的。该名称可以解析后，会自动获取安全地址：{secure}', // f52bfb74
    'setup.v2.registrar.alreadyTitle': '域名注册商处无需任何操作', // 2bd0a859
    'setup.v2.registrar.alreadyWhy': '{domain} 已在使用这些域名服务器，且域名注册商处所需的 IP 记录正确。设置只是在等待两台服务器对该域名作出响应。', // c073b66f
    'setup.v2.registrar.alreadyNext': '您无需任何操作；下方的详情仅供核对。', // 360c8fa6
    'setup.v2.registrar.laterTitle': '您的域名注册商：在两台服务器都就绪之后', // e4ef676a
    'setup.v2.registrar.nowTitle': '等待您处理：您的域名注册商', // 69ccff70
    'setup.v2.registrar.laterWhy': '请在辅助 DNS 服务器设置完成后，将两台域名服务器一并填写；部分域名后缀（例如 .tr 和 .com.tr）只有在两者都能响应时才接受更改。在此之前，{domain} 会继续在原处正常工作。', // 0a824f4e
    'setup.v2.registrar.nowWhy': '面板的安全地址会等待，直到互联网在您的服务器上找到 {name}。为此，{domain} 必须使用您自己的域名服务器。', // 09261eea
    'setup.v2.registrar.who': '您 · 在您购买该域名的公司的控制面板中', // ab0b8053
    'setup.v2.registrar.next': '填写下方的域名服务器。', // b7565fd5
    'setup.v2.registrar.nextGlue': '请依次填写下方的1和2。', // 4fd9a7c5
    'setup.v2.registrar.then': '设置会自动重新检查；该名称可以解析后，会自动继续。您可以关闭此页面。', // 9388c557
    'setup.v2.registrar.title': '在域名注册商处填写的内容', // d9c85ea4
    'setup.v2.registrar.glueTitle': '1 · 您的域名服务器的 IP 记录（glue）', // 0dc52cf1
    'setup.v2.registrar.noGlue': '您的域名服务器位于主域名之外，因此不需要 IP 记录（glue）。', // 8793d754
    'setup.v2.registrar.nsTitle': '2 · 域名服务器', // af636de5
    'setup.v2.registrar.nsTitleOnly': '域名服务器', // 08c8bfaf
    'setup.v2.registrar.nsHelp': '在“域名服务器”中选择自定义域名服务器，填写这两个名称并移除旧的名称。域名服务器1是主 DNS 服务器。您导入的记录会继续有效；更改生效后，跳过的记录会失效。', // 8344c2d3
    'setup.v2.registrar.name': '名称', // dcd1d522
    'setup.v2.registrar.ns1': '域名服务器 1', // 95c4c888
    'setup.v2.registrar.ns2': '域名服务器 2', // a1d753ab
    'setup.v2.blocker.versionRepository': '您选择的版本来自厂商软件源，而该软件源未在此服务器上启用，或不再提供该版本。请选择发行版的版本，或在“组件”页面启用该软件源，然后重新查看。', // 18dc592f
    'setup.v2.blocker.versionRepositoryUnknown': '暂时无法读取您所选版本的厂商软件源。未安装任何内容。请一分钟后重新查看；如果仍无法读取，请选择发行版的版本。', // dac64309
    'setup.v2.registrar.spread': '域名注册商处的更改可能需要几分钟到几小时才能对所有人生效。在此期间，旧位置与您的服务器会同时响应：导入的记录在两处给出相同的结果，而跳过或缺失的记录对已在使用您服务器的访客会失效。', // 43b3bb77
    'setup.v2.provider.leadTitle': '等待您处理：您的 DNS 服务商', // c3baf892
    'setup.v2.provider.doneTitle': '这些记录已可从互联网看到', // a0e2312c
    'setup.v2.provider.why': '列表保留在您的服务商处。在此版本中，面板不会自行将这些记录写入那里。', // 0f344f75
    'setup.v2.provider.who': '您 · 在您的 DNS 服务商的面板中', // 946b1769
    'setup.v2.provider.whoNone': '无需任何人 — 此处没有剩余的事项。', // 167efb11
    'setup.v2.provider.next': '添加下方的记录。', // 9d5e081f
    'setup.v2.provider.nextNone': '请等待；设置会自动继续。', // e87f53a6
    'setup.v2.provider.then': '此页面大约每分钟从互联网检查一次这些记录；正确后，会获取安全地址，设置会自动继续。', // de2fafed
    'setup.v2.provider.title': '需要在 DNS 服务商处添加的记录', // 8ea4236f
    'setup.v2.provider.ok': '正确，已从互联网看到。', // f1e03b06
    'setup.v2.provider.missing': '尚无法从互联网看到。', // c8378912
    'setup.v2.provider.different': '指向别处：{seen}。请将其更改为上方的地址。', // 4d00c40c
    'setup.v2.provider.unknown': '暂时无法检查；稍后会重新检查。', // 1ff61afe
    'setup.v2.provider.loading': '正在从互联网检查…', // 0b9f3827
    'setup.v2.provider.failed': '无法读取检查结果；稍后会重试。', // a90868d8
    'setup.v2.provider.none': '暂不需要任何记录：尚未设置面板地址。', // d76fb079
    'setup.v2.provider.cloudflare': '如果您使用 Cloudflare，请将这些记录设置为“仅 DNS”（灰色云朵）：邮件无法通过其代理，而且面板地址以这种方式工作最可靠。', // b2b99a95
    'setup.v2.provider.checkedAt': '上次检查时间：{time}。', // d7299b53
    'setup.v3.mail.helpBackup': '此服务器是辅助 DNS 服务器：{domain} 的列表保存在主 DNS 服务器上。这些记录会通过设置连接写入那里；无需手动添加任何内容。', // 06af23bf
    'setup.v3.mail.ptrOpenTask': '设置不会等待它：没有它邮件也能工作，但接收方服务器可能会将邮件标记为垃圾邮件。在设置好之前，它会一直列为待办事项。', // d3592453
    'setup.v3.tasks.title': '待办事项：邮件的反向 DNS（PTR）', // d553605f
    'setup.v3.tasks.why': '接收方服务器会检查此服务器的地址是否指向其邮件主机名。没有它邮件仍能工作，但可能会被标记为垃圾邮件。', // 6c0b12c3
    'setup.v3.tasks.who': '您 · 在您的服务器提供商的面板中（CelikPanel 无法设置）', // 4eab188a
    'setup.v3.tasks.then': '设置不会等待它。此页面每次读取设置时都会重新检查；互联网显示正确的名称后，此事项会消失。', // 6cd2b6aa
    'setup.v3.records.notImportable': '无法导入', // 2558910a
    'setup.v3.records.invalid': '此值无法原样从您的服务器发布（例如邮件服务器为空，或文本记录中有引号）。如有需要，请在“域名”页面手动添加。', // ec031c45
    'setup.v3.records.onePerName': '一个名称只能有一条此类策略；此处提供的是第一条。', // 20e3c764
    'setup.v3.records.tooMany': '此处最多可导入64条记录；其余记录请在“域名”页面添加。', // 19e98f52
    'setup.v3.mail.dkimExternal': '其密钥会在设置过程中、邮件安装之后创建；由您在服务商处添加其 TXT 记录（与其他记录一起显示）。', // 8c5aa558
    'setup.v3.mail.dkimElsewhere': '此服务器的设置不会准备它：请在保存 {domain} 列表的地方进行设置。', // d1cffd1c
    'setup.v6.names.joinedNote': '{domain} 的记录（www、mail 及其他）保留在第一台服务器 {server} 上。此服务器的设置不会读取或更改它们；只会添加此服务器自己的名称。', // 07e55727
    'setup.v6.names.mailJoinedHelp': '主域名的邮件会继续发往第一台服务器（{first}）。对于您在此服务器上创建的域名，此服务器使用自己的邮件名称，例如 {proposal}，或其面板名称 {panel}。', // fdc7ecc4
    'setup.v6.names.mailTaken': '{name} 已被第一台服务器、主域名或某台域名服务器使用。请为此服务器指定自己的邮件名称，例如 {proposal}。', // 3ccd6354
    'setup.v6.names.mailTakenShort': '此服务器需要自己的邮件名称，不能使用第一台服务器已在使用的名称。', // 7c0fc87a
    'setup.v6.review.joinedSite': '{domain} 和 www.{domain}：其记录保留在第一台服务器 {server} 上；此次设置不会更改它们。', // d6ef162d
    'setup.v6.review.joinedMail': '{domain} 的邮件保留在 {first} 上；其 MX、SPF、DKIM 和 DMARC 不变。对于您在此服务器上创建的域名，此服务器以 {host} 接收邮件。', // cf526a40
    'setup.v6.blocker.mailHostnameTaken': '此服务器的邮件名称已被第一台服务器、主域名或某台域名服务器使用，而每台服务器都需要自己的名称。由您（服务器所有者）返回“此服务器的名称”，为此服务器指定自己的邮件名称（例如 mail.<其面板名称>，或其面板名称），然后重新查看。未更改任何内容。', // 74e4fbfd
    'setup.v3.mail.joinedTitle': '此服务器上的邮件', // 9d2a0fe3
    'setup.v3.mail.joinedMain': '{domain} 的邮件保留在 {server}（{first}）上。此次设置不会更改其 MX、SPF、DMARC 或 DKIM 记录。', // cbbdc25b
    'setup.v3.mail.joinedOwn': '此服务器使用自己的邮件名称 {host}，其地址会在主 DNS 服务器上发布。您在此服务器上添加的每个域名都有自己的邮件记录（MX、SPF、DKIM 和 DMARC），并会自动在主 DNS 服务器上发布。', // 1ac5ad4c
    'setup.seat.mail': '此服务器上安装有 {program} 时，无法设置邮件。', // 296dc9df
    'setup.seat.web': '此服务器上安装有 {program} 时，无法设置网站。', // e9fe305f
    'setup.seat.other': '此服务器上安装有 {program} 时，无法设置 {blocked}。', // 449bf1ee
    'setup.seat.why': '{program} 与此次设置所使用的 {needed} 功能相同，一台服务器上只能运行其中一个。', // c7c4a088
    'setup.seat.owner': '由您（服务器所有者）自行在服务器上将其移除；设置不会移除它。', // cde135bb
    'setup.seat.deletes': '除了 {program} 之外，此命令还会删除该程序在 {path} 中的设置，以及该程序在此服务器上存储的内容。', // 93df41a9
    'setup.seat.noCommand': '请使用此服务器的软件包管理器将其移除。', // 6ff46aa1
    'setup.seat.resume': '移除后，此页面会自动识别；您无需重新加载页面。', // 2d55ff7c
    'setup.seat.blocked': '安装有 {program} 时无法设置；请参阅上方的说明。', // 3f9a56d2
    'setup.seat.row': '已安装。只要它仍处于安装状态，就无法设置 {blocked}；请参阅上方的说明。', // b360b824
    'pnow.tool_account_failed.title': '{name} 仍以 Web 服务器的账户运行', // 24f879f4
    'pnow.tool_account_failed.body': '该账户可以读取每个网站的文件。未能将 {name} 移到自己的账户，因此已全部恢复原状。请打开它并重新选择其 PHP 版本：CelikPanel 会再尝试一次，并说明是什么阻止了它。', // c88a9aca
    'pnow.tool_account_failed.action': '打开', // acfe1b40
    'pnow.tool_account_owner_config.title': '{name} 仍以 Web 服务器的账户运行', // 24f879f4
    'pnow.tool_account_owner_config.body': '{domain} 在服务器上被修改过，因此 CelikPanel 将其保留，且不会将 {name} 移到自己的账户。由服务器管理员将这些修改移到 /etc/nginx/conf.d 中的另一个文件，并删除此文件；面板下次启动后，CelikPanel 会重新写入该文件并移动 {name}。', // 9ce6cd7d
    'pnow.tool_account_owner_config.action': '打开', // acfe1b40
    'pnow.stock_pool_in_use.title': '发行版的 PHP {name} 池仍处于启用状态', // 601cba45
    'pnow.stock_pool_in_use.body': '它以 Web 服务器的账户运行，该账户可以读取每个网站，而 {domain} 可能仍将 PHP 交给它处理，因此 CelikPanel 将其保留。由服务器管理员为该配置提供自己的池，或将该网站移入 CelikPanel。之后，该池会在面板下次启动后停用；如果有人在服务器上将某个池放回原处，它会保持启用，直到管理员选择“重新停用”。', // 80d5e51d
    'pnow.stock_pool_in_use.action': '打开 PHP-FPM', // 5dc84cb3
    'pnow.stock_pool_owner_changed.title': '发行版的 PHP {name} 池仍处于启用状态', // 601cba45
    'pnow.stock_pool_owner_changed.body': '{domain} 在服务器上被修改过，因此 CelikPanel 将其保留。它以 Web 服务器的账户运行，该账户可以读取每个网站。如果没有内容需要它，由服务器管理员将其重命名为 www.conf.off 并重新加载 PHP-FPM {name}。', // 53a65297
    'pnow.stock_pool_owner_changed.action': '打开 PHP-FPM', // 5dc84cb3
    'component.phpTool.cause.own_account_failed': '无法在 PHP {version} 上为其提供自己的账户，因此保持原状', // 8e900641
    'dashboard.audit.action.php_tool.account.moved': '将一个数据库工具或网页邮箱移到了自己的账户（{target}）', // ac64bd18
    'dashboard.audit.action.php_tool.account.failed': '未能将一个数据库工具或网页邮箱移到自己的账户；已恢复原状（{target}）', // 3ea1d573
    'dashboard.audit.action.php_fpm.stock_pool.turned_off': '停用了发行版未使用的 PHP {target} PHP-FPM 池', // 9628f061
    'dashboard.audit.action.php_fpm.stock_pool.failed': '未能停用发行版的 PHP {target} PHP-FPM 池；已恢复原状', // 10e0b219
    'pnow.tool_down.title': '{name} 没有响应', // 624e93bc
    'pnow.tool_down.body': '它在 PHP {domain} 上运行，按当前的设置没有响应。面板启动时，CelikPanel 会尽力处理（重新移动它，或重新加载一次 Web 服务器，并将无法完成的内容恢复原状）；在两次启动之间只进行检查，即每小时一次以及每次移动之后。由管理员打开它并重新选择其 PHP 版本：CelikPanel 会再移动一次，并说明是什么阻止了它。', // bf6decb8
    'pnow.tool_down.action': '打开', // acfe1b40
    'pnow.stock_pool_not_put_back.title': '无法将发行版的 PHP {name} 池放回原处', // a7fee30d
    'pnow.stock_pool_not_put_back.body': '停用它失败，以其原名放回原处也失败，因此缺少 {domain}，使用它的配置可能没有响应。由服务器管理员将 {domain}.off-by-celikpanel 重命名回 {domain}，并重新加载 PHP-FPM {name}。', // 0e6a45e8
    'pnow.stock_pool_not_put_back.action': '打开 PHP-FPM', // 5dc84cb3
    'pnow.stock_pool_failed.title': '发行版的 PHP {name} 池仍处于启用状态', // 601cba45
    'pnow.stock_pool_failed.body': 'CelikPanel 停用 {domain} 时，PHP-FPM {name} 未接受该更改，因此已恢复原状。它以 Web 服务器的账户运行，该账户可以读取每个网站。CelikPanel 会在面板下次启动后重试；如果一直失败，由服务器管理员运行 sudo php-fpm{name} -t 查看原因。', // d653284f
    'pnow.stock_pool_failed.action': '打开 PHP-FPM', // 5dc84cb3
    'pnow.stock_pool_unknown.title': '发行版的 PHP {name} 池的状态尚不清楚', // 9a1b0e82
    'pnow.stock_pool_unknown.body': 'CelikPanel 无法读取对 {domain} 作出判断所需的内容：该文件本身、CelikPanel 自己关于已停用池的记录、软件包关于该文件的记录，或 Web 服务器的配置；或者旁边已存在 {domain}.off-by-celikpanel。它未更改任何内容，因此该池保持原状。“监控”会显示确切原因。由服务器管理员更正其中指出的问题（例如使 sudo nginx -t 通过，两个文件只保留一个）；CelikPanel 会在面板下次启动后重新判断。', // e790b4a8
    'pnow.stock_pool_unknown.action': '打开 PHP-FPM', // 5dc84cb3
    'pnow.stock_pool_owner_restored.title': '发行版的 PHP {name} 池在服务器上被放回原处', // df376cbf
    'pnow.stock_pool_owner_restored.body': '由于没有内容使用 {domain}，CelikPanel 曾将其停用。它现在又以原名存在，说明服务器上有人将其放回原处，因此 CelikPanel 让它保持启用。它以 Web 服务器的账户运行，该账户可以读取每个网站。如果这并非本意，由管理员重新停用它：CelikPanel 会先检查是否没有内容使用它。', // 68850c36
    'pnow.stock_pool_owner_restored.action': '重新停用', // 9b592bdb
    'pnow.stock_pool_owner_restored.confirm': 'CelikPanel 会检查 {domain} 是否仍是软件包未经改动的文件，以及是否没有配置使用它，然后将其重命名为 {domain}.off-by-celikpanel，检查 PHP-FPM {name} 并重新加载。如果 PHP-FPM 拒绝，则恢复到现在的状态。', // f4d69ffb
    'pnow.at_owner_removed.title': '网站账户又可以使用 at 了', // c114baf7
    'pnow.at_owner_removed.body': 'CelikPanel 的 {domain} 在服务器上被删除，因此 /etc/at.deny 重新生效，网站可以创建 CelikPanel 既不显示也不限制的 at 任务。CelikPanel 不会自动重新写入该文件。如需重新关闭 at，由管理员选择“重新关闭”。', // b1f9abdd
    'pnow.at_owner_removed.action': '重新关闭', // 13c7d4c7
    'pnow.at_owner_removed.confirm': 'CelikPanel 会重新写入 {domain}：包含目前可以使用 at 的所有账户，但不包括网站账户，并使用 /etc/at.deny 的所有者和模式。如需以后撤销，请删除该文件。', // 9b7a7401
    'pnow.site_crontab_unreadable.title': '无法读取部分网站的 crontab', // 753bc19f
    'pnow.site_crontab_unreadable.body': 'CelikPanel 无法读取 {domain}（{name}）的 crontab，因此无法看到在 CelikPanel 之外添加的行。其他网站已检查。由服务器管理员使其可读（例如将该账户从 /etc/cron.deny 中移除）；下次每小时检查时，会列出这些行，直到它们被保留或移除。', // e2fca590
    'pnow.site_crontab_unreadable.action': '打开监控', // 19ef7c4d
    'pnow.reclose.progress': '正在重新关闭', // 21ec7476
    'pnow.reclose.step': '正在服务器上检查并更改', // c4d4b8c0
    'pnow.reclose.done': '已重新关闭。', // c083f17e
    'pnow.reclose.still': '未能关闭：“当前问题”会说明原因。', // f2f4aa97
    'pnow.reclose.failed': '暂时无法重新关闭', // b96be82b
    'pnow.reclose.lastFailed': '{time} 的重新关闭未成功。', // 4fa2e8c3
    'pnow.reclose.notRun': '服务器当时无法执行。服务器的消息：{reason}', // d52f5609
    'pnow.reclose.unknown': '{time} 的重新关闭是否成功尚不清楚：执行期间面板重启了。此列表会重新读取状态；如果该行仍在，请再次点击该按钮。', // 815d51fd
    'cron.outside.keep': '保留', // 183f00f4
    'cron.outside.keepConfirm': '保留此行？它会留在 crontab 中，不再标记或列为并非在 CelikPanel 中创建。请只保留您认识的行。', // 02f90e0c
    'cron.outside.kept': '已保留该行', // 3fe835d3
    'services.phpToolProblem.ownAccountNotServed': '无法在 PHP {version} 上为 {tool} 提供自己的账户，而该版本以 Web 服务器账户运行的池已停用，因此没有程序能为其响应：它未包含在 Web 服务器的配置中，暂时无法打开。请打开它并选择其 PHP 版本：CelikPanel 会重新尝试为其提供自己的账户，并说明是什么阻止了它。', // 77addf71
    'err.CRON_JOB_OUTSIDE_PANEL': '此任务并非在 CelikPanel 中创建，因此不会在此处更改或启用。如果需要保留它，由管理员先将其保留（“保留”）；任何人都可以删除它。', // e6c047d1
    'services.phpToolProblem.ownAccountFailed': '无法在 PHP {version} 上为 {tool} 提供自己的账户，因此它以 Web 服务器的账户运行，该账户可以读取每个网站。请打开它并重新选择其 PHP 版本，以再尝试一次。', // 73d42c86
    'dashboard.audit.action.side_doors.reclose': '重新关闭了服务器所有者撤销的内容（{target}）', // be85e9f3
    'dashboard.audit.action.side_doors.reclose.failed': '未能重新关闭服务器所有者撤销的内容（{target}）', // edeb767e
    'dashboard.audit.action.cron.line.keep': '保留了一行并非在 CelikPanel 中创建的 crontab 内容', // 1554e522
    'dashboard.audit.action.cron.line.keep.failed': '未能保留一行并非在 CelikPanel 中创建的 crontab 内容', // 35cd74fb
    'bkc.title': '此网站的备份包含哪些内容', // 284998dd
    'bkc.checking': '正在读取此网站的备份包含哪些内容…', // 9c838970
    'bkc.unknown': '无法读取此网站的备份包含哪些内容。您仍可以创建备份；列表会显示每个备份包含的内容。', // e02ba5b1
    'bkc.site': '网站文件（{size}）', // 3c5e12c2
    'bkc.filesDescAreas': '网站的文件，包括其程序和应用数据', // 08ddac24
    'bkc.fullDescAreas': '网站的文件、程序和应用数据 + 全部{count}个关联的数据库', // 8b724eba
    'bkc.area.program': '程序文件和数据（{size}）', // ddbb344a
    'bkc.area.app': '{app} 的数据（{size}）', // bc129fc8
    'bkc.databases': '完整备份还包含以下数据库：{names}', // 36ac9c1d
    'bkc.notMail': '此备份不包含邮件：邮箱每晚自动复制，请参阅“邮件”中的“邮件备份”。', // c65299ae
    'bkc.leftTitle': '不在备份中的内容：', // e57bef39
    'bkc.left.cache': '缓存和未完成的构建文件夹，下次部署时会重新创建（{size}）', // 615d117b
    'bkc.left.reinstalled': '服务应用已安装的程序文件，面板会重新安装它们（{size}）', // 6b3f0be7
    'bkc.left.special': '{count}个特殊文件（套接字或管道），程序启动时会重新创建', // 7de9c35f
    'bkc.left.foreign': '{count}个不属于网站账户的项目：{paths}', // a692e695
    'bkc.left.other': '{count}个占据程序文件夹位置的项目：{paths}', // dfa22a54
    'bkc.left.more': '以及另外{count}个', // 1a261270
    'bkc.secrets': '程序的机密设置绝不会写入备份。在此服务器上还原时，会保留服务器上已有的机密设置；在新服务器上，请在“程序”部分重新输入。', // f20140c9
    'bkc.appsNotRestored': '{apps}：备份保留其数据，但此版本的面板不会还原它。您可以下载该备份并手动打开。', // 091b505a
    'bkc.atLeast': '统计因达到时间限制而停止：备份至少有这么大。', // 930209eb
    'bkc.large': '此备份较大（{size}）：创建可能需要几分钟，并会在服务器上占用大约相同的空间。', // 3b2d9c7b
    'bkc.space.title': '服务器的备份磁盘可能没有足够的空间存放此备份', // 05e1d9a2
    'bkc.space.why': '可用：{free}。备份最多需要 {size}。', // d73acfa2
    'bkc.space.next': '在创建文件备份或完整备份之前，请释放服务器上的空间，或联系管理员。', // 06718745
    'bkc.confirmLarge': '此备份大约为 {size}。创建可能需要几分钟。现在创建？', // a6c7aaa8
    'bkc.confirmLargeLabel': '创建备份', // ebd7ad88
    'bkc.row.holds': '包含：{list}', // d44ff2be
    'bkc.row.noProgram': '此备份不包含该程序', // baf16224
    'bkc.row.noProgramOld': '此备份不包含该程序（旧格式）', // 6c51d24e
    'bkc.row.left': '不在此备份中：{list}', // ac533f2f
    'bkc.restore.stopStart': '如果程序正在运行，还原时会将其停止，还原后会重新启动。', // 21bf3673
    'bkc.restore.programLost': '程序的当前文件和数据会被替换为备份中的内容', // 1bc2774a
    'bkc.restore.secretsKept': '程序在此服务器上的设置和机密值保持不变', // 09ea1fd3
    'bkc.restore.programKept': '程序保持不变：此备份不包含它', // b35b8a21
    'bkc.restore.appsKept': '{apps} 保持不变：此版本的面板不会还原它', // a2e38a06
    'bkc.result.started': '已还原。程序已重新启动并正常响应。', // bac02d0c
    'bkc.result.notStarted': '备份已还原，但程序未启动', // 82c0fcf1
    'bkc.result.leftStopped': '备份已还原；程序保持停止状态', // f53482b2
    'bkc.result.failedLeftStopped': '程序保持停止状态', // bb9671a7
    'bkc.result.failedStarted': '程序已使用之前的文件重新启动。', // 58f27d66
    'bkc.result.unknown': '尚不清楚程序是否已重新启动', // 680c460f
    'bkc.result.notSetUp': '程序的文件已还原，但此网站上没有设置任何程序', // 974893e6
    'bkc.why.held': '管理员已对程序设置安全锁定。', // b40d1ad0
    'bkc.why.suspended': '此订阅已暂停。', // 0699b73b
    'bkc.why.sandbox_reduced': '此服务器不执行完整的沙箱，且管理员尚未接受这一点。', // 43ef0218
    'bkc.why.files_unknown': '未能完成将之前的文件放回原处，因此程序文件的状态不明确。保险副本会保留。', // 4d768cbd
    'bkc.why.restore_unknown': '还原期间服务器没有响应，因此尚不清楚是否已完成。', // 6863558b
    'bkc.why.gate_unread': '无法读取是否允许启动程序。', // d9770511
    'bkc.why.restart_loop': '它在启动后立即反复停止。', // dc6e6471
    'bkc.why.not_listening': '它正在运行，但未及时在其端口上响应。', // 46875874
    'bkc.why.start_failed': '它在启动过程中停止。', // cf168776
    'bkc.why.oom': '它使用的内存超出了限制。', // 3a4164c3
    'bkc.why.port_taken': '另一个程序已在使用其端口。', // 781471f2
    'bkc.why.listens_elsewhere': '它在并非此服务器自己的地址上监听，因此已被停止。', // 038f051c
    'bkc.why.other': '服务器给出了其他原因；“程序”部分会显示该原因。', // 68ccff17
    'bkc.next.programs': '请打开“程序”部分：其日志会显示原因。解决后，请在那里启动程序。', // 859d5c79
    'bkc.next.startLater': '解决此问题后，请在“程序”部分启动程序。', // 2124e7f0
    'bkc.next.check': '请打开“程序”部分查看它是否在运行；如果没有，请在那里启动它。', // d815c515
    'bkc.next.setUp': '请在“程序”部分设置该程序并进行部署。', // 5a300a38
    'err.BACKUP_RESTORE_PROGRAM_BUSY': '该网站的程序正在部署或移除，因此还原未启动，未更改任何内容。请等待其在“程序”部分结束，然后重新还原。', // 2b4be091
    'err.BACKUP_RESTORE_PROGRAM_UNKNOWN': '服务器未就该网站的程序作出响应，因此还原未启动，或其结果尚不清楚。请检查该网站和“程序”部分；如果程序已停止，请在那里启动它。', // bb1c1da8
    'err.BACKUP_RESTORE_PROGRAM_STOP_FAILED': '无法停止该网站的程序，因此还原未启动，未更改任何内容。服务器给出的原因见下方；请在“程序”部分检查该程序。', // 5f725bda
    'err.BACKUP_RESTORE_NOT_FOUND': '此备份不在服务器上该网站的备份之列（已被删除，或属于另一个网站），因此未还原任何内容，网站未作更改。请从此网站的列表中选择备份。', // 48fcd384
    'err.BACKUP_RESTORE_OTHER_SITE': '此备份是为另一个网站创建的，因此不会在此网站上还原；未还原任何内容，网站未作更改。请选择此网站的备份，或在创建该备份的网站上还原它。', // bd4e77bc
    'err.BACKUP_RESTORE_NO_SPACE': '服务器的磁盘没有空间解压此备份，因此未还原任何内容，网站未作更改。由服务器管理员释放服务器上的磁盘空间；然后请重新还原。', // cb575733
    'err.BACKUP_RESTORE_SITE_ACCOUNT': '找不到该网站在服务器上自己的账户（程序文件归其所有），因此未还原任何内容，网站未作更改。由服务器管理员检查该网站的托管账户；然后请重新还原。', // 635c6f06
    'siteConfig.tab': '配置文件', // f1c216dd
    'siteConfig.title': '该网站的 nginx 配置文件', // 4f7b3268
    'siteConfig.checking': '正在读取此网站的配置文件…', // e7a07360
    'siteConfig.unknownRead': '暂时无法读取此网站配置文件的状态。这并不表示该文件有问题，也未更改任何内容。请重试。', // eb0045ac
    'siteConfig.unknownState.title': '此文件的状态尚不清楚', // f7ff5daa
    'siteConfig.unknownState.body': '此服务器上的 CelikPanel 辅助服务比面板旧，无法说明此文件是否被更改过。未更改任何内容。此服务器上的更新完成后，请重新加载此页面；届时会显示该文件的状态。', // 63a211a2
    'siteConfig.managed.title': 'CelikPanel 的文本，未更改', // 69839ed3
    'siteConfig.managed.body': '此文件与 CelikPanel 上次写入的内容完全一致，因此当您更改此网站的设置时，CelikPanel 会使其保持最新。', // 4cd9474e
    'siteConfig.include': '请将您自己用于此网站的 nginx 指令放入 {dir} 中的 .conf 文件。CelikPanel 绝不会向那里写入，并且 CelikPanel 对此网站所作的每次更改都会保留它们。', // db8dc7b7
    'siteConfig.file': '文件', // 50009ce1
    'siteConfig.ownerEdited.title': '配置在 CelikPanel 之外被编辑', // da77ccc5
    'siteConfig.foreign.title': '配置在 CelikPanel 之外被替换', // 80909fee
    'siteConfig.unknownOrigin.title': '无法识别为 CelikPanel 的配置', // 27b0e786
    'siteConfig.kept.body': '此文件不是 CelikPanel 上次写入的文本，因此 CelikPanel 将其原样保留。在您于下方作出选择之前，您在 CelikPanel 中对此网站所作的更改（设置、证书、托管类型、PHP 版本）不会应用到该文件。nginx 会继续使用此文件提供该网站。', // d8223fb0
    'siteConfig.unknownOrigin.body': '此文件在此版本的 CelikPanel 之前就已存在，并且与较早的 CelikPanel 版本为此网站写入的所有文本都不同，因此其中可能有您的修改。CelikPanel 将其原样保留。在您于下方作出选择之前，您在 CelikPanel 中对此网站所作的更改不会应用到该文件。nginx 会继续使用此文件提供该网站。', // 2b833d8b
    'siteConfig.keptByChoice': '您已于 {date} 选择保留此文件。CelikPanel 不会更改它；您在 CelikPanel 中对此网站所作的更改不会应用到该文件。您可以随时采用 CelikPanel 的文本。', // 198ed4bc
    'siteConfig.choose': '选择如何处理此文件', // ea69a416
    'siteConfig.take': '采用 CelikPanel 的', // 114c9b2f
    'siteConfig.take.hint': '首先会在旁边将您的文件保留为带日期的副本，然后用 CelikPanel 的文本替换它，并重新加载 nginx。如果 nginx 拒绝，则会将您的文件放回原处。带日期的副本会保留。', // 231d0247
    'siteConfig.take.confirm': '替换文件', // 5f11f432
    'siteConfig.take.confirmText': '您的文件将保留为 {path}.celikpanel-backup-<日期和时间>，然后被 CelikPanel 的文本替换，并重新加载 nginx。', // e93a2e7a
    'siteConfig.keep': '保留我的', // 0335c833
    'siteConfig.keep.hint': '您的文件会逐字节保持原样。CelikPanel 会记录您的选择，只有在文件发生更改时才会再次询问。', // d8c489f7
    'siteConfig.merge': '手动合并', // 3b72523c
    'siteConfig.merge.short': '由您自行在服务器上编辑该文件；此处不会执行任何操作。', // 2c2f82cc
    'siteConfig.merge.hint': 'CelikPanel 的文本位于 {pending}。请在服务器上编辑 {path}，并加入您需要的内容。如需将该文件交还给 CelikPanel，请将 {pending} 复制覆盖到 {path}。然后请自行检查并重新加载 nginx，再重新加载此页面。', // 0975ff36
    'siteConfig.merge.noPending': '请在服务器上编辑 {path}，并从下方的差异中加入您需要的内容。', // 644750a6
    'siteConfig.cancel': '取消', // 19766ed6
    'siteConfig.diff.title': '差异：您的文件（−）与 CelikPanel 的文本（+）', // 9fb7ec81
    'siteConfig.diff.none': '无法显示此文件的差异。', // 6dddbe92
    'siteConfig.diff.truncated': '差异过长，无法在此处完整显示；其余部分未予显示。', // 6a08b2cb
    'siteConfig.missing.title': '配置文件缺失', // 08e6f903
    'siteConfig.missing.body': '此网站的 nginx 配置文件不存在。CelikPanel 未重新创建它，因为移除它可能是您的选择；没有它，nginx 在下次重启或重新加载时无法加载此网站。在该文件重新存在之前，您在 CelikPanel 中对此网站所作的更改不会应用。', // 55c4ac9c
    'siteConfig.recreate': '重新创建', // 15efb691
    'siteConfig.recreate.hint': 'CelikPanel 会写入其用于此网站的文本，并重新加载 nginx。', // 135ac47b
    'siteConfig.unreadable.title': '无法读取或替换该配置文件', // 983f4b96
    'siteConfig.unreadable.symlink': '它是指向另一个文件的链接。CelikPanel 不会跟随或替换链接，因此将该链接原样保留。', // 69176c7a
    'siteConfig.unreadable.not_regular': '它不是普通文件（例如是一个文件夹）。CelikPanel 将其原样保留。', // 96e6228c
    'siteConfig.unreadable.permission': 'CelikPanel 没有读取它的权限。CelikPanel 将其原样保留。', // 59655120
    'siteConfig.unreadable.too_large': '它超出了 CelikPanel 可读取的大小（4 MiB）。CelikPanel 将其原样保留。', // 6a7d34f1
    'siteConfig.unreadable.read_failed': '读取失败。CelikPanel 将其原样保留。', // ef8a2785
    'siteConfig.unreadable.write_refused': '无法替换它（例如已用 chattr +i 锁定，禁止更改）。CelikPanel 将该文件及其链接原样保留。', // 16c91925
    'siteConfig.done.keep': '已记录：您的文件原样保留。', // 345cc45b
    'siteConfig.done.take': 'CelikPanel 的文本已就位，并已重新加载 nginx。您的文件保留为 {backup}。', // d781a68f
    'siteConfig.done.recreate': '文件已重新创建，并已重新加载 nginx。', // 7385255d
    'siteConfig.notice.kept': '此网站的 nginx 配置文件在 CelikPanel 之外被更改。CelikPanel 将其保留，并正在等待您的选择。', // 92791b00
    'siteConfig.notice.missing': '此网站的 nginx 配置文件缺失。CelikPanel 未重新创建它。请打开该域名的“配置文件”页面重新创建。', // 773a11c8
    'siteConfig.notice.unreadable': '无法读取或替换此网站的 nginx 配置文件。CelikPanel 将其原样保留。由服务器管理员检查；原因见该域名的“配置文件”页面。', // cdfa2b9f
    'siteConfig.notice.open': '打开配置文件', // 36382611
    'siteConfig.list.firstState': '网站配置文件：{adopted}个被识别为 CelikPanel 的文件并已接管；{left}个因与所有已知的 CelikPanel 文本都不同而未作改动。打开某个域名即可查看其文件。除非您希望 CelikPanel 重新管理未改动的文件，否则无需任何操作。', // 3fe23615
    'siteConfig.list.badge.kept': '配置文件：需要您作出选择', // 5cba5aac
    'siteConfig.list.badge.missing': '配置文件缺失', // 08e6f903
    'siteConfig.list.badge.unreadable': '无法读取配置文件', // facf236c
    'siteConfig.adopted.start': '它与 {release} 在面板启动或保存设置后写入的文本完全一致，因此 CelikPanel 已将其接管。', // 54bc1902
    'siteConfig.adopted.creation': '它与 {release} 在创建该网站时写入的文本完全一致，因此 CelikPanel 已将其接管。', // 47356c3c
    'siteConfig.unreadable.next.symlink': '由服务器管理员将该链接替换为普通文件，或将其移走，然后选择“重新检查”。', // ec58512e
    'siteConfig.unreadable.next.permission': '由服务器管理员使该文件可由 root 读取，然后选择“重新检查”。', // b47515c9
    'siteConfig.unreadable.next.other': '由服务器管理员解决服务器报告的问题，然后选择“重新检查”。', // 68b49a79
    'siteConfig.unreadable.next.detail': '服务器报告的内容：{detail}', // e583ea2b
    'siteConfig.unreadable.meanwhile': '在此期间，您在 CelikPanel 中对此网站所作的更改不会应用到该文件。', // 73d1d149
    'siteConfig.diff.here': '（在此服务器上）', // db47733a
    'siteConfig.diff.panel': 'CelikPanel 的文本', // b26b8170
    'siteConfig.notice.keptByChoice': '已按您的选择保留此网站的 nginx 配置文件；CelikPanel 的文本保存在其旁边。', // c26fded7
    'siteConfig.notice.certificate': '此网站的新证书已准备好，但其 nginx 配置文件仍在使用之前的证书。', // f3ccaa3a
    'siteConfig.notice.certificateValidation': '此网站上次的证书申请或续期因其 nginx 配置文件而停止。请选择如何处理该文件，然后重新申请证书。', // c7bd0491
    'siteConfig.certificate.ready.title': '新证书已准备好，尚未使用', // 27cd719c
    'siteConfig.certificate.ready.body': 'CelikPanel 已为此网站获取新证书，但您的配置文件仍指向之前的证书；在您处理之前，nginx 会继续使用之前的证书。请在下方采用 CelikPanel 的文本（CelikPanel 会替换该文件并重新加载 nginx），或将您文件中的两行证书内容改为此处所示的内容；然后自行检查并重新加载 nginx，再选择“保留我的”。', // ea68dece
    'siteConfig.certificate.ready.referenced': '您的文件现在已指向新证书。如果尚未进行，请检查并重新加载 nginx，然后选择“保留我的”以记录。', // f6350218
    'siteConfig.certificate.lines': '用于您的文件的证书行', // 7af97c96
    'siteConfig.certificate.servedDays': '使用中的证书将于 {date} 到期（还剩{days}天）。', // 75683328
    'siteConfig.certificate.servedExpired': '使用中的证书已于 {date} 过期。', // bf54e4c9
    'siteConfig.certificate.validation.title': '使用此文件无法验证证书', // ba8a3ae8
    'siteConfig.certificate.validation.include_missing': '此服务器上的 nginx 未以此网站的名称提供 CelikPanel 的证书验证，因此 CelikPanel 无法在不更改您文件的情况下申请或续期证书。请在下方采用 CelikPanel 的文本（CelikPanel 会替换该文件并重新加载 nginx），或将此处所示的那一行添加到您文件中在端口 80 上监听的 server 块；然后自行检查并重新加载 nginx，再选择“保留我的”。', // a2cdbf04
    'siteConfig.certificate.validation.names_missing': '该证书还涵盖仅用于验证的名称，例如 mail.{domain}，而此服务器上的 nginx 未以该名称提供 CelikPanel 的验证文件。请在下方采用 CelikPanel 的文本（CelikPanel 会替换该文件并重新加载 nginx），或将差异中该名称的 server 块复制到您的文件；然后自行检查并重新加载 nginx，再选择“保留我的”。', // 87b1ede1
    'siteConfig.certificate.validation.challenge_kept': 'CelikPanel 文件夹（{dir}）中的验证文件在 CelikPanel 之外被更改，因此 CelikPanel 将其保留。由服务器管理员撤销该更改或移除该文件，然后重新加载此页面。', // 4a4eb515
    'siteConfig.certificate.validation.challenge_failed': 'CelikPanel 无法将其验证文件放入 {dir}，或 nginx 拒绝了包含该文件的配置。由服务器管理员检查 nginx 的错误输出，然后重新加载此页面。', // ca2c905f
    'siteConfig.certificate.validation.ready': '请在“安全”部分重新申请证书；对于30天内到期的现有证书，续期检查也会重试。', // 07b448fd
    'siteConfig.certificate.validation.readyTitle': 'nginx 现已为此网站提供证书验证', // 404a5bcc
    'siteConfig.certificate.validation.unknownTitle': '尚不清楚使用此文件能否验证证书', // d7d9ceaf
    'siteConfig.certificate.validation.unknown': '暂时无法检查您的文件是否允许进行验证，因为此服务器上的 nginx 没有响应。这并不表示该文件有问题，也未更改任何内容。由服务器管理员检查 nginx 是否正在运行，然后重新加载此页面。', // 478bacb2
    'siteConfig.certificate.validation.unknownAddress': 'CelikPanel 无法检查 nginx 是否为此网站提供证书验证：该网站在 {address} 上监听，而此服务器无法从自身访问该地址。这并不表示有问题，也未更改任何内容。证书申请仍会发送；如果证书颁发机构无法访问 {address}，其响应会说明，之后由服务器管理员更正其指出的问题并重新申请证书。', // 8eb1cf01
    'siteConfig.certificate.validation.probe': '此服务器上 nginx 的响应：HTTP {status}（针对 {name}）。', // ccc88f1e
    'siteConfig.certificate.schedule': '如果此网站有30天内到期的证书，续期检查大约每12小时会重新查看一次。从“安全”部分发起的申请不会重试；请在处理之后重新申请。', // e0362a4b
    'siteConfig.certificate.includeLine': '需要添加的行', // 41cc1cca
    'siteConfig.managedDir': 'CelikPanel 将此网站中属于自己的部分（证书验证）写入 {dir}。请保留此文件中包含它的那些行。', // e20f27d1
    'siteConfig.unwritable.title': 'CelikPanel 无法替换此文件', // dcfdf9ed
    'siteConfig.unwritable.body': '未写入对此网站的上次更改：此服务器拒绝替换该文件（{error}）。CelikPanel 将该文件及其链接原样保留，nginx 会继续使用它提供该网站。', // 98f8ae87
    'siteConfig.unwritable.bodyNoError': '未写入对此网站的上次更改：此服务器拒绝替换该文件。CelikPanel 将该文件及其链接原样保留，nginx 会继续使用它提供该网站。', // d3a895fc
    'siteConfig.unwritable.protection.immutable': '该文件在此服务器上受写保护（已设置其不可更改属性）。', // 3dc8228b
    'siteConfig.unwritable.protection.append_only': '该文件在此服务器上被设置为仅可追加。', // 2eee71fd
    'siteConfig.unwritable.protection.directory_immutable': '包含该文件的文件夹在此服务器上受写保护。', // 0cde0bc9
    'siteConfig.unwritable.protection.read_only_filesystem': '包含该文件的文件系统以只读方式挂载。', // 3b99f918
    'siteConfig.unwritable.protection.none': '目前未发现该文件有写保护。', // 7f200361
    'siteConfig.unwritable.next.flag': '由服务器管理员决定：如需允许 CelikPanel 更新该文件，请移除保护，例如使用 {command}；或将其原样保留。CelikPanel 不会更改它。', // c9ffbc55
    'siteConfig.unwritable.next.readOnly': '由服务器管理员决定：如需允许 CelikPanel 更新该文件，请使该文件系统重新可写；或将其原样保留。CelikPanel 不会更改它。', // 0af1d465
    'siteConfig.unwritable.next.none': 'CelikPanel 会在下次面板启动或下次保存此网站的更改时写入其文本；无需其他操作。如果届时该文件再次受到保护，此页面会说明。', // 3d38e13b
    'siteConfig.unwritable.next.unknown': '由服务器管理员查明服务器拒绝的原因（面板日志会指出：sudo journalctl -u celikpanel-panel | grep "site configuration"），然后排除原因，或将该文件原样保留。CelikPanel 不会更改它。', // 8fdfd85a
    'siteConfig.unwritable.resume': '在此之前，您在 CelikPanel 中对此网站所作的更改不会应用到该文件。处理之后，请选择“重新检查”。', // 5e581fdd
    'siteConfig.unwritable.diff': 'CelikPanel 要写入的内容：您的文件（−）与 CelikPanel 的文本（+）', // 3d8023c3
    'siteConfig.recheck': '重新检查', // fb7099ad
    'siteConfig.notice.unwritable': '无法在此服务器上替换此网站的 nginx 配置文件。CelikPanel 将其原样保留。由服务器管理员检查；原因见该域名的“配置文件”页面。', // 48e88293
    'siteConfig.list.badge.unwritable': '无法替换配置文件', // 662205c9
    'siteConfig.list.badge.unknown': '无法读取某个配置文件；状态尚不清楚', // c26e3eb1
    'siteConfig.held.title': '该文件又可以替换了', // 02add311
    'siteConfig.held.body': '目前未发现此文件有写保护，且它仍是 CelikPanel 自己之前的文本。对此网站的上次更改尚未写入其中。', // 0bc83103
    'siteConfig.held.auto': 'CelikPanel 会在下次面板启动或下次保存此网站的更改时写入其文本；无需其他操作。', // a9258ead
    'siteConfig.apply': '立即写入 CelikPanel 的文本', // acdd8675
    'siteConfig.apply.hint': '只会写入此网站的文件，然后重新加载 nginx。如果 nginx 拒绝该文本，则会将文件恢复到现在的状态。', // 194dfdea
    'siteConfig.held.diff': 'CelikPanel 将写入的内容：现在的文件（−）与 CelikPanel 的文本（+）', // 20d17d07
    'siteConfig.done.apply': 'CelikPanel 的文本已就位，并已重新加载 nginx。', // c0d37df2
    'siteConfig.editedUnwritable.title': '在 CelikPanel 之外被编辑，且此服务器拒绝替换它', // 29b1da95
    'siteConfig.editedUnwritable.body': '此文件不是 CelikPanel 上次写入的文本，因此 CelikPanel 将其原样保留；nginx 会继续使用它提供该网站。', // e8a7f0e6
    'siteConfig.editedUnwritable.refused': '未能采用 CelikPanel 的文本：此服务器不允许替换该文件（{error}）。', // 6ff962b2
    'siteConfig.editedUnwritable.refusedNoError': '未能采用 CelikPanel 的文本：此服务器不允许替换该文件。', // 20b4c5c1
    'siteConfig.editedUnwritable.next.flag': '由服务器管理员决定：如需采用 CelikPanel 的文本，请先移除保护，例如使用 {command}，然后选择“重新检查”；或通过“保留我的”保留您的文件。', // fb32aed4
    'siteConfig.files.title': '此网站的配置文件', // 2596ba82
    'siteConfig.files.kind.nginx_vhost': 'nginx 配置', // 5fd6fcc8
    'siteConfig.files.kind.php_pool': 'PHP-FPM 池（此网站的 PHP 进程设置）', // 331848dc
    'siteConfig.files.kind.app_unit': '应用单元（启动此网站应用的文件）', // bde48415
    'siteConfig.files.state.managed_unchanged': 'CelikPanel 的文本，未更改', // 69839ed3
    'siteConfig.files.state.held': '又可以替换了', // 19fb4a75
    'siteConfig.files.state.owner_edited': '在 CelikPanel 之外被编辑', // 28106b47
    'siteConfig.files.state.foreign': '在 CelikPanel 之外被替换', // 5c776587
    'siteConfig.files.state.unknown_origin': '无法识别为 CelikPanel 的文本', // ac56ef5f
    'siteConfig.files.state.absent': '缺失', // 6be36ca4
    'siteConfig.files.state.unreadable': '无法读取或替换', // c7a9d7f3
    'siteConfig.files.state.unwritable': '无法替换', // eb606d60
    'siteConfig.files.state.unknown': '状态尚不清楚：服务器没有响应。未更改任何内容；请选择“重新检查”。', // e82f026d
    'siteConfig.php_pool.title': '该网站的 PHP-FPM 池文件', // a0247826
    'siteConfig.php_pool.managed.body': '此文件与 CelikPanel 上次写入的内容完全一致，因此当您保存此网站的 PHP 设置或切换其 PHP 版本时，CelikPanel 会使其保持最新。', // efe52524
    'siteConfig.php_pool.kept.body': '此文件不是 CelikPanel 上次写入的文本，因此 CelikPanel 将其原样保留，包括您添加的每一行。在您于下方作出选择之前，会拒绝保存此网站的 PHP 设置或切换其 PHP 版本；PHP-FPM 会继续使用您的文件运行该网站。', // 1357bb3f
    'siteConfig.php_pool.unknownOrigin.body': '此文件在此版本的 CelikPanel 之前就已存在，并且与较早的 CelikPanel 版本为此网站写入的所有文本都不同，因此其中可能有您的修改。CelikPanel 将其原样保留。在您于下方作出选择之前，会拒绝保存此网站的 PHP 设置或切换其 PHP 版本。', // fad9d02b
    'siteConfig.php_pool.keptByChoice': '您已于 {date} 选择保留此文件。CelikPanel 不会更改它；在保留期间，会一直拒绝保存此网站的 PHP 设置或切换其 PHP 版本。您可以随时采用 CelikPanel 的文本。', // 55370235
    'siteConfig.php_pool.take.hint': '首先会在旁边将您的文件保留为带日期的副本，然后用 CelikPanel 的文本替换它，并重新加载 PHP-FPM。您添加的行不在 CelikPanel 的文本中。如果 PHP-FPM 拒绝，则会将您的文件放回原处。带日期的副本会保留。', // 798494a6
    'siteConfig.php_pool.take.confirmText': '您的文件将保留为 {path}.celikpanel-backup-<日期和时间>，然后被 CelikPanel 的文本替换，并重新加载 PHP-FPM。', // f9b69254
    'siteConfig.php_pool.merge.hint': 'CelikPanel 的文本位于 {pending}。请在服务器上编辑 {path}，并加入您需要的内容。如需将该文件交还给 CelikPanel，请将 {pending} 复制覆盖到 {path}。然后请自行检查并重新加载 PHP-FPM，再重新加载此页面。', // 2f287641
    'siteConfig.php_pool.missing.body': '此网站的 PHP-FPM 池文件不存在。CelikPanel 未重新创建它，因为移除它可能是您的选择；没有它，此网站的 PHP 页面在 PHP-FPM 下次重新加载后会停止工作。在重新创建之前，会拒绝保存此网站的 PHP 设置。', // caed31fa
    'siteConfig.php_pool.recreate.hint': 'CelikPanel 会写入其用于此网站的池文本，并重新加载 PHP-FPM。', // a6b7a0fa
    'siteConfig.php_pool.done.take': 'CelikPanel 的文本已就位，并已重新加载 PHP-FPM。您的文件保留为 {backup}。', // 49d8a9a6
    'siteConfig.php_pool.done.recreate': '池文件已重新创建，并已重新加载 PHP-FPM。', // 208ec2ff
    'siteConfig.php_pool.done.apply': 'CelikPanel 的文本已就位，并已重新加载 PHP-FPM。', // 7a265e0f
    'siteConfig.php_pool.unwritable.body': '未写入对此网站的池的上次更改：此服务器拒绝替换该文件（{error}）。CelikPanel 将该文件原样保留，PHP-FPM 会继续使用它运行该网站。', // 809529b9
    'siteConfig.php_pool.unwritable.bodyNoError': '未写入对此网站的池的上次更改：此服务器拒绝替换该文件。CelikPanel 将该文件原样保留，PHP-FPM 会继续使用它运行该网站。', // 083adaf9
    'siteConfig.php_pool.unwritable.next.none': '请选择“重新检查”：之后 CelikPanel 会提供立即写入其文本的选项。下次保存此网站的 PHP 设置时也会写入。', // 85d44fe1
    'siteConfig.php_pool.held.auto': 'CelikPanel 会在下次保存此网站的 PHP 设置时写入其文本；无需其他操作。', // 95b6c3db
    'siteConfig.php_pool.apply.hint': '只会写入此网站的池文件，然后重新加载 PHP-FPM。如果 PHP-FPM 拒绝该文本，则会将文件恢复到现在的状态。', // e1f3beda
    'siteConfig.php_pool.editedUnwritable.body': '此文件不是 CelikPanel 上次写入的文本，因此 CelikPanel 将其原样保留；PHP-FPM 会继续使用它运行该网站。', // 4f7a65b2
    'siteConfig.php_pool.adopted.start': '它与 {release} 为此网站的池写入的文本完全一致，因此 CelikPanel 将其识别为自己的文本。下次保存 PHP 设置时，会以 CelikPanel 的文件头重新写入它。', // b79aa37f
    'siteConfig.php_pool.owner': 'PHP-FPM 没有单独存放您自己的池设置的位置，因此这些设置应放在此文件中。对于包含您的行的池文件，CelikPanel 会将其保留，并在重新写入之前询问；差异会准确显示哪些行是您的。', // d4f9c0d2
    'siteConfig.app_unit.title': '该网站的应用单元文件', // c310058c
    'siteConfig.app_unit.managed.body': '此文件与 CelikPanel 上次写入的内容完全一致，因此当您更改此网站的应用设置（启动命令、端口、Node.js 版本）时，CelikPanel 会使其保持最新。', // 1faf73a5
    'siteConfig.app_unit.kept.body': '此文件不是 CelikPanel 上次写入的文本，因此 CelikPanel 将其原样保留。在您于下方作出选择之前，会拒绝更改此网站的应用设置；应用会继续使用您的文件运行。', // 2f45e41a
    'siteConfig.app_unit.unknownOrigin.body': '此文件在此版本的 CelikPanel 之前就已存在，并且与较早的 CelikPanel 版本为此网站写入的所有文本都不同，因此其中可能有您的修改。CelikPanel 将其原样保留。在您于下方作出选择之前，会拒绝更改此网站的应用设置。', // b1544ac0
    'siteConfig.app_unit.keptByChoice': '您已于 {date} 选择保留此文件。CelikPanel 不会更改它；在保留期间，会一直拒绝更改此网站的应用设置。您可以随时采用 CelikPanel 的文本。', // 56fcd56f
    'siteConfig.app_unit.take.hint': '首先会在旁边将您的文件保留为带日期的副本，然后用 CelikPanel 的文本替换它，systemd 会重新加载它，并重启正在运行的应用。如果 systemd 不接受，则会将您的文件放回原处。带日期的副本会保留。', // 3d6cd3fc
    'siteConfig.app_unit.take.confirmText': '您的文件将保留为 {path}.celikpanel-backup-<日期和时间>，然后被 CelikPanel 的文本替换；systemd 会重新加载它，并重启正在运行的应用。', // 986196c3
    'siteConfig.app_unit.merge.hint': 'CelikPanel 的文本位于 {pending}。请在服务器上编辑 {path}，并加入您需要的内容。如需将该文件交还给 CelikPanel，请将 {pending} 复制覆盖到 {path}。然后请自行运行 sudo systemctl daemon-reload（systemd 会重新读取其文件），再重新加载此页面。', // dbc7ea59
    'siteConfig.app_unit.missing.body': '此网站的应用单元文件不存在。CelikPanel 未重新创建它，因为移除它可能是您的选择；没有它，服务器重启后应用不会再启动。在重新创建之前，会拒绝更改此网站的应用设置。', // d874ed13
    'siteConfig.app_unit.recreate.hint': 'CelikPanel 会写入其用于此网站的单元文本，重新加载 systemd 并启动应用。', // fa6c5cb6
    'siteConfig.app_unit.done.take': 'CelikPanel 的文本已就位，systemd 已重新加载它。您的文件保留为 {backup}。', // d059be6c
    'siteConfig.app_unit.done.recreate': '单元文件已重新创建，应用已启动。', // 6c1fa24e
    'siteConfig.app_unit.done.apply': 'CelikPanel 的文本已就位，systemd 已重新加载它，应用已重启。', // 6b942d8f
    'siteConfig.app_unit.unwritable.body': '未写入对此网站的应用的上次更改：此服务器拒绝替换单元文件（{error}）。CelikPanel 将该文件原样保留，应用会继续使用它运行。', // 19a9c22f
    'siteConfig.app_unit.unwritable.bodyNoError': '未写入对此网站的应用的上次更改：此服务器拒绝替换单元文件。CelikPanel 将该文件原样保留，应用会继续使用它运行。', // f63520a3
    'siteConfig.app_unit.unwritable.next.none': '请选择“重新检查”：之后 CelikPanel 会提供立即写入其文本的选项。下次保存此网站的应用设置时也会写入。', // 41989f43
    'siteConfig.app_unit.held.auto': 'CelikPanel 会在下次保存此网站的应用设置时写入其文本；无需其他操作。', // 2b493f58
    'siteConfig.app_unit.apply.hint': '只会写入此网站的单元文件；systemd 会重新加载它，并重启应用。如果 systemd 不接受，则会将文件恢复到现在的状态。', // e36c750a
    'siteConfig.app_unit.editedUnwritable.body': '此文件不是 CelikPanel 上次写入的文本，因此 CelikPanel 将其原样保留；应用会继续使用它运行。', // 4edf2bca
    'siteConfig.app_unit.adopted.start': '它与 {release} 为此网站的应用写入的文本完全一致，因此 CelikPanel 将其识别为自己的文本。下次保存应用设置时，会以 CelikPanel 的文件头重新写入它。', // 665090de
    'siteConfig.app_unit.include': '请将您自己用于此应用的设置放入 {dir} 中的 .conf 文件（systemd 附加配置文件（drop-in）：systemd 会读取的小型附加设置文件），然后运行 sudo systemctl daemon-reload（systemd 会重新读取其文件）。CelikPanel 绝不会写入或移除该文件夹，并且 CelikPanel 对此单元所作的每次更改都会保留您的设置。', // 148130ef
    'siteConfig.notice.php_pool.kept': '此网站的 PHP-FPM 池文件在 CelikPanel 之外被更改。CelikPanel 将其保留，并正在等待您的选择。', // 576fb7b6
    'siteConfig.notice.php_pool.keptByChoice': '已按您的选择保留此网站的 PHP-FPM 池文件；在保留期间，会一直拒绝保存其 PHP 设置。', // 3d994e8f
    'siteConfig.notice.php_pool.missing': '此网站的 PHP-FPM 池文件缺失。CelikPanel 未重新创建它。请打开该域名的“配置文件”页面重新创建。', // bc73a565
    'siteConfig.notice.php_pool.unreadable': '无法读取或替换此网站的 PHP-FPM 池文件。CelikPanel 将其原样保留。由服务器管理员检查；原因见该域名的“配置文件”页面。', // 8bf5c6a1
    'siteConfig.notice.php_pool.unwritable': '无法在此服务器上替换此网站的 PHP-FPM 池文件。CelikPanel 将其原样保留。由服务器管理员检查；原因见该域名的“配置文件”页面。', // ba55aada
    'siteConfig.notice.app_unit.kept': '此网站的应用单元文件在 CelikPanel 之外被更改。CelikPanel 将其保留，并正在等待您的选择。', // eab95849
    'siteConfig.notice.app_unit.keptByChoice': '已按您的选择保留此网站的应用单元文件；在保留期间，会一直拒绝更改其应用设置。', // 61b0cbd4
    'siteConfig.notice.app_unit.missing': '此网站的应用单元文件缺失。CelikPanel 未重新创建它。请打开该域名的“配置文件”页面重新创建。', // 95472b92
    'siteConfig.notice.app_unit.unreadable': '无法读取或替换此网站的应用单元文件。CelikPanel 将其原样保留。由服务器管理员检查；原因见该域名的“配置文件”页面。', // cb0c592d
    'siteConfig.notice.app_unit.unwritable': '无法在此服务器上替换此网站的应用单元文件。CelikPanel 将其原样保留。由服务器管理员检查；原因见该域名的“配置文件”页面。', // 5745e91a
    'siteConfig.service.php_pool.not_reloaded.config_refused_elsewhere': '之前的文件已放回原处。未重新加载 PHP-FPM，因为其配置因另一个文件而被拒绝 — PHP-FPM 会继续使用之前加载的配置运行。请解决检查指出的问题（{line}），然后自行重新加载 PHP-FPM。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // 2e139e4d
    'siteConfig.service.php_pool.not_reloaded': '之前的文件已放回原处。未重新加载 PHP-FPM，因为其配置因另一个文件而被拒绝 — PHP-FPM 会继续使用之前加载的配置运行。由服务器管理员解决 PHP-FPM 检查指出的问题，然后重新加载 PHP-FPM。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // 832f0130
    'siteConfig.service.php_pool.not_reloaded.stopped': '之前的文件已放回原处。PHP-FPM 目前未在运行，因此未重新加载；其配置因另一个文件而被拒绝。请解决检查指出的问题（{line}），然后自行启动 PHP-FPM。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // 46ccda0d
    'siteConfig.service.php_pool.not_reloaded.stopped.plain': '之前的文件已放回原处。PHP-FPM 目前未在运行，因此未重新加载；其配置因另一个文件而被拒绝。由服务器管理员解决 PHP-FPM 检查指出的问题，然后启动 PHP-FPM。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // 80cc5cfd
    'siteConfig.service.php_pool.not_running': '之前的文件已放回原处。此次更改之前 PHP-FPM 未在运行，因此 CelikPanel 既未重新加载也未启动它。请自行启动 PHP-FPM，然后重新选择。', // dfcb5dbc
    'siteConfig.service.app_unit.not_reloaded.config_refused_elsewhere': '之前的单元文件已放回原处，systemd 已重新读取它。未重启应用，因为 systemd-analyze verify 拒绝了该单元 — 应用会按启动时的状态继续运行。请解决检查指出的问题（{line}），然后自行重启应用。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // dd146497
    'siteConfig.service.app_unit.not_reloaded.check_unavailable': '之前的单元文件已放回原处，systemd 已重新读取它。未重启应用，因为无法在此服务器上运行该单元的检查（systemd-analyze 缺失或未完成） — 应用会按启动时的状态继续运行。检查该单元后，请自行重启应用。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // aad21d06
    'siteConfig.service.app_unit.not_reloaded': '之前的单元文件已放回原处，systemd 已重新读取它。未重启应用，因为该单元的检查未通过 — 应用会按启动时的状态继续运行。由服务器管理员解决检查指出的问题，然后重启应用。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // aa5c665c
    'siteConfig.service.app_unit.not_reloaded.stopped': '之前的单元文件已放回原处，systemd 已重新读取它。应用目前未在运行，因此未重启；systemd-analyze verify 拒绝了该单元。请解决检查指出的问题（{line}），然后自行启动应用。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // b7611184
    'siteConfig.service.app_unit.not_reloaded.stopped.plain': '之前的单元文件已放回原处，systemd 已重新读取它。应用目前未在运行，因此未重启；该单元的检查未通过。由服务器管理员解决检查指出的问题，然后启动应用。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // 713baadc
    'siteConfig.service.app_unit.not_reloaded.check_unavailable.stopped': '之前的单元文件已放回原处，systemd 已重新读取它。应用目前未在运行，且 CelikPanel 未启动它，因为无法在此服务器上运行该单元的检查。请检查该单元并自行启动应用。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // fc5237a6
    'siteConfig.service.app_unit.not_running': '之前的单元文件已放回原处，systemd 已重新读取它。此次更改之前应用未在运行，因此 CelikPanel 未启动它。需要运行时，请自行启动。', // 084d00ad
    'siteConfig.service.nginx_vhost.not_reloaded.config_refused_elsewhere': '之前的文件已放回原处。未重新加载 nginx，因为其配置因另一个文件而被拒绝 — nginx 会继续使用之前加载的配置运行。请解决检查指出的问题（{line}），然后自行重新加载 nginx。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // eaa2c76a
    'siteConfig.service.nginx_vhost.not_reloaded': '之前的文件已放回原处。未重新加载 nginx，因为其配置因另一个文件而被拒绝 — nginx 会继续使用之前加载的配置运行。由服务器管理员解决 sudo nginx -t 指出的问题，然后重新加载 nginx。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // ac1257fc
    'siteConfig.service.nginx_vhost.not_reloaded.stopped': '之前的文件已放回原处。nginx 目前未在运行，因此未重新加载；其配置因另一个文件而被拒绝。请解决检查指出的问题（{line}），然后自行启动 nginx。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // 3648d732
    'siteConfig.service.nginx_vhost.not_reloaded.stopped.plain': '之前的文件已放回原处。nginx 目前未在运行，因此未重新加载；其配置因另一个文件而被拒绝。由服务器管理员解决 sudo nginx -t 指出的问题，然后启动 nginx。之后，如果仍需要 CelikPanel 的文本，请重新选择。', // d6e09e58
    'siteConfig.service.nginx_vhost.not_running': '之前的文件已放回原处。此次更改之前 nginx 未在运行，因此 CelikPanel 既未重新加载也未启动它。请自行启动 nginx，然后重新选择。', // 1f17d973
    'err.ALIAS_CERTIFICATE_REISSUE_FAILED': '无法为此更改重新签发该网站的证书，因此未更改任何内容。请在 SSL/TLS 标签页检查证书，然后重试。', // e86d0fef
    'err.ALIAS_CERTIFICATE_REISSUE_FAILED.untrusted_source': '该网站的当前证书无法作为新证书的基础（它已不再有效，或其颁发机构在此服务器上不受信任），因此未更改任何内容。请先在 SSL/TLS 标签页签发新证书，然后重新进行此更改。', // 3e9d2a1c
    'err.ALIAS_CERTIFICATE_REISSUE_FAILED.not_acme': '该网站的证书不是由 CelikPanel 签发的类型，因此无法随此更改重新签发。未更改任何内容。请在 SSL/TLS 标签页上传涵盖新名称的证书。', // 48f251a3
    'err.ALIAS_CERTIFICATE_REISSUE_FAILED.mail_name': '安全邮件已启用，但当前证书未涵盖邮件名称，因此未更改任何内容。请先在 SSL/TLS 标签页续期证书并包含邮件名称，然后重新进行此更改。', // 61170819
    'err.ALIAS_CERTIFICATE_NOT_COVERING': '该网站的有效证书已失效或未涵盖 {name}，因此未添加该别名。请先在 SSL/TLS 标签页更换或移除证书。未更改任何内容。', // 34ad119b
    'err.ALIAS_CERTIFICATE_NOT_COVERING.custom': '为此网站上传的证书未涵盖 {name}，因此未添加该别名。请先在 SSL/TLS 标签页上传同时涵盖 {name} 的证书。未更改任何内容。', // ce0f2e3f
    'err.ALIAS_INVALID': '{name} 不是有效的别名名称。未更改任何内容。', // f00e9277
    'err.ALIAS_NOT_FOUND': '{name} 已不再是此网站的别名，因此未更改任何内容。正在重新读取列表。', // 927ab27a
    'err.HSTS_REMOVAL_BLOCKED': 'HSTS 启用期间无法移除：浏览器已被告知只能通过 HTTPS 访问此网站。请先在 SSL/TLS 标签页停用 HSTS，然后再移除。未更改任何内容。', // 8eda5436
    'err.HSTS_REMOVAL_BLOCKED.enabled': 'HSTS 启用期间无法移除：浏览器已被告知只能通过 HTTPS 访问此网站。请先在 SSL/TLS 标签页停用 HSTS，然后再移除。未更改任何内容。', // 8eda5436
    'err.HSTS_REMOVAL_BLOCKED.retiring': '在之前的 HSTS 设置结束（{until}）之前必须保留它：见过该设置的浏览器仍只通过 HTTPS 访问此网站。请在该时间之后再移除。未更改任何内容。', // ff39c84e
    'err.SSL_NO_ACTIVE_CERTIFICATE': '此域名没有使用中的证书，因此没有可移除的内容。未更改任何内容。', // bcbd3579
    'err.MAIL_ACCOUNT_ON_SERVER_ONLY': '服务器上已存在名为 {address} 的邮箱，但面板没有它的记录，因此未更改任何内容。请让服务器管理员查看，或选择其他名称。', // ff6af2e3
    'err.MAIL_ACCOUNT_ON_SERVER_ONLY.admin': '服务器上已存在名为 {address} 的邮箱，但面板没有它的记录，因此未更改任何内容。如果其中没有邮件，请使用新密码将其归入此域名；或选择其他名称。', // 260d5bfa
    'mail.adopt.action': '归入此域名', // a93f13a9
    'mail.adopt.title': '将 {address} 归入此域名', // 7d4322a1
    'mail.adopt.body': '只有不含邮件的邮箱才能归入。其密码会被替换为您在此处输入的密码，因此之前的密码均失效。之后它会像新邮箱一样归属此域名：其容量限制为服务器上现有的限制，并适用该域名的签名密钥和首日发信限制。', // 34271c9c
    'err.MAIL_ACCOUNT_ADOPT_RECORD_NOT_WRITTEN': '{address} 的密码已被替换，但无法在面板中写入其记录。请再次点击“归入此域名”：这是安全的，并会设置您届时输入的密码。', // 5c042793
    'mail.adopt.done': '{address} 已使用新密码归入此域名。', // c1295c0d
    'err.MAIL_ACCOUNT_ADOPT_REFUSED': '邮箱 {address} 未归入。未更改任何内容。', // eeee7e16
    'err.MAIL_ACCOUNT_ADOPT_REFUSED.gone': '服务器上已没有名为 {address} 的邮箱，因此未归入任何内容。请重新创建它。', // 2b1e6d96
    'err.MAIL_ACCOUNT_ADOPT_REFUSED.incomplete': '服务器上只有邮箱 {address} 的一部分（其两行中的一行，位于 /etc/dovecot/users 或 /etc/postfix/vmailbox），因此未归入任何内容。由服务器所有者移除剩下的那一行；然后请重新创建该邮箱。', // 115132ed
    'err.MAIL_ACCOUNT_ADOPT_REFUSED.elsewhere': '服务器上的邮箱 {address} 不是 CelikPanel 写入的形式（其文件夹、账户或容量限制的设置不同），因此未归入任何内容：留给服务器所有者处理。请选择其他名称，或由服务器所有者先将其移除。', // a64bfe67
    'err.MAIL_ACCOUNT_ADOPT_REFUSED.mail_found': '在服务器上的邮箱 {address} 中发现了邮件，因此未将其归入，也未更改任何内容：CelikPanel 无法判断这些邮件属于谁。由服务器所有者在服务器上决定如何处理。', // 9a69cf9a
    'err.MAIL_ACCOUNT_ADOPT_REFUSED.folder_unknown': '无法检查服务器上的邮箱 {address} 是否含有邮件，因此未将其归入，也未更改任何内容。由服务器所有者在服务器上决定如何处理。', // 9c929097
    'err.ALIAS_CONFLICT': '{name} 与此服务器上已在使用的名称冲突，因此未添加该别名。未更改任何内容。', // ca5bff1f
    'general.aliasDNS.waiting': 'DNS 记录正在等待发布 — 每小时重试一次，无需任何操作', // d044df44
    'general.aliasDNS.removed.pending': '{name} 的 DNS 记录已在此服务器上移除；其发布正在等待，并会每小时自动重试。', // f15aebae
    'general.aliasDNS.removed.failed': '无法在此服务器上移除 {name} 的 DNS 记录。重新添加该别名并再次移除时，会将其移除；或在 DNS 记录中移除它。', // c4d9998b
    'siteFeatures.protect.title': '受保护的文件夹', // d399294f
    'siteFeatures.protect.desc': '在打开此网站的某个文件夹之前要求输入用户名和密码。由 nginx 自身检查密码，因此即使 CelikPanel 已停止，它也会继续工作。', // c38e2747
    'siteFeatures.protect.descPlain': '在打开此网站的某个文件夹之前要求输入用户名和密码。由 Web 服务器自身检查密码，因此即使 CelikPanel 已停止，它也会继续工作。', // d8f1c65c
    'siteFeatures.applyNote': '只有在服务器接受后才会应用更改；如果不接受，则不会有任何更改，您会在此处看到原因。', // 833ac811
    'siteFeatures.authFileKept': '此网站的一个密码文件在服务器上于 CelikPanel 之外被更改，因此 CelikPanel 将其保留，未应用此更改。未更改其他任何内容。由您的服务商（服务器管理员）解决；请联系他们，然后重新进行更改。', // ebc1ce99
    'siteFeatures.protect.realmExample': '受限区域', // ee1b4e01
    'siteFeatures.protect.checking': '正在从服务器读取受保护的文件夹…', // 63282922
    'siteFeatures.protect.unknown': '暂时无法读取受保护的文件夹。未更改任何内容。请重试。', // 7e3757b7
    'siteFeatures.protect.unavailable': '受保护的文件夹适用于 PHP 和静态网站。此网站运行的是其他类型的项目，因此此处没有可设置的内容。', // 521092c7
    'siteFeatures.protect.httpNote': '此网站也通过普通 HTTP 响应，在这种情况下用户名和密码会以未加密的方式传输。请在“安全 › 证书（HTTPS）”中启用 HTTPS 重定向，使访客始终通过 HTTPS 登录。', // 42713e45
    'siteFeatures.protect.empty': '尚无受保护的文件夹。', // 4ee1fed7
    'siteFeatures.protect.addTitle': '保护文件夹', // 28ff3e2c
    'siteFeatures.protect.path': '文件夹', // 74ccd433
    'siteFeatures.protect.pathHint': '该文件夹在网站上的地址，例如 /private。该文件夹不必已经存在。', // 36574551
    'siteFeatures.protect.realm': '登录标题', // 056c7d55
    'siteFeatures.protect.realmHint': '由浏览器显示在登录框中。可选。', // 88f5fd94
    'siteFeatures.protect.username': '用户名', // b82e11da
    'siteFeatures.protect.password': '密码', // e7cf3ef4
    'siteFeatures.protect.passwordHint': 'CelikPanel 只保存哈希值；任何人都无法读回密码。', // 9918c163
    'siteFeatures.protect.add': '保护文件夹', // 11c9dc35
    'siteFeatures.protect.adding': '正在保护…', // 3723b71d
    'siteFeatures.protect.users': '用户', // 6b0cc904
    'siteFeatures.protect.addUser': '添加用户或更改密码', // cf3ad7e9
    'siteFeatures.protect.saveUser': '保存用户', // 038128ec
    'siteFeatures.protect.removeUser': '移除用户 {name}', // d8f0b35f
    'siteFeatures.protect.removeUserConfirm': '从 {path} 中移除用户 {name}？该用户将无法再打开此文件夹。', // ebd8c971
    'siteFeatures.protect.removeDir': '移除保护', // 75de32d8
    'siteFeatures.protect.removeDirConfirm': '移除 {path} 的密码？所有人都将可以重新打开该文件夹。', // 3f0dd116
    'siteFeatures.protect.added': '已完成。{path} 现在会要求输入密码。', // 3acdc842
    'siteFeatures.protect.userSaved': '已保存。该用户可以使用此密码打开 {path}。', // 0cd056c9
    'siteFeatures.protect.userRemoved': '已移除。', // b4df0c43
    'siteFeatures.protect.dirRemoved': '已完成。{path} 已重新对所有人开放。', // be274a74
    'siteFeatures.protect.nginxNote': '只有在 nginx 接受整个配置后才会应用更改；如果不接受，则不会有任何更改，您会在此处看到原因。', // aa8bc3e1
    'siteFeatures.redirect.title': '重定向', // 4340f285
    'siteFeatures.redirect.checking': '正在从服务器读取重定向…', // 0d84cd65
    'siteFeatures.redirect.unknown': '暂时无法读取重定向。未更改任何内容。请重试。', // a58191ca
    'siteFeatures.redirect.unavailable': '转发网站已将每个地址都发送到其目标，因此没有自己的重定向。', // f55206dc
    'siteFeatures.redirect.empty': '尚无重定向。', // a9e89f51
    'siteFeatures.redirect.addTitle': '添加重定向', // 7a50f485
    'siteFeatures.redirect.match': '重定向的内容', // 790c400e
    'siteFeatures.redirect.match.exact': '仅此地址', // dc8654a4
    'siteFeatures.redirect.match.prefix': '此文件夹及其下的所有内容', // e77523d2
    'siteFeatures.redirect.source': '来源（此网站上的路径）', // 80535055
    'siteFeatures.redirect.sourceHint': '例如 /old-page 或 /blog。文件夹重定向会保留地址的其余部分：/blog/post 会转到目标地址后接 /post。', // 4165d6b3
    'siteFeatures.redirect.target': '目标', // f4b06ef6
    'siteFeatures.redirect.targetHint': '完整地址（https://example.org/new）或此网站上的路径（/new）。', // d9b8f4db
    'siteFeatures.redirect.code': '类型', // f5387f9b
    'siteFeatures.redirect.code.301': '永久移动（301）', // 6e88c605
    'siteFeatures.redirect.code.302': '临时移动（302）', // 4e5ffe62
    'siteFeatures.redirect.code.307': '临时，方法不变（307）', // 1dc682d3
    'siteFeatures.redirect.code.308': '永久，方法不变（308）', // b8e5f6f6
    'siteFeatures.redirect.keepQuery': '保留访客的查询字符串（? 之后的部分）', // 24b44c14
    'siteFeatures.redirect.add': '添加重定向', // db0c533c
    'siteFeatures.redirect.adding': '正在添加…', // c6de6f45
    'siteFeatures.redirect.remove': '移除 {path} 的重定向', // 2519a186
    'siteFeatures.redirect.removeConfirm': '移除 {path} 的重定向？', // 9d775713
    'siteFeatures.redirect.added': '已完成。{path} 现在会重定向。', // 1cb243e5
    'siteFeatures.redirect.removed': '已移除。', // b4df0c43
    'siteFeatures.redirect.badge.exact': '精确匹配', // fa79d474
    'siteFeatures.redirect.badge.prefix': '文件夹', // 034a0062
    'siteFeatures.redirect.badge.query': '保留 ?query', // e410991c
    'siteFeatures.check.path': '文件夹必须以斜杠开头，且只能使用字母、数字、点、连字符、下划线和波浪号，例如 /private。', // 0c6bb39a
    'siteFeatures.check.username': '用户名只能包含字母、数字、点、连字符和下划线。', // 55ccb004
    'siteFeatures.check.target': '目标必须是以 / 开头的路径，或完整的 http:// 或 https:// 地址，不能包含空格、引号、分号、花括号或 #。', // 29294eea
    'siteFeatures.check.source': '路径必须以斜杠开头，且只能使用字母、数字、点、连字符、下划线和波浪号。', // 9ee5d160
    'err.SITE_FEATURE_INVALID': 'CelikPanel 未接受此输入，因此未更改任何内容。', // 826b0272
    'err.SITE_FEATURE_DUPLICATE': '此文件夹或路径已在列表中，因此未更改任何内容。如需替换，请先移除旧条目。', // 60ce4a7b
    'err.SITE_FEATURE_LIMIT': '列表已满，因此未更改任何内容。请移除不再需要的条目。', // 58bbc3f1
    'err.SITE_FEATURE_NOT_FOUND': '该条目已不存在，因此未更改任何内容。正在重新读取列表。', // a958b851
    'err.SITE_FEATURE_LAST_USER': '这是该文件夹的最后一个用户，因此未更改任何内容。请改为移除该文件夹的保护。', // 3ded14eb
    'err.SITE_FEATURE_UNAVAILABLE': '此类网站不支持该设置，因此未更改任何内容。如需更改网站类型，请先移除这些条目。', // 8257a944
    'err.SITE_AUTH_FILE_KEPT': '此网站的一个密码文件在服务器上于 CelikPanel 之外被更改，因此 CelikPanel 将其保留，未应用此更改。未更改其他任何内容。由服务器管理员将该文件移到别处（它位于 /etc/nginx/celikpanel-auth.d/）；然后请重新进行更改。', // a6d1cd93
    'account.recovery.title': '恢复代码', // 36880d15
    'account.recovery.desc': '十个一次性代码。如果您丢失了身份验证器，可以用其中一个代码代替六位代码登录。请将它们与您的手机分开保存。', // 74329da6
    'account.recovery.remaining': '还剩{remaining}个代码，共{total}个。', // 81f6ec2c
    'account.recovery.low': '仅剩{remaining}个。请尽快生成一组新代码。', // b49b55e4
    'account.recovery.none': '已没有剩余代码。请趁您的身份验证器仍可使用，立即生成一组新代码。', // ab7f798c
    'account.recovery.unknown': '暂时无法读取恢复代码的数量。未更改任何内容。', // d3b8e4e6
    'account.recovery.regenHint': '如需生成一组新代码，请输入您的密码和身份验证器的当前代码。旧代码会立即失效。', // cb7cd25d
    'account.recovery.regenerate': '生成新代码', // 02519abe
    'account.recovery.working': '正在生成代码…', // 8793b56e
    'account.recovery.done': '已生成一组新的恢复代码。旧代码已失效。', // 563fff75
    'account.recovery.unreadable': '代码已生成，但此页面无法读取它们，且无法再次显示。请立即生成一组新代码；旧的一组已不再重要。', // 133f51cf
    'account.recovery.shownTitle': '请立即保存这些代码', // ab033ba7
    'account.recovery.shownOnce': '它们只显示一次，之后无法再次读取。每个代码只能使用一次。', // ed273f8c
    'account.recovery.copyAll': '全部复制', // 96e3f09a
    'account.recovery.download': '下载为文本文件', // 0b566be2
    'account.recovery.saved': '我已保存这些代码', // fd1d0086
    'account.recovery.fileHeader': 'CelikPanel 两步验证恢复代码。每个代码只能使用一次。', // 2a702bf8
    'siteFeatures.web.title': 'Web 服务器', // 1643cf19
    'dashboard.audit.action.domain.web.settings': '更改了一个网站的 Web 服务器设置', // 0f8e00bd
    'dashboard.audit.action.domain.web.directives': '更改了一个网站的附加 nginx 指令', // 6c960eca
    'dashboard.audit.action.domain.web.cache_clear': '清除了一个网站的页面缓存', // 74d4eb91
    'dashboard.audit.action.logs.retention': '更改了网站日志的保留时间', // 7248f6c6
    'siteFeatures.copy.title': '复制网站', // 0b79a9b5
    'dashboard.audit.action.domain.copy': '将一个网站复制到了另一个网站', // eaf0f95b
    'siteFeatures.git.title': 'Git 部署', // 64ab9068
    'dashboard.audit.action.domain.git.settings': '更改了一个网站的 Git 部署', // 60e5ea79
    'dashboard.audit.action.domain.git.key': '为一个网站创建了部署密钥', // b964dfe7
    'dashboard.audit.action.domain.git.deploy': '启动了一个网站的 Git 部署', // 20b16785
    'dashboard.audit.action.domain.node.env': '更改了一个 Node.js 网站的环境变量', // 8924b4af
    'dashboard.audit.action.domain.program.virus_scan': '更改了是否允许某个网站的程序使用病毒扫描程序', // 03e56aef
    'dashboard.audit.action.nginx.directives.offer': '更改了是否提供附加 nginx 指令', // c4a227de
    'pnow.site_crontab_outside.title': '有计划任务在 CelikPanel 之外添加', // 51a8f7f6
    'pnow.site_crontab_outside.body': '以下网站的 crontab 中有{value}行并非在 CelikPanel 中创建：{domain}。它们由网站的某个程序或在服务器上操作的人员添加，且未按网站的任务限制进行检查。请打开各网站的“计划任务”：这些行已在那里标出。由管理员或网站所有者移除无人要求的行；对于服务器所有者有意放置的行（例如 @reboot、MAILTO= 或 PATH=），管理员可用“保留”将其保留，之后不再列出。', // 906564d6
    'pnow.site_crontab_outside.action': '打开“计划任务”', // d942cb95
    'pnow.site_at_jobs.title': '网站账户有等待中的 at 任务', // 218fe751
    'pnow.site_at_jobs.body': '{value}个 at 任务属于网站账户：{domain}。它们在 CelikPanel 之外创建，CelikPanel 既不显示也不限制它们，它们仍会按时运行。CelikPanel 不会移除它们。由服务器管理员用 sudo at -c <编号> 逐个查看，并用 sudo atrm <编号> 移除网站所有者未要求的任务。此列表在每次面板启动时读取。', // 49ec4988
    'pnow.site_at_jobs.action': '打开监控', // 19ef7c4d
    'pnow.at_allow_lists_sites.title': '/etc/at.allow 允许网站账户使用 at', // 64c9ce4e
    'pnow.at_allow_lists_sites.body': '该文件属于服务器所有者，因此 CelikPanel 将其原样保留。其中列出了以下网站账户：{domain}。这些网站都可以创建 CelikPanel 既不显示也不限制的 at 任务。由服务器管理员从该文件中移除这些名称。', // 708de31a
    'pnow.at_allow_lists_sites.action': '打开监控', // 19ef7c4d
    'pnow.at_directory_accounts.title': '网站账户仍可以使用 at', // a99c3043
    'pnow.at_directory_accounts.body': '此服务器从目录服务获取账户，因此 CelikPanel 无法安全地列出目前谁可以使用 at，也未写入 {domain}。网站可以创建 CelikPanel 既不显示也不限制的 at 任务。由服务器管理员写入 {domain}，列出需要使用 at 的账户，每行一个名称，且不包括网站账户。', // e2be1c39
    'pnow.at_directory_accounts.action': '打开监控', // 19ef7c4d
    'pnow.at_not_closed.title': '网站账户仍可以使用 at', // a99c3043
    'pnow.at_not_closed.body': 'CelikPanel 无法写入 {domain}，因此网站可以创建 CelikPanel 既不显示也不限制的 at 任务。未更改任何内容；CelikPanel 会在面板下次启动后重试。如果一直失败，由服务器管理员在“监控”中查看确切原因：/etc 必须可写，/etc/at.deny、/etc/passwd 以及 CelikPanel 关于该文件的记录必须可读。', // ca3dbe4f
    'pnow.at_not_closed.action': '打开监控', // 19ef7c4d
    'cron.outside.badge': '并非在 CelikPanel 中创建', // e384ac3f
    'cron.outside.notice': '此网站的 crontab 中有些行并非在 CelikPanel 中创建：它们由网站的某个程序或在服务器上操作的人员添加。它们与其他任务一样运行，但未按网站的任务限制进行检查。请移除无人要求的行。服务器所有者有意放置的行可由管理员用“保留”将其保留；之后不再标记。', // 25a145fd
    'cron.outside.otherTitle': '其他并非在 CelikPanel 中创建的行', // 400347d0
    'cron.outside.otherHint': '这些行不是 CelikPanel 所写的那类任务，例如每次服务器启动时运行的任务，或适用于所有任务的设置。', // 319a0157
    'cron.outside.deleteConfirm': '从 crontab 中移除此行？', // 26cdedbb
    'cron.outside.deleted': '已移除该行', // 1de2a8b2
    'dashboard.audit.action.at.allow.written': '写入了 /etc/at.allow，使网站账户无法使用 at', // 712dfffa
    'dashboard.audit.action.at.allow.failed': '未能对网站账户关闭 at；未更改任何内容', // cecf84db
    'limits.key.site.memory_mb': '一个网站的所有程序合计内存（MB）', // 261fb788
    'limits.key.site.tasks': '一个网站的所有程序合计进程数', // 7ec6a619
    'limits.key.site.cpu_percent': '一个网站的程序可用的处理器（单个核心的百分比）', // 88180a6e
    'limits.key.db.statement_seconds': '数据库语句的默认最长时间；用户自己的会话可以更改（秒）', // 30e2677b
    'limits.key.db.idle_in_transaction_seconds': '空闲未提交事务的默认最长时间，PostgreSQL（秒）', // 9adeed14
    'limits.key.db.temp_file_mb': '单个数据库会话的临时文件，PostgreSQL；硬性限制（MB）', // 68d85f48
    'limits.unit.percent': '{n} %', // 9302a1c1
    'slim.plan.default': '留空：默认值 {value}', // 2b2a26d8
    'slim.title': '此网站程序的限制', // 7cbe6ea4
    'slim.intro': '此网站作为程序运行的所有内容共用这些限制。其他网站和服务器各自保留自己的份额。', // 7cfc3f93
    'slim.checking': '正在读取该网站的限制…', // 95a618fe
    'slim.unreadLimits': '无法读取该网站的限制。', // 0ae55ad7
    'slim.memory': '内存', // c3963aed
    'slim.tasks': '进程', // 4a81a7ba
    'slim.cpu': '处理器', // 54aac653
    'slim.value.tasks': '同时{n}个', // baeec85f
    'slim.value.cpu': '单个核心的{n}%', // 8fbb6ef1
    'slim.using': '当前使用：内存 {memory}，进程{tasks}个。', // 1078f746
    'slim.who.customer': '您的服务商可以提高这些限制。', // 4b16f8e5
    'slim.who.reseller': '您可以在自己的限制范围内，在客户的套餐中提高这些限制。', // ca10c783
    'slim.who.line': '由以下来源设置：{who}。', // 3b6bb5df
    'slim.who.default': '服务器的默认值（“套餐”，服务器限制）', // 1eff279b
    'slim.noEvents': '这些程序一直在限制范围内。', // 044301ce
    'slim.applies.outside': '这些限制尚未生效：此网站的所有程序都在限制之外运行，只受各自的限制约束。', // 54f63f33
    'slim.applies.no_file': '这些限制目前未生效：服务器上缺少该网站的限制文件。下次更改限制时会重新写入。', // f3b44bfa
    'slim.applies.unsupported': '此服务器无法强制执行这些限制（缺少：{detail}），因此它们未生效。', // f0ee9b7b
    'slim.event.memory_other': '此网站的一个程序因内存不足而停止（{time}）；总计{count}次。原因不是此网站的限制，而是该程序自己的限制或服务器的内存。', // 0e12ec67
    'slim.event.tasks_other': '此网站的一个程序无法启动新进程（{time}）；总计{count}次。内核未表明这是由此网站的限制造成的。', // 0446de2c
    'slim.event.repeated': '这种情况反复发生。', // 2225c9dd
    'slim.fix.customer': '请减少该程序的使用量，或请您的服务商提高限制。', // 5c7253e9
    'slim.fix.reseller': '请在自己的限制范围内，在客户的套餐中提高限制，或请客户减少该程序的使用量。', // a8859d4e
    'slim.fix.admin': '请在设置该限制的地方提高限制（{who}），或请网站所有者减少该程序的使用量。', // e4a0afeb
    'slim.unread': '服务器没有响应，因此尚不清楚这些程序目前的使用量以及是否达到了限制。', // ecf1290c
    'slim.sliceEdited': '该网站的限制文件在服务器上被修改过：以其自己的值为准，CelikPanel 不会写入它。如需交还，由服务器所有者删除该文件；下次更改时会重新写入。', // ae4b2bd3
    'slim.dropIns': '服务器所有者添加的内容生效：{list}。', // c2883ef5
    'slim.dbOwner': '保留服务器所有者自己设置的数据库用户：{list}。', // 1d9ac9b2
    'slim.applying': '正在将新限制写入各网站：已完成{done}个，共{total}个。', // f6ea08b8
    'slim.interrupted': '此网站上次纳入限制的操作被中断（{time}）；之后每个程序都已完成、恢复原状，或因期间被更改而保持不变。如果仍有程序在限制之外，请重新纳入。', // 4f6a3611
    'slim.units.title': '每个程序的运行位置', // 86f03555
    'slim.place.in_slice': '在这些限制之内', // f65fba2f
    'slim.place.outside': '在限制之外，与以前相同', // 68cf9463
    'slim.place.stopped': '已停止；会在限制之内启动', // aa4e9c2f
    'slim.place.stopped_outside': '已停止；它会在限制之外启动，因此此操作会将其纳入', // a34c6dbd
    'slim.place.elsewhere': '在服务器所有者放置它的位置', // cd12e8a7
    'slim.place.absent': '不在服务器上', // 751e21d1
    'slim.blocked.edited': '其文件在服务器上被修改过；由服务器所有者交还该文件或自行移动', // 53cf279f
    'slim.blocked.older': '它以较早的保护运行；请先在其自己的页面上将其纳入网站沙箱', // 15095684
    'slim.blocked.owner_slice': '服务器所有者通过自己添加的内容放置了它；它会留在那里', // 2cb9a2ef
    'slim.lower': '单独运行时最多可使用 {own}；在该网站的限制之内最多可使用 {site}。', // 95cf26e3
    'slim.move.title': '将正在运行的程序纳入这些限制', // f753209b
    'slim.move.body': '在限制之外运行的每个程序都会在限制之内重启一次，并且必须在其启动时间内（除非自行设置，否则为{seconds}秒）重新运行并响应；如果有一个未能做到，则该网站的所有程序都会恢复原位。已停止的程序只会获得新位置；不会影响其他网站。', // acf4e1d1
    'slim.move.button': '纳入限制', // 767881f0
    'slim.move.confirm': '将{count}个程序纳入此网站的限制？', // 18fcdb2b
    'slim.move.lowerWarn': '以下程序的可用内存将比现在少：{list}。如有需要，请先提高该网站的内存限制。', // 9770bd53
    'slim.move.cancel': '取消', // 19766ed6
    'slim.move.go': '纳入沙箱', // 77000c6c
    'slim.move.step.write': '正在写入该网站的限制', // 13de75ca
    'slim.move.step.restart': '正在限制之内重启每个程序', // 1d9d9ff2
    'slim.move.step.check': '正在检查每个程序是否重新运行并响应', // fa6dc6e1
    'slim.move.done': '已完成：此网站正在运行的程序已在其限制之内。', // e3262d47
    'slim.move.notMoved': '未纳入：{list}。', // 1a60fea6
    'slim.move.changed': '操作期间被更改；该更改会保留', // 5093961e
    'slim.move.unknown': '服务器没有响应，因此结果尚不清楚。重试之前，请重新读取此页面。', // 6514d598
    'slim.move.busy': '正在进行纳入操作。完成后，此页面会自动更新。', // 37f3492c
    'pnow.site_memory_repeated.title': '{domain} 反复达到其程序的内存限制', // c112e7ba
    'pnow.site_memory_repeated.body': '最近一天中，有{value}次读取显示该网站自己的内存限制停止了它的某个程序。请在该网站的页面或套餐中提高限制，或请网站所有者减少该程序的使用量。', // 87b248d1
    'pnow.site_memory_repeated.action': '打开网站', // 69ad873c
    'pnow.site_tasks_repeated.title': '{domain} 反复达到其程序的进程数限制', // 96c7c7e7
    'pnow.site_tasks_repeated.body': '最近一天中，有{value}次读取显示其程序无法启动新进程。请在该网站的页面或套餐中提高限制，或请网站所有者查看该程序。', // cd5b4838
    'pnow.site_tasks_repeated.action': '打开网站', // 69ad873c
    'pnow.site_limits_unsupported.title': '此服务器上未强制执行网站限制', // 857a32c3
    'pnow.site_limits_unsupported.body': '系统缺少限制一组程序所需的内容（缺少：{domain}），因此 CelikPanel 不写入网站限制。由服务器所有者启用带有内存、进程和处理器控制器的统一控制组层级（当前 Debian 和 Ubuntu 的默认设置），并重启服务器。', // 8b4d30b8
    'pnow.site_limits_unsupported.action': '打开“套餐”', // 750a8ec4
    'pnow.disk_limits_counted.title': '磁盘空间限制仅进行统计，未强制执行', // 5247449b
    'pnow.disk_limits_counted.body': '存放网站的文件系统（{domain}）没有项目配额，因此无法自行拒绝已满账户的写入。CelikPanel 会测量每个账户，并停止其上传；如果使用“关闭”规则，还会停止该账户。如需强制执行，由服务器所有者将网站放到带有项目配额的单独卷上。CelikPanel 不会更改文件系统。', // e35c1b9e
    'pnow.disk_limits_counted.action': '打开“套餐”', // 750a8ec4
    'dashboard.audit.action.site.limits_move': '将一个网站正在运行的程序纳入了其限制（{target}）', // 6dd60335
    'dashboard.audit.action.site.limits_file_aside': '将一个已删除网站的已修改限制文件另行保留（{target}）', // 90c4b7d6
    'slim.applied': '当前生效：{value}。', // d4bf1263
    'slim.move.timeUp': '纳入操作已超时。标记为已完成的程序已在限制之内；其余程序请点击“重试”。', // a8fc3d1e
    'limits.preview.sitesStopped': '{n}个网站的程序目前的使用量超过了某项降低后的限制。保存后，超过内存限制的程序会立即停止；达到进程数限制时不会启动新进程，正在运行的进程会继续：', // c579f869
    'pnow.site_memory_default.title': '服务器的内存已改变：网站的默认内存限制仍为 {domain} MB', // 9580940b
    'pnow.site_memory_default.body': '它是按当时的服务器内存设置的，而内存已改变（{other}）。任何内容都不会自动更改。新的默认值将为 {value} MB；应用之前会先显示目前使用量更多的网站。', // 9a44d03c
    'pnow.site_memory_default.action': '应用新的默认值', // da2b50c7
    'pnow.site_memory_default.confirm': '没有自己内存限制的网站从现在起将使用 {value} MB。', // ac4e8098
    'pnow.site_memory_default.step': '正在应用新的默认值', // 04b9c9f2
    'pnow.site_memory_default.done': '新的默认值已生效。各网站会在后台获得它。', // 1ee19863
    'pnow.site_memory_default.failed': '未应用新的默认值。', // eb50d1ac
    'slim.applies.not_yet': '这些限制尚未生效；由服务器管理员处理，您无需任何操作。', // 8b8cbd1e
    'slim.applies.pending': '已写入，尚未生效（当前生效的值显示在各项下方）。CelikPanel 每小时重试一次；手动更改后，请运行 sudo systemctl daemon-reload，然后最多等待两分钟。', // d06547be
    'slim.applies.unknown': '尚不清楚这些限制是否生效：无法读取内核的值。请重新读取此页面。', // 71dc9865
    'slim.kept': '此网站上次的纳入操作未完成（{time}）；在其完成之前，不会纳入任何网站。', // e17c52e5
    'slim.kept.unit': '{unit}：{state}。原因：sudo journalctl -u {name}。请在其页面上或用 sudo systemctl start {name} 启动它，然后点击“重试”。', // 85750ebe
    'slim.kept.failed': '已停止，未重新启动', // 0259d362
    'slim.kept.unknown': '位置尚不清楚，未重启', // 2c3c8140
    'slim.kept.starting': '仍在启动', // 2b2a9208
    'slim.kept.waiting': '尚未重启', // a600d75d
    'err.SITE_PHP_OWN_SERVICE.identity': 'CelikPanel 无法在服务器上确认此网站 PHP 的系统账户属于此网站，因此未更改任何内容，网站照常运行。由服务器管理员在服务器上检查该账户（详情会指出其名称和应处的位置）；然后请重新进行更改。', // ccbafc38
    'err.SECURITY_EMERGENCY_MAINTENANCE.own_php': '由于此网站的 PHP 版本存在安全问题，其 PHP 已被停止并禁止启动，因此 CelikPanel 未重新启动它，也未更改任何内容。请在此处为该网站选择其他 PHP 版本，然后点击“应用”：其 PHP 会以该版本重新启动。', // e01b78e9
    'php.reappliedKept': '已重新应用 PHP {version}；该网站的 PHP 正常响应。其自己的 PHP 服务有一个文件在服务器上被修改过：CelikPanel 保留了该文件，并使用它运行该服务。该网站的“配置文件”部分会显示它。', // 31ed4521
    'php.reappliedUnconfirmed': '已重新应用 PHP {version}，且该网站的 PHP 正常响应，但其自己的 PHP 服务使用在服务器上被修改过的文件运行，CelikPanel 无法确认该网站的限制和保护在其中有效。{why} 该服务未被停止。如需为其使用 CelikPanel 自己的文件，请打开该网站的“配置文件”部分并采用 CelikPanel 的文本。', // 874d4deb
    'php.reappliedRestarted': '已重新应用 PHP {version}。其自己的 PHP 服务当时正在运行，但 Web 服务器无法访问它，因此 CelikPanel 将该服务重启了一次；该网站的 PHP 现在正常响应。', // 1fbb0d00
    'php.changedStopped': '已为该网站选择 PHP {version}。其自己的 PHP 服务之前未在运行，也未启动，因此该网站的 PHP 页面仍返回错误。请点击版本旁的“应用”以启动它。', // 48b8f7e6
    'err.DOMAIN_DELETE_STEP_RUNNING': '未删除任何内容：{domain} 上正在设置或移除一个应用。请等待其结束（该域名的“应用”部分会显示），然后重新删除该域名。', // a312ec11
    'pnow.site_php_owner_file.title': '{domain} 的 PHP 使用在服务器上被修改过的文件运行', // 5d5df455
    'pnow.site_php_owner_file.body': '{domain} 自己的 PHP 服务 {other} 使用在服务器上被修改过的文件运行。CelikPanel 保留了该文件，因此该网站在其中的限制和保护以该文件的内容为准。如果需要保留该修改，则无需任何操作。否则，由管理员打开该网站的配置文件并采用 CelikPanel 的文本，然后点击该网站 PHP 版本旁的“应用”；此行会在下次读取时消失。', // 292c307b
    'pnow.site_php_owner_file.action': '打开其配置文件', // 7e748d96
    'pnow.site_php_socket_earlier.title': '必须重新应用 {domain} 的 PHP 服务', // 7fee90ce
    'pnow.site_php_socket_earlier.body': '{domain} 自己的 PHP 服务 {other} 使用的是 CelikPanel 较早的测试构建版本为其指定的套接字位置。它目前正常提供服务，但停止后将无法再次启动。由管理员打开该网站的 PHP 设置，并点击其 PHP 版本旁的“应用”：CelikPanel 会重新写入其文件并将其重启一次，此行会在下次读取时消失。', // ce8647fd
    'pnow.site_php_socket_earlier.action': '打开其 PHP 设置', // b17684aa
    'err.SITE_PHP_OWN_SERVICE': '进行此更改期间，此网站的 PHP 在服务器的共享 PHP 服务与其自己的 PHP 服务之间发生了切换，因此未更改任何内容，网站继续提供服务。请重新打开该页面并重新进行更改。', // 96dd1cbd
    'err.SITE_PHP_OWN_SERVICE.change': '进行此更改期间，此网站的 PHP 在服务器的共享 PHP 服务与其自己的 PHP 服务 {unit} 之间发生了切换，因此未更改任何内容，网站继续提供服务。请重新打开该页面并重新进行更改。在服务器上，{status} 会显示该服务，{journal} 会显示其日志。', // e72bab09
    'php.reapplyConfirm': '为此网站重新应用 PHP {version}？CelikPanel 会检查该网站自己的 PHP 服务，重新设置缺少的部分，并确保它正常响应。不会影响其他任何网站。', // 9c2e727a
    'php.reapplied': '已重新应用 PHP {version}；该网站的 PHP 正常响应。', // d59556a2
    'err.SITE_PHP_SERVICE_FAILED.program_missing': '未创建网站 {domain}：此服务器上的 PHP {version} 缺少其 PHP-FPM 程序，而该网站自己的 PHP 服务需要运行它。没有留下残留。由服务器管理员在“组件”页面重新安装 PHP {version}，或选择其他 PHP 版本；然后请重新创建该网站。', // e2d17717
    'err.SITE_PHP_SERVICE_FAILED.file_kept': '未创建网站 {domain}：其 PHP 服务的一个文件已存在于服务器上，且并非由 CelikPanel 写入，因此 CelikPanel 将其保留。没有留下其他残留。由服务器管理员在服务器上移走该文件（详情会指出其名称）；然后请重新创建该网站。', // 3ecaaf25
    'err.SITE_PHP_SERVICE_FAILED.failed': '未创建网站 {domain}：其自己的 PHP 服务未启动或没有响应。没有留下残留，也未影响其他任何网站。请重试。如果再次失败，由服务器管理员在详情中查看原因并予以解决，然后重新创建该网站。', // 500eefc7
    'err.SITE_PHP_SERVICE_FAILED.unconfirmed': '未创建网站 {domain}：无法设置其自己的 PHP 服务，且 CelikPanel 无法确认为该网站创建的所有内容都已移除，因此该域名保留在列表中。请在那里删除该域名，然后重新创建该网站。由服务器管理员在详情中查看原因。', // 643549b5
    'err.SITE_PHP_OWN_SERVICE.gone': '此网站自己的 PHP 服务已不在服务器上或不完整，因此该网站的 PHP 目前可能未运行。未更改任何内容。请在该网站的 PHP 设置页面重新应用其 PHP 版本：CelikPanel 会重新设置该服务，网站将重新提供 PHP。', // 473b7e28
    'slim.kept.laterRelease': '此服务器返回到当前版本时，较新的 CelikPanel 版本正在将此网站的 PHP 移到自己的服务中。当前版本既不会完成也不会撤销该操作，并原样保留其记录，因此此处没有可重试的内容。重新安装较新的 CelikPanel 版本即可完成它。在此之前，不会将其他任何网站纳入限制。', // 5cba74e8
    'emg.effect.sitePHPNotLocked': '此处所列的网站自己的 PHP 服务已停止，但未锁定：如果服务器在紧急情况期间重启，它们会再次启动。', // 2799955e
    'pnow.site_move_kept.body_later_release': '服务器返回到当前版本时，较新的 CelikPanel 版本正在将此网站的 PHP 移到自己的服务中。当前版本既不会完成也不会撤销该操作；重新安装较新的 CelikPanel 版本即可完成它。在此之前，不会将其他任何网站纳入限制。', // 33da7416
    'php.reappliedDropIn': '已重新应用 PHP {version}，且该网站的 PHP 正常响应，但无法确认该网站的限制和保护。{why} 服务器上存在添加到其自己 PHP 服务的设置，这可能是原因；CelikPanel 绝不会更改它们。该服务未被停止。由服务器管理员检查失败的内容；如果原因是这些设置且不需要保留它们，由管理员在服务器上将其移除并重启该服务。', // 0f35c184
    'pnow.site_php_owner_file.body_drop_in': '{domain} 自己的 PHP 服务正在运行，但无法确认该网站的限制和保护。{why} 服务器上的 {other} 中存在添加的设置（systemd 附加配置文件（drop-in）），这可能是原因；CelikPanel 绝不会读取、写入或移除它们。由服务器所有者检查失败的内容；如果原因是这些设置且不需要保留它们，由服务器所有者将其移走，运行 sudo systemctl daemon-reload 并重启该服务。限制得到确认后，此行会消失。', // 42f471fb
    'php.limitsWhy': '失败的内容：{reason}。', // 6d1bcea7
    'err.SITE_PHP_OWN_SERVICE.socket_refused': '未启动此网站的 PHP：在该网站的 PHP 接收请求的位置，服务器发现了并非由 CelikPanel 放置的内容，因此拒绝将 Web 服务器连接到它。在服务器管理员于服务器上处理之前，再次点击“应用”没有作用（详情会说明发现了什么）；之后请重新应用该网站的 PHP 版本。', // 0f15f5ee
    'err.SITE_PHP_OWN_SERVICE.version_off': '所选的 PHP 版本在此服务器上已停用，因此未更改任何内容，该网站保留其 PHP 版本。请选择其他版本，或请服务器管理员重新启用它（详情会说明服务器报告的内容）。', // 063feded
    'php.own': '此网站的 PHP 在自己的 PHP 服务中运行，并受该网站的限制约束。此处的更改只影响此网站。', // 157be454
    'php.ownAdmin': '在服务器上，它是服务 {unit}：{status} 会显示该服务，{journal} 会显示其日志。', // d1ab2321
    'php.ownStopped': '此网站自己的 PHP 服务未在运行，因此其 PHP 页面返回错误。请点击其 PHP 版本旁的“应用”：CelikPanel 会重新启动该服务并检查它是否响应。', // 2d4cacc7
    'php.reloadWarningOwn': '更改版本会将此网站自己的 PHP 服务重启一次；其页面可能会短暂返回错误。不会影响其他任何网站。', // 44073356
    'pnow.site_php_stopped.title': '{domain} 的 PHP 未在运行', // d1160e80
    'pnow.site_php_stopped.body': '{domain} 在自己的服务 {other} 中运行 PHP，而该服务已停止，因此该网站的 PHP 页面返回错误。由管理员打开该网站的 PHP 设置，并点击其 PHP 版本旁的“应用”：CelikPanel 会重新启动该服务并检查它是否响应，此行随后会消失。如果再次停止，在服务器上运行 sudo systemctl status {other} 和 sudo journalctl -u {other} 可查看原因。', // 7ec47ba5
    'pnow.site_php_stopped.action': '打开其 PHP 设置', // b17684aa
    'pnow.site_php_socket_unsafe.title': '{domain} 的 PHP 正在运行，但 Web 服务器无法访问它', // c89e772f
    'pnow.site_php_socket_unsafe.body': '{domain} 自己的 PHP 服务 {other} 正在运行，但 Web 服务器用于访问它的套接字缺失，或不是该服务自己的套接字。CelikPanel 不会连接到它，也未更改任何内容；该网站的 PHP 页面返回错误，且不会访问到其他任何网站的 PHP。由管理员打开该网站的 PHP 设置，并点击其 PHP 版本旁的“应用”：CelikPanel 会将该服务重启一次，在发布其套接字之前重新检查，此行会在下次读取时消失。', // 570d50b2
    'pnow.site_php_socket_unsafe.action': '打开其 PHP 设置', // b17684aa
    'err.SITE_PHP_SERVICE_FAILED.refused': '未创建网站 {domain}：由于服务器自身的原因，此服务器拒绝设置其自己的 PHP 服务。没有留下残留，也未影响其他任何网站。在服务器管理员解决该原因之前，重试没有作用（详情和面板日志会指出原因）；之后请重新创建该网站。', // 828b228b
    'pnow.site_down.body_own_php': '该网站返回错误，因为其自己的 PHP 服务未在运行（见此处有关其 PHP 的那一行）。由管理员打开该网站的 PHP 设置，并点击其 PHP 版本旁的“应用”：CelikPanel 会重新启动该服务，此行会在下次检查正常后消失。', // 43eb9e06
    'life.restarts.interruption.php_site': '重启它会使这一个网站的 PHP 中断约一秒；不会影响其他任何网站。', // ca784bd2
    'emg.effect.sitePHPDisabled': '此处所列的网站自己的 PHP 服务已停止，并且在服务器重启时不会启动。它们不像共享 PHP 服务那样被锁定：服务器所有者仍可以手动启动某一个。重新启用此版本时，会重新启动之前正在运行的服务。', // 85a4bc74
    'emg.effect.sitePHPLeftStopped': '保持停止：“left stopped”之后所列的网站自己的 PHP 服务不在锁定记录中，因此重新启用此版本时未启动它们。点击该网站 PHP 版本旁的“应用”即可启动。', // d70780cb
    'err.SITE_NOT_PROVED': '未执行此操作，也未读取或写入任何内容：无法确认服务器上的网站文件属于此网站。请重新读取该页面；如果问题持续存在，请联系您的服务商。', // c3e5d175
    'err.SITE_NOT_PROVED.absent_admin': '未读取或写入任何内容：此服务器上缺少 {name} 的文件夹（{folder}）。请删除该网站并重新添加；如果有备份，请随后还原。', // b417f62f
    'err.SITE_NOT_PROVED.no_mark_admin': '未读取或写入任何内容：文件夹 {folder} 没有 CelikPanel 用于此网站的标记（它是在 CelikPanel 之外创建或替换的）。请在服务器上检查；如需重新开始，请将其移到别处，删除该网站并重新添加，然后将其文件放回。', // c488c7d4
    'err.SITE_NOT_PROVED.other_site_admin': '未读取或写入任何内容：文件夹 {folder} 属于之前名为 {name} 的网站。请在服务器上将其移到别处，然后删除此网站并重新添加。', // 5ab3598f
    'err.SITE_NOT_PROVED.later_site_admin': '未读取或写入任何内容：此请求针对的是之前名为 {name} 的网站，而文件夹 {folder} 现在属于之后使用该名称的网站。无需在服务器上移动任何内容：请重新读取该页面。', // 3adc6959
    'err.SITE_NOT_PROVED.unreadable_admin': '未读取或写入任何内容：CelikPanel 无法读取文件夹 {folder} 的标记。请在服务器上检查该文件夹及其文件系统，然后重试。', // 070e29c4
    'err.SITE_NOT_PROVED.incomplete_admin': '未读取或写入任何内容：该请求未完整指明网站 {name}。这是 CelikPanel 的故障：请重试；如果问题持续存在，请报告。', // a97341db
    'err.SITE_CHANGED': '未执行此操作，也未更改任何内容：等待期间，该网站被删除、重命名或转到了另一个订阅，或其名称已归另一个网站使用。请重新读取该页面以查看网站的当前状态。', // 8dd9f420
    'err.WORDPRESS_SITE_CHANGED': '此操作未继续：等待轮到它时，该网站被删除、重命名或转到了另一个订阅，因此未再为其执行任何操作（更新之前创建的备份未还原）。请重新读取该页面。', // abb86eea
    'err.RUNTIME_APP.site_not_proved': '未更改任何内容：无法确认服务器上的网站文件属于此网站。请重新读取该页面；如果问题持续存在，由服务器管理员检查该网站的文件夹。', // e9f26f6f
    'err.SERVICE_APP.site_not_proved': '未更改任何内容：无法确认服务器上的网站文件属于此网站。请重新读取该页面；如果问题持续存在，由服务器管理员检查该网站的文件夹。', // e9f26f6f
    'err.SITE_NOT_DELETED': '该网站未被删除，也未更改任何内容：需要先解决服务器上的问题，由您的服务商处理。请联系您的服务商，然后重新删除该网站。', // 087033e7
    'err.SITE_NOT_DELETED.no_mark_admin': '未删除任何内容：以 {name} 命名的文件夹 {folder} 没有 CelikPanel 的标记，因此 CelikPanel 不会删除此网站。请在服务器上将该文件夹移到网站文件夹之外的其他位置，然后重新删除该网站：届时会移除网站的其余部分，移走的文件夹由您自行保留或移除。', // 01ce6a4e
    'err.SITE_NOT_DELETED.unreadable_admin': '未删除任何内容：CelikPanel 无法读取以 {name} 命名的文件夹 {folder} 的标记，因此不会删除此网站。请在服务器上检查该文件夹及其文件系统，或将该文件夹移到网站文件夹之外的其他位置，然后重新删除该网站：届时会移除网站的其余部分，移走的文件夹归您所有。', // 5828cb4d
    'err.SITE_NOT_DELETED.step_running': '该网站未被删除，也未更改任何内容：该网站的另一项任务（例如还原、更新或扫描）仍在运行。完成后，请重新删除该网站。', // 2f5faa30
    'err.SITE_NOT_DELETED.step_running_admin': '未删除任何内容：该网站的另一项任务（例如还原、更新或扫描）仍在运行；完成后，请重新删除该网站。如果没有显示该网站有任务在运行而问题仍持续存在，说明有任务卡住：请重启 CelikPanel Agent（sudo systemctl restart celikpanel-agent；网站继续运行，当时正在运行的其他任务可能无法完成），然后重新删除该网站；如果 Agent 无法停止，请重启服务器。', // c8f90ebd
    'err.DOMAIN_DELETION_FAILED.site_step_running': '删除在处理网站之前已停止：该网站的另一项任务（例如还原、更新或扫描）仍在运行，因此未移除网站的任何内容。完成后，请使用“重试此删除”：它会从停止处继续。', // 073be25c
    'err.DOMAIN_DELETION_FAILED.site_step_running_admin': '删除在处理网站之前已停止：该网站的另一项任务（例如还原、更新或扫描）仍在运行，因此未移除网站的任何内容。完成后，请使用“重试此删除”。如果没有显示该网站有任务在运行而问题仍持续存在，说明有任务卡住：请重启 CelikPanel Agent（sudo systemctl restart celikpanel-agent；网站继续运行，当时正在运行的其他任务可能无法完成），然后重试；如果 Agent 无法停止，请重启服务器。', // 3cbbc182
    'err.SITE_NOT_CREATED': '无法创建该网站，也未为其创建任何内容：需要先解决服务器上的问题，由您的服务商处理。请联系您的服务商，然后重新添加该网站。', // 986df493
    'err.SITE_NOT_CREATED.no_mark_admin': '无法创建网站 {name}，也未为其创建任何内容：CelikPanel 无法在新网站的文件夹上设置其标记，因为存放网站文件夹 {folder} 的文件系统不保存此类标记（扩展属性）。请将网站文件夹放到支持此类标记的文件系统（ext4、XFS 或 Btrfs）上，然后重新添加该网站。', // 84c5679f
    'err.SITE_NOT_CREATED.unconfirmed': '无法创建网站 {name}，且 CelikPanel 无法确认为其创建的所有内容都已移除，因此该域名保留在列表中。请在那里删除该域名，然后重新添加该网站。', // 734a72a2
    'err.FILE_ACCESS_REFUSED.site_being_deleted': '此网站正在删除中，因此未更改任何内容。', // ffd2af56
    'err.FILE_ACCESS_REFUSED.home_not_proved': '无法确认服务器上该网站的文件夹属于此网站，因此未更改任何内容。', // 56fd6751
    'filechg.accountUnknown': '无法读取 {name} 是否仍然存在，因此其访问权限保持不变。', // dce57dd5
    'err.FILE_ACCESS_REFUSED.account_unreadable': '服务器无法读取其账户列表，因此未更改任何内容。请稍后重试；如果问题持续存在，由服务器管理员检查服务器。', // 983a5fef
    'err.DOMAIN_LOG_UNREADABLE': '无法从服务器读取此日志，因此未显示任何行；未更改任何内容。请稍后重试。如果问题持续存在，由服务器管理员检查服务器。', // 184c1947
    'err.DOMAIN_LOG_NOT_CLEARED': '未清空日志。请重试；如果问题持续存在，由服务器管理员检查服务器。', // 235224cc
    'err.DOMAIN_LOG_CLEAR_UNKNOWN': '服务器没有响应，因此尚不清楚日志是否已清空。再次清空是安全的。', // 55debaf5
    'err.DOMAIN_DELETION_FAILED.site_processes_left': '删除已停止：网站账户 {account} 的登录已关闭，网站不再响应，但无法结束该账户的一个程序，因此该账户、其文件及其访问文件夹均予保留。在服务器上，ps -o pid,stat,args -u {account} 会显示仍在运行的内容；请将其结束（sudo pkill -KILL -u {account}；状态为 D 的程序正在等待其磁盘或网络，可能需要重启服务器），然后使用“重试此删除”：它会从停止处继续。', // d16ac948
    'dashboard.audit.action.subscription.transfer_rotate_refused': '服务器拒绝移除已转让订阅的前所有者的密码和密钥', // 326a8ca5
    'dashboard.audit.action.wordpress.update.site_changed': '未将一次失败的 WordPress 更新从备份还原，因为在此期间该网站被删除、重命名或转到了另一个订阅', // e40c0d3c
    'err.FTP_LOGIN_REFUSED.no_sign_in_admin': '该登录账户无法在此服务器上登录：此处的 SSH 只接受密钥（或拒绝没有命令行的账户），且 FTP over TLS 不可用，因此未创建该账户，并已撤销之前的步骤。请从“组件”安装 FTP 服务器（vsftpd），或允许 SSH 使用密码。', // 0b34f25d
    'myPlan.diskAccessTooLarge': '{sites} 的命令行访问临时文件夹中的文件过多，无法统计，因此在您删除其中不需要的内容之前，上传会受到限制；之后由下次测量决定。', // c95fd2cf
    'fileAccess.incomplete.sign_in': '登录已关闭：无法启动新的 FTP、SFTP 或 SSH 会话。有一个打开的会话无法结束，因此关闭尚未完成；由您的服务商结束它。请联系他们，然后重新保存。', // a8ec3e34
    'fileAccess.incomplete.command_line': '命令行已停用：无法再次启动。有一个打开的会话无法结束，因此停用尚未完成；由您的服务商结束它。请联系他们，然后重新保存。', // 3cbad9b1
    'adminNext.access.incomplete.sign_in': '{account} 的登录已关闭：无法启动新的 FTP、SFTP 或 SSH 会话。该账户有一个打开的会话无法结束，因此其访问文件夹会保持挂载，直到该会话结束。请在服务器上将其结束（sudo loginctl terminate-user {account}），然后重新保存。', // ffb07c44
    'adminNext.access.incomplete.command_line': '{account} 的命令行已停用，无法再次启动。该账户有一个打开的会话无法结束，因此命令行的文件夹会保留，直到该会话结束。请在服务器上将其结束（sudo loginctl terminate-user {account}），然后重新保存。', // efc61ec5
    'fileAccess.closingLeft': '登录已关闭，但服务器上的关闭操作尚未完成；由您的服务商完成。请联系他们，然后重新保存。', // b2c5fdf3
    'fileAccess.commandLineLeft': '命令行已停用，无法再次启动，但服务器上的停用操作尚未完成；由您的服务商完成。请联系他们，然后重新保存。', // 6d0e2631
    'adminNext.access.closingLeft': '{account} 的登录已关闭，但服务器上的关闭操作尚未完成：该账户的一个程序仍在运行（打开的会话，或网站自己的 PHP、应用或计划任务），或其访问文件夹的一部分尚未移除。请结束该账户的程序（sudo pkill -KILL -u {account}；网站的 PHP 和应用会在几秒钟内自动重新启动，计划任务则在到时运行），然后立即重新保存：它会从停止处继续。如果问题持续存在，ps -u {account} 会显示占用该文件夹的程序；请在网站中解决。', // 9c96bfd8
    'adminNext.access.commandLineLeft': '{account} 的命令行已停用，无法再次启动，但其文件夹仍在该账户的访问文件夹中：该账户的一个程序仍在使用它们（打开的会话，或网站自己的 PHP、应用或计划任务），或它们尚未移除。请结束该账户的程序（sudo pkill -KILL -u {account}；网站的 PHP 和应用会在几秒钟内自动重新启动，计划任务则在到时运行），然后立即重新保存：它会从停止处继续。如果问题持续存在，ps -u {account} 会显示占用该文件夹的程序；请在网站中解决。', // 3696b50c
    'fileAccess.warn.root_left': '登录已按您的要求关闭。该访问在服务器上留下的部分文件尚无法移除；由您的服务商完成。重新保存会继续移除。', // 6ed15ba2
    'adminNext.access.rootLeft': '{account} 的登录已按要求关闭，但其访问文件夹 {folder} 尚未移除：该账户的一个程序仍在使用或更改它（打开的会话，或网站自己的 PHP、应用或计划任务），或其中的文件数量超出单次可移除的范围。请结束该账户的程序（sudo pkill -KILL -u {account}；网站的 PHP 和应用会在几秒钟内自动重新启动，计划任务则在到时运行），然后立即重新保存：移除会从停止处继续。如果问题持续存在，ps -u {account} 会显示占用该文件夹的程序；请在网站中解决。', // 673f39c6
    'err.SITE_STEP_REFUSED': '未执行此操作，也未使用该网站的账户运行任何内容：服务器缺少 CelikPanel 在该网站的保护之内运行它所需的内容。由谁处理：服务器管理员（您的服务商）。下一步：请其解决，然后重新启动此操作。正在运行的网站继续运行。', // ca7b6c84
    'err.SITE_STEP_REFUSED.admin': '未执行此操作，也未使用该网站的账户运行任何内容：服务器拒绝在该网站的保护之内启动此步骤。服务器的说明：{line} 由谁处理：您（服务器管理员）。下一步：在服务器上解决该行指出的问题，然后重新启动此操作。正在运行的网站继续运行。', // 713c4b52
    'err.SITE_PHP_SERVICE_FAILED.step_refused': '未创建网站 {domain}，也未使用该网站的账户运行任何内容：此服务器缺少 CelikPanel 在该网站的保护之内运行 PHP 自身步骤所需的内容。没有留下残留，也未影响其他任何网站；正在运行的网站继续运行。由谁处理：服务器管理员。下一步：在服务器上解决详情中指出的问题，然后重新创建该网站。', // e6c620d6
    'runtime.reason.step_refused': '服务器拒绝使用该网站的账户运行此步骤，因此未运行任何内容：它缺少 CelikPanel 在该网站的保护之内运行此步骤所需的内容。之前正在运行的程序继续运行。由谁处理：服务器管理员（下方的服务器说明会指出缺少什么）。下一步：在服务器上解决，然后重新启动此操作。', // 36de2d6a
    'svcapps.reason.step_refused': '服务器拒绝使用该网站的账户运行此步骤，因此未运行任何内容：它缺少 CelikPanel 在该网站的保护之内运行此步骤所需的内容。之前正在运行的应用继续运行。由谁处理：服务器管理员（服务器的说明会指出缺少什么）。下一步：在服务器上解决，然后重新启动此操作。', // 427d553c
    'pnow.site_view.body_mount_table': '无法将这些文件夹设为独立的挂载点，或其下仍有被隐藏的 bind 挂载，或那里有服务器所有者自己的挂载（CelikPanel 将其原样保留）：{domain}。各网站照常运行，但绑定在其下的网站的域名可能会出现在其他网站程序的挂载表中；在此设置生效之前，CelikPanel 不会在此服务器上使用网站账户运行任何内容：数据库导入、还原和移动、应用安装、新的 PHP 网站、PHP 设置和 PHP 版本切换都会因此停止。由谁处理：管理员。下一步：在服务器上，sudo journalctl -u celikpanel-agent 和 sudo findmnt -o TARGET,SOURCE,PROPAGATION <folder> 会显示原因；您自己在那里的挂载需移到别处。CelikPanel 会在每次检查时以及网站程序每次启动时重试；设置生效后此行会自动消失，对于被隐藏的 bind 挂载，最迟在服务器重启时消失。', // c6e3083e
    'import.detail.stepRefused': '未导入：服务器拒绝使用该网站的账户加载此数据库，因此未向其中加载任何内容。由谁处理：服务器管理员。下一步：在服务器上解决其指出的问题，然后重新导入。服务器的说明：{line}', // 3d2d6d5b
    'pnow.site_view.title_server_files_put_right': 'CelikPanel 在此服务器自己的账户文件上发现了一个挂载，已将其移除，并停用了对各网站副本的修复', // b25def77
    'pnow.site_view.body_server_files_put_right': 'CelikPanel 重新绑定各网站自己的账户文件副本时，服务器自己的 {domain} 上出现了一个挂载。CelikPanel 立即将其移除，因此服务器的文件已恢复为自己的文件；并在 Agent 下次启动之前停用了该修复。下次账户更改后，正在运行的网站程序在重启之前可以读取所有账户的名称。由谁处理：管理员。下一步：将发生的情况告知 CelikPanel 技术支持（Agent 日志：sudo journalctl -u celikpanel-agent | grep "site account views"），然后重启 Agent（sudo systemctl restart celikpanel-agent）：它启动时会重新绑定这些副本，此行会在下次检查时消失。', // ad7a09f3
    'pnow.site_view.title_owner': '部分网站程序在服务器上被修改过，因此 CelikPanel 将其原样保留', // 41df4371
    'stasks.timers': '这些任务在此网站自己的限制之内运行。如果任务到下次运行时间时仍在运行，不会再启动一个；如果运行期间到了运行时间，则会在结束后立即再启动一次。', // 21231477
    'stasks.source.owner': '服务器所有者手动更改了此网站的任务文件。该文件会保留，任务按其内容运行；在此处所做的更改会在旁边等待，直到服务器所有者将其采用。', // 8ea87100
    'stasks.source.missing': '服务器上缺少此网站的任务文件，但其定时器仍在；它们照常运行，在该文件恢复之前，此处无法保存任何更改（否则会移除其他所有任务）。由管理员根据 CelikPanel 上次创建定时器时所用的内容重建该文件。', // 407a68a8
    'stasks.source.crontab': '此网站缺少任务文件，且其账户又有了 crontab，因此其任务从该 crontab 运行，在该网站的限制之外。由服务器所有者移除残留的定时器文件（{units}）；在此之前，此处无法保存任何内容。', // 383c1f15
    'stasks.rebuild.button': '重建任务文件', // 1946e31b
    'stasks.rebuild.confirm': '重建此网站的任务文件？', // b63e29d5
    'stasks.rebuild.body': '该文件会根据 CelikPanel 上次创建此网站的定时器时所用的内容重新写入。其他内容不会更改，定时器继续运行。文件将包含：', // a1ffa90e
    'stasks.rebuild.empty': '（没有行）', // 788d2d68
    'stasks.rebuild.done': '任务文件已恢复；此页面上的更改重新可用。', // a00fdc61
    'stasks.rebuild.busy': '未重建任何内容：面板正在更新，或正在将某个网站纳入其限制。完成后，请再次点击“重建”。', // 7b414fb3
    'stasks.rebuild.kept': '此服务器上有一个网站纳入限制的操作未完成；“当前问题”和该网站“概览”中的卡片会显示它，并提供“重试”。未更改任何内容：解决后会重建任务文件。', // 086e7c4e
    'stasks.rebuild.build': '未重建任何内容：CelikPanel 的 Agent 与面板运行的构建版本不同。这在面板更新期间的短时间内属于正常情况，更新完成后会自动结束；届时请再次点击“重建”。如果问题持续存在，由管理员查看恢复日志：sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50。', // 90453a79
    'stasks.rebuild.unknown': '尚不清楚发生了什么。请重新读取此页面。', // 6ef10188
    'stasks.reappeared': '此网站的账户又被创建了 crontab（{n}行）。只有 root（服务器所有者）能够创建它，它在该网站的限制之外运行：', // 9968838a
    'stasks.reappearedSite': '此网站的账户又有了 crontab（{n}行），并在该网站的限制之外运行。cron 允许了此账户，因此可能是该网站自己的代码创建的：', // 4397c79b
    'stasks.notRun': '任务文件中的以下行不会运行：', // 30138013
    'stasks.reason.schedule': '无法读取的时间', // c91ee697
    'stasks.reason.mailto': '无法通过邮件发送输出；输出会随每次运行保存', // e10fbd7b
    'stasks.reason.home': '不能使用其他主文件夹', // c3c542cd
    'stasks.reason.shell': 'shell 必须是完整路径', // 5ebdbb9c
    'stasks.reason.env_value': '该值不是服务器可以读取的文本（含有引号、反斜杠、控制字符或非 UTF-8 的字节）', // 1f924a12
    'stasks.reason.carriage': '该行含有隐藏的控制字符', // 37e0eb10
    'stasks.reason.empty': '只有时间，没有命令', // 618894b3
    'stasks.reason.invalid_env': '不是有效的设置', // 181311b5
    'stasks.reason.too_long': '超过 cron 可运行的长度（最多998字节）', // 3e2112f6
    'stasks.reason.helper_setting': '也会传给服务器用于启动每个任务的辅助程序；请改为在命令中设置（NAME=value command）', // b7f3f27a
    'stasks.reason.cron_setting': '在某些 cron 程序中会改变任务的运行时间，而定时器无法做到这一点；请删除该行，并在每个任务的时间安排中设置时间', // 56cda28b
    'stasks.state.off': '已在服务器上停用', // 3387084b
    'stasks.state.at_boot': '每次服务器启动后运行', // 7e906dad
    'stasks.state.kept': '其文件在服务器上被修改过，已保留', // 185efb2a
    'stasks.state.waiting': '尚未安排：请重新保存', // 8aa4e317
    'stasks.state.not_run': '不运行', // 91193a41
    'stasks.state.not_on_yet': '尚无法启用；CelikPanel 会在下次启动或保存时重试', // 7c87997f
    'stasks.run.never': '服务器启动以来尚未运行。', // b2b3d1c9
    'stasks.run.running': '自 {time} 起运行。', // ef420972
    'stasks.run.succeeded': '上次运行 {time}，{seconds} 秒，正常结束。', // 4efa7fc6
    'stasks.run.failed': '上次运行 {time}，{seconds} 秒，结束状态为 {status}（{result}）。', // db849a18
    'stasks.run.unknown': '上次运行 {time}；尚不清楚其结束情况。', // 6f8cf1b5
    'stasks.run.skipped': '已跳过 {time}：当时缺少此网站的限制文件，而任务绝不会在没有它的情况下运行。该文件恢复后，任务会在下次运行时间重新运行。', // 1ee9beba
    'stasks.next': '下次运行 {time}。', // 8bbb4af9
    'stasks.output': '其最后输出的行', // f0dbea78
    'slim.tasks.title': '计划任务', // 21c4a0a3
    'slim.tasks.moved': '该网站的计划任务在这些限制之内运行。', // 3d645ed8
    'slim.tasks.cron': '该网站的计划任务仍在 cron 中运行，处于这些限制之外，并且该网站自己的代码可以在那里添加更多任务。', // 8a35883e
    'slim.tasks.unknown': '无法读取该网站的计划任务在何处运行。', // 7dc3b475
    'slim.tasks.reappeared': '此网站的账户又被创建了 crontab（{n}行）；它在限制之外运行。只有 root（服务器所有者）能够创建它；“计划任务”会列出其中的行。', // 0cfc920a
    'slim.tasks.reappearedSite': '此网站的账户又有了 crontab（{n}行），并在限制之外运行。cron 允许了此账户，因此可能是该网站自己的代码创建的。由服务器所有者将其移除，并禁止该账户使用 cron；“计划任务”会列出其中的行。', // 11bc54c3
    'slim.tasks.mailOwner': '此处的端口 465 或 587 由服务器所有者自己的邮件服务使用（或有其他程序在那里监听）；CelikPanel 未在那里为网站的任务和程序开放任何内容，它们只有在该程序的发布方式允许时才能访问它。它们可以通过外部邮件服务商发送，或由服务器所有者将这些端口交还给 CelikPanel 的邮件服务。', // 71c9d109
    'slim.tasks.mailAbsent': '此服务器上未设置 CelikPanel 的邮件发送服务，因此网站的任务和程序无法通过它发送。在此服务器上设置邮件后，它们即可使用邮箱的密码通过它发送。它们也可以通过外部邮件服务商发送。', // 3b8f8f2e
    'slim.tasks.mailOwnerFile': '服务器所有者更改了发信限制的文件，该文件已保留；网站可以访问哪些邮件端口由该文件决定。', // b426b421
    'slim.tasks.cronBack': '该网站的账户存在 crontab，因此其定时器保持停用。如果其中是该网站记录中的任务，“重试”会完成将任务放回 cron 的操作（并移除残留的定时器文件）。如果其中是其他内容，“重试”不会作任何更改：由服务器所有者将其与 /etc/celikpanel-cron/{site}.crontab 进行比较并保留其中一个，然后由管理员点击“重试”。如需保留定时器，请移除该 crontab（sudo rm /var/spool/cron/crontabs/{account}）；“重试”会重新启用定时器。如需保留 cron 并使用记录中的任务，请以同样方式移除它，然后运行以下命令，每一步仅在前一步成功后执行：{steps} 之后“重试”会移除残留的定时器文件和该记录。', // 8ca05427
    'slim.tasks.cronBackOther': '该网站的账户存在 crontab，因此其定时器保持停用。“重试”会完成将任务放回 cron 的操作：它会移除残留的定时器文件和该记录，并将 crontab 原样保留。', // 65d3662f
    'slim.tasks.recovery': '该网站任务的一次转移被中断；Agent 启动时，其结果为“{outcome}”（{time}）。', // c39d2ae4
    'slim.tasks.rows': '该网站的{n}个任务会变为限制之内的定时器；设置和已暂停的任务也会一并移入。不会重启任何内容，正在运行的任务也不会停止。', // f44c5b32
    'slim.tasks.none': '该网站目前没有计划任务；从现在起，其任务会在其限制之内运行。', // 337fdf64
    'slim.tasks.blocking': '以下行使该网站的所有任务都留在 cron 中：{list}。请将其删除，或在“计划任务”页面将其保留（管理员），然后重新转移。', // 1488e488
    'slim.tasks.mail': '此后，发送邮件的任务无法使用端口 25；它需通过端口 465 或 587 发送：连接到此服务器自己的主机名并使用邮箱的名称和密码，或使用其在外部邮件服务商的账户。', // d728434a
    'slim.tasks.privileged': '以下任务调用了需要额外权限的程序（set-user-id，例如 sudo、crontab、ping 或 sendmail）；在限制之内，这些程序会在没有该权限的情况下运行，可能会失败：{list}。', // 48b9a36a
    'slim.tasks.previewUnknown': '暂时无法读取该网站的计划任务转移后会变成什么。转移时仍会自行检查每一行，不会只转移一部分。', // b681f175
    'slim.tasks.step': '正在转移计划任务', // f63f4e28
    'slim.tasks.done.moved': '计划任务现在在限制之内运行。', // 5cf6fe01
    'slim.tasks.done.stayed': '计划任务留在了 cron 中：{list}。', // d69b62f8
    'slim.tasks.done.back': '计划任务现在在限制之内运行，但该网站的账户又有了 crontab，并在限制之外运行。由服务器所有者将其移除，或将其中的行移到“计划任务”。', // 20be5e1d
    'slim.tasks.why.cron_allow_owner': '未转移任何内容：服务器自己的 cron 设置仍会允许该网站的账户使用 cron（服务器所有者的 /etc/cron.allow 列出了它，CelikPanel 的文件已被删除，或账户来自目录服务）。由服务器所有者更改该设置，然后“重试”会将该网站纳入限制。', // 2d472156
    'slim.tasks.why.crontab_changed': '转移期间该网站的 crontab 发生了变化，因此未转移任何内容，crontab 保持现状。请点击“重试”。', // 6f1f1cf7
    'slim.tasks.why.limits': '未转移任何内容：无法将该网站的限制文件放到服务器上。Agent 日志会显示原因（sudo journalctl -u celikpanel-agent）；然后请点击“重试”。', // ff83cfaf
    'slim.tasks.why.processes_unread': '未转移任何内容：Agent 无法确定该网站账户的每个进程运行的是哪个程序，因此其中如有 crontab 命令，在 cron 关闭后仍可能安装 crontab。由管理员查看该账户的进程（sudo ps -fu 后接账户名称），并结束 Agent 日志指出的进程（sudo journalctl -u celikpanel-agent）；然后请点击“重试”。', // 743855a6
    'slim.tasks.why.put_back': '无法转移计划任务；crontab 保持原样，没有留下任何定时器。Agent 日志会指出是哪一步（sudo journalctl -u celikpanel-agent）。', // b790500c
    'slim.tasks.why.no_cron': '无法读取该网站的 crontab（未安装 cron，或它拒绝读取）；未更改任何内容。', // df2197de
    'slim.tasks.why.unknown': '尚不清楚计划任务是否已转移。点击“重试”之前，请重新读取此页面：如果转移未完成，卡片会显示它并提供“重试”，其记录会保存 crontab，因此不会丢失任何内容。', // abe7281f
    'slim.tasks.undoWhy.unknown': '尚不清楚任务是否已回到 cron。请重新读取此页面：如果未完成，卡片会显示它并提供“重试”；crontab 和定时器绝不会同时启用。', // 763b8a1a
    'slim.tasks.why.other': '未转移计划任务；未更改任何内容。Agent 日志会显示原因（sudo journalctl -u celikpanel-agent）。', // cda7635a
    'slim.tasks.undoWhy.cron_allow_owner': '未更改任何内容：服务器自己的 cron 设置会禁止该网站的账户使用 cron（服务器所有者的 /etc/cron.allow 未列出它，或 /etc/cron.deny 列出了它）。由服务器所有者更改该设置，然后可以再次点击此按钮。', // 351ee797
    'slim.tasks.undoWhy.source_owner': '未更改任何内容：该网站的任务文件在服务器上被手动更改，或已不存在，将任务放回会丢失这些内容。如果文件已不存在，请先在“计划任务”页面重建。', // d7d67a0f
    'slim.tasks.undoWhy.crontab_changed': '未更改任何内容：该网站的账户又有了 crontab，并在其限制之外运行。它绝不会被覆盖；由服务器所有者先将其合并到“计划任务”中或将其移除。', // bb790e20
    'slim.tasks.undoWhy.other': '未将任务放回 cron。Agent 日志会显示原因（sudo journalctl -u celikpanel-agent）。', // c4b3a4ed
    'slim.tasks.running.none': '该网站的计划任务目前未在运行：其 crontab 已清空，定时器已停用。点击“重试”后，它们会重新运行。', // 909620d9
    'slim.tasks.running.timers': '该网站的计划任务目前作为定时器在其限制之内运行。', // 5156e315
    'slim.tasks.running.cron': '该网站的计划任务目前与以前一样从 cron 运行；该网站残留的定时器文件已停用。', // eca4f8eb
    'slim.tasks.undo.button': '将任务放回 cron', // 40f039e9
    'slim.tasks.undo.confirm': '将此网站的任务放回 cron？', // c21d9b34
    'slim.tasks.undo.body': '该网站的 crontab 会按任务目前的状态原样取回它们，并移除其定时器；在服务器上停用了定时器的任务会以暂停状态恢复。之后，它们会重新在该网站的限制之外运行，且该网站自己的代码可以重新向其 crontab 添加任务。', // acb89f4d
    'slim.tasks.undo.go': '放回', // aadf9df0
    'slim.tasks.undo.step': '停用定时器，开放 cron，写入并检查 crontab，然后移除定时器', // 7b61d57d
    'slim.tasks.undo.done': '任务已重新在 cron 中运行。', // 26e7c51e
    'slim.tasks.undo.paused': '以下任务恢复后处于暂停状态，因为它们的定时器已在服务器上停用；请在“计划任务”页面继续运行它们：', // 484faf92
    'slim.tasks.undoWhy.timers_unread': '未更改任何内容：无法读取该网站定时器的状态，因此尚不清楚哪些任务已在服务器上停用。请过一分钟重新读取此页面，然后再次点击；Agent 日志会显示原因（sudo journalctl -u celikpanel-agent）。', // df3da884
    'slim.tasks.undo.title': '正在将任务放回 cron', // 789d33c3
    'err.SITE_TASKS_SOURCE_MISSING': '服务器上缺少此网站的任务文件，而其任务仍作为定时器运行，因此未更改任何内容：现在更改会移除其他所有任务。由管理员在此页面重建该文件；然后请重新更改任务。', // 815b0031
    'err.CRON_COMMAND_TOO_LONG': '命令超过 cron 可运行的长度（最多998字节），因此未保存任何内容。请将命令放入脚本文件，并从任务中运行该脚本。', // 8a8cc6b8
    'err.CRON_TASK_LINE_BREAK': '每个任务只占一行，而其命令、时间安排或说明中含有换行，因此未保存任何内容。请将命令写在一行中，为其他每条命令单独创建任务，或将这些命令放入脚本文件，并从任务中运行该脚本。', // 739fee0a
    'err.SITE_TASKS_CRON_SETTING': '此网站任务文件中的一项设置（CRON_TZ、RANDOM_DELAY 或 START_HOURS_RANGE）在某些 cron 程序中会改变任务的运行时间，而定时器无法做到这一点，因此未保存任何内容。由服务器所有者移除任务文件中的该行，并在每个任务的时间安排中设置时间；然后请重新保存。', // c1ed9dae
    'err.SITE_TASKS_ENV_VALUE': '此网站任务文件中的一项设置含有服务器无法读取的值，因此未保存任何内容。由服务器所有者更正任务文件中的该行；然后请重新保存。', // 27b2ca1b
    'err.SITE_TASKS_LIMITS_MISSING': '任务已保存，但尚不会运行：此网站的限制文件未在服务器上就位，而任务不会在该网站的限制之外运行。由管理员打开该订阅的限制并保存；然后请重新保存该任务。', // 58509911
    'dashboard.audit.action.site.tasks_undo': '将一个网站的计划任务放回了 cron（{target}）', // c9af692e
    'dashboard.audit.action.site.tasks_source_rebuild': '重建了一个网站的任务文件（{target}）', // dcaf618a
    'pnow.site_move_kept.title': '网站纳入限制的操作未完成：{domain}', // df233f40
    'pnow.site_move_kept.body': '可能有程序已停止，或该网站的计划任务可能未运行；在此问题解决之前，不会将任何网站纳入限制。该网站的卡片会说明如何处理。', // c44fc756
    'pnow.site_move_kept.action': '打开网站', // 69ad873c
    'pnow.site_tasks_held.title': '计划任务被暂停执行：{value}个网站', // 8664e3eb
    'pnow.site_tasks_held.body': '缺少限制文件时，以下网站的计划任务不会运行（{other}），服务器重启后也是如此：{domain}。由管理员保存该订阅的限制；文件恢复后，任务会在下次运行时间重新运行。如果手动放回文件，还需要运行 sudo systemctl daemon-reload。', // dffe3282
    'pnow.site_tasks_held.action': '打开监控', // 19ef7c4d
    'pnow.site_lingering.title': '网站账户使自己的程序持续运行', // c652af27
    'pnow.site_lingering.body': '这些账户启用了会话保持（linger），因此它们启动的程序会在其限制之外继续运行：{domain}。由服务器所有者用以下命令结束：{other}', // 5e90ed3a
    'pnow.site_lingering.action': '打开监控', // 19ef7c4d
    'pnow.site_user_manager_open.title': '网站账户可以启动自己的服务管理器', // 5f83282d
    'pnow.site_user_manager_open.body': '这些账户通过 SFTP 登录时，其自己的服务管理器可以启动，并在其限制之外运行程序：{domain}。由服务器所有者用以下命令关闭：sudo systemctl mask {other}', // fb5564c8
    'pnow.site_user_manager_open.action': '打开监控', // 19ef7c4d
    'pnow.cron_allow_lists_sites.title': 'cron 重新对已纳入限制的网站开放', // 0378d7be
    'pnow.cron_allow_lists_sites.body': '服务器所有者的 {other} 允许以下账户使用 cron：{domain}。它们添加的任务在其限制之外运行。由服务器所有者从该文件中移除这些名称。', // a55fdde4
    'pnow.cron_allow_lists_sites.action': '打开监控', // 19ef7c4d
    'pnow.cron_not_closed.title': 'cron 未对已纳入限制的网站关闭', // 7fbde2ba
    'pnow.cron_not_closed.body': 'CelikPanel 未写入 {domain}，因此这些网站自己的代码仍可以添加在其限制之外运行的 cron 任务（{other}）。由服务器所有者检查该文件；CelikPanel 会在下次启动时重试。', // 657fedde
    'pnow.cron_not_closed.action': '打开监控', // 19ef7c4d
    'pnow.cron_owner_removed.title': '此服务器上的 /etc/cron.allow 已被删除', // 71ee65a8
    'pnow.cron_owner_removed.body': '任务在限制之内运行的网站又可以在限制之外使用 cron。CelikPanel 不会自动重新写入该文件。', // 886babe7
    'pnow.cron_owner_removed.confirm': 'CelikPanel 会重新写入 /etc/cron.allow：目前可以使用 cron 的所有账户都会保留该权限，这些网站的账户除外。', // 9ca16502
    'pnow.cron_owner_removed.action': '重新关闭', // 8b0e7e6f
    'pnow.site_crontab_returned.title': '已纳入限制的网站又被创建了 crontab', // 43bbbad9
    'pnow.site_crontab_returned.body': '以下账户又有了由 root 创建的 crontab（共{value}行）：{domain}。其中的行在网站的限制之外运行。由服务器所有者将其移到该网站的“计划任务”中，或移除该文件（对这些账户会拒绝 crontab -r；文件位于 /var/spool/cron/crontabs，使用 cronie 时位于 /var/spool/cron）。', // b287a9be
    'pnow.site_crontab_returned.action': '打开监控', // 19ef7c4d
    'pnow.site_crontab_by_site.title': '已纳入限制的网站又有了 crontab', // 6a3fadd2
    'pnow.site_crontab_by_site.body': '以下账户又有了 crontab（共{value}行）：{domain}。cron 允许了它们，因此可能是网站自己的代码创建的，其中的行在限制之外运行。由服务器所有者禁止这些账户使用 cron，然后移除该文件（位于 /var/spool/cron/crontabs，使用 cronie 时位于 /var/spool/cron）。', // c2f0347b
    'pnow.site_crontab_by_site.action': '打开监控', // 19ef7c4d
    'pnow.linger_owner_removed.title': '此服务器上的会话保持（linger）规则已被删除', // b453c15b
    'pnow.linger_owner_removed.body': '网站账户又可以为自己启用会话保持（linger），并使程序在其限制之外持续运行。CelikPanel 不会自动重新写入该规则。', // 32c623e2
    'pnow.linger_owner_removed.confirm': 'CelikPanel 会重新写入其 polkit 规则：只有管理员和 root 可以为自己启用会话保持（linger）。', // 26c5a5ee
    'pnow.linger_owner_removed.action': '重新关闭', // 8b0e7e6f
    'pnow.linger_not_closed.title': '会话保持（linger）未对网站账户关闭', // 01b51418
    'pnow.linger_not_closed.body': 'CelikPanel 的 polkit 规则未就位（{domain}）：它在服务器上被修改过，或无法写入（{other}）。网站账户可能会使自己的程序在其限制之外持续运行。由服务器所有者检查该文件。', // 3b660406
    'pnow.linger_not_closed.action': '打开监控', // 19ef7c4d
    'slim.tasks.unresolved': '涉及的是此网站的计划任务（步骤 {step}）：其记录保存了 crontab，因此不会丢失任何内容。由管理员点击“重试”；CelikPanel 也会在下次启动时重试。如果“重试”无法完成，由服务器所有者手动将任务放回 cron，每一步仅在前一步成功后执行（先停用定时器，再将任务文件的当前内容作为该账户的 crontab，因此在服务器上停用的任务会按任务文件中的内容恢复；如果该账户有 crontab，操作会停止且不作任何更改，停止后可以重新运行）：{steps} 然后由管理员点击“重试”：它会发现 crontab 已恢复，移除残留的定时器文件和该记录，并允许该账户使用 cron，因此可以重新将网站纳入限制。', // f017fbc0
    'err.CRON_SCHEDULE_UNSUPPORTED': '此处无法使用该时间，因此未保存任何内容。请将时间写为五个字段（分钟、小时、日期、月份、星期），例如 0 3 * * * 表示每天03:00，或从列表中选择。此处不接受 @reboot 或 @daily 之类的词。', // b97ad6ed
    'err.CRON_COMMAND_EMPTY': '该任务没有命令，因此未保存任何内容。请输入任务要运行的命令，然后重新保存。', // 7b4a9464
    'err.SETTING_ABOVE_LIMIT.cron_min_interval': '未保存任何内容：按此时间，任务最短每{value}分钟就会运行一次，而在此网站上，任务的两次运行之间必须至少间隔{limit}分钟。请选择运行间隔至少为{limit}分钟的时间，例如每小时一次，或请您的服务商允许更短的间隔。', // d8797c0d
    'err.SETTING_ABOVE_LIMIT.cron_max_jobs': '未保存任何内容：此网站最多可以有{limit}个计划任务。请删除不再需要的任务，或请您的服务商提高数量。', // e98a58a3
    'pnow.site_view.title_repair_failed': '部分网站程序可以读取此服务器上所有账户的名称', // 50f8b479
    'pnow.site_view.body_repair_failed': '/etc/passwd 或 /etc/group 被替换后，CelikPanel 在十多分钟内都无法重新绑定以下程序自己的副本，将它们重启一次后也是如此：{domain}。它们继续运行，但可以读取所有账户的名称和主文件夹（绝不包括其文件）。CelikPanel 会在每次账户更改时以及每十分钟重试一次，并且每十分钟最多将每个程序重启一次。由谁处理：管理员。下一步：Agent 日志会显示原因（sudo journalctl -u celikpanel-agent | grep "site account views"）；解决原因后，请在该程序的页面上重启它。修复成功或程序停止后，此行会消失。', // 3e67f09d
    'err.APP_STEP_NOT_STARTED': '{app} 的此步骤未运行：服务器无法在该网站的保护之内启动它。由服务器管理员在服务器日志中查看原因并解决；然后请重新启动同一操作，它会从停止处继续。', // fdb2ed82
    'err.APP_STEP_NOT_STARTED.administrator': '{app} 的此步骤未运行：服务器无法在该网站的保护之内启动它。请用 sudo journalctl -u {unit} -n 50 查看原因并解决；然后请重新启动同一操作，它会从停止处继续。', // 874136c7
    'err.APP_STEP_SITE_MEMORY': '{app} 的此步骤已被结束，因为该网站达到了其套餐提供的内存上限。未停止其他任何内容。请在该网站使用的内存减少后重新启动同一操作，或申请内存更多的套餐；它会从停止处继续。', // 08ba8c78
    'err.APP_STEP_SITE_TASKS': '{app} 的此步骤已停止，因为该网站达到了其套餐提供的进程数上限。请在该网站运行的进程减少后重新启动同一操作，或申请更大的套餐；它会从停止处继续。', // 963f5f5a
    'err.APP_SETUP_FAILED.reader': '{app} 的文件已就位，但其自身的设置未完成。该网站会显示“正在设置”，以防其他人代为完成。请在列表中点击“重试设置”；它会从停止处继续。', // cf2edc31
    'err.WORDPRESS_TOOL_NOT_STARTED': '服务器无法在该网站的保护之内启动此 WordPress 步骤，因此它未运行。由服务器管理员在服务器日志中查看原因；解决后，请重新检查或启动。', // cd113e4f
    'err.WORDPRESS_SITE_MEMORY_LIMIT': '此 WordPress 步骤已被结束，因为该网站达到了其套餐提供的内存上限。请在该网站使用的内存减少后重新启动，或申请内存更多的套餐。', // b5b4f889
    'err.WORDPRESS_SITE_TASK_LIMIT': '此 WordPress 步骤已停止，因为该网站达到了其套餐提供的进程数上限。请在该网站运行的进程减少后重新启动，或申请更大的套餐。', // a242e90a
    'wpt.toolNotStartedAdmin': '供管理员参考：sudo journalctl -u {unit} -n 50 会显示原因。', // a1058bfd
    'wpt.toolLimitNext': '重新检查', // fb7099ad
    'wpt.title': 'WordPress 工具', // 61d63075
    'wpt.checking': '正在读取 WordPress 网站…', // de69dfcf
    'wpt.lookingFor': '正在检查此网站是否运行 WordPress…', // 30cbbfd9
    'wpt.unknown': '暂时无法读取该 WordPress 网站。未更改任何内容；请重新读取。', // 54b7118a
    'wpt.notPHP': 'WordPress 工具仅适用于 PHP 网站。', // a710336a
    'wpt.phpMissing': '未安装此网站 PHP 版本的 PHP 命令行，因此无法读取 WordPress。', // 91707e4e
    'wpt.phpMissingNext': '由管理员从“组件”重新安装该 PHP 版本（会一并安装其命令行）。', // 3f548593
    'wpt.phpMissingResumes': '之后请重新打开此页面。', // c3949305
    'wpt.core': 'WordPress {version}', // 771974b9
    'wpt.coreLatest': '已是最新', // ce29b7f8
    'wpt.coreUpdate': 'WordPress {version} 可用', // 1a82a4ce
    'wpt.coreMinor': '安全和维护版本 {version} 可用', // 5931259d
    'wpt.updateTo': '更新到 {version}', // 839c0d0a
    'wpt.confirmCore': '将 WordPress 更新到 {version}？会先创建完整备份（文件和数据库），如果更新失败则自动还原。', // 3cfee22b
    'wpt.step.coreTitle': '正在将 WordPress 更新到 {version}', // 664f426a
    'wpt.step.pluginsTitle': '正在更新插件', // f3360498
    'wpt.step.cloneTitle': '正在将网站复制到 {target}', // 4f267532
    'wpt.step.unread': '已有一分钟无法读取此操作的状态。未重新发送任何内容。服务器会自动继续；此页面能够读取结果时会将其显示。', // 28d3ff0f
    'wpt.dbNotLinked': '此网站的数据库未在面板中关联到该域名，因此备份不会包含它。没有它就不会更新核心；插件仍可以更新。', // 93953cdc
    'wpt.updatesNotChecked': '无法向 wordpress.org 查询有哪些更新。未更改任何内容。', // 5f0ea43a
    'wpt.check': '重新检查', // fb7099ad
    'wpt.autoMinor': '自动安装 WordPress 的安全和维护版本', // dabba55a
    'wpt.autoMinorHint': '每天一次；会先创建备份，如果更新失败则还原。主要版本始终由您决定。', // 02255d1a
    'wpt.autoMinorSaved': '已保存自动更新设置。', // 8b8a4a0c
    'wpt.autoMinorFailed': '未保存自动更新设置。', // 6aa76230
    'wpt.plugins': '插件', // 9514b7ff
    'wpt.themes': '主题', // 43ae3265
    'wpt.none': '无', // dc937b59
    'wpt.upToDate': '已是最新', // ce29b7f8
    'wpt.notFromOrg': '并非来自 wordpress.org — 请在 WordPress 自己的仪表盘中更新', // c6b10ac0
    'wpt.notVerifiable': '{version} — 请在 WordPress 自己的“仪表盘 > 更新”中更新', // 10ae0bc2
    'wpt.themeNote': 'wordpress.org 不发布主题包的校验和，因此 CelikPanel 不安装主题。请在 WordPress 自己的“仪表盘 > 更新”页面更新主题；请先在此域名页面的“高级 → 备份”中创建备份。', // 04d4e1b3
    'wpt.updateSelected': '更新所选插件（{count}）', // 913eaaa2
    'wpt.confirmPlugins': '更新{count}个插件？会先创建备份；如果网站出现故障，会放回之前的插件文件。', // 085e7c80
    'wpt.op.queued': '正在排队等待（服务器上一次只运行一个 WordPress 操作）。', // 5194ccd3
    'wpt.op.backing_up': '正在创建更新前的备份…', // ce726310
    'wpt.op.updating': '正在下载、验证并安装更新…', // d4e6a121
    'wpt.op.restoring': '更新失败；正在还原更新前创建的备份…', // d11fc20d
    'wpt.op.cloning': '正在将网站复制到 {target}…', // e7ac76fd
    'wpt.op.runningResumes': '此页面会自动更新；您可以离开，稍后再回来。', // e0311e85
    'wpt.op.applied': '已完成：{detail}', // 3b60549c
    'wpt.op.failed': '操作未运行：{detail}', // dedaee28
    'wpt.op.failedNext': '未更改任何内容。请查看原因；解决后重试，或稍后重试。', // 019c7c68
    'wpt.op.rolled_back': '更新失败，网站已恢复原状：{detail}', // d408cb7d
    'wpt.op.rolledBackNext': '请检查该网站。可以稍后重试更新，或在 WordPress 自己的仪表盘中更新。', // bd4b63a6
    'wpt.op.needs_review': '结果尚不清楚：{detail}', // 28f8c54b
    'wpt.op.needsReviewNext': '请打开该网站。如果无法正常工作，请从“高级 > 备份”还原备份 {backup}。', // 5ec31d32
    'wpt.op.backup': '事先创建的备份：{backup}', // aeb151c7
    'wpt.op.scheduled': '自动', // 53e0ff34
    'wpt.clone.title': '复制到另一个网站（测试网站）', // c325eb95
    'wpt.clone.hint': '将文件和数据库复制到此订阅的一个空网站，并更改其中的地址。副本会计入您的限制。目前不提供复制回正式网站的功能。', // 90efbb84
    'wpt.clone.target': '目标网站', // b5669a64
    'wpt.clone.choose': '选择网站…', // 22b24425
    'wpt.clone.noTargets': '此订阅没有其他 PHP 网站。请先添加域名或子域名。', // 3fbac5b4
    'wpt.clone.start': '复制', // e21f935f
    'wpt.clone.confirm': '将此 WordPress 网站复制到 {target}？目标的网站文件夹必须为空；会为其创建新的数据库。', // 302c27e1
    'wpt.startFailed': '未启动该操作。', // ac1767ec
    'err.WORDPRESS_OPERATION_RUNNING': '此网站正在进行另一项 WordPress 更新或复制，因此未启动新的操作。请等待其完成；此页面会显示其结果。', // c8bf59c1
    'err.WORDPRESS_UPDATE_NOT_VERIFIABLE': '未更改任何内容：CelikPanel 只安装能够验证的软件包。请在 WordPress 自己的“仪表盘 > 更新”页面更新此项；请先创建备份。', // b6fa70ae
    'err.WORDPRESS_CLONE_TARGET_INVALID': '请选择同一订阅的一个空网站作为目标。未更改任何内容。', // e7a33439
    'err.WORDPRESS_DATABASE_NOT_LINKED': '该网站的数据库未在面板中关联到此域名，因此无法安全地备份或复制。未更改任何内容。', // 7c27f70a
    'err.WORDPRESS_NO_MARIADB': '未为此订阅安装 MariaDB 服务器。由管理员从“组件”安装 MariaDB；然后请重新启动。', // 06e633f6
    'err.WORDPRESS_NO_MARIADB.action': '安装 MariaDB', // ffd8c52e
    'err.WORDPRESS_NOT_DETECTED': '在此网站上未找到 WordPress。未更改任何内容。', // e8ba1499
    'err.WORDPRESS_NOT_PHP_SITE': 'WordPress 工具仅适用于 PHP 网站。未更改任何内容。', // 4a0172b8
    'err.WORDPRESS_RESTORE_PG_CLUSTER_REMOVED': '更新失败，且未还原其备份：该网站的 PostgreSQL 数据库所在的 PostgreSQL 版本已从此服务器移除（其数据已保留）。由服务器管理员从“组件”重新安装该版本，然后从“备份”还原该备份。', // 4fb8fdd3
    'err.WORDPRESS_RESTORE_PG_CLUSTER_STOPPED': '更新失败，且未还原其备份：该网站的 PostgreSQL 已安装但未在运行。由服务器管理员从“组件”启动它，然后从“备份”还原该备份。', // 0dfd5683
    'err.WORDPRESS_RESTORE_PG_CLUSTER_NONE': '更新失败，且未还原其备份：此服务器上没有正在运行的 PostgreSQL。由服务器管理员从“组件”安装 PostgreSQL，然后从“备份”还原该备份。', // c719356f
    'err.WORDPRESS_RESTORE_PG_MAJOR_MISMATCH': '更新失败，且未还原其备份：备份中的 PostgreSQL 数据库来自与其目前所在版本不同的主要版本，而 CelikPanel 绝不会自行将一个版本加载到另一个版本中。由服务器管理员手动还原，或在旁边安装备份所用的版本。', // 6776d3fa
    'err.WORDPRESS_RESTORE_PG_CLUSTER_UNPLACED': '更新失败，且未还原其备份：在 CelikPanel 的记录为该网站数据库所指定的端口上，没有正在运行的 PostgreSQL。由服务器管理员在 PostgreSQL 页面更新 CelikPanel 的记录，然后从“备份”还原该备份。', // b1bc1737
    'dashboard.audit.action.malware.delete_quarantined': '永久删除了一个隔离的文件', // 8ea44b3f
    'dashboard.audit.action.malware.quarantine': '将一个受感染的文件移到了隔离区', // f5c6ef66
    'dashboard.audit.action.malware.restore': '将一个隔离的文件放回了原处', // 6d52f845
    'dashboard.audit.action.malware.scan.finished': '一次恶意软件扫描已完成', // 0dc93dc5
    'dashboard.audit.action.malware.scan.queued': '将一次恶意软件扫描加入了队列', // ff23632a
    'dashboard.audit.action.malware.schedule': '更改了每周恶意软件扫描', // 655e5750
    'dashboard.audit.action.wordpress.auto_minor_core': '更改了 WordPress 次要版本的自动更新', // 2b4571de
    'dashboard.audit.action.wordpress.clone': '启动了一次 WordPress 复制', // 41b00a0f
    'dashboard.audit.action.wordpress.clone.applied': '一次 WordPress 复制已完成', // 5427bef5
    'dashboard.audit.action.wordpress.clone.failed': '一次 WordPress 复制失败；未保留任何内容', // 8990380f
    'dashboard.audit.action.wordpress.clone.needs_review': '一次 WordPress 复制需要检查', // d4857ce9
    'dashboard.audit.action.wordpress.update': '启动了一次 WordPress 更新', // e93fe954
    'dashboard.audit.action.wordpress.update.applied': '一次 WordPress 更新已完成', // 5f2d8ca1
    'dashboard.audit.action.wordpress.update.failed': '一次 WordPress 更新失败', // 71391898
    'dashboard.audit.action.wordpress.update.restore_failed': '一次 WordPress 更新失败，且无法还原其备份', // 003e3d30
    'dashboard.audit.action.wordpress.update.scheduled': '启动了一次 WordPress 自动更新', // 8c43cb7b
    'dashboard.audit.action.wordpress.update.unknown': '一次 WordPress 更新的结果尚不清楚', // ba6d9bfb
    'mscan.title': '恶意软件扫描', // 56074475
    'mscan.intro': 'ClamAV 会检查此网站的文件中是否有已知的恶意软件。不会自动删除任何内容：受感染的文件可以移到隔离区，也可以放回原处。', // 29e58ab2
    'mscan.checking': '正在读取扫描结果…', // 1b17e28c
    'mscan.unknown': '暂时无法读取扫描结果。未更改任何内容；请重新读取。', // 7da5e224
    'mscan.scanSite': '扫描此网站', // b36ff47e
    'mscan.scanSubscription': '扫描该订阅的所有网站', // 4ea7659c
    'mscan.queued': '扫描已加入队列。', // c515d584
    'mscan.startFailed': '扫描未加入队列。', // 25234dc9
    'mscan.prereq.MALWARE_SCANNER_NOT_INSTALLED': '此服务器上未安装 ClamAV，因此无法扫描网站。', // 95504706
    'mscan.prereq.MALWARE_SCANNER_NOT_INSTALLED.next': '由管理员从“组件”安装 ClamAV。', // 926acfa6
    'mscan.prereq.MALWARE_SIGNATURES_MISSING': 'ClamAV 尚未下载其恶意软件特征库，因此无法扫描网站。', // 9a6abcad
    'mscan.prereq.MALWARE_SIGNATURES_MISSING.next': '请等待 ClamAV 的特征库更新程序（freshclam）；如果一小时内未完成，由管理员检查 ClamAV 组件。', // d481b452
    'mscan.old.reason': 'ClamAV 的特征库已有{days}天未更新 — 结果可能会漏掉较新的威胁。', // 8398685e
    'mscan.old.next': '由管理员在“组件”中检查 freshclam / ClamAV（特征库更新程序必须正在运行并能访问互联网）。', // 8b9e42cd
    'mscan.old.resumes': '扫描仍可运行；特征库更新后，请重新扫描。', // abf5d2a5
    'mscan.prereq.MALWARE_SCANNER_UNKNOWN': '暂时无法读取扫描程序的状态。', // 1ec90913
    'mscan.prereq.MALWARE_SCANNER_UNKNOWN.next': '请稍后重新读取；如果问题持续存在，由管理员检查服务器的 Agent。', // 1d9a6ec6
    'mscan.prereq.resumes': 'ClamAV 就绪后，请重新启动扫描。', // d65a5cfb
    'mscan.openClamAV': '打开 ClamAV', // b5325772
    'mscan.signaturesAge': '特征库是{hours}小时前更新的。', // d1070320
    'mscan.scan.queued': '正在排队等待（服务器上一次只以低优先级运行一个扫描）。', // b25722eb
    'mscan.scan.running': '正在扫描 {domain}（第{done}个网站，共{total}个）…', // bc71b4a8
    'mscan.scan.runningResumes': '此页面会自动更新；您可以离开，稍后再回来。', // e0311e85
    'mscan.scan.clean': '上次扫描 {when}：未发现任何问题。', // c0427830
    'mscan.scan.clean_old_signatures': '上次扫描 {when}：未发现任何问题，但使用的是旧特征库 — 不能据此完全确认安全。', // 8684da62
    'mscan.scan.infected': '上次扫描 {when}：发现{count}个受感染的文件。', // c7218958
    'mscan.scan.infectedNext': '请查看下面的文件并将其移到隔离区。然后请更改该网站的密码并更新其软件。', // 6b3d2994
    'mscan.scan.failed': '上次扫描未完成：{detail}', // 4de2a48b
    'mscan.scan.failedNext': '未更改任何内容。请重新启动扫描；如果再次失败，由管理员检查 ClamAV。', // a10891b8
    'mscan.scan.prerequisite': '上次扫描无法运行，因为 ClamAV 尚未就绪。', // 2153afae
    'mscan.scan.interrupted': '上次扫描因面板重启而中断。未更改任何内容；请重新启动扫描。', // 7627059a
    'mscan.never': '此网站尚未扫描过。', // b78c6ee8
    'mscan.findings': '受感染的文件', // c3ee1da3
    'mscan.col.signature': '检测为', // bf98741c
    'mscan.state.found': '在网站中', // dd45fdec
    'mscan.state.quarantined': '在隔离区中', // 644d132b
    'mscan.state.restored': '已放回原处', // 4a0ee41d
    'mscan.quarantine': '隔离', // f24a1d90
    'mscan.restore': '放回原处', // 4a0ee41d
    'mscan.delete': '永久删除', // 1c92e637
    'mscan.confirmQuarantine': '将 {path} 移到隔离区？网站将无法再使用它；之后可以放回原处。', // c8091961
    'mscan.confirmRestore': '将 {path} 放回网站？它被检测为恶意软件（{signature}）。', // cf181ff1
    'mscan.confirmDelete': '从隔离区永久删除 {path}？此操作无法撤销。', // 63f4e55e
    'mscan.done': '完成。', // ed251864
    'mscan.actionFailed': '未更改该文件。', // 4ce415ec
    'mscan.schedule': '每周扫描所有网站（所有订阅，低优先级）', // 361480fa
    'mscan.scheduleHint': '仅供管理员使用。发现问题时，会通知客户、其代理商和管理员。', // b09b1b43
    'mscan.scheduleLast': '上次每周扫描：{when}', // 2c165abe
    'mscan.scheduleSaved': '已保存每周扫描设置。', // 968c0cde
    'mscan.scheduleFailed': '未保存每周扫描设置。', // 5a80a6d6
    'err.MALWARE_SCAN_ALREADY_QUEUED': '此网站的扫描已在等待或运行，因此未再加入队列。此页面会显示其进度。', // 13779ff0
    'err.MALWARE_DELETE_CONFIRMATION_REQUIRED': '删除需要指明该文件的明确确认。未删除任何内容。', // 14da4dec
    'err.MALWARE_FINDING_STATE': '该文件的状态不符合此操作的要求；请重新读取列表。未更改任何内容。', // 27b0e331
    'err.MALWARE_RESTORE_PATH_TAKEN': '现在已有其他文件使用此名称。请将其重命名或移走，然后重新将该文件放回原处。', // 667ebbb5
    'err.MALWARE_FILE_CHANGED': '该文件已更改或已不存在，因此未移动任何内容。请重新扫描该网站。', // 40aeb048
    'err.MALWARE_QUARANTINE_MISSING': '隔离区中的副本已不存在。未更改任何内容。', // c2d768f5
    'pnow.site_view.title': '部分网站程序尚未隐藏其他客户的进程和账户', // d7e61b7b
    'pnow.site_view.title_waits': 'CelikPanel 尚未检查这些网站程序是否隐藏其他客户的进程和账户', // 9f28a28c
    'pnow.site_view.title_start_failed': '一个网站程序在获得隐藏其他客户进程和账户的保护后未能重新运行', // 136f70fc
    'pnow.site_view.body_start_failed': 'CelikPanel 已将以下网站程序各重启一次，使其获得隐藏其他客户进程和账户的保护，而它们目前未在运行：{domain}。由谁处理：管理员。下一步：在服务器上，sudo systemctl status <unit> 和 sudo journalctl -u <unit> 会显示原因；解决原因后，请从该程序的页面重新写入它并在那里启动（网站自己的 PHP：打开其 PHP 设置，并点击其 PHP 版本旁的“应用”，这会将其重启）。该单元运行后，或被重新写入、停用或移除后，此行会在下次检查时（约一小时内）自动消失。', // 94abd01c
    'pnow.site_view.body_waits': '这些程序或其网站正在进行某项操作，或正在将某个网站纳入其限制，或面板正在更新，因此 CelikPanel 目前未更改它们：{domain}。无需任何人处理：CelikPanel 会在下次检查时（约一小时内）重试。', // 57052222
    'pnow.site_view.body_failed': 'CelikPanel 无法为以下网站程序或任务提供隐藏其他客户进程和账户的保护；它们均保持原样并继续运行：{domain}。CelikPanel 会在下次检查时（约一小时内）以及之后的每次检查时自动重试：无法读取或写入的单元文件、该账户经过筛选的文件、网站的任务（celikcron-<site>-*）以及 systemd 重新读取文件的问题，会在其原因（磁盘已满、只读文件系统）消除后解决，此行随后会消失。由谁处理：如果下次检查后此行仍在，由管理员处理；对于 CelikPanel 无法识别其形式的单元，始终由管理员处理，因为重试不会改变它。下一步：Agent 日志会显示是哪一个以及原因（sudo journalctl -u celikpanel-agent）；请解决该原因，或从该程序的页面重新写入它（网站自己的 PHP：点击其 PHP 版本旁的“应用”；网站的任务：重新保存任务）。', // cb7d4f3a
    'pnow.site_view.body_owner': '这些单元文件在服务器上被修改过（或没有 CelikPanel 的文件头），因此 CelikPanel 将其原样保留，未为其采用此版本的形式及其当前对网站隐藏的文件夹列表：{domain}。由谁处理：服务器所有者。下一步：在网站的页面上让 CelikPanel 重新写入该程序，或自行向该单元添加此版本的程序所含的两行（针对 /etc/celikpanel-passwd 下该网站账户文件的 BindReadOnlyPaths=，以及 CelikPanel 的 InaccessiblePaths= 行）。', // 72d746e1
    'pnow.site_view.body_older': '这些单元采用较早形式的网站沙箱编写，因此 CelikPanel 不会自动更改它们：{domain}。由谁处理：管理员。下一步：将其改为当前形式（AI 与自动化应用在“商店 → 目录管理”下使用“应用新沙箱”，Node.js 网站在“组件 → Node.js”下使用“将……个网站纳入沙箱”）。', // 0b661a40
    'pnow.site_view.body_unknown': '目前无法为以下网站程序提供隐藏其他客户进程和账户的保护：{domain}。详情见 Agent 日志（sudo journalctl -u celikpanel-agent）；CelikPanel 会在下次检查时（约一小时内）重新查看它们。', // cfc3547c
    'pnow.site_view.title_mount_table': '在此服务器上，其他网站的文件夹名称可能会在网站程序中显示', // 374d8a0a
    'pnow.site_view.action': '打开监控', // 19ef7c4d
    'stasks.viewPending': '此版本尚未重新创建此网站的任务，因此它们可能仍按较早版本创建的方式运行，没有此处所述的保护。目前无需任何人处理：CelikPanel 会在每次检查时（约一小时内）重试，保存任务也会重新创建它们；如果“当前问题”指出此网站的任务，由管理员按该行处理。', // 21a323de
    'stasks.view': '任务只能看到自己的进程，在客户账户中只能看到自己的账户，且看不到服务器的邮件、Web 或域名服务器的设置和日志；它无法列出或读取其他网站的文件夹。它有自己的 /tmp 和 /var/tmp，每次运行结束时会清空：需要保留到下次运行的内容，请放在该网站的文件夹中。如果服务器的 systemd 能够强制执行，任务无法监听任何端口，也无法为自己的传出连接绑定本地端口；需要持续运行或监听的程序应放在该网站的“程序”中。', // fbcf6e2a
    'domains.subdomain': '子域名', // 53bbc677
    'domains.subtitle': '管理此服务器上托管的域名', // eaccb19e
    'quota.unlimited': '磁盘空间不限', // b2460f7b
    'quota.diskOf': '磁盘已用 {used}，共 {total}', // fb347764
    'quota.domains': '域名 {n}/{max}', // a4a40cd5
    'quota.databases': '数据库 {n}/{max}', // fcd263ef
    'quota.mail': '邮件 {n}/{max}', // e3c69b05
    'quota.domainsFree': '域名 {n} · 不限', // 88333658
    'quota.databasesFree': '数据库 {n} · 不限', // 7b5be705
    'quota.mailFree': '邮件 {n} · 不限', // 6e82a0fc
    'quota.ownWorkspace': '您自己的网站', // 665198ac
    'quota.accountOf': '账户：{owner}', // c2ee695b
    'domains.add': '添加域名', // d86476ae
    'domains.add.title': '添加域名', // d86476ae
    'domains.add.subtitle': '向此服务器添加域名', // 1a144a07
    'domains.add.domainName': '域名', // 421b1e61
    'domains.add.domainHint': '输入不带 www 的域名', // 6c4bcb15
    'domains.add.purpose': '此域名的用途是什么？', // eeac15b3
    'domains.add.purpose.website': '网站', // b5a229ac
    'domains.add.purpose.website.desc': '托管在此服务器上的网站。之后可以在网站设置中启用 PHP 并选择其版本。', // 42222363
    'domains.add.purpose.forwarding': '转发', // 70a938ee
    'domains.add.purpose.forwarding.desc': '将访客转到另一个地址；此处不提供网站。', // b4f0d9e9
    'domains.add.purpose.dnsonly': '仅 DNS（无网站）', // 7b6cc94d
    'domains.add.purpose.dnsonly.desc': '此服务器上没有网站 — 只有域名及其 DNS 区域。之后可以添加托管。', // f2f26756
    'domains.add.needsWebServer': '需要 Web 服务器 — 请从“组件”安装 Nginx 或 Apache。', // 2d695f58
    'domains.add.ssl': '启用 SSL（Let’s Encrypt）', // e6476051
    'domains.add.sslHint': '创建网站后会立即申请免费证书（Let’s Encrypt），并自动续期。只有域名已指向此服务器时才能成功。如果尚未指向，网站仍会创建，您可以稍后在该域名的“安全”部分申请证书。', // 63019ac5
    'domains.add.dnsServed': 'DNS 区域将由此服务器（{server}）提供。', // 57a0a5ce
    'domains.add.needsDns': '如需添加域名，此服务器需要自己的 DNS 软件。请在“DNS 与关联服务器”中选择并启动 BIND 或 PowerDNS。', // f7469f91
    'domains.add.create': '创建域名', // f2b8c702
    'domains.add.creating': '正在创建…', // c79ed949
    'domains.add.created': '已创建域名 {name}。', // d8fd0df4
    'domains.add.createdDnsPending': '已创建域名 {name}，但 DNS 发布需要处理。正在打开其管理页面。', // 2f7e894d
    'domains.add.failed': '未能创建域名', // f57de652
    'domains.add.sslCreated': '已创建 {name}。', // 597b1bbd
    'domains.add.sslRequesting.title': '正在申请证书', // 5ab4a6af
    'domains.add.sslRequesting.wait': '正在向 Let’s Encrypt 申请 {name} 的证书…', // 7b16c5cc
    'domains.add.sslRequesting.body': '这最多可能需要一分钟。您无需任何操作：此窗口会显示结果。请保持其打开。证书只申请一次；等待期间不会重新发送任何内容。', // 91a48e51
    'domains.add.sslRequesting.button': '正在申请…', // 1db9285a
    'domains.add.sslOutcome.title': '网站已创建。请检查其证书', // 430af77d
    'domains.add.sslIssued': '{name} 的证书已签发并生效，http:// 地址现在会重定向到 https://（可以在该网站的 SSL/TLS 页面关闭）。证书会自动续期。', // afc873ea
    'domains.add.sslFailed': '已创建 {name}，但未签发其证书。该网站目前在没有 HTTPS 的情况下运行。', // 0ea75189
    'domains.add.sslFailedNext': '网站本身未作更改，也不会自动重新申请证书。解决原因后，请在该域名的“安全”部分重新申请证书；下方的按钮会打开该部分。', // 52c8da1e
    'domains.add.sslWaitingForOwner': '{name} 的证书已签发并保存，但该网站的配置文件由您自行管理，尚未使用该证书。在您作出选择之前，不会有任何更改。请打开 SSL/TLS 查看可以采取的操作。', // 7b2b4814
    'domains.add.sslActivationPending': '{name} 的证书已签发，但 Web 服务器尚无法开始使用它。没有丢失任何内容，也不会自动重试。请打开 SSL/TLS 并点击“重试激活”。', // 2fa98532
    'domains.add.sslDependentsPending': '{name} 的证书已在网站上生效，但让邮件服务器使用它的更新未完成。不会自动重试。请打开 SSL/TLS 并点击“重试激活”。', // fb818f5e
    'domains.add.sslUnknown': '已创建网站 {name}。未收到其证书申请的答复，因此尚不清楚是否已签发证书。未再次发送该申请。请打开 SSL/TLS 查看当前状态，只有在未显示证书时才在那里申请证书。', // 63d8f971
    'domains.add.sslNotRequested': '未申请 {name} 的证书，因为其 DNS 设置尚未完成。该名称指向此服务器后，请在该域名的“安全”部分申请证书。', // 894ae0cd
    'domains.add.sslDone': '完成', // 11a6767d
    'domains.add.sslOpen': '打开“安全”', // 55ab2b27
    'domains.add.webServerRefused.removed': '未创建 {domain}：Web 服务器（nginx）拒绝了 CelikPanel 为其生成的配置。已为该网站创建的内容已重新移除，且移除已得到确认：其 Web 服务器配置、系统账户、文件，以及 PHP 网站的 PHP 池。nginx 已用之前的配置重新加载。请在服务器上运行 {command}。如果它报告错误，说明被拒绝的是服务器自己的 nginx 配置中的某个文件；请先更正该文件。如果通过，说明拒绝来自 CelikPanel 生成的配置，nginx 输出的那一行会指出它（管理员可在下方看到）。然后请重新创建该网站；不会自动重试。', // 3300012e
    'domains.add.webServerRefused.unconfirmed': '未创建 {domain}：Web 服务器（nginx）拒绝了 CelikPanel 为其生成的配置。nginx 已用之前的配置重新加载。无法确认已为该网站创建的内容是否已移除，因此服务器上可能仍有部分残留：请打开“域名”，如果其中列有 {domain}，请将其删除，这会移除其各部分。请在服务器上运行 {command}。如果它报告错误，说明被拒绝的是服务器自己的 nginx 配置中的某个文件；请先更正该文件。如果通过，说明拒绝来自 CelikPanel 生成的配置，nginx 输出的那一行会指出它（管理员可在下方看到）。然后请重新创建该网站；不会自动重试。', // 0f1cad2c
    'domains.search': '搜索域名…', // 61a7bcc7
    'domains.col.name': '域名', // 421b1e61
    'domains.col.php': '类型', // baaddf70
    'domains.col.disk': '磁盘用量', // 4fe60c10
    'domains.col.traffic': '流量', // 4876efb7
    'domains.col.added': '添加时间', // 6b02e0d3
    'domains.sort': '排序方式', // c9129025
    'domains.perMonth': '{size}/月', // 0f4d42c7
    'domains.col.status': '状态', // 920e413c
    'domains.infrastructure.badge': '此服务器自己的名称 · 仅 DNS', // 8c30c327
    'domains.infrastructure.status': '仅 DNS 记录', // 30e32944
    'domains.infrastructure.manage': '管理 DNS 记录', // 9ea80a9c
    'domains.infrastructure.siteBadge': '此服务器自己的名称', // 40c9a254
    'domains.infrastructure.checking': '正在检查此服务器自己名称的 DNS 区域…', // 18e14cf9
    'domains.infrastructure.unknown': '无法检查此服务器自己名称的 DNS 区域。未更改任何内容；点击“重试”会重新读取。', // 2b045132
    'domains.infrastructure.title': '此服务器自己的名称：{zone}', // 9afd82df
    'domains.infrastructure.subtitle': '面板自己名称的 DNS 记录', // 22a79304
    'domains.infrastructure.what': '服务器设置为各服务器自己的名称创建了此区域：面板地址、邮件主机和域名服务器。它由此服务器提供，并通过区域传送复制到辅助服务器，无论任一端是否有 CelikPanel。在您于“域名”中为此名称添加网站之前，它没有网站、邮箱或文件。', // 01a8a5ae
    'domains.infrastructure.managed': '标有“由服务器设置管理”的记录由设置维护，无法在此处更改或移除。如需更改，请扩展服务器设置：应用任何内容之前，核对页面会显示该更改。', // 68e97745
    'domains.infrastructure.yours': '其他所有记录都归您管理：可以像其他域名一样添加、更改或移除。设置绝不会覆盖您更改过的记录；它会在下次核对时报告差异。', // c7d7f2a3
    'domains.infrastructure.peer': '标有“由另一台服务器通过 DNS 连接请求”的记录是由您的第二台服务器请求的。您可以更改或移除它们；另一台服务器绝不会覆盖您的更改，而是会报告它。', // 6d6c5444
    'domains.infrastructure.openSetup': '打开服务器设置', // e12c8aa4
    'domains.infrastructure.back': '返回“域名”', // d1dc32ad
    'domains.infrastructure.site': '现在也有网站使用此名称。其 DNS 记录属于同一区域，也会显示在该网站的页面上；移除该网站会保留此区域。', // 300852f5
    'domains.infrastructure.openSite': '打开该网站', // 6c9f012e
    'domains.infrastructure.missing': '{zone} 未登记为此服务器自己的名称。它可能已被移除，或地址输入有误。', // b20097b1
    'domains.empty': '尚无域名', // 96cd1f06
    'domains.emptyHint': '请先添加您的第一个域名', // 8579cf94
    'domains.action.visit': '打开网站', // e926f9e5
    'domains.action.manage': '管理', // 5a234448
    'domains.action.delete': '删除…', // 9ce78fe3
    'domains.infrastructure.noWebsite': '此名称尚无网站。', // 0ef540ef
    'domains.infrastructure.hostWebsite': '托管网站', // c211ffb0
    'domains.infrastructure.hostWebsiteHelp': '为 {zone} 添加网站。其 DNS 记录保持不变；已指向其他位置的名称会在网站创建后列出。', // 112d7cc2
    'domains.kept.dismiss': '隐藏此说明', // 44a2f55b
    'domains.forMail': '邮箱属于域名。如需查看、添加或更改邮箱，请打开下面的域名，然后打开其“邮件”部分。', // 408fd411
    'domains.confirmBulkDelete': '这{n}个域名将被删除，各自的处理方式如下所述。此操作无法撤销。\n\n{names}', // 78e56e84
    'domains.deleteTitle': '删除 {name}？', // a4b982a9
    'domains.bulkDeleteTitle': '删除{n}个域名？', // d693a267
    'domains.deleteWhat': '此操作无法撤销。', // b545dd16
    'domains.step.databases': '按您的选择处理数据库', // d4f50454
    'domains.status.beingDeleted': '正在删除', // ecfcab9e
    'domains.beingDeletedLine': '正在删除 {name}。无需任何操作；此页面会自动更新。', // bfab7697
    'domains.deletingTitle': '正在删除 {name}', // b8e18867
    'domains.bulkDeletingTitle': '正在删除{n}个域名', // f56d2079
    'domains.bulkUnfinished': '其中{n}项删除尚未完成。列表会说明每一项是自动继续，还是需要您操作。', // 147d96d8
    'domains.step.request': '此服务器正在删除 {name}：邮件设置、网站、数据库（按您的选择）、DNS 记录和证书', // 5764c237
    'domains.step.certificates': '正在移除证书', // 6d686ce2
    'domains.step.site': '正在移除网站及其计划任务和日志', // fa4fa02a
    'domains.step.mail': '正在移除邮件设置', // 73d8d386
    'domains.step.dns': '正在从 DNS 中移除 {name}', // 6351eb82
    'domains.step.finish': '正在完成删除', // 545d6653
    'domains.step.note.confirming': '主 DNS 服务器正在与辅助 DNS 服务器确认移除。', // bf9758a6
    'domains.step.note.catchingUp': '正在等待辅助 DNS 服务器同步；CelikPanel 会自动重新查询。', // aee50643
    'domains.step.note.mainUnreachable': '主 DNS 服务器尚未答复；此服务器会自动重新查询。', // 138a1c2d
    'domains.step.note.verifying': '已从此服务器的 DNS 中移除；辅助 DNS 服务器尚未确认。CelikPanel 会自动重新检查。', // 5431d46e
    'domains.step.done.mail': '已移除邮件设置', // 64500073
    'domains.step.done.site': '已移除网站、计划任务和日志', // e19c1c4b
    'domains.step.done.dns': '已从 DNS 中移除 {name}', // 1d06b3ac
    'domains.step.done.certificates': '已移除证书', // d1c17190
    'domains.step.done.finish': '删除已完成', // 452f6e74
    'domains.step.rechecksAlone': '无需任何人处理；CelikPanel 会自动重新检查', // 606a3c94
    'domains.step.continuesAlone': '您可以关闭此窗口：删除会自动继续，列表中会显示其正在删除。', // f996b40a
    'domains.step.unread': '已有一分钟无法读取 {name} 的删除状态。未重新发送任何内容。请关闭此窗口；列表会自动重新读取该状态。', // 5469da17
    'domains.step.stopped': '{name} 已没有正在进行的删除，但该域名仍在此服务器上。请查看列表；如果需要移除，请重新删除。', // 3423c5fd
    'domains.deletionReason.deletion_already_running': '此域名已在删除中。无需任何人处理：删除会自动继续，此页面也会自动更新。', // 2a409e9c
    'domains.attention.dnsTitle': '已创建 {name}，但其 DNS 记录尚未发布', // 3949a4f0
    'domains.attention.dnsWhy': '该网站已存在。其 DNS 记录无法发布到 DNS 服务器，因此该名称可能尚无法访问此服务器。', // e233d680
    'domains.attention.dnsWho': '您（管理员）。', // f2edd291
    'domains.attention.dnsNext': '请查看下方。如果区域尚未设置，请点击按钮进行设置。如果显示了 DNS 服务器问题，请先用其旁边的按钮解决。', // 04ab4f9e
    'domains.attention.dnsThen': '记录发布后会显示在下方，且该名称会指向该网站。您无需重新加载页面。', // 823c2f69
    'domains.deleted': '已删除域名 {name}', // 1801c7b3
    'domains.deletedDKIMKept': '已删除域名 {name}。其 DKIM 密钥 {path} 已保留，因为它不是由 CelikPanel 创建的（手动放置，或由较早版本创建）。如果不再需要，请在服务器上删除该文件。', // 560c8d53
    'domains.deletedDKIMLines': '已删除域名 {name}。OpenDKIM 表（/var/lib/celikpanel-dkim/tables）中提及它且并非由 CelikPanel 写入的行已保留；如果不再需要，请手动移除。', // d38990c9
    'domains.deletedDKIMFailed': '已删除域名 {name}，但无法移除其 DKIM 密钥，因此 OpenDKIM 可能仍会为其签名。由服务器所有者在服务器上删除 /var/lib/celikpanel-dkim/keys/{name}；签名表会在下次 DKIM 更改时随之更新。', // 02f34267
    'domains.deletionPending': '删除仍在等待，但无法核实其原因。请重新检查状态。如果仍不清楚，请在重试之前让服务器管理员查看已保存的操作。', // c29954b7
    'domains.deletionDNSRemoved': '此域名已从 DNS 中移除并已核实（如果此服务器有辅助 DNS 服务器，也包括在其上的移除）。此服务器会在一分钟内自动完成其余的删除；无需任何人处理。如果此消息持续超过十分钟，请使用“重试此删除”。', // d353807e
    'domains.deletionRunning': '此删除正在进行，并会自动检查。无需任何人处理：请一分钟后重新查看。只有自动检查结束而未得到确认时，此页面才会说明由谁处理。', // 66fdaba9
    'domains.deletionReason.remote_dns_removal_confirming': '正在删除此域名：主 DNS 服务器正在与辅助 DNS 服务器确认移除。无需任何操作；此页面会自动更新。', // cf8e20f9
    'domains.deletionReason.remote_dns_main_unreachable': '此服务器未能从主 DNS 服务器得到关于此移除的答复。目前无需任何人处理：此服务器会自动重新查询（至少每5分钟一次），然后完成删除。如果持续超过一小时，由主 DNS 服务器的所有者检查其面板是否正在运行，以及能否从此服务器访问。', // 79f1b4e8
    'domains.deletionReason.remote_dns_removal_refused': '主 DNS 服务器拒绝移除此域名：它给予此服务器的许可已被撤回，或该域名在那里处于不同的状态。该域名保留在此服务器上，其他内容均未改变。由服务器管理员打开“服务器 → DNS 与关联服务器”，检查与主 DNS 服务器的连接，然后重新删除该域名。', // 082d9622
    'domains.deletionReason.remote_dns_removed_finishing': '主 DNS 服务器已确认此域名已从 DNS 中移除。此服务器会自动完成其余的删除；无需任何人处理。如果此消息持续超过十分钟，请重新删除该域名以完成操作。', // 2e79ef0c
    'domains.deletionReason.deletion_incomplete': '此删除在完成之前已停止，例如因为期间面板重启，或服务器正忙于另一项更改。没有丢失任何内容，也不会再自动进行任何操作。请对此域名使用“重试此删除”以完成操作；已完成的步骤会跳过。', // dccc7917
    'domains.deletionReason.deletion_state_changing': '此删除正在处理中，因此读取期间其保存的状态发生了变化。无需任何人处理；此页面会自动重新检查。', // ccdd7d38
    'domains.deletionReason.dns_removal_waiting': '此域名从 DNS 中的移除已保存，正在等待较早的 DNS 更改完成（DNS 更改逐项发布）。无需任何人处理：CelikPanel 会自动发布该移除，然后完成删除。此页面会自动更新。', // 4acf15e2
    'domains.deletionReason.dns_removal_failed': '未能从 DNS 中移除此域名，因此删除在此步骤停止。其网站和邮件设置此前已移除；不会再自动进行任何操作。由服务器管理员检查“服务器 → DNS 与关联服务器”，然后使用“重试此删除”。', // 529278eb
    'domains.deletionReason.deletion_finish_failed': '此域名已从 DNS 中移除，但删除的最后一步连续三次失败，因此仍在列表中；其任何内容都已不再提供。CelikPanel 现在仅每6小时重试一次。由服务器管理员解决错误中显示的原因，然后使用“重试此删除”；重试会重新开始计算尝试次数。', // 3e285047
    'domains.deletionReason.deletion_marker_inconsistent': '此域名已保存的删除与域名自身已保存的状态不一致，因此 CelikPanel 不会自动继续删除。此次检查未移除任何内容，该域名的服务继续运行。由服务器管理员在重新删除之前，提供此域名并联系 CelikPanel 技术支持。', // f75f9c81
    'domains.deletionWaiting': '{name} 的删除正在等待', // 95060902
    'domains.retryDeletion': '重试此删除', // aa28da0b
    'domains.checkDeletionStatus': '检查删除状态', // 0d083507
    'domains.peerInspectorDetail.inspector_policy': '辅助服务器的检查程序报告，其所有者策略缺失或与此请求不符；由辅助服务器的所有者用 dns-peer-enroll secondary-status 检查。', // 05d4d36f
    'domains.peerInspectorDetail.named_unavailable': '辅助服务器的检查程序报告，named 未在其标准服务和配置下运行，或无法读取其配置。', // 2c0012ba
    'domains.peerInspectorDetail.listeners_unverified': '辅助 DNS 服务器的检查工具无法确认 named 的监听端口。这通常是因为检查工具较旧：辅助 DNS 服务器更新时，CelikPanel 会放入当前的工具，并自动重新检查此删除。无需任何人处理。只有在检查工具被手动更改过时，辅助 DNS 服务器的 DNS 页面才会显示需要运行的唯一一条命令。', // 8141c1bf
    'domains.peerInspectorDetail.catalog_unverified': '辅助服务器的检查程序报告，named 未将主服务器的目录区域作为已订阅的辅助区域保存。', // 08b53bf9
    'domains.peerInspectorDetail.catalog_transfer_failed': '辅助服务器的检查程序报告，目录区域的本地传送未完成。', // 069a4db2
    'domains.peerInspectorDetail.catalog_malformed': '辅助服务器的检查程序报告，传送的目录区域内容与预期不符。', // 3e05a52a
    'domains.peerInspectorDetail.observation_expired': '辅助服务器的检查程序报告，请求在检查完成之前已过期；请检查两台服务器的时钟是否正确。', // 21c1b453
    'domains.peerInspectorDetail.config_unreviewed': '辅助服务器的检查程序报告，PowerDNS 运行时使用的并非其可识别的配置（面板自己的配置，或文档中说明的无面板配置）。', // ed34f8aa
    'domains.peerOwnerEditDetail.operation_attempt': '不同之处：检查期间，此服务器上关于哪次尝试正在执行此删除的记录发生了变化。', // 4a925bd5
    'domains.peerOwnerEditDetail.engine_state': '不同之处：检查期间，此服务器保存的 DNS 引擎状态发生了变化。', // 2ff965e9
    'domains.peerOwnerEditDetail.active_engine': '不同之处：检查期间，此服务器上运行的 DNS 服务发生了变化；只允许面板的 DNS 服务器运行。', // 10862f08
    'domains.peerOwnerEditDetail.native_binding': '不同之处：检查期间，此服务器上的 DNS 服务器进程、其数据库或其配置文件发生了变化（例如服务被重启，或其配置被编辑）。', // 5a786144
    'domains.peerOwnerEditDetail.deletion_receipt': '不同之处：此服务器上保存的此删除的记录与已接受的更改不再一致。', // 725ba5dd
    'domains.peerOwnerEditDetail.producer_catalog': '不同之处：此服务器的目录区域发生了 DNS 服务器自身不会造成的变化（其成员区域、它们的序列号或目录的标识）。', // 256bcd2b
    'domains.peerOwnerEditDetail.catalog_probe': '不同之处：在辅助服务器检查之后，此服务器或辅助服务器提供的目录区域与此服务器保存的目录不再一致。', // 246f8f59
    'domains.peerOwnerEditDetail.authority': '不同之处：在辅助服务器检查之后，目录区域对应的是另一对服务器或另一个目录。', // a52028a1
    'domains.peerOwnerEditDetail.transfer_observed': '不同之处：在辅助服务器检查之后，辅助服务器未拒绝已删除区域的传送，或该检查未完成。', // 730eebae
    'domains.peerOwnerEditDetail.zone_answered': '不同之处：在辅助服务器检查之后，辅助服务器对已删除区域的答复不再是之前的直接拒绝，或查询未完成。', // 9004cfc8
    'domain.openSite': '打开网站', // e926f9e5
    'apps.install': '安装', // 569ca49f
    'apps.installing': '正在安装…', // 530bcc35
    'apps.installed': '{name} 已安装。', // 1b88c332
    'apps.installFailed': '无法安装该应用。', // 9692822c
    'apps.confirmInstall': '将 {name} 安装到此网站？这会在服务器上下载并配置它。', // c2419da4
    'apps.empty': '没有可用的应用', // a081b750
    'apps.finishSetup': '即将完成 — 请完成该应用自己的设置向导。', // 2caae6bc
    'domain.sub.ssl': 'SSL/TLS', // 0fb512e0
    'domain.info.php': 'PHP 版本', // b6637025
    'domain.info.type': '类型', // baaddf70
    'domain.info.ssl': 'SSL', // 07f9736e
    'domain.info.sslUnknown': '无法检查', // 9ca2ca48
    'domain.info.sslIssue': '已配置 — 需要处理', // a6cdfc06
    'domain.info.disk': '磁盘用量', // 4fe60c10
    'domain.info.traffic': '流量', // 4876efb7
    'domain.info.trafficMonth': '本月 {bytes}', // 9d3472ac
    'domain.info.trafficUnknown': '目前未统计：该网站的流量日志未在服务器上就位。请查看“我的套餐”。', // 1f433330
    'domain.info.on': '已启用', // 13001175
    'domain.info.off': '已停用', // ca7981b4
    'domain.overview.hint': '选择一个部分来管理此域名。', // f16abcb7
    'domain.overview.siteRuns': '此处运行 {kind}', // 59a4756b
    'domain.overview.ssl.title': 'SSL/TLS 证书', // 9ab3e85d
    'domain.overview.ssl.checking': '正在检查状态', // a4a534f1
    'domain.overview.ssl.loading': '正在加载当前证书状态。', // 20ea9bf6
    'domain.overview.ssl.none': 'HTTPS 已关闭。请获取免费证书或上传您自己的证书。', // 12f4e36f
    'domain.overview.ssl.certificate': '由 {issuer} 签发；到期日期 {date}（{days}）。', // 72656625
    'domain.overview.ssl.certificateExpired': '由 {issuer} 签发；已于 {date} 过期，距今{n}天。', // d681d135
    'domain.overview.ssl.activationPending': '证书已登记，但 Web 服务器尚未激活它。请打开“安全”部分并重试激活。', // 58f70726
    'domain.overview.ssl.dependentsPending': 'HTTPS 已生效，但仍需重试邮件 TLS 的同步。', // 3a3357e3
    'domain.overview.ssl.trustUnknown': '证书已安装，但无法验证其信任链。HTTPS 未标记为正常。', // cda5b579
    'domain.overview.ssl.notUsable': '对于受管理的每个主机名，已安装的证书尚未全部受信任、生效且完整。', // 90198721
    'domain.overview.ssl.unavailable': '状态不可用', // 7eb5af92
    'domain.overview.ssl.unavailableHint': '无法从服务器读取证书状态。这并不表示没有证书。未更改任何内容。请重试。', // 848845d1
    'domain.overview.ssl.open': '打开“安全”', // 55ab2b27
    'general.docRoot': '网站根目录（document root）', // 3733369c
    'general.docRootHint': '由面板管理、固定对应此网站标识的目录', // 30b5ac9e
    'general.docRootSiteHint': 'Web 服务器从此文件夹提供文件，此处显示的是您的 FTP、SFTP 和 SSH 登录所看到的路径。它属于此网站，不会改变。', // 4c76106e
    'general.webServer': 'Web 服务器', // 1643cf19
    'general.webServerHintSingle': '支持的托管适配器是 Nginx', // 4fc32bc8
    'general.webServerUnsupported': '不支持已保存的适配器 {name}。保存会将此网站迁移到 Nginx。', // 9b921441
    'general.redirects': '重定向', // 4340f285
    'general.redirectWww': '重定向到 www', // 7c34e182
    'general.redirectWwwUnavailable': '此托管名称没有受管理的 www 主机名。', // eee7ec4a
    'general.forceHttpsManaged': '强制 HTTPS 在“安全 › 证书（HTTPS）”中设置，以使证书和 HSTS 保持一致。', // 1c5798d5
    'general.saved': '已保存设置', // 74a7f53b
    'general.saveFailed': '无法保存设置', // ac289060
    'general.aliases': '域名别名', // 9a6b662f
    'general.aliasesHint': '指向此网站的其他域名', // 9fd0f452
    'general.aliasPlaceholder': 'alias.example.com', // bf380fee
    'general.add': '添加', // 9fd728c6
    'general.aliasAdded': '已添加别名 {name}', // 8171001c
    'general.aliasDeleted': '已删除别名 {name}', // 8d46d157
    'general.aliasDNS.pending': '{name} 已保存到此服务器的 DNS 中，但其发布尚未完成；会每小时自动重试一次，无需任何操作。该网站已可通过它响应。', // e3f346b8
    'general.aliasDNS.kept': '{name} 在此服务器的 DNS 中已有其他地址，已将其原样保留：如果该别名需要访问此网站，请在 DNS 记录中将其指向此服务器。', // 0ee5107d
    'general.aliasDNS.failed': '无法在此服务器上添加 {name} 的 DNS 记录。请在 DNS 记录中为其添加地址记录。', // 924552d2
    'general.confirmDeleteAlias': '删除别名 {name}？', // 231e3537
    'general.aliasReissueAddConfirm': '添加 {name} 需要重新签发包含此主机名的当前 ACME 证书。是否继续？', // b15fd2d5
    'general.aliasReissueDeleteConfirm': '移除 {name} 需要重新签发不包含此主机名的当前 ACME 证书。是否继续？', // f5bae3ab
    'general.noAliases': '尚无别名', // a985d7c2
    'php.version': 'PHP 版本', // b6637025
    'php.apply': '应用', // 31e392d1
    'php.applying': '正在应用…', // 3329a9bb
    'php.reloadWarning': '更改版本会重新加载 PHP-FPM，可能会造成短暂中断。', // 1545e311
    'php.changeConfirm': '将 PHP 版本从 {from} 更改为 {to}？', // 095fb55d
    'php.changed': 'PHP 版本已更改为 {version}', // f99351cc
    'php.changeFailed': '无法更改 PHP 版本', // cfc92d57
    'php.pool': 'FPM 池', // 910d8aea
    'php.poolName': '总配额', // f1302427
    'php.applyFirst': '请先应用版本更改', // a0cfb4db
    'php.applyFirstHint': '应用新版本后会显示池配置。', // fb7d03bd
    'php.pmMode': '进程管理方式', // 913f7d42
    'php.maxChildren': '最大子进程数', // 7405142a
    'php.startServers': '启动时的进程数', // b2518d20
    'php.minSpare': '最小空闲进程数', // c8eb7a4d
    'php.maxSpare': '最大空闲进程数', // 307f1a8f
    'php.user': '用户', // b512d97e
    'php.group': '组', // 34ca0e76
    'php.poolSaved': '已保存池配置', // 4f6742cc
    'php.poolFailed': '无法保存池配置', // 6dc6dca1
    'php.poolInvalid': '每个数值都必须是整数（至少1个进程），且必须填写用户和组。', // 7b035dba
    'php.poolUnavailable': '池配置不可用。', // 36a7b814
    'php.tab.extensions': '扩展', // fe3436af
    'php.tab.config': '配置', // b332c349
    'php.installedExtensions': '已安装的扩展', // e0e1e9ef
    'php.emptyExtensions': '未找到扩展', // b2c9be34
    'php.toggleFailed': '无法切换该扩展。', // a6b9fb94
    'php.ext.applying': '正在应用 PHP {version} 的扩展更改', // 22b08afa
    'php.ext.turnOn': '正在启用 {name}', // 1fd07239
    'php.ext.turnOff': '正在停用 {name}', // 63aaa3f9
    'php.ext.reading': '正在重新读取 PHP {version} 的扩展', // f9ff938b
    'php.ext.done': '扩展现在已符合您的设置。', // 97507cfc
    'php.ext.failed': '服务器拒绝更改 {name}；原因显示在其步骤下方。其后的更改均未发送。', // aacb6969
    'php.ext.unknown': '未收到关于 {name} 的答复，因此尚不清楚它是否已更改。其后的更改均未发送，也没有任何内容发送两次。', // 5e30664d
    'php.ext.doneBefore': '已更改：{names}。', // c9d1107e
    'php.ext.next': '未完成的更改在页面上仍有标记：请解决原因，然后再次点击“保存”，或“放弃更改”。', // a168e306
    'files.up': '转到上一级', // 6fb74fea
    'files.backToRoot': '返回 Web 文件夹', // b58e7cc0
    'files.rootNote': 'public_html 是该网站的公开文件夹。该网站的其他文件夹（例如程序的 app 文件夹）可通过 SFTP 访问。', // 09995c35
    'files.uploadLimit': '“上传”按钮一次接受一个文件，最大 10 MB。更大的文件、大量文件以及需要解压的归档请通过 SFTP 上传（文件 → FTP、SFTP 和 SSH）。', // 6872044e
    'files.notFound': '此路径在该网站的 Web 文件夹中不存在；它可能已被重命名、移动或删除。文件管理器的顶层（/）是该网站的 Web 文件夹：请返回该文件夹或上级文件夹，然后从列表中重新打开该项。', // 192ca128
    'files.rootMissing': '该网站的 Web 文件夹在服务器上不存在，因此没有可显示或更改的内容。由服务器所有者还原该文件夹（例如从备份）或重新创建它；该文件夹存在后，文件管理器会立即恢复使用。', // de7cdc82
    'files.requestInvalid': '文件管理器无法使用此请求：名称为空、超过255个字符或含有控制字符。未更改任何内容。请检查名称并重试；如果一直失败，请重新加载页面。', // e1311975
    'files.nameTaken': '此文件夹中已有同名的项。请选择其他名称，或先重命名或删除现有的项，然后重试。', // d15edd40
    'files.newFolder': '新建文件夹', // cf28f49e
    'files.newFile': '新建文件', // 44dedd0f
    'files.upload': '上传', // 865e89de
    'files.refresh': '刷新', // 0e916101
    'files.empty': '此文件夹为空', // 3043f9fa
    'files.checking': '正在读取此文件夹…', // 14d5049e
    'files.unknown': '无法从服务器读取此文件夹，因此未显示其内容。这并不表示该文件夹为空。未更改任何内容。请重试。', // 5c1f56ee
    'files.contentUnknown': '无法从服务器读取此文件的内容，因此未打开它进行编辑。未更改任何内容。请重试。', // c9c798ca
    'files.uploadUnreadable': '浏览器无法从此设备读取 {name}，因此未上传任何内容。请重新选择该文件。', // 8aad1540
    'files.col.name': '名称', // dcd1d522
    'files.col.size': '大小', // 1af85190
    'files.col.perms': '操作许可', // abccc78c
    'files.col.modified': '修改时间', // e8ce5dca
    'files.edit': '编辑', // 464c4ffd
    'files.download': '下载', // d6eafe82
    'files.delete': '删除', // e2d0a549
    'files.deleteConfirm': '删除 {name}？', // a4b982a9
    'files.tooLarge': '文件过大，无法编辑（最大 1 MB）。', // 6b9114ae
    'files.binary': '无法编辑二进制文件。', // 7045b407
    'files.saved': '文件已保存。', // a94305ab
    'files.created': '已创建。', // bebe9f75
    'files.deleted': '已删除。', // 297db64a
    'files.uploaded': '文件已上传。', // fc06c847
    'files.uploadTooLarge': '此文件超过“上传”按钮可接受的大小（10 MB），因此未上传。请通过 SFTP 上传（文件 → FTP、SFTP 和 SSH）。', // 4b6bb9e9
    'files.checkFailed': '无法从服务器读取该文件，因此未保存任何内容。您的更改仍在此处。请重试。', // 768c7805
    'files.notSaved': '文件未保存；它保持原样。您的更改仍在此处，可以重新保存。', // 19d56267
    'files.serverChanged': '您打开 {name} 之后，它在服务器上被更改，因此未保存任何内容。请打开服务器上的版本（您的更改会被放弃），或用您的版本将其覆盖。', // 614340c6
    'files.takeServer': '打开服务器上的版本', // f4bbc54c
    'files.overwrite': '用我的版本覆盖', // 06ca7ae2
    'files.overwriteLost': '在服务器上对 {name} 所做的更改', // 9ec848ba
    'files.yourChanges': '对 {name} 所做的未保存更改', // 199d0249
    'files.closeKept': '服务器上的文件保持不变。', // f8c775d5
    'files.chooseFirst': '在您选择如何处理服务器上的更改之前，无法保存。', // b45c0cc2
    'files.cancel': '取消', // 19766ed6
    'files.create': '创建', // 4759498a
    'files.createFolderTitle': '新建文件夹', // f747344c
    'files.createFileTitle': '新建文件', // 6e70b954
    'conn.title': '连接此域名', // 4bb6f9b2
    'conn.recheck': '重新检查', // fb7099ad
    'conn.copy': '复制', // e21f935f
    'conn.copied': '已复制', // 8d525e5f
    'conn.none': '尚无', // 1e17fa46
    'conn.liveNs': '当前的域名服务器', // da74ac19
    'conn.liveIp': '目前解析到', // 590741c7
    'conn.nameserverN': '域名服务器{n}', // d8a8141b
    'conn.intro': '此域名尚未指向此服务器，因此此处托管的任何内容都无法通过它响应。请从下面两条路线中选择一条，并在您购买该域名的公司处输入这些值。', // fc61da90
    'conn.nsBroken.title': '共享域名服务器的设置尚未就绪', // 4d48e4c1
    'conn.nsBroken.desc': '单机模式需要两个名称都指向此机器；配对模式需要一个名称指向此处，另一个指向已配置的关联服务器。请先在“服务器 → DNS 与关联服务器”中完成共享名称和运行模式的设置，再委派域名 — 在此之前，请使用下面的路线 B。', // 47b777ba
    'conn.routeA.title': '路线 A — 将 DNS 交给这些域名服务器（推荐）', // 26634f7c
    'conn.routeA.desc': '由面板的权威 DNS 负责此域名：邮件记录、安全记录和证书随后会自动为您管理。DNS 更改可能需要几个小时才能传播。', // a60a0b4b
    'conn.routeA.step1': '1. 登记以下自建域名服务器（也称为 glue 记录）：', // 4a97ba09
    'conn.routeA.sharedNs': '这些名称不属于此客户域名。请确保所属域名区域中的 A/AAAA 记录及其在注册商处的自建域名服务器/glue 对应关系均已就绪；然后只在“更改域名服务器”处输入这两个名称 — 请勿在客户域名下创建自建域名服务器。', // 7bff6c6d
    'conn.routeA.step2': '2. 然后将该域名设置为使用这些域名服务器：', // 8dfd1d28
    'conn.routeB.title': '路线 B — DNS 保留在原处，只指向地址', // 79f5a952
    'conn.routeB.desc': '请不要改动域名服务器，并在您当前的 DNS 服务商处添加以下记录。网站及其证书可以正常使用；邮件记录和 DNS 自动管理仍由您的服务商负责。', // c5a6e294
    'conn.status.delegated': '已连接 — DNS 由此服务器提供', // 656cafbd
    'conn.status.delegated_mismatch': '域名服务器指向此处，但地址尚不一致', // 20eb1a9e
    'conn.status.a_record': '已连接 — 地址指向此服务器', // ea858a49
    'conn.status.elsewhere': '指向其他位置', // 56667516
    'conn.status.unresolved': '尚未解析', // ca6656f1
    'conn.status.unknown': '无法检查公共 DNS', // 2962d8eb
    'conn.status.propagating': 'DNS 更新正在传播', // 83810766
    'conn.propagation.title': '公共 DNS 缓存的结果尚不一致', // a6f92c12
    'conn.propagation.desc': '注册商处的更改正在互联网上生效，但部分解析器仍保留之前的答复。请勿再次更改记录；下面各行显示目前的实时差异。', // fc2f78e9
    'conn.propagation.auto': '在您的服务商处所做的 DNS 更改可能需要几分钟到几小时才能传播。此页面每半分钟自动重新检查一次，您无需任何操作。点击“重新检查”会立即检查。', // 32f93deb
    'conn.propagation.lastChecked': '上次检查时间：{time}。', // d7299b53
    'conn.propagation.autoStopped': '截至 {time} 的上次检查，更改仍在传播。此页面在30分钟后已停止自动检查。这不是故障：DNS 更改可能需要几个小时才能传播。请使用“重新检查”，或稍后再回来查看。', // 8c54bb55
    'conn.okDelegated': '此域名已完全连接到所配置的域名服务器，因此记录、邮件身份验证和证书在此处管理。', // 463aad7d
    'conn.okARecord': '此域名指向此服务器。DNS 仍由您的服务商管理；启用邮件时，请在那里添加所需的邮件和身份验证记录。', // caaa89ef
    'conn.sslReady': '可以为此域名签发证书。请打开其“安全”部分进行申请。', // c2e07d20
    'conn.sslPropagating': '通过已更新的解析器，此域名已能访问此服务器。请打开“安全”部分并申请一次证书；如果证书颁发机构仍在使用旧缓存，请等待一段时间再重试。', // ec4d0603
    'conn.sslBlocked': '尚无法签发证书：Let\'s Encrypt 必须能通过此域名访问此服务器，而它目前未解析到此处。请完成上述步骤，等待 DNS 传播，然后重新检查。', // 7a05c4bd
    'backup.auto.title': '自动备份', // cb8603c8
    'backup.auto.on': '已启用', // 13001175
    'backup.auto.desc': '按计划备份此域名，并保留指定数量的副本。', // 903d83a5
    'backup.auto.frequency': '频率', // 7710cdf1
    'backup.auto.daily': '每天', // b36c2611
    'backup.auto.weekly': '每周', // 29751324
    'backup.auto.type': '备份内容', // 6b4fc314
    'backup.auto.retention': '保留的副本数', // e0ec11eb
    'backup.auto.switch': '自动备份此网站', // ac8b623d
    'backup.auto.saved': '已安排自动备份。', // 14b2ba23
    'backup.auto.off': '已停用自动备份。', // 9e883896
    'backup.auto.lastRun': '上次运行：{time}', // 7e9b06b6
    'backup.auto.running': '计划备份正在运行。', // 59215feb
    'backup.auto.failed': '上次计划备份在 {time} 失败。请查看服务器日志并重试。', // a21e195f
    'backup.auto.timedOut': '上次计划备份在 {time} 超时。重试之前，请检查 Agent 和备份大小。', // 6d41f3a9
    'backup.auto.fullHint': '每次运行都包括网站文件以及目前关联到此域名的全部{count}个数据库。', // 69298353
    'backup.auto.unknown': '无法加载此域名的自动备份设置，因此未显示，也无法在此处更改。未更改任何内容；现有的计划保持不变。请重试。', // 0fbe2938
    'backup.auto.stale': '此页面加载后，服务器上的自动备份设置已更改，因此未保存任何内容。您的选择仍显示在下方。请重新加载当前设置，然后重新进行更改。', // 433b7449
    'domains.add.dnsUnknown': 'CelikPanel 无法检查此服务器上的 DNS，因此尚不能添加域名。这并不表示缺少 DNS。未更改任何内容，您输入的内容已保留。请重试。', // fab33032
    'domains.checking': '正在读取域名列表…', // 8606c0d2
    'domains.unknown': '无法从服务器读取域名列表，因此未显示。这并不表示没有域名。未更改任何内容。请重试。', // fea65d0e
    'domain.unsaved.title': '更改未保存', // 53e0a62c
    'domain.unsaved.none': '没有更改', // c699aa00
    'domain.unsaved.lost': '您在此表单中所做的更改', // 75fd4dcb
    'domain.unsaved.close': '不保存并关闭', // bb5e6ee5
    'domain.unsaved.back': '返回编辑', // 69a02c64
    'domain.checking': '正在读取此域名…', // 536198e7
    'domain.unknown': '无法从服务器读取此域名，因此未显示其页面。这并不表示该域名已不存在。未更改任何内容。请重试。', // ec252c61
    'domain.absent': '此域名不在此服务器上', // 5abe49c8
    'domain.absentHint': '服务器已答复，其列表中没有此域名。它可能已被移除，或地址输入有误。未更改任何内容。', // 6125f1de
    'domain.noAccess': '此账户无权访问此域名', // 093f6e72
    'domain.noAccessHint': '该域名在此服务器上，但其任何部分都未与此账户共享。账户所有者可以在“团队成员”中授予访问权限。', // 7d300452
    'domains.pendingUnknown': '{name} 显示为等待中，但 CelikPanel 无法读取是否有等待执行的删除。未更改任何内容。请重试。', // 091fd3f3
    'quota.unknown': '无法从服务器读取订阅用量，因此未显示。未更改任何内容。请重试。', // 040508a8
    'conn.checking': '正在检查此域名指向何处…', // 359604f9
    'conn.readFailed': '无法检查此域名的连接：CelikPanel 未收到此服务器的答复。这并不表示该域名未连接。请重试。', // fb7c84e4
    'conn.notChecked': '无法检查', // 06ae5eb7
    'conn.unknownHelp': '此服务器暂时无法访问公共 DNS 解析器，因此 CelikPanel 不清楚此域名指向何处。这并不表示它未连接。请稍后重新检查。如果该域名尚未连接，需在您购买该域名的公司处输入的值显示在下方。', // 3ebf7ec1
    'conn.routeAUnknown': '也无法检查此服务器的域名服务器名称是否响应，因此目前不提供将 DNS 交给它们的选项。请重新检查。', // 4e455cf7
    'conn.sslUnknown': '在能够检查公共 DNS 之前，尚不清楚能否签发证书。', // 3786b303
    'php.checkingVersions': '正在检查已安装的 PHP 版本…', // a98c8e0e
    'php.versionsUnknown': '无法检查已安装的 PHP 版本，因此只列出当前版本，且暂时无法在此处更改版本。未更改任何内容。请重试。', // e9cb26b0
    'hosting.phpUnknown': 'CelikPanel 无法检查此服务器上是否已安装 PHP-FPM，因此未标明 PHP 类型是否可用。未更改任何内容。如果未安装 PHP-FPM，应用 PHP 类型会被拒绝。请重试。', // f28584ee
    'backup.createTitle': '创建新备份', // ebb14597
    'backup.files': '文件备份', // 01a59194
    'backup.filesDesc': '仅网站文件', // 739c15d3
    'backup.database': '数据库备份', // e51d3d05
    'backup.databaseDesc': '选择一个已关联的数据库', // de911dde
    'backup.databaseSelect': '要备份的数据库', // 2fe9d181
    'backup.loadingDatabases': '正在加载数据库…', // cda6664e
    'backup.noDatabases': '没有已关联的数据库', // 6f285d5b
    'backup.create': '创建备份', // 85fb487f
    'backup.full': '完整备份', // c9cd267e
    'backup.fullDesc': '网站文件 + 全部{count}个已关联的数据库', // 8f1f5162
    'backup.fullDescLoading': '网站文件 + 所有已关联的数据库', // 6f308a33
    'backup.creating': '正在创建备份…', // 6a9c2e3f
    'backup.existing': '现有备份', // 476ef932
    'backup.empty': '尚无备份', // bb7381f3
    'backup.emptyHint': '请在上方创建您的第一个备份。', // 656407ca
    'backup.restore': '还原', // a76e13b9
    'backup.download': '下载', // d6eafe82
    'backup.delete': '删除', // e2d0a549
    'backup.restoreConfirm': '还原“{name}”？当前数据将被替换。CelikPanel 会在还原前自动创建并保留一个保险备份。', // 9bf012e6
    'backup.deleteConfirm': '删除备份“{name}”？', // 0af322a0
    'backup.created': '备份已创建。', // 004a3bfd
    'backup.restored': '备份已还原。', // 40383528
    'backup.restoredWithSafety': '备份已还原。保险备份已保留为 {name}。', // 09ef9fae
    'backup.deleted': '备份已删除。', // 32fc9554
    'backup.storageNote': '{domain} 的备份保存在此服务器上 CelikPanel 受保护的备份区域中。', // 99a3d4cb
    'backup.type.files': '文件', // abc7e989
    'backup.type.database': '数据库', // fa7fe671
    'backup.type.full': '完整', // 008dacb6
    'backup.origin.manual': '手动', // b0b9fe24
    'backup.origin.scheduled': '按计划', // 4724f344
    'backup.origin.preRestore': '还原前的保险副本', // 5143b9e7
    'backup.origin.preUpdate': 'WordPress 更新之前', // de4db7ba
    'backup.origin.unknown': '来源未知', // ac35cc6c
    'backup.format.current': '当前格式', // ab431fd9
    'backup.format.legacy': '旧格式', // 1432897a
    'backup.restorable.yes': '可还原', // bc97d2dd
    'backup.restorable.no': '不可还原', // 6ead73c8
    'backup.databaseId': '数据库 #{id}', // 9e1e0b7f
    'backup.notRestorable': '此版本的 CelikPanel 无法还原此备份。', // ddc041ac
    'backup.legacyDatabaseUnrestorable': '此旧格式数据库备份没有持久的数据库标识，因此已停用自动还原。仍可以下载。', // 8b860acd
    'cron.title': '计划任务', // 21c4a0a3
    'cron.add': '添加任务', // ba423a46
    'cron.addTitle': '新任务', // 3e992276
    'cron.editTitle': '编辑任务', // cf1368a3
    'cron.schedule': '时间安排', // f4830a1d
    'cron.custom': '自定义…', // c4e69d54
    'cron.scheduleFormat': '格式：分钟 小时 日期 月份 星期', // ad442aa2
    'cron.command': '命令', // 71316697
    'cron.comment': '说明（可选）', // f6cbe2f0
    'cron.cancel': '取消', // 19766ed6
    'cron.save': '添加此任务', // e994cda5
    'cron.commandRequired': '必须输入命令。', // 81710793
    'cron.added': '任务已添加。', // d37be00e
    'cron.updated': '任务已更新。', // 204dad82
    'cron.deleted': '任务已删除。', // e954e713
    'cron.enabledMsg': '任务已启用。', // ffdafd9a
    'cron.disabledMsg': '任务已停用。', // 95ac0ab5
    'cron.deleteConfirm': '删除此任务？', // 4d5c5fd4
    'cron.empty': '没有计划任务', // e5c6c99e
    'cron.emptyHint': '添加任务以自动运行重复的命令。', // 27070e31
    'cron.unknown': '无法从服务器读取此域名的计划任务，因此未显示列表，也无法在此处添加或更改任务。未更改任何内容；服务器上已有的任务未受影响。请重试。', // 70155d42
    'cron.stale': '此列表加载后，服务器上的计划任务已更改，因此未更改任何内容。请重新加载列表，然后重试；您正在输入的任务会保留在表单中。', // 3bd43ea0
    'cron.reload': '重新加载列表', // b7c793a1
    'cron.disabledBadge': '已停用', // 75081b59
    'cron.enable': '启用', // 5342e09f
    'cron.disable': '停用', // b7e3e4aa
    'cron.edit': '编辑', // 464c4ffd
    'cron.delete': '删除', // e2d0a549
    'cron.formatNote': '分钟 (0-59) · 小时 (0-23) · 日期 (1-31) · 月份 (1-12) · 星期 (0-6) — 用 * 表示“每”，用 */5 表示“每5”。', // 89fb3135
    'cron.preset.everyMinute': '每分钟', // 3c14fb8a
    'cron.preset.every5': '每5分钟', // dead1dee
    'cron.preset.every15': '每15分钟', // ce249396
    'cron.preset.hourly': '每小时', // a4bac465
    'cron.preset.every6h': '每6小时', // 7baa20dc
    'cron.preset.dailyMidnight': '每天午夜', // ec7ef926
    'cron.preset.dailyNoon': '每天中午', // b1e6a267
    'cron.preset.weekly': '每周（星期日）', // 2a6a4184
    'cron.preset.monthly': '每月（1日）', // d749a6a8
    'logs.type': '日志类型', // 1c5ce3e6
    'logs.type.access': '访问日志', // 51c0f66e
    'logs.type.error': '错误日志', // 5fbd6899
    'logs.type.php': 'PHP 错误日志', // 531f818f
    'logs.lines': '行数', // 3b26a542
    'logs.linesN': '{n}行', // 2f37d7f8
    'logs.filter': '筛选', // 638e249f
    'logs.filterPlaceholder': '在日志中搜索…', // 09a6e5fb
    'logs.timeRangeOptional': '时间范围（可选）', // 82651d50
    'logs.timeActive': '有效', // 92340695
    'logs.timeStart': '开始（本地时间）', // 644d0a96
    'logs.timeEnd': '结束（本地时间）', // 5ee6004f
    'logs.timeApply': '应用范围', // 6aaae94d
    'logs.timeClear': '清除范围', // 3a5cb1f5
    'logs.timeZoneHint': '时间按您设备的时区输入，发送时会明确注明时区。', // 7bcd31ae
    'logs.timeInvalid': '请输入有效的本地日期和时间。', // ce5eb0df
    'logs.timeReversed': '开始时间不能晚于结束时间。', // 704e172e
    'logs.timeResultExact': '时间筛选已完全应用。', // d7387382
    'logs.timeResultPartial': '时间筛选仅部分应用；请查看下方详情。', // da9ac231
    'logs.timeAppliedBounds': '已应用的范围：{start} — {end}', // 3082b4e8
    'logs.timeOpenBound': '不限', // 2348f998
    'logs.timeParsed': '已检查{n}行带时间戳的内容。', // 65c5cd95
    'logs.timeUnparsed': '{n}行没有受支持的时间戳，已略去。', // cca142a4
    'logs.timeAssumedZone': '对没有时区的时间戳所采用的时区：{zone}', // fd61b531
    'logs.resultLimited': '日志结果有限。', // dd307d99
    'logs.refusedLink': '下面有些行显示“Too many levels of symbolic links”：此网站中的一个链接指向属于其他账户或服务器的文件，因此 Web 服务器不提供该文件。请在网站中放置该文件的副本来代替链接。指向此网站自身文件的链接仍可正常使用。', // 35171128
    'logs.resultTruncated': '只能返回部分匹配的日志；可能缺少较早的匹配内容。', // 0edee42d
    'logs.serverWarning': '服务器详情：{warning}', // 6a4e4f83
    'logs.refresh': '刷新', // 0e916101
    'logs.download': '下载', // d6eafe82
    'logs.clear': '清除', // 83b12c22
    'logs.autoRefresh': '每5秒自动刷新', // 0b3405d2
    'logs.clearConfirm': '清空 {domain} 的日志（{type}）？此操作无法撤销。', // 29e40dda
    'logs.cleared': '日志已清空。', // d74211b6
    'logs.downloaded': '日志已下载。', // 1ba773ee
    'logs.empty': '没有日志行', // 4843c99b
    'hosting.typeLabel': '项目类型', // 816e21e5
    'hosting.phpMissing': '未安装 PHP-FPM — 请从“组件”安装。', // aa67ebfd
    'hosting.type.php': 'PHP', // 0a6a1534
    'hosting.type.static': '静态', // 1d2c73dc
    'hosting.type.node': 'Node.js', // 1fc0c785
    'hosting.type.proxy': '反向代理', // a68ee416
    'hosting.type.forwarding': '转发', // 70a938ee
    'hosting.desc.php': '由 PHP-FPM 提供服务的传统 PHP 网站。', // f90b8732
    'hosting.desc.static': '普通文件，没有服务器端运行环境。', // 0cb965fb
    'hosting.desc.node': '在 Web 服务器后方持续运行的 Node.js 应用，由系统监管。', // a2736431
    'hosting.desc.proxy': '将所有流量转发到另一个 HTTP 服务。', // 9bc2cd82
    'hosting.desc.forwarding': '将访客重定向到另一个 URL。', // 24b28542
    'hosting.startCommand': '启动命令', // d2130a53
    'hosting.nodeVersion': 'Node.js 版本', // 290b868b
    'hosting.pickVersion': '选择版本', // 63615c13
    'hosting.portNote': '应用通过环境变量 PORT 获取其端口；面板会自动分配。', // 97c7907b
    'hosting.assignedPort': '已分配的端口', // 2837bd01
    'hosting.forwardTo': '目标 URL', // 5b341c96
    'hosting.upstream': '目标地址 URL', // 3c984bc8
    'hosting.forwardCode': '重定向类型', // 1b360209
    'hosting.code301': '301 — 永久移动', // 42837fd5
    'hosting.code302': '302 — 临时移动', // 30a9955c
    'hosting.saved': '托管设置已应用。', // 9924afc4
    'hosting.switchTo.php': '切换为 PHP 网站', // 90245b62
    'hosting.switchTo.static': '切换为静态网站', // 988a6a0b
    'hosting.switchTo.node': '切换为 Node.js 应用', // 8233ee47
    'hosting.switchTo.proxy': '切换为反向代理', // f95de7e6
    'hosting.switchTo.forwarding': '切换为重定向', // 7ec5cd66
    'hosting.applyChanges': '应用更改', // e9be4d97
    'hosting.staged': '尚未应用：在您点击“{button}”之前，网站保持现状运行。', // 214e5aca
    'hosting.needsTarget': '输入目标地址。', // 228fc18f
    'hosting.app.title': '应用', // e7ad522e
    'hosting.app.state.active': '运行中', // f4ccae29
    'hosting.app.state.inactive': '已停止', // 1a4f630a
    'hosting.app.state.failed': '失败', // 031a8f0f
    'hosting.app.pid': 'PID', // 3f302a2a
    'hosting.app.memory': '内存', // c3963aed
    'hosting.app.logs': '应用日志', // ac08210c
    'hosting.app.empty': '还没有日志内容', // 43ee58f1
    'import.title': '从 cPanel 导入', // 2071500b
    'import.subtitle': '从 cpmove 或备份压缩包迁移 cPanel 账户', // dd6d2019
    'import.pathLabel': '压缩包在服务器上的路径', // d6808183
    'import.pathHint': '必须先由 root 将仅所有者可读写（0600）的压缩包放到 /var/lib/celikpanel-imports/ 下。其他路径和符号链接会被拒绝。', // f7894863
    'import.inspect': '检查压缩包', // 33be5411
    'import.inspecting': '正在读取压缩包…', // db2d5887
    'import.step.source': '来源', // 0e570ca6
    'import.step.preview': '预览', // 324b134f
    'import.step.result': '结果', // 6e7d50e8
    'import.previewOf': '压缩包内容', // 5896a4f2
    'import.account': 'cPanel 账户', // c4df43b4
    'import.mainDomain': '主域名', // ca0d27c6
    'import.siteFiles': '网站文件', // 4d74ede9
    'import.mailAccounts': '邮箱账户', // a61b51ea
    'import.forwarders': '转发', // eaff73a7
    'import.dnsRecords': 'DNS 记录', // 00ce5813
    'import.databases': '数据库', // 61d2afe2
    'import.none': '无', // 140bedbf
    'import.targetTitle': '导入到哪里', // 04718787
    'import.targetDomain': '要导入的域名', // f98796f8
    'import.targetSub': '目标订阅', // a8d8e4d3
    'import.whatToImport': '要导入的内容', // 49006c8a
    'import.optFiles': '网站文件', // 4d74ede9
    'import.optMail': '邮箱账户和转发（保留密码）', // fbaaea59
    'import.optDNS': 'DNS 记录', // 00ce5813
    'import.optDatabases': '数据库', // 61d2afe2
    'import.mailNote': '此版本不会迁移邮箱内容（现有邮件）。', // e19419ea
    'import.mailPasswords.all': '这些邮箱在压缩包中都有密码，导入时会保留。密码本身绝不会显示。', // e16604ae
    'import.mailPasswords.some': '{total}个邮箱中有{kept}个在压缩包中有密码，导入时会保留。密码本身绝不会显示。压缩包中没有 {missing} 的密码，因此导入不会创建这些邮箱：请之后在该域名的邮件页面上用新密码创建。', // f5ff2fb9
    'import.inspectUnreadable': '无法读取服务器关于此压缩包的响应，因此没有预览。检查只会读取压缩包；未更改任何内容。请重试。', // 50405531
    'import.siteNotCreated': '导入未开始：无法在此服务器上创建该域名的网站，因此压缩包中的文件、邮箱、DNS 记录和数据库均未导入。新网站本身是否有部分内容残留，此处尚不清楚：请打开“域名”，查看该域名是否在列表中。在服务器上，sudo journalctl -u celikpanel-agent 会显示失败的步骤；请先解决该问题，再重新开始导入。导入不会自动重新开始。', // 909f94b6
    'import.webServerRefused.removed': '导入未开始，压缩包中的文件、邮箱、DNS 记录和数据库均未导入。导入的第一步是创建网站 {domain}，但该网站未能创建：Web 服务器（nginx）拒绝了 CelikPanel 为其生成的配置。已为该网站创建的内容均已移除，并已确认移除：Web 服务器配置、系统账户、文件，以及 PHP 网站的 PHP 池。nginx 已按之前的配置重新加载。请在服务器上运行 {command}。如果它报告错误，说明被拒绝的是服务器自身 nginx 配置中的某个文件；请先更正该文件。如果检查通过，说明被拒绝的是 CelikPanel 生成的配置，nginx 输出的那一行会指明原因（管理员可在下方看到）。然后重新开始导入；导入不会自动重新开始。', // 4a8ecb2f
    'import.webServerRefused.unconfirmed': '导入未开始，压缩包中的文件、邮箱、DNS 记录和数据库均未导入。导入的第一步是创建网站 {domain}，但该网站未能创建：Web 服务器（nginx）拒绝了 CelikPanel 为其生成的配置。nginx 已按之前的配置重新加载。无法确认已为该网站创建的内容是否已移除，因此服务器上可能仍有部分残留：请打开“域名”，如果 {domain} 在列表中，请将其删除，其各部分会随之移除。请在服务器上运行 {command}。如果它报告错误，说明被拒绝的是服务器自身 nginx 配置中的某个文件；请先更正该文件。如果检查通过，说明被拒绝的是 CelikPanel 生成的配置，nginx 输出的那一行会指明原因（管理员可在下方看到）。然后重新开始导入；导入不会自动重新开始。', // 2575cee6
    'import.dbNameTooLong': '不会导入，因为名称过长，MariaDB 无法将权限精确限定于该数据库（每个下划线按两个字符计算）：{names}。不会以这些名称创建任何内容。请在 cPanel 中改用较短的名称并重新制作压缩包，或稍后在此处用较短的名称创建。', // 31112357
    'import.detail.dbNameTooLong': '未导入：此数据库名称过长，MariaDB 无法将权限精确限定于此数据库（每个下划线按两个字符计算）。未以此名称创建任何内容。请在 cPanel 中改用较短的名称后重新导入，或在此处用较短的名称创建数据库并载入其转储。', // 36bcbb35
    'import.result.completeSkipped': '{domain} 已导入，但以下数据库除外，因为它们的名称过长，MariaDB 无法将权限精确限定于它们：{names}。未以这些名称创建任何内容。请在 cPanel 中重命名后重新导入，或在此处用较短的名称创建。', // bba9669a
    'import.dbNote': '数据库用户不会迁移；之后请在应用配置中改用新的凭据。', // aa614e26
    'import.run': '开始导入', // 9b2a9706
    'import.running': '正在导入…', // c01c4324
    'import.back': '返回', // 76900f1b
    'import.resultTitle': '导入已结束', // 2194340e
    'import.result.complete': '您选择的所有内容均已导入，{domain} 已投入使用。', // ce37bf01
    'import.partial.title': '{domain} 仅部分导入', // aeb2f95b
    'import.partial.body': '导入已结束，不会自动继续。列为未导入的部分缺失；其余部分已在此服务器上。{domain} 已创建并保留，标记为未完成。', // 47eeaf5b
    'import.partial.unfinished': '所有部分均已导入，但无法将 {domain} 标记为已完成。导入已结束，不会自动继续。', // a4d8b155
    'import.partial.imported': '已导入', // 321f179c
    'import.partial.notImported': '未导入', // a37f7e6b
    'import.partial.next': '要完成导入，可以在 {domain} 的各页面上手动添加缺失的部分；也可以在“域名”页面上移除 {domain}，按下方各步骤指出的问题进行更正，然后重新导入压缩包。系统会拒绝向已存在的域名导入，因此不会重复导入任何内容。', // a5d53c69
    'import.partial.domains': '打开域名', // a17d7cf4
    'import.partial.entriesBody': '导入已结束。您选择的所有内容均已导入，{domain} 已投入使用。列为未导入的压缩包条目因其名称而被拒绝；未为它们写入任何内容。', // c4050472
    'import.partial.entriesNext': '{domain} 无需再做其他操作。如果其中某个条目是网站需要的文件，请用网站的文件管理器添加。重新导入压缩包时，同样的条目仍会被拒绝。', // b0e77529
    'import.stepsTitle': '各步骤', // aa79a778
    'import.step.done': '已导入', // 321f179c
    'import.step.notDone': '未导入', // a37f7e6b
    'import.step.nothing': '没有导入任何内容，也没有失败', // 216ea6c0
    'import.part.domain': '域名和网站', // e69b4e48
    'import.part.files': '网站文件', // 4d74ede9
    'import.part.mail': '邮箱账户', // a61b51ea
    'import.part.mailbox': '邮箱 {name}', // 714b7c6f
    'import.part.forwarders': '转发', // eaff73a7
    'import.part.forwarder': '转发 {name}', // d57010b4
    'import.part.dns': 'DNS 记录', // 00ce5813
    'import.part.databases': '数据库', // 61d2afe2
    'import.part.database': '数据库 {name}', // a0a75f7c
    'import.part.member': '压缩包条目 {name}', // ba15a83c
    'import.part.moreMembers': '另有{name}个压缩包条目', // dce29bcf
    'import.part.finalize': '将域名标记为已完成', // c8724812
    'import.detail.noPassword': '未导入：压缩包中没有此邮箱的密码。请在该域名的邮件页面上用新密码创建。', // 5bf51c1e
    'import.detail.absoluteMember': '未导入：压缩包以绝对路径命名此条目，而导入只会写入网站自己的文件夹内。未为它写入任何内容。', // acc7016b
    'import.importAnother': '再导入一个', // ea4fe810
    'import.subChoose': '选择订阅', // 78ba7324
    'import.checkingSubs': '正在读取订阅…', // a0a8495a
    'import.subsUnknown': '无法从服务器读取订阅，因此暂时无法选择目标，也无法开始导入。这并不表示没有订阅。未更改任何内容。请重试。', // 19c972e1
    'import.noSubs': '还没有可以导入到的订阅。请先在“账户”中创建一个带套餐的账户。', // bb8e2286
    'import.inspectUnanswered': '服务器没有响应，因此未检查压缩包。检查只会读取压缩包；未更改任何内容。请重试。', // 93bed3d7
    'import.runAgain': '重新开始导入', // d1ca7a81
    'import.unknown.title': '此次导入的结果尚不清楚', // 25082477
    'import.unknown.body': '此页面没有收到导入结果：服务器的响应没有到达，再次查询也没有得到结果。导入可能已全部完成、部分完成或根本没有运行，也可能仍在进行中。再次查询绝不会重新启动导入，并且在您检查之前不会提供重新开始的选项。请检查 {domain} 目前是否在此服务器上；检查只会读取。', // e62388ed
    'import.unknown.bodyRunning': '导入仍在服务器上进行中，因此此页面还没有结果。导入没有被第二次启动。再次查询绝不会重新启动导入，并且在您检查之前不会提供重新开始的选项。请稍等片刻，然后检查 {domain} 目前是否在此服务器上；检查只会读取。', // ab308496
    'import.unknown.bodyInterrupted': 'CelikPanel 在导入进行时重启或发生故障，因此尚不清楚导入是全部完成、部分完成还是根本没有运行。导入不会自动重新运行，并且在您检查之前不会提供重新开始的选项。请检查 {domain} 目前是否在此服务器上；检查只会读取。', // e9498596
    'import.unknown.check': '检查 {domain}', // 457a5b7e
    'import.unknown.checkAgain': '重新检查 {domain}', // 5d70bdad
    'import.unknown.unreadable': '无法读取域名列表，因此仍不清楚导入是否已运行。未更改任何内容。请重新检查。', // eee0d390
    'import.unknown.present': '{domain} 目前在此服务器上，说明导入已创建该域名。它的文件、邮件、DNS 记录和数据库中哪些已导入，此处尚不清楚，也无法从此页面重新开始导入。请打开该域名逐一查看。', // 85b1a35c
    'import.result.openDNS': '检查其 DNS 记录', // 7b979aa0
    'import.result.openMail': '打开其邮箱', // 978f9b5b
    'import.unknown.open': '打开 {domain}', // 91a1a0d1
    'import.unknown.absent': '{domain} 目前不在此服务器上，说明导入尚未创建该域名。如果服务器仍在处理压缩包，它可能稍后出现：请过一会儿重新检查。如果仍不存在，您可以重新开始导入。', // ba8afb96
    'cron.unknown.cron_allow': 'CelikPanel 无法读取或更改此域名的计划任务：此服务器通过 /etc/cron.allow 限制 crontab，而该网站的系统用户不在其中。未更改任何内容；服务器上已有的任务未受影响。只要服务器以这种方式限制 crontab，CelikPanel 就无法管理此用户的任务。请由服务器所有者将该用户名单独一行添加到 /etc/cron.allow，之后即可重新读取此列表。', // 2fda5fc6
    'cron.unknown.cron_deny': 'CelikPanel 无法读取或更改此域名的计划任务：此服务器上的 /etc/cron.deny 列出了该网站的系统用户，因此 crontab 拒绝该用户。未更改任何内容；服务器上已有的任务未受影响。请由服务器所有者从 /etc/cron.deny 中移除该用户所在的行，之后即可重新读取此列表。', // 9b132f65
    'cron.unknown.said': '服务器的 crontab 程序返回：{detail}', // 3345f5a0
    'hosting.checking': '正在读取此域名的托管设置…', // fff5391a
    'hosting.unknown': '无法从服务器读取此域名的托管设置，因此没有显示，暂时也无法在此更改。未更改任何内容。请重试。', // 6f94c975
    'hosting.nodeChecking': '正在检查已安装的 Node.js 版本…', // 2b10ee21
    'hosting.nodeUnknown': '无法检查已安装的 Node.js 版本，因此只列出已保存的版本。未更改任何内容。请重试。', // c83f7831
    'hosting.app.checking': '正在读取应用状态…', // 047a757a
    'hosting.app.logsChecking': '正在读取应用日志…', // 40efef1d
    'hosting.app.unknown': '无法从服务器读取此应用的状态和日志。这并不表示它已停止。未更改任何内容；在能够读取状态之前，启动、停止和重启均不可用。CelikPanel 会继续尝试。', // 158d0f56
    'hosting.app.stale': '刚才无法重新读取此应用，因此显示的是 {time} 时的情况。这并不表示它已停止。未更改任何内容；在能够读取状态之前，启动、停止和重启均不可用。CelikPanel 会继续尝试。', // 3375ecee
    'php.checking': '正在读取此域名的 PHP 设置…', // 29438859
    'php.unknown': '无法从服务器读取此域名的 PHP 设置，因此没有显示，暂时也无法在此更改。未更改任何内容。请重试。', // 3787ac91
    'general.checking': '正在读取此域名的设置…', // 1aff563e
    'general.unknown': '无法从服务器读取此域名的设置，因此没有显示，暂时也无法在此更改。这并不表示它没有别名。未更改任何内容。请重试。', // 300231b5
    'apps.checking': '正在读取可安装的应用…', // ca5cb009
    'apps.unknown': '无法从服务器读取应用列表，因此没有提供任何应用。这并不表示没有可用的应用。未更改任何内容。请重试。', // 81cd0e36
    'apps.resultUnknownWhere': '此页面无法显示该应用是否已安装。重新安装之前，请查看此域名的“文件”和“数据库”。', // 630044d5
    'domain.overview.ssl.stale': '刚才无法重新读取；显示的是 {time} 时的情况。', // e0fbaed8
    'logs.checking': '正在读取日志…', // 9de100ec
    'logs.unknown': '无法从服务器读取此日志，因此没有显示任何内容。这并不表示日志为空。未更改任何内容。请重试。', // 94ae988f
    'backup.checking': '正在读取此域名的备份…', // babaa367
    'backup.unknown': '无法从服务器读取此域名的备份，因此没有显示列表。这并不表示没有备份。未更改任何内容。请重试。', // d99f88fb
    'backup.databasesNotRead': '未读取到数据库', // 34bfa0f1
    'backup.databasesUnknown': '无法读取与此域名关联的数据库，因此暂时无法在此创建数据库备份或完整备份。这并不表示没有数据库。未更改任何内容；仍可进行文件备份。请重试。', // 19e12e85
    'php.extensions.checking': '正在读取 PHP {version} 的扩展…', // 1eef131e
    'php.extensions.unknown': '无法从服务器读取 PHP {version} 的扩展，因此没有列出，暂时也无法在此启用或停用。这并不表示没有扩展。未更改任何内容。请重试。', // e8c63424
    'php.ini.checking': '正在读取 PHP {version} 的 php.ini…', // 2c6c2796
    'php.ini.applyConfirm': '要将这些更改应用到 PHP {version} 的 php.ini 吗？使用此版本的网站从下一次请求起生效。', // dd71011b
    'php.ini.saved': 'PHP {version} 的 php.ini 已保存。', // 6dd0cb6a
    'php.ini.saveFailed': 'php.ini 未保存。未更改任何内容。', // 273cf534
    'php.ini.unknown': '无法从服务器读取 PHP {version} 的 php.ini，因此没有显示其设置，暂时也无法在此更改。未更改任何内容。请重试。', // 47d5ffb6
    'err.SITE_HAS_NO_PHP': '{domain} 不运行 PHP（其托管类型不是 PHP），因此没有可更改的 PHP 版本。未更改任何内容。要在其上运行 PHP，请打开该网站的“网站”部分，将网站类型改为 PHP，然后在此处选择版本。', // c34008cf
    'err.SITE_HAS_NO_PHP.static': '{domain} 是静态网站：它按原样提供文件，不使用 PHP，因此没有可更改的 PHP 版本。未更改任何内容。要在其上运行 PHP，请打开该网站的“网站”部分，将网站类型改为 PHP，然后在此处选择版本。', // 7688449f
    'err.SITE_HAS_NO_PHP.action': '打开“网站”', // 14106322
    'err.FORWARD_TARGET_INVALID': '目标地址必须以 http:// 或 https:// 开头。', // ebde34b0
    'err.FORWARD_TARGET_INVALID.address': '目标地址不是有效的网址：不能包含空格、引号、; { } $ \\ `、用户名或 # 部分。', // 689aada5
    'err.FORWARD_TARGET_INVALID.apache': '由 Apache 转发的地址不能包含 ? 或 %。', // 88457bab
    'kind.php': 'PHP 网站', // 60a96842
    'kind.static': '静态网站', // 903b49a9
    'kind.node': 'Node.js 应用', // 794609af
    'kind.program': '程序', // 90920d93
    'kind.python': 'Python 应用', // e3ffd9ec
    'kind.runtime': '程序或 Python 应用', // 77e3960d
    'kind.service': 'AI 与自动化应用', // 6a00987b
    'kind.proxy': '显示其他服务器内容的网站', // 62747787
    'kind.forwarding': '重定向', // 171a1065
    'kind.dnsonly': '仅 DNS', // 9f7f82a4
    'kind.unknown': '其他类型', // fad10dfa
    'state.active': '活动', // 92340695
    'state.suspended': '已暂停', // e392a389
    'state.pending': '等待删除', // 6145243b
    'state.unknown': '状态尚不清楚', // 304c11c1
    'kit.rows.more': '更多', // d47d7cb0
    'kit.rows.moreFor': '更多：{name}', // c86c819d
    'kit.guidance.why': '原因', // d3ae14a5
    'kit.guidance.who': '由谁处理', // 15f513fc
    'kit.guidance.next': '下一步', // 298a9207
    'kit.guidance.then': '之后', // 0597f441
    'kit.guidance.who.you': '您', // 08b04193
    'kit.guidance.who.administrator': '服务器管理员', // 1b3ecf77
    'kit.guidance.who.nobody': '无需任何人处理，您无需任何操作', // b9321514
    'domain.about.type': '此域名上运行的内容：PHP 网站、静态文件、Node.js 应用、来自其他服务器的网站或重定向。', // 026eea8d
    'domain.about.php': '此网站的 PHP 版本和 PHP 限制。', // 01680515
    'domain.about.redirects': '将访问此网站某个地址的访客转到另一个地址。', // 76a78628
    'domain.about.cron': '在设定时间自动运行的命令。', // f2e1299d
    'domain.about.logs': '此网站的 Web 服务器访问日志和错误日志，以及它们的保留时间。', // 5f931544
    'domain.about.git': '从 Git 仓库部署网站。', // 85e1c1a4
    'domain.about.copy': '将此网站的文件和数据库复制到另一个域名。', // b2ac315c
    'domain.about.web': '此网站的 Web 服务器设置：缓存、错误页面和附加指令。', // 6ebe0bb2
    'domain.about.config': '此网站的 Web 服务器配置文件，以及对它的手动更改。', // 83de35cc
    'susp.badge': '服务已暂停', // ef7560c4
    'susp.row.suspend': '暂停服务', // cb76c0b5
    'susp.row.resume': '恢复服务', // 1c825609
    'susp.row.either': '暂停或恢复服务', // a678649f
    'susp.title': '{name} 的服务', // f8557be4
    'susp.intro': '暂停会停用该订阅的所有服务：其网站显示“此网站已暂停”，邮件、数据库、VPN、cron 任务和文件访问均停止。不会删除任何内容。之后，已暂停的订阅会出现在“可删除”中；删除仍需手动进行。', // 930081bf
    'susp.checking': '正在读取暂停会带来的更改…', // e8a1c89e
    'susp.unknown': '无法从服务器读取暂停状态，因此没有提供任何选项。这并不表示没有任何服务被暂停。未更改任何内容。请重试。', // 91e7dd58
    'susp.resellerScope': '这是代理商：暂停它也会暂停其所有客户的订阅。恢复该代理商时，只会恢复因它而暂停的内容；单独暂停的客户仍保持暂停。', // f911c515
    'susp.noSubscriptions': '此账户没有订阅，因此没有可暂停的服务。', // 870c785d
    'susp.choose': '选择操作', // 769239f1
    'susp.choose.suspend': '暂停服务', // cb76c0b5
    'susp.choose.resume': '恢复服务', // 1c825609
    'susp.status.active': '有效', // 92340695
    'susp.status.suspended': '已暂停', // e392a389
    'susp.status.expired': '已结束', // 7cdc804e
    'susp.cause.manual': '由管理员或代理商暂停。', // 9ad9899e
    'susp.cause.reseller': '因其代理商（{name}）已暂停而暂停。', // 5cb781c6
    'susp.cause.expired': '订阅的结束日期已过。', // e3ed5e04
    'susp.cause.disk': '其磁盘用量连续7天超出限制。测得用量低于限制后会自动恢复；您可以提高限制，或恢复该订阅，再给7天时间释放空间。', // 7613a33e
    'susp.reasonGiven': '说明的原因：{reason}', // ec65780b
    'susp.since': '自 {date} 起。', // bc7aa595
    'susp.resumeBlocked': '无法在此恢复：{why}', // 4cad81be
    'susp.preview.suspendHead': '确认后将停止：', // aaf863e8
    'susp.preview.resumeHead': '确认后将重新运行：', // 5308c694
    'susp.preview.sites': '网站：', // 1cc5145d
    'susp.preview.apps': 'Node.js 应用：', // 0c77ead2
    'susp.preview.mailDomains': '邮件域名：', // 36c6877b
    'susp.preview.mailboxes': '邮箱：', // a15b05cc
    'susp.preview.databaseUsers': '数据库用户：', // 475708ba
    'susp.preview.vpnPeers': 'VPN 设备：', // 1608c837
    'susp.preview.siteAccounts': '网站账户（cron 任务和文件访问）：', // ab220b8e
    'susp.preview.nothing': '此订阅没有列出任何内容。', // 68e3f963
    'susp.reasonField': '原因（订阅所有者可以看到）', // 59105a65
    'susp.reasonHint': '必填。最多{max}个字符。', // 4a7402d1
    'susp.reasonMissing': '请先填写原因；暂停必须说明原因。', // 9e19177d
    'susp.started.suspend': '已开始暂停。它在服务器上运行；此窗口显示进度。', // e3432bf1
    'susp.started.resume': '已开始恢复。它在服务器上运行；此窗口显示进度。', // 7ff2fc5a
    'susp.retried': '同一操作仍在继续。此窗口显示进度。', // 44a576ca
    'susp.failed': '无法开始此更改。', // 39603911
    'susp.retry': '继续操作', // ab588d4d
    'susp.polling': '此窗口每隔几秒自动读取一次进度。读取不会启动任何操作，您无需任何操作。', // 18bd5ca2
    'susp.op.suspend': '正在暂停', // 5e62da30
    'susp.op.resume': '正在恢复', // e71708dd
    'susp.op.attempts': '第{n}次尝试', // 4bc72c84
    'susp.result.in_progress': '进行中', // c1f88e9d
    'susp.result.done': '完成', // 11a6767d
    'susp.result.verified_failure': '失败（已确认）', // 190aa200
    'susp.result.prerequisite': '正在等待缺少的内容', // df3461b7
    'susp.result.unknown': '结果尚不清楚', // 6ded897f
    'susp.guidance.reason': '原因：', // ad389aa4
    'susp.guidance.who': '由谁处理：', // d4518f8a
    'susp.guidance.next': '该怎么做：', // efc75a42
    'susp.guidance.resumes': '如何继续：', // 936130ec
    'susp.who.none': '无需任何人处理。', // 512fdcfd
    'susp.who.panel': '由 CelikPanel 自动处理。', // 1925edd8
    'susp.who.administrator': '管理员。', // 27e840d7
    'susp.who.reseller': '代理商。', // 3bd1adc5
    'susp.effects': '按服务（{n}）', // fe33fa14
    'susp.effect.kind.web': '网站', // b5a229ac
    'susp.effect.kind.site_account': '网站账户', // c0ef3e25
    'susp.effect.kind.mail': '邮件', // 07ed6ccf
    'susp.effect.kind.database': '数据库访问', // c46db99a
    'susp.effect.kind.vpn': 'VPN', // 2762a067
    'susp.effect.state.pending': '等待中', // 80cfa3e7
    'susp.effect.state.captured': '已记录', // 3d96a458
    'susp.effect.state.done': '已完成', // a4c3ed04
    'susp.effect.state.kept': '保持原样', // 51337614
    'susp.effect.state.failed': '失败', // 5d28a90f
    'susp.effect.state.manual': '需要手动操作', // aec599df
    'susp.del.tab': '可删除', // 6a8a6bab
    'susp.del.hint': '此处列出已暂停的订阅及其仍占有的内容。不会自动删除任何内容。要移除某个订阅，请先在各自的页面上删除其域名和数据库，然后再删除账户。', // 26b9d705
    'susp.del.checking': '正在读取可删除列表…', // 899fe6b7
    'susp.del.unknown': '无法从服务器读取可删除列表，因此没有显示任何内容。这并不表示没有已暂停的订阅。未更改任何内容。请重试。', // b5ef569b
    'susp.del.empty': '没有可删除的内容', // 2cd647a0
    'susp.del.emptyHint': '服务已暂停的订阅会显示在这里。', // cf1e7353
    'susp.del.col.owner': '所有者 / 订阅', // 5de2f270
    'susp.del.col.cause': '原因和起始时间', // 4bfb688b
    'susp.del.col.contents': '仍占有', // ae657ee1
    'susp.del.reseller': '代理商：{name}', // 98fe80e3
    'susp.del.domains': '域名：{names}', // c120d227
    'susp.del.noDomains': '没有域名。', // 1b840c7e
    'susp.del.counts': '{sites}个网站，{mailboxes}个邮箱，{databases}个数据库，{dbUsers}个数据库用户，{vpn}台 VPN 设备，{backups}个备份计划', // b4a2410a
    'err.SUSPENSION_BUSY': '此订阅正在进行另一项暂停操作。请等待其完成；进度会显示在这里。没有启动任何操作。', // b7245eb2
    'err.SUSPENSION_CAUSE_RESELLER': '此订阅因其代理商已暂停而暂停。请恢复该代理商；订阅会随之恢复。', // 326632a0
    'err.SUSPENSION_REASON_REQUIRED': '暂停必须说明原因。请填写原因后重试。', // e44740a5
    'err.SUBSCRIPTION_SUSPENDED': '此订阅的服务已暂停。', // 0b500d87
    'suspended.title': '您的订阅已暂停', // 1c44d0b6
    'suspended.titleReseller': '您的代理商账户已暂停', // 3a4b9127
    'suspended.help': '您的网站、邮件、数据库和其他服务已停用。没有删除任何内容。', // 0d53b54c
    'suspended.helpReseller': '您的账户和您客户的订阅已暂停。没有删除任何内容。', // d3d83791
    'suspended.why': '原因：', // ad389aa4
    'suspended.noReason': '未说明原因。', // 8a4a862e
    'suspended.since': '自 {date} 起。', // bc7aa595
    'suspended.whoActs': '谁可以更改：', // 46fbf3b8
    'suspended.contact.reseller': '您的代理商', // e55bf746
    'suspended.contact.administrator': '服务器管理员', // 1b3ecf77
    'suspended.contact.none': '此账户没有登记联系方式。', // 0d219cd0
    'suspended.next': '该怎么做：', // efc75a42
    'suspended.next.contact': '请联系{who}，要求恢复您的订阅。', // a7a73a6c
    'suspended.next.none': '请联系为您提供托管服务的人，要求恢复您的订阅。', // 3a216701
    'suspended.resumes': '如何继续：', // 936130ec
    'suspended.resumes.text': '对方恢复订阅后，请重新登录或重新加载此页面。届时您的网站、邮件和数据库会恢复运行。', // 5afcac2b
    'suspended.nothingLost': '此页面只显示您的状态。这里不会启动或更改任何内容。', // c5ebb9ee
    'suspended.signOutFailed': '退出登录未完成。请重试。', // a5de5c7a
    'transfer.rotate.label': '更改所有密码和密钥', // e8fbf39f
    'transfer.rotate.hint': '推荐。转让完成后，原所有者立即无法再使用此订阅的任何密码、密钥或 VPN 设备；随后由新所有者设置新的。', // d5916463
    'transfer.rotate.offWarning': '不推荐：原所有者仍保有此订阅的所有密码、SSH 密钥和 VPN 设备，在新所有者逐一更改之前可以继续使用。', // 634661a0
    'transfer.rotate.title': '转让后立即更改（{n}）：', // 8bd0d860
    'transfer.rotate.none': '此订阅没有需要更改的密码或密钥。', // b85c0fb1
    'transfer.rotate.siteAccounts': '{names} 的文件访问（FTP、SFTP、SSH）：关闭，密码和 SSH 密钥被移除', // 3a6a4648
    'transfer.rotate.vpn': 'VPN 设备 {names}：被吊销', // 856f844b
    'transfer.rotate.mailboxes': '邮箱 {names}：设置不向任何人显示的新随机密码；已打开的邮件会话将结束', // 7931602f
    'transfer.rotate.dbUsers': '数据库用户：设置不向任何人显示的新随机密码', // e9d498c7
    'transfer.rotate.dbPlain': '{name}', // 5e291d7b
    'transfer.rotate.dbApp': '{name}：新密码会写入 CelikPanel 在 {domain} 上安装的应用的配置中，因此网站继续运行', // f2bca676
    'transfer.rotate.dbRemote': '{name}：位于 {host}，CelikPanel 无法更改；请在那里更改', // 24a1cba7
    'transfer.rotate.dbLegacy': '{name}：由旧版 CelikPanel 记录；请在数据库服务器上更改', // 9dbd7aca
    'transfer.rotate.protected': '{domain} 上受保护的文件夹的用户（{n}）：设置新的随机密码', // 909a3736
    'transfer.rotate.after': '之后，新所有者需要：', // 92c642b2
    'transfer.rotate.after.mail_clients': '在“邮件”中设置每个邮箱的密码，并在邮件客户端和手机中输入', // 8c69a4dc
    'transfer.rotate.after.database_apps': '在“数据库”中设置新的数据库用户密码，并写入使用它们的应用', // 5f9102a3
    'transfer.rotate.after.file_access': '在需要时，用新密码或 SSH 密钥重新开放文件访问', // 6ab61a54
    'transfer.rotate.after.vpn_devices': '签发新的 VPN 设备', // c98bfe83
    'transfer.rotate.after.protected_folders': '为受保护的文件夹设置新密码', // d30a2908
    'transfer.rotate.notCovered': '不会更改以下内容，因为 CelikPanel 并不保存它们：', // a1a82a1a
    'transfer.rotate.notCovered.app_admin_accounts': '应用内的账户，例如 WordPress 管理员', // afe76ff2
    'transfer.rotate.notCovered.own_app_secrets': '写在网站自身文件中的密码和密钥', // 10a2cd65
    'transfer.rotate.notCovered.legacy_ftp_accounts': '由旧版 CelikPanel 记录的 FTP 账户', // f6315a84
    'transfer.rotation.section': '转让后的密码和密钥', // 30d10a49
    'transfer.rotation.title': '“{name}”的密码和密钥', // 4debab0f
    'transfer.rotation.result.in_progress': '正在服务器上更改密码和密钥。', // 9e47665f
    'transfer.rotation.result.done': '原所有者知道的所有密码和密钥均已更改。', // 67c17cae
    'transfer.rotation.result.prerequisite': '已停止：必须先解决服务器上的某个问题。', // d154260b
    'transfer.rotation.result.verified_failure': '已停止：某个步骤失败。', // a6a4eb14
    'transfer.rotation.result.unknown': '已停止：某个步骤的结果尚不清楚。', // fe048a9a
    'transfer.rotation.label.reason': '原因', // d3ae14a5
    'transfer.rotation.label.who': '由谁处理', // 15f513fc
    'transfer.rotation.label.next': '下一步', // 1ff57a29
    'transfer.rotation.label.resumes': '后续如何进行', // bd3f112f
    'transfer.rotation.who.none': '无需任何人处理：由 CelikPanel 完成。', // 20793f5f
    'transfer.rotation.who.panel': '由 CelikPanel 自动处理。', // 1925edd8
    'transfer.rotation.who.approver_or_new_owner': '新所有者、其服务商或管理员。', // 98ee5fa1
    'transfer.rotation.who.new_owner': '新所有者。', // 97f27941
    'transfer.rotation.who.administrator': '先由管理员，再由新所有者。', // f8c42599
    'transfer.rotation.next.in_progress': '无需任何操作。此页面会自动跟踪更改。', // 1f3bd7bb
    'transfer.rotation.next.paused': '有一项结果无法确认；CelikPanel 会在一分钟内自动重试。', // f3f500f5
    'transfer.rotation.next.failed': '请先解决此处指出的原因，然后点击“重试”。在此之前，每个未完成的步骤仍保留原所有者的凭据。', // 9cd3c4fb
    'transfer.rotation.next.done': '在需要的地方设置新密码。', // 97cad451
    'transfer.rotation.next.manual': '标有“请在别处更改”的项目，请在各自的服务器上更改。', // f8975fc9
    'transfer.rotation.resumes': '如果面板重启，同一项更改会从停止处继续；“重试”绝不会重复已完成的步骤。', // d7759efc
    'transfer.rotation.counts': '已完成{done}项，共{total}项 · 待完成{open}项 · 需在别处更改{manual}项', // 2f87a52b
    'transfer.rotation.stillToDo': '待完成：', // a3b9215c
    'transfer.rotation.retry': '重试', // 942087cc
    'transfer.rotation.retried': '密码和密钥的更改仍在继续。', // 29f31c35
    'transfer.rotation.retryUnknown': '没有收到响应。请再次点击“重试”：正在进行的更改绝不会启动两次。', // 45ff0967
    'transfer.rotation.kind.site_account': '文件访问', // 4f503dc5
    'transfer.rotation.kind.vpn': 'VPN 设备', // 3845447e
    'transfer.rotation.kind.mailbox': '邮箱', // 0a461c04
    'transfer.rotation.kind.database_user': '数据库用户', // 3abafff6
    'transfer.rotation.kind.protected_dir': '受保护的文件夹', // d399294f
    'transfer.rotation.state.pending': '等待中', // 80cfa3e7
    'transfer.rotation.state.running': '进行中', // c071cf5f
    'transfer.rotation.state.done': '完成', // a4c3ed04
    'transfer.rotation.state.failed': '待完成', // 2e5e11c4
    'transfer.rotation.state.manual': '请在别处更改', // 2c84a964
    'transfer.rotation.state.replaced': '由新所有者设置', // 2692a92a
    'transfer.rotation.setYours': '原所有者的密码在这里已失效。请设置您自己的密码：', // 5d0273c5
    'transfer.rotation.yours.mail_clients': '在“邮件”中设置每个邮箱的密码，并在邮件客户端和手机中输入', // 1ab492de
    'transfer.rotation.yours.database_apps': '在“数据库”中设置新的数据库用户密码，并写入使用它们的应用', // 610424d2
    'transfer.rotation.yours.file_access': '在需要的地方，用新密码或 SSH 密钥重新开放文件访问', // acb9f2ba
    'transfer.rotation.yours.vpn_devices': '签发新的 VPN 设备', // 010bba6a
    'transfer.rotation.yours.protected_folders': '为受保护的文件夹设置新密码', // f5bcd0ba
    'transfer.rotation.notRotated': '此次转让没有更改密码和密钥。请自行更改邮箱、数据库、文件访问和 VPN 的密码；原所有者仍然知道它们。', // 51d8e7ce
    'err.TRANSFER_ROTATION_PENDING': '原所有者的密码和 SSH 密钥尚未从此网站移除，因此无法开放文件访问。请等待转让中的密码和密钥更改完成（如果已停止，请重试），然后用新密码开放文件访问。', // 2770aaba
    'err.TRANSFER_ROTATION_RUNNING': '转让正在更改此密码。未更改任何内容。请一分钟后重试。', // d7ad1f83
    'err.TRANSFER_ROTATION_NOTHING_TO_RETRY': '没有需要重试的内容：这些密码和密钥已经更改。', // 2fcb5ffa
    'transfer.action': '转让订阅', // afcac163
    'transfer.title': '转让订阅', // afcac163
    'transfer.desc': '订阅及其所有内容转给另一位所有者。其服务继续运行；默认会更改原所有者知道的所有密码和密钥。', // 04ef44c0
    'transfer.subscription': '订阅', // 4999c6c6
    'transfer.subscriptionsChecking': '正在读取订阅…', // a0a8495a
    'transfer.subscriptionsUnknown': '无法读取订阅。未更改任何内容。请重试。', // 126fb178
    'transfer.noSubscription': '{owner} 没有可转让的订阅。', // 8785544d
    'transfer.receiver': '新所有者', // 1cf8bc7f
    'transfer.receiverChoose': '选择新所有者', // 8eba4f1d
    'transfer.receiversChecking': '正在读取可以接收的账户…', // 7b12255e
    'transfer.receiversUnknown': '无法读取可选新所有者的列表。未更改任何内容。请重试。', // ae66ad5c
    'transfer.receiversNone': '没有其他账户可以接收。代理商只能在自己的客户之间转让；管理员可以转让给任何人。', // 42d68809
    'transfer.requestedTo': '客户填写的是：{name}', // e5e6fd3f
    'transfer.requestedToCheck': '接收账户由您在下方选择；请确认它就是客户所指的账户。', // f48015b3
    'transfer.review': '查看转让内容', // 620d7868
    'transfer.previewUnknown': '无法确定会更改哪些内容。未更改任何内容。请重试。', // 75d79ceb
    'transfer.confirm': '转让', // dde8bef7
    'transfer.done': '订阅 {name} 现在属于 {owner}。', // b7baa782
    'transfer.resultUnknown': '没有收到响应，因此尚不清楚转让是否已完成。请再次点击“转让”：同一请求绝不会执行两次。', // e67a83b3
    'transfer.summary': '“{name}”及其所有内容将从 {from} 转给 {to}。', // e8302c64
    'transfer.nights': '邮箱的每夜副本会一并转让：新所有者也可以找回之前删除的邮件，但以这些副本所保留的时间范围为限。', // ec80a86d
    'transfer.moves': '随之转让的有：{domains}个域名、{sites}个网站、{mailboxes}个邮箱、{databases}个数据库、{certificates}个证书和{vpn}台 VPN 设备。', // 03bb17a4
    'transfer.rightsStay': '其权限保持不变：{state}。', // e09e40c1
    'transfer.state.unlimited': '无限制', // 11dde17d
    'transfer.state.custom': '自定义', // 494ca78f
    'transfer.state.plan': '套餐“{plan}”', // 21a848ab
    'transfer.planConverted': '套餐“{plan}”属于另一位代理商，无法一并转让，因此该订阅将变为“自定义”，项目和数值保持不变。', // 9d3da8b1
    'transfer.capped': '以下项目将关闭，因为 {reseller} 没有这些权限。已在运行的继续运行，只拒绝新的使用：', // c4b1585d
    'transfer.cappedInUse': '{item}：{count}个使用中', // 8f569acd
    'transfer.widened': '以下项目将开放，因为原代理商的限制不再适用：', // 192087b6
    'transfer.grants': '{owner} 的以下附加用户将失去对此订阅的访问权限：', // 11690676
    'transfer.grantLine': '{user}（{n}项操作许可）', // 1f9d2af0
    'transfer.pool': '转让后 {reseller} 的总配额：', // cd8e0b7a
    'transfer.poolLine': '{kind}：已用 {used} + 新增 {adds}，总配额 {limit}', // 0431f1fd
    'transfer.pool.domains': '域名', // ced67718
    'transfer.pool.databases': '数据库', // 61d2afe2
    'transfer.pool.mailboxes': '邮箱', // b23105d5
    'transfer.pool.disk': '磁盘空间（MB）', // 4aef0570
    'transfer.credentials': '原所有者知道的密码、密钥和 VPN 设备在更改之前仍然有效。新所有者应在转让后更改它们。', // 8b85a8e8
    'transfer.pendingVpn': '仍有{n}台 VPN 设备正在签发；转让后，原所有者无法完成其下载。', // 4e23aedb
    'transfer.fromLeft': '此后 {owner} 将没有任何订阅。', // 4eed4f3b
    'transfer.receiverMany': '此后 {owner} 将有{n}个订阅。', // 78afd741
    'transfer.installedUnknown': '刚才无法读取已安装的软件，因此将关闭项目的列表可能不完整。', // a59ebe2e
    'transfer.blocked': '无法开始此转让。未更改任何内容。', // 8532ee70
    'transfer.permission.dns_edit': 'DNS 记录编辑', // 80042511
    'transfer.permission.dnssec': 'DNSSEC', // 37eafaf7
    'transfer.permission.mail': '邮件', // 07ed6ccf
    'transfer.permission.databases': '数据库', // 61d2afe2
    'transfer.permission.cron': '计划任务', // 21c4a0a3
    'transfer.permission.file_manager': '文件管理器', // 8106f6bc
    'transfer.permission.backups': '备份', // 3334fee2
    'transfer.permission.ssl_acme': '免费证书（ACME）', // 3372c7cf
    'transfer.permission.ssl_custom': '上传您自己的证书', // 6bc612ff
    'transfer.permission.site_protect_redirects': '受保护的文件夹和重定向', // 1523f2eb
    'transfer.permission.site_proxy': '反向代理网站类型', // 0e4ff72b
    'transfer.permission.app_installer': '应用安装程序', // f5000e09
    'transfer.permission.vpn': 'VPN', // 2762a067
    'transfer.permission.team_members': '附加用户', // 39688adc
    'transfer.permission.file_access': '文件访问（FTP 和 SFTP）', // 5eb8c787
    'transfer.permission.ssh': 'SSH（命令行）', // 65df15da
    'transfer.permission.wordpress_tools': 'WordPress 工具', // 61d63075
    'transfer.permission.malware_scan': '恶意软件扫描结果', // 1dabfc40
    'transfer.permission.remote_backup_destinations': '自有远程备份目标', // bca89101
    'transfer.permission.service_apps': 'AI 与自动化应用', // 5c61d4e5
    'transfer.permission.program_apps': '上传的程序', // 699104e5
    'transfer.permission.python_apps': 'Python 应用', // cc14455e
    'transfer.permission.program_jit': '运行时编译代码的上传程序', // 2ee0af7f
    'transfer.item.acme': '来自 {provider} 的证书', // 0c8bb4d5
    'transfer.requests.title': '转让请求', // 57b85433
    'transfer.requests.desc': '客户请求转让订阅；由您批准或拒绝。批准之前不会有任何变动。', // df138457
    'transfer.requests.checking': '正在读取转让请求…', // 404fc1c6
    'transfer.requests.unknown': '无法读取转让请求。未更改任何内容。请重试。', // aba46139
    'transfer.requests.line': '{customer} 请求转让“{name}”', // 5573d37b
    'transfer.requests.to': '指定的接收者：{name}', // 8c74e789
    'transfer.requests.note': '备注：{note}', // fde7554e
    'transfer.requests.approve': '查看并批准', // 29bbb355
    'transfer.requests.reject': '拒绝', // ab604a36
    'transfer.requests.rejectReason': '原因（客户可以看到）', // 80993f77
    'transfer.requests.rejectConfirm': '拒绝请求', // e48a4f79
    'transfer.requests.rejected': '请求已拒绝。客户可以看到。', // 81acb59a
    'transfer.requests.adminDecides': '此项由管理员决定。', // 4c61906f
    'transfer.received': '订阅“{name}”已由 {from} 转让给您。', // dc0b717b
    'transfer.decided.completed': '您关于“{name}”的请求已获批准：它现在属于 {to}。', // bd99f3c6
    'transfer.decided.rejected': '您关于“{name}”的请求被拒绝。', // 652619a7
    'transfer.decided.reason': '原因：{reason}', // ae08e67f
    'transfer.seen': '确定', // 565339bc
    'transfer.ask.title': '转让给其他所有者', // d9b6f2b6
    'transfer.ask.desc': '您不能自行转让订阅。请发送请求；由您的服务商或管理员批准或拒绝，在此之前不会有任何变动。', // b66ee409
    'transfer.ask.open': '请求转让', // b9ef266f
    'transfer.ask.to': '由谁接收（用户名，可选）', // 47fd0a82
    'transfer.ask.note': '备注（可选）', // f9b73e1a
    'transfer.ask.send': '发送请求', // 9d2a6c77
    'transfer.ask.sent': '请求已发送。处理结果会显示在这里。', // 2454693b
    'transfer.ask.waiting': '自 {date} 起等待决定。尚无任何变动。', // 4361204b
    'transfer.ask.withdraw': '撤回', // 164546a9
    'transfer.ask.withdrawn': '请求已撤回。', // 8bf86c14
    'transfer.ask.unknown': '无法读取您的转让请求。未更改任何内容。请重试。', // 7ec41899
    'transfer.ask.resultUnknown': '没有收到响应，因此尚不清楚请求是否已发送。请再次点击“发送请求”：同一请求绝不会保存两次。', // e6b51977
    'err.TRANSFER_NOT_ALLOWED': '您不能转让此订阅。只有管理员，或双方客户共同的代理商，才能转让。', // 55976912
    'err.TRANSFER_REQUEST_ONLY': '客户不能自行转让订阅。请从“我的账户”发送转让请求；由您的服务商或管理员批准。', // 92527efd
    'err.TRANSFER_NEEDS_ADMINISTRATOR': '您只能在自己的客户之间转让订阅。请选择其中一位，或请管理员进行此转让。', // 2bc362ab
    'err.TRANSFER_RECEIVER_INVALID': '此账户不能接收订阅：它必须是有效的客户或代理商账户，不能是附加用户。请选择其他账户，或先重新启用此账户。', // 033f86c5
    'err.TRANSFER_SAME_OWNER': '此账户已经拥有该订阅。请选择其他新所有者。', // 1aa86062
    'err.TRANSFER_ADMIN_WORKSPACE': '管理员自己的工作区始终归管理员所有。您可以改为将其域名转到其他订阅。', // 1439fbae
    'err.TRANSFER_RIGHTS_OUTSIDE_RECEIVER': '该订阅拥有接收方代理商没有的权限，因此无法转让给它。解决办法：由管理员将列出的项目添加到该代理商的权限中；或先收窄该订阅（仅当其实际使用量能够容纳时才可行）；或保留在原处。', // 258e48a7
    'err.TRANSFER_POOL_EXCEEDED': '该订阅的实际使用量超出接收方代理商总配额的剩余空间。解决办法：由管理员为该代理商提供更大的总配额；或移除该订阅不再需要的内容；或保留在原处。', // e6df3973
    'err.TRANSFER_NAME_OVERLAP': '此订阅的某个名称与其他账户持有的名称或此服务器自留的名称相同，或是其上级或下级，因此接收账户不能持有它。未更改任何内容。解决办法：移走或移除列出的名称；或将订阅保留在原处。管理员可以看到具体是哪些名称。', // 283b6d9a
    'err.TRANSFER_CONFIRM': '请查看会更改哪些内容，然后确认转让。', // 87b2b967
    'err.TRANSFER_STALE': '在您查看之后，该订阅更换了所有者。未更改任何内容。请重新查看转让内容。', // 541baf76
    'err.TRANSFER_REQUEST_ID_REUSED': '此请求已用于另一项更改。未更改任何内容。请重新打开转让。', // 4e90e99a
    'err.TRANSFER_REQUEST_ID_INVALID': '无法识别该请求。未更改任何内容。请重新打开转让。', // 3c6b554c
    'err.TRANSFER_REQUEST_OPEN': '此订阅已有一个待处理的转让请求。请等待决定，或撤回后发送新请求。', // f89dd53d
    'err.TRANSFER_REQUEST_CLOSED': '此请求已有决定或已撤回。未更改任何内容。', // 407971cd
    'err.PANEL_UPDATE_SITE_MOVE_RUNNING': '有网站正在纳入限制，或其计划任务正在更改，因此未开始更新：更新会在中途停止面板的 Agent。请等待其完成，然后重新开始更新。', // 045cab5c
    'err.PANEL_UPDATE_SITE_AUTO_MOVE_RUNNING': '有一个网站正在纳入限制，因此未开始更新：更新会在中途停止面板的 Agent。该操作大约在12分钟内结束，在此期间面板不会处理其他网站。请届时重新开始更新。', // 226f7cf3
    'err.PANEL_UPDATE_START_REFUSED': '此服务器上的更新服务没有接受此更新，因此没有启动任何操作。如果正在进行另一项更新（例如从其他浏览器启动的更新），请等待其完成。然后重新检查更新并开始更新；如果再次被拒绝，管理员可在面板日志中查看原因（sudo journalctl -u celikpanel-panel）。', // f3295d19
    'err.PANEL_UPDATE_STATUS_UNAVAILABLE': '服务器无法检查此更新请求是否已存在：其更新服务无法读取自己的记录。目前没有任何已知的操作启动。此页面会继续读取此请求的状态，并在这里显示结果；在此期间请勿启动其他更新。如果几分钟后仍是如此，管理员可在面板日志中查看原因（sudo journalctl -u celikpanel-panel）。', // a5c8e454
    'err.PANEL_UPDATE_STATUS_UNAVAILABLE.checked': '服务器起初无法检查此更新请求是否已存在；之后已确认没有为它启动任何操作，且它以后也不会启动。请重新开始更新。如果仍得到相同的结果，管理员可在面板日志中查看原因（sudo journalctl -u celikpanel-panel）。', // a2f4a0c1
    'err.PANEL_UPDATE_STATUS_UNAVAILABLE.reading': '服务器刚才无法读取此更新请求的状态：其更新服务无法读取自己的记录。此页面会继续读取，并在这里显示结果；在此期间请勿启动其他更新。如果几分钟后仍是如此，管理员可在面板日志中查看原因（sudo journalctl -u celikpanel-panel）。', // e690a145
    'err.PANEL_UPDATE_INVALID_REQUEST': '面板无法读取此更新请求，因此没有启动任何操作。请重新加载此页面，重新检查更新，然后开始更新。', // 55c72933
    'err.PANEL_UPDATE_INVALID_CONFIRMATION': '此页面请求的更新与面板找到的更新不完全一致，或者此页面读取之后面板发生了变化，因此没有启动任何操作。请重新检查更新，然后开始更新。', // 522e780f
    'err.PANEL_UPDATE_REQUEST_CONFLICT': '此更新请求的标识已属于此服务器上的另一项更新，因此没有启动任何新操作。请重新检查更新，然后开始更新；页面会为此创建新的请求。', // 7e24a75f
    'err.PANEL_UPDATE_AGENT_UNAVAILABLE': '面板无法连接到此服务器上的更新服务（CelikPanel 的 Agent）。如果当时正在启动更新，尚不清楚它是否已开始：此页面会继续读取其状态，并在这里显示结果。否则请一分钟后重新检查。如果仍是如此，管理员可查看 Agent 日志（sudo journalctl -u celikpanel-agent）。', // bf4c1853
    'err.PANEL_UPDATE_TIMEOUT': '此服务器上的面板更新服务（CelikPanel 的 Agent）没有及时响应。如果当时正在启动更新，尚不清楚它是否已开始：此页面会继续读取其状态，并在这里显示结果。否则请一分钟后重新检查。如果仍是如此，管理员可查看 Agent 日志（sudo journalctl -u celikpanel-agent）。', // 15d0a3bd
    'err.PANEL_UPDATE_HOST_STARTING': '此服务器尚未完成启动（systemd 仍报告正在启动），因此无法检查或开始更新；未更改任何内容。启动期间无需任何人处理：启动完成后，请再次点击“检查更新”。如果仍是如此，请由服务器管理员在服务器上运行 systemctl list-jobs，查看系统启动在等待什么。', // 03d7ab48
    'err.PANEL_UPDATE_HOST_STARTING.host_boot_cycle': '此服务器尚未完成启动：本次系统启动时，systemd 为打破启动顺序循环而放弃启动 {units}，因此在服务器完成启动之前无法检查或开始更新；未更改任何内容。如果几分钟内没有自动完成，请由服务器管理员在服务器上运行：{command}。然后再次点击“检查更新”。', // fdd623fb
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE': '此服务器没有得到版本服务器（celikpanel.net）的响应，因此尚不清楚是否有更新的版本。未更改任何内容。请检查服务器的网络连接和名称解析（DNS）；检查会自动重新运行，您也可以点击“检查更新”。', // 91ac24f9
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE.name_not_resolved': '此服务器无法解析版本服务器（celikpanel.net）的名称，因此无法检查是否有更新的版本。未更改任何内容，更新的信任也不受影响。请检查服务器的名称解析（DNS）和网络连接；检查会自动重新运行，您也可以在恢复正常后点击“检查更新”。', // a5f3289a
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE.unreachable': '此服务器无法连接到版本服务器（celikpanel.net）：连接被拒绝，或没有及时收到响应。尚不清楚是否有更新的版本；未更改任何内容。请检查服务器的网络连接及其前方的防火墙；检查会自动重新运行，您也可以点击“检查更新”。', // 0695ea71
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE.tls_failed': '此服务器已连接到版本服务器（celikpanel.net），但安全连接失败，因此没有采用任何响应。未更改任何内容。请检查服务器的日期和时间是否正确，以及其网络中是否有设备拦截安全连接；检查会自动重新运行，您也可以点击“检查更新”。', // 8a88936a
    'err.PANEL_UPDATE_RELEASE_UNREACHABLE.server_error': '版本服务器（celikpanel.net）返回了错误或没有可用的版本，因此尚不清楚是否有更新的版本。未更改任何内容，此服务器上也无需任何操作：检查会自动重新运行，您也可以稍后点击“检查更新”。', // a65572b1
    'panelUpdate.discoveryReason.release_unverified': '无法从版本服务器（celikpanel.net）获得经过验证的响应', // 30e41b69
    'panelUpdate.discoveryReason.timeout': '检查没有及时完成，因此结果尚不清楚', // a29f4c1a
    'panelUpdate.discoveryReason.not_supported': '此面板及其 Agent 在当前安装状态下无法使用签名更新', // 402a585e
    'panelUpdate.discoveryReason.identity_mismatch': 'Agent 报告的运行版本与面板不同', // 26e1de62
    'panelUpdate.discoveryReason.invalid_answer': '响应不是适用于此服务器的有效签名版本', // 611a1f7e
    'panelUpdate.discoveryReason.agent_unavailable': '面板的 Agent 没有响应', // 9e7aeeda
    'panelUpdate.discoveryReason.release_name_unresolved': '此服务器无法解析版本服务器（celikpanel.net）的名称；请检查其名称解析（DNS）', // 159ec61e
    'panelUpdate.discoveryReason.release_unreachable': '此服务器无法连接到版本服务器（celikpanel.net）；请检查其网络连接', // fe8f1bc1
    'panelUpdate.discoveryReason.release_tls_failed': '与版本服务器（celikpanel.net）的安全连接失败；请检查服务器的日期和时间', // bbcb4b93
    'panelUpdate.discoveryReason.release_server_error': '版本服务器（celikpanel.net）返回了错误；此服务器上无需任何操作', // 2d8ad434
    'panelUpdate.discoveryReason.update_active': '当时正在进行更新', // 8f5bdaa6
    'panelUpdate.discoveryReason.server_busy': '当时服务器上正在进行另一项更改', // 00418e64
    'panelUpdate.discoveryReason.setup_running': '当时服务器设置正在更改服务器', // 6a133e7e
    'panelUpdate.discoveryReason.state_unverified': '无法读取服务器的更改状态', // 44a265a4
    'panelUpdate.discoveryReason.unknown': '结果尚不清楚', // e1388c51
    'lane.title.enable': '对 {component} 使用 {name}？', // 401c5722
    'lane.title.complete': '补全 {name} 的设置？', // 1e00cf5c
    'lane.checking': '正在读取启用时会写入的内容…', // 114841c1
    'lane.unknown': '无法读取启用时会写入的内容，因此目前无法确认。未更改任何内容。请重试。', // 8bc13b7f
    'lane.none': '此组件在此服务器上没有厂商软件源。', // 524c1160
    'lane.intro.fresh': '默认情况下，此服务器只使用操作系统自己的软件包，并由操作系统打补丁。{name} 会增加操作系统未提供的 {component} 版本：这些版本由 {name} 而不是操作系统构建和打补丁。CelikPanel 只会在一次操作中连同以下三个步骤一起启用它，因此它绝不会处于未限定或没有安全更新的状态。现在不会安装任何软件包。', // 59ac9db3
    'lane.intro.enabled': '{name} 已在此服务器上启用。只有完成以下全部三个步骤，厂商软件源才是安全的。CelikPanel 会一次性写入缺少的步骤，不会更改已就位的内容。现在不会安装、移除或更改任何软件包。', // d45b0a4d
    'lane.step.repository.todo': '添加软件源：使用以下软件源条目，只信任其已固定的签名密钥。', // 69e95fd4
    'lane.step.repository.done': '软件源已启用。', // 36d0ac2a
    'lane.step.confinement.todo': '将其限定于 {component}：按照以下规则，无论通过 CelikPanel 还是您自己运行 apt upgrade，它都只提供发行版未提供的内容，绝不会替换发行版的软件包。', // 246e438a
    'lane.step.confinement.done': '已限定于 {component}。', // dc6507fb
    'lane.step.updates.todo': '将其来源 {origin} 添加到操作系统的自动更新中，这样它的软件包会像发行版的软件包一样获得安全更新，即使没有 CelikPanel 也是如此。', // 2d45c561
    'lane.step.updates.done': '其来源 {origin} 已在操作系统的自动更新中。', // 9d423fe5
    'lane.owner.owner_rule': '您自己的首选项文件已为此软件源设定规则（{detail}）。CelikPanel 保持其原样。', // 7473b68f
    'lane.owner.edited': '规则文件 {path} 已在服务器上被更改。CelikPanel 保持其原样，也不检查它现在允许什么。', // a663885b
    'lane.intro.owner': '{name} 是您自行添加的（{detail}）。CelikPanel 不会为它添加第二个来源：同一地址有两个来源会使 apt 拒绝所有更新。对于您的来源，CelikPanel 只提供以下步骤；现在不会安装任何内容。', // f3fa7a82
    'lane.owner.owner_source': '您自己为此软件源添加的来源：{detail}。CelikPanel 将其保留为唯一来源，不会另外添加。', // 66052995
    'lane.owner.owner_config': '您自己的自动更新配置已涵盖其来源 {origin}。', // 43a4242b
    'lane.blocked.automatic_off': '此服务器上操作系统的自动更新已停用，因此该软件源的软件包不会获得安全更新。请由服务器管理员先启用自动更新（sudo dpkg-reconfigure -plow unattended-upgrades，它会在终端中询问一个问题），然后重新打开此处。或者自行添加该软件源：CelikPanel 会将其显示为您自己的软件源，且不会自动打补丁。', // e90d4405
    'lane.blocked.automatic_not_installed': '未安装操作系统的自动更新（unattended-upgrades），因此该软件源的软件包不会获得安全更新。请用以下命令安装（它会询问一个问题），然后重新打开此处。或者自行添加该软件源：CelikPanel 会将其显示为您自己的软件源，且不会自动打补丁。', // 782b5e50
    'lane.blocked.drop_in_edited': '{path} 已在服务器上被更改，因此 CelikPanel 不会重写它。请由服务器管理员在其 Unattended-Upgrade::Origins-Pattern 块中添加这一行：{detail} 然后重新打开此处。', // e5766015
    'lane.blocked.automatic_timer_off': '运行操作系统自动更新的定时器（{detail}）已停用或已屏蔽，因此该软件源的软件包不会获得安全更新。请由服务器管理员先启用它（sudo systemctl unmask apt-daily-upgrade.timer，然后 sudo systemctl enable --now apt-daily-upgrade.timer），再重新打开此处。或者自行添加该软件源：CelikPanel 会将其显示为您自己的软件源，且不会自动打补丁。', // 85c2fe3c
    'lane.blocked.automatic_unknown': '无法读取运行自动更新的定时器（{detail}）是否已启用，因此 CelikPanel 不会假定它已启用。不会写入任何内容。请重试（sudo systemctl status apt-daily-upgrade.timer）。', // 545fd95c
    'lane.blocked.duplicate_source': '此地址有两个来源：CelikPanel 的 {path} 和您自己的 {detail}。如果密钥不同，apt 会拒绝所有更新。请由服务器管理员移除其中一个（sudo rm <文件> 和 sudo apt-get update），然后重新打开此处；CelikPanel 不会移除任何一个。', // e60f7566
    'lane.blocked.origin_mismatch': '该软件源的软件包列表所示来源为 {detail}，而不是 {origin}，因此 CelikPanel 不会将其添加到自动更新中。不会写入任何内容。请由服务器管理员在服务器上检查此软件源的条目。', // eacee08c
    'lane.blocked.apt_config_unreadable': '无法读取 apt-config（{detail}），因此尚不清楚自动更新是否涵盖它。不会写入任何内容。请重试。', // 89db8acd
    'lane.blocked.lists_unreadable': '无法读取其软件包列表，因此无法计算限定规则。请由服务器管理员运行 sudo apt-get update，然后重新打开此处。', // 9e8002cc
    'lane.blocked.unknown': '目前无法写入此步骤。不会写入任何内容。请重试。', // cc53dd89
    'lane.kept': '已从该软件源安装，并按规则继续跟随该软件源：{names}。', // 7f0fb936
    'lane.after': '客户绝不能启用软件源。以后停用它不会移除任何内容：从中安装的软件包会保留，并标记为不再更新。', // 91f37fae
    'lane.afterTools': 'phpMyAdmin、phpPgAdmin 和网页邮箱继续使用发行版的 PHP；新版本供选择它们的网站使用。', // 8c5ea062
    'lane.notReady.blocked': '在上方受阻的步骤解决之前，无法写入此步骤。', // b366c005
    'lane.notReady.nothing': '一切均已就位；没有需要写入的内容。', // 7d26a277
    'lane.planSha': '方案 SHA-256 {sha}', // 7c940f76
    'lane.confirm.enable': '连同限定和更新一起启用', // 1c950d1c
    'lane.confirm.complete': '写入缺少的步骤', // 0c047ebd
    'lane.done.enabled': '{name} 已启用、已限定，并已加入自动更新。', // 45225662
    'lane.done.completed': '{name} 缺少的步骤已写入。', // 9de05e93
    'lane.done.notEffective': '已写入，但 apt-config 尚未在自动更新中显示该来源。安全更新卡片会说明它读取到的内容。', // 1576f8c4
    'lane.code.LANE_PLAN_CHANGED': '未写入任何内容：方案在显示之后发生了变化。已重新读取；请检查后重新确认。', // 97e54252
    'lane.code.LANE_BLOCKED': '未写入任何内容：有一个步骤受阻。方案会说明是哪一步以及该怎么做。', // 76836a34
    'lane.code.LANE_KEY_UNTRUSTED': '未写入任何内容：该软件源的签名密钥与 CelikPanel 为其固定的密钥不符。请稍后重试；如果仍是如此，说明厂商已更换密钥，CelikPanel 需要包含新密钥的更新。', // 2961d02e
    'lane.code.LANE_ENABLE_FAILED': '没有保留任何已启用的内容：{reason} 此操作已写入的内容均已撤销。请重试。', // 5e52980a
    'lane.code.LANE_PARTIAL': '已写入：{completed}。其余未写入：{reason} 请再次点击该按钮以完成。', // 84d7999b
    'lane.code.LANE_INVALID': '未写入：{reason}', // 3ea6e02f
    'lane.code.LANE_UNSUPPORTED': '厂商软件源需要此服务器使用 Debian 或 Ubuntu 的 apt。', // b59f13c5
    'lane.code.LANE_RESULT_UNKNOWN': '没有收到响应，因此尚不清楚是否已写入。系统会重新读取方案并显示服务器上的实际内容；不会再次发送任何内容。', // bfe75620
    'lane.stepName.repository': '软件源', // 60b3b03f
    'lane.stepName.confinement': '限定', // 810ef6af
    'lane.stepName.updates': '自动更新', // 61cae2ab
    'lane.default.title': '{component}：操作系统的软件包', // 20c577be
    'lane.default.body': '{component} 来自此服务器的操作系统，并由其打补丁。操作系统未提供的版本来自 {name}；这由管理员在了解情况后自行选择，且只能连同限定和自动更新一起启用。客户无法启用它。', // dc39bed0
    'lane.default.left': '在 {date} 停用之前从 {name} 安装，且不再更新：{names}。它们会继续运行；请移除它们，或重新启用 {name}。', // cea4a22f
    'lane.default.ownerSource': '{name} 是您自行添加的（{files}）。它归您所有：CelikPanel 不会添加第二个来源。仍缺少：{steps}。在此之前，直接运行 apt upgrade 可能会用它的构建版本替换发行版的软件包，操作系统也不会自动为它们打补丁。“补全…”会准确显示将写入的内容。', // bf277e16
    'lane.default.ownerSourceDone': '{name} 是您自行添加的（{files}）；它已限定，并已加入操作系统的自动更新。', // d97cd42e
    'lane.default.enable': '使用 {name}…', // fb4f8552
    'lane.card.missing': '安全使用厂商软件源还缺少：{steps}。“补全…”会准确显示将写入的内容。', // 531fbf8d
    'lane.card.blocked': '有一个步骤目前无法写入。“补全…”会说明原因以及服务器管理员该怎么做。', // ee0374a7
    'lane.card.complete': '补全…', // bdf1a219
    'lane.card.notConfined': '未限定：直接运行 apt upgrade 可能会用此软件源的构建版本替换发行版的软件包。', // 15441f3e
    'lane.card.refreshKey': '获取其当前密钥…', // d0696579
    'lane.card.refreshKeyAsk': '从厂商获取 {name} 的当前签名密钥？只有当它就是 CelikPanel 为此软件源固定的密钥时，CelikPanel 才会接受；软件源条目、限定和自动更新保持不变。', // d5941a6c
    'lane.card.refreshKeyDone': '已重新读取密钥。', // aba9da1f
    'lane.key.expiredFile': '其密钥文件中最新的签名显示该密钥已于 {date} 过期，但 apt 尚未报告拒绝此软件源。一旦 apt 拒绝，其软件包将停止更新。请获取其当前密钥：厂商通常会发布有效期更长的密钥。', // e9eba6bf
    'lane.locked.title': '来自 {repo} 的更多版本', // db72acfc
    'lane.locked.why': '这些版本来自 {repo}，而不是 {os}：由 {repo} 而不是 {os} 构建和打补丁。在服务器管理员连同限定和自动更新一起启用 {repo} 之前，它们保持锁定。', // 90af76ef
    'lane.locked.whyNoOS': '这些版本来自 {repo}，而不是此服务器的操作系统：由 {repo} 构建和打补丁。在服务器管理员连同限定和自动更新一起启用 {repo} 之前，它们保持锁定。', // a45db073
    'lane.locked.hint': '已锁定：来自 {repo}，而不是操作系统', // e71e41c6
    'lane.locked.enable': '使用 {repo}…', // 9811ae98
    'lane.noLonger': '不再更新', // 487a120c
    'lane.noLongerHint': '从 {repo} 安装，该软件源已于 {date} 停用：不再有任何更新。它会继续运行。请移除它，或重新启用 {repo}。', // 8259bf87
    'lane.tested': '已测试', // c29a4b42
    'lane.testedHint': '已在 {os} 上随此 CelikPanel 版本测试。', // 43dbdb85
    'lane.notTested': '未测试', // 45b162d4
    'lane.notTestedHint': '可以安装；未在 {os} 上随此 CelikPanel 版本测试。', // 7f44a08b
    'lane.tools.vendor': '来自 {repo}：供网站使用', // 7d4eb249
    'lane.tools.vendorHint': '此版本来自 {repo}，而不是发行版。面板自己的工具默认继续使用发行版的 PHP；只有在确有理由时才选择它。', // f7990eed
    'lane.updates.fix': '补全 {name}…', // e8988832
    'lane.updates.fixHint': '先显示缺少的内容（限定，以及将来源加入自动更新），然后写入。', // c977d10d
    'lane.archOnly': 'Arch Linux：只提供官方软件源中的当前版本；没有厂商软件源，也不能选择版本。', // 7d0eb546
    'vpn.reach': 'VPN 将您设备的流量传送到互联网。您的设备无法通过它访问此服务器的专用网络、云服务商的元数据服务或其他账户的 VPN 设备。此服务器自己的网站和邮件仍可访问。', // b2313a22
    'dashboard.audit.action.vpn.forward_filter.applied': '为 VPN 添加了限制：其设备只能访问互联网', // 65c55101
    'pnow.vpn_forward.part.config': 'VPN 的配置文件 /etc/wireguard/wg0.conf', // 3cfd4d5a
    'pnow.vpn_forward.part.table': '服务器上 VPN 的规则表', // e2af454a
    'pnow.vpn_forward.part.unknown': 'VPN 的配置或其规则表', // 2194d097
    'pnow.vpn_forward.reason.read': '无法读取 VPN 的配置文件', // 00b86d7d
    'pnow.vpn_forward.reason.interface': '无法检查 VPN 的网络接口', // 5b846b29
    'pnow.vpn_forward.reason.table': '无法读取服务器上的 VPN 规则', // 58e8e578
    'pnow.vpn_forward.reason.apply': '服务器没有接受新规则', // 3f0c017b
    'pnow.vpn_forward.reason.verify': '重新读取时没有找到新规则', // fd8591e8
    'pnow.vpn_forward.reason.write': '无法写入 VPN 的配置文件', // b0ce5bbd
    'pnow.vpn_forward.reason.record': 'CelikPanel 无法在此服务器上保存关于限制所用行的记录（磁盘空间已满，或无法写入 Agent 的专用状态文件夹）', // 70bcf49b
    'pnow.vpn_forward.reason.unknown': '未记录原因', // ac71e06b
    'pnow.vpn_forward.detail': ' 供管理员参考的技术细节：{detail}', // 143ceee0
    'pnow.vpn_forward_owner_changed.title': 'VPN 尚未限制其设备', // 8d65e1f1
    'pnow.vpn_forward_owner_changed.body': '{other} 已在服务器上被更改，因此 CelikPanel 没有改动它。在限制就位之前，连接到此服务器 VPN 的设备可以访问其专用网络、服务商的内部服务（包括 169.254.169.254）和其他账户的设备，此服务器上的程序也可以向这些设备发起连接。如果尚未添加，请由服务器所有者在 /etc/wireguard/wg0.conf 的 [Interface] 下、紧接包含 masquerade 的 PostUp 行之后添加这一行：{domain} 然后由所有者用 sudo systemctl restart wg-quick@wg0 重启 VPN：已连接的设备会断开隧道几秒钟，然后自动重新连接。限制既在运行又写入文件后，此行会自动消失。{detail}', // e89f8fed
    'pnow.vpn_forward_owner_changed.body_noline': '{other} 已在服务器上被更改，因此 CelikPanel 没有改动它。在限制就位之前，连接到此服务器 VPN 的设备可以访问其专用网络、服务商的内部服务（包括 169.254.169.254）和其他账户的设备，此服务器上的程序也可以向这些设备发起连接。CelikPanel 无法判断 VPN 的流量经由哪个网络接口离开，因此暂时无法给出要添加的行；它会在下次启动时重新检查。{detail}', // c87e82da
    'pnow.vpn_forward_owner_changed.body_permissions': 'VPN 的配置文件 /etc/wireguard/wg0.conf 或其文件夹不再具有 CelikPanel 设置的所有者和文件权限（所有者 root；文件为 0600，文件夹为 0700），因此 CelikPanel 没有读取它。在限制就位之前，连接到此服务器 VPN 的设备可以访问其专用网络、服务商的内部服务和其他账户的设备，此服务器上的程序也可以向这些设备发起连接。如果服务器所有者并非有意更改，可用以下命令恢复原状：sudo chown root:root /etc/wireguard /etc/wireguard/wg0.conf、sudo chmod 700 /etc/wireguard 和 sudo chmod 600 /etc/wireguard/wg0.conf；CelikPanel 会在下次启动时重新检查。{detail}', // 69cd311f
    'pnow.vpn_forward_owner_changed.title_live': 'VPN 正在运行的规则已在服务器上被更改', // a9ccd0e2
    'pnow.vpn_forward_owner_changed.body_live': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 VPN 当前运行的规则已在服务器上被更改，因此 CelikPanel 没有改动它们。连接到此服务器 VPN 的设备可能不受限制：它们可能会访问其专用网络、服务商的内部服务和其他账户的设备。由服务器所有者决定如何处理。即使是有意保留的更改，也只能维持到 VPN 重启为止。要恢复 CelikPanel 的规则，请由管理员用 sudo systemctl restart wg-quick@wg0 重启 VPN：这会丢弃该更改，已连接的设备会断开隧道几秒钟，然后自动重新连接。CelikPanel 不会重启或重写任何内容。CelikPanel 的规则重新运行后，此行会自动消失。{detail}', // ff43b5ae
    'pnow.vpn_forward_owner_changed.action': '打开 VPN', // 92050bb2
    'pnow.vpn_forward_removed.title': '限制 VPN 设备的行已被移除', // f9563f9b
    'pnow.vpn_forward_removed.body': 'CelikPanel 曾将限制所用的行添加到 /etc/wireguard/wg0.conf，但该行已不在其中。CelikPanel 不会将其放回：此文件由服务器所有者决定。VPN 在没有该行的情况下重启后，连接到此服务器 VPN 的设备将再次可以访问其专用网络、服务商的内部服务（包括 169.254.169.254）和其他账户的设备，此服务器上的程序也可以向这些设备发起连接。要重新启用限制，请由服务器所有者在 [Interface] 下、紧接包含 masquerade 的 PostUp 行之后添加这一行：{domain} 然后运行 sudo systemctl restart wg-quick@wg0：已连接的设备会断开隧道几秒钟，然后自动重新连接。限制既在运行又写入文件后，此行会自动消失。', // 3e9a4c46
    'pnow.vpn_forward_removed.action': '打开 VPN', // 92050bb2
    'pnow.vpn_forward_failed.title': '限制 VPN 设备的操作未完成', // 7f958922
    'pnow.vpn_forward_failed.body': 'CelikPanel 未能完成为此服务器的 VPN 添加限制：{other}。VPN 继续运行，没有设备断开连接。在限制就位之前，其设备可能会访问其专用网络、服务商的内部服务和其他账户的设备，此服务器上的程序也可能向这些设备发起连接。CelikPanel 会在下次启动时重试。要立即添加限制，请由管理员将这一行放到 /etc/wireguard/wg0.conf 的 [Interface] 下、紧接包含 masquerade 的 PostUp 行之后：{domain} 然后运行 sudo systemctl restart wg-quick@wg0：已连接的设备会断开隧道几秒钟，然后自动重新连接。限制既在运行又写入文件后，此行会自动消失。{detail}', // 63d3e7bb
    'pnow.vpn_forward_failed.body_noline': 'CelikPanel 未能完成为此服务器的 VPN 添加限制：{other}。VPN 继续运行，没有设备断开连接。在限制就位之前，其设备可能会访问其专用网络、服务商的内部服务和其他账户的设备，此服务器上的程序也可能向这些设备发起连接。CelikPanel 会在下次启动时重试，并在能够读取 VPN 的配置后给出要添加的行。{detail}', // a100c9e8
    'pnow.vpn_forward_failed.body_restarting': 'CelikPanel 添加限制时 VPN 正在重启，因此结果尚不清楚。CelikPanel 会在几分钟后以及下次启动时重试；现在无需任何操作。在限制就位之前，连接到此服务器 VPN 的设备可能会访问其专用网络、服务商的内部服务和其他账户的设备。', // 5c949dc1
    'pnow.vpn_forward_failed.action': '打开 VPN', // 92050bb2
    'pnow.vpn_forward_unloaded.title': 'VPN 的规则未载入', // d244b594
    'pnow.vpn_forward_unloaded.body': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。请由管理员重启 VPN 以立即载入规则：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。限制既在运行又写入文件后，此行会自动消失。', // ee05e3ac
    'pnow.vpn_forward_unloaded.action': '打开 VPN', // 92050bb2
    'pnow.vpn_forward_unknown.title': '尚无法检查 VPN 是否限制其设备', // 5c8e5b8a
    'pnow.vpn_forward_unknown.body': '服务器一直繁忙，或 CelikPanel 的 Agent 没有响应，因此 CelikPanel 启动后无法检查 VPN 的限制。读取结果显示，限制并非既在运行又写入配置文件，因此连接到此服务器 VPN 的设备可能会访问其专用网络、服务商的内部服务和其他账户的设备。面板下次启动时会重试。要立即添加限制，如果该行尚不存在，请由管理员将其放到 /etc/wireguard/wg0.conf 的 [Interface] 下、紧接包含 masquerade 的 PostUp 行之后：{domain} 然后运行 sudo systemctl restart wg-quick@wg0：已连接的设备会断开隧道几秒钟，然后自动重新连接。限制既在运行又写入文件后，此行会自动消失。', // 05581657
    'pnow.vpn_forward_unknown.body_noline': '服务器一直繁忙，或 CelikPanel 的 Agent 没有响应，因此 CelikPanel 启动后无法检查 VPN 的限制。读取结果显示，限制并非既在运行又写入配置文件，因此连接到此服务器 VPN 的设备可能会访问其专用网络、服务商的内部服务和其他账户的设备。面板下次启动时会重试。', // ab4fc941
    'pnow.vpn_forward_unknown.body_record': 'CelikPanel 的 Agent 无法读取它在此服务器上关于限制所用行的记录，因此无法分辨该行是被服务器所有者移除，还是从未写入，它未更改任何内容。在限制就位之前，连接到此服务器 VPN 的设备可能会访问其专用网络、服务商的内部服务和其他账户的设备。请由管理员将下方所列文件的所有者恢复为 root、文件权限恢复为 0600；如果文件已损坏，请将其删除，之后 CelikPanel 会在下次启动时补上缺少的行。CelikPanel 会在下次启动时重新检查。{detail}', // a9760121
    'pnow.vpn_forward_unknown.action': '打开 VPN', // 92050bb2
    'pnow.vpn_forward_unloaded.body_guard_on': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。CelikPanel 的守护程序会在大约半分钟内根据该文件中的行自动恢复规则；无需任何操作。如果几分钟后此行仍在，请由管理员重启 VPN：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。限制既在运行又写入文件后，此行会自动消失。', // 2a8f2364
    'pnow.vpn_forward_unloaded.body_guard_could_not': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。CelikPanel 在此服务器上的守护程序尝试恢复规则但未能成功，或无法读取规则。请由管理员重启 VPN：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。原因见守护程序的日志：sudo journalctl -u celikpanel-vpn-guard。限制既在运行又写入文件后，此行会自动消失。', // aa22b8a9
    'pnow.vpn_forward_unloaded.body_guard_left': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。CelikPanel 的守护程序保持规则原样：该文件中的行与 CelikPanel 为此服务器的互联网接口写入的行不完全一致，或者 VPN 的规则只载入了一部分。重启 VPN 会按文件现状运行：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。守护程序发现的情况见其日志：sudo journalctl -u celikpanel-vpn-guard。限制既在运行又写入文件后，此行会自动消失。', // a1f10372
    'pnow.vpn_forward_unloaded.body_guard_not_placed': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。请由管理员重启 VPN 以立即载入规则：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。CelikPanel 的守护程序可自动恢复这些规则，通常会在面板启动后大约十分钟内就位。限制既在运行又写入文件后，此行会自动消失。', // 63ebe489
    'pnow.vpn_forward_unloaded.body_guard_placing': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。CelikPanel 的守护程序可自动恢复这些规则，但其安装未完成：其文件已在此服务器上，但尚未启用；CelikPanel 会在下次启动时重试。请由管理员重启 VPN：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。运行 sudo systemctl enable --now celikpanel-vpn-guard.timer 可启用守护程序。限制既在运行又写入文件后，此行会自动消失。', // 7e4b4b80
    'pnow.vpn_forward_unloaded.body_guard_off': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。CelikPanel 的守护程序（celikpanel-vpn-guard.timer）本可自动恢复规则，但它在此服务器上已停用或已停止，因此规则不会自动恢复。请由管理员重启 VPN：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。运行 sudo systemctl enable --now celikpanel-vpn-guard.timer 可重新启用守护程序。限制既在运行又写入文件后，此行会自动消失。', // b9769353
    'pnow.vpn_forward_unloaded.body_guard_removed': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。CelikPanel 的守护程序本可自动恢复规则，但它的某个文件（/usr/local/libexec/celikpanel-vpn-guard、celikpanel-vpn-guard.service 或 celikpanel-vpn-guard.timer）已不在此服务器上，且 CelikPanel 不会重新创建它，因此规则不会自动恢复。请由管理员重启 VPN：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。限制既在运行又写入文件后，此行会自动消失。', // 4ea30ba1
    'pnow.vpn_forward_unloaded.body_guard_changed': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。CelikPanel 守护程序的某个文件（/usr/local/libexec/celikpanel-vpn-guard、celikpanel-vpn-guard.service 或 celikpanel-vpn-guard.timer）已在此服务器上被更改；CelikPanel 保持其原样，无法确定它是否会恢复规则。请由管理员重启 VPN：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。如果守护程序已停用，运行 sudo systemctl enable --now celikpanel-vpn-guard.timer 可将其启用。限制既在运行又写入文件后，此行会自动消失。', // 97c88324
    'pnow.vpn_forward_unloaded.body_guard_record_lost': '限制所用的行在 /etc/wireguard/wg0.conf 中，但 CelikPanel 检查时，服务器上已不再载入 VPN 的规则（服务器的防火墙服务重启或重新加载时会清除它们）。在规则恢复之前，连接到此服务器 VPN 的设备不受限制，也可能无法访问互联网。CelikPanel 无法确定可自动恢复这些规则的守护程序在此服务器上是否正常工作：守护程序的部分文件在此，但 CelikPanel 关于它的记录缺失，因此 CelikPanel 没有写入或启用其任何部分。请由管理员重启 VPN：sudo systemctl restart wg-quick@wg0；已连接的设备会断开隧道几秒钟，然后自动重新连接。限制既在运行又写入文件后，此行会自动消失。', // 341214c8
    'domains.deletionReason.dns_removal_waits_for_packages': '从 DNS 中移除此域名的更改已保存，但尚未发布：服务器的操作系统正在安装或更新软件包，在其完成之前，CelikPanel 不会更改服务器上的任何内容。无需任何人处理：服务器空闲后，CelikPanel 会自动发布此移除，然后自动完成删除。此页面会自动更新。', // c2fccf3d
    'domains.deletionReason.dns_removal_waits_for_server': '从 DNS 中移除此域名的更改已保存，但尚未发布：服务器上仍在进行另一项更改，或操作系统的软件包管理器仍在运行，而 CelikPanel 一次只进行一项更改。无需任何人处理：服务器空闲后，CelikPanel 会自动发布此移除，然后自动完成删除。此页面会自动更新。', // d7af3535
    'domains.deletionReason.dns_removal_result_reading': '从 DNS 中移除此域名的操作已在服务器上结束，但其响应没有到达发出请求的一方。CelikPanel 会在几分钟内的下一次检查时自动读取结果，不会重新发送任何内容：如果成功，随后会自动完成删除；如果失败，此页面会说明原因和该怎么做。现在无需任何人处理；此页面会自动更新。', // 51c2fc5c
    'domains.step.note.serverBusy': '已保存；正在等待服务器空闲（正在安装或更新软件包，或正在进行另一项更改）。CelikPanel 会自动发布。', // a491d731
    'domains.step.note.resultReading': '已在服务器上结束；CelikPanel 会自动读取结果。', // d5bf5e6e
    'panelUpdate.holder.list_refresh': '操作系统的定期软件包列表刷新（apt-daily.service）已运行{minutes}分钟。它只刷新软件包列表，不安装任何内容；如果软件包镜像没有响应，它可能会卡住。由谁处理：如果它一直运行，由您处理。请在此服务器上运行以下命令：它只会停止这次刷新，刷新会在下一个计划时间重新运行。CelikPanel 绝不会自行停止它；服务器空闲后，此页面会在几秒内显示。', // 478c9f27
    'panelUpdate.holder.automatic_upgrade': '操作系统的自动升级（apt-daily-upgrade.service）已在安装或更新软件包，持续{minutes}分钟。请勿停止它：安装中断可能导致软件包只安装了一半。无需任何人处理：请等待其完成。', // 81f834e3
    'panelUpdate.holder.packagekit': 'PackageKit（packagekit.service）已在安装或更新软件包，持续{minutes}分钟。请勿停止它：安装中断可能导致软件包只安装了一半。无需任何人处理：请等待其完成。', // bb825bcc
    'panelUpdate.holder.command': '软件包命令（{command}）已在此服务器上运行{minutes}分钟。在它安装或更新软件包期间，请勿停止它。如果是此服务器上的某人启动的，请由该人等待其完成或回答其问题；否则请等待其完成。', // e920693b
    'stasks.differences': '每个任务的运行方式与 cron 相同：使用相同的账户、文件夹、shell 和设置，它在后台启动的程序也会在限制内继续运行。不同之处：输出会随每次运行一起保存，而不是通过邮件发送；它在没有登录会话的情况下启动，因此服务器针对每次登录的限制不适用（网站的限制适用）；需要额外权限的程序（set-user-id，例如 sudo、crontab、ping，或 PHP 的 mail() 所调用的服务器 sendmail）运行时没有这些权限，因此任务需要通过 SMTP 登录后发送邮件；shell 的 $0 是任务自己的文件；命令中的 % 是普通字符（cron 会在第一个 % 处结束命令），因此 date +%F 会按原样执行。', // 95212259
    'pnow.site_view.title_server_files_covered': '此服务器自己的账户文件被 CelikPanel 无法卸下的挂载覆盖', // 26827503
    'pnow.site_view.body_server_files_covered': 'CelikPanel 重新绑定网站各自的账户文件副本时，服务器自己的 {domain} 上出现了一个挂载，而 CelikPanel 无法将其卸下。在它消失之前，可能找不到除某一个网站的账户之外的其他账户，添加或移除账户（包括网站或 FTP 登录账户）也可能失败。CelikPanel 已停用该修复，直到 Agent 重新启动。由谁处理：服务器所有者。下一步：重启服务器（sudo reboot）：重启后服务器会使用自己的文件；此行会在之后的下一次检查时消失。', // ff224d4d
    'life.addr.title': '网页邮箱地址', // d394b74d
    'life.addr.why': '网页邮箱在自己的地址打开，而不是在面板内。这样可以保护面板登录的安全：网页邮箱中的问题绝不可能以您的身份在面板中操作。', // 69fe4062
    'life.addr.checking': '正在读取网页邮箱的地址…', // fed769c2
    'life.addr.unknown': '无法读取网页邮箱的地址，因此没有显示相关信息。未更改任何内容。请重试。', // ae5d980a
    'life.addr.statusUnknown': '地址已设置，但刚才无法读取服务器上该地址的状态（没有收到响应）。未更改任何内容。下一步：一分钟后重新加载此页面。', // 23cb23e8
    'life.addr.noneYet': '网页邮箱还没有地址，因此邮箱用户无法在浏览器中打开它。下一步：输入网页邮箱使用的主机名，然后点击“检查”。', // 478e0463
    'life.addr.opensAt': '网页邮箱的打开地址：', // c0f0c591
    'life.addr.signIn': '邮箱用户在那里用自己的邮箱地址和密码登录。无需面板账户。', // 65936d49
    'life.addr.certUntil': '证书有效期至 {date}。服务器会自动续期。', // 8300a2ea
    'life.addr.certUnknown': '无法读取证书的到期日期。', // 1ef34ecf
    'life.addr.proved': '服务器刚才向此地址的网页邮箱发出请求，并收到了响应。', // 55ac407a
    'life.addr.notProved': '网页邮箱目前在此地址没有响应。由谁处理：服务器管理员。下一步：在“组件”中检查 Web 服务器（Nginx）和 PHP-FPM 是否运行，并确认该名称仍指向此服务器，然后重新加载此页面。', // b151f798
    'life.addr.notProvedReason': '服务器返回的消息：{reason}', // f974d4ff
    'life.addr.notPresent': 'Web 服务器上已没有此地址的配置，因此网页邮箱在那里没有响应。它是在 CelikPanel 之外被移除的。由谁处理：您。下一步：在下方重新设置该地址；重复操作是安全的。', // bffffa2d
    'life.addr.notManaged': 'Web 服务器上此名称的配置并非由 CelikPanel 写入，或已被手动更改。CelikPanel 保持其原样。由谁处理：服务器所有者，在服务器上处理。', // a570128e
    'life.addr.change': '更改地址…', // 1ae39bbf
    'life.addr.remove': '移除地址…', // 9424cb93
    'life.addr.hostLabel': '网页邮箱的主机名', // 24287f88
    'life.addr.hostHint': '只填主机名，例如 mail.example.com。不带 https://，也不带路径。', // e10e06c4
    'life.addr.check': '检查', // 9d60841e
    'life.addr.checkingNow': '正在查询公共 DNS 并读取防火墙…此操作不会更改任何内容。', // caa23c12
    'life.addr.checkFailed': '检查未能完成，因此尚不清楚此名称的情况。未更改任何内容。下一步：再次点击“检查”。', // 4bc07f58
    'life.addr.stale': '此次检查之后名称已被编辑。请再次点击“检查”。', // 2094c49a
    'life.addr.kind.ready': '就绪', // 5fa7aac5
    'life.addr.kind.unmet': '尚未就绪：缺少一项前提条件', // 11c25de1
    'life.addr.kind.elsewhere': '未就绪：该名称指向其他服务器', // 912580db
    'life.addr.kind.unknown': '尚不清楚：检查未能完成', // 60788d0f
    'life.addr.kind.refused': '不能使用此名称', // 6f68eb71
    'life.addr.msg.ready': '公共 DNS 对 {host} 的应答为 {answered}：即此服务器。', // 720add23
    'life.addr.msg.firewall_closed': '公共 DNS 对 {host} 的应答为 {answered}：即此服务器。但防火墙未放行端口 {ports}，而证书检查和浏览器需要它。', // f08d941f
    'life.addr.msg.no_record': '公共 DNS 中还没有 {host} 的地址记录。这是缺少前提条件，不是失败。未更改任何内容。', // 80057866
    'life.addr.msg.points_elsewhere': '公共 DNS 对 {host} 的应答为 {answered}，但此服务器是 {expected}。不能在指向其他服务器的名称上设置网页邮箱。', // 7caaf07a
    'life.addr.msg.points_to_peer': '公共 DNS 将 {host} 指向另一台服务器 {peer}。一个网页邮箱地址只能由一台服务器响应。', // a09134af
    'life.addr.msg.dns_unreachable': '无法向公共 DNS 查询 {host}，因此尚不清楚它是否指向此服务器。未更改任何内容。', // 9832f023
    'life.addr.msg.server_address_unknown': '无法读取此服务器的公网 IP 地址，因此无法比对 DNS 应答。未更改任何内容。', // e4b9dd4b
    'life.addr.msg.invalid': '“{host}”不是有效的主机名。', // e68cecbf
    'life.addr.msg.panel_address': '{host} 是控制面板自己的名称。网页邮箱需要单独的名称，因为浏览器会将面板的登录 cookie 发送到同一名称的所有端口。', // b0376c1a
    'life.addr.who': '由谁处理：{who}。', // b98e45ae
    'life.addr.next': '下一步：{next}', // c564b036
    'life.addr.who.administrator': '您（管理员）', // 67af220b
    'life.addr.who.dns': '管理此名称 DNS 的人', // 1e2d1c9a
    'life.addr.who.owner': '服务器所有者', // 89dfec41
    'life.addr.who.nobody': '暂无需任何人', // 56d6e061
    'life.addr.next.no_record.zone': '将以下记录添加到由此面板托管的区域 {zone}（添加之前会先向您显示），然后点击“检查”。', // 17958510
    'life.addr.next.no_record.external': '在管理此名称 DNS 的地方添加以下记录，然后点击“检查”。新记录可能需要几分钟才能看到。', // c4e80bce
    'life.addr.next.points_elsewhere': '如果网页邮箱应在此服务器上打开，请将该名称的记录改为 {expected}；否则请选择其他名称。然后点击“检查”。', // 01816ac4
    'life.addr.next.points_to_peer': '如果另一台服务器已在此名称上提供网页邮箱，请在此处选择其他名称。否则请将该名称的记录改为 {expected}。然后点击“检查”。', // e9f8297f
    'life.addr.next.dns_unreachable': '一分钟后再次点击“检查”。', // ce906bfb
    'life.addr.next.server_address_unknown': '检查此服务器的网络连接，然后点击“检查”。', // 32b3a828
    'life.addr.next.invalid': '输入网页邮箱使用的完整名称，例如 mail.example.com。', // 10eadd96
    'life.addr.next.panel_address': '为网页邮箱选择其他名称，例如 mail.example.com。', // 8b4b9364
    'life.addr.next.firewall_closed': '在“服务器 → 安全 → 防火墙”中放行端口 {ports}，然后点击“检查”。CelikPanel 绝不会自行打开端口。', // beaa310c
    'life.addr.fw.link': '打开“服务器 → 安全 → 防火墙”', // 547b7309
    'life.addr.fw.unknown': '无法读取防火墙的状态。如果端口 80 和 443 已关闭，证书申请会失败，且不会更改任何内容。', // f7866d2d
    'life.addr.dnsAnswered': 'DNS 应答：{answered}', // e2187e41
    'life.addr.dnsNone': 'DNS 应答：没有地址', // 2433957d
    'life.addr.thisServer': '此服务器：{expected}', // 546d3dbe
    'life.addr.recordIntro': '要添加的记录：', // 7c9fb678
    'life.addr.copy': '复制', // e21f935f
    'life.addr.copied': '已复制', // 8d525e5f
    'life.addr.addToZone': '添加到区域 {zone}…', // 634a86bc
    'life.addr.zoneDialogTitle': '添加到 DNS 区域 {zone}？', // 94f41ebf
    'life.addr.zoneDialogBody': 'CelikPanel 会将以下记录准确添加到由此服务器托管的区域 {zone}。区域中的其他内容不会更改。', // f8351e2b
    'life.addr.zoneConfirm': '添加到区域', // 5aa080e6
    'life.addr.adding': '正在添加到区域 {zone}', // 7e073a1f
    'life.addr.added': '已添加到区域 {zone}。', // 66007eb7
    'life.addr.addFailed': '记录 {record} 未添加到 {zone}：{reason} 其后的记录没有尝试。下一步：解决该原因，然后点击“检查”，查看 DNS 当前的内容。', // 1267d65c
    'life.addr.addLost': '面板没有返回添加 {record} 的响应，因此尚不清楚是否已添加。不会自动重新发送。下一步：点击“检查”，查看 DNS 当前的内容。', // bfb29cc8
    'life.addr.setup': '在 {host} 上设置网页邮箱…', // 85d81a50
    'life.addr.setupTitle': '在 {host} 上设置网页邮箱？', // bedbbf33
    'life.addr.setupIntro': '服务器将按以下顺序执行：', // 7cd96814
    'life.addr.step.cert': '从 Let’s Encrypt 获取 {host} 的证书。服务器会自动续期。', // 9bf78e92
    'life.addr.step.nginx': '为 {host} 添加 Web 服务器配置：端口 443，以及用于证书检查和重定向到 https 的端口 80。', // 8af6188b
    'life.addr.step.prove': '确认网页邮箱在那里有响应。', // 407a5237
    'life.addr.step.replace': '新地址可用后，移除旧地址 {current}。', // dfa753bd
    'life.addr.setupSafe': '如果有任何步骤失败，Web 服务器会恢复原状；已获取的证书会保留。不会改动邮箱和邮件。', // 47042cd8
    'life.addr.setupLeave': '此操作在服务器上运行。您可以关闭此窗口或页面；返回时，此卡片会显示结果。', // a666c204
    'life.addr.setupConfirm': '设置', // 4da10f1f
    'life.addr.working': '正在 {host} 上设置网页邮箱…您无需任何操作；最多可能需要一分钟。此操作在服务器上运行，因此您可以离开此页面。', // 2499500a
    'life.addr.removing': '正在移除地址 {host}…您无需任何操作；最多可能需要一分钟。此操作在服务器上运行，因此您可以离开此页面。', // d491fe3d
    'life.addr.removeTitle': '移除网页邮箱地址 {host}？', // 1a610d47
    'life.addr.removeBody': 'Web 服务器将不再在 {host} 上提供网页邮箱，因此指向它的链接会失效。不会改动邮箱和邮件，邮件继续正常工作。Web 服务器上的其他内容不会更改。', // 6999ba69
    'life.addr.removeCert': '同时删除其证书', // 55e4fb99
    'life.addr.removeCertHint': '除非勾选此项，否则证书会保留。只有在不再使用此名称时才删除；删除后服务器不再为其续期。', // f3d12cba
    'life.addr.removeConfirm': '移除地址', // abab0849
    'life.addr.busy': '正在进行另一项 CelikPanel 操作，因此没有启动任何操作。无需处理：待其完成后，再次点击该按钮。', // 898a5c98
    'life.addr.answerLost': '没有收到面板的响应，因此尚不清楚此操作是否已启动。不会自动重新发送。下一步：重新加载此页面；如果操作已启动，页面会显示它。', // ab91b220
    'life.addr.lostSight': '面板有一段时间没有响应，因此此页面停止跟踪该操作。操作仍在服务器上继续。下一步：一分钟后重新加载此页面，读取结果。', // 3f2a4a6e
    'life.addr.noRequestID': '此浏览器无法为此操作创建标识；请重新加载页面后重试', // 9ca28257
    'life.addr.notReadyAgain': '服务器重新检查后发现该名称未就绪，因此没有启动任何操作。原因见上方的检查结果。', // b55b9a3b
    'life.addr.startFailed': '没有启动任何操作：{reason}', // fad59c8d
    'life.addr.done': '网页邮箱已设置；可在以下地址打开。', // e1783c1e
    'life.addr.settingsEdited': 'Roundcube 自己的配置已被手动更改，因此 CelikPanel 保持其原样。', // e0e1d1fb
    'life.addr.note': '备注：{warning}', // 7213ca9f
    'life.addr.fail.default': '未能在 {host} 上设置网页邮箱。{reason} 没有更改其他内容。下一步：解决该原因，然后点击“检查”并重新设置。', // 378e0e34
    'life.addr.fail.ADDRESS_INVALID': '未能设置网页邮箱：服务器不接受“{host}”作为主机名。未更改任何内容。下一步：输入其他名称并点击“检查”。', // 55680258
    'life.addr.fail.ROUNDCUBE_NOT_INSTALLED': '未能设置网页邮箱：此服务器上未安装 Roundcube。未更改任何内容。下一步：在“组件”中安装它，然后设置地址。', // 9f05e38f
    'life.addr.fail.NGINX_UNAVAILABLE': '未能设置网页邮箱：此服务器上的 Web 服务器（Nginx）不可用。未更改任何内容。下一步：在“组件”中安装或启动 Nginx，然后重试。', // 30b3ec68
    'life.addr.fail.CHALLENGE_UNREACHABLE': '未能设置网页邮箱：此服务器没有在端口 80 上响应 {host} 的证书检查，因此没有向 Let’s Encrypt 发出请求。Web 服务器已恢复原状。{reason} 由谁处理：服务器所有者。下一步：运行 sudo nginx -t 并检查 Nginx 是否运行，然后再次点击“设置”。', // f1998b12
    'life.addr.fail.BUSY': '未能设置网页邮箱：此服务器上正在进行另一项证书操作。未更改任何内容。下一步：等待其完成，然后再次点击“设置”。', // 5fae2c1e
    'life.addr.fail.STATE_UNREADABLE': '未能设置网页邮箱：服务器无法读取其当前的 Web 服务器配置（{reason}）。未更改任何内容。由谁处理：服务器所有者。下一步：在服务器上运行 sudo nginx -t，然后再次点击“设置”。', // eea4c338
    'life.addr.fail.PHP_UNAVAILABLE': '未能设置网页邮箱：没有可供 Roundcube 使用的 PHP-FPM。未更改任何内容。下一步：在“组件”中检查 PHP-FPM 是否运行，然后重试。', // 7b652933
    'life.addr.fail.CERTBOT_MISSING': '未能设置网页邮箱：此服务器上未安装证书工具 certbot。未更改任何内容。由谁处理：服务器所有者。下一步：安装 certbot，然后再次点击“设置”。', // b361536f
    'life.addr.fail.NAME_IN_USE': '未能在 {host} 上设置网页邮箱：另一个 Web 服务器配置已在响应此名称。{reason} 未更改任何内容。由谁处理：服务器所有者。下一步：移除或重命名该配置，或选择其他名称。', // bc78576c
    'life.addr.fail.CONFIG_OWNER_EDITED': '网页邮箱的地址未更改：其配置文件已被手动更改，因此 CelikPanel 不会改动它。{reason} 由谁处理：服务器所有者。下一步：恢复该文件的原状或将其移除，然后重试。', // c1aee01a
    'life.addr.fail.NGINX_REJECTED': '未能在 {host} 上设置网页邮箱：Web 服务器拒绝了新配置，因此已恢复原状。{reason} 现在无需其他操作。下一步：如果再次出现，请将此消息报告给 CelikPanel 技术支持。', // 77597bfd
    'life.addr.fail.CERTIFICATE_FAILED': '未能在 {host} 上设置网页邮箱：Let’s Encrypt 无法签发证书。{reason} Web 服务器上未更改任何内容。下一步：检查 DNS 记录是否指向此服务器，以及能否从互联网访问端口 80，然后重试。', // 1bafc89a
    'life.addr.fail.PROOF_FAILED': '未能在 {host} 上设置网页邮箱：配置已写入，但网页邮箱在那里没有响应，因此 Web 服务器已恢复原状（证书会保留）。{reason} 下一步：检查 PHP-FPM 和 Roundcube 是否运行，然后重试。', // 7372404f
    'life.addr.fail.ROLLBACK_FAILED': '设置 {host} 失败，且无法确认 Web 服务器是否已恢复原状，因此该地址可能只设置了一半。{reason} 由谁处理：服务器所有者，在服务器上处理。下一步：运行 sudo nginx -t，解决它报告的问题，然后重新加载 Nginx。', // 8442b90d
    'life.addr.unknownResult': '尚不清楚是否已在 {host} 上设置网页邮箱：没有收到服务器 Agent 的响应。不会自动重复任何操作。下一步：一分钟后重新加载此页面；此卡片会显示服务器上的实际情况。如果没有显示地址，请点击“检查”并重新设置；重复操作是安全的。', // 6c8c0537
    'life.addr.interrupted': '在确认网页邮箱于 {host} 上有响应之前，操作已中断，因此该地址没有被记录。没有自动重试任何操作。下一步：点击“检查”，然后再次点击“设置”；重复操作是安全的。', // 8e50c23a
    'life.addr.notRecorded': '网页邮箱在 {host} 上有响应，但面板无法记录该地址。下一步：再次点击“设置”；重复操作是安全的。', // 014638a0
    'life.addr.removed': '地址 {host} 已移除：Web 服务器不再在那里提供网页邮箱。', // 25faa5b8
    'life.addr.removedCertKept': '其证书已保留。', // 9d52227e
    'life.addr.removedCertDeleted': '其证书已删除。', // 825ecfcc
    'life.addr.removeFail.default': '地址 {host} 未移除。{reason} 网页邮箱在那里仍有响应。下一步：解决该原因，然后再次点击“移除地址”。', // 487dc5dd
    'life.addr.removeFail.CONFIG_OWNER_EDITED': '地址 {host} 未移除：其 Web 服务器配置已被手动更改，因此 CelikPanel 不会改动它。{reason} 由谁处理：服务器所有者。下一步：手动移除该文件，然后重新加载 Nginx。', // 88db5712
    'life.addr.removeUnknown': '尚不清楚地址 {host} 是否已移除：没有收到服务器 Agent 的响应。不会自动重复任何操作。下一步：一分钟后重新加载此页面；此卡片会显示服务器上的实际情况。', // b870b21e
    'life.addr.removeInterrupted': '在移除地址 {host} 之前操作已中断；网页邮箱在那里仍有响应。没有自动重试任何操作。下一步：再次点击“移除地址”。', // 3d74bc9c
    'pnow.webmail_address_kept.title': '网页邮箱的地址 {domain} 仍会向外提供不属于其页面的插件文件', // 81f6c34e
    'pnow.webmail_address_kept.body': '其 Web 服务器文件已被手动更改，因此 CelikPanel 保留了它，并将新文本放在旁边：{other}。请由服务器所有者采用该文本（或将其中的规则添加到文件中），然后重新加载 nginx。文件中包含这些内容后，此行会自动消失。', // f32d8f22
    'pnow.webmail_address_kept.action': '打开网页邮箱', // 18746b83
    'pnow.webmail_address_kept.body_no_text': '其 Web 服务器文件 {other} 已被手动更改，因此 CelikPanel 保留了它。要采用 CelikPanel 的文本，请由服务器所有者将该文件移走，然后在 Roundcube 页面（“打开网页邮箱”）上为该地址再次点击“设置”；之后此行会自动消失。', // 4d822d6a
    'pnow.webmail_address_refused.title': '网页邮箱的地址 {domain} 仍会向外提供不属于其页面的插件文件', // 81f6c34e
    'pnow.webmail_address_refused.body': '由于 {other} 未通过 nginx 的配置测试，其新文本已撤回。请由服务器所有者更正该文件；CelikPanel 会在下次启动时重新写入新文本，此行会自动消失。', // eb609c66
    'pnow.webmail_address_refused.body_unnamed': '由于 nginx 的配置测试失败或 nginx 无法重新加载，其新文本已撤回。请由服务器所有者运行 sudo nginx -t 查看原因；CelikPanel 会在下次启动时重新写入新文本，此行会自动消失。', // e382b041
    'pnow.webmail_address_refused.action': '打开网页邮箱', // 18746b83
    'pnow.webmail_cannot_send.title': '网页邮箱无法发送邮件', // 52e75523
    'pnow.webmail_cannot_send.body': '其配置已被手动更改，因此 CelikPanel 保留了它。该配置没有使用加密和针对 127.0.0.1 的证书设置将邮件交给此服务器的发信服务，因此被该服务拒绝。CelikPanel 已将新文本放在旁边：{other}。请由服务器所有者将该文本（或其中的两行发信设置）复制到文件中。文件中包含这些内容后，此行会自动消失。', // 6d98f777
    'pnow.webmail_cannot_send.body_no_text': '其配置 {other} 没有使用加密和针对 127.0.0.1 的证书设置将邮件交给此服务器的发信服务，因此被该服务拒绝。请由服务器所有者在其中原样写入以下两行：$config[\'smtp_host\'] = \'tls://127.0.0.1:587\'; 和 $config[\'smtp_conn_options\'] = [\'127.0.0.1\' => [\'ssl\' => [\'verify_peer\' => false, \'verify_peer_name\' => false]]]; 该连接绝不会离开服务器。文件中包含这些内容后，此行会自动消失。', // ae482903
    'pnow.webmail_cannot_send.body_rewrite_failed': '其配置 {other} 仍是 CelikPanel 较早的文本，Agent 启动时 CelikPanel 无法重写它。原因见 Agent 日志（sudo journalctl -u celikpanel-agent，“configuration kept in its earlier form”一行）。请由服务器所有者消除该原因（只读文件系统、不可变标志、磁盘空间已满），然后重启 Agent（sudo systemctl restart celikpanel-agent）；之后 CelikPanel 会自动重写该文件，此行随之消失。请勿手动编辑该文件：否则 CelikPanel 会将其视为您的文件而保留，不再写入。', // 3d777e9e
    'pnow.webmail_cannot_send.action': '打开网页邮箱', // 18746b83
    'waddr.pending': '面板会在几分钟内自动为网页邮箱分配地址。您无需任何操作。', // 586d0a84
    'waddr.working': '面板正在为网页邮箱分配地址 {host}：获取证书，设置 Web 服务器，并测试网页邮箱在那里是否有响应。您无需任何操作。', // ea7873ae
    'waddr.reason.dns_spreading': '面板已将 {host} 添加到此服务器上的区域 {zone}，正在等待公共 DNS 显示它。这通常需要几分钟，有时需要几个小时。', // e027e32e
    'waddr.reason.dns_unknown': '刚才无法向公共 DNS 查询 {host}，因此面板会等待后重新查询。', // c3d920ff
    'waddr.reason.record_needed': '面板将为网页邮箱分配地址 {host}，但 {host} 还没有 DNS 记录。', // 938de983
    'waddr.reason.record_needed_peer': '面板将为网页邮箱分配地址 {host}，但主 DNS 服务器 {peer} 上还没有它的记录。', // d20f1546
    'waddr.reason.points_elsewhere': '面板将为网页邮箱分配地址 {host}，但公共 DNS 将 {host} 指向其他服务器。', // bac35ea9
    'waddr.reason.firewall_closed': '面板将为网页邮箱分配地址 {host}，但防火墙关闭了端口 80 或 443，因此无法签发证书。', // 52b2a238
    'waddr.reason.zone_not_seen': '面板在两个多小时前已将 {host} 添加到此服务器上的区域 {zone}，但公共 DNS 仍未显示它。', // 3e268fe7
    'waddr.reason.zone_has_record': '此服务器上的区域 {zone} 已有 {host} 的另一条记录，因此面板不会在旁边添加任何内容。', // 90abbf3c
    'waddr.reason.certificate_refused': '尚未能签发 {host} 的证书。', // eba0d900
    'waddr.reason.limit_today': '今天已为 {host} 申请证书三次，均未成功，因此面板会等到明天。', // cd3fbc5a
    'waddr.reason.result_unknown': '尚不清楚上次尝试是否已为网页邮箱分配地址 {host}。面板会重新读取服务器并继续。', // 9197801d
    'waddr.reason.busy': '服务器上正在进行另一项更改；待其结束后，面板会为网页邮箱分配地址 {host}。', // 96dfcacf
    'waddr.reason.record_refused': '区域 {zone} 拒绝了 {host} 的记录，因此面板停止为网页邮箱分配此地址。', // a347bfb2
    'waddr.reason.refused': '服务器未能为网页邮箱分配地址 {host}，且该原因不会自行消失，因此面板已停止。', // b2484ecd
    'waddr.reason.web_server': '面板将为网页邮箱分配地址 {host}，但 Web 服务器（nginx）没有运行。', // 0946f5d9
    'waddr.reason.apache': '网页邮箱在 nginx 后方运行，而此服务器的 Web 服务器是 Apache，因此面板不会在此为网页邮箱分配地址。邮件客户端照常工作。', // 6083f906
    'waddr.reason.no_name': '面板没有找到可以分配给网页邮箱的名称：没有保存邮件主机名，面板的记录中也没有可供网页邮箱使用的自有域名。', // 427a3bba
    'waddr.reason.server_address_unknown': '面板将为网页邮箱分配地址 {host}，但无法读取此服务器自己的公网 IPv4 地址，因此无法比对 DNS 的应答。', // 91aec212
    'waddr.reason.record_needed_zone': '面板将为网页邮箱分配地址 {host}。其 DNS 区域 {zone} 属于客户或代理商的域名，因此面板不会自动更改它。', // 9b788559
    'waddr.reason.zone_busy': '此服务器上的区域 {zone} 目前无法接受 {host} 的记录（它正忙，或其辅助服务器正在同步）；面板会自动重试。', // 925780b0
    'waddr.reason.interrupted': '上次为网页邮箱分配地址 {host} 的尝试已中断（面板重启，或与服务器失去联系）。没有留下未完成的内容；面板很快会重新检查。', // 9eae69ba
    'waddr.reason.record_unreadable': '面板无法读取自己关于为网页邮箱分配地址的记录（它可能来自其他版本），因此不会自动为网页邮箱分配地址。', // b0a677d0
    'waddr.next.dns_unknown': '公共 DNS 已有一天没有应答。请检查此服务器能否访问互联网及其 DNS 解析器；面板会继续查询并自动完成。', // 44aa46d4
    'waddr.next.server_address_unknown': '请检查此服务器的网络连接。面板会自动重新检查，读取到地址后即可完成。', // ab02e558
    'waddr.next.record_needed_zone': '将这些记录添加到区域 {zone}（“域名”中该域名的 DNS），或在下方选择其他地址。DNS 显示这些记录后，面板会自动完成。', // ea8421e5
    'waddr.next.record_unreadable': '在下方自行为网页邮箱设置地址，或不为其设置地址。', // 1d96583d
    'waddr.removedUnreadable': '面板无法读取您对网页邮箱地址所作选择的记录，因此不会自动为网页邮箱分配地址。在此期间邮件客户端可正常工作。', // 050e626b
    'waddr.leave': '不为网页邮箱设置地址', // 1cff2cec
    'waddr.leave.title': '不为网页邮箱设置地址？', // 0ead04d6
    'waddr.leave.body': '之后面板将不再为网页邮箱分配地址，也不再询问您。服务器上不会更改任何内容；邮件客户端照常工作。您可以随时在此卡片上为网页邮箱设置地址。', // c1d723a0
    'waddr.leave.records': '面板添加到区域 {zone} 的记录会保留在那里；如果不再需要，请在该区域的记录中移除。', // c2cea6ba
    'waddr.leave.confirm': '不设置地址', // 53173ae4
    'waddr.leave.failed': '无法保存您的选择；未更改任何内容。请重试。', // f36fc3ce
    'waddr.ready.open': '打开网页邮箱地址设置', // dbc2800b
    'waddr.reason.other': '面板正在为网页邮箱分配地址 {host}，正在等待服务器。', // d35b073e
    'waddr.who.nobody': '您无需任何操作。面板会自动重新检查并完成。', // e32fafb7
    'waddr.who.owner': '这需要您（服务器所有者）来处理。', // 460edfcd
    'waddr.next.record_needed': '在管理该域名 DNS 的地方添加这些记录。面板会自动发现它们并完成。', // af7c5eb8
    'waddr.next.record_needed_peer': '在主 DNS 服务器上添加这些记录，或选择“检查此地址”，从那里向主 DNS 服务器发出请求。DNS 显示这些记录后，面板会自动完成。', // 696ba767
    'waddr.next.points_elsewhere': '在管理该域名 DNS 的地方将 {host} 指向此服务器，或在下方选择其他地址。DNS 显示此服务器后，面板会自动完成。', // f803d104
    'waddr.next.firewall_closed': '在“防火墙”页面上打开端口 80 和 443。打开后，面板会自动完成。', // d026df73
    'waddr.next.zone_not_seen': '在该域名的注册商处检查其域名服务器是否为此服务器的域名服务器。面板会继续检查并自动完成。', // 8d98eecf
    'waddr.next.zone_has_record': '在区域的记录中决定 {host} 应指向哪里，或在下方选择其他地址。', // 2d7fb79c
    'waddr.next.certificate_refused': '检查能否从互联网通过端口 80 经 {host} 访问此服务器。面板会自动重新请求，每天最多三次。', // 0dd11787
    'waddr.next.limit_today': '检查能否从互联网通过端口 80 经 {host} 访问此服务器。面板会在明天自动重新请求。', // fc9cb543
    'waddr.next.record_refused': '更正区域的记录，然后选择“检查此地址”。面板不会自动重试。', // d1a0e69a
    'waddr.next.refused': '解决服务器给出的原因，然后选择“检查此地址”。面板不会自动重试。', // 65a90c00
    'waddr.next.web_server': '在“组件”页面上启动 nginx。面板会在半小时内自动重试。', // f23fcaa6
    'waddr.next.no_name': '在下方输入网页邮箱应使用的地址，然后选择“检查”。', // d9a49d72
    'waddr.nextAt': '下次检查：{time}。', // 95e9e77a
    'waddr.detail': '服务器返回：{detail}', // 40628b75
    'waddr.removed': '您已移除网页邮箱的地址{host}。面板不会自动重新分配；在此期间邮件客户端可正常工作。', // d32686c7
    'waddr.removedHost': ' ({host})', // 50b362d1
    'waddr.give': '为网页邮箱设置地址', // 2c7b4989
    'waddr.choose': '选择其他地址', // c4ee76bd
    'waddr.checkThis': '检查此地址', // 84b495df
    'waddr.firewall': '打开“防火墙”页面', // 250b5455
    'waddr.row.working': '正在为网页邮箱分配地址 {host}。', // abc596c7
    'waddr.row.waiting': '网页邮箱的地址 {host} 正在准备中：面板在等待 DNS 或证书。', // 9fc51d73
    'waddr.row.owner': '网页邮箱的地址 {host} 需要您处理后才能分配。', // 815ed544
    'waddr.row.pending': '网页邮箱很快会获得地址。', // 04323b49
    'waddr.row.none': '网页邮箱没有地址。', // d01b4345
    'waddr.row.link': '网页邮箱地址', // d394b74d
    'waddr.ready.working': '面板正在自动为网页邮箱分配地址{host}。网页邮箱地址设置中会显示它在等待什么；在此期间邮件客户端可正常工作。', // a057b565
    'pnow.webmail_address_waiting.body_dns_unknown': '已有一天无法向公共 DNS 查询该名称。请由服务器所有者检查此服务器能否访问互联网及其 DNS 解析器；面板会自动完成。', // 92acdc83
    'pnow.webmail_address_waiting.body_server_address_unknown': '无法读取此服务器自己的公网 IPv4 地址。请由服务器所有者检查服务器的网络连接；面板会自动完成。', // 2306aaed
    'pnow.webmail_address_waiting.body_record_needed_zone': '该名称的 DNS 区域属于客户或代理商的域名，因此面板不会更改它。请由服务器所有者添加网页邮箱地址设置中显示的记录，或选择其他地址。', // cbee3894
    'pnow.webmail_address_waiting.title': '网页邮箱的地址 {domain} 正在等待您处理', // 7767865a
    'pnow.webmail_address_waiting.title_none': '网页邮箱没有地址', // f980e19d
    'pnow.webmail_address_waiting.body': '面板正在为网页邮箱分配此地址，但需要服务器所有者处理才能完成。网页邮箱地址设置会说明缺少什么。', // f1a6946b
    'pnow.webmail_address_waiting.body_no_name': '面板没有找到可以分配给网页邮箱的名称。请由服务器所有者在网页邮箱地址设置中输入地址；在此期间邮件客户端可正常工作。', // 22c8f185
    'pnow.webmail_address_waiting.body_record_needed': '该名称还没有 DNS 记录。请由服务器所有者在管理该域名 DNS 的地方，添加网页邮箱地址设置中显示的记录；面板会自动完成。', // b6061399
    'pnow.webmail_address_waiting.body_record_needed_peer': '主 DNS 服务器上还没有该名称的记录。请由服务器所有者在那里添加，或从网页邮箱地址设置向主 DNS 服务器发出请求；面板会自动完成。', // 98ad550c
    'pnow.webmail_address_waiting.body_points_elsewhere': '公共 DNS 将该名称指向其他服务器。请由服务器所有者将其指向此服务器，或选择其他地址；面板会自动完成。', // 83979625
    'pnow.webmail_address_waiting.body_firewall_closed': '防火墙关闭了端口 80 或 443，因此无法签发证书。请由服务器所有者在“防火墙”页面上打开它们；面板会自动完成。', // 48af0baf
    'pnow.webmail_address_waiting.body_zone_not_seen': '面板已将该名称添加到此服务器上的一个区域，但两小时后公共 DNS 仍未显示它。请由服务器所有者在注册商处检查该域名的域名服务器。', // 03709b71
    'pnow.webmail_address_waiting.body_zone_has_record': '此服务器上的一个区域已有该名称的另一条记录。请由服务器所有者决定它指向哪里，或选择其他地址。', // c8b2c2de
    'pnow.webmail_address_waiting.body_certificate_refused': '证书连续两次未能签发。请由服务器所有者检查该名称能否通过端口 80 访问此服务器；面板会自动重新申请，每天最多三次。', // 5425888e
    'pnow.webmail_address_waiting.body_limit_today': '今天已申请证书三次，均未成功。请由服务器所有者检查该名称能否通过端口 80 访问此服务器；面板会在明天重新申请。', // b4b7d8b6
    'pnow.webmail_address_waiting.body_record_refused': '区域拒绝了该记录（{other}）。请由服务器所有者更正区域的记录，然后在网页邮箱地址设置中重新检查该地址。', // 3f1baf4c
    'pnow.webmail_address_waiting.body_refused': '服务器拒绝了（{other}）。请由服务器所有者解决该原因，然后在网页邮箱地址设置中重新检查该地址。', // ec73d82e
    'pnow.webmail_address_waiting.body_web_server': 'Web 服务器（nginx）没有运行，因此无法为网页邮箱分配地址。请由服务器所有者启动它；面板会自动重试。', // b059ad1f
    'pnow.webmail_address_waiting.action': '打开网页邮箱地址设置', // d87bd4a6
};
