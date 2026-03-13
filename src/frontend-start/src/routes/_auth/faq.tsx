import * as AccordionPrimitive from "@radix-ui/react-accordion";
import { createFileRoute } from "@tanstack/react-router";
import { BookOpen, ChevronDown, LifeBuoy, Send } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { cn } from "@/lib/utils";

export const Route = createFileRoute("/_auth/faq")({
  component: FaqPage,
});

const FAQ_ITEMS = [
  {
    question: "Что такое AdalQarau?",
    answer:
      "AdalQarau — система анализа государственных закупок Казахстана с функциями автоматического выявления коррупционных рисков. Название переводится как «честный взгляд» с казахского языка.",
  },
  {
    question: "Что означают индикаторы коррупционного риска?",
    answer:
      "Каждый индикатор отражает конкретный паттерн, характерный для коррупции в госзакупках: завышение цен, дробление контрактов, демпинг, ускоренные платежи и т.д. Система автоматически анализирует данные и выявляет подозрительные случаи.",
  },
  {
    question: "Что означают статусы индикаторов?",
    answer:
      "• На рассмотрении — запись только что поступила в систему\n• В работе — аналитик взял запись в работу\n• Решено — подтверждённый случай коррупционного риска\n• Отклонено — ложное срабатывание",
  },
  {
    question: "Что такое счёт подозрительности?",
    answer:
      "Счёт риска контракта рассчитывается на основе комбинации различных индикаторов. Чем выше счёт, тем больше вероятность коррупционного нарушения. Уровни риска: Низкий → Средний → Высокий → Критический.",
  },
  {
    question: "Как создать выгрузку в Excel?",
    answer:
      'Перейдите в раздел "Выгрузки", нажмите "Создать выгрузку", выберите индикатор и приоритет. Система обработает запрос асинхронно и уведомит вас через Telegram когда файл будет готов.',
  },
  {
    question: "Как подключить Telegram-уведомления?",
    answer:
      'Напишите боту @daca_info_bot команду /connect — бот пришлёт 6-значный код. Введите его в разделе "Аккаунт" → "Telegram". После этого вы будете получать уведомления о готовых выгрузках.',
  },
  {
    question: "Что означает каждый индикатор?",
    answer:
      "• Изменение суммы контракта — анализ подозрительных изменений в сумме контрактов через допсоглашения\n• Дробление контракта — выявление закупок, намеренно разбитых на мелкие части для обхода конкурса\n• Супер/мин. демпинг — выявление нереально низких цен, ведущих к некачественному исполнению\n• Ускоренные платежи — выявление подозрительно быстрых выплат по контрактам\n• Аномальные цены — статистически отклоняющиеся цены (завышенные или заниженные)\n• Интенсивность партнёрства — выявление устойчивых пар заказчик-поставщик\n• Совместные участники — выявление компаний, систематически подающих заявки вместе",
  },
  {
    question: "Как связаться с нами?",
    answer:
      "Вступите в наш Telegram-чат для обратной связи и вопросов: @daca_news_chat",
  },
];

function FaqPage() {
  return (
    <div className="max-w-5xl space-y-6 p-6">
      <section className="rounded-[2rem] border bg-[radial-gradient(circle_at_top_left,rgba(14,165,233,0.12),transparent_24%),radial-gradient(circle_at_bottom_right,rgba(16,185,129,0.10),transparent_18%)] p-8">
        <div className="space-y-3">
          <div className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-primary/10 text-primary">
              <BookOpen className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-2xl font-semibold">Справка</h2>
              <p className="text-sm text-muted-foreground">
                Ключевые ответы по работе с системой
              </p>
            </div>
          </div>
          <p className="max-w-3xl text-sm leading-7 text-muted-foreground">
            Здесь собраны базовые пояснения по индикаторам, выгрузкам,
            Telegram-уведомлениям и логике работы AdalQarau.
          </p>
        </div>
      </section>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.25fr)_320px]">
        <Card>
          <CardContent className="p-0">
            <AccordionPrimitive.Root type="multiple" className="divide-y">
              {FAQ_ITEMS.map((item, i) => (
                <AccordionPrimitive.Item
                  key={i}
                  value={String(i)}
                  className="px-4"
                >
                  <AccordionPrimitive.Header>
                    <AccordionPrimitive.Trigger
                      className={cn(
                        "flex w-full items-center justify-between py-4 text-sm font-medium transition-all hover:underline [&[data-state=open]>svg]:rotate-180",
                      )}
                    >
                      {item.question}
                      <ChevronDown className="h-4 w-4 shrink-0 transition-transform duration-200" />
                    </AccordionPrimitive.Trigger>
                  </AccordionPrimitive.Header>
                  <AccordionPrimitive.Content className="overflow-hidden text-sm data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down">
                    <div className="pb-4 whitespace-pre-line text-muted-foreground">
                      {item.answer}
                    </div>
                  </AccordionPrimitive.Content>
                </AccordionPrimitive.Item>
              ))}
            </AccordionPrimitive.Root>
          </CardContent>
        </Card>

        <div className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <LifeBuoy className="h-4 w-4" />
                Поддержка
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3 text-sm">
              <a
                href="https://t.me/daca_news_chat"
                target="_blank"
                rel="noopener noreferrer"
                className="block rounded-xl border p-3 transition-colors hover:bg-muted/50"
              >
                Чат поддержки
              </a>
              <a
                href="https://t.me/daca_news"
                target="_blank"
                rel="noopener noreferrer"
                className="block rounded-xl border p-3 transition-colors hover:bg-muted/50"
              >
                Канал новостей
              </a>
              <a
                href="https://t.me/daca_info_bot"
                target="_blank"
                rel="noopener noreferrer"
                className="block rounded-xl border p-3 transition-colors hover:bg-muted/50"
              >
                <span className="flex items-center gap-2">
                  <Send className="h-4 w-4 text-primary" />
                  Telegram-бот
                </span>
              </a>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
