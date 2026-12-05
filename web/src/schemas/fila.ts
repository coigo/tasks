import type { Complexidade, Prioridade } from './tarefa';

export interface FilaItem {
  id: number;
  titulo: string;
  projetoNome: string;
  prioridade: Prioridade;
  complexidade?: Complexidade;
  descricao?: string;
  tipoDescricao?: string;
  prazo?: string;
  criadoPorNome?: string;
  /** Preenchido nas tarefas de outras pessoas. */
  responsavelNome?: string;
}

export interface TarefaAtualView {
  id: number;
  titulo: string;
  descricao: string;
  projetoNome: string;
  tipoDescricao: string;
  prazo?: string;
  assumidaEm: string;
}

export interface HistoricoItem {
  id: number;
  titulo: string;
  projetoNome: string;
  concluidaEm: string;
}

/** Formato retornado por GET /fila e GET /fila/atuais (campos pgtype nulos chegam como null). */
export interface TarefaFilaApi {
  id: number;
  titulo: string;
  descricao?: string | null;
  projetoNome: string;
  tipoDescricao?: string | null;
  criadoPorNome?: string | null;
  responsavelNome?: string | null;
  prazo?: string | null;
  prioridade: Prioridade;
  complexidade?: Complexidade | null;
  assumidaEm?: string | null;
}
