require "json"
require "spec_helper"

RSpec.describe "--paginate" do
  let(:project_id) { "p1" }
  let(:keys_path) { "/projects/#{project_id}/keys" }
  let(:config) { <<~YAML }
    phrase:
      host: #{ENV.fetch("BASE_URL")}
      access_token: "test-token"
  YAML

  before do
    mock_reset!
  end

  def keys(*names)
    names.map { |name| { id: "id-#{name}", name: name } }
  end

  def link_next(page)
    { "link" => "<#{ENV.fetch("BASE_URL")}/v2#{keys_path}?page=#{page}&per_page=100>; rel=next" }
  end

  def pagination(current_page, next_page)
    { "pagination" => JSON.dump(current_page: current_page, next_page: next_page, current_per_page: 100) }
  end

  def parsed_stdout(result)
    JSON.parse(result[:stdout])
  end

  def queries
    mock_requests.map { |r| URI.decode_www_form(r["query"]).to_h }
  end

  it "fetches a single page without the flag" do
    mock_set!("GET", keys_path, status: 200, body: keys("a", "b"), headers: link_next(2))

    r = run_cli("keys", "list", "--project_id", project_id, config:)

    expect(r[:exit_code]).to eq(0)
    expect(parsed_stdout(r).map { |k| k["name"] }).to eq(%w[a b])
    expect(queries).to eq([{}])
  end

  it "follows the Link header and prints all items as one array" do
    mock_enqueue!("GET", keys_path, status: 200, body: keys("a", "b"), headers: link_next(2))
    mock_enqueue!("GET", keys_path, status: 200, body: keys("c", "d"), headers: link_next(3))
    mock_enqueue!("GET", keys_path, status: 200, body: keys("e"))

    r = run_cli("keys", "list", "--project_id", project_id, "--paginate", config:)

    expect(r[:exit_code]).to eq(0)
    expect(parsed_stdout(r).map { |k| k["name"] }).to eq(%w[a b c d e])
    expect(queries).to eq([
      { "page" => "1", "per_page" => "100" },
      { "page" => "2", "per_page" => "100" },
      { "page" => "3", "per_page" => "100" }
    ])
  end

  it "follows the Pagination header when there is no Link header (POST search)" do
    search_path = "#{keys_path}/search"
    mock_enqueue!("POST", search_path, status: 200, body: keys("a"), headers: pagination(1, 2))
    mock_enqueue!("POST", search_path, status: 200, body: keys("b"), headers: pagination(2, 0))

    r = run_cli("keys", "search", "--project_id", project_id, "--paginate", "--data", '{"q":"name:a*"}', config:)

    expect(r[:exit_code]).to eq(0)
    expect(parsed_stdout(r).map { |k| k["name"] }).to eq(%w[a b])
    expect(queries).to eq([
      { "page" => "1", "per_page" => "100" },
      { "page" => "2", "per_page" => "100" }
    ])
    expect(mock_requests.map { |req| JSON.parse(req["body"])["q"] }).to eq(["name:a*", "name:a*"])
  end

  it "respects --page and --per_page" do
    mock_enqueue!("GET", keys_path, status: 200, body: keys("c"), headers: link_next(3))
    mock_enqueue!("GET", keys_path, status: 200, body: keys("d"))

    r = run_cli("keys", "list", "--project_id", project_id, "--paginate", "--page", "2", "--per_page", "1", config:)

    expect(r[:exit_code]).to eq(0)
    expect(parsed_stdout(r).map { |k| k["name"] }).to eq(%w[c d])
    expect(queries).to eq([
      { "page" => "2", "per_page" => "1" },
      { "page" => "3", "per_page" => "1" }
    ])
  end

  it "stops when the next page does not advance" do
    mock_enqueue!("GET", keys_path, status: 200, body: keys("a"), headers: link_next(1))
    # Fail any further request instead of looping forever if the guard breaks
    mock_set!("GET", keys_path, status: 500, body: { message: "requested the same page again" })

    r = run_cli("keys", "list", "--project_id", project_id, "--paginate", config:)

    expect(r[:exit_code]).to eq(0)
    expect(parsed_stdout(r).map { |k| k["name"] }).to eq(%w[a])
    expect(mock_requests.length).to eq(1)
  end

  it "prints an empty array when there are no items" do
    mock_set!("GET", keys_path, status: 200, body: [])

    r = run_cli("keys", "list", "--project_id", project_id, "--paginate", config:)

    expect(r[:exit_code]).to eq(0)
    expect(parsed_stdout(r)).to eq([])
  end

  it "exits with an error and prints no items when a page fails" do
    mock_enqueue!("GET", keys_path, status: 200, body: keys("a"), headers: link_next(2))
    mock_enqueue!("GET", keys_path, status: 500, body: { message: "boom" })

    r = run_cli("keys", "list", "--project_id", project_id, "--paginate", config:)

    expect(r[:exit_code]).to eq(1)
    expect(r[:stdout]).to include("boom")
    expect(r[:stdout]).not_to include("id-a")
  end
end
