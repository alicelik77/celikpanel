---
id: files-access
title: Files: file manager, FTP, SFTP and SSH
roles: [admin, reseller, customer]
topics: [domain.files#file-manager, domain.files.access#ftp-sftp]
keywords: [ftp, sftp, ssh, filezilla, upload, download, public_html, key, command line, terminal]
---

There are three ways to reach your site's files: the file manager in the panel, a program such as FileZilla over FTP or SFTP, and a command line over SSH. Each one sees only your own site's folder; the rest of the server stays closed.

## Where to find them {#where}

Open **Domains**, choose the domain and open its **Files** section. It has two parts:

- **File manager** works on the files in the browser.
- **FTP, SFTP and SSH** turns on access from outside, and shows how to connect.

Your website's files are in the `public_html` folder. A team member (user) sees the file manager if the customer opened it for them, but never **FTP, SFTP and SSH**.

## The file manager {#file-manager}

The **File manager** lists the site's folders and files. With it you can:

- open a folder, and go back with **Go up**;
- **Upload** files from your computer (one file at a time, up to 10 MB; larger ones over SFTP);
- create a **New folder** or a **New file**;
- **Edit** a text file up to 1 MB, such as a configuration file, and save it;
- **Download** or **Delete** a file.

Pictures, archives and other binary files can be uploaded and downloaded, but not edited in the panel. For many files at once, FTP or SFTP is quicker.

:::warning
A deleted file is gone. Before you change or delete something important, download a copy, or take a backup in the **Backups** section of the domain's page.
:::

## FTP and SFTP {#ftp-sftp}

At the top of **FTP, SFTP and SSH**, the **Connection details** block shows everything a program needs, also while access is still closed: whether access is open, the user name, whether a password is set (never the password itself), the SFTP server and port, the FTP server and port, and the start folder. Each value has its own **Copy** button. Where FTP is not installed on the server, the FTP line says so; use SFTP then.

To open access, in the form below the block:

1. Turn on **File access (FTP and SFTP)**.
2. Under **Password for** your user name, choose a password of 8 to 128 characters, or add an SSH key (see [SSH keys](#keys)).
3. Press **Review the change**. The panel lists in plain sentences what will change on the server.
4. Press **Apply the change**. Then connect with the details at the top of the part.

Your site's own folder is named after your domain, for example `/magaza.celikpanel.net`: the files the web server shows are in `public_html` inside it, and a program's files are in `app/bin`. SFTP opens it by itself. FTP, and SFTP for a site with the command line, open the top folder `/`, where your site's folder is listed (with the command line, the start folder shown is `/`): open it there, or save it as the default remote folder in your program. The box **Connect with FileZilla** below shows the same values step by step. FTP is always encrypted (FTP over TLS); plain FTP is not offered. SFTP uses the same user name and password.

CelikPanel does not store your password and cannot show it again. If you forget it, set a new one in the same place.

:::note
The first time you connect over FTP, FileZilla may ask whether to trust the server's certificate. Trust it only if the SHA-256 fingerprint is the one shown in **FTP, SFTP and SSH**.
:::

## SSH keys {#keys}

A key is safer than a password. Under **SSH keys**, paste one public key, the contents of your `.pub` file, for example:

```
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA… you@laptop
```

Never paste the private key, the file without `.pub`. Some servers accept only keys for SFTP and SSH; **FTP, SFTP and SSH** tells you when that is the case, and FTP then still uses the password.

## The command line (SSH) {#ssh}

**Command line (SSH)** opens a terminal closed into your site's folder, with basic file tools only. Turn it on only if you need it, in the same way as file access: tick it, then **Review the change** and **Apply the change**. Connect with the same user name and your password or key:

```
ssh -p 22 user@magaza.celikpanel.net
```

Use the host, port and user name **FTP, SFTP and SSH** shows; they may differ from this example. If **Command line (SSH)** is not part of your subscription's plan, the page says so. File access is not affected, and your provider can add it.

## When SSH cannot be turned on yet {#ssh-tools}

The command line takes its tools from the server. If the server lacks some of them, **FTP, SFTP and SSH** says which ones, and the SSH option stays hidden until they are there. FTP and SFTP keep working meanwhile.

- **Customers:** the server administrator has to install the tools. Ask your provider; the option appears there once they are installed.
- **The administrator** sees the missing tools with their official package names and an **Install the tools** button. The option appears as soon as they are installed.

An account that already had the command line keeps it meanwhile, without the missing tools.

## Common messages {#messages}

| The page says | What to do |
|---|---|
| File access is not part of this subscription's plan | Use the file manager, or ask your provider to add file access. |
| This subscription is not active | Access can only be closed now. Your provider renews the subscription. |
| This server accepts only SSH keys | Add a key under **SSH keys**. FTP still uses your password. |
| FTP is not installed on this server | Use SFTP; it works with the same user name and password. |
| This domain has no website files | Give the domain a website in its **Site** section first. |

For any other message, read it as [Reading a state and getting help](guide:reading-states#problem) explains: it says who has to act and what to do next.
