import { useCallback, useEffect, useRef, useState } from 'react';
import axios from 'axios';
import toast from 'react-hot-toast';
import api from '../services/api';
import type { Complexidade, Prioridade } from '../schemas/tarefa';
import type {
  FilaItem,
  HistoricoItem,
  TarefaAtualView,
  TarefaFilaApi,
} from '../schemas/fila';
import { tarefaAtualParaView, tarefaParaFilaItem } from './useTempoDecorrido';

export const INTERVALO_ATUALIZACAO_FILA_MS = 15000;

export type CriterioOrdenacao = 'prioridade' | 'antiguidade' | 'projeto';

export interface CriarRapidaPayload {
  titulo: string;
  projetoId: number;
  descricao?: string;
  prioridade?: Prioridade;
  complexidade?: Complexidade;
}

interface HistoricoApi {
  id: number;
  titulo: string;
  projetoNome: string;
  concluidaEm?: string | null;
}

function mensagemDeErro(error: unknown, padrao: string): string {
  if (axios.isAxiosError(error)) {
    const msg = (error.response?.data as { message?: string } | undefined)?.message;
    if (msg) return msg;
  }
  return padrao;
}

function statusDeErro(error: unknown): number | undefined {
  return axios.isAxiosError(error) ? error.response?.status : undefined;
}

export function useFila() {
  const [fila, setFila] = useState<FilaItem[]>([]);
  const [tarefaAtual, setTarefaAtual] = useState<TarefaAtualView | null>(null);
  const [historico, setHistorico] = useState<HistoricoItem[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [ordenarPor, setOrdenarPor] = useState<CriterioOrdenacao>('prioridade');
  const [projetoId, setProjetoId] = useState<number | null>(null);

  const [assumindoId, setAssumindoId] = useState<number | null>(null);
  const [concluindo, setConcluindo] = useState(false);
  const [devolvendo, setDevolvendo] = useState(false);
  const [criando, setCriando] = useState(false);

  const montado = useRef(true);
  useEffect(() => {
    montado.current = true;
    return () => {
      montado.current = false;
    };
  }, []);

  // Evita que respostas antigas sobrescrevam as mais recentes.
  const sequencia = useRef(0);

  /** Recarrega fila, tarefa atual e histórico. Em falha, mantém o estado anterior. */
  const atualizar = useCallback(async (): Promise<void> => {
    const id = ++sequencia.current;
    const params: Record<string, string | number> = { ordenarPor };
    if (projetoId) params.projetoId = projetoId;

    const [rFila, rAtual, rHistorico] = await Promise.allSettled([
      api.get<TarefaFilaApi[]>('/fila', { params }),
      api.get<TarefaFilaApi | null>('/fila/atual'),
      api.get<HistoricoApi[]>('/fila/historico'),
    ]);
    if (!montado.current || id !== sequencia.current) return;

    if (rFila.status === 'fulfilled') {
      setFila((rFila.value.data ?? []).map(tarefaParaFilaItem));
    }
    if (rAtual.status === 'fulfilled') {
      setTarefaAtual(rAtual.value.data ? tarefaAtualParaView(rAtual.value.data) : null);
    }
    if (rHistorico.status === 'fulfilled') {
      setHistorico(
        (rHistorico.value.data ?? []).map((h) => ({
          id: h.id,
          titulo: h.titulo,
          projetoNome: h.projetoNome,
          concluidaEm: h.concluidaEm ?? '',
        }))
      );
    }
    setIsLoading(false);
  }, [ordenarPor, projetoId]);

  // Carga inicial e a cada mudança de ordenação/filtro, com polling de 15 s.
  useEffect(() => {
    atualizar();
    const timer = setInterval(atualizar, INTERVALO_ATUALIZACAO_FILA_MS);
    return () => clearInterval(timer);
  }, [atualizar]);

  // Atualiza ao voltar a aba para o primeiro plano.
  useEffect(() => {
    const aoMudarVisibilidade = () => {
      if (document.visibilityState === 'visible') atualizar();
    };
    document.addEventListener('visibilitychange', aoMudarVisibilidade);
    return () => document.removeEventListener('visibilitychange', aoMudarVisibilidade);
  }, [atualizar]);

  const assumir = useCallback(
    async (tarefaId: number): Promise<boolean> => {
      if (assumindoId !== null) return false;
      setAssumindoId(tarefaId);
      try {
        await api.post(`/fila/${tarefaId}/assumir`);
        toast.success('Tarefa assumida');
        await atualizar();
        return true;
      } catch (error) {
        if (statusDeErro(error) === 409) {
          const detalhe = mensagemDeErro(error, '');
          toast.error(
            detalhe && /atual/i.test(detalhe) ? detalhe : 'Esta tarefa já foi assumida por outro usuário'
          );
          await atualizar();
        } else {
          toast.error(mensagemDeErro(error, 'Erro ao assumir tarefa'));
        }
        return false;
      } finally {
        if (montado.current) setAssumindoId(null);
      }
    },
    [assumindoId, atualizar]
  );

  const concluir = useCallback(
    async (tarefaId: number): Promise<boolean> => {
      if (concluindo) return false;
      setConcluindo(true);
      try {
        await api.post(`/fila/${tarefaId}/concluir`);
        toast.success('Tarefa concluída');
        await atualizar();
        return true;
      } catch (error) {
        toast.error(mensagemDeErro(error, 'Erro ao concluir tarefa'));
        return false;
      } finally {
        if (montado.current) setConcluindo(false);
      }
    },
    [concluindo, atualizar]
  );

  const devolver = useCallback(
    async (tarefaId: number, motivo?: string): Promise<boolean> => {
      if (devolvendo) return false;
      setDevolvendo(true);
      try {
        const motivoLimpo = motivo?.trim();
        await api.post(`/fila/${tarefaId}/devolver`, motivoLimpo ? { motivo: motivoLimpo } : {});
        toast.success('Tarefa devolvida à fila');
        await atualizar();
        return true;
      } catch (error) {
        toast.error(mensagemDeErro(error, 'Erro ao devolver tarefa'));
        return false;
      } finally {
        if (montado.current) setDevolvendo(false);
      }
    },
    [devolvendo, atualizar]
  );

  const criarRapida = useCallback(
    async (payload: CriarRapidaPayload): Promise<boolean> => {
      if (criando) return false;
      setCriando(true);
      try {
        await api.post('/fila/rapida', payload);
        toast.success('Tarefa criada');
        await atualizar();
        return true;
      } catch (error) {
        toast.error(mensagemDeErro(error, 'Erro ao criar tarefa'));
        return false;
      } finally {
        if (montado.current) setCriando(false);
      }
    },
    [criando, atualizar]
  );

  return {
    fila,
    tarefaAtual,
    historico,
    totalConcluidasHoje: historico.length,
    isLoading,
    atualizar,
    ordenarPor,
    setOrdenarPor,
    projetoId,
    setProjetoId,
    assumir,
    concluir,
    devolver,
    criarRapida,
    assumindoId,
    concluindo,
    devolvendo,
    criando,
  };
}
