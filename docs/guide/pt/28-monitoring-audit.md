---
id: monitoring-audit
title: Monitoramento, log de auditoria e avisos
roles: [admin]
topics: [monitoring, audit]
keywords: [cpu, memória, disco, carga, gráfico, auditoria, log, histórico, quem fez o quê, aviso, alerta, disponibilidade, serviços, e-mail]
---

## Monitoramento {#monitoring}

**Monitoramento** começa com **Problemas atuais** e **Alertas** e depois desenha **Processador**, **Memória**, **Disco (/)** e **Carga (1 min)**: cada ponto é a média de 30 segundos, guardada por 30 dias; escolha de **1 hora** a **30 dias**. O cartão do disco acrescenta a velocidade de leitura e gravação, e o da carga, a rede de entrada e de saída. Quando o processador ou a memória chega a 90%, os cinco processos mais ativos desse momento aparecem abaixo do gráfico.

**Serviços** lista cada serviço instalado: desde quando está em execução, os reinícios na última hora, o processador e a memória. **Sites** pede a página inicial de cada site a partir deste servidor a cada 5 minutos e mostra se ele responde e quantos dias faltam para o certificado vencer.

Um problema que dura mais que o intervalo definido em **Configurações de alertas** (10 minutos por padrão) se torna um alerta. Os alertas são enviados por e-mail somente aos administradores cujo endereço está confirmado em **Minha conta**, no máximo quatro e-mails por hora. Enquanto o painel ou o servidor está parado, não há alertas: use também um verificador de disponibilidade externo para sites importantes.

## Log de auditoria {#audit}

**Log de auditoria** lista quem fez o quê, do mais recente ao mais antigo: **Horário**, **Usuário**, **Ação**, **Detalhe** e **IP**. O que foi feito com **Entrar como** mostra os dois nomes. A página mostra os 200 registros mais recentes, ainda sem filtro nem busca; Início mostra os mais novos em **Atividade recente**.

Se o log parecer vazio em um servidor que já foi usado, recarregue a página: talvez a lista não tenha sido lida.

## Avisos {#notices}

| Onde | O quê |
|---|---|
| Início, **Requer atenção** | Um serviço parado, o firewall desativado ou não salvo, problemas de renovação de certificados, e-mail sem filtro antispam. |
| Início | Uma nova versão do painel, atualizações do sistema, problemas de licença. |
| **Usuários**, **Avisos de tráfego e de disco** | Contas e cotas de revendedores com 80% ou 100%. |
| **Monitoramento**, **Alertas** | Problemas que duraram mais que o intervalo do alerta; Início mostra quantos são novos. |
| E-mail | Alertas do monitoramento para administradores confirmados, avisos de uso, detecções de malware, avisos de emergência de segurança para clientes. |
