using System.Text.RegularExpressions;
using System.Xml.Linq;

namespace ChatQuay.Tests.Localization;

public sealed class LocalizationTests
{
    private static readonly string[] SupportedCultures = ["en-US", "zh-CN"];

    [Fact]
    public void ResourceKeysAreIdenticalAcrossLanguages()
    {
        var english = Load("en-US");
        var chinese = Load("zh-CN");

        var missingInChinese = english.Keys.Except(chinese.Keys, StringComparer.Ordinal).Order().ToList();
        var missingInEnglish = chinese.Keys.Except(english.Keys, StringComparer.Ordinal).Order().ToList();

        Assert.True(
            missingInChinese.Count == 0 && missingInEnglish.Count == 0,
            $"Missing in zh-CN: [{string.Join(", ", missingInChinese)}]; missing in en-US: [{string.Join(", ", missingInEnglish)}]");
    }

    [Fact]
    public void AllResourceValuesAreNonEmpty()
    {
        foreach (var culture in SupportedCultures)
        {
            var resources = Load(culture);
            var empty = resources.Where(pair => string.IsNullOrWhiteSpace(pair.Value)).Select(pair => pair.Key).ToList();

            Assert.True(empty.Count == 0, $"Empty values in {culture}: [{string.Join(", ", empty)}]");
        }
    }

    [Fact]
    public void ResourceFilesContainNoDuplicateKeys()
    {
        foreach (var culture in SupportedCultures)
        {
            // Load throws on duplicates; this test makes the intent explicit.
            var resources = Load(culture);
            Assert.NotEmpty(resources);
        }
    }

    [Fact]
    public void LocalizerKeysUsedInCodeExist()
    {
        var resources = Load("en-US");
        var sourceRoot = Path.Combine(AppContext.BaseDirectory, "AppSource");
        Assert.True(Directory.Exists(sourceRoot), $"App sources were not copied to {sourceRoot}.");

        var keyPattern = new Regex(
            "\\.(?:Get|Format|GetString)\\(\"(?<key>[A-Za-z0-9_.]+)\"",
            RegexOptions.Compiled);

        var missing = new SortedSet<string>(StringComparer.Ordinal);

        foreach (var file in Directory.GetFiles(sourceRoot, "*.cs", SearchOption.AllDirectories))
        {
            var text = File.ReadAllText(file);
            foreach (Match match in keyPattern.Matches(text))
            {
                var key = match.Groups["key"].Value;
                if (!resources.ContainsKey(key))
                {
                    missing.Add($"{Path.GetFileName(file)}: {key}");
                }
            }
        }

        Assert.True(missing.Count == 0, $"Localizer keys without resources: {string.Join(", ", missing)}");
    }

    [Fact]
    public void EveryXamlUidHasMatchingResources()
    {
        var resources = Load("en-US");
        var xamlRoot = Path.Combine(AppContext.BaseDirectory, "Xaml");
        Assert.True(Directory.Exists(xamlRoot), $"XAML files were not copied to {xamlRoot}.");

        var files = Directory.GetFiles(xamlRoot, "*.xaml", SearchOption.AllDirectories);
        Assert.NotEmpty(files);

        var uidPattern = new Regex("x:Uid=\"(?<uid>[^\"]+)\"", RegexOptions.Compiled);
        var missing = new List<string>();

        foreach (var file in files)
        {
            var text = File.ReadAllText(file);
            foreach (Match match in uidPattern.Matches(text))
            {
                var uid = match.Groups["uid"].Value;
                if (!resources.Keys.Any(key => key.StartsWith(uid + ".", StringComparison.Ordinal)))
                {
                    missing.Add($"{Path.GetFileName(file)}: {uid}");
                }
            }
        }

        Assert.True(missing.Count == 0, $"x:Uid values without resources: {string.Join(", ", missing)}");
    }

    private static Dictionary<string, string> Load(string culture)
    {
        var path = Path.Combine(AppContext.BaseDirectory, "Localization", culture, "Resources.resw");
        Assert.True(File.Exists(path), $"Resource file not found: {path}");

        var document = XDocument.Load(path);
        var resources = new Dictionary<string, string>(StringComparer.Ordinal);

        foreach (var data in document.Root!.Elements("data"))
        {
            var name = (string?)data.Attribute("name")
                ?? throw new InvalidOperationException($"A resource in {culture} has no name.");
            var value = data.Element("value")?.Value ?? string.Empty;

            if (!resources.TryAdd(name, value))
            {
                throw new InvalidOperationException($"Duplicate resource key '{name}' in {culture}.");
            }
        }

        return resources;
    }
}
