# ClientLogQueryResultDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthType** | Pointer to **int32** | Authentication type associated with the client log event. | [optional] 
**Band** | Pointer to **int32** | Wireless frequency band: 0 for 2.4 GHz, 1 for 5 GHz-1, 2 for 5 GHz-2, and 3 for 6 GHz. | [optional] 
**Channel** | Pointer to **string** | Wireless channel associated with the client log event. | [optional] 
**Client** | Pointer to [**ClientLogClientVO**](ClientLogClientVO.md) | Information about the client referenced by the log event. | [optional] 
**ClientNames** | Pointer to **map[string]string** | Names of the clients referenced by the event. The map key is the client MAC address, and the map value is the client name. | [optional] 
**Content** | Pointer to **string** | Display content of the client log event. | [optional] 
**Device** | Pointer to [**ClientLogDeviceVO**](ClientLogDeviceVO.md) | Information about the device referenced by the client log event. | [optional] 
**DeviceNames** | Pointer to **map[string]string** | Names of the devices referenced by the event. The map key is the device MAC address, and the map value is the device name. | [optional] 
**EventType** | Pointer to **string** | Client log event classification, such as CONNECT, DISCONNECT, ROAM, or CONNECT_FAIL. | [optional] 
**Id** | Pointer to **string** | Unique identifier of the client log event. | [optional] 
**Key** | Pointer to **string** | Client log event key, such as W_C_CONN, W_C_DISCONN, or AP_C_FL. | [optional] 
**Module** | Pointer to **string** | Module to which the log belongs. | [optional] 
**Opt** | Pointer to **int32** | Opt should be a value as follows: 1: Succeeded; -1: Failed; 0: No prefix. | [optional] 
**Ssid** | Pointer to **string** | SSID associated with the client log event. | [optional] 
**Time** | Pointer to **int64** | Time when the event occurred, represented as a Unix timestamp in milliseconds. | [optional] 

## Methods

### NewClientLogQueryResultDTO

`func NewClientLogQueryResultDTO() *ClientLogQueryResultDTO`

NewClientLogQueryResultDTO instantiates a new ClientLogQueryResultDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientLogQueryResultDTOWithDefaults

`func NewClientLogQueryResultDTOWithDefaults() *ClientLogQueryResultDTO`

NewClientLogQueryResultDTOWithDefaults instantiates a new ClientLogQueryResultDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthType

`func (o *ClientLogQueryResultDTO) GetAuthType() int32`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *ClientLogQueryResultDTO) GetAuthTypeOk() (*int32, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *ClientLogQueryResultDTO) SetAuthType(v int32)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *ClientLogQueryResultDTO) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.

### GetBand

`func (o *ClientLogQueryResultDTO) GetBand() int32`

GetBand returns the Band field if non-nil, zero value otherwise.

### GetBandOk

`func (o *ClientLogQueryResultDTO) GetBandOk() (*int32, bool)`

GetBandOk returns a tuple with the Band field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBand

`func (o *ClientLogQueryResultDTO) SetBand(v int32)`

SetBand sets Band field to given value.

### HasBand

`func (o *ClientLogQueryResultDTO) HasBand() bool`

HasBand returns a boolean if a field has been set.

### GetChannel

`func (o *ClientLogQueryResultDTO) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *ClientLogQueryResultDTO) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *ClientLogQueryResultDTO) SetChannel(v string)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *ClientLogQueryResultDTO) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetClient

`func (o *ClientLogQueryResultDTO) GetClient() ClientLogClientVO`

GetClient returns the Client field if non-nil, zero value otherwise.

### GetClientOk

`func (o *ClientLogQueryResultDTO) GetClientOk() (*ClientLogClientVO, bool)`

GetClientOk returns a tuple with the Client field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClient

`func (o *ClientLogQueryResultDTO) SetClient(v ClientLogClientVO)`

SetClient sets Client field to given value.

### HasClient

`func (o *ClientLogQueryResultDTO) HasClient() bool`

HasClient returns a boolean if a field has been set.

### GetClientNames

`func (o *ClientLogQueryResultDTO) GetClientNames() map[string]string`

GetClientNames returns the ClientNames field if non-nil, zero value otherwise.

### GetClientNamesOk

`func (o *ClientLogQueryResultDTO) GetClientNamesOk() (*map[string]string, bool)`

GetClientNamesOk returns a tuple with the ClientNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientNames

`func (o *ClientLogQueryResultDTO) SetClientNames(v map[string]string)`

SetClientNames sets ClientNames field to given value.

### HasClientNames

`func (o *ClientLogQueryResultDTO) HasClientNames() bool`

HasClientNames returns a boolean if a field has been set.

### GetContent

`func (o *ClientLogQueryResultDTO) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *ClientLogQueryResultDTO) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *ClientLogQueryResultDTO) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *ClientLogQueryResultDTO) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetDevice

