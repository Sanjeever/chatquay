using System;
using Microsoft.EntityFrameworkCore.Migrations;

#nullable disable

namespace ChatQuay.Infrastructure.Persistence.Migrations
{
    /// <inheritdoc />
    public partial class AddAssistantAndConversationConfig : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.AddColumn<Guid>(
                name: "assistant_id",
                table: "conversations",
                type: "TEXT",
                nullable: true);

            migrationBuilder.AddColumn<bool>(
                name: "is_configured",
                table: "conversations",
                type: "INTEGER",
                nullable: false,
                defaultValue: false);

            migrationBuilder.AddColumn<int>(
                name: "max_output_tokens",
                table: "conversations",
                type: "INTEGER",
                nullable: true);

            migrationBuilder.AddColumn<string>(
                name: "model_id",
                table: "conversations",
                type: "TEXT",
                maxLength: 200,
                nullable: true);

            migrationBuilder.AddColumn<string>(
                name: "provider_id",
                table: "conversations",
                type: "TEXT",
                maxLength: 64,
                nullable: true);

            migrationBuilder.AddColumn<string>(
                name: "system_prompt",
                table: "conversations",
                type: "TEXT",
                nullable: true);

            migrationBuilder.AddColumn<double>(
                name: "temperature",
                table: "conversations",
                type: "REAL",
                nullable: true);

            migrationBuilder.AddColumn<double>(
                name: "top_p",
                table: "conversations",
                type: "REAL",
                nullable: true);

            migrationBuilder.CreateTable(
                name: "assistants",
                columns: table => new
                {
                    id = table.Column<Guid>(type: "TEXT", nullable: false),
                    name = table.Column<string>(type: "TEXT", maxLength: 200, nullable: false),
                    system_prompt = table.Column<string>(type: "TEXT", nullable: false),
                    provider_id = table.Column<string>(type: "TEXT", maxLength: 64, nullable: true),
                    model = table.Column<string>(type: "TEXT", maxLength: 200, nullable: true),
                    temperature = table.Column<double>(type: "REAL", nullable: true),
                    top_p = table.Column<double>(type: "REAL", nullable: true),
                    max_output_tokens = table.Column<int>(type: "INTEGER", nullable: true),
                    created_at = table.Column<long>(type: "INTEGER", nullable: false),
                    updated_at = table.Column<long>(type: "INTEGER", nullable: false)
                },
                constraints: table =>
                {
                    table.PrimaryKey("PK_assistants", x => x.id);
                });

            migrationBuilder.CreateIndex(
                name: "IX_assistants_updated_at",
                table: "assistants",
                column: "updated_at");
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.DropTable(
                name: "assistants");

            migrationBuilder.DropColumn(
                name: "assistant_id",
                table: "conversations");

            migrationBuilder.DropColumn(
                name: "is_configured",
                table: "conversations");

            migrationBuilder.DropColumn(
                name: "max_output_tokens",
                table: "conversations");

            migrationBuilder.DropColumn(
                name: "model_id",
                table: "conversations");

            migrationBuilder.DropColumn(
                name: "provider_id",
                table: "conversations");

            migrationBuilder.DropColumn(
                name: "system_prompt",
                table: "conversations");

            migrationBuilder.DropColumn(
                name: "temperature",
                table: "conversations");

            migrationBuilder.DropColumn(
                name: "top_p",
                table: "conversations");
        }
    }
}
