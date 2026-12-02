import { Link } from 'react-router-dom';
import { Tags, GitPullRequest, Users } from 'lucide-react';
import { Card } from '../components/Card';

const CADASTROS = [
  {
    to: '/situacoes',
    titulo: 'Situações',
    descricao: 'Status das tarefas e quais encerram o fluxo',
    icon: Tags,
  },
  {
    to: '/tipos',
    titulo: 'Tipos',
    descricao: 'Tipos de tarefa disponíveis',
    icon: GitPullRequest,
  },
  {
    to: '/usuarios',
    titulo: 'Usuários',
    descricao: 'Pessoas com acesso ao sistema',
    icon: Users,
  },
];

export function Cadastros() {
  return (
    <div className="space-y-4 min-w-0">
      <div>
        <h1 className="text-xl font-semibold text-gray-900">Cadastros</h1>
        <p className="text-sm text-gray-500">Gerencie situações, tipos e usuários</p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
        {CADASTROS.map((item) => (
          <Link key={item.to} to={item.to} className="block group">
            <Card className="h-full hover:border-gray-300 transition-colors">
              <div className="flex items-start gap-3">
                <div className="w-8 h-8 bg-primary/15 rounded-md flex items-center justify-center flex-shrink-0">
                  <item.icon className="text-primary" size={16} />
                </div>
                <div className="min-w-0">
                  <p className="text-sm font-semibold text-gray-900 group-hover:text-primary-dark">
                    {item.titulo}
                  </p>
                  <p className="text-xs text-gray-500 mt-0.5">{item.descricao}</p>
                </div>
              </div>
            </Card>
          </Link>
        ))}
      </div>
    </div>
  );
}
