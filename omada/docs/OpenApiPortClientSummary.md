# OpenApiPortClientSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientCount** | Pointer to **int32** | Full online client count of the physical port or entire LAG. | [optional] 
**Clients** | Pointer to [**[]OpenApiPortClientBrief**](OpenApiPortClientBrief.md) | At most 15 clients, ordered by combined real-time rate descending, then MAC ascending. | [optional] 
**ConnectDeviceMac** | Pointer to **string** | Device or stack-member MAC. Null for a stack-wide LAG. | [optional] 
**LagId** | Pointer to **int32** | Positive LAG ID in the queried device or stack. Null for a physical port. | [optional] 
**Port** | Pointer to **int32** | Physical port ID. Null for a LAG summary. | [optional] 
**StandardPort** | Pointer to **string** | Cached standard port, also allowed in device queries. Null for a LAG. | [optional] 
**Unit** | Pointer to **int32** | Stack member unit for a physical port. Null for a LAG or device query. | [optional] 

## Methods

### NewOpenApiPortClientSummary

`func NewOpenApiPortClientSummary() *OpenApiPortClientSummary`

NewOpenApiPortClientSummary instantiates a new OpenApiPortClientSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenApiPortClientSummaryWithDefaults

`func NewOpenApiPortClientSummaryWithDefaults() *OpenApiPortClientSummary`

NewOpenApiPortClientSummaryWithDefaults instantiates a new OpenApiPortClientSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientCount

`func (o *OpenApiPortClientSummary) GetClientCount() int32`

GetClientCount returns the ClientCount field if non-nil, zero value otherwise.

### GetClientCountOk

`func (o *OpenApiPortClientSummary) GetClientCountOk() (*int32, bool)`

GetClientCountOk returns a tuple with the ClientCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCount

`func (o *OpenApiPortClientSummary) SetClientCount(v int32)`

SetClientCount sets ClientCount field to given value.

### HasClientCount

`func (o *OpenApiPortClientSummary) HasClientCount() bool`

HasClientCount returns a boolean if a field has been set.

### GetClients

`func (o *OpenApiPortClientSummary) GetClients() []OpenApiPortClientBrief`

GetClients returns the Clients field if non-nil, zero value otherwise.

### GetClientsOk

`func (o *OpenApiPortClientSummary) GetClientsOk() (*[]OpenApiPortClientBrief, bool)`

GetClientsOk returns a tuple with the Clients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClients

`func (o *OpenApiPortClientSummary) SetClients(v []OpenApiPortClientBrief)`

SetClients sets Clients field to given value.

### HasClients

`func (o *OpenApiPortClientSummary) HasClients() bool`

HasClients returns a boolean if a field has been set.

### GetConnectDeviceMac

`func (o *OpenApiPortClientSummary) GetConnectDeviceMac() string`

GetConnectDeviceMac returns the ConnectDeviceMac field if non-nil, zero value otherwise.

### GetConnectDeviceMacOk

`func (o *OpenApiPortClientSummary) GetConnectDeviceMacOk() (*string, bool)`

GetConnectDeviceMacOk returns a tuple with the ConnectDeviceMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectDeviceMac

`func (o *OpenApiPortClientSummary) SetConnectDeviceMac(v string)`

SetConnectDeviceMac sets ConnectDeviceMac field to given value.

### HasConnectDeviceMac

`func (o *OpenApiPortClientSummary) HasConnectDeviceMac() bool`

HasConnectDeviceMac returns a boolean if a field has been set.

### GetLagId

`func (o *OpenApiPortClientSummary) GetLagId() int32`

GetLagId returns the LagId field if non-nil, zero value otherwise.

### GetLagIdOk

`func (o *OpenApiPortClientSummary) GetLagIdOk() (*int32, bool)`

GetLagIdOk returns a tuple with the LagId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagId

`func (o *OpenApiPortClientSummary) SetLagId(v int32)`

SetLagId sets LagId field to given value.

### HasLagId

`func (o *OpenApiPortClientSummary) HasLagId() bool`

HasLagId returns a boolean if a field has been set.

### GetPort

`func (o *OpenApiPortClientSummary) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *OpenApiPortClientSummary) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *OpenApiPortClientSummary) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *OpenApiPortClientSummary) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetStandardPort

`func (o *OpenApiPortClientSummary) GetStandardPort() string`

GetStandardPort returns the StandardPort field if non-nil, zero value otherwise.

### GetStandardPortOk

`func (o *OpenApiPortClientSummary) GetStandardPortOk() (*string, bool)`

GetStandardPortOk returns a tuple with the StandardPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStandardPort

`func (o *OpenApiPortClientSummary) SetStandardPort(v string)`

SetStandardPort sets StandardPort field to given value.

### HasStandardPort

`func (o *OpenApiPortClientSummary) HasStandardPort() bool`

HasStandardPort returns a boolean if a field has been set.

### GetUnit

`func (o *OpenApiPortClientSummary) GetUnit() int32`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *OpenApiPortClientSummary) GetUnitOk() (*int32, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *OpenApiPortClientSummary) SetUnit(v int32)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *OpenApiPortClientSummary) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


