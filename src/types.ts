import { DataQuery, DataSourceJsonData } from '@grafana/data';

import { QueryType, TagRef } from './queryModel';

export interface PeresvetQuery extends DataQuery {
  queryType?: QueryType;
  tagId?: string;
  tagName?: string;
  step?: boolean;
  tags?: TagRef[];
  actual?: boolean;
  parentId?: string;
  parentName?: string;
  getChildren?: boolean;
  firedOnly?: boolean;
}

export interface PeresvetDataSourceOptions extends DataSourceJsonData {
  tlsSkipVerify?: boolean;
}

export interface TreeNode {
  id: string;
  name: string;
  description?: string;
  kind: 'object' | 'folder' | 'tag' | 'alert' | 'node';
  step?: boolean;
  path?: string;
}

export interface NodeListResponse {
  nodes: TreeNode[];
}
