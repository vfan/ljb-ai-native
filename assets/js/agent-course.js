(() => {
  for (const panel of document.querySelectorAll('.experiment:not([data-trace])')) {
    const buttons = [...panel.querySelectorAll('button')];
    const cases = panel.querySelector('template').content.children;
    buttons.forEach((button, i) => button.addEventListener('click', () => {
      buttons.forEach(b => b.setAttribute('aria-pressed', String(b === button)));
      panel.querySelector('output').textContent = cases[i].textContent;
    }));
  }
  const panel = document.querySelector('[data-trace]');
  if (!panel) return;
  const picker = panel.querySelector('select');
  const log = panel.querySelector('ol');
  const [next, restart] = panel.querySelectorAll('button');
  const question = log.firstElementChild.textContent;
  const lookup = '调用 query_student，参数 name = 张三。';
  const query = [lookup, '返回唯一学生，内部 ID 为 1001。', '调用 query_grades，参数 student_id = 1001。'];
  const paths = [
    [...query, '返回数学 88、数据结构 72。', '完成：张三数学 88 分，数据结构 72 分。'],
    [lookup, '查到两位张三，无法唯一定位。', '暂停：请提供学号。未查询成绩。'],
    [...query, '工具返回 timeout。', '停止：暂时无法确认成绩。未生成分数。']
  ];
  log.setAttribute('aria-relevant', 'additions');
  function append(text) {
    const item = document.createElement('li');
    item.textContent = text;
    log.append(item);
  }
  function reset() {
    log.replaceChildren();
    append(question);
    next.disabled = false;
  }
  next.addEventListener('click', () => {
    const steps = paths[picker.selectedIndex];
    if (!steps) return;
    append(steps[log.children.length - 1]);
    next.disabled = log.children.length > steps.length;
  });
  restart.addEventListener('click', reset);
  picker.addEventListener('change', reset);
})();
