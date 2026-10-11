import {
  ArrowRight,
  Bold,
  Building2,
  Download,
  FileSearch,
  Inbox,
  Info,
  Italic,
  LayoutDashboard,
  MoreHorizontal,
  Search,
  Trash2,
  TriangleAlert,
  Underline,
} from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import {
  Avatar,
  AvatarFallback,
  AvatarGroup,
  AvatarGroupCount,
  AvatarImage,
} from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandShortcut,
} from "@/components/ui/command";
import { DatePicker } from "@/components/ui/date-picker";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import { Kbd, KbdGroup } from "@/components/ui/kbd";
import { Label } from "@/components/ui/label";
import {
  Popover,
  PopoverContent,
  PopoverDescription,
  PopoverHeader,
  PopoverTitle,
  PopoverTrigger,
} from "@/components/ui/popover";
import { Progress } from "@/components/ui/progress";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
} from "@/components/ui/sidebar";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { Switch } from "@/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { Toggle } from "@/components/ui/toggle";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { Block, Example, previewState, Section, StateMatrix } from "./showcase";

const BUTTON_VARIANTS = [
  "default",
  "secondary",
  "outline",
  "ghost",
  "destructive",
  "link",
] as const;

const BADGE_VARIANTS = [
  "default",
  "secondary",
  "outline",
  "destructive",
] as const;

export function Actions() {
  return (
    <Section
      id="actions"
      title="Actions."
      lede="Every primary action is a near-black pill and every secondary one a beige pill. Buttons are never coloured."
    >
      <Block
        name="Button"
        when="One primary action per group; the rest step down."
      >
        <Example>
          <Button>Open the queue</Button>
          <Button variant="secondary">Export</Button>
          <Button variant="ghost">Reset filters</Button>
        </Example>
        <StateMatrix
          rows={BUTTON_VARIANTS}
          states={[
            "default",
            "hover",
            "focus",
            "active",
            "disabled",
            "loading",
          ]}
          render={(variant, state) =>
            state === "loading" ? (
              <Button variant={variant} disabled>
                <Spinner data-icon="inline-start" />
                Save draft
              </Button>
            ) : (
              <Button variant={variant} {...previewState(state)}>
                Save draft
              </Button>
            )
          }
        />
        <Example title="sizes: xs, sm, default, lg, xl">
          <Button size="xs">Review</Button>
          <Button size="sm">Review</Button>
          <Button>Review</Button>
          <Button size="lg">Review</Button>
          <Button size="xl">
            <Download data-icon="inline-start" />
            Get the report
          </Button>
        </Example>
        <Example title="with icon: leading, trailing, icon only">
          <Button variant="secondary">
            <Download data-icon="inline-start" />
            Export
          </Button>
          <Button variant="outline">
            All indicators
            <ArrowRight data-icon="inline-end" />
          </Button>
          <Button variant="ghost" size="icon" aria-label="More actions">
            <MoreHorizontal />
          </Button>
          <Button variant="destructive" size="icon-sm" aria-label="Delete">
            <Trash2 />
          </Button>
        </Example>
        <Example title="current page in navigation">
          <Button variant="ghost" aria-current="page">
            Overview
          </Button>
          <Button variant="ghost">Organizations</Button>
          <Button variant="ghost">Statistics</Button>
        </Example>
        <Example title="long label" className="max-w-xs">
          <Button variant="secondary" className="max-w-full">
            <span className="truncate">
              Export every contract that matches the current filters
            </span>
          </Button>
        </Example>
      </Block>

      <Block
        name="Toggle and ToggleGroup"
        when="A view option, or one choice out of a few."
      >
        <Example>
          <Toggle aria-label="Bold">
            <Bold />
          </Toggle>
          <Toggle variant="outline" defaultPressed>
            <Italic data-icon="inline-start" />
            Italic
          </Toggle>
          <ToggleGroup type="single" defaultValue="score" variant="outline">
            <ToggleGroupItem value="score">By score</ToggleGroupItem>
            <ToggleGroupItem value="sum">By sum</ToggleGroupItem>
            <ToggleGroupItem value="date">By date</ToggleGroupItem>
          </ToggleGroup>
          <ToggleGroup type="multiple" spacing={0} variant="outline">
            <ToggleGroupItem value="bold" aria-label="Bold">
              <Bold />
            </ToggleGroupItem>
            <ToggleGroupItem value="italic" aria-label="Italic">
              <Italic />
            </ToggleGroupItem>
            <ToggleGroupItem value="underline" aria-label="Underline">
              <Underline />
            </ToggleGroupItem>
          </ToggleGroup>
        </Example>
      </Block>

      <Block
        name="Badge"
        when="A 6px chip for a status or a count. Risk levels use RiskBadge."
      >
        <Example>
          {BADGE_VARIANTS.map((variant) => (
            <Badge key={variant} variant={variant}>
              {variant}
            </Badge>
          ))}
          <Badge variant="secondary">
            <Building2 data-icon="inline-start" />
            Customer
          </Badge>
          <Badge variant="outline" className="max-w-40">
            <span className="truncate">
              Ministry of digital development and innovation
            </span>
          </Badge>
        </Example>
      </Block>

      <Block
        name="Kbd"
        when="A keyboard shortcut next to the action it triggers."
      >
        <Example>
          <KbdGroup>
            <Kbd>⌘</Kbd>
            <Kbd>K</Kbd>
          </KbdGroup>
          <Button variant="outline">
            <Search data-icon="inline-start" />
            Search
            <Kbd>/</Kbd>
          </Button>
        </Example>
      </Block>
    </Section>
  );
}

