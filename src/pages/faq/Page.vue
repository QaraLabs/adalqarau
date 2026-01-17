<script setup lang="ts">
import { ref } from "vue";
import { HelpCircle, ChevronDown } from "lucide-vue-next";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/shared/ui/card";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/shared/ui/collapsible";

interface FaqItem {
  question: string;
  answer: string;
  details?: string[];
}

interface FaqSection {
  title: string;
  description: string;
  items: FaqItem[];
}

const openItems = ref<Set<string>>(new Set());

const toggleItem = (id: string) => {
  if (openItems.value.has(id)) {
    openItems.value.delete(id);
  } else {
    openItems.value.add(id);
  }
};

const faqSections: FaqSection[] = [
  {
    title: "Индикаторы контрактов",
    description: "Информация об индикаторах, анализирующих контракты",
    items: [
      {
        question: "Что такое индикатор «Увеличение суммы договора»?",
        answer:
          "Индикатор выявляет контракты, где фактическая сумма значительно отличается от плановой суммы. Это может указывать на нарушения в исполнении контракта.",
        details: [
          "Анализируются контракты с суммой от 10 000 000 тенге",
          "Учитывается разница между плановой и фактической суммой",
          "Выявляются случаи необоснованного увеличения стоимости",
        ],
      },
      {
        question: "Что такое индикатор «Ускоренное согласование оплаты»?",
        answer:
          "Индикатор выявляет контракты с признаками ускоренного согласования оплаты: быстрые платежи, несвоевременное выполнение обязательств.",
        details: [
          "Анализируются контракты с суммой от 10 000 000 тенге",
          "Учитывается срок согласования оплаты",
          "Выявляются систематические нарушения сроков",
        ],
      },
      {
        question: "Что такое индикатор «Сверх демпинговые договора»?",
        answer:
          "Индикатор выявляет контракты, где цена была снижена более чем на определённый процент от начальной стоимости. Чрезмерное снижение цены может указывать на сговор или невозможность качественного исполнения.",
        details: [
          "Анализируются контракты с суммой от 10 000 000 тенге",
          "Порог снижения цены настраивается (по умолчанию 20%)",
          "Учитывается соотношение итоговой и начальной цены",
        ],
      },
      {
        question: "Что такое индикатор «Договора с минимальным демпингом»?",
        answer:
          "Индикатор выявляет контракты с минимальным снижением цены, что может указывать на отсутствие реальной конкуренции или формальное проведение закупки.",
        details: [
          "Анализируются контракты с суммой от 10 000 000 тенге",
          "Порог минимального снижения настраивается (по умолчанию менее 1%)",
          "Выявляет «договорные» закупки",
        ],
      },
    ],
  },
  {
    title: "Индикаторы взаимосвязей",
    description:
      "Информация об индикаторах, анализирующих связи между участниками",
    items: [
      {
        question: "Что такое индикатор «Анализ интенсивности партнерства»?",
        answer:
          "Индикатор выявляет устойчивые пары заказчиков и поставщиков, которые регулярно заключают контракты между собой. Это может указывать на аффилированность или коррупционные связи.",
        details: [
          "Анализируются ВСЕ контракты независимо от суммы",
          "Учитывается количество совместных контрактов",
          "Выявляются «эксклюзивные» поставщики",
        ],
      },
      {
        question: "Что такое индикатор «Частые совместные участия в тендерах»?",
        answer:
          "Индикатор выявляет компании, которые регулярно участвуют в одних и тех же закупках. Это может указывать на картельный сговор.",
        details: [
          "Анализируются ВСЕ контракты независимо от суммы",
          "Учитывается совместное участие в торгах",
          "Выявляются группы «постоянных участников»",
        ],
      },
    ],
  },
  {
    title: "Индикаторы цен",
    description: "Информация об индикаторах, анализирующих ценообразование",
    items: [
      {
        question: "Что такое индикатор «Аномальные цены»?",
        answer:
          "Индикатор выявляет позиции в контрактах с ценами, значительно отличающимися от медианной рыночной цены. Это помогает обнаружить завышение или занижение цен.",
        details: [
          "Анализируются позиции с ценой от 100 000 тенге",
          "Медианная цена рассчитывается по всем контрактам",
          "Выявляются отклонения выше заданного порога",
        ],
      },
    ],
  },
  {
    title: "Общие вопросы",
    description: "Часто задаваемые вопросы о системе",
    items: [
      {
        question: "Откуда берутся данные?",
        answer:
          "Данные получаются из открытых источников государственных закупок Республики Казахстан. Система автоматически синхронизирует и анализирует информацию о контрактах.",
        details: [
          "Источник: goszakup.gov.kz",
          "Обновление данных происходит ежедневно",
          "Хранятся все контракты независимо от суммы",
        ],
      },
      {
        question: "Как часто обновляются индикаторы?",
        answer:
          "Индикаторы пересчитываются автоматически по расписанию после синхронизации новых данных.",
        details: [
          "Синхронизация контрактов: ежедневно",
          "Расчёт индикаторов: после каждой синхронизации",
          "Результаты доступны в течение нескольких часов",
        ],
      },
      {
        question: "Что означают статусы индикаторов?",
        answer:
          "Каждый выявленный индикатор может иметь один из статусов, отражающих результат проверки.",
        details: [
          "Открыт — требует проверки аналитиком",
          "На проверке — находится в работе",
          "Подтверждён — нарушение подтверждено",
          "Отклонён — ложное срабатывание",
        ],
      },
      {
        question: "Что такое раздел «Визуализация»?",
        answer:
          "Раздел визуализации предоставляет интерактивные графики и диаграммы для анализа данных о закупках. Доступен только администраторам системы.",
        details: [
          "Рост рынка: контракты, поставщики и заказчики по годам",
          "Конкуренция в тендерах: среднее число участников",
          "Региональный анализ: индикаторы по регионам",
          "Тренды индикаторов: динамика выявленных рисков",
          "Способы закупки: распределение по методам закупки",
        ],
      },
    ],
  },
];
</script>

