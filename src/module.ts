import { DataSourcePlugin } from '@grafana/data';

import { ConfigEditor } from './components/ConfigEditor';
import { QueryEditor } from './components/QueryEditor';
import { DataSource } from './datasource';
import { PeresvetDataSourceOptions, PeresvetQuery } from './types';

export const plugin = new DataSourcePlugin<DataSource, PeresvetQuery, PeresvetDataSourceOptions>(DataSource)
  .setConfigEditor(ConfigEditor)
  .setQueryEditor(QueryEditor);