export function Inputs() {
  const [date, setDate] = useState("");
  return (
    <Section
      id="inputs"
      title="Inputs."
      lede="Fields are white fragments with a hairline, so they read the same on the page and inside a beige panel."
    >
      <div className="grid gap-12 lg:grid-cols-2">
        <Block name="Field" when="Label, control, then help or error text.">
          <FieldGroup>
            <Field>
              <FieldLabel htmlFor="ds-bin">Organization BIN</FieldLabel>
              <Input id="ds-bin" placeholder="12 digits" />
              <FieldDescription>
                The business identification number of the customer or supplier.
              </FieldDescription>
            </Field>
            <Field data-invalid>
              <FieldLabel htmlFor="ds-sum">Minimum contract sum</FieldLabel>
              <Input id="ds-sum" defaultValue="-500" aria-invalid />
              <FieldError>Enter a sum of zero or more.</FieldError>
            </Field>
            <Field data-disabled>
              <FieldLabel htmlFor="ds-region">Region</FieldLabel>
              <Input id="ds-region" defaultValue="Astana" disabled />
            </Field>
            <Field>
              <FieldLabel htmlFor="ds-note">Reviewer note</FieldLabel>
              <Textarea
                id="ds-note"
                placeholder="What should the next reviewer check?"
              />
            </Field>
          </FieldGroup>
        </Block>

        <Block
          name="Choices"
          when="Select for long lists, checkboxes and switches for settings."
        >
          <FieldGroup>
            <Field>
              <FieldLabel htmlFor="ds-year">Year</FieldLabel>
              <Select defaultValue="2026">
                <SelectTrigger id="ds-year" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectItem value="2026">2026</SelectItem>
                    <SelectItem value="2025">2025</SelectItem>
                    <SelectItem value="2024">2024</SelectItem>
                  </SelectGroup>
                </SelectContent>
              </Select>
            </Field>
            <Field>
              <FieldLabel>Signed after</FieldLabel>
              <DatePicker value={date} onChange={setDate} />
            </Field>
            <Field>
              <FieldLabel htmlFor="ds-search">Search</FieldLabel>
              <InputGroup>
                <InputGroupAddon>
                  <Search />
                </InputGroupAddon>
                <InputGroupInput id="ds-search" placeholder="Name or BIN" />
                <InputGroupAddon align="inline-end">
                  <Kbd>/</Kbd>
                </InputGroupAddon>
              </InputGroup>
            </Field>
            <FieldSet>
              <FieldLegend variant="label">Risk levels</FieldLegend>
              <Field orientation="horizontal">
                <Checkbox id="ds-high" defaultChecked />
                <FieldLabel htmlFor="ds-high">High</FieldLabel>
              </Field>
              <Field orientation="horizontal">
                <Checkbox id="ds-medium" />
                <FieldLabel htmlFor="ds-medium">Medium</FieldLabel>
              </Field>
            </FieldSet>
            <Field orientation="horizontal">
              <FieldContent>
                <FieldLabel htmlFor="ds-notify">
                  Notify when an export is ready
                </FieldLabel>
                <FieldDescription>Sent to your account email.</FieldDescription>
              </FieldContent>
              <Switch id="ds-notify" defaultChecked />
            </Field>
            <Field orientation="horizontal">
              <Switch id="ds-small" size="sm" />
              <Label htmlFor="ds-small">Compact rows</Label>
            </Field>
          </FieldGroup>
        </Block>
      </div>

      <Block
        name="States"
        when="Fields darken their line on focus and turn red when invalid."
      >
        <StateMatrix
          rows={["input"] as const}
          states={["default", "hover", "focus", "disabled", "invalid"]}
          render={(_, state) => (
            <Input
              placeholder="you@agency.gov.kz"
              aria-label={`Email, ${state}`}
              aria-invalid={state === "invalid" || undefined}
              {...previewState(state)}
            />
          )}
        />
      </Block>
    </Section>
  );
}