`func (o *ClientLogQueryResultDTO) GetDevice() ClientLogDeviceVO`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *ClientLogQueryResultDTO) GetDeviceOk() (*ClientLogDeviceVO, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *ClientLogQueryResultDTO) SetDevice(v ClientLogDeviceVO)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *ClientLogQueryResultDTO) HasDevice() bool`

HasDevice returns a boolean if a field has been set.

### GetDeviceNames

`func (o *ClientLogQueryResultDTO) GetDeviceNames() map[string]string`

GetDeviceNames returns the DeviceNames field if non-nil, zero value otherwise.

### GetDeviceNamesOk

`func (o *ClientLogQueryResultDTO) GetDeviceNamesOk() (*map[string]string, bool)`

GetDeviceNamesOk returns a tuple with the DeviceNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceNames

`func (o *ClientLogQueryResultDTO) SetDeviceNames(v map[string]string)`

SetDeviceNames sets DeviceNames field to given value.

### HasDeviceNames

`func (o *ClientLogQueryResultDTO) HasDeviceNames() bool`

HasDeviceNames returns a boolean if a field has been set.

### GetEventType

`func (o *ClientLogQueryResultDTO) GetEventType() string`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *ClientLogQueryResultDTO) GetEventTypeOk() (*string, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *ClientLogQueryResultDTO) SetEventType(v string)`

SetEventType sets EventType field to given value.

### HasEventType

`func (o *ClientLogQueryResultDTO) HasEventType() bool`

HasEventType returns a boolean if a field has been set.

### GetId

`func (o *ClientLogQueryResultDTO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ClientLogQueryResultDTO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ClientLogQueryResultDTO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ClientLogQueryResultDTO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKey

`func (o *ClientLogQueryResultDTO) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ClientLogQueryResultDTO) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ClientLogQueryResultDTO) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *ClientLogQueryResultDTO) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetModule

`func (o *ClientLogQueryResultDTO) GetModule() string`

GetModule returns the Module field if non-nil, zero value otherwise.

### GetModuleOk

`func (o *ClientLogQueryResultDTO) GetModuleOk() (*string, bool)`

GetModuleOk returns a tuple with the Module field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModule

`func (o *ClientLogQueryResultDTO) SetModule(v string)`

SetModule sets Module field to given value.

### HasModule

`func (o *ClientLogQueryResultDTO) HasModule() bool`

HasModule returns a boolean if a field has been set.

### GetOpt

`func (o *ClientLogQueryResultDTO) GetOpt() int32`

GetOpt returns the Opt field if non-nil, zero value otherwise.

### GetOptOk

`func (o *ClientLogQueryResultDTO) GetOptOk() (*int32, bool)`

GetOptOk returns a tuple with the Opt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpt

`func (o *ClientLogQueryResultDTO) SetOpt(v int32)`

SetOpt sets Opt field to given value.

### HasOpt

`func (o *ClientLogQueryResultDTO) HasOpt() bool`

HasOpt returns a boolean if a field has been set.

### GetSsid

`func (o *ClientLogQueryResultDTO) GetSsid() string`

GetSsid returns the Ssid field if non-nil, zero value otherwise.

### GetSsidOk

`func (o *ClientLogQueryResultDTO) GetSsidOk() (*string, bool)`

GetSsidOk returns a tuple with the Ssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsid

`func (o *ClientLogQueryResultDTO) SetSsid(v string)`

SetSsid sets Ssid field to given value.

### HasSsid

`func (o *ClientLogQueryResultDTO) HasSsid() bool`

HasSsid returns a boolean if a field has been set.

### GetTime

`func (o *ClientLogQueryResultDTO) GetTime() int64`

GetTime returns the Time field if non-nil, zero value otherwise.

### GetTimeOk

`func (o *ClientLogQueryResultDTO) GetTimeOk() (*int64, bool)`

GetTimeOk returns a tuple with the Time field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTime

`func (o *ClientLogQueryResultDTO) SetTime(v int64)`

SetTime sets Time field to given value.

### HasTime

`func (o *ClientLogQueryResultDTO) HasTime() bool`

HasTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


