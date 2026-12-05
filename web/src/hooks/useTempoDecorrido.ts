import { useEffect, useState } from 'react';
import type { FilaItem, TarefaAtualView, TarefaFilaApi } from '../schemas/fila';

function textoPreenchido(v?: string | null): string | undefined {
  const t = v?.trim();
  return t ? t : undefined;
}

export function tarefaParaFilaItem(tarefa: TarefaFilaApi): FilaItem {
  const item: FilaItem = {
    id: tarefa.id,
    titulo: tarefa.titulo,
    projetoNome: tarefa.projetoNome,
    prioridade: tarefa.prioridade,
  };
  if (tarefa.complexidade) item.complexidade = tarefa.complexidade;
  const descricao = textoPreenchido(tarefa.descricao);
  if (descricao) item.descricao = descricao;
  const tipo = textoPreenchido(tarefa.tipoDescricao);
  if (tipo) item.tipoDescricao = tipo;
  const prazo = textoPreenchido(tarefa.prazo);
  if (prazo) item.prazo = prazo;
  const criadoPor = textoPreenchido(tarefa.criadoPorNome);
  if (criadoPor) item.criadoPorNome = criadoPor;
  const responsavel = textoPreenchido(tarefa.responsavelNome);
  if (responsavel) item.responsavelNome = responsavel;
  return item;
}

export function tarefaAtualParaView(tarefa: TarefaFilaApi): TarefaAtualView {
  const view: TarefaAtualView = {
    id: tarefa.id,
    titulo: tarefa.titulo,
    descricao: tarefa.descricao ?? '',
    projetoNome: tarefa.projetoNome,
    tipoDescricao: tarefa.tipoDescricao ?? '',
    assumidaEm: tarefa.assumidaEm ?? '',
  };
  const prazo = textoPreenchido(tarefa.prazo);
  if (prazo) view.prazo = prazo;
  return view;
}

function interpretarData(valor: string): number {
  // Timestamps sem fuso vêm do servidor em UTC.
  const temFuso = /([zZ]|[+-]\d{2}:?\d{2})$/.test(valor);
  return new Date(temFuso ? valor : `${valor}Z`).getTime();
}

/** Formata a diferença entre `agora` e `assumidaEm` como HH:MM:SS (nunca negativo). */
export function formatarTempoDecorrido(assumidaEm: string, agora: Date): string {
  const inicio = interpretarData(assumidaEm);
  if (Number.isNaN(inicio)) return '00:00:00';
  const total = Math.max(0, Math.floor((agora.getTime() - inicio) / 1000));
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  return [h, m, s].map((n) => String(n).padStart(2, '0')).join(':');
}

/** Retorna o tempo decorrido atualizado a cada segundo. */
export function useTempoDecorrido(assumidaEm: string | null | undefined): string {
  const [agora, setAgora] = useState(() => new Date());
  useEffect(() => {
    if (!assumidaEm) return;
    setAgora(new Date());
    const id = setInterval(() => setAgora(new Date()), 1000);
    return () => clearInterval(id);
  }, [assumidaEm]);
  return assumidaEm ? formatarTempoDecorrido(assumidaEm, agora) : '00:00:00';
}
