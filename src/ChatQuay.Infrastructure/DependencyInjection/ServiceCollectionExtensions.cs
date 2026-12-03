using System.Net.Http;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Core.Tools;
using ChatQuay.Infrastructure.Logging;
using ChatQuay.Infrastructure.Markdown;
using ChatQuay.Infrastructure.Persistence;
using ChatQuay.Infrastructure.Persistence.Repositories;
using ChatQuay.Infrastructure.Providers;
using ChatQuay.Infrastructure.Providers.Anthropic;
using ChatQuay.Infrastructure.Providers.OpenAiCompatible;
using ChatQuay.Infrastructure.Security;
using ChatQuay.Infrastructure.Storage;
using ChatQuay.Infrastructure.Tools;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.DependencyInjection;

public static class ServiceCollectionExtensions
{
    public static IServiceCollection AddChatQuayInfrastructure(
        this IServiceCollection services,
        AppPaths paths)
    {
        ArgumentNullException.ThrowIfNull(services);
        ArgumentNullException.ThrowIfNull(paths);

        paths.EnsureCreated();

        services.AddSingleton(paths);
        services.AddSingleton<ISecretStore>(_ => SecretStoreFactory.Create());

        services.AddDbContextFactory<ChatQuayDbContext>(options =>
            options.UseSqlite($"Data Source={paths.DatabasePath}"));

        services.AddSingleton<IConversationRepository, ConversationRepository>();
        services.AddSingleton<IAssistantRepository, AssistantRepository>();
        services.AddSingleton<IProviderRepository, ProviderRepository>();
        services.AddSingleton<ISettingsRepository, SettingsRepository>();
        services.AddSingleton<DatabaseInitializer>();
        services.AddSingleton<IMarkdownRenderer, MarkdownRenderer>();
        services.AddSingleton<IChatTool, GetCurrentTimeTool>();
        services.AddSingleton<IChatTool, WebSearchTool>();
        services.AddSingleton<McpToolService>();

        services.AddHttpClient(OpenAiCompatibleProviderFactory.HttpClientName)
            .ConfigureHttpClient(client => client.Timeout = Timeout.InfiniteTimeSpan)
            .ConfigurePrimaryHttpMessageHandler(() => new SocketsHttpHandler
            {
                ConnectTimeout = TimeSpan.FromSeconds(30),
                PooledConnectionLifetime = TimeSpan.FromMinutes(5),
            });

        services.AddSingleton<OpenAiCompatibleProviderFactory>();
        services.AddSingleton<AnthropicProviderFactory>();
        services.AddSingleton<ModelDiscoveryService>();

        return services;
    }

    public static ILoggingBuilder AddChatQuayFileLogging(
        this ILoggingBuilder logging,
        AppPaths paths,
        LogLevel minimumLevel = LogLevel.Information)
    {
        ArgumentNullException.ThrowIfNull(logging);
        ArgumentNullException.ThrowIfNull(paths);

        logging.AddProvider(new FileLoggerProvider(paths.LogDirectory, minimumLevel));
        return logging;
    }
}
