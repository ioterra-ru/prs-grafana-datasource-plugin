import { isRunnable, parseVariableQuery, tagsOf } from './queryModel';

describe('tagsOf', () => {
  it('берёт список тегов', () => {
    expect(tagsOf({ tags: [{ id: 'a', name: 'Давление' }] })).toEqual([{ id: 'a', name: 'Давление' }]);
  });

  it('возвращается к одному tagId', () => {
    expect(tagsOf({ tagId: 'a', tagName: 'Уровень', step: true })).toEqual([
      { id: 'a', name: 'Уровень', step: true },
    ]);
  });
});

describe('isRunnable', () => {
  it('требует тег для истории и пропускает тревоги без родителя', () => {
    expect(isRunnable({ queryType: 'history' })).toBe(false);
    expect(isRunnable({ queryType: 'alarms' })).toBe(true);
    expect(isRunnable({ queryType: 'current', tagId: 'a' })).toBe(true);
  });
});

describe('parseVariableQuery', () => {
  it('отличает ветку объектов от поиска тега', () => {
    expect(parseVariableQuery('objects цех 1')).toEqual({ root: 'objects', text: 'цех 1', kind: 'object' });
    expect(parseVariableQuery('насос')).toEqual({ root: 'any', text: 'насос', kind: 'tag' });
  });
});
