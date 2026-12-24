#!/usr/bin/env python3
"""Private SQL-data fixture for genuine Alpha64/schema38 copies.

This is not hosting, API, DNS provisioning or installed-server admission. There
is deliberately no CLI, canonical-path writer, restore or cleanup operation.
The caller must first obtain a standalone copy through its disposable-lab guard.
Both public functions require Linux, private owner-only directories/files and no
sidecars. The source is read through a descriptor, never opened with SQLite.
Failed output directories remain evidence; a missing manifest is not success.
"""
from __future__ import annotations

import hashlib
import json
import os
from pathlib import Path
import re
import sqlite3
import stat
import struct
import sys
import tempfile
import time

BASELINE_COMMIT = '3ee8dac009c7e3db1d940f9b8be078e186693a80'
MIGRATIONS = {
    38: 'ef6821f3243832de5d19351a31e70db19c6df86f31679971ff77906c349db534',
    42: '4075629507fd66f6d028bafc373bbc97a1d249b513116865b432d022327101a0',
    # Migration 43 (request identities, D-029): one new table, no old one changed.
    43: 'a0b5c4247f83f86d4daa700baf272f5a666c0f688ede53e1707285126c96b7c0',
    # Migration 44 (managed site files, D-031): one new table, no old one changed.
    44: '55efb384c7d1b02c48932367dad06a2086f8ffcc62ca23ad24ae7e5603e9189b',
    # Migration 45 (audit details, Node application account; D-038): two NULL
    # columns added to old tables (audit_logs.details, sites.app_run_as).
    45: '0a5d618bff71cf791ea4ddf54d574b469703f65667627e266483bc2c0b094ca1',
    # Migration 46 (PostgreSQL majors side by side, alpha.108): one NULL column
    # added to an old table (database_servers.cluster) and one new table.
    46: '6ae063137eaa421a6209c22f3cc5bc185f22f5bf95042c4d05a36a40991bbd69',
    # alpha.114, all additive: 47 panel port changes (one table); 48 reseller
    # pools (one table, NULL sessions.impersonator_id and audit_logs.acting_as);
    # 49 account links (one table, NULL users.email_verified_at, one trigger);
    # 50 protected folders, redirects, recovery codes (four tables); 51 mail
    # autoresponders (one table).
    47: '0d2c9c230782c3d0472f253272f88fe1ba33a0fa336f539d39bd3348a3a04c6f',
    48: 'c115ee95a9040494d2dfc5ceb9505e3ab2bcb8df73303efab59fc23021815d17',
    49: '425c64c71e63f97aeb5800f1756b8c7a0f7270855ffbf930298621fd26133cf4',
    50: '8d23755703e8b2dd84e8609c8acdcf9c1a53231dc3ff953be3e57259df18ba65',
    51: 'd7cbcde932eda215d26af51a4477ad5de66a63ee61c5bfdcbc4f89e0ba669ece',
    # alpha.117: 52 rights sets (five tables, NULL subscriptions.starts_at,
    # ends_at, suspend_reason and suspended_at, four triggers; it also writes
    # rights_sets rows for existing plans, plan-less subscriptions and pooled
    # resellers, and gives a customer without a subscription a new
    # 'Unlimited' one, verified by _unlimited_subscriptions_52); 53
    # suspension (five tables); 54 transfers (one table, one trigger).
    52: '60a76230c1142db0e2e6ad715400101a5f40ced3ac3a25bd80c5389102fb8561',
    53: 'e2966efa9fb98e5e6bd4e5bcc1372edb2e857222ed66c1dab0193704cb38aef1',
    54: '921c62f4c73b21071d91f263fca4a3ca93f9857540db3dd446fb77d1ec63d99b',
    # alpha.117 (D-043): 55 security emergency (six tables, no old one changed).
    55: '3c7ebe17eed3d48122fbf01ceb87003a269abd94daea6598a835ab1860fe0703',
    # alpha.117: 56 transfer credential rotation (two tables, no old one changed).
    56: 'a9453db6b3fb5ee946183707c0c6026642c51ab6875bd3b1da9ccf3645765782',
    # alpha.118: 57 usage limits (six tables, NOT NULL DEFAULT 0 columns on the
    # newer reseller_pools, reseller_plans and subscription_suspensions; it
    # resets every old subscriptions and service_plans bandwidth_quota_mb to
    # 0, verified by _bandwidth_reset_57, and writes one rights notice per
    # administrator); 58 application catalog operations (one table); 59
    # WordPress tools and malware scans (five tables); 60 remote backups
    # (three tables); 61 service apps (three tables).
    57: 'cb5b92e47b140673dab098484a0a5580b06830610e6cfb70e3a35ce323403ae7',
    58: 'c383667c1e7b91d733ef733a84d81ffb632a1801fe15ef9f9321295875cbcac5',
    59: 'c45aa19999b34f438cbfc7d21ebd1642b4e514bfee2497d8f4ff42892112c905',
    60: '14a1836f9b469d59abb37346651de96f0687f786db0d20fb78db0199cf4d99c8',
    61: 'b7fdaa9ef9fff2b1bae30ab8b90ead624f427ec84e18052724647a51855cd2f0',
    # alpha.119: 62 the first-login tour's state (one table and a trigger that
    # removes a row with its user; no old table or row changed).
    62: '8a0377bf59fb80273b7551398db13d5d7a60dbe621e260a50cd5c2fafc801141',
    # alpha.119: 63 runtime apps (three tables and their indexes; no old table
    # or row changed).
    63: '2379664c93bb0636f4c418919a66937bc9eec031148896dc38a9a338c8f9af1e',
    # alpha.126: 64 monitoring history (one table, one NULL column on the old
    # metrics_samples; no old row changed).
    64: 'a19cc57ae4b5751df9c5cc17bb8544e653ebe09d2aa79927c75013618aa901ac',
    # alpha.127: 65 monitoring alerts (three tables, four NULL columns on the
    # old metrics_samples; no old row changed).
    65: 'c53809ccd606d926bb5606f92dee61795538f73cce6f98c866fbdd2bef3dad30',
    # alpha.128: 66 site setting limits (two tables; NOT NULL defaults on the
    # old service_plans and subscriptions, which every old row holds), 67
    # outgoing mail limits (six tables, a seeded row, four setting_policy
    # rows), 68 web server settings (five tables), 69 visitor statistics (one
    # table), 70 remote API tokens (one table, one index), 71 additional
    # FTP/SFTP logins (one table, one index, one setting_policy row), 72 panel
    # operations (three tables, five indexes two of them on the old
    # audit_logs, three NULL columns on the old sessions). No old row changed.
    66: 'c770104cc8822d9681b3bf50c03fbfff083b25dccc7af09d46336f271e8237b6',
    67: '7f0ef43949ae02e94224d77816d25e15c782c9735faf0a2832532366af600e6f',
    68: 'd1f34d240576378ef0222be6e0161acd77358ddde9822f27fc105af81ee443c3',
    69: 'e19867fd354b8bae8a5cc2d96ce433dcf7d67f6ab2c68ecae0a4242027d6054d',
    70: '76f440497a072a82335dc052a2813f30a15206fa1048c44b497d68b613f470f6',
    71: '7810ff00bebbdd3951eb4321990b103014e80b32395001c3b3fa0f6e239e9d14',
    72: '92d09a9d1c3c89f07d78a0be60da059c8826dcc12f11f5ffd17d58d5170b294e',
    # alpha.129: 73 outgoing mail resume baseline (two NOT NULL DEFAULT 0
    # columns on mailbox_outgoing, a table of 67, not an old one; no table
    # added, no old row changed).
    73: '1294e890ed6856685383ae68d42ef7d4bd09560d41c540eca988e188050b93d4',
    # alpha.129: 74 remote access to databases (one table, one index; no old
    # table or row changed).
    74: 'd021b35c13946479796d0c7e7449ffcc1e6868c054a62cfb836bf94ac0741777',
    # alpha.130: 75 timed remote database access (one NULL column and one
    # partial index on database_remote_rules, a table of 74, not an old one;
    # no table added, no old row changed).
    75: '7145528fd1a40957303bfe74f4004a645ac439ce129207057ca629ad4d10daf7',
    # alpha.130: 76 mailbox recovery (two tables, one index; no old table or
    # row changed).
    76: '5cee162e561fa3be27614ef5a4d7de0b1838d1be749e00f582f18a2aecd28ad5',
    # alpha.130: 77 mail relay and other mail server settings (three tables;
    # the two single-row settings tables get their row; no old table or row
    # changed).
    77: '9bf25b1c18b8b3c48c0bc73d85625a39a9c2511a178a2acd4b76704159d899df',
    # alpha.134: 78 which name a domain's mail programs are told (one NOT NULL
    # DEFAULT 0 column on the old domains; set to 1 only for a domain whose
    # active certificate secured mail, verified by _mail_client_name_78; no
    # table added, no other old row changed).
    78: '2d167085c0881f9fc2e838583c1cd316302f0850b5c27e4204f32696a8bd67c2',
    # alpha.134: 79 database rights by exact name (two new tables, empty after
    # the migration: database_grant_forms and database_grant_form_engines; no
    # old table or row changed).
    79: '863ff7e77e5a4b22c230e4ba25adbfe64871a450567a7a2389bac6f01b33ef29',
    # Security release (20 November 2026): 80 the one name rule (six
    # triggers on domains, domain_aliases and subscriptions; no table,
    # column or row added or changed).
    80: '23da9e62270719c0aa8654b113f8ef3290508af097aca1201cdd5ecc740a85e4',
    # Fix round after the alpha.142 lab (21 November 2026): 81 the six
    # triggers of 80 again, with one's own subdomain under a server name or an
    # administrator's name let through (no table, column or row added or
    # changed).
    81: 'cb26749769585736fc7a37382a9d091fd98d579a460474ae074b68af78f1a984',
    # A program that compiles code while it runs (5 December 2026, D-049): 82
    # one NOT NULL DEFAULT 0 column on runtime_apps (a table of 63, not an old
    # one) and rows of permission:program_jit in rights_set_items (a table of
    # 52) for explicit sets that hold permission:program_apps; no table added,
    # no old table or row changed.
    82: 'baa995844674571025206625b681df18c03b3504a9c5057d14f966df2282f4f7',
    # Apache's site files in the ledger (19 December 2026, D-055 slice A1a):
    # 83 rebuilds managed_site_files (a table of 44, not an old one) to allow
    # the kind apache_vhost: a new table with the same columns, defaults,
    # checks, foreign keys and uniqueness, every row copied with its id and
    # values, the AUTOINCREMENT counter carried over (never lower than the
    # copied rows' ids), the old table dropped, the new one renamed and its
    # index made again. No column is added, no table is added, no old table
    # or row is changed.
    83: '2cf213f3b89b103d5bf0cfe913a40457e0f594c96de86ab66cd9d07a2a1d6bcf',
    # Copying mail from another server (20 December 2026): 84 adds the table
    # mail_copy_runs, one row per mailbox per copy run, with its indexes. No
    # column is added to an old table, no old table or row is changed.
    84: '5e11fb04bc3ec6f776f9856278b8c4e1a031508935fe1d84f99a533c296b129f',
    # Forwarding to several addresses, and keeping a mailbox's mail too
    # (21 December 2026): 85 adds one NOT NULL DEFAULT 0 column,
    # keep_in_mailbox, to the old email_forwardings. No table is added and no
    # old row is rewritten: every old row holds the default.
    85: 'caa7bdee787e8e22f04cde8e74c3e52d3ca53da9d0814601e9543273a34a92dd',
    # Search inside messages (21 December 2026): 86 adds the table
    # mail_search_index, the server's one row of the index's wish, its state
    # and its background pass. No column is added to an old table, no old
    # table or row is changed.
    86: 'e0c627f8ef0e0e8afa731af827d0f3a6c6c4378d6426c1294ccf462785fbf150',
    # Nightly copies of mailboxes (23 December 2026): 87 adds the tables
    # mail_night_settings (one row) and mail_night_copies with its index. No
    # column is added to an old table, no old table or row is changed.
    87: '08eba60f943db4e8aa6e64f38274b2b22a4b2a75cc8496e4a2f4100fcb36cb12',
    # Remote copies of mailboxes (23 December 2026): 88 adds the tables
    # mail_remote_plans, mail_remote_stores, mail_remote_copies and
    # mail_remote_engine (one row). No column is added to an old table, no old
    # table or row is changed.
    88: '51a83da93deec68b8415c176fd3e48c7ca0b65ba2392f2a8775c4909ba2dea28',
    # The ready plans (beta.8, 23 December 2026): 89 adds the column ready_rule
    # to rights_sets (a table 52 added, not an old one) and six plans with
    # their rights and mail limits. Three of them are added rows of the old
    # service_plans; no old table gets a column, no old row is changed.
    89: '8f8cbaa1471c9919f9145e10d6ff56c39d8f94ebe94fc8b6a5cffb7d78e6ba54',
    # The language of an account (24 December 2026): 90 adds the column language
    # to the old table users, '' in every old row. No table is added.
    90: '49a4003999b13ca3f6682b1217eaac21ee02011f024aac1df76ee124fbc8d4ee',
    # A site's program may ask the virus scanner (beta.10, 24 December 2026):
    # 91 adds the table program_virus_scan. No old table or row is changed.
    91: 'a33fbace5370dc58859e4938b92d356a177cadd9869380d99553ae94f13b944d',
}
# Exact sqlite_schema SQL from the released SQL, including triggers and indexes.
# Tests reconstruct it from unmodified migration bytes, never a downgraded ledger.
SCHEMAS = {
    38: 'e19fe19deee2e280b90be04c15fe4c3bad69ed23e428d0e579c877e9d6eaedcf',
    42: '2754d89b20e2c724c277a7072ac2d837aa41eb2a2a67106b4921e2fa7f015f68',
    43: '48cbd3b47573c2e09feefa4605fc4822df178a719c5e22a7e1c5cb94bb7770f7',
    44: 'afcb7db4bf3b619a605af88277714cbc22e7dbe5279375b80f0eb33f54de06fc',
    45: 'c4eff8ddda771551d6917529d25752fec2a9b93f136f0fb9ee4a8eebcfca908b',
    46: 'b5b65789f63a609cba495807b6c715cead504f6024beaf5cdebde97813c8d084',
    47: 'd025afa7a437f5f9ff0f16432b70e58e59c78eaf96068b7b9283a6a4b93e569e',
    48: 'a785af324439ca04a24f2b1ba69240f2eea7cccabff3937220f8e99735cc105b',
    49: '49772b283c119d3d251ca5a56e0cc0f19de944cef75e5e0e576a47f44e7e7ef4',
    50: '3513baa14abd1254631b1fbcceb3dc2ee0402be99f4a1bd74946ef93d724b492',
    51: 'b8c0866268dca7d7ca232bd6d363a412c988f770b40c5b920fdd0f5bf4bd56b6',
    52: '2c99a5ca6371526a26feea7977a14d41b5e55b87e8b12b5c0f08bf9fdc09e261',
    53: '31a9ff22d4fe320125dca4c77784cf8d4ba7b72061c4cb80f2061156dd5b5267',
    54: 'e286b815a959ab0b3e288ab2765b6f88c87ce06f790e6ade3838a1a44498bf95',
    55: '01067ff45af1f3d4d6570e82796ea6bc78478b3d5c41618769a7d75a3767891d',
    56: '8082cf8319c8d582f89cc10450208279970dd9c7d87c3d401da0d542a8c1f994',
    57: 'd2aac5d1c8e781b64ea232361cecd6e095f9bb6e8e9b846ebe698c5248abda04',
    58: '71baafc1e23efecd146d34ca54f19ef9340a3fe7c4c3dc9381ef00a1a8a0632a',
    59: '87f30dce413ed06825d297ee4c77f2dc2dc8739ed2e2ab7dd61cbe3eb72a3a53',
    60: '8ea008b1a7bf4f97e940db98408de0ae50eaa00d4fed1f0a142290de7e6d09ab',
    61: 'c08629e3e2507c86dc666cb093d15907024bae1a00ef10c8aeadd007ec6a44ab',
    62: '82aca65218fe743294243dd697f9f4beb88adc766a5e62d5aa018883377a8372',
    63: '6ab9906b1962dab71e216bdba1c031d341fe6fdecb48beba10f6964b9b9cfd2b',
    64: '9593e3e87d93bab3a90f312e5341c84042858a74b156a09b7b2539c599e476e6',
    65: '084d65e602b0ce0efb6f61b621fa36112be8f400339e6b668cbeebeec08ba0a0',
    66: 'a625d2863cc7e54d77921c0aaacb310823745e1d5359f27474e6a52d18656ba9',
    67: 'ef6e46ce14365276daae66dbb71990d5040cd2168a2aac56867d3d491263b66d',
    68: '53abe69e1359132f38a4aa86de355a575450bd4cc9f8e607cf69fa66a02a8ac5',
    69: '8c1b2894622bc1b54d2dce2aae3936207e6d8af5dd507b3eec31d23160499e4b',
    70: 'c7e656298361bb003e3d7932de2514ebfd52dac32b8185b6219f680cedb4f8ae',
    71: '824ba28340247067b86698b18c73c05b98deba70abeecf971d4f486453815609',
    72: 'aef97a118e579242ad865d58612597af1c67d64c37b0f14d3d3eb95f985432af',
    73: '5ccf98cff7b6f952e48a7e91d60ce764579f2220cd963bbe77e837be00eb8bdb',
    74: 'afd9d98927955deb2c47f1baaa54555697ec6a00f14ec3b9c5928cc91b82d5e4',
    75: 'd556def4ac31f14d6464e09df447bad2a421ae486f66eb331d2293881393d54a',
    76: '74c13a781b3df839b414dd130d103985236246518f7820a2aa1c8e8f36d18450',
    77: '0ae2d053d88806d865572bacb0efc8d3bb65a09194ccec1543e2ccb26123208e',
    78: 'b37c7ec8ab2efff1fedf38d1af06c2ee44188147eb0a3fbcdf46e5bdca2cb1f3',
    79: 'e31f87ac1a3919eb50864c32987db5e374cf6aafa078a7e29ff38022cffd8168',
    80: 'b802ecd673e5ebb7352c569d8c1bf8a49677403239c13d930ae832171170a66c',
    81: '49075dff80f3cfd6bdaac60c998d65a9e497a80e3c77691f66b0eeb480d0b16d',
    82: '38bac9f8da432694a91f86b9cceb90f873a67932474e38dad1eb389a9e8edde4',
    83: '134257ba104e67dcea7c05cbe63682433e0271ed2468543802171d8f3f8009b6',
    84: '88bc7c669eb9f7ce1514b6c38ba9887a9a7d784026c9584116583d2814915259',
    85: 'd02e5923a83040a4acc31b7fc9725f34113de88dda117d4f35874ca4e8fcf683',
    86: '9c4886243f698fb78a55840b0c22cccd8432df107488756913babea52b5c05e8',
    87: '0287661ba86be8104eb563d797ab3c1c51c893dee7944e22d7129afa224496f4',
    88: '6c56c10964cf31f828377929a02c8412f8deeecd585e9a3a364ca266fc3aa52d',
    89: '4a68d1536c300848a23e0bbf4062beda627593c0eada49c3d3f8a75a14d7cb5a',
    90: '7f44b6a09e9c97b7095bc75a907b53dc9384c73a3aafbbbc807052a37aea4e57',
    91: '2ce03ea752d91944f4b8597ad371f0924d99eed22ff2572435f2cc8a2c8717e4',
}
ADMISSION_SCHEMA = 'celikpanel/lab-populated-database-admission/v1'
MANIFEST_SCHEMA = 'celikpanel/lab-populated-database-manifest/v1'
PURPOSE = 'private-sql-data-fixture-not-hosting'
SIDECARS = ('-wal', '-shm', '-journal')
NEW_TABLES_42 = {'server_setup_state', 'server_setup_plans', 'server_setup_executions',
                 'remote_dns_enrollments', 'remote_dns_clients', 'remote_dns_connections',
                 'remote_dns_zone_ownership', 'remote_dns_records', 'remote_dns_zones', 'remote_dns_origin_history'}
