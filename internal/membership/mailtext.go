package membership

// The three mails, each in one language: that of the page the member used.

import "sync"

// mailLanguage is the fixed set a mail is written in: Turkish, or English for everything else.
func mailLanguage(lang string) string {
	if lang == "tr" {
		return "tr"
	}
	return "en"
}

// mailText is the subject and the text of a mail. Its link opens the page in the same language;
// the link of a mail without a token leads to the page where a new password is asked for.
func mailText(origin, purpose, token, lang string) (subject, body string) {
	lang = mailLanguage(lang)
	link := origin + "/account/?action=" + purpose + "&lang=" + lang + "#token=" + token
	if purpose == "changed" {
		link = origin + "/account/?action=forgot&lang=" + lang
	}
	if lang == "tr" {
		subject, body = turkishMail(purpose, link)
		return subject, "Merhaba,\n\n" + body + "\n\nCelikPanel\nhttps://celikpanel.net\n"
	}
	subject, body = englishMail(purpose, link)
	return subject, "Hello,\n\n" + body + "\n\nCelikPanel\nhttps://celikpanel.net/en/\n"
}

func turkishMail(purpose, link string) (subject, body string) {
	switch purpose {
	case "verify":
		return "CelikPanel: e-posta adresinizi doğrulayın",
			"celikpanel.net'te bu e-posta adresiyle bir hesap oluşturuldu. Hesabı kullanabilmeniz için adresin size ait olduğunu doğrulamanız ve bir parola belirlemeniz gerekiyor.\n\n" +
				"Bunun için şu bağlantıyı açın:\n\n" + link + "\n\n" +
				"Bağlantı 30 dakika geçerlidir. Süresi dolarsa giriş sayfasından yeni bir doğrulama e-postası isteyebilirsiniz.\n\n" +
				"Hesabı siz oluşturmadıysanız bir şey yapmanız gerekmez. Doğrulanmayan hesap 3 gün sonra silinir."
	case "changed":
		return "CelikPanel: parolanız değiştirildi",
			"celikpanel.net'teki hesabınızın parolası değiştirildi ve diğer bütün oturumlar kapatıldı. Bu e-postayı, değişiklikten haberiniz olsun diye gönderiyoruz.\n\n" +
				"Parolayı siz değiştirdiyseniz bir şey yapmanız gerekmez.\n\n" +
				"Siz değiştirmediyseniz hemen yeni bir parola belirleyin:\n\n" + link
	}
	return "CelikPanel: parolanızı yenileyin",
		"celikpanel.net'te bu e-posta adresine ait hesap için parola yenileme istendi.\n\n" +
			"Yeni parolanızı belirlemek için şu bağlantıyı açın:\n\n" + link + "\n\n" +
			"Bağlantı 30 dakika geçerlidir. Süresi dolarsa giriş sayfasındaki \"Parolamı unuttum\" bağlantısından yenisini isteyebilirsiniz.\n\n" +
			"Bunu siz istemediyseniz bir şey yapmanız gerekmez; parolanız değişmez."
}

func englishMail(purpose, link string) (subject, body string) {
	switch purpose {
	case "verify":
		return "CelikPanel: confirm your email address",
			"An account was created on celikpanel.net with this email address. Before you can use it, please confirm that the address is yours and choose a password.\n\n" +
				"To do this, open this link:\n\n" + link + "\n\n" +
				"The link is valid for 30 minutes. If it has expired, you can request another verification email from the sign-in page.\n\n" +
				"If you did not create the account, you do not need to do anything. An account that is not confirmed is deleted after 3 days."
	case "changed":
		return "CelikPanel: your password was changed",
			"The password of your account on celikpanel.net was changed and every other session was ended. We are sending you this email so that you know about the change.\n\n" +
				"If you changed the password, you do not need to do anything.\n\n" +
				"If you did not, choose a new password now:\n\n" + link
	}
	return "CelikPanel: reset your password",
		"A password reset was requested for the account with this email address on celikpanel.net.\n\n" +
			"To choose your new password, open this link:\n\n" + link + "\n\n" +
			"The link is valid for 30 minutes. If it has expired, you can request another one with \"Forgot password\" on the sign-in page.\n\n" +
			"If you did not request this, you do not need to do anything; your password stays the same."
}

// mailLife is how long the outbox keeps a mail at most, in seconds (deliverNext).
const mailLife = 86400

type owedMail struct {
	member  int64
	purpose string
}

type askedIn struct {
	lang string
	at   int64
}

// mailLanguages remembers, for the members who are owed a mail, the language of the page that
// asked for it. The database does not hold it: a mail still waiting when the program
// is started again goes out in English.
type mailLanguages struct {
	mu    sync.Mutex
	asked map[owedMail]askedIn
}

// set is called before the outbox row is committed, so that no mail leaves without its language.
func (l *mailLanguages) set(member int64, purpose, lang string, now int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.asked == nil {
		l.asked = map[owedMail]askedIn{}
	}
	l.asked[owedMail{member, purpose}] = askedIn{mailLanguage(lang), now}
}

func (l *mailLanguages) get(member int64, purpose string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return mailLanguage(l.asked[owedMail{member, purpose}].lang)
}

// forget drops what no waiting mail can need any more.
func (l *mailLanguages) forget(now int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for owed, asked := range l.asked {
		if asked.at <= now-mailLife {
			delete(l.asked, owed)
		}
	}
}
