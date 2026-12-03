using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Repositories;

namespace ChatQuay.Tests.Infrastructure;

public sealed class SettingsRepositoryTests
{
    [Fact]
    public async Task SavesAndLoadsSettings()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new SettingsRepository(database.Factory);

        await repository.SaveAsync(new AppSettings
        {
            Language = AppLanguage.SimplifiedChinese,
            Theme = AppTheme.Dark,
            CurrentProviderId = "p1",
            CurrentModel = "model-x",
        });

        var loaded = await repository.LoadAsync();

        Assert.Equal(AppLanguage.SimplifiedChinese, loaded.Language);
        Assert.Equal(AppTheme.Dark, loaded.Theme);
        Assert.Equal("p1", loaded.CurrentProviderId);
        Assert.Equal("model-x", loaded.CurrentModel);
    }

    [Fact]
    public async Task UpdatesExistingValues()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new SettingsRepository(database.Factory);

        await repository.SaveAsync(new AppSettings { Language = AppLanguage.English, Theme = AppTheme.Light });
        await repository.SaveAsync(new AppSettings { Language = AppLanguage.SimplifiedChinese, Theme = AppTheme.System });

        var loaded = await repository.LoadAsync();

        Assert.Equal(AppLanguage.SimplifiedChinese, loaded.Language);
        Assert.Equal(AppTheme.System, loaded.Theme);
    }

    [Fact]
    public async Task ReturnsDefaultsWhenNothingWasSaved()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new SettingsRepository(database.Factory);

        var loaded = await repository.LoadAsync();

        Assert.True(Enum.IsDefined(loaded.Language));
        Assert.Equal(AppTheme.System, loaded.Theme);
        Assert.Null(loaded.CurrentProviderId);
        Assert.Null(loaded.CurrentModel);
    }
}
