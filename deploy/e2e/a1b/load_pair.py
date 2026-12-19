#!/usr/bin/env python3
"""A1b fix round 2 (root, inside the disposable lab VM only): loads
certificate and key pairs with the system's libssl the way mod_ssl loads a
virtual host's pair, after OPENSSL_init_ssl with the configuration loaded
(the system's security level applies): SSL_CTX_use_certificate_chain_file,
SSL_CTX_use_PrivateKey_file (PEM), SSL_CTX_check_private_key. No key is ever
printed; only libssl's error reasons are.

Usage: load_pair.py <manifest>  (lines: certificate path TAB key path; an
empty key path is the key in the certificate's file). Prints one line per
pair: "ok" or "refused <reasons>".
"""
import ctypes
import sys

ssl = ctypes.CDLL("libssl.so.3")
crypto = ctypes.CDLL("libcrypto.so.3")
ssl.OPENSSL_init_ssl.argtypes = [ctypes.c_uint64, ctypes.c_void_p]
ssl.TLS_server_method.restype = ctypes.c_void_p
ssl.SSL_CTX_new.restype = ctypes.c_void_p
ssl.SSL_CTX_new.argtypes = [ctypes.c_void_p]
ssl.SSL_CTX_free.argtypes = [ctypes.c_void_p]
ssl.SSL_CTX_use_certificate_chain_file.argtypes = [ctypes.c_void_p, ctypes.c_char_p]
ssl.SSL_CTX_use_PrivateKey_file.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_int]
ssl.SSL_CTX_check_private_key.argtypes = [ctypes.c_void_p]
crypto.ERR_get_error.restype = ctypes.c_ulong
crypto.ERR_reason_error_string.restype = ctypes.c_char_p
crypto.ERR_reason_error_string.argtypes = [ctypes.c_ulong]
crypto.ERR_clear_error.restype = None
# An encrypted key: no passphrase is given (mod_ssl started by systemd has
# none either), and nothing asks on a terminal.
PASSWORD_CB = ctypes.CFUNCTYPE(ctypes.c_int, ctypes.c_void_p, ctypes.c_int, ctypes.c_int, ctypes.c_void_p)
no_password = PASSWORD_CB(lambda buf, size, rwflag, userdata: 0)
ssl.SSL_CTX_set_default_passwd_cb.argtypes = [ctypes.c_void_p, PASSWORD_CB]
ssl.SSL_CTX_set_default_passwd_cb.restype = None

OPENSSL_INIT_LOAD_CONFIG = 0x40
SSL_FILETYPE_PEM = 1
ssl.OPENSSL_init_ssl(OPENSSL_INIT_LOAD_CONFIG, None)


def reasons():
    out = []
    while True:
        code = crypto.ERR_get_error()
        if not code:
            return ",".join(out) or "no reason"
        text = crypto.ERR_reason_error_string(code)
        out.append(text.decode() if text else str(code))


for line in open(sys.argv[1]):
    cert, _, key = line.rstrip("\n").partition("\t")
    key = key or cert
    crypto.ERR_clear_error()
    ctx = ssl.SSL_CTX_new(ssl.TLS_server_method())
    ssl.SSL_CTX_set_default_passwd_cb(ctx, no_password)
    if (ssl.SSL_CTX_use_certificate_chain_file(ctx, cert.encode()) == 1
            and ssl.SSL_CTX_use_PrivateKey_file(ctx, key.encode(), SSL_FILETYPE_PEM) == 1
            and ssl.SSL_CTX_check_private_key(ctx) == 1):
        print("ok", flush=True)
    else:
        print("refused " + reasons(), flush=True)
    ssl.SSL_CTX_free(ctx)