NEW_TABLES_43 = NEW_TABLES_42 | {'request_identities'}
NEW_TABLES_44 = NEW_TABLES_43 | {'managed_site_files'}
# Migration 45 adds no table: it adds one NULL column to two old tables.
NEW_TABLES_45 = NEW_TABLES_44
# Migration 46 adds the database moves table and one NULL column to an old table.
NEW_TABLES_46 = NEW_TABLES_45 | {'postgresql_database_moves'}
NEW_TABLES_47 = NEW_TABLES_46 | {'panel_port_changes'}
NEW_TABLES_48 = NEW_TABLES_47 | {'reseller_pools'}
NEW_TABLES_49 = NEW_TABLES_48 | {'account_links'}
NEW_TABLES_50 = NEW_TABLES_49 | {'site_protected_dirs', 'site_protected_users', 'site_redirects', 'two_factor_recovery_codes'}
NEW_TABLES_51 = NEW_TABLES_50 | {'email_autoresponders'}
NEW_TABLES_52 = NEW_TABLES_51 | {'rights_sets', 'rights_set_items', 'reseller_plans', 'reseller_plan_bindings', 'rights_notices'}
NEW_TABLES_53 = NEW_TABLES_52 | {'subscription_suspensions', 'reseller_suspensions', 'suspension_operations',
                                 'suspension_effects', 'suspension_before_images'}
