import * as AccordionPrimitive from "@radix-ui/react-accordion";
import { createFileRoute } from "@tanstack/react-router";
import {
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  LifeBuoy,
  Send,
} from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { cn } from "@/lib/utils";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/_auth/faq")({
  component: FaqPage,
});

const VIDEO_BASE_URL = "https://s3.adalqarau.kz/dacadb/video-lessons";

const videoObjectNames = [
  "visualization",
  "company-search",
  "suspicious-contracts",
  "contract-sum-increase",
  "contract-fragmentation",
  "super-dumping",
  "minimal-dumping",
  "accelerated-payments",
  "anomalous-prices",
  "partnership-intensity",
  "joint-bidders",
];

const copyByLocale = {
  ru: {
    title: "Справка",
    subtitle: "Ключевые ответы по работе с системой",
    description:
      "Здесь собраны базовые пояснения по индикаторам, выгрузкам, Telegram-уведомлениям и логике работы AdalQarau.",
    videoTitle: "Видеоуроки",
    videoSubtitle: "Короткие инструкции по основным разделам системы",
    videoDescription:
      "Уроки показывают, где открыть нужный раздел, какие фильтры использовать и как читать результаты анализа.",
    previousVideo: "Предыдущее видео",
    nextVideo: "Следующее видео",
    lessonCounter: (current: number, total: number) => `${current} из ${total}`,
    support: "Поддержка",
    supportChat: "Чат поддержки",
    newsChannel: "Канал новостей",
    telegramBot: "Telegram-бот",
    methodologyTitle: "Методология",
    methodologySubtitle:
      "Индикаторы AdalQarau — это проверяемые правила для отбора аномалий, а не автоматическое обвинение.",
    methodologyItems: [
      {
        title: "Как считается аномальная цена",
        description:
          "Система сравнивает цену позиции с медианной ценой по сопоставимым данным и считает отклонение по формуле |цена − медиана| / медиана × 100%. В индикатор попадают значения от 15% и выше.",
      },
      {
        title: "Почему бывают значения выше 10 000%",
        description:
          "Сверхвысокое отклонение часто появляется, когда в договоре ошибочно указано количество или единица измерения: цена выглядит выше медианы в десятки или сотни раз. Это не делает строку мусором, потому что ошибка количества в договоре тоже является нарушением и требует проверки.",
      },
      {
        title: "Ограничение сравнения по ТРУ",
        description:
          "ТРУ помогает группировать позиции, но один код не всегда означает полностью одинаковый товар. Поэтому в аномальных ценах и других индикаторах иногда сравниваются разные товары с одним кодом ТРУ; аналитик должен смотреть описание закупки, единицу измерения и контекст договора.",
      },
    ],
    videoLessons: [
      {
        title: "Визуализация закупок",
        description:
          "Графы связей, динамика закупок и быстрый обзор структуры данных.",
      },
      {
        title: "Поиск компании",
        description:
          "Профиль организации, история участия и переход к связанным индикаторам.",
      },
      {
        title: "Подозрительные договоры",
        description:
          "Проверка договоров до завершения конкурса и работа с найденными рисками.",
      },
      {
        title: "Увеличение суммы договора",
        description:
          "Анализ дополнительных соглашений и подозрительных изменений суммы.",
      },
      {
        title: "Фрагментация договоров",
        description:
          "Как находить закупки, разбитые на части для обхода конкурсных процедур.",
      },
      {
        title: "Сверхдемпинг",
        description:
          "Поиск договоров с аномально низким снижением цены относительно плана.",
      },
      {
        title: "Минимальный демпинг",
        description:
          "Выявление закупок с минимальным снижением и слабой конкуренцией.",
      },
      {
        title: "Ускоренное согласование",
        description:
          "Проверка подозрительно быстрых согласований и оплат по договорам.",
      },
      {
        title: "Аномальные цены",
        description:
          "Сравнение цен с рынком и поиск статистических отклонений, включая сверхвысокие значения выше 10 000%.",
      },
      {
        title: "Интенсивность партнёрства",
        description:
          "Поиск устойчивых связей между заказчиками и поставщиками.",
      },
      {
        title: "Частые совместные участия",
        description:
          "Анализ компаний, которые регулярно участвуют в тендерах вместе.",
      },
    ],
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
        question:
          "Почему я не могу изменять индикаторы или создавать выгрузки?",
        answer:
          "По умолчанию пользователь входит в режиме просмотра. В этом режиме нельзя изменять значения индикаторов, менять статусы, создавать выгрузки и выполнять другие рабочие действия. Если нужен расширенный доступ, обратитесь в Telegram-чат поддержки: @daca_news_chat.",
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
          "• Изменение суммы контракта — анализ подозрительных изменений в сумме контрактов через допсоглашения\n• Дробление контракта — выявление закупок, намеренно разбитых на мелкие части для обхода конкурса\n• Супер/мин. демпинг — выявление нереально низких цен, ведущих к некачественному исполнению\n• Ускоренные платежи — выявление подозрительно быстрых выплат по контрактам\n• Аномальные цены — статистически отклоняющиеся цены (завышенные или заниженные). Значения выше 10 000% часто указывают на ошибку количества в договоре; это тоже нарушение. ТРУ не всегда означает полностью одинаковый товар, поэтому в сравнение иногда попадают разные позиции с одним кодом ТРУ\n• Интенсивность партнёрства — выявление устойчивых пар заказчик-поставщик\n• Совместные участники — выявление компаний, систематически подающих заявки вместе",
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
    videoTitle: "Video lessons",
    videoSubtitle: "Short walkthroughs for the main system sections",
    videoDescription:
      "The lessons show where to open each section, which filters to use, and how to read the analysis results.",
    previousVideo: "Previous video",
    nextVideo: "Next video",
    lessonCounter: (current: number, total: number) => `${current} of ${total}`,
    support: "Support",
    supportChat: "Support chat",
    newsChannel: "News channel",
    telegramBot: "Telegram bot",
    methodologyTitle: "Methodology",
    methodologySubtitle:
      "AdalQarau indicators are auditable screening rules for anomalies, not automatic accusations.",
    methodologyItems: [
      {
        title: "How anomalous price is calculated",
        description:
          "The system compares an item price with a median price from comparable data and calculates deviation as |price − median| / median × 100%. Values from 15% and above are included in the indicator.",
      },
      {
        title: "Why values above 10,000% appear",
        description:
          "An extreme deviation often appears when the contract quantity or unit is entered incorrectly: the price looks tens or hundreds of times higher than the median. The row is not just noise, because a quantity error in a contract is also a violation that requires review.",
      },
      {
        title: "TRU comparison limitation",
        description:
          "TRU helps group procurement items, but one code does not always mean fully identical goods. Therefore anomalous prices and other indicators can sometimes compare different items with the same TRU code; analysts should check the procurement description, unit, and contract context.",
      },
    ],
    videoLessons: [
      {
        title: "Procurement visualization",
        description:
          "Relationship graphs, procurement dynamics, and a quick overview of the data structure.",
      },
      {
        title: "Company search",
        description:
          "Organization profiles, participation history, and links to related indicators.",
      },
      {
        title: "Suspicious contracts",
        description:
          "Checking contracts before tender completion and working with detected risks.",
      },
      {
        title: "Contract sum increase",
        description:
          "Analyzing amendments and suspicious changes in contract amounts.",
      },
      {
        title: "Contract fragmentation",
        description:
          "Finding procurements split into parts to bypass competitive procedures.",
      },
      {
        title: "Super dumping",
        description:
          "Finding contracts with abnormally low price reductions compared with planned value.",
      },
      {
        title: "Minimal dumping",
        description:
          "Detecting procurements with minimal reduction and weak competition.",
      },
      {
        title: "Accelerated approval",
        description:
          "Checking suspiciously fast approvals and payments for contracts.",
      },
      {
        title: "Anomalous prices",
        description:
          "Comparing prices against the market and finding statistical deviations, including extreme values above 10,000%.",
      },
      {
        title: "Partnership intensity",
        description:
          "Finding stable relationships between customers and suppliers.",
      },
      {
        title: "Frequent joint participation",
        description:
          "Analyzing companies that regularly participate in tenders together.",
      },
    ],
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
        question: "Why can't I edit indicators or create exports?",
        answer:
          "By default, users sign in with viewer access. In this mode you cannot change indicator values, update statuses, create exports, or perform other working actions. If you need extended access, contact the Telegram support chat: @daca_news_chat.",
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
          "• Contract sum increase — detects suspicious contract amount changes through amendments\n• Contract fragmentation — detects procurements intentionally split into small parts to bypass competition\n• Super/min dumping — detects unrealistically low prices that can lead to poor delivery\n• Accelerated payments — detects suspiciously fast contract payments\n• Anomalous prices — statistically unusual prices, either inflated or understated. Values above 10,000% often point to a quantity error in the contract; this is still a violation. A TRU code does not always mean fully identical goods, so comparisons can sometimes include different items with the same TRU code\n• Partnership intensity — detects stable customer-supplier pairs\n• Joint bidders — detects companies that systematically submit bids together",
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
    videoTitle: "Бейнесабақтар",
    videoSubtitle: "Жүйенің негізгі бөлімдері бойынша қысқа нұсқаулықтар",
    videoDescription:
      "Сабақтарда қажетті бөлімді қайдан ашу, қандай сүзгілерді қолдану және талдау нәтижелерін қалай оқу керектігі көрсетіледі.",
    previousVideo: "Алдыңғы видео",
    nextVideo: "Келесі видео",
    lessonCounter: (current: number, total: number) => `${current} / ${total}`,
    support: "Қолдау",
    supportChat: "Қолдау чаты",
    newsChannel: "Жаңалықтар арнасы",
    telegramBot: "Telegram-бот",
    methodologyTitle: "Әдістеме",
    methodologySubtitle:
      "AdalQarau индикаторлары — автоматты айыптау емес, аномалияларды іріктеуге арналған тексерілетін ережелер.",
    methodologyItems: [
      {
        title: "Аномалды баға қалай есептеледі",
        description:
          "Жүйе позиция бағасын салыстырмалы деректерден алынған медианалық бағамен салыстырып, ауытқуды |баға − медиана| / медиана × 100% формуласы бойынша есептейді. Индикаторға 15% және одан жоғары мәндер кіреді.",
      },
      {
        title: "Неліктен 10 000%-дан жоғары мәндер болады",
        description:
          "Сверхжоғары ауытқу көбіне шарттағы сан немесе өлшем бірлігі қате енгізілгенде пайда болады: баға медианадан ондаған немесе жүздеген есе жоғары көрінеді. Мұндай жазба жай ғана шу емес, өйткені шарттағы сан қатесі де тексеруді қажет ететін бұзушылық.",
      },
      {
        title: "ТРУ бойынша салыстыру шектеуі",
        description:
          "ТРУ позицияларды топтастыруға көмектеседі, бірақ бір код әрдайым толық бірдей тауарды білдірмейді. Сондықтан аномалды бағаларда және басқа индикаторларда бір ТРУ коды бар әртүрлі позициялар салыстырылуы мүмкін; аналитик сатып алу сипаттамасын, өлшем бірлігін және шарт контекстін қарауы керек.",
      },
    ],
    videoLessons: [
      {
        title: "Сатып алуларды визуализациялау",
        description:
          "Байланыс графтары, сатып алу динамикасы және деректер құрылымына қысқа шолу.",
      },
      {
        title: "Компанияны іздеу",
        description:
          "Ұйым профилі, қатысу тарихы және байланысты индикаторларға өту.",
      },
      {
        title: "Күдікті шарттар",
        description:
          "Конкурс аяқталғанға дейін шарттарды тексеру және табылған тәуекелдермен жұмыс.",
      },
      {
        title: "Шарт сомасының ұлғаюы",
        description:
          "Қосымша келісімдерді және шарт сомасындағы күдікті өзгерістерді талдау.",
      },
      {
        title: "Шарттарды фрагментациялау",
        description:
          "Конкурстық рәсімдерді айналып өту үшін бөліктерге бөлінген сатып алуларды табу.",
      },
      {
        title: "Сверхдемпинг",
        description:
          "Жоспарланған сомамен салыстырғанда бағасы тым төмендеген шарттарды табу.",
      },
      {
        title: "Минималды демпинг",
        description:
          "Бағасы аз ғана төмендеген және бәсекесі әлсіз сатып алуларды анықтау.",
      },
      {
        title: "Жедел келісу",
        description:
          "Шарттар бойынша күдікті жылдам келісулер мен төлемдерді тексеру.",
      },
      {
        title: "Аномалды бағалар",
        description:
          "Бағаларды нарықпен салыстыру және 10 000%-дан жоғары сверхжоғары мәндерді қоса алғанда статистикалық ауытқуларды табу.",
      },
      {
        title: "Серіктестік қарқындылығы",
        description:
          "Тапсырыс берушілер мен жеткізушілер арасындағы тұрақты байланыстарды табу.",
      },
      {
        title: "Жиі бірлескен қатысу",
        description:
          "Тендерлерге тұрақты түрде бірге қатысатын компанияларды талдау.",
      },
    ],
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
        question:
          "Неліктен индикаторларды өзгерте немесе экспорт жасай алмаймын?",
        answer:
          "Әдепкі бойынша пайдаланушы көру режимімен кіреді. Бұл режимде индикатор мәндерін өзгертуге, мәртебелерді жаңартуға, экспорт жасауға және басқа жұмыс әрекеттерін орындауға болмайды. Кеңейтілген қолжетімділік қажет болса, Telegram қолдау чатына жазыңыз: @daca_news_chat.",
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
          "• Шарт сомасының өзгеруі — қосымша келісімдер арқылы шарт сомасының күдікті өзгерістерін талдау\n• Шартты бөлшектеу — конкурсты айналып өту үшін сатып алуды әдейі ұсақ бөліктерге бөлу\n• Супер/мин. демпинг — сапасыз орындауға әкелуі мүмкін шынайы емес төмен бағаларды анықтау\n• Жедел төлемдер — шарттар бойынша күдікті жылдам төлемдерді анықтау\n• Аномалды бағалар — статистикалық ауытқыған бағалар (жоғары немесе төмен). 10 000%-дан жоғары мәндер көбіне шарттағы сан қатесін көрсетеді; бұл да бұзушылық. ТРУ коды әрдайым толық бірдей тауарды білдірмейді, сондықтан салыстыруға бір ТРУ коды бар әртүрлі позициялар түсуі мүмкін\n• Серіктестік қарқындылығы — тұрақты тапсырыс беруші-жеткізуші жұптарын анықтау\n• Бірлескен қатысушылар — өтінімдерді жүйелі түрде бірге беретін компанияларды анықтау",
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
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const [activeLessonIndex, setActiveLessonIndex] = useState(0);
  const lessons = copy.videoLessons.map((lesson, index) => ({
    ...lesson,
    src: `${VIDEO_BASE_URL}/${String(index + 1).padStart(2, "0")}-${videoObjectNames[index]}.mp4`,
  }));
  const activeLesson = lessons[activeLessonIndex] ?? lessons[0];
  const showPreviousLesson = () => {
    setActiveLessonIndex(
      (index) => (index - 1 + lessons.length) % lessons.length,
    );
  };
  const showNextLesson = () => {
    setActiveLessonIndex((index) => (index + 1) % lessons.length);
  };

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-8 pb-6">
      <header className="space-y-3">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-normal sm:text-3xl">
            {copy.title}
          </h1>
          <p className="text-base text-muted-foreground">{copy.subtitle}</p>
        </div>
        <p className="max-w-3xl text-sm leading-7 text-muted-foreground">
          {copy.description}
        </p>
      </header>

      <Card className="p-0">
        <AccordionPrimitive.Root
          type="single"
          defaultValue="video-lessons"
          collapsible
        >
          <AccordionPrimitive.Item value="video-lessons">
            <AccordionPrimitive.Header>
              <AccordionPrimitive.Trigger className="flex w-full items-center justify-between gap-4 px-5 py-4 text-left transition-colors hover:bg-muted/40 [&[data-state=open]>svg]:rotate-180">
                <div className="min-w-0 space-y-1">
                  <h2 className="text-xl font-semibold">{copy.videoTitle}</h2>
                  <p className="text-sm font-medium text-muted-foreground">
                    {copy.videoSubtitle}
                  </p>
                  <p className="max-w-3xl text-sm leading-6 text-muted-foreground">
                    {copy.videoDescription}
                  </p>
                </div>
                <ChevronDown className="h-4 w-4 shrink-0 transition-transform duration-200" />
              </AccordionPrimitive.Trigger>
            </AccordionPrimitive.Header>
            <AccordionPrimitive.Content className="overflow-hidden data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down">
              <div className="border-t p-4">
                <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_300px]">
                  <div className="min-w-0 space-y-4">
                    <div className="overflow-hidden rounded-lg border bg-black">
                      <video
                        key={activeLesson.src}
                        className="aspect-video h-full w-full object-contain"
                        controls
                        preload="metadata"
                        playsInline
                      >
                        <source src={activeLesson.src} type="video/mp4" />
                      </video>
                    </div>
                    <div className="flex flex-wrap items-start justify-between gap-3">
                      <div className="min-w-0 space-y-1">
                        <p className="text-xs font-medium text-muted-foreground">
                          {copy.lessonCounter(
                            activeLessonIndex + 1,
                            lessons.length,
                          )}
                        </p>
                        <h3 className="text-base font-semibold">
                          {activeLesson.title}
                        </h3>
                        <p className="max-w-2xl text-sm leading-6 text-muted-foreground">
                          {activeLesson.description}
                        </p>
                      </div>
                      <div className="flex shrink-0 items-center gap-2">
                        <Button
                          type="button"
                          variant="outline"
                          size="icon"
                          aria-label={copy.previousVideo}
                          onClick={showPreviousLesson}
                        >
                          <ChevronLeft className="h-4 w-4" />
                        </Button>
                        <Button
                          type="button"
                          variant="outline"
                          size="icon"
                          aria-label={copy.nextVideo}
                          onClick={showNextLesson}
                        >
                          <ChevronRight className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                  </div>

                  <div className="min-w-0 rounded-lg border">
                    <div className="max-h-[520px] overflow-y-auto p-2">
                      {lessons.map((lesson, index) => (
                        <button
                          key={lesson.src}
                          type="button"
                          className={cn(
                            "flex w-full items-start gap-3 rounded-md px-3 py-2 text-left transition-colors",
                            index === activeLessonIndex
                              ? "bg-muted text-foreground"
                              : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
                          )}
                          onClick={() => setActiveLessonIndex(index)}
                        >
                          <span className="flex h-7 w-7 shrink-0 items-center justify-center border bg-background text-xs font-semibold">
                            {index + 1}
                          </span>
                          <span className="min-w-0">
                            <span className="block text-sm font-medium">
                              {lesson.title}
                            </span>
                            <span className="mt-1 line-clamp-2 block text-xs leading-5">
                              {lesson.description}
                            </span>
                          </span>
                        </button>
                      ))}
                    </div>
                  </div>
                </div>
              </div>
            </AccordionPrimitive.Content>
          </AccordionPrimitive.Item>
        </AccordionPrimitive.Root>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-xl">{copy.methodologyTitle}</CardTitle>
          <p className="text-sm leading-6 text-muted-foreground">
            {copy.methodologySubtitle}
          </p>
        </CardHeader>
        <CardContent>
          <div className="grid gap-3 md:grid-cols-3">
            {copy.methodologyItems.map((item) => (
              <div key={item.title} className="rounded-lg border p-4 text-sm">
                <h3 className="font-medium">{item.title}</h3>
                <p className="mt-2 leading-6 text-muted-foreground">
                  {item.description}
                </p>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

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