export function Navigation() {
  return (
    <Section
      id="navigation"
      title="Navigation."
      lede="Pill tabs switch views of one object. Line tabs split a page into sections."
    >
      <div className="grid gap-12 lg:grid-cols-2">
        <Block name="Tabs" when="Default for a small set of views.">
          <Tabs defaultValue="overview">
            <TabsList>
              <TabsTrigger value="overview">Overview</TabsTrigger>
              <TabsTrigger value="regions">Regions</TabsTrigger>
              <TabsTrigger value="methods">Methods</TabsTrigger>
            </TabsList>
            <TabsContent value="overview">
              Signals per indicator for the selected year.
            </TabsContent>
            <TabsContent value="regions">Signal rates by region.</TabsContent>
            <TabsContent value="methods">Signal rates by method.</TabsContent>
          </Tabs>
        </Block>
        <Block name="Tabs, line" when="For page-level sections.">
          <Tabs defaultValue="profile">
            <TabsList variant="line">
              <TabsTrigger value="profile">Profile</TabsTrigger>
              <TabsTrigger value="contracts">Contracts</TabsTrigger>
              <TabsTrigger value="signals" disabled>
                Signals
              </TabsTrigger>
            </TabsList>
            <TabsContent value="profile">
              Registration and contacts.
            </TabsContent>
            <TabsContent value="contracts">
              Contracts as a supplier.
            </TabsContent>
          </Tabs>
        </Block>
      </div>

      <Block
        name="Sidebar"
        when="Section-local navigation when a section has many pages."
      >
        <div className="overflow-hidden rounded-lg border">
          <SidebarProvider className="min-h-0">
            <Sidebar collapsible="none">
              <SidebarContent>
                <SidebarGroup>
                  <SidebarGroupLabel>Price</SidebarGroupLabel>
                  <SidebarGroupContent>
                    <SidebarMenu>
                      <SidebarMenuItem>
                        <SidebarMenuButton isActive>
                          <LayoutDashboard />
                          Anomalous prices
                        </SidebarMenuButton>
                      </SidebarMenuItem>
                      <SidebarMenuItem>
                        <SidebarMenuButton>
                          <FileSearch />
                          Dumping
                        </SidebarMenuButton>
                      </SidebarMenuItem>
                    </SidebarMenu>
                  </SidebarGroupContent>
                </SidebarGroup>
              </SidebarContent>
            </Sidebar>
            <div className="flex-1 p-6 text-sm text-muted-foreground">
              Page content
            </div>
          </SidebarProvider>
        </div>
      </Block>
    </Section>
  );
}

const CONTRACTS = [
  ["4821-KZ", "Road maintenance, Akmola region", "1 240 000 000 ₸", "High"],
  ["1175-KZ", "Office furniture", "18 400 000 ₸", "Medium"],
  [
    "0932-KZ",
    "Design and survey work for the reconstruction of the water supply network",
    "96 000 000 ₸",
    "Low",
  ],
] as const;