NEW_TABLES_54 = NEW_TABLES_53 | {'subscription_transfers'}
NEW_TABLES_55 = NEW_TABLES_54 | {'security_emergencies', 'security_emergency_operations', 'security_emergency_effects',
                                 'security_emergency_sites', 'security_emergency_before_images', 'security_notices'}
NEW_TABLES_56 = NEW_TABLES_55 | {'transfer_rotations', 'transfer_rotation_effects'}
NEW_TABLES_57 = NEW_TABLES_56 | {'traffic_daily', 'traffic_collect_state', 'traffic_sources', 'traffic_web_blocks',
                                 'subscription_disk_usage', 'usage_notices'}
NEW_TABLES_58 = NEW_TABLES_57 | {'app_catalog_operations'}
NEW_TABLES_59 = NEW_TABLES_58 | {'wordpress_operations', 'wordpress_site_settings', 'malware_scans',
                                 'malware_findings', 'malware_notices'}
NEW_TABLES_60 = NEW_TABLES_59 | {'remote_backup_destinations', 'remote_backup_policies', 'remote_backup_operations'}
NEW_TABLES_61 = NEW_TABLES_60 | {'service_app_offerings', 'service_app_installs', 'service_app_operations'}
NEW_TABLES_62 = NEW_TABLES_61 | {'user_guide_state'}
NEW_TABLES_63 = NEW_TABLES_62 | {'runtime_offerings', 'runtime_apps', 'runtime_app_operations'}
NEW_TABLES_64 = NEW_TABLES_63 | {'metrics_rollups'}
NEW_TABLES_65 = NEW_TABLES_64 | {'metrics_process_snapshots', 'monitoring_alerts', 'site_uptime'}
NEW_TABLES_66 = NEW_TABLES_65 | {'setting_policy', 'setting_ceilings'}
NEW_TABLES_67 = NEW_TABLES_66 | {'mail_outgoing_settings', 'mailbox_outgoing', 'mail_plan_limits', 'mail_outgoing_hourly',
                                 'mail_outgoing_notices', 'domain_mail_options'}
