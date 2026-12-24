---
id: domains-websites
title: Domains and websites
roles: [admin, reseller, customer]
topics: [domains#domain-list, domain.overview#overview, domain.site#hosting, domain.programs#programs, domain.security#https]
keywords: [domain, website, forwarding, subdomain, php version, certificate, https, ssl, lets encrypt, nameservers, static, node.js, virus, clamd, upload]
---

Everything you host lives under a domain: the website, its mail, its databases and its DNS. This chapter covers adding a domain, its page, its site settings and its certificate.

## The domain list {#domain-list}

**Domains** in the menu lists your domains with their type, disk usage, traffic and status. Choose a domain, or **Manage**, to open its page. **Open site** opens the website; **Delete** removes the domain with its site and mail for good, once you type its name; the question lists what goes and what stays. Its databases stay on the database server but leave the panel, so delete them first if they should go too. Take a backup first (see [Backups](guide:backups#backups)).

## Adding a domain {#adding}

1. Press **Add domain**.
2. Type the **Domain name** without `www`, for example `magaza.celikpanel.net`. A subdomain is added the same way: `blog.magaza.celikpanel.net`.
3. Under **What is this domain for?** choose **Website**; **Forwarding** if the domain only sends its visitors to another address, then write the **Target URL** and pick the **Redirect type** (301 or 302); or **DNS only (no website)** if the site is hosted elsewhere. A forwarding domain can become a website later under **Site type**.
4. Leave **Enable SSL (Let’s Encrypt)** ticked if the domain already points to this server.
5. Press **Create domain**.

If you asked for a certificate, the window waits for it, up to about a minute. Leave it open; nothing is sent twice. When the certificate could not be issued, the site is still created and works without HTTPS; request it later as described in [Certificates and HTTPS](#https).

## The overview {#overview}

A domain's page has one row of sections: **Overview**, **Site**, **Applications**, **Programs**, **Files**, **Mail**, **Databases**, **Domain & DNS**, **Security**, **Backups** and **Advanced**. You see only the sections that apply to the domain and to you. A section with several parts lists them under **On this page**. A section your plan does not include stays in its place, faded and with a lock; it says who can add it.

The line under the domain's name shows its **Type**, **PHP version**, **SSL**, **Disk usage** and **Traffic** this month.

**Connecting this domain**, on **Overview** and under **Domain & DNS**, says whether the name points to this server. Until it does, nothing hosted here answers for it. It offers two routes; enter the values at the company you bought the domain from:

- **Route A** hands DNS to this server's nameservers. Mail records and certificates are then managed for you.
- **Route B** keeps DNS at your current provider; you add only the address records shown.

A change at the registrar can take from minutes to several hours to spread. The card checks again by itself every half minute for 30 minutes; **Check again** checks at once. Do not change the records again while it says the change is spreading.

## Site settings {#hosting}

The **Site** section holds what the site is and how visitors reach it:

- **Site type**: the **Project type**: **PHP**, **Static**, **Node.js**, **Proxy** or **Forwarding**. Choose one and press **Apply**.
- **PHP settings**, below, and **Redirects**, if your plan includes them.

Ready-made applications such as WordPress are in the **Applications** section, right after **Site** (see [Applications](guide:apps-wordpress#catalogue)). A program you upload and the AI and automation apps are in the **Programs** section (see [Programs](#programs)).

The **Names** part of **Domain & DNS** holds the **Document root**, **Redirect to www** and **Domain aliases**, extra names that show the same site. The document root is shown as your FTP, SFTP and SSH logins see it, for example `/example.com/public_html`. It belongs to the site and does not change. **Protected folders** are under **Security**.

### PHP version {#php}

A new website starts as a static site. To run PHP, go to **Site type** in the **Site** section, choose **PHP**, pick a version and press **Apply**. To change the version later, go to **PHP settings** in the same section, choose it under **PHP version** and press **Apply**. Only versions installed on the server are listed; if **PHP-FPM** is missing, the administrator installs it from **Components**.

## Programs {#programs}

The **Programs** section is there when your plan includes programs or AI apps, or when the site already runs one. It holds **Programs and Python apps**, for a program you built yourself or a Python web app, and **AI & automation** (see [AI and automation apps](guide:ai-apps#ai-apps)). The program or the app then serves the domain over HTTPS; removing it gives the site back the type it had. A domain runs one of them at a time, and a Node.js site neither, so there the section shows only what the site already runs, or is not there.

## Checking uploaded files for viruses {#program-scan}

A program that takes files from visitors can ask this server's virus scanner about them. Tick **This program may have uploaded files checked for viruses** below the program and press **Save**; on a Node.js site the box stands below its environment variables. It is off until you do. A running program is restarted by the save.

The program does the asking itself, and it decides what happens to a file with a virus. The panel gives it the scanner's address in the variable `CLAMD_SOCKET`; if you set that variable yourself, yours stays. The address speaks the clamd protocol, which most languages have a ready library for: `PING`, `VERSION` and `INSTREAM`, with files up to 25 MB. Your program should also know what to do when the answer is an error, because the server may have no scanner or the scanner may be starting.

- The permission counts for everything that runs with the website's account: its program, its PHP and its scheduled tasks. Other websites cannot use it.
- It stays when you install the program again, and goes when the website is deleted. Restoring a backup of the website does not change it; a website created anew starts with it off.
- Without the permission the server refuses the program's connection (“permission denied”), and the file is not checked. Let your program treat that, and every answer that ends in `ERROR`, as “not checked”, never as “clean”.
- If the server has no virus scanner, the page says so. The program works normally; the scan counts by itself once the administrator has installed ClamAV.

## Certificates and HTTPS {#https}

Open **Security**; its first part is **Certificate (HTTPS)**:

1. On **Free certificate (ACME)**, check the **Email address** and keep **Enable automatic renewal** on.
2. Press **Get certificate**.

The certificate authority must reach the domain at this server, so finish **Connecting this domain** first. A free certificate renews by itself. **Custom certificate** takes a certificate you bought: paste the **Certificate (PEM)** and the **Private key (PEM)** and press **Upload certificate**.

**Force HTTPS** sends every visitor to `https://`. Turn on **Enable HSTS** only when HTTPS works for good.

If **SSL** says **Configured — needs attention**, the certificate exists but the web server or mail server does not use it yet. Open **Security** and press **Retry activation**.
