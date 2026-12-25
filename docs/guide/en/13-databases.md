---
id: databases
title: Databases
roles: [admin, reseller, customer]
topics: [domain.databases#domain-databases, databases#databases-page]
keywords: [database, mysql, mariadb, postgresql, user, password, phpmyadmin, phppgadmin, privileges]
---

A website such as WordPress keeps its content in a database. CelikPanel creates MariaDB (MySQL) and PostgreSQL databases on the server, with a user for each. A local MySQL server running in MariaDB's place is not managed: CelikPanel does not change its database accounts, and the server's administrator does that on the server itself.

## In the domain's Databases section {#domain-databases}

The quickest way is from the domain itself. Open the domain, then its **Databases** section, and press **Create database**:

1. Type a **Database name**. The panel puts the domain in front of it: for `magaza.celikpanel.net` and `shop`, the full name is `magaza_celikpanel_net_shop`.
2. Choose the **Database engine**.
3. Choose a **Password**.
4. Press **Create database**.

A user with the same name and `_user` at the end, here `magaza_celikpanel_net_shop_user`, is created with full access. Your application connects to `localhost` with that name, user and password.

## The Databases page {#databases-page}

**Databases** in the menu lists every database you may see: an administrator sees every database on the server with its **Owner**, a reseller their customers' databases, a customer their own, grouped by domain. Passwords and the contents of a database are never shown here.

- **Open** opens the database in CelikDBManager, in a new window, signed in as the database's user. When the tool cannot open it (the tool is off, the user's password is not kept in the panel, or the browser blocked the window), Open takes you to the database's domain, at its **Databases** section, which says why and what to do.
- CelikDBManager opens light or dark, as the panel looks at that moment. After you change the panel's look, open the database again. If you once chose light or dark in CelikDBManager's own settings, it keeps your choice and does not follow the panel.
- The database's name takes you to its domain, at its **Databases** section, with its connection details and users.
- **More › New password…** gives one of the database's users a new password. Programs that use the old password stop connecting until they get the new one; an application CelikPanel installed gets it automatically.
- **More › Delete…** deletes the database and all its data once you type its name. Its users are not deleted; deleting the database in its domain's **Databases** section also removes the user created with it.
- **Add database** asks **For which domain?** and opens that domain's **Databases** section with its form.

What belongs to the server is not on this page. An administrator turns connections from outside on or off on **Security**, under **Open to the outside**, and finds the account CelikPanel connects to MariaDB or PostgreSQL with on that service's page in **Components**.

## phpMyAdmin and phpPgAdmin, where still installed {#web-tools}

phpMyAdmin and phpPgAdmin are no longer installed new: CelikDBManager, which comes with CelikPanel, replaces them. On a server where one is still installed, it works as before: **Database web tools** in the domain's **Databases** section has **Open phpMyAdmin** (MariaDB) or **Open phpPgAdmin** (PostgreSQL). The tool opens in a window of its own, at the panel's address on its own port (1924): the button makes a one-time pass that is valid for a minute and works only in this browser, signed in to the panel. While the tool is open, your panel sign-in, the licence, a suspension and your role are checked again at every request; when your panel session ends, the tool closes too. Using a tool counts as using the panel: a click, a key or a scroll in the tool's window keeps your panel sign-in, at most once a minute. A tool page that refreshes or checks by itself does not, so a tool window left open ends with the panel's idle setting. An old or unusual browser that does not send the headers saying where a request comes from (fetch metadata) is signed out after the idle setting even while you work in a tool. The tool's window works only from the network address it was opened from. Sign in with the database user and its password. phpMyAdmin shows only that user's databases; phpPgAdmin lists every database on the server by name and opens only those the user may connect to.

If the browser blocks the new window, a link valid for a minute appears under the button. Import large files with the database's own **Import** in the panel: the tools take only smaller files, and phpMyAdmin's Import page names its limit. The box checks by itself whether port 1924 answers from this browser. If it does not, either a firewall in front of the server closes it (the server's owner lets TCP 1924 in there) or this browser has not yet accepted the panel's certificate for that port (open the address the box links once and accept it).

The administrator's **Databases** page names the one still installed, with the way to its entry in **Components**, where it is removed once nobody uses it. If the box says port 1924 is not free (the panel itself, a Node.js site or another program uses it), it says there, and in **Problems now**, what to do.

## Passwords {#passwords}

CelikPanel keeps database passwords sealed and never shows them again. If you lost one, give the user a new password and put it into your application's configuration file. When your plan's database count or the disk is full, new databases are refused; see [Limits and suspension](guide:limits#disk).

:::warning
Deleting a database deletes all its data. Take a backup first in the domain's **Backups** section.
:::

## A user that owns tables {#user-owns-objects}

On PostgreSQL, removing a user you added to a database can be refused: the user owns tables or other objects in this database, so it was not removed and nothing was changed. This happens on databases that belong to CelikPanel's own database account, which never takes over what a user made.

The server's administrator first hands those objects to the database's own user, the one created with the database (for `example_com_shop`, `example_com_shop_user`), with one command on the server, then removes the user again from the panel. For the user `example_com_shop_reader`:

```
sudo -u postgres psql -d example_com_shop -c 'REASSIGN OWNED BY "example_com_shop_reader" TO "example_com_shop_user";'
```

A customer or a reseller asks the server's administrator to do it.