NEW_TABLES_68 = NEW_TABLES_67 | {'site_web_settings', 'node_site_env', 'log_retention_plans', 'log_retention_subscriptions',
                                 'git_deploy_settings'}
NEW_TABLES_69 = NEW_TABLES_68 | {'site_visitor_stats_daily'}
NEW_TABLES_70 = NEW_TABLES_69 | {'api_tokens'}
NEW_TABLES_71 = NEW_TABLES_70 | {'ftp_logins'}
NEW_TABLES_72 = NEW_TABLES_71 | {'notification_preferences', 'account_notices', 'certificate_requests'}
# Migration 73 adds no table: two columns on mailbox_outgoing (a table of 67).
NEW_TABLES_73 = NEW_TABLES_72
NEW_TABLES_74 = NEW_TABLES_73 | {'database_remote_rules'}
# Migration 75 adds no table: one column on database_remote_rules (a table of 74).
NEW_TABLES_75 = NEW_TABLES_74
NEW_TABLES_76 = NEW_TABLES_75 | {'mailbox_recovery_addresses', 'mailbox_recovery_links'}
NEW_TABLES_77 = NEW_TABLES_76 | {'mail_relay_settings', 'mail_server_options', 'mail_sender_rules'}
# Migration 78 adds no table: one column on the old domains.
NEW_TABLES_78 = NEW_TABLES_77
# Migration 79 adds two tables, empty after the migration (the panel fills
# them later, from what the database engine holds).
NEW_TABLES_79 = NEW_TABLES_78 | {'database_grant_forms', 'database_grant_form_engines'}
# Migration 80 adds no table: triggers only (the one name rule).
NEW_TABLES_80 = NEW_TABLES_79
# Migration 81 adds no table: the triggers of 80 again.
NEW_TABLES_81 = NEW_TABLES_80
# Migration 82 adds no table: one column on runtime_apps (a table of 63) and
# rows in rights_set_items (a table of 52); neither is an old table.
NEW_TABLES_82 = NEW_TABLES_81
# Migration 83 adds no table: it rebuilds managed_site_files (a table of 44,
# not an old one) under the same name, rows, ids, counter and index.
NEW_TABLES_83 = NEW_TABLES_82
# Migration 84 adds mail_copy_runs (copying mail from another server).
NEW_TABLES_84 = NEW_TABLES_83 | {'mail_copy_runs'}
# Migration 85 adds no table: one column on the old email_forwardings.
NEW_TABLES_85 = NEW_TABLES_84
# Migration 86 adds mail_search_index (search inside messages).
NEW_TABLES_86 = NEW_TABLES_85 | {'mail_search_index'}
# Migration 87 adds mail_night_settings and mail_night_copies (nightly copies
# of mailboxes).
NEW_TABLES_87 = NEW_TABLES_86 | {'mail_night_settings', 'mail_night_copies'}
# Migration 88 adds the four tables of the remote copies of mailboxes.
NEW_TABLES_88 = NEW_TABLES_87 | {'mail_remote_plans', 'mail_remote_stores', 'mail_remote_copies', 'mail_remote_engine'}
# Migration 89 (the ready plans) adds no table.
NEW_TABLES_89 = NEW_TABLES_88
# Migration 90 (the language of an account) adds no table.
NEW_TABLES_90 = NEW_TABLES_89
# Migration 91 adds program_virus_scan (which programs may ask the scanner).
NEW_TABLES_91 = NEW_TABLES_90 | {'program_virus_scan'}
# Columns a pinned schema added to an old table, left out of the old-row
# proof and required to be NULL in every old row (52 leaves ends_at NULL even
# where the unused expires_at is set).
ADDED_COLUMNS = {45: {'audit_logs': ('details',), 'sites': ('app_run_as',)},
                 46: {'database_servers': ('cluster',)},
                 48: {'sessions': ('impersonator_id',), 'audit_logs': ('acting_as',)},
                 49: {'users': ('email_verified_at',)},
                 52: {'subscriptions': ('starts_at', 'ends_at', 'suspend_reason', 'suspended_at')},
                 64: {'metrics_samples': ('cpu_peak',)},
                 65: {'metrics_samples': ('net_rx', 'net_tx', 'disk_read', 'disk_write')},
                 72: {'sessions': ('last_seen_at', 'client_ip', 'user_agent')}}
# Columns a pinned schema added to an old table NOT NULL with a fixed
# default, left out of the old-row proof and required to hold exactly that
# default in every old row (alpha.128, 66: the overuse policy and notice
# levels of plans and subscriptions; the two reseller tables it also extends
# are not old tables).
ADDED_DEFAULT_COLUMNS = {66: {'service_plans': (('overuse_policy', 'close'), ('notify_percent_disk', 80),
                                                ('notify_percent_traffic', 80)),
                              'subscriptions': (('overuse_policy', 'close'), ('notify_percent_disk', 80),
                                                ('notify_percent_traffic', 80))},
                         78: {'domains': (('mail_clients_use_own_name', 0),)},
                         85: {'email_forwardings': (('keep_in_mailbox', 0),)},
                         90: {'users': (('language', ''),)}}
# Migration 78 (alpha.134) sets its new domains column to 1, not to the
# default, exactly for a domain whose active certificate secured mail before
# (ssl_certificates.secure_mail = 1, an old table proved unchanged).
MAIL_CLIENT_NAME_78 = ('domains', 'mail_clients_use_own_name')
# The tables each pinned schema after the baseline adds to the 55 of schema38.
# A schema that is not a key here is the baseline itself.
NEW_TABLES = {42: NEW_TABLES_42, 43: NEW_TABLES_43, 44: NEW_TABLES_44, 45: NEW_TABLES_45, 46: NEW_TABLES_46,
              47: NEW_TABLES_47, 48: NEW_TABLES_48, 49: NEW_TABLES_49, 50: NEW_TABLES_50, 51: NEW_TABLES_51,
              52: NEW_TABLES_52, 53: NEW_TABLES_53, 54: NEW_TABLES_54, 55: NEW_TABLES_55,
              56: NEW_TABLES_56, 57: NEW_TABLES_57, 58: NEW_TABLES_58, 59: NEW_TABLES_59, 60: NEW_TABLES_60,
              61: NEW_TABLES_61, 62: NEW_TABLES_62, 63: NEW_TABLES_63, 64: NEW_TABLES_64,
              65: NEW_TABLES_65, 66: NEW_TABLES_66, 67: NEW_TABLES_67, 68: NEW_TABLES_68, 69: NEW_TABLES_69,
              70: NEW_TABLES_70, 71: NEW_TABLES_71,
              72: NEW_TABLES_72, 73: NEW_TABLES_73, 74: NEW_TABLES_74,
              75: NEW_TABLES_75, 76: NEW_TABLES_76, 77: NEW_TABLES_77, 78: NEW_TABLES_78,
              79: NEW_TABLES_79, 80: NEW_TABLES_80, 81: NEW_TABLES_81, 82: NEW_TABLES_82,
              83: NEW_TABLES_83, 84: NEW_TABLES_84, 85: NEW_TABLES_85,
              86: NEW_TABLES_86, 87: NEW_TABLES_87, 88: NEW_TABLES_88,
              89: NEW_TABLES_89, 90: NEW_TABLES_90, 91: NEW_TABLES_91}
