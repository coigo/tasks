import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Button } from '../Button';
import { Card } from '../Card';
import { useTempoDecorrido } from '../../hooks/useTempoDecorrido';
import type { TarefaAtualView } from '../../schemas/fila';

interface TarefaAtualCardProps {
  tarefa: TarefaAtualView | null;
  onConcluir: (id: number) => void;
  onDevolver: (id: number, motivo?: string) => void;
  concluindo?: boolean;
  devolvendo?: boolean;
}

function formatarPrazo(prazo: string): string {
  const [ano, mes, dia] = prazo.slice(0, 10).split('-');
  return ano && mes && dia ? `${dia}/${mes}/${ano}` : prazo;
}

function Cronometro({ assumidaEm }: { assumidaEm: string }) {
  const tempo = useTempoDecorrido(assumidaEm);
  return (
    <span className="font-mono text-base font-semibold text-primary" aria-label="Tempo decorrido">
      {tempo}
    </span>
  );
}

export function TarefaAtualCard({
  tarefa,
  onConcluir,
  onDevolver,
  concluindo = false,
  devolvendo = false,
}: TarefaAtualCardProps) {
  const [confirmandoDevolucao, setConfirmandoDevolucao] = useState(false);
  const [motivo, setMotivo] = useState('');

  if (!tarefa) {
    return (
      <Card title="Minha tarefa atual">
        <p className="text-gray-500">
          Você não está com nenhuma tarefa. Escolha uma da fila para começar.
        </p>
      </Card>
    );
  }

  const ocupado = concluindo || devolvendo;

  const confirmarDevolucao = () => {
    const texto = motivo.trim();
    onDevolver(tarefa.id, texto || undefined);
    setConfirmandoDevolucao(false);
    setMotivo('');
  };

  return (
    <Card
      title="Minha tarefa atual"
      action={tarefa.assumidaEm ? <Cronometro assumidaEm={tarefa.assumidaEm} /> : undefined}
    >
      <div className="space-y-3">
        <div>
          <h3 className="text-xl font-semibold text-gray-900 break-words">{tarefa.titulo}</h3>
          <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-gray-500 mt-1">
            <span>Projeto: {tarefa.projetoNome}</span>
            {tarefa.tipoDescricao && <span>Tipo: {tarefa.tipoDescricao}</span>}
            {tarefa.prazo && <span>Prazo: {formatarPrazo(tarefa.prazo)}</span>}
          </div>
        </div>

        {tarefa.descricao && (
          <p className="text-gray-700 whitespace-pre-wrap break-words">{tarefa.descricao}</p>
        )}

        {confirmandoDevolucao ? (
          <div className="space-y-2">
            <label className="block text-sm font-medium text-gray-700" htmlFor="motivo-devolucao">
              Motivo (opcional)
            </label>
            <textarea
              id="motivo-devolucao"
              value={motivo}
              onChange={(e) => setMotivo(e.target.value)}
              rows={2}
              className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
            />
            <div className="flex flex-wrap gap-2">
              <Button variant="danger" onClick={confirmarDevolucao} isLoading={devolvendo} disabled={ocupado}>
                Confirmar devolução
              </Button>
              <Button
                variant="secondary"
                onClick={() => setConfirmandoDevolucao(false)}
                disabled={ocupado}
              >
                Cancelar
              </Button>
            </div>
          </div>
        ) : (
          <div className="flex flex-wrap items-center gap-2">
            <Button onClick={() => onConcluir(tarefa.id)} isLoading={concluindo} disabled={ocupado}>
              Concluir
            </Button>
            <Button variant="secondary" onClick={() => setConfirmandoDevolucao(true)} disabled={ocupado}>
              Devolver
            </Button>
            <Link to={`/tarefas/${tarefa.id}`} className="text-sm text-primary hover:underline ml-auto">
              Ver detalhes
            </Link>
          </div>
        )}
      </div>
    </Card>
  );
}
