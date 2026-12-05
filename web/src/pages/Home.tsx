import { useEffect, useState } from 'react';
import api from '../services/api';
import { Card } from '../components/Card';
import { Link } from 'react-router-dom';
import { ClipboardList, CheckCircle2, Clock } from 'lucide-react';
import { CORES_SITUACAO } from '../constants/coresSituacao';
import type { Prioridade, TarefaResumida } from '../schemas/tarefa';
import type { FilaItem, TarefaAtualView, TarefaFilaApi } from '../schemas/fila';
import {
  tarefaAtualParaView,
  tarefaParaFilaItem,
  useTempoDecorrido,
} from '../hooks/useTempoDecorrido';
import { nomeResponsavel } from '../utils/responsavel';

interface Metricas {
  por_situacao: Array<{ id: number; descricao: string; encerra_tarefa: boolean; cor: string; total: number }>;
  por_tipo: Array<{ id: number; descricao: string; total: number }>;
  por_responsavel: Array<{ id: number; nome: string; total: number }>;
}

const TAMANHO_RESUMO_FILA = 5;

const ROTULO_PRIORIDADE: Record<Prioridade, string> = {
  baixa: 'Baixa',
  media: 'Média',
  alta: 'Alta',
};

const COR_PRIORIDADE: Record<Prioridade, string> = {
  baixa: 'bg-gray-100 text-gray-600',
  media: 'bg-amber-100 text-amber-800',
  alta: 'bg-red-100 text-red-700',
};

function TarefaAtualLinha({ tarefa }: { tarefa: TarefaAtualView }) {
  const tempo = useTempoDecorrido(tarefa.assumidaEm);
  return (
    <li className="flex flex-wrap items-center justify-between gap-3 py-2 first:pt-0 last:pb-0">
      <div className="min-w-0">
        <p className="font-medium text-gray-900 break-words">{tarefa.titulo}</p>
        <p className="text-xs text-gray-500">{tarefa.projetoNome}</p>
      </div>
      <span className="font-mono text-sm text-gray-700" aria-label="Tempo decorrido">
        {tempo}
      </span>
    </li>
  );
}

function TarefasAtuaisResumo({ tarefas }: { tarefas: TarefaAtualView[] }) {
  return (
    <Card
      title={tarefas.length > 1 ? 'Minhas tarefas atuais' : 'Minha tarefa atual'}
      action={
        <Link to="/fila" className="text-sm text-primary hover:text-primary-dark font-medium">
          Abrir na fila
        </Link>
      }
    >
      <ul className="divide-y divide-gray-100">
        {tarefas.map((tarefa) => (
          <TarefaAtualLinha key={tarefa.id} tarefa={tarefa} />
        ))}
      </ul>
    </Card>
  );
}