# Migration 57 resets bandwidth_quota_mb of these old tables to 0. The old
# value is only inside the sealed row digest, so a reset row is accepted only
# when its digest is reproduced with one of these old values (NULL in 001's
# nullable column, the schema38 default 102400); any other old value stays
# refused until its proof carries the value outside the digest.
BANDWIDTH_RESET_57 = ('service_plans', 'subscriptions')
BANDWIDTH_OLD_VALUES_57 = (None, 102400)


def added_columns(version):
    """Old-table columns added by every pinned schema up to version."""
    added = {}
    for pinned, tables in sorted(ADDED_COLUMNS.items()):
        if type(version) is int and version >= pinned:
            for table, columns in tables.items():
                added[table] = added.get(table, ()) + tuple(columns)
    return added


def added_default_columns(version):
    """Old-table columns with a fixed default added by every pinned schema up to version."""
    added = {}
    for pinned, tables in sorted(ADDED_DEFAULT_COLUMNS.items()):
        if type(version) is int and version >= pinned:
            for table, columns in tables.items():
                added[table] = added.get(table, ()) + tuple(columns)
    return added


MAX_BYTES = 128 * 1024 * 1024
MAX_MANIFEST_BYTES = 16 * 1024 * 1024
MAX_ROWS = 100_000
STAMP = '2000-01-02 03:04:05'
HEX = re.compile(r'[0-9a-f]{64}\Z')
NAME = re.compile(r'[a-zA-Z_][a-zA-Z0-9_]*\Z')


class Refused(ValueError):
    """Evidence or a requested private-copy operation cannot be verified."""


def _json(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=True, separators=(',', ':'), allow_nan=False).encode()


def _sha(raw):
    return hashlib.sha256(raw).hexdigest()


def _identity(info):
    return (info.st_dev, info.st_ino, info.st_mode, info.st_uid, info.st_gid,
            info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns)


def _private_directory(path):
    if sys.platform != 'linux':
        raise Refused('Linux private-copy fixture required')
    path = Path(path)
    if not path.is_absolute() or str(path) != os.path.normpath(str(path)):
        raise Refused('absolute canonical spelling required')
    # Even root must not use a product tree as this fixture output/source area.
    for forbidden in ('/var/lib/celikpanel', '/opt/celikpanel', '/run/celikpanel'):
        if path == Path(forbidden) or Path(forbidden) in path.parents:
            raise Refused('product paths are not fixture workspaces')
    chain = {}
    for parent in (*reversed(path.parents), path):
        info = parent.lstat()
        if not stat.S_ISDIR(info.st_mode) or info.st_uid not in (0, os.geteuid()):
            raise Refused('unsafe directory owner or symlink')
        sticky_root = info.st_uid == 0 and bool(info.st_mode & stat.S_ISVTX)
        if stat.S_IMODE(info.st_mode) & 0o022 and not sticky_root:
            raise Refused('writable ancestor')
        chain[str(parent)] = (info.st_dev, info.st_ino, info.st_mode, info.st_uid, info.st_gid)
    info = path.lstat()
    if info.st_uid != os.geteuid() or stat.S_IMODE(info.st_mode) != 0o700:
        raise Refused('immediate parent must be private mode0700 and owned by caller')
    return chain


def _no_sidecars(path):
    for suffix in SIDECARS:
        try:
            Path(str(path) + suffix).lstat()
        except FileNotFoundError:
            continue
        raise Refused('standalone copy required; sidecar evidence must be preserved')


def _read_private(path):
    """Read stable bytes without SQLite; reject links/devices/metadata changes."""
    path = Path(path)
    parents = _private_directory(path.parent)
    _no_sidecars(path)
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK | os.O_CLOEXEC)
    try:
        before = os.fstat(fd)
        if (not stat.S_ISREG(before.st_mode) or before.st_uid != os.geteuid()
                or stat.S_IMODE(before.st_mode) != 0o600 or before.st_nlink != 1
                or not 0 < before.st_size <= MAX_BYTES or os.listxattr(fd)):
            raise Refused('unsafe private file metadata or size')
        chunks, total = [], 0
        while chunk := os.read(fd, 1024 * 1024):
            total += len(chunk)
            if total > MAX_BYTES:
                raise Refused('file size bound exceeded')
            chunks.append(chunk)
        raw = b''.join(chunks)
        if (_identity(os.fstat(fd)) != _identity(before)
                or _identity(path.lstat()) != _identity(before)
                or _private_directory(path.parent) != parents):
            raise Refused('private source changed while reading')
        _no_sidecars(path)
        return raw, _identity(before)
    finally:
        os.close(fd)


def _write_new(path, raw):
    parents = _private_directory(path.parent)
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW | os.O_CLOEXEC, 0o600)
    try:
        view = memoryview(raw)
        while view:
            written = os.write(fd, view)
            if written <= 0:
                raise Refused('short private output write')
            view = view[written:]
        os.fsync(fd)
    finally:
        os.close(fd)
    if _private_directory(path.parent) != parents:
        raise Refused('private output parent changed')
    fd = os.open(path.parent, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW | os.O_CLOEXEC)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def _admission(value):
    fields = {'schema', 'purpose', 'baseline_commit', 'baseline_migrations_sha256', 'source_sha256', 'nonce'}
    if (not isinstance(value, dict) or set(value) != fields
            or value['schema'] != ADMISSION_SCHEMA or value['purpose'] != PURPOSE
            or value['baseline_commit'] != BASELINE_COMMIT
            or value['baseline_migrations_sha256'] != MIGRATIONS[38]
            or not isinstance(value['source_sha256'], str) or not HEX.fullmatch(value['source_sha256'])
            or not isinstance(value['nonce'], str) or not re.fullmatch(r'[0-9a-f]{32}', value['nonce'])):
        raise Refused('exact Alpha64 private-copy admission required')
    return json.loads(_json(value))


def _connect(path, *, writable=False):
    # path is always the newly-created private copy (or verifier-owned input).
    uri = Path(path).as_uri() + ('?mode=rw' if writable else '?mode=ro&immutable=1')
    connection = sqlite3.connect(uri, uri=True, timeout=0, isolation_level=None)
    connection.setlimit(sqlite3.SQLITE_LIMIT_LENGTH, 1024 * 1024)
    deadline = time.monotonic() + 15
    connection.set_progress_handler(lambda: int(time.monotonic() >= deadline), 1000)
    connection.execute('PRAGMA trusted_schema=OFF')
    connection.execute('PRAGMA foreign_keys=ON')
    connection.execute('PRAGMA temp_store=MEMORY')
    if not writable:
        connection.execute('PRAGMA query_only=ON')
    return connection


def _schema(connection, version):
    if type(version) is not int or version not in SCHEMAS:
        raise Refused('only exact schema38 or schema42 through schema72 is supported')
    objects = connection.execute('SELECT type,name,tbl_name,sql FROM sqlite_schema ORDER BY type,name').fetchall()
    if _sha(json.dumps(objects, ensure_ascii=True, separators=(',', ':')).encode()) != SCHEMAS[version]:
        raise Refused('schema SQL differs from pinned released schema')
    rows = [{'version': v, 'filename': name, 'sha256': digest} for v, name, digest in connection.execute(
        'SELECT version,filename,sha256 FROM schema_migrations ORDER BY version')]
    if len(rows) != version or _sha(_json(rows)) != MIGRATIONS[version]:
        raise Refused('migration filenames or hashes differ from released source')
    if (connection.execute('PRAGMA integrity_check').fetchall() != [('ok',)]
            or connection.execute('PRAGMA foreign_key_check').fetchone() is not None):
        raise Refused('database integrity or foreign-key proof failed')


