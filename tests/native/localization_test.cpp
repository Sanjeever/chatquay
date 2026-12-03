#include <QProcess>
#include <QTemporaryDir>
#include <QXmlStreamReader>
#include <QtTest>

class LocalizationTest : public QObject {
    Q_OBJECT
private slots:
    void translatedSources() {
        QTemporaryDir temp;
        const auto catalog = temp.filePath("zh_CN.ts");
        QVERIFY(QFile::copy(QStringLiteral(CQ_UI_SOURCE) + "/i18n/zh_CN.ts", catalog));
        QProcess update;
        update.start(QStringLiteral(CQ_LUPDATE),
                     {QStringLiteral(CQ_UI_SOURCE), "-locations", "none", "-no-obsolete", "-ts", catalog});
        QVERIFY(update.waitForFinished());
        QCOMPARE(update.exitCode(), 0);
        QFile file(catalog);
        QVERIFY(file.open(QIODevice::ReadOnly));
        QXmlStreamReader xml(&file);
        QString source;
        int translated = 0;
        while (!xml.atEnd()) {
            xml.readNext();
            if (!xml.isStartElement())
                continue;
            if (xml.name() == u"source")
                source = xml.readElementText();
            if (xml.name() == u"translation") {
                QVERIFY2(!xml.attributes().hasAttribute("type"), qPrintable(source));
                const auto text = xml.readElementText();
                QVERIFY2(!text.trimmed().isEmpty(), qPrintable(source));
                QCOMPARE(text.count("%1"), source.count("%1"));
                ++translated;
            }
        }
        QVERIFY(!xml.hasError());
        QVERIFY(translated > 0);
    }
};
QTEST_GUILESS_MAIN(LocalizationTest)
#include "localization_test.moc"