<template>
  <Page>
    <PageHeader>
      <div class="flex items-center gap-3">
        <div
          class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
        >
          <HelpCircle class="h-5 w-5 text-primary" />
        </div>
        <div>
          <PageTitle class="mb-0">Справка</PageTitle>
          <p class="text-sm text-muted-foreground">
            Часто задаваемые вопросы о системе и индикаторах
          </p>
        </div>
      </div>
    </PageHeader>

    <PageContent>
      <div class="space-y-8">
        <Card v-for="(section, sectionIndex) in faqSections" :key="section.title">
          <CardHeader>
            <CardTitle>{{ section.title }}</CardTitle>
            <CardDescription>{{ section.description }}</CardDescription>
          </CardHeader>
          <CardContent class="space-y-2">
            <Collapsible
              v-for="(item, itemIndex) in section.items"
              :key="item.question"
              :open="openItems.has(`${sectionIndex}-${itemIndex}`)"
              class="rounded-lg border"
            >
              <CollapsibleTrigger
                class="flex w-full items-center justify-between p-4 text-left font-medium hover:bg-muted/50"
                @click="toggleItem(`${sectionIndex}-${itemIndex}`)"
              >
                <span>{{ item.question }}</span>
                <ChevronDown
                  class="h-4 w-4 shrink-0 transition-transform duration-200"
                  :class="{
                    'rotate-180': openItems.has(`${sectionIndex}-${itemIndex}`),
                  }"
                />
              </CollapsibleTrigger>
              <CollapsibleContent>
                <div class="border-t px-4 py-3">
                  <p class="text-muted-foreground">{{ item.answer }}</p>
                  <ul
                    v-if="item.details?.length"
                    class="mt-3 list-inside list-disc space-y-1 text-sm text-muted-foreground"
                  >
                    <li v-for="detail in item.details" :key="detail">
                      {{ detail }}
                    </li>
                  </ul>
                </div>
              </CollapsibleContent>
            </Collapsible>
          </CardContent>
        </Card>
      </div>
    </PageContent>
  </Page>
</template>
