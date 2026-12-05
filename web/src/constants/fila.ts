import type { Complexidade, Prioridade } from '../schemas/tarefa';

export const ROTULO_PRIORIDADE: Record<Prioridade, string> = {
  baixa: 'Baixa',
  media: 'Média',
  alta: 'Alta',
};

export const COR_PRIORIDADE: Record<Prioridade, string> = {
  baixa: 'bg-gray-100 text-gray-600',
  media: 'bg-amber-100 text-amber-800',
  alta: 'bg-red-100 text-red-700',
};

export const ROTULO_COMPLEXIDADE: Record<Complexidade, string> = {
  baixa: 'Baixa',
  media: 'Média',
  alta: 'Alta',
};
