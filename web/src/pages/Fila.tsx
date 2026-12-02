import { useRef } from 'react';
import { Card } from '../components/Card';
import { FilaLista } from '../components/fila/FilaLista';
import { TarefaAtualCard } from '../components/fila/TarefaAtualCard';
import { HistoricoHojeList } from '../components/fila/HistoricoHojeList';
import {
  CriacaoRapidaForm,
  type CriacaoRapidaPayload,
} from '../components/fila/CriacaoRapidaForm';
import { useApiData } from '../hooks/useApi';
import { useFila } from '../hooks/useFila';

interface ProjetoOpcao {
  id: number;
  nome: string;
}

export function Fila() {
  const {
    fila,
    tarefaAtual,
    historico,
    isLoading,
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
  } = useFila();
  const { data: projetos } = useApiData<ProjetoOpcao[]>({ url: '/projetos' });
  const criacaoRef = useRef<HTMLDivElement>(null);

  const listaProjetos = (projetos ?? []).map((p) => ({ id: p.id, nome: p.nome }));

  const focarCriacao = () => {
    criacaoRef.current?.scrollIntoView({ block: 'center' });
    criacaoRef.current?.querySelector<HTMLInputElement>('input')?.focus();
  };

  const handleCriar = async (payload: CriacaoRapidaPayload) => {
    const ok = await criarRapida(payload);
    if (!ok) throw new Error('Falha ao criar tarefa');
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-lg text-gray-600">Carregando...</div>
      </div>
    );
  }

  return (
    <div className="space-y-6 min-w-0">
      <TarefaAtualCard
        tarefa={tarefaAtual}
        onConcluir={(id) => void concluir(id)}
        onDevolver={(id, motivo) => void devolver(id, motivo)}
        concluindo={concluindo}
        devolvendo={devolvendo}
      />

      <div ref={criacaoRef}>
        <Card title="Criação rápida">
          <CriacaoRapidaForm
            projetos={listaProjetos}
            onSubmit={handleCriar}
            isLoading={criando}
          />
        </Card>
      </div>

      <FilaLista
        itens={fila}
        ordenarPor={ordenarPor}
        onOrdenarPorChange={setOrdenarPor}
        projetos={listaProjetos}
        projetoId={projetoId}
        onProjetoChange={setProjetoId}
        onAssumir={(id) => void assumir(id)}
        assumindoId={assumindoId}
        assumirDesabilitado={tarefaAtual !== null}
        onCriarTarefa={focarCriacao}
      />

      <HistoricoHojeList itens={historico} />
    </div>
  );
}
