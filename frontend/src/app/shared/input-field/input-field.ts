import { Component, computed, input, model, output, signal } from '@angular/core';
import { FormValueControl, ValidationError } from '@angular/forms/signals';

@Component({
  imports: [],
  selector: 'app-input-field',
  styleUrl: './input-field.sass',
  templateUrl: './input-field.html',
})
export class InputField implements FormValueControl<string> {
  readonly value = model('');
  readonly touched = input(false);
  readonly touch = output<void>();
  readonly disabled = input(false);
  readonly invalid = input(false);
  readonly errors = input<readonly ValidationError.WithOptionalFieldTree[]>([]);

  readonly label = input.required<string>();
  readonly fieldId = input.required<string>();
  readonly type = input<'text' | 'email' | 'password' | 'date'>('text');
  readonly placeholder = input('');
  readonly autocomplete = input<AutoFill>('off');

  protected readonly visible = signal(false);
  protected readonly showError = computed(() => this.touched() && this.invalid());
}
