---
id: dns-servers
title: DNS e servidores associados
roles: [admin]
topics: [dns.servers, dns.infrastructure#infrastructure-zone]
keywords: [dns, servidor de nomes, ns1, ns2, bind, powerdns, secundário, backup, glue, registrador, transferência de zona]
---

**DNS e servidores associados** mostra qual servidor responde pelos seus nomes e como a internet os vê. O DNS é executado com BIND ou PowerDNS e continua respondendo quando o painel está parado.

## Como ler a página {#reading}

O cartão no topo lê da internet e informa **Motivo**, **Quem deve agir**, **Próximo passo** e **Depois**. **Verificar agora** consulta novamente e não altera nada.

**Seus servidores DNS** mostra cada servidor como **Servidor DNS principal** (as alterações são feitas aqui), **Servidor DNS secundário** (mantém uma cópia e também responde) ou **Servidor DNS único**. "Não foi possível consultar neste momento" significa que não se sabe, não que está com defeito: verifique novamente em alguns minutos.

## Dois servidores {#pair}

O servidor DNS principal envia os domínios dele ao secundário por transferência de zona padrão, e o secundário responde por eles por conta própria; nenhum dos dois precisa do painel do outro. Um secundário é adicionado durante a configuração inicial do servidor, com um código de ingresso (consulte [Configuração inicial](guide:server-setup#join)). Um servidor PowerDNS configurado sozinho é pareado em **Avançado**; um servidor BIND que já está em execução sozinho não pode ganhar um secundário dessa forma.

## No seu registrador {#registrar}

"Uma tarefa no seu registrador" significa que a internet ainda não vê os seus servidores de nomes ou os registros IP deles (glue). Informe no seu registrador os valores que o cartão mostra. O painel percebe isso por si só; os registradores podem levar horas para publicar.

## Alterações feitas fora do painel {#outside}

"Alterado fora do CelikPanel" significa que o DNS foi alterado diretamente no servidor, por exemplo, com `rndc`. O painel mantém a sua alteração. Enquanto ela existir, o painel não publica nenhuma alteração de DNS neste servidor; ainda não é possível devolver o DNS ao painel depois de uma edição assim.

## Avançado {#advanced}

**Avançado** contém o programa DNS (**Servidor DNS autoritativo**), o pareamento e **Conexões com servidores DNS**, para painéis que publicam registros aqui. **Revogar as alterações de DNS** encerra uma conexão assim; as zonas existentes continuam sendo servidas.

## O nome do próprio servidor {#infrastructure-zone}

A configuração inicial cria uma zona para os nomes do próprio painel: endereços do painel, servidores de e-mail e servidores de nomes. Ela é marcada com **Nome do próprio servidor · somente DNS** e não tem site nem caixas de correio. Os registros marcados com **Gerenciado pela configuração do servidor** só mudam quando a configuração inicial é ampliada; os outros registros são seus.
