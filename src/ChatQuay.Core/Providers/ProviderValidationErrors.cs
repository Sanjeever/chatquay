using ChatQuay.Core.Validation;

namespace ChatQuay.Core.Providers;

public static class ProviderValidationErrors
{
    public static ProviderValidationError FromEndpoint(EndpointValidationError error) => error switch
    {
        EndpointValidationError.Empty => ProviderValidationError.EndpointEmpty,
        EndpointValidationError.InvalidUri => ProviderValidationError.EndpointInvalid,
        EndpointValidationError.UnsupportedScheme => ProviderValidationError.EndpointScheme,
        EndpointValidationError.InsecureRemoteHost => ProviderValidationError.EndpointInsecureHost,
        EndpointValidationError.CredentialsNotAllowed => ProviderValidationError.EndpointCredentialsNotAllowed,
        EndpointValidationError.QueryOrFragmentNotAllowed => ProviderValidationError.EndpointQueryNotAllowed,
        _ => ProviderValidationError.EndpointInvalid,
    };
}
