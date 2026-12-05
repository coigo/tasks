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
    tarefasAtuais,
    historico,
    isLoading,
    ordenarPor,
    setOrdenarPor,
    projetoId,
    setProjetoId,
    escopo,
    setEscopo,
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
    <div className="space-y-4 min-w-0">
      <Card title={tarefasAtuais.length > 1 ? `Minhas tarefas atuais (${tarefasAtuais.length})` : 'Minha tarefa atual'}>
        {tarefasAtuais.length === 0 ? (
          <p className="text-gray-500">
            Você não está com nenhuma tarefa. Escolha uma da fila para começar.
          </p>
        ) : (
          <div className="divide-y divide-gray-100 [&>*]:py-4 [&>*:first-child]:pt-0 [&>*:last-child]:pb-0">
            {tarefasAtuais.map((tarefa) => (
              <TarefaAtualCard
                key={tarefa.id}
                tarefa={tarefa}
                onConcluir={(id) => void concluir(id)}
                onDevolver={(id, motivo) => void devolver(id, motivo)}
                concluindo={concluindo}
                devolvendo={devolvendo}
              />
            ))}
          </div>
        )}
      </Card>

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
        escopo={escopo}
        onEscopoChange={setEscopo}
        onAssumir={(id) => void assumir(id)}
        assumindoId={assumindoId}
        onCriarTarefa={focarCriacao}
      />

      <HistoricoHojeList itens={historico} />
    </div>
  );
}
