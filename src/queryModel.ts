export type QueryType = 'history' | 'current' | 'alarms';

export interface TagRef {
  id: string;
  name: string;
  step?: boolean;
}

export interface QueryShape {
  queryType?: QueryType | string;
  tagId?: string;
  tagName?: string;
  step?: boolean;
  tags?: TagRef[];
  parentId?: string;
}

export function tagsOf(query: QueryShape): TagRef[] {
  const tags = (query.tags ?? []).filter((tag) => tag.id.trim() !== '');
  if (tags.length > 0) {
    return tags.map((tag) => ({
      id: tag.id.trim(),
      name: tag.name.trim() || tag.id.trim(),
      step: tag.step,
    }));
  }
  const id = query.tagId?.trim();
  if (!id) {
    return [];
  }
  return [{ id, name: query.tagName?.trim() || id, step: query.step }];
}

export function isRunnable(query: QueryShape): boolean {
  if ((query.queryType ?? 'history') === 'alarms') {
    return true;
  }
  return tagsOf(query).length > 0;
}

export interface VariableQuery {
  root: 'objects' | 'tags' | 'any';
  text: string;
  kind?: 'object' | 'tag';
}

// parseVariableQuery разбирает запрос переменной дашборда.
// «tags насос» ищет теги, «objects цех» — объекты, остальной текст — теги по всей модели.
export function parseVariableQuery(query: string): VariableQuery {
  const trimmed = query.trim();
  const match = /^(tags|objects|any)\s+(.+)$/.exec(trimmed);
  if (!match) {
    return { root: 'any', text: trimmed, kind: 'tag' };
  }
  const root = match[1] as VariableQuery['root'];
  return {
    root,
    text: match[2].trim(),
    kind: root === 'objects' ? 'object' : root === 'tags' ? 'tag' : undefined,
  };
}
