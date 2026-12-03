using ChatQuay.Core.Conversations;
using ChatQuay.Core.Providers;

namespace ChatQuay.App.Services;

public static class LocalizationExtensions
{
    public static string GetAssistantValidationMessage(this ILocalizer localizer, AssistantValidationError? error) =>
        localizer.Get(error switch
        {
            AssistantValidationError.NameRequired => "AssistantValidationNameRequired",
            AssistantValidationError.TemperatureOutOfRange => "AssistantValidationTemperature",
            AssistantValidationError.TopPOutOfRange => "AssistantValidationTopP",
            AssistantValidationError.MaxOutputTokensOutOfRange => "AssistantValidationMaxTokens",
            AssistantValidationError.ContextTokenLimitOutOfRange => "AssistantValidationContextTokens",
            _ => "ErrorUnexpected",
        });

    public static string GetProviderValidationMessage(this ILocalizer localizer, ProviderValidationError? error) =>
        localizer.Get(error switch
        {
            ProviderValidationError.NameRequired => "ProviderValidationNameRequired",
            ProviderValidationError.EndpointEmpty => "ProviderValidationEndpointEmpty",
            ProviderValidationError.EndpointInvalid => "ProviderValidationEndpointInvalid",
            ProviderValidationError.EndpointScheme => "ProviderValidationEndpointScheme",
            ProviderValidationError.EndpointInsecureHost => "ProviderValidationEndpointInsecure",
            ProviderValidationError.EndpointCredentialsNotAllowed => "ProviderValidationEndpointCredentials",
            ProviderValidationError.EndpointQueryNotAllowed => "ProviderValidationEndpointQuery",
            ProviderValidationError.DefaultModelRequired => "ProviderValidationDefaultModelRequired",
            _ => "ErrorUnexpected",
        });
}
