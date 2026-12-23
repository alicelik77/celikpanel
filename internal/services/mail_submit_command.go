package services

// localMailSubmitCommand is the command a program on this server hands a
// message to, reading the recipients from the message itself: the mail
// server role's own answer (D-056). A feature that needs the command asks
// here and names no program.
//
// Postfix installs it at this path, and so does every other mail server
// package (the path is the common sendmail interface). It must end with a
// status other than 0 when the message was not accepted; Postfix does. A mail
// server that needs another command changes this one place.
//
// Sunucudaki bir programın iletiyi verdiği komut; posta sunucusu görevinin
// tek yeridir.
const localMailSubmitCommand = "/usr/sbin/sendmail -t -i"