function ResumoFila({ itens, erro }: { itens: FilaItem[]; erro: boolean }) {
  return (
    <Card
      title="Fila"
      action={
        <Link to="/fila" className="text-sm text-primary hover:text-primary-dark font-medium">
          Ver fila completa
        </Link>
      }
    >
      {erro ? (
        <p className="text-gray-500 text-center py-4">Não foi possível carregar a fila.</p>
      ) : itens.length === 0 ? (
        <p className="text-gray-500 text-center py-4">Não há tarefas disponíveis.</p>
      ) : (
        <ul className="divide-y divide-gray-100">
          {itens.map((item) => (
            <li key={item.id} className="flex items-center justify-between gap-3 py-2">
              <div className="min-w-0">
                <p className="font-medium text-gray-900 break-words">{item.titulo}</p>
                <p className="text-xs text-gray-500">{item.projetoNome}</p>
              </div>
              <span
                className={`flex-shrink-0 text-xs font-medium px-2 py-0.5 rounded ${COR_PRIORIDADE[item.prioridade]}`}
              >
                Prioridade: {ROTULO_PRIORIDADE[item.prioridade]}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}

export function Home() {
  const [metricas, setMetricas] = useState<Metricas | null>(null);
  const [minhasTarefas, setMinhasTarefas] = useState<TarefaResumida[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [tarefasAtuais, setTarefasAtuais] = useState<TarefaAtualView[]>([]);
  const [fila, setFila] = useState<FilaItem[]>([]);
  const [filaErro, setFilaErro] = useState(false);

  useEffect(() => {
    let ativo = true;

    const carregarDashboard = async () => {
      try {
        const [homeRes, tarefasRes] = await Promise.all([
          api.get('/relatorios/home'),
          api.get('/tarefas'),
        ]);
        if (!ativo) return;
        setMetricas(homeRes.data);
        setMinhasTarefas(tarefasRes.data.slice(0, 5));
      } finally {
        if (ativo) setIsLoading(false);
      }
    };

    // Falhas dos blocos de fila ficam isoladas do dashboard.
    const carregarFila = async () => {
      const [rFila, rAtual] = await Promise.allSettled([
        api.get<TarefaFilaApi[]>('/fila'),
        api.get<TarefaFilaApi[]>('/fila/atuais'),
      ]);
      if (!ativo) return;
      if (rFila.status === 'fulfilled') {
        setFila((rFila.value.data ?? []).slice(0, TAMANHO_RESUMO_FILA).map(tarefaParaFilaItem));
      } else {
        setFilaErro(true);
      }
      if (rAtual.status === 'fulfilled') {
        setTarefasAtuais((rAtual.value.data ?? []).map(tarefaAtualParaView));
      }
    };

    carregarDashboard();
    carregarFila();
    return () => {
      ativo = false;
    };
  }, []);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-lg text-gray-600">Carregando...</div>
      </div>
    );
  }

  const totalAtivas =
    metricas?.por_situacao
      .filter((s) => !s.encerra_tarefa)
      .reduce((acc, s) => acc + Number(s.total), 0) || 0;

  const totalEncerradas =
    metricas?.por_situacao
      .filter((s) => s.encerra_tarefa)
      .reduce((acc, s) => acc + Number(s.total), 0) || 0;

  return (
    <div className="space-y-4 min-w-0">
      <div>
        <h1 className="text-xl font-semibold text-gray-900">Início</h1>
        <p className="text-sm text-gray-500">Visão geral das tarefas</p>
      </div>

      {tarefasAtuais.length > 0 && <TarefasAtuaisResumo tarefas={tarefasAtuais} />}

      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <Card>
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 bg-primary/15 rounded-md flex items-center justify-center flex-shrink-0">
              <ClipboardList className="text-primary" size={16} />
            </div>
            <div>
              <p className="text-xs text-gray-500">Tarefas ativas</p>
              <p className="text-xl font-semibold text-gray-900 leading-tight">{totalAtivas}</p>
            </div>
          </div>
        </Card>

        <Card>
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 bg-success/15 rounded-md flex items-center justify-center flex-shrink-0">
              <CheckCircle2 className="text-success" size={16} />
            </div>
            <div>
              <p className="text-xs text-gray-500">Encerradas</p>
              <p className="text-xl font-semibold text-gray-900 leading-tight">{totalEncerradas}</p>
            </div>
          </div>
        </Card>

        <Card>
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 bg-warning/15 rounded-md flex items-center justify-center flex-shrink-0">
              <Clock className="text-warning" size={16} />
            </div>
            <div>
              <p className="text-xs text-gray-500">Total por responsável</p>
              <p className="text-xl font-semibold text-gray-900 leading-tight">
                {metricas?.por_responsavel.length || 0}
              </p>
            </div>
          </div>
        </Card>
      </div>

      <ResumoFila itens={fila} erro={filaErro} />

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <Card title="Por situação">
          <div className="space-y-2">
            {metricas?.por_situacao.map((situacao) => (
              <div key={situacao.id} className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <span
                    className="w-2 h-2 rounded-full flex-shrink-0"
                    style={{ backgroundColor: CORES_SITUACAO[situacao.cor]?.bg || '#6B7280' }}
                  />
                  <span className="text-gray-700">{situacao.descricao}</span>
                </div>
                <span className="font-medium text-gray-900">{situacao.total}</span>
              </div>
            ))}
          </div>
        </Card>

        <Card title="Por tipo">
          <div className="space-y-2">
            {metricas?.por_tipo.map((tipo) => (
              <div key={tipo.id} className="flex items-center justify-between">
                <span className="text-gray-700">{tipo.descricao}</span>
                <span className="font-medium text-gray-900">{tipo.total}</span>
              </div>
            ))}
          </div>
        </Card>
      </div>

      <Card
        title="Tarefas recentes"
        action={
          <Link
            to="/tarefas"
            className="text-sm text-primary hover:text-primary-dark font-medium"
          >
            Ver todas
          </Link>
        }
      >
        {minhasTarefas.length === 0 ? (
          <p className="text-gray-500 text-center py-6">Nenhuma tarefa encontrada.</p>
        ) : (
          <div className="divide-y divide-gray-100">
            {minhasTarefas.map((tarefa) => (
              <Link
                key={tarefa.id}
                to={`/tarefas/${tarefa.id}`}
                className="flex items-center justify-between py-2.5 hover:bg-gray-50 -mx-4 px-4 transition-colors"
              >
                <div>
                  <p className="font-medium text-gray-900">
                    #{tarefa.numero}/{tarefa.ano} {tarefa.titulo}
                  </p>
                  <p className="text-xs text-gray-500">
                    {tarefa.projetoNome} • {nomeResponsavel(tarefa.responsavelNome)}
                  </p>
                </div>
                <span
                  className={`px-2 py-0.5 rounded text-xs font-medium ${
                    tarefa.situacaoEncerraTarefa
                      ? 'bg-success/15 text-success-dark'
                      : 'bg-warning/15 text-warning'
                  }`}
                >
                  {tarefa.situacaoDescricao}
                </span>
              </Link>
            ))}
          </div>
        )}
      </Card>
    </div>
  );
}
