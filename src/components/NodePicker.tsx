import React, { useEffect, useState } from 'react';
import { Button, Input, RadioButtonGroup, Spinner } from '@grafana/ui';

import { DataSource } from '../datasource';
import { TreeNode } from '../types';

const roots: Array<{ label: string; value: 'objects' | 'tags' | 'any' }> = [
  { label: 'Объекты', value: 'objects' },
  { label: 'Теги', value: 'tags' },
  { label: 'Везде', value: 'any' },
];

const kindLabel: Record<TreeNode['kind'], string> = {
  object: 'объект',
  folder: 'папка',
  tag: 'тег',
  alert: 'тревога',
  node: 'узел',
};

interface Props {
  datasource: DataSource;
  selectable: (node: TreeNode) => boolean;
  onSelect: (node: TreeNode) => void;
}

export function NodePicker({ datasource, selectable, onSelect }: Props) {
  const [root, setRoot] = useState<'objects' | 'tags' | 'any'>('objects');
  const [stack, setStack] = useState<TreeNode[]>([]);
  const [nodes, setNodes] = useState<TreeNode[]>([]);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();

  useEffect(() => {
    let cancelled = false;
    const text = search.trim();
    const handle = setTimeout(() => {
      const run = async () => {
        setLoading(true);
        setError(undefined);
        try {
          if (root === 'any' && text.length < 2) {
            if (!cancelled) {
              setNodes([]);
            }
            return;
          }
          const found =
            text.length >= 2
              ? await datasource.searchNodes(root, text)
              : await datasource.listNodes(root, stack[stack.length - 1]?.id);
          if (!cancelled) {
            setNodes(found);
          }
        } catch (err) {
          if (!cancelled) {
            setNodes([]);
            setError(messageOf(err));
          }
        } finally {
          if (!cancelled) {
            setLoading(false);
          }
        }
      };
      void run();
    }, text ? 300 : 0);
    return () => {
      cancelled = true;
      clearTimeout(handle);
    };
  }, [datasource, root, search, stack]);

  const openNode = (node: TreeNode) => {
    const nextRoot = root === 'any' ? rootOf(node) : root;
    setRoot(nextRoot);
    setSearch('');
    setStack((current) => (root === 'any' ? [node] : [...current, node]));
  };

  const rootLabel = root === 'tags' ? 'Теги' : root === 'any' ? 'Везде' : 'Объекты';

  return (
    <div>
      <div style={{ display: 'flex', gap: 8, alignItems: 'center', marginBottom: 8 }}>
        <RadioButtonGroup
          options={roots}
          value={root}
          onChange={(value) => {
            setRoot(value);
            setStack([]);
            setSearch('');
          }}
        />
        <Input
          value={search}
          placeholder="Поиск по имени, от 2 символов"
          onChange={(event) => setSearch(event.currentTarget.value)}
          width={40}
        />
        {loading ? <Spinner size="sm" /> : null}
      </div>
      <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', marginBottom: 8 }}>
        <Button size="sm" variant="secondary" fill="text" onClick={() => setStack([])}>
          {rootLabel}
        </Button>
        {stack.map((node, index) => (
          <Button key={node.id} size="sm" variant="secondary" fill="text" onClick={() => setStack(stack.slice(0, index + 1))}>
            / {node.name}
          </Button>
        ))}
      </div>
      {error ? <div style={{ color: '#e02f44', marginBottom: 8 }}>{error}</div> : null}
      <div style={{ maxHeight: 280, overflow: 'auto', border: '1px solid rgba(204, 204, 220, 0.2)' }}>
        {nodes.length === 0 && !loading ? (
          <div style={{ padding: 8 }}>
            {root === 'any' && search.trim().length < 2
              ? 'Введите хотя бы 2 символа'
              : search.trim().length >= 2
                ? 'Ничего не найдено'
                : 'Нет узлов'}
          </div>
        ) : null}
        {nodes.map((node) => {
          const canOpen = node.kind === 'object' || node.kind === 'folder';
          return (
            <div
              key={node.id}
              style={{ display: 'flex', gap: 8, alignItems: 'center', padding: '6px 8px', borderBottom: '1px solid rgba(204, 204, 220, 0.12)' }}
            >
              <div style={{ flex: 1, minWidth: 0 }}>
                <div>
                  {node.name} <span style={{ opacity: 0.7 }}>{kindLabel[node.kind]}</span>
                </div>
                <div style={{ opacity: 0.7, overflow: 'hidden', textOverflow: 'ellipsis' }}>
                  {node.path || node.description || node.id}
                </div>
              </div>
              {selectable(node) ? (
                <Button size="sm" onClick={() => onSelect(node)}>
                  Выбрать
                </Button>
              ) : null}
              {canOpen ? (
                <Button size="sm" variant="secondary" onClick={() => openNode(node)}>
                  Открыть
                </Button>
              ) : null}
            </div>
          );
        })}
      </div>
    </div>
  );
}

function rootOf(node: TreeNode): 'objects' | 'tags' {
  return node.path?.startsWith('tags') ? 'tags' : 'objects';
}

function messageOf(err: unknown): string {
  if (err instanceof Error && err.message) {
    return err.message;
  }
  if (typeof err === 'object' && err && 'data' in err) {
    const data = (err as { data?: { message?: string } }).data;
    if (data?.message) {
      return data.message;
    }
  }
  return 'Не удалось прочитать иерархию';
}
