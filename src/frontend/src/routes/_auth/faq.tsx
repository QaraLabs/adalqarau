import * as AccordionPrimitive from "@radix-ui/react-accordion";
import { createFileRoute } from "@tanstack/react-router";
import { BookOpen, ChevronDown, LifeBuoy, Send } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useLocale } from "@/lib/i18n";
import { cn } from "@/lib/utils";

export const Route = createFileRoute("/_auth/faq")({
  component: FaqPage,
});

const copyByLocale = {
  ru: {
    title: "Справка",
    subtitle: "Ключевые ответы по работе с системой",
    description:
      "Здесь собраны базовые пояснения по индикаторам, выгрузкам, Telegram-уведомлениям и логике работы AdalQarau.",
    support: "Поддержка",
    supportChat: "Чат поддержки",
    newsChannel: "Канал новостей",
    telegramBot: "Telegram-бот",
    items: [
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
    ],
  },
  en: {
    title: "Help",
    subtitle: "Key answers for working with the system",
    description:
      "Basic explanations about indicators, exports, Telegram notifications, and how AdalQarau works.",
    support: "Support",
    supportChat: "Support chat",
    newsChannel: "News channel",
    telegramBot: "Telegram bot",
    items: [
      {
        question: "What is AdalQarau?",
        answer:
          'AdalQarau is a system for analyzing public procurement in Kazakhstan with automatic corruption risk detection. The name means "honest view" in Kazakh.',
      },
      {
        question: "What do corruption risk indicators mean?",
        answer:
          "Each indicator reflects a specific pattern associated with corruption in procurement: inflated prices, contract fragmentation, dumping, accelerated payments, and more. The system automatically analyzes data and detects suspicious cases.",
      },
      {
        question: "What do indicator statuses mean?",
        answer:
          "• In review — the record has just entered the system\n• In progress — an analyst has taken the record into work\n• Resolved — a confirmed corruption risk case\n• Rejected — a false positive",
      },
      {
        question: "What is a suspiciousness score?",
        answer:
          "The contract risk score is calculated from a combination of indicators. The higher the score, the higher the probability of a corruption violation. Risk levels: Low → Medium → High → Critical.",
      },
      {
        question: "How do I create an Excel export?",
        answer:
          'Open "Exports", click "Create export", choose an indicator and priority. The system will process the request asynchronously and notify you in Telegram when the file is ready.',
      },
      {
        question: "How do I connect Telegram notifications?",
        answer:
          'Send /connect to @daca_info_bot. The bot will send a 6-digit code. Enter it in "Account" → "Telegram". After that you will receive notifications about completed exports.',
      },
      {
        question: "What does each indicator mean?",
        answer:
          "• Contract sum increase — detects suspicious contract amount changes through amendments\n• Contract fragmentation — detects procurements intentionally split into small parts to bypass competition\n• Super/min dumping — detects unrealistically low prices that can lead to poor delivery\n• Accelerated payments — detects suspiciously fast contract payments\n• Anomalous prices — statistically unusual prices, either inflated or understated\n• Partnership intensity — detects stable customer-supplier pairs\n• Joint bidders — detects companies that systematically submit bids together",
      },
      {
        question: "How can I contact you?",
        answer:
          "Join our Telegram chat for feedback and questions: @daca_news_chat",
      },
    ],
  },
  kk: {
    title: "Анықтама",
    subtitle: "Жүйемен жұмыс істеу бойынша негізгі жауаптар",
    description:
      "Мұнда индикаторлар, экспорттар, Telegram хабарламалары және AdalQarau жұмысының логикасы туралы негізгі түсіндірмелер жиналған.",
    support: "Қолдау",
    supportChat: "Қолдау чаты",
    newsChannel: "Жаңалықтар арнасы",
    telegramBot: "Telegram-бот",
    items: [
      {
        question: "AdalQarau деген не?",
        answer:
          "AdalQarau — Қазақстанның мемлекеттік сатып алуларын талдап, сыбайлас жемқорлық тәуекелдерін автоматты түрде анықтайтын жүйе. Атауы қазақ тіліндегі «адал қарау» мағынасын береді.",
      },
      {
        question: "Сыбайлас жемқорлық тәуекелі индикаторлары нені білдіреді?",
        answer:
          "Әр индикатор мемлекеттік сатып алулардағы жемқорлыққа тән нақты үлгіні көрсетеді: бағаны көтеру, шарттарды бөлшектеу, демпинг, жедел төлемдер және т.б. Жүйе деректерді автоматты түрде талдап, күдікті жағдайларды анықтайды.",
      },
      {
        question: "Индикатор мәртебелері нені білдіреді?",
        answer:
          "• Қарауда — жазба жүйеге жаңа түсті\n• Жұмыста — аналитик жазбаны жұмысқа алды\n• Шешілді — жемқорлық тәуекелі расталған жағдай\n• Қабылданбады — жалған іске қосылу",
      },
      {
        question: "Күдіктілік ұпайы деген не?",
        answer:
          "Шарттың тәуекел ұпайы әртүрлі индикаторлардың комбинациясы негізінде есептеледі. Ұпай неғұрлым жоғары болса, жемқорлық бұзушылығының ықтималдығы соғұрлым жоғары. Тәуекел деңгейлері: Төмен → Орташа → Жоғары → Критикалық.",
      },
      {
        question: "Excel экспортын қалай жасауға болады?",
        answer:
          '"Экспорттар" бөліміне өтіп, "Экспорт жасау" батырмасын басыңыз, индикатор мен басымдықты таңдаңыз. Жүйе сұрауды асинхронды өңдеп, файл дайын болғанда Telegram арқылы хабарлайды.',
      },
      {
        question: "Telegram хабарламаларын қалай қосуға болады?",
        answer:
          '@daca_info_bot ботыңызға /connect пәрменін жазыңыз. Бот 6 таңбалы код жібереді. Оны "Аккаунт" → "Telegram" бөлімінде енгізіңіз. Содан кейін дайын экспорттар туралы хабарламалар аласыз.',
      },
      {
        question: "Әр индикатор нені білдіреді?",
        answer:
          "• Шарт сомасының өзгеруі — қосымша келісімдер арқылы шарт сомасының күдікті өзгерістерін талдау\n• Шартты бөлшектеу — конкурсты айналып өту үшін сатып алуды әдейі ұсақ бөліктерге бөлу\n• Супер/мин. демпинг — сапасыз орындауға әкелуі мүмкін шынайы емес төмен бағаларды анықтау\n• Жедел төлемдер — шарттар бойынша күдікті жылдам төлемдерді анықтау\n• Аномалды бағалар — статистикалық ауытқыған бағалар (жоғары немесе төмен)\n• Серіктестік қарқындылығы — тұрақты тапсырыс беруші-жеткізуші жұптарын анықтау\n• Бірлескен қатысушылар — өтінімдерді жүйелі түрде бірге беретін компанияларды анықтау",
      },
      {
        question: "Бізбен қалай байланысуға болады?",
        answer:
          "Кері байланыс және сұрақтар үшін Telegram чатымызға қосылыңыз: @daca_news_chat",
      },
    ],
  },
};

