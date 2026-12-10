import React from 'react';
import { DataSourcePluginOptionsEditorProps } from '@grafana/data';
import { Alert } from '@grafana/ui';

import { PeresvetDataSourceOptions } from '../types';

type Props = DataSourcePluginOptionsEditorProps<PeresvetDataSourceOptions>;

export function ConfigEditor(_props: Props) {
  return (
    <Alert title="Адрес API" severity="info">
      В поле URL укажите корень API платформы со слэшем на конце, например https://server/v1/. Для
      самоподписанного сертификата включите Skip TLS Verify. Проверка соединения запрашивает этот
      адрес: платформа отвечает номером версии. Запросы панели и правила Grafana Alerting выполняет
      сервер Grafana, поэтому адрес должен быть доступен ему, а не только браузеру.
    </Alert>
  );
}
