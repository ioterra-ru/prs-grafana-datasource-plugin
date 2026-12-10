import { AnnotationQuery, DataSourceInstanceSettings, MetricFindValue, ScopedVars } from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';

import { isRunnable, parseVariableQuery } from './queryModel';
import { NodeListResponse, PeresvetDataSourceOptions, PeresvetQuery, TreeNode } from './types';

export class DataSource extends DataSourceWithBackend<PeresvetQuery, PeresvetDataSourceOptions> {
  constructor(instanceSettings: DataSourceInstanceSettings<PeresvetDataSourceOptions>) {
    super(instanceSettings);
  }

  getDefaultQuery(): Partial<PeresvetQuery> {
    return {
      queryType: 'history',
      actual: false,
      getChildren: true,
      firedOnly: false,
    };
  }

  filterQuery(query: PeresvetQuery): boolean {
    return isRunnable(query);
  }

  applyTemplateVariables(query: PeresvetQuery, scopedVars: ScopedVars): PeresvetQuery {
    const replace = (value?: string) => (value ? getTemplateSrv().replace(value, scopedVars) : value);
    return {
      ...query,
      tagId: replace(query.tagId),
      parentId: replace(query.parentId),
      tags: query.tags?.map((tag) => ({ ...tag, id: replace(tag.id) || tag.id })),
    };
  }

  annotations = {
    prepareQuery(anno: AnnotationQuery<PeresvetQuery>): PeresvetQuery | undefined {
      if (!anno.target) {
        return undefined;
      }
      return {
        ...anno.target,
        queryType: anno.target.queryType ?? 'alarms',
        refId: anno.target.refId || 'annotation',
      };
    },
  };

  async listNodes(root: string, parent?: string): Promise<TreeNode[]> {
    const response = await this.getResource<NodeListResponse>('tree', { root, parent: parent ?? '' });
    return response.nodes ?? [];
  }

  async searchNodes(root: string, text: string): Promise<TreeNode[]> {
    const response = await this.getResource<NodeListResponse>('search', { root, q: text });
    return response.nodes ?? [];
  }

  async metricFindQuery(query: string): Promise<MetricFindValue[]> {
    const spec = parseVariableQuery(query);
    if (spec.text.length < 2) {
      return [];
    }
    const nodes = await this.searchNodes(spec.root, spec.text);
    return nodes
      .filter((node) => (spec.kind ? node.kind === spec.kind : node.kind === 'tag' || node.kind === 'object'))
      .map((node) => ({ text: node.path || node.name, value: node.id }));
  }
}