def _quote(name):
    if not isinstance(name, str) or not NAME.fullmatch(name):
        raise Refused('unsupported SQL identifier')
    return '"' + name + '"'


def _typed(value):
    if value is None:
        return ['null']
    if type(value) is int:
        return ['integer', str(value)]
    if type(value) is float:
        return ['real', struct.pack('>d', value).hex()]
    if type(value) is str:
        return ['text', value]
    if type(value) is bytes:
        return ['blob', value.hex()]
    raise Refused('unsupported SQLite value type')


def _row_digest(row):
    return _sha(_json([_typed(value) for value in row]))


def _projections(connection, expected=None):
    names = [row[0] for row in connection.execute("SELECT name FROM sqlite_schema WHERE type='table' ORDER BY name")]
    if expected is not None:
        names = sorted(expected)
    result, total = {}, 0
    for name in names:
        actual_columns = [row[1] for row in connection.execute('PRAGMA table_info(' + _quote(name) + ')')]
        columns = expected[name]['columns'] if expected is not None else actual_columns
        if not columns or any(column not in actual_columns for column in columns):
            raise Refused('old columns missing')
        sql = 'SELECT rowid,' + ','.join(map(_quote, columns)) + ' FROM ' + _quote(name) + ' ORDER BY rowid'
        rows = []
        for row in connection.execute(sql):
            total += 1
            if total > MAX_ROWS or type(row[0]) is not int:
                raise Refused('row bound or identity unsupported')
            rows.append([row[0], _row_digest(row)])
        result[name] = {'columns': columns, 'count': len(rows), 'rows': rows}
    return result


def _retained(before, after):
    changes = {}
    for name, proof in before.items():
        current = dict(after[name]['rows'])
        if any(current.get(rowid) != digest for rowid, digest in proof['rows']):
            raise Refused('old row missing or changed: ' + name)
        changes[name] = {'before': proof['count'], 'after': after[name]['count'],
                         'added': after[name]['count'] - proof['count']}
    return changes


def _unlimited_subscriptions_52(connection, tables):
    """Migration 52, step 3 (K4): each old customer account without a
    subscription gets exactly one 'Unlimited' subscription and one notice.

    Those rows are the only rows 52 adds to an old table, and the only old
    row they change is sqlite_sequence's 'subscriptions' counter. Every
    other added subscription, and any other counter change, stays refused.
    Returns the expected old-row evidence with that one counter advanced,
    and the number of such subscriptions.
    """
    old_subscriptions = {rowid for rowid, _ in tables['subscriptions']['rows']}
    old_users = {rowid for rowid, _ in tables['users']['rows']}
    subscriptions = connection.execute(
        'SELECT rowid,owner_id,name,plan_id,max_domains,max_databases,max_email_accounts,disk_quota_mb,'
        'bandwidth_quota_mb,status,expires_at,starts_at,ends_at,suspend_reason,suspended_at '
        'FROM subscriptions ORDER BY rowid').fetchall()
    old_owners = {row[1] for row in subscriptions if row[0] in old_subscriptions}
    eligible = {}
    for rowid, username, role, account_type in connection.execute(
            'SELECT rowid,username,role,account_type FROM users ORDER BY rowid'):
        if (rowid in old_users and role == 'customer' and (account_type or 'account') == 'account'
                and rowid not in old_owners):
            eligible[rowid] = username
    added = [row for row in subscriptions if row[0] not in old_subscriptions]
    if sorted(row[1] for row in added) != sorted(eligible):
        raise Refused('migration52 Unlimited subscriptions differ from old customers without one')
    for row in added:
        if (row[2:11] != ('Unlimited', None, 0, 0, 0, 0, 0, 'active', None) or row[12:] != (None, None, None)
                or not isinstance(row[11], str)
                or not re.fullmatch(r'\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}', row[11])):
            raise Refused('migration52 Unlimited subscription differs')
    notices = connection.execute(
        "SELECT user_id,subject,detail FROM rights_notices WHERE kind='unlimited_after_migration' ORDER BY user_id").fetchall()
    if notices != sorted((user, 'customer', name) for user, name in eligible.items()):
        raise Refused('migration52 Unlimited notices differ')
    if not added:
        return tables, 0
    ids = [row[0] for row in added]
    if ids != list(range(ids[0], ids[0] + len(ids))) or ids[0] <= max(old_subscriptions, default=0):
        raise Refused('migration52 Unlimited subscription ids are not the next ones')
    counter = connection.execute("SELECT rowid,name,seq FROM sqlite_sequence WHERE name='subscriptions'").fetchall()
    if len(counter) != 1 or counter[0][2] != ids[-1]:
        raise Refused('migration52 subscriptions counter differs')
    sequence = tables['sqlite_sequence']
    old_rows = dict(sequence['rows'])
    rowid = counter[0][0]
    if rowid not in old_rows:
        return tables, len(added)
    if (sequence['columns'] != ['name', 'seq']
            or old_rows[rowid] != _row_digest((rowid, 'subscriptions', ids[0] - 1))):
        raise Refused('old subscriptions counter differs from the one migration52 advanced')
    rows = [[r, _row_digest((rowid, 'subscriptions', ids[-1])) if r == rowid else d] for r, d in sequence['rows']]
    return dict(tables, sqlite_sequence=dict(sequence, rows=rows)), len(added)


def _bandwidth_reset_57(connection, tables):
    """Migration 57 (alpha.118, D-044): every old subscriptions and
    service_plans row has bandwidth_quota_mb set to 0 (a traffic limit that
    was never measured or applied becomes unlimited).

    Each such row must now hold 0 there, and its sealed digest must be
    reproduced from the current row with bandwidth_quota_mb restored to 0
    (unchanged), NULL or 102400; every other old column is therefore proved
    unchanged. Returns the expected evidence with those rows' digests
    advanced, and the number of rows the migration changed.
    """
    expected, reset = dict(tables), 0
    for table in BANDWIDTH_RESET_57:
        proof = tables[table]
        columns = proof['columns']
        if 'bandwidth_quota_mb' not in columns:
            raise Refused('migration57 traffic column missing from the old-row proof')
        index = columns.index('bandwidth_quota_mb') + 1
        sql = 'SELECT rowid,' + ','.join(map(_quote, columns)) + ' FROM ' + _quote(table) + ' WHERE rowid=?'
        rows = []
        for rowid, old in proof['rows']:
            current = connection.execute(sql, (rowid,)).fetchone()
            if current is None:
                rows.append([rowid, old])  # _retained refuses the missing row
                continue
            if type(current[index]) is not int or current[index] != 0:
                raise Refused('migration57 left a traffic limit in ' + table)
            now = _row_digest(current)
            if now != old:
                if not any(_row_digest(current[:index] + (value,) + current[index + 1:]) == old
                           for value in BANDWIDTH_OLD_VALUES_57):
                    raise Refused('old row changed beyond the migration57 traffic reset: ' + table)
                reset += 1
            rows.append([rowid, now])
        expected[table] = dict(proof, rows=rows)
    return expected, reset


