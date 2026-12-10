import React from 'react';
import { QueryEditorProps } from '@grafana/data';
import { Button, Checkbox, InlineField, Input, RadioButtonGroup } from '@grafana/ui';

import { DataSource } from '../datasource';
import { tagsOf, QueryType } from '../queryModel';
import { PeresvetDataSourceOptions, PeresvetQuery, TreeNode } from '../types';
import { NodePicker } from './NodePicker';

type Props = QueryEditorProps<DataSource, PeresvetQuery, PeresvetDataSourceOptions>;

const queryTypes: Array<{ label: string; value: QueryType }> = [
  { label: 'История', value: 'history' },
  { label: 'Текущее значение', value: 'current' },
  { label: 'Тревоги', value: 'alarms' },
];

export function QueryEditor({ datasource, query, onChange, onRunQuery }: Props) {
  const queryType = query.queryType ?? 'history';
  const tags = tagsOf(query);

  const update = (next: Partial<PeresvetQuery>, run = true) => {
    onChange({ ...query, ...next });
    if (run) {
      onRunQuery();
    }
  };

  const addTag = (node: TreeNode) => {
    if (tags.some((tag) => tag.id === node.id)) {
      return;
    }
    update({
      tags: [...tags, { id: node.id, name: node.path || node.name, step: node.step }],
      tagId: undefined,
      tagName: undefined,
    });
  };

  return (
    <div>
      <InlineField label="Запрос">
        <RadioButtonGroup
          options={queryTypes}
          value={queryType}
          onChange={(value) => update({ queryType: value })}
        />
      </InlineField>

      {queryType === 'alarms' ? (
        <AlarmFields query={query} update={update} datasource={datasource} />
      ) : (
        <>
          <div style={{ marginBottom: 8 }}>
            {tags.map((tag) => (
              <div key={tag.id} style={{ display: 'flex', gap: 8, alignItems: 'center', marginBottom: 4 }}>
                <span>
                  {tag.name}
                  {tag.step ? ' · ступени' : ''}
                </span>
                <Button
                  size="sm"
                  variant="secondary"
                  onClick={() => update({ tags: tags.filter((item) => item.id !== tag.id), tagId: undefined })}
                >
                  Убрать
                </Button>
              </div>
            ))}
            {tags.length === 0 ? <div style={{ opacity: 0.75 }}>Тег не выбран</div> : null}
          </div>
          <NodePicker datasource={datasource} selectable={(node) => node.kind === 'tag'} onSelect={addTag} />
          <div style={{ marginTop: 8 }}>
            <InlineField label="Или переменная" tooltip="Идентификатор тега или переменная дашборда, например $tag. Список выше при этом не используется.">
              <Input
                value={query.tags?.length ? '' : query.tagId ?? ''}
                placeholder="$tag"
                width={40}
                onChange={(event) =>
                  update({ tagId: event.currentTarget.value, tagName: undefined, tags: [] }, false)
                }
                onBlur={onRunQuery}
              />
            </InlineField>
          </div>
          {queryType === 'history' ? (
            <Checkbox
              label="Только записанные точки, без интерполяции"
              value={Boolean(query.actual)}
              onChange={(event) => update({ actual: event.currentTarget.checked })}
            />
          ) : (
            <div style={{ opacity: 0.75 }}>Значение на конец выбранного на панели периода.</div>
          )}
        </>
      )}
    </div>
  );
}

function AlarmFields({
  query,
  update,
  datasource,
}: {
  query: PeresvetQuery;
  update: (next: Partial<PeresvetQuery>, run?: boolean) => void;
  datasource: DataSource;
}) {
  return (
    <div>
      <div style={{ marginBottom: 8 }}>
        {query.parentId ? (
          <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
            <span>Родитель: {query.parentName || query.parentId}</span>
            <Button size="sm" variant="secondary" onClick={() => update({ parentId: undefined, parentName: undefined })}>
              Вся модель
            </Button>
          </div>
        ) : (
          <div style={{ opacity: 0.75 }}>
            Родитель не выбран: платформа вернёт тревоги объектов верхнего уровня и папки «Теги».
          </div>
        )}
      </div>
      <NodePicker
        datasource={datasource}
        selectable={() => true}
        onSelect={(node) => update({ parentId: node.id, parentName: node.path || node.name })}
      />
      <div style={{ marginTop: 8 }}>
        <Checkbox
          label="Включая дочерние объекты"
          value={query.getChildren !== false}
          onChange={(event) => update({ getChildren: event.currentTarget.checked })}
        />
      </div>
      <Checkbox
        label="Только активные в конце периода"
        description="Без этого флажка панель получает список срабатываний за выбранный период."
        value={Boolean(query.firedOnly)}
        onChange={(event) => update({ firedOnly: event.currentTarget.checked })}
      />
    </div>
  );
}
