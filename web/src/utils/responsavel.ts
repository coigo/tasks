export const SEM_RESPONSAVEL = 'Sem responsável';

export function nomeResponsavel(nome?: string | null): string {
  return nome && nome.trim() !== '' ? nome : SEM_RESPONSAVEL;
}
