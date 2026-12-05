/** Converte 'AAAA-MM-DD...' em 'DD/MM/AAAA'; devolve o valor original se não reconhecer o formato. */
export function formatarPrazo(prazo: string): string {
  const [ano, mes, dia] = prazo.slice(0, 10).split('-');
  return ano && mes && dia ? `${dia}/${mes}/${ano}` : prazo;
}
