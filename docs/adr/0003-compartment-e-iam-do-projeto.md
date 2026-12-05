# 0003: Compartment dedicado e acesso por grupo IAM

Status: aceito. Compartment `DunaCloud` e grupo `duna-tf-state` criados e
aplicados; bucket movido in-place.

## Contexto
Hoje o bucket do state está no compartment raiz (a tenancy), e o acesso é pela
chave do meu usuário. O ADR 0002 decidiu restringir o acesso ao state a membros
de um grupo IAM. Políticas IAM da OCI só concedem acesso (não negam), e os
administradores da tenancy continuam com acesso total.

## Decisão
- Criar um **compartment dedicado** ao Duna Cloud, filho da tenancy, via
  Terraform no `bootstrap`.
- **Mover** o bucket `tfstate` para esse compartment (o `compartment_id` do
  bucket é atualizável; o objeto do state não é recriado) **[confirmar no plan:
  deve aparecer "update in-place", nunca "replace"]**.
- Criar um **grupo IAM** para o Terraform e colocar meu usuário nele **[a
  conferir se a tenancy usa Identity Domains, o que muda o recurso do grupo]**.
- Criar uma **política** que dá ao grupo apenas `OBJECT_INSPECT`,
  `OBJECT_CREATE`, `OBJECT_DELETE` e `OBJECT_READ` **no bucket do state**
  (permissões exigidas pelo backend `oci`).
- O bucket continua exclusivo do state (separado dos backups, ADR 0001/0002).

## Alternativas
- Manter no compartment raiz: qualquer política ampla na tenancy alcança o state.
- Recriar o bucket no novo compartment e migrar o state: mais passos e risco
  de perder o state; só se o `plan` mostrar "replace".

## Consequências
- Administradores da tenancy ainda acessam o bucket; a restrição vale contra
  todos os outros grupos.
- IAM entra no state do bootstrap (local): criar recursos de IAM exige permissão
  de administrador na primeira vez.
- Um erro na política pode me trancar fora do state. Mitigação: manter a chave
  de administrador à parte até validar o acesso pelo grupo.
- Observado na aplicação: depois de mover o bucket, o acesso aos objetos deu
  404 (`BucketNotFound`) por alguns minutos (atraso de propagação), embora o
  objeto estivesse intacto no console. Esperar antes de investigar.
- **Não verificado:** a restrição pelo grupo. Como o meu usuário também é
  administrador, o acesso funciona mesmo sem a política; testar com um usuário
  que só esteja no grupo `duna-tf-state` é um passo futuro.
- O compartment passa a ser o `compartment_id` padrão dos próximos recursos
  (rede, instâncias do k3s).
