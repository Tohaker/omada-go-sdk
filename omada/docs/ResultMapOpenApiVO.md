# ResultMapOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DomainToCarrierNameMap** | Pointer to [**map[string]WifiCallingResultOpenApiVO**](WifiCallingResultOpenApiVO.md) | The map key is the domain, and the map value is the Wi-Fi calling result of that domain. | [optional] 
**Id** | Pointer to **string** | Wifi calling profile id. | [optional] 

## Methods

### NewResultMapOpenApiVO

`func NewResultMapOpenApiVO() *ResultMapOpenApiVO`

NewResultMapOpenApiVO instantiates a new ResultMapOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResultMapOpenApiVOWithDefaults

`func NewResultMapOpenApiVOWithDefaults() *ResultMapOpenApiVO`

NewResultMapOpenApiVOWithDefaults instantiates a new ResultMapOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDomainToCarrierNameMap

`func (o *ResultMapOpenApiVO) GetDomainToCarrierNameMap() map[string]WifiCallingResultOpenApiVO`

GetDomainToCarrierNameMap returns the DomainToCarrierNameMap field if non-nil, zero value otherwise.

### GetDomainToCarrierNameMapOk

`func (o *ResultMapOpenApiVO) GetDomainToCarrierNameMapOk() (*map[string]WifiCallingResultOpenApiVO, bool)`

GetDomainToCarrierNameMapOk returns a tuple with the DomainToCarrierNameMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomainToCarrierNameMap

`func (o *ResultMapOpenApiVO) SetDomainToCarrierNameMap(v map[string]WifiCallingResultOpenApiVO)`

SetDomainToCarrierNameMap sets DomainToCarrierNameMap field to given value.

### HasDomainToCarrierNameMap

`func (o *ResultMapOpenApiVO) HasDomainToCarrierNameMap() bool`

HasDomainToCarrierNameMap returns a boolean if a field has been set.

### GetId

`func (o *ResultMapOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResultMapOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResultMapOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ResultMapOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


