using ChatQuay.Core.Validation;

namespace ChatQuay.Tests.Infrastructure;

public sealed class EndpointValidatorTests
{
    [Theory]
    [InlineData("https://api.openai.com/v1", "https://api.openai.com/v1")]
    [InlineData("https://api.openai.com/v1/", "https://api.openai.com/v1")]
    [InlineData("http://localhost:11434/v1", "http://localhost:11434/v1")]
    [InlineData("http://127.0.0.1:8080", "http://127.0.0.1:8080")]
    [InlineData("http://[::1]:8080/v1", "http://[::1]:8080/v1")]
    public void AcceptsValidEndpointsAndNormalizesTrailingSlash(string input, string expected)
    {
        var valid = EndpointValidator.TryValidate(input, out var normalized, out var error);

        Assert.True(valid);
        Assert.Equal(EndpointValidationError.None, error);
        Assert.Equal(expected, normalized);
    }

    [Theory]
    [InlineData("", EndpointValidationError.Empty)]
    [InlineData("   ", EndpointValidationError.Empty)]
    [InlineData("not a url", EndpointValidationError.InvalidUri)]
    [InlineData("ftp://example.com/v1", EndpointValidationError.UnsupportedScheme)]
    [InlineData("http://example.com/v1", EndpointValidationError.InsecureRemoteHost)]
    [InlineData("https://user:pass@example.com/v1", EndpointValidationError.CredentialsNotAllowed)]
    [InlineData("https://example.com/v1?key=1", EndpointValidationError.QueryOrFragmentNotAllowed)]
    [InlineData("https://example.com/v1#fragment", EndpointValidationError.QueryOrFragmentNotAllowed)]
    public void RejectsInvalidEndpoints(string input, EndpointValidationError expected)
    {
        var valid = EndpointValidator.TryValidate(input, out var normalized, out var error);

        Assert.False(valid);
        Assert.Equal(expected, error);
        Assert.Empty(normalized);
    }
}