export function DataDisplay() {
  return (
    <Section
      id="data"
      title="Data display."
      lede="Panels hold one subject each. Product UI inside a panel is a white fragment with a hairline ring."
    >
      <div className="grid gap-6 lg:grid-cols-2">
        <Block name="Card" when="A beige 12px panel: no border, no shadow.">
          <Card>
            <CardHeader>
              <CardTitle>Review queue</CardTitle>
              <CardDescription>
                Contracts waiting for a reviewer, by risk level.
              </CardDescription>
              <CardAction>
                <Button variant="outline" size="sm">
                  Open
                  <ArrowRight data-icon="inline-end" />
                </Button>
              </CardAction>
            </CardHeader>
            <CardContent>
              <Card size="sm">
                <CardHeader>
                  <CardTitle>Nested card</CardTitle>
                  <CardDescription>
                    Inside a panel a card becomes a white ringed fragment.
                  </CardDescription>
                </CardHeader>
              </Card>
            </CardContent>
            <CardFooter>
              <span className="text-xs text-muted-foreground">
                Scores calculated on 10 October 2026
              </span>
            </CardFooter>
          </Card>
        </Block>

        <Block
          name="Card, loading"
          when="Skeletons keep the layout while data loads."
        >
          <Card>
            <CardHeader>
              <Skeleton className="h-5 w-40" />
              <Skeleton className="h-4 w-64" />
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
              <Skeleton className="h-12 w-full" />
              <Skeleton className="h-12 w-full" />
            </CardContent>
          </Card>
        </Block>
      </div>

      <Block
        name="Table"
        when="Dense rows with quiet headers. Long cells wrap; numbers align right."
      >
        <div className="overflow-hidden rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Contract</TableHead>
                <TableHead>Subject</TableHead>
                <TableHead className="text-right">Sum</TableHead>
                <TableHead>Risk</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {CONTRACTS.map(([number, subject, sum, risk]) => (
                <TableRow key={number}>
                  <TableCell className="font-mono">{number}</TableCell>
                  <TableCell className="max-w-xs">{subject}</TableCell>
                  <TableCell className="table-cell-nowrap text-right tabular-nums">
                    {sum}
                  </TableCell>
                  <TableCell>
                    <Badge variant="secondary">{risk}</Badge>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      </Block>

      <div className="grid gap-12 lg:grid-cols-2">
        <Block
          name="Item and Avatar"
          when="A row with media, two lines of text and an action."
        >
          <ItemGroup>
            <Item variant="outline">
              <ItemMedia>
                <Avatar>
                  <AvatarImage src="/missing-avatar.png" alt="" />
                  <AvatarFallback>AS</AvatarFallback>
                </Avatar>
              </ItemMedia>
              <ItemContent>
                <ItemTitle>Aigerim Sadykova</ItemTitle>
                <ItemDescription>
                  Analyst · Astana, Akmola region
                </ItemDescription>
              </ItemContent>
              <ItemActions>
                <Button variant="secondary" size="sm">
                  Edit
                </Button>
              </ItemActions>
            </Item>
            <Item variant="muted" size="sm">
              <ItemContent>
                <ItemTitle>Reviewers on this contract</ItemTitle>
              </ItemContent>
              <ItemActions>
                <AvatarGroup>
                  <Avatar size="sm">
                    <AvatarFallback>AS</AvatarFallback>
                  </Avatar>
                  <Avatar size="sm">
                    <AvatarFallback>RV</AvatarFallback>
                  </Avatar>
                  <AvatarGroupCount>+3</AvatarGroupCount>
                </AvatarGroup>
              </ItemActions>
            </Item>
          </ItemGroup>
        </Block>

        <Block name="Accordion and Separator" when="Rows divided by hairlines.">
          <Accordion type="single" collapsible defaultValue="score">
            <AccordionItem value="score">
              <AccordionTrigger>How is a score calculated?</AccordionTrigger>
              <AccordionContent>
                Each factor contributes points; the breakdown lists every factor
                with its evidence.
              </AccordionContent>
            </AccordionItem>
            <AccordionItem value="legal">
              <AccordionTrigger>Is a high score a violation?</AccordionTrigger>
              <AccordionContent>
                No. A risk signal is a reason to look closer, not a legal
                finding.
              </AccordionContent>
            </AccordionItem>
          </Accordion>
          <div className="flex items-center gap-3 text-sm">
            Customer
            <Separator orientation="vertical" className="h-4" />
            Supplier
            <Separator orientation="vertical" className="h-4" />
            Region
          </div>
        </Block>
      </div>
    </Section>
  );
}

export function Feedback() {
  return (
    <Section
      id="feedback"
      title="Feedback."
      lede="Say what happened and what to do next. Errors are the only place red appears outside data."
    >
      <div className="grid gap-12 lg:grid-cols-2">
        <Block name="Alert" when="A message that stays on the page.">
          <Alert>
            <Info />
            <AlertTitle>Figures for 2026 are partial</AlertTitle>
            <AlertDescription>
              The year is still open, so counts will keep growing.
            </AlertDescription>
          </Alert>
          <Alert variant="destructive">
            <TriangleAlert />
            <AlertTitle>The queue could not be loaded</AlertTitle>
            <AlertDescription>Check the connection and retry.</AlertDescription>
          </Alert>
        </Block>

        <Block
          name="Toast, Progress, Spinner"
          when="Short-lived status for background work."
        >
          <Example>
            <Button
              variant="secondary"
              onClick={() =>
                toast.success("Export is ready", {
                  description: "Suspicious contracts, 2026",
                })
              }
            >
              Show a toast
            </Button>
            <Button
              variant="secondary"
              onClick={() => toast.error("Export failed")}
            >
              Show an error toast
            </Button>
            <Spinner />
          </Example>
          <Progress value={62} aria-label="Export progress" />
        </Block>
      </div>

      <Block name="Empty" when="No rows yet, or no rows for these filters.">
        <Empty>
          <EmptyHeader>
            <EmptyMedia variant="icon">
              <Inbox />
            </EmptyMedia>
            <EmptyTitle>No contracts match these filters</EmptyTitle>
            <EmptyDescription>
              Widen the date range or clear a filter.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      </Block>
    </Section>
  );
}

export function Overlays() {
  const [command, setCommand] = useState("none");
  return (
    <Section
      id="overlays"
      title="Overlays."
      lede="Floating layers are white and carry the system's one drop shadow."
    >
      <Block name="Triggers" when="Each button opens the overlay it names.">
        <Example>
          <Dialog>
            <DialogTrigger asChild>
              <Button variant="secondary">Dialog</Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Export contracts</DialogTitle>
                <DialogDescription>
                  The file is prepared in the background.
                </DialogDescription>
              </DialogHeader>
              <DialogFooter>
                <Button>Start export</Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>

          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button variant="secondary">AlertDialog</Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Delete this export?</AlertDialogTitle>
                <AlertDialogDescription>
                  The file is removed for every user.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Keep</AlertDialogCancel>
                <AlertDialogAction>Delete</AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>

          <Sheet>
            <SheetTrigger asChild>
              <Button variant="secondary">Sheet</Button>
            </SheetTrigger>
            <SheetContent>
              <SheetHeader>
                <SheetTitle>Contract 4821-KZ</SheetTitle>
                <SheetDescription>
                  Score composition and evidence.
                </SheetDescription>
              </SheetHeader>
            </SheetContent>
          </Sheet>

          <Popover>
            <PopoverTrigger asChild>
              <Button variant="secondary">Popover</Button>
            </PopoverTrigger>
            <PopoverContent>
              <PopoverHeader>
                <PopoverTitle>Price deviation</PopoverTitle>
                <PopoverDescription>
                  Unit price against the median for the same item.
                </PopoverDescription>
              </PopoverHeader>
            </PopoverContent>
          </Popover>

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="secondary">DropdownMenu</Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="start">
              <DropdownMenuLabel>Contract</DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuItem>
                  Open
                  <DropdownMenuShortcut>↵</DropdownMenuShortcut>
                </DropdownMenuItem>
                <DropdownMenuItem>Copy number</DropdownMenuItem>
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>

          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="secondary">Tooltip</Button>
            </TooltipTrigger>
            <TooltipContent>Scores update nightly</TooltipContent>
          </Tooltip>
        </Example>
      </Block>

      <Block name="Command" when="Search across sections and actions.">
        <Command
          value={command}
          onValueChange={setCommand}
          className="max-w-md rounded-lg border"
        >
          <CommandInput placeholder="Search sections" />
          <CommandList>
            <CommandEmpty>Nothing found.</CommandEmpty>
            <CommandGroup heading="Sections">
              <CommandItem>
                <LayoutDashboard />
                Overview
                <CommandShortcut>G O</CommandShortcut>
              </CommandItem>
              <CommandItem>
                <Building2 />
                Organizations
              </CommandItem>
            </CommandGroup>
          </CommandList>
        </Command>
      </Block>
    </Section>
  );
}