def _mail_client_name_78(connection, table, name, rowid, default):
    """The value migration 78 gives an old row's added column: 1 for a domain
    whose active certificate secured mail, the default for every other one."""
    if (table, name) != MAIL_CLIENT_NAME_78:
        return default
    secured = connection.execute(
        "SELECT EXISTS(SELECT 1 FROM ssl_certificates WHERE domain_id=(SELECT id FROM domains WHERE rowid=?)"
        " AND status='active' AND secure_mail=1)", (rowid,)).fetchone()[0]
    return 1 if secured else default


def _names(nonce):
    main = 'fixture-' + nonce + '.example.test'
    return {'main': main, 'child': 'app.' + main, 'alias': 'alias-' + nonce + '.example.test',
            'username': 'lab_' + nonce, 'email': 'lab_' + nonce + '@example.test'}


def _insert_fixture(connection, nonce):
    names = _names(nonce)
    hosts = (names['main'], 'www.' + names['main'], 'mail.' + names['main'],
             names['child'], 'mail.' + names['child'], names['alias'])
    for host in hosts:
        if connection.execute('SELECT 1 FROM hostname_reservations WHERE hostname=?', (host,)).fetchone():
            raise Refused('fixture hostname already owned')
    for host in (names['main'], names['child'], names['alias']):
        if connection.execute('SELECT 1 FROM pdns_domains WHERE lower(name)=?', (host,)).fetchone():
            raise Refused('fixture name conflicts with existing DNS data')
    if connection.execute('SELECT 1 FROM users WHERE username=? OR email=?', (names['username'], names['email'])).fetchone():
        raise Refused('fixture user already exists')
    ip = connection.execute('SELECT id FROM ip_addresses ORDER BY id LIMIT 1').fetchone()
    if ip is None:
        raise Refused('baseline has no usable IP relation')
    user = connection.execute('INSERT INTO users(username,password_hash,email,role,created_at,updated_at) VALUES(?,?,?,?,?,?)',
                              (names['username'], '!celikpanel-lab-no-login', names['email'], 'customer', STAMP, STAMP)).lastrowid
    subscription = connection.execute('INSERT INTO subscriptions(owner_id,name,max_domains,disk_quota_mb,created_at,updated_at) VALUES(?,?,?,?,?,?)',
                                      (user, 'SQL fixture ' + nonce, 7, 12345, STAMP, STAMP)).lastrowid
    main = connection.execute('INSERT INTO domains(subscription_id,name,status,ip_address_id,created_at,updated_at) VALUES(?,?,?,?,?,?)',
                              (subscription, names['main'], 'active', ip[0], STAMP, STAMP)).lastrowid
    child = connection.execute('INSERT INTO domains(subscription_id,name,parent_domain_id,status,ip_address_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?)',
                               (subscription, names['child'], main, 'suspended', ip[0], STAMP, STAMP)).lastrowid
    alias = connection.execute('INSERT INTO domain_aliases(domain_id,alias,created_at) VALUES(?,?,?)',
                               (main, names['alias'], STAMP)).lastrowid
    # All six reservations are created by genuine schema18 triggers. Only their
    # new-row timestamps become deterministic; never touch prior reservations.
    connection.execute('UPDATE hostname_reservations SET created_at=? WHERE domain_id IN (?,?)', (STAMP, main, child))
    return {'user': user, 'subscription': subscription, 'main': main, 'child': child, 'alias': alias}


def _relations(connection, nonce, ids, version):
    names = _names(nonce)
    if (not isinstance(ids, dict) or set(ids) != {'user', 'subscription', 'main', 'child', 'alias'}
            or any(type(v) is not int or v <= 0 for v in ids.values())):
        raise Refused('fixture ID evidence malformed')
    if connection.execute('SELECT username,email,role,password_hash FROM users WHERE id=?', (ids['user'],)).fetchone() != (
            names['username'], names['email'], 'customer', '!celikpanel-lab-no-login'):
        raise Refused('fixture user relation differs')
    if connection.execute('SELECT owner_id FROM subscriptions WHERE id=?', (ids['subscription'],)).fetchone() != (ids['user'],):
        raise Refused('fixture subscription owner differs')
    for key, parent, status in (('main', None, 'active'), ('child', ids['main'], 'suspended')):
        if connection.execute('SELECT name,subscription_id,parent_domain_id,status,dns_zone_id FROM domains WHERE id=?', (ids[key],)).fetchone() != (
                names[key], ids['subscription'], parent, status, None):
            raise Refused('fixture domain relation differs')
    if connection.execute('SELECT domain_id,alias FROM domain_aliases WHERE id=?', (ids['alias'],)).fetchone() != (ids['main'], names['alias']):
        raise Refused('fixture alias differs')
    expected = sorted([(names['main'], ids['main'], 'primary', ids['main']),
                       ('www.' + names['main'], ids['main'], 'implicit_www', ids['main']),
                       ('mail.' + names['main'], ids['main'], 'implicit_mail', ids['main']),
                       (names['child'], ids['child'], 'primary', ids['child']),
                       ('mail.' + names['child'], ids['child'], 'implicit_mail', ids['child']),
                       (names['alias'], ids['main'], 'alias', ids['alias'])])
    actual = connection.execute('SELECT hostname,domain_id,source_kind,source_id FROM hostname_reservations WHERE domain_id IN (?,?) ORDER BY hostname',
                                (ids['main'], ids['child'])).fetchall()
    if actual != expected:
        raise Refused('fixture hostname reservations differ')


def build_private_copy(source: Path, output_parent: Path, admission: dict) -> dict:
    """Produce a new private copy; never seed an existing or canonical DB.

    admission keys: schema, purpose, baseline_commit,
    baseline_migrations_sha256, source_sha256, nonce (32 lowercase hex).
    Result paths and manifest are private fixture evidence, not publication data.
    """
    admission = _admission(admission)
    source, output_parent = Path(source), Path(output_parent)
    raw, identity = _read_private(source)
    if _sha(raw) != admission['source_sha256']:
        raise Refused('source bytes differ from explicit admission')
    output_parents = _private_directory(output_parent)
    output = Path(tempfile.mkdtemp(prefix='populated-' + admission['nonce'] + '-', dir=output_parent))
    if _private_directory(output_parent) != output_parents:
        raise Refused('output admission parent changed')
    _write_new(output / 'admission.json', _json(admission))
    database = output / 'celikpanel.db'
    _write_new(database, raw)
    connection = _connect(database)
    try:
        _schema(connection, 38)
        before = _projections(connection)
    finally:
        connection.close()
    if len(before) != 55:
        raise Refused('expected all55 historical tables')
    # writable SQLite is confined to the fresh copy, after full schema proof.
    connection = _connect(database, writable=True)
    try:
        if connection.execute('PRAGMA journal_mode=DELETE').fetchone()[0] != 'delete':
            raise Refused('private copy could not use standalone transaction')
        connection.execute('PRAGMA synchronous=FULL')
        connection.execute('BEGIN IMMEDIATE')
        ids = _insert_fixture(connection, admission['nonce'])
        _relations(connection, admission['nonce'], ids, 38)
        after = _projections(connection)
        # AUTOINCREMENT necessarily advances its own existing sequence rows.
        # Verify exact max(id) for only the four inserted AUTOINCREMENT tables;
        # every other preexisting row (including other sequence rows) is exact.
        sequence_before = before['sqlite_sequence']
        changed_ids = {r[0] for r in connection.execute(
            "SELECT rowid FROM sqlite_sequence WHERE name IN ('users','subscriptions','domains','domain_aliases')")}
        filtered = dict(before)
        filtered['sqlite_sequence'] = dict(sequence_before, rows=[r for r in sequence_before['rows'] if r[0] not in changed_ids])
        _retained(filtered, after)
        for table in ('users', 'subscriptions', 'domains', 'domain_aliases'):
            if connection.execute('SELECT seq FROM sqlite_sequence WHERE name=?', (table,)).fetchone() != connection.execute(
                    'SELECT max(id) FROM ' + _quote(table)).fetchone():
                raise Refused('fixture sequence counter differs')
        _schema(connection, 38)
        connection.execute('COMMIT')
    except BaseException:
        if connection.in_transaction:
            connection.execute('ROLLBACK')
        raise
    finally:
        connection.close()
    result_bytes, _ = _read_private(database)
    reread, current_identity = _read_private(source)
    if current_identity != identity or reread != raw:
        raise Refused('source changed during fixture construction')
    manifest = {'schema': MANIFEST_SCHEMA, 'purpose': PURPOSE, 'admission': admission,
                'schema38_sha256': SCHEMAS[38], 'fixture_ids': ids, 'tables': after,
                'source_sha256': _sha(raw), 'populated_sha256': _sha(result_bytes),
                'table_count': 55, 'prior_data_rows_preserved': True,
                'sequence_adjustment': ['domain_aliases', 'domains', 'subscriptions', 'users']}
    encoded = _json(manifest)
    if len(encoded) > MAX_MANIFEST_BYTES:
        raise Refused('manifest exceeds bounded private evidence size')
    # The manifest is only published after independent read-only verification.
    verify_copy(database, manifest, manifest_sha256=_sha(encoded), expected_version=38)
    _write_new(output / 'manifest.json', encoded)
    return {'directory': str(output), 'database': str(database), 'manifest': manifest, 'manifest_sha256': _sha(encoded)}