function FaqPage() {
  const { locale } = useLocale();
  const copy = copyByLocale[locale];

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 pb-6">
      <section className="rounded-xl border bg-card p-8">
        <div className="space-y-3">
          <div className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-lg bg-secondary text-foreground">
              <BookOpen className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-2xl font-semibold">{copy.title}</h2>
              <p className="text-sm text-muted-foreground">{copy.subtitle}</p>
            </div>
          </div>
          <p className="max-w-3xl text-sm leading-7 text-muted-foreground">
            {copy.description}
          </p>
        </div>
      </section>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.25fr)_320px]">
        <Card>
          <CardContent className="p-0">
            <AccordionPrimitive.Root type="multiple" className="divide-y">
              {copy.items.map((item, i) => (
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
                {copy.support}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3 text-sm">
              <a
                href="https://t.me/daca_news_chat"
                target="_blank"
                rel="noopener noreferrer"
                className="block rounded-lg border p-3 transition-colors hover:bg-muted/50"
              >
                {copy.supportChat}
              </a>
              <a
                href="https://t.me/daca_news"
                target="_blank"
                rel="noopener noreferrer"
                className="block rounded-lg border p-3 transition-colors hover:bg-muted/50"
              >
                {copy.newsChannel}
              </a>
              <a
                href="https://t.me/daca_info_bot"
                target="_blank"
                rel="noopener noreferrer"
                className="block rounded-lg border p-3 transition-colors hover:bg-muted/50"
              >
                <span className="flex items-center gap-2">
                  <Send className="h-4 w-4 text-primary" />
                  {copy.telegramBot}
                </span>
              </a>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
