import { Card } from '../Card';
import type { HistoricoItem } from '../../schemas/fila';

interface HistoricoHojeListProps {
  itens: HistoricoItem[];
}

function formatarHorario(valor: string): string {
  const temFuso = /([zZ]|[+-]\d{2}:?\d{2})$/.test(valor);
  const data = new Date(temFuso ? valor : `${valor}Z`);
  if (Number.isNaN(data.getTime())) return '';
  return data.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
}

export function HistoricoHojeList({ itens }: HistoricoHojeListProps) {
  return (
    <Card title="Concluídas hoje" action={<span className="text-sm text-gray-500">Total: {itens.length}</span>}>
      {itens.length === 0 ? (
        <p className="text-gray-500">Nenhuma tarefa concluída hoje.</p>
      ) : (
        <ul className="divide-y divide-gray-100">
          {itens.map((item) => (
            <li key={item.id} className="flex items-center justify-between gap-3 py-2">
              <div className="min-w-0">
                <p className="font-medium text-gray-900 break-words">{item.titulo}</p>
                <p className="text-sm text-gray-500">{item.projetoNome}</p>
              </div>
              <span className="text-sm text-gray-500 shrink-0">{formatarHorario(item.concluidaEm)}</span>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}
