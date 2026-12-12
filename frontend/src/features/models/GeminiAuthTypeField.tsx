import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useLocale } from "@/i18n/useLocale";

export type GeminiAuthType = "gemini" | "gemini_api_key";

interface GeminiAuthTypeFieldProps {
  id: string;
  value: string | null | undefined;
  onChange: (value: GeminiAuthType) => void;
  disabled?: boolean;
}

export function GeminiAuthTypeField({
  id,
  value,
  onChange,
  disabled,
}: GeminiAuthTypeFieldProps) {
  const { messages } = useLocale();
  const copy = messages.modelDetail;

  return (
    <Field className="gap-1.5">
      <FieldLabel htmlFor={id}>{copy.authType}</FieldLabel>
      <Select
        value={value ?? "gemini"}
        disabled={disabled}
        onValueChange={(next) => {
          if (next === "gemini" || next === "gemini_api_key") onChange(next);
        }}
      >
        <SelectTrigger id={id} aria-describedby={`${id}-hint`}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            <SelectItem value="gemini">{copy.authTypeGeminiBearer}</SelectItem>
            <SelectItem value="gemini_api_key">{copy.authTypeGeminiAPIKey}</SelectItem>
          </SelectGroup>
        </SelectContent>
      </Select>
      <FieldDescription id={`${id}-hint`}>{copy.authTypeGeminiHint}</FieldDescription>
    </Field>
  );
}