def verify_copy(database: Path, manifest: dict, *, manifest_sha256: str, expected_version: int) -> dict:
    """Read-only all-old-row/column verification of a standalone private copy.

    Caller must pin manifest_sha256 outside the manifest (its sealed lab plan).
    Original frozen/live WAL files are not accepted or opened by this helper.
    """
    fields = {'schema', 'purpose', 'admission', 'schema38_sha256', 'fixture_ids', 'tables', 'source_sha256',
              'populated_sha256', 'table_count', 'prior_data_rows_preserved', 'sequence_adjustment'}
    if not isinstance(manifest, dict) or set(manifest) != fields:
        raise Refused('manifest shape differs')
    encoded = _json(manifest)
    if (len(encoded) > MAX_MANIFEST_BYTES or not isinstance(manifest_sha256, str)
            or not HEX.fullmatch(manifest_sha256) or _sha(encoded) != manifest_sha256
            or manifest['schema'] != MANIFEST_SCHEMA or manifest['purpose'] != PURPOSE
            or manifest['schema38_sha256'] != SCHEMAS[38] or manifest['table_count'] != 55
            or manifest['prior_data_rows_preserved'] is not True
            or manifest['sequence_adjustment'] != ['domain_aliases', 'domains', 'subscriptions', 'users']):
        raise Refused('sealed manifest differs')
    admission = _admission(manifest['admission'])
    if (manifest['source_sha256'] != admission['source_sha256']
            or not isinstance(manifest['populated_sha256'], str) or not HEX.fullmatch(manifest['populated_sha256'])):
        raise Refused('manifest source binding differs')
    tables = manifest['tables']
    if not isinstance(tables, dict) or len(tables) != 55:
        raise Refused('all55 table evidence required')
    total = 0
    for table, value in tables.items():
        _quote(table)
        if (not isinstance(value, dict) or set(value) != {'columns', 'count', 'rows'}
                or not isinstance(value['columns'], list) or not value['columns']
                or any(not isinstance(column, str) for column in value['columns'])
                or len(set(value['columns'])) != len(value['columns'])
                or not isinstance(value['rows'], list) or type(value['count']) is not int
                or value['count'] != len(value['rows'])):
            raise Refused('table evidence malformed')
        for column in value['columns']:
            _quote(column)
        previous = None
        for row in value['rows']:
            total += 1
            if (total > MAX_ROWS or not isinstance(row, list) or len(row) != 2
                    or type(row[0]) is not int or (previous is not None and row[0] <= previous)
                    or not isinstance(row[1], str) or not HEX.fullmatch(row[1])):
                raise Refused('row evidence malformed')
            previous = row[0]
    database = Path(database)
    raw, identity = _read_private(database)
    connection = _connect(database)
    try:
        connection.execute('BEGIN')
        _schema(connection, expected_version)
        actual_tables = {row[0] for row in connection.execute("SELECT name FROM sqlite_schema WHERE type='table'")}
        migrated = expected_version in NEW_TABLES
        old_names = actual_tables - NEW_TABLES[expected_version] if migrated else actual_tables
        if set(tables) != old_names:
            raise Refused('exact historical table set required')
        for table, proof in tables.items():
            columns = [row[1] for row in connection.execute('PRAGMA table_info(' + _quote(table) + ')')]
            if migrated and table == 'domains':
                columns = [name for name in columns if name not in ('dns_management', 'dns_remote_connection_id')]
            added = added_columns(expected_version).get(table, ())
            added += tuple(name for name, _ in added_default_columns(expected_version).get(table, ()))
            columns = [name for name in columns if name not in added]
            if proof['columns'] != columns:
                raise Refused('every old column must be included in order')
        _relations(connection, admission['nonce'], manifest['fixture_ids'], expected_version)
        expected, unlimited = tables, 0
        if expected_version >= 52:
            expected, unlimited = _unlimited_subscriptions_52(connection, tables)
        traffic_reset = 0
        if expected_version >= 57:
            expected, traffic_reset = _bandwidth_reset_57(connection, expected)
        projected = _projections(connection, expected)
        changes = _retained(expected, projected)
        if migrated:
            for rowid, _ in tables['domains']['rows']:
                if connection.execute('SELECT dns_management,dns_remote_connection_id FROM domains WHERE rowid=?', (rowid,)).fetchone() != ('local', ''):
                    raise Refused('old domain migration40/42 defaults differ')
        for table, added in added_columns(expected_version).items():
            for rowid, _ in tables[table]['rows']:
                row = connection.execute('SELECT ' + ','.join(map(_quote, added)) + ' FROM ' + _quote(table) + ' WHERE rowid=?', (rowid,)).fetchone()
                if row != tuple(None for _ in added):
                    raise Refused('old row of ' + table + ' has a non-NULL added column')
        for table, added in added_default_columns(expected_version).items():
            names = tuple(name for name, _ in added)
            for rowid, _ in tables[table]['rows']:
                row = connection.execute('SELECT ' + ','.join(map(_quote, names)) + ' FROM ' + _quote(table) + ' WHERE rowid=?', (rowid,)).fetchone()
                if row != tuple(_mail_client_name_78(connection, table, name, rowid, value) for name, value in added):
                    raise Refused('old row of ' + table + ' differs from an added column default')
        connection.execute('ROLLBACK')
    finally:
        connection.close()
    again, current_identity = _read_private(database)
    if current_identity != identity or again != raw:
        raise Refused('verification source changed')
    return {'status': 'verified', 'scope': PURPOSE, 'schema_version': expected_version,
            'table_count': len(actual_tables), 'old_table_count': 55, 'old_row_count': total,
            'old_rows_missing_or_changed': 0, 'tables': changes, 'excluded_tables': [],
            'fixture_domain_count': 2, 'fixture_alias_count': 1, 'fixture_hostname_reservations': 6,
            'domain_defaults_40_42_verified': migrated, 'unlimited_subscriptions_52': unlimited,
            'traffic_limits_reset_57': traffic_reset,
            'database_sha256': _sha(raw), 'manifest_sha256': manifest_sha256,
            'global_bytes_equal_to_populated': _sha(raw) == manifest['populated_sha256']}
